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
	"strings"

	authzv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// removal admits an Operation that removes a component, an Application, a cluster, a Tenant, a Project or an addon. Only KubeVela creates one, once somebody
// has deleted the target or changed the Application that the component is in, so whether they may was asked of them then.
func (v *Validator) removal(ctx context.Context, req admission.Request, op *v2alpha1.Operation) admission.Response {
	at, target := field.NewPath("spec", "removal"), op.Spec.Target
	refuse := func(err *field.Error) admission.Response { return admission.Denied(err.Error()) }
	if self, err := v.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if !self {
		return refuse(field.Forbidden(at, "only KubeVela writes it, when a component leaves a cluster, or an Application, a cluster, a Tenant, a Project or an addon is deleted"))
	}
	if resp := checkInvoker(ctx, v.Live, op, req.UserInfo); !resp.Allowed {
		return resp
	}
	leaves := target != nil && target.Kind == v2alpha1.OperationTargetComponent
	ofApplication := target != nil && target.Kind == v2alpha1.OperationTargetApplication
	ofCluster := target != nil && target.Kind == v2alpha1.OperationTargetCluster
	if target == nil || !(oamoperation.HookOnly(v2alpha1.OperationAttachScope(target.Kind)) || ofApplication || ofCluster || leaves) || op.Spec.Migration != nil || oamoperation.IsChild(op) {
		return refuse(field.Forbidden(at, "it is of a component, an Application, a cluster, a Tenant, a Project or an addon"))
	}
	if (op.Spec.Removal.Component != nil) != leaves {
		return refuse(field.Forbidden(at.Child("component"), "it goes with a target of kind Component"))
	}
	if part := oamoperation.PartLeaving(op); part != "" && !strings.HasPrefix(part, target.Name+"/") {
		return refuse(field.Forbidden(at.Child("component", "part"), fmt.Sprintf("it is not a part of %s", target.Name)))
	}
	switch {
	case (ofApplication || leaves) && (req.Namespace == oam.SystemDefinitionNamespace || req.Namespace != op.Spec.Removal.Namespace):
		return refuse(field.Forbidden(at.Child("namespace"), "it runs in the Application's own namespace, and what is in "+oam.SystemDefinitionNamespace+" is the platform's own"))
	case ofCluster && req.Namespace != op.Spec.Removal.Namespace:
		return refuse(field.Forbidden(at.Child("namespace"), "it runs in the SpokeCluster's own namespace"))
	case !ofApplication && !ofCluster && !leaves && req.Namespace != oam.SystemDefinitionNamespace:
		return refuse(field.Forbidden(at, "it runs in "+oam.SystemDefinitionNamespace+", which outlives the target"))
	}
	switch {
	case leaves && len(op.Spec.Clusters) != 1:
		return refuse(field.Forbidden(field.NewPath("spec", "clusters"), "a component leaves one cluster at a time"))
	case ofCluster && !slices.Equal(op.Spec.Clusters, []string{target.Name}):
		return refuse(field.Forbidden(field.NewPath("spec", "clusters"), "a cluster's removal runs in that cluster"))
	case !leaves && !ofCluster && !slices.Equal(op.Spec.Clusters, []string{multicluster.Local}):
		return refuse(field.Forbidden(field.NewPath("spec", "clusters"), "a removal runs in the hub"))
	}
	if (op.Spec.Removal.Addon != nil) != (target.Kind == v2alpha1.OperationTargetAddon) {
		return refuse(field.Forbidden(at.Child("addon"), "it goes with a target of kind Addon"))
	}
	if (op.Spec.Removal.Application != nil) != ofApplication {
		return refuse(field.Forbidden(at.Child("application"), "it goes with a target of kind Application"))
	}
	if (op.Spec.Removal.Cluster != nil) != ofCluster {
		return refuse(field.Forbidden(at.Child("cluster"), "it goes with a target of kind Cluster"))
	}
	if leaves {
		app := &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: target.ApplicationName()}
		if live, err := oamoperation.ReadTarget(ctx, v.Live, req.Namespace, app, op.Spec.Removal.UID); err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		} else if live == nil {
			return refuse(field.Forbidden(field.NewPath("spec", "target"), fmt.Sprintf("Application %s is not there", app.Name)))
		}
	} else if live, err := oamoperation.ReadTarget(ctx, v.Live, req.Namespace, target, op.Spec.Removal.UID); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if live == nil || live.DeletionTimestamp == nil {
		return refuse(field.Forbidden(field.NewPath("spec", "target"), fmt.Sprintf("%s %s is not being deleted", target.Kind, target.Name)))
	}
	tmpl, err := oamoperation.TemplateOf(ctx, v.Client, req.Namespace, op)
	if apierrors.IsNotFound(err) {
		return admission.Denied(noTemplate(req.Namespace, op).Error())
	}
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if leaves && !oamoperation.RemovesType(&tmpl.Spec.Attach, op.Spec.Removal.Component.Type) {
		return refuse(field.Forbidden(field.NewPath("spec", "template"), fmt.Sprintf("OperationTemplate %s is not for the removal of a component of type %s", tmpl.Name, op.Spec.Removal.Component.Type)))
	}
	if !oamoperation.Removes(&tmpl.Spec.Attach, target) {
		return refuse(field.Forbidden(field.NewPath("spec", "template"), fmt.Sprintf("OperationTemplate %s is not for the removal of %s %s", tmpl.Name, target.Kind, target.Name)))
	}
	if ok, err := v.forCluster(ctx, op, tmpl); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if !ok {
		return refuse(field.Forbidden(field.NewPath("spec", "template"), fmt.Sprintf("OperationTemplate %s is not for cluster %s", tmpl.Name, target.Name)))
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

// changerRefusals are why whoever made req may not act on op, a hook of the removal of its target or of the target's upgrade:
// whoever may do verb to the target sets off as much. Its template is granted to nobody.
func (v *Validator) changerRefusals(ctx context.Context, req admission.Request, op *v2alpha1.Operation, verb string) (field.ErrorList, error) {
	target := op.Spec.Target
	key, gvr := oamoperation.TargetKey(op.Namespace, target), oamoperation.TargetResource(target)
	ok, err := auth.UserCan(ctx, v.Client, req.UserInfo, authzv1.ResourceAttributes{Verb: verb, Group: gvr.Group, Version: gvr.Version,
		Resource: gvr.Resource, Namespace: key.Namespace, Name: key.Name})
	if err == nil && !ok && verb == "update" && target.Kind == v2alpha1.OperationTargetCluster {
		// Who may operate a cluster may roll a blueprint out to it.
		ok, err = auth.UserCan(ctx, v.Client, req.UserInfo, authzv1.ResourceAttributes{Verb: access.VerbOperate, Group: roles.GroupCluster,
			Resource: "virtualclusters", Namespace: key.Namespace, Name: key.Name})
	}
	if err != nil || ok {
		return nil, err
	}
	return field.ErrorList{field.Forbidden(field.NewPath("spec", "target"), fmt.Sprintf("%s may not %s %s %s", req.UserInfo.Username, verb, target.Kind, target.Name))}, nil
}
