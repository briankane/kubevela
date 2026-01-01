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

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	velaargs "github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func planeRun(change func(*common.WorkflowStatus)) *v1beta1.SpokeClusterPlaneRun {
	r := &v1beta1.SpokeClusterPlaneRun{Name: "r", Version: "p1"}
	r.Status.Workflow = &common.WorkflowStatus{AppRevision: "p1", Phase: workflowv1alpha1.WorkflowStateExecuting}
	if change != nil {
		change(r.Status.Workflow)
	}
	return r
}

// asking has steps wait for approval.
func asking(steps ...string) func(*common.WorkflowStatus) {
	return func(ws *common.WorkflowStatus) {
		ws.Phase, ws.Suspend = workflowv1alpha1.WorkflowStateSuspending, true
		for _, s := range steps {
			ws.Steps = append(ws.Steps, workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: s, Type: "suspend", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}})
		}
	}
}

func planeHub() client.Client {
	sc := &v1beta1.SpokeCluster{ObjectMeta: inPlatform("data-eu"), Status: v1beta1.SpokeClusterStatus{DispatchedRevision: "gpu-v2.0.0", Planes: []v1beta1.SpokeClusterPlane{
		{Name: "postgres", Revision: "postgres-v1.0.0", Phase: v1beta1.SpokePlaneProgressing, Message: "step check waits", Given: &runtime.RawExtension{Raw: []byte(`{"password":"hunter2"}`)}, Run: planeRun(asking("check"))},
		{Name: "several", Run: planeRun(asking("eu", "us"))},
		{Name: "over", Run: planeRun(func(ws *common.WorkflowStatus) { ws.Finished = true })},
		{Name: "waits"},
	}}}
	si := &v1beta1.SharedInfrastructure{ObjectMeta: inPlatform("vpc-eu"), Status: v1beta1.SharedInfrastructureStatus{Run: planeRun(asking("check"))}}
	return fake.NewClientBuilder().WithScheme(velaargs.Scheme).WithObjects(sc, si).WithStatusSubresource(sc, si).Build()
}

func runPlane(t *testing.T, hub client.Client, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	c := velaargs.Args{}
	c.SetClient(hub)
	require.NoError(t, c.SetConfig(&rest.Config{}))
	cmd := NewClusterPlaneCommand(c, util.IOStreams{In: strings.NewReader(""), Out: &out, ErrOut: &bytes.Buffer{}})
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func askedOf(t *testing.T, hub client.Client) *v1beta1.ClusterPlaneRequest {
	t.Helper()
	sc := &v1beta1.SpokeCluster{}
	require.NoError(t, hub.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "data-eu"}, sc))
	return sc.Status.PlaneRequest
}

func TestAPlaneIsActedOn(t *testing.T) {
	setGlobal(t, &assumeYes, true)
	for name, tc := range map[string]struct {
		args  []string
		asked *v1beta1.ClusterPlaneRequest
		out   string
		err   string
		code  int
	}{
		"approve":              {args: []string{"approve", "data-eu", "postgres"}, asked: &v1beta1.ClusterPlaneRequest{Action: "Resume", Plane: "postgres", Step: "check"}, out: "Step check of plane postgres on data-eu approved.\n"},
		"approve one of two":   {args: []string{"approve", "data-eu", "several", "--step", "us"}, asked: &v1beta1.ClusterPlaneRequest{Action: "Resume", Plane: "several", Step: "us"}},
		"approve which":        {args: []string{"approve", "data-eu", "several"}, err: "--step: eu, us", code: ui.CodeUsage},
		"approve another":      {args: []string{"approve", "data-eu", "postgres", "--step", "x"}, err: "step x of plane postgres does not wait for approval", code: 1},
		"approve what is over": {args: []string{"approve", "data-eu", "over"}, err: "plane over does not wait for approval", code: 1},
		"restart":              {args: []string{"restart", "data-eu", "over"}, asked: &v1beta1.ClusterPlaneRequest{Action: "Restart", Plane: "over"}, out: "The workflow of plane over on data-eu is to restart.\n"},
		"restart too early":    {args: []string{"restart", "data-eu", "waits"}, err: "has not started", code: 1},
		"terminate":            {args: []string{"terminate", "data-eu", "postgres"}, asked: &v1beta1.ClusterPlaneRequest{Action: "Terminate", Plane: "postgres"}, out: "The workflow of plane postgres on data-eu is to end.\n"},
		"terminate the over":   {args: []string{"terminate", "data-eu", "over"}, err: "has ended", code: 1},
		"no such plane":        {args: []string{"restart", "data-eu", "x"}, err: "plane x is not on data-eu", code: 1},
		"no such cluster":      {args: []string{"restart", "x", "over"}, err: "there is no cluster x in namespace vela-system", code: 1},
		"no plane":             {args: []string{"restart", "data-eu"}, err: "a plane is required", code: ui.CodeUsage},
		"no cluster":           {args: []string{"restart"}, err: "a cluster is required", code: ui.CodeUsage},
		"a plane of shared":    {args: []string{"restart", "vpc-eu", "x", "--shared"}, err: "has one plane", code: ui.CodeUsage},
	} {
		t.Run(name, func(t *testing.T) {
			hub := planeHub()
			out, err := runPlane(t, hub, tc.args...)
			require.Equal(t, tc.asked, askedOf(t, hub))
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				require.Equal(t, tc.code, ui.ExitCode(err))
				return
			}
			require.NoError(t, err)
			if tc.out != "" {
				require.Equal(t, tc.out, out)
			}
		})
	}
}

func TestAPlaneIsNotRestartedUnasked(t *testing.T) {
	hub := planeHub()
	_, err := runPlane(t, hub, "restart", "data-eu", "over")
	require.ErrorContains(t, err, "--yes")
	require.Nil(t, askedOf(t, hub))
}

func TestThePlaneOfSharedInfrastructure(t *testing.T) {
	hub := planeHub()
	out, err := runPlane(t, hub, "approve", "vpc-eu", "--shared")
	require.NoError(t, err)
	require.Equal(t, "Step check of shared infrastructure vpc-eu approved.\n", out)
	si := &v1beta1.SharedInfrastructure{}
	require.NoError(t, hub.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "vpc-eu"}, si))
	require.Equal(t, &v1beta1.ClusterPlaneRequest{Action: "Resume", Step: "check"}, si.Status.PlaneRequest)
}

func TestAPlaneIsShown(t *testing.T) {
	hub := planeHub()
	out, err := runPlane(t, hub, "show", "data-eu", "postgres")
	require.NoError(t, err)
	for _, says := range []string{"postgres-v1.0.0", "check", "vela cluster plane approve data-eu postgres"} {
		require.Contains(t, out, says)
	}
	out, err = runPlane(t, hub, "show", "data-eu", "postgres", "-o", "json")
	require.NoError(t, err)
	require.NotContains(t, out, "hunter2")
	var got planeShown
	require.NoError(t, json.Unmarshal([]byte(out), &got))
	require.True(t, got.Workflow.Suspend)
}

func TestAWaitStopsAtAPlaneThatWaitsForApproval(t *testing.T) {
	quickly(t)
	ro := aRollout("one", func(r *v1beta1.ClusterRollout) {
		r.Spec.Paused = true
		r.Status.Clusters = []v1beta1.ClusterRolloutCluster{{Name: "data-eu", To: "gpu-v2.0.0", Status: v1beta1.RolloutClusterMoving}}
	})
	sc := &v1beta1.SpokeCluster{ObjectMeta: inPlatform("data-eu"), Status: v1beta1.SpokeClusterStatus{DispatchedRevision: "gpu-v2.0.0",
		Planes: []v1beta1.SpokeClusterPlane{{Name: "postgres", Run: planeRun(asking("check"))}}}}
	_, _, err := runRollout(t, newRolloutHub(ro, sc), "resume", "one", "--wait")
	require.Equal(t, ui.CodeSuspended, ui.ExitCode(err))
	require.ErrorContains(t, err, "`vela cluster plane approve data-eu postgres`")
}
