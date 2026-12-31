/*
Copyright 2026 The KubeVela Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/
package clusterplane

import (
	"context"
	"errors"
	"fmt"
	"slices"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	wfsteps "github.com/oam-dev/kubevela/pkg/workflow/operation/steps"
)

// keptRequests is how many requests that were done a cluster keeps.
const keptRequests = 10

// PlaneAsked is the plane of sc that asked is of.
func PlaneAsked(sc *v1beta1.SpokeCluster, asked *v1beta1.ClusterPlaneRequest) string {
	if clusterrequires.IsShared(sc) {
		return v1beta1.SharedInfrastructurePlane
	}
	return asked.Plane
}

// Why a request can't be done.
var (
	ErrNoSuchPlane     = errors.New("no such plane")
	ErrPlaneNotStarted = errors.New("not started")
	ErrPlaneNotWaiting = errors.New("not waiting")
	ErrPlaneOver       = errors.New("over")
	ErrPlaneRequest    = errors.New("not a request")
)

// RequestError is why a request can't be done, in words for whoever made it.
type RequestError struct {
	Why     error
	message string
}

// Error implements error.
func (e *RequestError) Error() string { return e.message }

// Unwrap gives which of the reasons it is.
func (e *RequestError) Unwrap() error { return e.Why }

// CheckRequest is why asked can't be done to sc as it is: a RequestError, or nil.
func CheckRequest(sc *v1beta1.SpokeCluster, asked *v1beta1.ClusterPlaneRequest) error {
	plane := PlaneAsked(sc, asked)
	no := func(why error, format string, a ...any) error {
		return &RequestError{Why: why, message: fmt.Sprintf(format, a...)}
	}
	if asked.Plane != "" && asked.Plane != plane {
		return no(ErrNoSuchPlane, "shared infrastructure has one plane; leave plane out")
	}
	if asked.Step != "" && asked.Action != v1beta1.ClusterPlaneResume {
		return no(ErrPlaneRequest, "step is only for %s", v1beta1.ClusterPlaneResume)
	}
	at := planeAt(sc, plane)
	if at < 0 {
		return no(ErrNoSuchPlane, "plane %s is not on %s", plane, sc.Name)
	}
	run := sc.Status.Planes[at].Run
	// A workflow of another version is what ran before the plane was last sent.
	if run == nil || run.Status.Workflow == nil || run.Status.Workflow.AppRevision != run.Version {
		return no(ErrPlaneNotStarted, "the workflow of plane %s has not started", plane)
	}
	ws := run.Status.Workflow
	switch asked.Action {
	case v1beta1.ClusterPlaneResume:
		if ws.Terminated || !ws.Suspend {
			return no(ErrPlaneNotWaiting, "plane %s does not wait for approval", plane)
		}
		if asked.Step != "" && !Waits(ws, asked.Step) {
			return no(ErrPlaneNotWaiting, "step %s of plane %s does not wait for approval", asked.Step, plane)
		}
	case v1beta1.ClusterPlaneTerminate:
		if ws.Terminated || ws.Finished {
			return no(ErrPlaneOver, "the workflow of plane %s has ended", plane)
		}
	case v1beta1.ClusterPlaneRestart:
	default:
		return no(ErrPlaneRequest, "action must be %s, %s or %s", v1beta1.ClusterPlaneResume, v1beta1.ClusterPlaneRestart, v1beta1.ClusterPlaneTerminate)
	}
	return nil
}

// Waits reports whether step of ws is suspended.
func Waits(ws *common.WorkflowStatus, step string) bool {
	is := func(s workflowv1alpha1.StepStatus) bool {
		return s.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending && s.Name == step
	}
	return slices.ContainsFunc(ws.Steps, func(s workflowv1alpha1.WorkflowStepStatus) bool {
		return is(s.StepStatus) || slices.ContainsFunc(s.SubStepsStatus, is)
	})
}

// Answer does what somebody asked of a plane of sc. It is done and cleared in one write, so it is never done twice. One that
// can't be done any more is only cleared.
func Answer(ctx context.Context, cli client.Client, live client.Reader, sc *v1beta1.SpokeCluster) error {
	if sc.Status.PlaneRequest == nil {
		return nil
	}
	r := NewRun(cli, live, sc, "")
	for attempt := 1; ; attempt++ {
		now, err := r.read(ctx)
		if err != nil {
			return err
		}
		asked := now.Status.PlaneRequest
		if now.UID != sc.UID || asked == nil {
			return nil
		}
		was := now.DeepCopy()
		now.Status.PlaneRequest = nil
		if CheckRequest(now, asked) == nil {
			do(now.Status.Planes[planeAt(now, PlaneAsked(now, asked))].Run, asked)
			now.Status.PlaneRequests = append(now.Status.PlaneRequests, *asked)
			now.Status.PlaneRequests = now.Status.PlaneRequests[max(0, len(now.Status.PlaneRequests)-keptRequests):]
		}
		err = clusterrequires.PatchStatus(ctx, cli, now, was, true)
		if apierrors.IsConflict(err) && attempt < writeAttempts {
			continue
		}
		if err != nil {
			return err
		}
		sc.ResourceVersion, sc.Status = now.ResourceVersion, now.Status
		return nil
	}
}

func do(run *v1beta1.SpokeClusterPlaneRun, asked *v1beta1.ClusterPlaneRequest) {
	ws := run.Status.Workflow
	switch asked.Action {
	case v1beta1.ClusterPlaneResume:
		if wfsteps.Resume(ws.Steps, asked.Step) {
			ws.Suspend = false
		}
	case v1beta1.ClusterPlaneRestart:
		run.Status.Workflow = nil
	case v1beta1.ClusterPlaneTerminate:
		wfsteps.Terminate(ws.Steps)
		ws.Terminated, ws.Suspend = true, false
	}
}
