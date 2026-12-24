/*
 Copyright 2026. The KubeVela Authors.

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
	"fmt"
	"net/http"
	"slices"

	authzv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// removal admits an Operation that removes a Tenant or a Project. Only KubeVela creates one, once somebody has deleted the
// target, so whether they may was asked of them then.
func (v *Validator) removal(ctx context.Context, req admission.Request, op *v2alpha1.Operation) admission.Response {
	at, target := field.NewPath("spec", "removal"), op.Spec.Target
	refuse := func(err *field.Error) admission.Response { return admission.Denied(err.Error()) }
	if self, err := v.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if !self {
		return refuse(field.Forbidden(at, "only KubeVela writes it, when a Tenant or a Project is deleted"))
	}
	if resp := checkInvoker(op, req.UserInfo); !resp.Allowed {
		return resp
	}
	if target == nil || !oamoperation.Removable(v2alpha1.OperationAttachScope(target.Kind)) || op.Spec.Migration != nil || oamoperation.IsChild(op) {
		return refuse(field.Forbidden(at, "it is of a Tenant or a Project"))
	}
	if req.Namespace != oam.SystemDefinitionNamespace {
		return refuse(field.Forbidden(at, "it runs in "+oam.SystemDefinitionNamespace+", which outlives the target"))
	}
	if !slices.Equal(op.Spec.Clusters, []string{multicluster.Local}) {
		return refuse(field.Forbidden(field.NewPath("spec", "clusters"), "a removal runs in the hub"))
	}
	live := &metav1.PartialObjectMetadata{}
	live.SetGroupVersionKind(schema.GroupVersionKind{Group: v1alpha1.Group, Version: v1alpha1.Version, Kind: string(target.Kind)})
	if err := v.Live.Get(ctx, oamoperation.TargetKey(target), live); err != nil && !apierrors.IsNotFound(err) {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if err != nil || live.UID != op.Spec.Removal.UID || live.DeletionTimestamp == nil {
		return refuse(field.Forbidden(field.NewPath("spec", "target"), fmt.Sprintf("%s %s is not being deleted", target.Kind, target.Name)))
	}
	tmpl, err := oamoperation.TemplateOf(ctx, v.Client, req.Namespace, op)
	if apierrors.IsNotFound(err) {
		return admission.Denied(noTemplate(req.Namespace, op).Error())
	}
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if !tmpl.Spec.Attach.Removal() || oamoperation.CheckTargetKind(oamoperation.Scope(&tmpl.Spec.Attach), target) != nil {
		return refuse(field.Forbidden(field.NewPath("spec", "template"), fmt.Sprintf("OperationTemplate %s is not for the removal of a %s", tmpl.Name, target.Kind)))
	}
	// What it requires is asked where the target is, since that is what its steps are for.
	refusals, causes, err := v.identity(ctx, op.Spec.Removal.Namespace, op, tmpl)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if len(refusals) > 0 {
		return denied(refusals, causes)
	}
	return admission.Allowed("")
}

// removerRefusals are why whoever made req may not act on op, which removes a Tenant or a Project: whoever may delete the
// target sets off as much. Its template is granted to nobody.
func (v *Validator) removerRefusals(ctx context.Context, req admission.Request, op *v2alpha1.Operation) (field.ErrorList, error) {
	target := op.Spec.Target
	key, resource := oamoperation.TargetKey(target), "tenants"
	if target.Kind == v2alpha1.OperationTargetProject {
		resource = "projects"
	}
	ok, err := auth.UserCan(ctx, v.Client, req.UserInfo, authzv1.ResourceAttributes{Verb: "delete", Group: v1alpha1.Group, Version: v1alpha1.Version,
		Resource: resource, Namespace: key.Namespace, Name: key.Name})
	if err != nil || ok {
		return nil, err
	}
	return field.ErrorList{field.Forbidden(field.NewPath("spec", "target"), fmt.Sprintf("%s may not delete %s %s", req.UserInfo.Username, target.Kind, target.Name))}, nil
}
