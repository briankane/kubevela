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
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// Where the API server sends what KubeVela writes on an Operation and an OperationTemplate.
const (
	MutatingPath         = "/mutating-core-oam-dev-v2alpha1-operations"
	MutatingTemplatePath = "/mutating-core-oam-dev-v2alpha1-operationtemplates"
)

// RegisterMutatingHandler serves MutatingPath and MutatingTemplatePath.
func RegisterMutatingHandler(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(MutatingPath, &webhook.Admission{Handler: InvokerStamper{Self: &Self{Client: mgr.GetClient()}}})
	mgr.GetWebhookServer().Register(MutatingTemplatePath, &webhook.Admission{Handler: ScopeLabeller{}})
}

// InvokerStamper records who asked for an Operation in spec.invoker, and who asked something of one in
// status.request.by.
type InvokerStamper struct{ Self *Self }

// Handle implements admission.Handler.
func (h InvokerStamper) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation == admissionv1.Update && req.SubResource == statusSubresource {
		if self, err := h.Self.Is(ctx, req.UserInfo); err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		} else if self {
			return admission.Allowed("")
		}
		return stampRequest(req)
	}
	if req.Operation != admissionv1.Create {
		return admission.Allowed("")
	}
	op := &v2alpha1.Operation{}
	if err := json.Unmarshal(req.Object.Raw, op); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if op.Spec.Invoker != nil {
		return checkInvoker(op, req.UserInfo)
	}
	invoker := map[string]interface{}{"user": req.UserInfo.Username}
	if len(req.UserInfo.Groups) > 0 {
		groups := make([]interface{}, len(req.UserInfo.Groups))
		for i, g := range req.UserInfo.Groups {
			groups[i] = g
		}
		invoker["groups"] = groups
	}
	return patched(req, invoker, "spec", "invoker")
}

// checkInvoker allows only the invoker the webhook writes: it may be called again on what it wrote.
func checkInvoker(op *v2alpha1.Operation, who authnv1.UserInfo) admission.Response {
	if i := op.Spec.Invoker; i == nil || i.User != who.Username || !slices.Equal(i.Groups, who.Groups) {
		return admission.Denied(fmt.Sprintf("spec.invoker: Forbidden: KubeVela writes it from the request, which is %s's; leave it out", who.Username))
	}
	return admission.Allowed("")
}

// ScopeLabeller mirrors an OperationTemplate's attach.scope into v2alpha1.LabelOperationScope, which the API server
// can select on.
type ScopeLabeller struct{}

// Handle implements admission.Handler.
func (ScopeLabeller) Handle(_ context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Create && req.Operation != admissionv1.Update {
		return admission.Allowed("")
	}
	tmpl, old := &v2alpha1.OperationTemplate{}, &v2alpha1.OperationTemplate{}
	if err := json.Unmarshal(req.Object.Raw, tmpl); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if req.Operation == admissionv1.Update {
		if err := json.Unmarshal(req.OldObject.Raw, old); err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
	}
	scope, given := string(oamoperation.Scope(&tmpl.Spec.Attach)), tmpl.Labels[v2alpha1.LabelOperationScope]
	switch given {
	case scope:
		return admission.Allowed("")
	case "", old.Labels[v2alpha1.LabelOperationScope]:
		// Left out, or left as it was by whoever changed the scope.
		return patched(req, scope, "metadata", "labels", v2alpha1.LabelOperationScope)
	}
	return admission.Denied(fmt.Sprintf("metadata.labels[%s]: Forbidden: KubeVela writes it from attach.scope, which is %s, not %s; leave it out",
		v2alpha1.LabelOperationScope, scope, given))
}

// patched answers req with value set at path, leaving the rest of the object as it was sent.
func patched(req admission.Request, value interface{}, path ...string) admission.Response {
	obj := map[string]interface{}{}
	if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if err := unstructured.SetNestedField(obj, value, path...); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	raw, err := json.Marshal(obj)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	return admission.PatchResponseFromRaw(req.Object.Raw, raw)
}
