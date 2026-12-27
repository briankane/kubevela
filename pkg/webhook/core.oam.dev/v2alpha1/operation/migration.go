/*
Copyright 2023 The KubeVela Authors.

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

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// migration admits an Operation that migrates a Component. Only KubeVela creates one, for the Application whose rollout it
// is part of. Nobody invokes it, so there is no invoker's access to check: who may use the new type was asked of whoever
// changed it.
func (v *Validator) migration(ctx context.Context, req admission.Request, op *v2alpha1.Operation) admission.Response {
	at := field.NewPath("spec", "migration")
	if self, err := v.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if !self {
		return admission.Denied(field.Forbidden(at, "only KubeVela migrates a component, when its type changes").Error())
	}
	if resp := checkInvoker(ctx, v.Live, op, req.UserInfo); !resp.Allowed {
		return resp
	}
	if op.Spec.Target == nil || oamoperation.IsChild(op) {
		return admission.Denied(field.Forbidden(at, "it is a component's, and an Application's rollout starts it").Error())
	}
	app := &v1beta1.Application{}
	if err := v.Live.Get(ctx, client.ObjectKey{Namespace: req.Namespace, Name: op.Spec.Target.ApplicationName()}, app); client.IgnoreNotFound(err) != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if err != nil || !oamoperation.MigrationOf(op, app) {
		return admission.Denied(field.Forbidden(field.NewPath("metadata", "ownerReferences"), "Application "+op.Spec.Target.ApplicationName()+" does not own it").Error())
	}
	tmpl, err := oamoperation.TemplateOf(ctx, v.Client, req.Namespace, op)
	if apierrors.IsNotFound(err) {
		return admission.Denied(noTemplate(oam.SystemDefinitionNamespace, op).Error())
	}
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if !oamoperation.Migrates(tmpl, op.Spec.Migration) {
		return admission.Denied(field.Forbidden(field.NewPath("spec", "template"),
			fmt.Sprintf("OperationTemplate %s does not migrate %s to %s", tmpl.Name, op.Spec.Migration.From, op.Spec.Migration.To)).Error())
	}
	refusals, _, err := v.identity(ctx, req.Namespace, op, tmpl)
	if err == nil && len(refusals) == 0 {
		refusals, _, err = v.misfits(ctx, req.Namespace, op, tmpl)
	}
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if len(refusals) > 0 {
		return admission.Denied(refusals.ToAggregate().Error())
	}
	return admission.Allowed("")
}
