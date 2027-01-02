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

package operation

import (
	"context"

	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
)

// Review is what whoever cli acts as may ask of op: everything, or only request where there is one. It asks for none of it.
//
// answered is false where the hub has nothing to answer with: it serves no OperationReviews, or can't just now. What they may
// ask is then found only by asking with a dry run, which leaves a refusal in the hub's audit log.
func Review(ctx context.Context, cli client.Client, op *v2alpha1.Operation, request *v2alpha1.OperationRequest) (actions []views.OperationReviewAction, answered bool, err error) {
	review := &views.OperationReview{Spec: views.OperationReviewSpec{Operation: op.Name}}
	review.Namespace = op.Namespace
	if request != nil {
		review.Spec.Request = &views.OperationReviewRequest{Action: string(request.Action), Cluster: request.Cluster, Step: request.Step,
			FailedOnly: request.FailedOnly, Only: request.Only, RefreshInputs: request.RefreshInputs}
	}
	raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(review)
	if err != nil {
		return nil, false, err
	}
	u := &unstructured.Unstructured{Object: raw}
	u.SetGroupVersionKind(views.SchemeGroupVersion.WithKind("OperationReview"))
	switch err := cli.Create(ctx, u); {
	case err == nil:
	case ctx.Err() != nil, errors.IsBadRequest(err), isGone(err):
		return nil, false, err
	default:
		klog.V(4).InfoS("the hub did not say what may be asked of an Operation", "operation", klog.KObj(op), "err", err)
		return nil, false, nil
	}
	got := &views.OperationReview{}
	if err := runtime.DefaultUnstructuredConverter.FromUnstructured(u.Object, got); err != nil {
		return nil, false, err
	}
	return got.Status.Actions, true, nil
}

// isGone is whether err says that there is no such Operation, rather than that the hub serves no reviews.
func isGone(err error) bool {
	status, ok := err.(errors.APIStatus) //nolint:errorlint // the client returns it as it is
	return ok && errors.IsNotFound(err) && status.Status().Details != nil && status.Status().Details.Kind == "operations"
}
