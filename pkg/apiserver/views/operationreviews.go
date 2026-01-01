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

package views

import (
	"context"
	"fmt"
	"strings"

	authenticationv1 "k8s.io/api/authentication/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v2alpha1/operation"
)

// operationActions are what may be asked of an Operation.
var operationActions = []v2alpha1.OperationAction{v2alpha1.OperationActionApprove, v2alpha1.OperationActionSkip, v2alpha1.OperationActionRestart,
	v2alpha1.OperationActionResume, v2alpha1.OperationActionSuspend, v2alpha1.OperationActionTerminate}

// OperationReviewer says what somebody may ask of an Operation, by the rules its webhook holds them to.
type OperationReviewer struct {
	Client client.Client
	// Live reads past the cache.
	Live    client.Reader
	Decider access.Decider
}

// Answer fills in o for user.
func (r *OperationReviewer) Answer(ctx context.Context, ns string, o *views.OperationReview, user authenticationv1.UserInfo) (*views.OperationReview, error) {
	requests, err := requestsOf(o.Spec)
	if err != nil {
		return nil, err
	}
	missing := apierrors.NewNotFound(v2alpha1.Resource("operations"), o.Spec.Operation)
	if ok, err := r.may(ctx, user, "get", "operations", ns, o.Spec.Operation); err != nil {
		return nil, apierrors.NewInternalError(err)
	} else if !ok {
		return nil, missing
	}
	op := &v2alpha1.Operation{}
	if err := r.Live.Get(ctx, client.ObjectKey{Namespace: ns, Name: o.Spec.Operation}, op); apierrors.IsNotFound(err) {
		return nil, missing
	} else if err != nil {
		return nil, apierrors.NewInternalError(err)
	}
	out := o.DeepCopyObject().(*views.OperationReview)
	out.Status = views.OperationReviewStatus{}
	writes, err := r.may(ctx, user, "patch", "operations/status", ns, op.Name)
	if err != nil {
		return nil, apierrors.NewInternalError(err)
	}
	if !writes {
		why := fmt.Sprintf("%s may not ask anything of Operation %s: no role they hold grants patch on operations/status in %s", user.Username, op.Name, ns)
		for _, request := range requests {
			out.Status.Actions = append(out.Status.Actions, views.OperationReviewAction{Action: string(request.Action), Reason: why})
		}
		return out, nil
	}
	answers, err := (&operation.Validator{Client: r.Client, Live: r.Live, Decider: r.Decider}).Answers(ctx, user, op, requests)
	if err != nil {
		return nil, apierrors.NewInternalError(err)
	}
	for i, a := range answers {
		out.Status.Actions = append(out.Status.Actions, views.OperationReviewAction{Action: string(requests[i].Action), Allowed: a.Allowed,
			NeedsForce: a.NeedsForce, Reason: a.Reason, Causes: reviewCauses(a.Causes), Warnings: a.Warnings})
	}
	return out, nil
}

func (r *OperationReviewer) may(ctx context.Context, user authenticationv1.UserInfo, verb, resource, ns, name string) (bool, error) {
	d, err := r.Decider.Decide(ctx, access.Request{Subject: access.Subject{User: user.Username, Groups: user.Groups}, Verb: verb,
		Group: v2alpha1.Group, Resource: resource, Name: name, Namespace: ns})
	return d.Allowed, err
}

// requestsOf are what spec asks about.
func requestsOf(spec views.OperationReviewSpec) ([]v2alpha1.OperationRequest, error) {
	if spec.Operation == "" {
		return nil, apierrors.NewBadRequest("spec.operation: Required value: the name of the Operation to ask about")
	}
	if spec.Request == nil {
		requests := make([]v2alpha1.OperationRequest, len(operationActions))
		for i, action := range operationActions {
			requests[i].Action = action
		}
		return requests, nil
	}
	known := make([]string, len(operationActions))
	for i, action := range operationActions {
		if known[i] = string(action); known[i] == spec.Request.Action {
			return []v2alpha1.OperationRequest{{Action: action, Cluster: spec.Request.Cluster, Step: spec.Request.Step, FailedOnly: spec.Request.FailedOnly,
				Only: spec.Request.Only, RefreshInputs: spec.Request.RefreshInputs}}, nil
		}
	}
	return nil, apierrors.NewBadRequest(fmt.Sprintf("spec.request.action: Unsupported value: %q: supported values: %s", spec.Request.Action, strings.Join(known, ", ")))
}

// reviewCauses are causes with the step or cluster each is about.
func reviewCauses(causes []metav1.StatusCause) []views.OperationReviewCause {
	var out []views.OperationReviewCause
	for _, c := range causes {
		cause := views.OperationReviewCause{Type: string(c.Type), Message: c.Message}
		if step, ok := oamoperation.StepOf(c); ok {
			cause.Cluster, cause.Step = step.Cluster, step.Step
		} else {
			cause.Cluster, _ = oamoperation.ClusterOf(c)
		}
		out = append(out, cause)
	}
	return out
}
