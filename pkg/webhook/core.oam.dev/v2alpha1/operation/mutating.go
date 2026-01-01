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
	"strconv"

	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// Where the API server sends what KubeVela writes on an Operation and an OperationTemplate.
const (
	MutatingPath         = "/mutating-core-oam-dev-v2alpha1-operations"
	MutatingTemplatePath = "/mutating-core-oam-dev-v2alpha1-operationtemplates"
)

// RegisterMutatingHandler serves MutatingPath and MutatingTemplatePath.
func RegisterMutatingHandler(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(MutatingPath, &webhook.Admission{Handler: Stamper{Client: mgr.GetClient(), Live: mgr.GetAPIReader(), Self: &Self{Client: mgr.GetClient()}}})
	mgr.GetWebhookServer().Register(MutatingTemplatePath, &webhook.Admission{Handler: ScopeLabeller{}})
}

// Stamper records who asked for an Operation in spec.invoker, where it runs in spec.clusters when that is left out, and
// who asked something of one in status.request.by.
type Stamper struct {
	Client client.Client
	// Live reads past the cache.
	Live client.Reader
	Self *Self
}

// Handle implements admission.Handler.
func (h Stamper) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation == admissionv1.Update && req.SubResource == statusSubresource {
		if self, err := h.Self.Is(ctx, req.UserInfo); err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		} else if self {
			return admission.Allowed("")
		}
		return h.stampRequest(ctx, req)
	}
	if req.Operation != admissionv1.Create {
		return admission.Allowed("")
	}
	op := &v2alpha1.Operation{}
	if err := json.Unmarshal(req.Object.Raw, op); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if oamoperation.IsChild(op) {
		return h.child(ctx, req, op)
	}
	var edits []edit
	person, err := people.Behind(ctx, h.Live, req.UserInfo)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if op.Spec.Invoker == nil {
		edits = append(edits, edit{invokerOf(req, person), []string{"spec", "invoker"}})
	} else if resp := checkInvoker(ctx, h.Live, op, req.UserInfo); !resp.Allowed {
		return resp
	}
	if len(op.Spec.Clusters) == 0 {
		clusters, err := h.clusters(ctx, req.Namespace, op)
		if err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
		if len(clusters) > 0 {
			edits = append(edits, edit{clusters, []string{"spec", "clusters"}})
		}
	}
	return patched(req, edits...)
}

// child says how deep op, which another Operation dispatched, is. The rest of it KubeVela's controller writes, and the
// validating webhook checks.
func (h Stamper) child(ctx context.Context, req admission.Request, op *v2alpha1.Operation) admission.Response {
	if self, err := h.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if !self {
		return admission.Allowed("")
	}
	parent, err := parentOf(ctx, h.Live, req.Namespace, op)
	if apierrors.IsNotFound(err) {
		return admission.Allowed("")
	}
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	return patched(req, edit{strconv.Itoa(oamoperation.Depth(parent) + 1), []string{"metadata", "labels", v2alpha1.LabelOperationDepth}})
}

// clusters are where op runs, as it names none. There are none for an op the validating webhook refuses, which says why.
func (h Stamper) clusters(ctx context.Context, ns string, op *v2alpha1.Operation) ([]interface{}, error) {
	tmpl, err := oamoperation.TemplateOf(ctx, h.Client, ns, op)
	if err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if err := oamoperation.CheckTargetKind(oamoperation.Scope(&tmpl.Spec.Attach), op.Spec.Target); err != nil {
		return nil, nil //nolint:nilerr // the validating webhook says why
	}
	var app *v1beta1.Application
	if op.Spec.Target != nil && !op.Spec.Target.OfApplication() && op.Spec.Target.Kind != v2alpha1.OperationTargetCluster {
		return nil, nil
	}
	if op.Spec.Target.OfApplication() {
		app = &v1beta1.Application{}
		if err := h.Client.Get(ctx, client.ObjectKey{Namespace: ns, Name: op.Spec.Target.ApplicationName()}, app); err != nil {
			return nil, client.IgnoreNotFound(err)
		}
	}
	names, _, err := oamoperation.DefaultClusters(ctx, h.Client, app, op.Spec.Target, &tmpl.Spec)
	out := make([]interface{}, len(names))
	for i, n := range names {
		out[i] = n
	}
	return out, err
}

func invokerOf(req admission.Request, person string) map[string]interface{} {
	invoker := map[string]interface{}{"user": req.UserInfo.Username}
	if person != "" {
		invoker["person"] = person
	}
	if credential := credentialOf(req.UserInfo); credential != "" {
		invoker["credential"] = credential
	}
	if len(req.UserInfo.Groups) > 0 {
		groups := make([]interface{}, len(req.UserInfo.Groups))
		for i, g := range req.UserInfo.Groups {
			groups[i] = g
		}
		invoker["groups"] = groups
	}
	return invoker
}

// credentialOf is the ID of what who made the request with, where they are in a role.
func credentialOf(who authnv1.UserInfo) string {
	return sessions.Requester(who)[sessions.AnnotationCredential]
}

// checkInvoker allows only the invoker the webhook writes: it may be called again on what it wrote.
func checkInvoker(ctx context.Context, live client.Reader, op *v2alpha1.Operation, who authnv1.UserInfo) admission.Response {
	person, err := people.Behind(ctx, live, who)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if i := op.Spec.Invoker; i == nil || i.User != who.Username || i.Person != person || i.Credential != credentialOf(who) || !slices.Equal(i.Groups, who.Groups) {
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
		return patched(req, edit{scope, []string{"metadata", "labels", v2alpha1.LabelOperationScope}})
	}
	return admission.Denied(fmt.Sprintf("metadata.labels[%s]: Forbidden: KubeVela writes it from attach.scope, which is %s, not %s; leave it out",
		v2alpha1.LabelOperationScope, scope, given))
}

// edit is a value to set at path.
type edit struct {
	value interface{}
	path  []string
}

// patched answers req with edits made, leaving the rest of the object as it was sent.
func patched(req admission.Request, edits ...edit) admission.Response {
	if len(edits) == 0 {
		return admission.Allowed("")
	}
	obj := map[string]interface{}{}
	if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	for _, e := range edits {
		if err := unstructured.SetNestedField(obj, e.value, e.path...); err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
	}
	raw, err := json.Marshal(obj)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	return admission.PatchResponseFromRaw(req.Object.Raw, raw)
}
