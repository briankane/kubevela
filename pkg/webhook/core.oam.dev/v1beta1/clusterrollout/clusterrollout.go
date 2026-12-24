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

// Package clusterrollout records who creates a ClusterRollout and who asks something of one, and refuses whatever would have
// one move clusters for somebody else.
package clusterrollout

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	admissionv1 "k8s.io/api/admission/v1"
	authnv1 "k8s.io/api/authentication/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v2alpha1/operation"
)

// Where the API server sends ClusterRollouts.
const (
	MutatingPath   = "/mutating-core-oam-dev-v1beta1-clusterrollouts"
	ValidatingPath = "/validating-core-oam-dev-v1beta1-clusterrollouts"
)

const statusSubresource = "status"

// Register serves MutatingPath and ValidatingPath.
func Register(mgr manager.Manager) {
	self := &operation.Self{Client: mgr.GetClient()}
	mgr.GetWebhookServer().Register(MutatingPath, &webhook.Admission{Handler: Stamper{Self: self}})
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: Validator{Self: self}})
}

// Stamper records who creates a ClusterRollout in spec.invoker, and who asks something of one in status.request.
type Stamper struct{ Self *operation.Self }

// Handle implements admission.Handler.
func (h Stamper) Handle(ctx context.Context, req admission.Request) admission.Response {
	ro, old, err := versions(req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if req.Operation == admissionv1.Create && req.SubResource == "" {
		if ro.Spec.Invoker != nil {
			// The validating webhook refuses anybody but the requester.
			return admission.Allowed("")
		}
		return patched(req, &v1beta1.ClusterRolloutInvoker{User: req.UserInfo.Username, Groups: req.UserInfo.Groups}, "spec", "invoker")
	}
	asked := ro.Status.Request
	if req.Operation != admissionv1.Update || req.SubResource != statusSubresource || asked == nil || equality.Semantic.DeepEqual(asked, old.Status.Request) {
		return admission.Allowed("")
	}
	if self, err := h.Self.Is(ctx, req.UserInfo); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	} else if self {
		return admission.Allowed("")
	}
	if asked.By != "" && asked.By != req.UserInfo.Username {
		return admission.Denied(fmt.Sprintf("status.request.by: Forbidden: KubeVela writes it from the request, which is %s's; leave it out", req.UserInfo.Username))
	}
	return patched(req, &v1beta1.ClusterRolloutRequest{Action: asked.Action, Step: asked.Step, By: req.UserInfo.Username, Time: &metav1.Time{Time: time.Now()}}, "status", "request")
}

// Validator refuses a ClusterRollout in somebody else's name, a change to one but for spec.paused, and a status that
// KubeVela did not write.
type Validator struct{ Self *operation.Self }

// Handle implements admission.Handler.
func (h Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	ro, old, err := versions(req)
	if err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	why := ""
	switch {
	case req.Operation == admissionv1.Create && req.SubResource == "":
		why = created(ro, req.UserInfo)
	case req.Operation == admissionv1.Update && req.SubResource == "":
		why = changed(ro, old)
	case req.Operation == admissionv1.Update && req.SubResource == statusSubresource:
		self, err := h.Self.Is(ctx, req.UserInfo)
		if err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
		if !self {
			why = asked(ro, old, req.UserInfo)
		}
	}
	if why != "" {
		return admission.Denied(why)
	}
	return admission.Allowed("")
}

func created(ro *v1beta1.ClusterRollout, who authnv1.UserInfo) string {
	if by := ro.Spec.Invoker; by == nil || by.User != who.Username || !slices.Equal(by.Groups, who.Groups) {
		return fmt.Sprintf("spec.invoker: Forbidden: KubeVela writes it from the request, which is %s's; leave it out", who.Username)
	}
	if _, err := metav1.LabelSelectorAsSelector(ro.Spec.ClusterSelector); err != nil {
		return "spec.clusterSelector: Invalid value: " + err.Error()
	}
	return ""
}

func changed(ro, old *v1beta1.ClusterRollout) string {
	was, is := old.Spec.DeepCopy(), ro.Spec.DeepCopy()
	was.Paused, is.Paused = false, false
	if !equality.Semantic.DeepEqual(was, is) {
		return "spec: Forbidden: only paused may change; create another ClusterRollout"
	}
	return ""
}

// asked checks what who, which is not KubeVela, wrote to ro's status.
func asked(ro, old *v1beta1.ClusterRollout, who authnv1.UserInfo) string {
	was, is := old.Status.DeepCopy(), ro.Status.DeepCopy()
	was.Request, is.Request = nil, nil
	now, pending := ro.Status.Request, old.Status.Request
	switch {
	case !equality.Semantic.DeepEqual(was, is):
		return "status: Forbidden: KubeVela writes it; to act on the rollout set status.request"
	case equality.Semantic.DeepEqual(now, pending):
		return ""
	case now == nil:
		return "status.request: Forbidden: KubeVela clears it once done"
	case now.By != who.Username || now.Time == nil:
		return "status.request: Forbidden: KubeVela's mutating webhook did not record who asked"
	case old.Over():
		return "status.request: Forbidden: the rollout is over"
	case pending != nil && (pending.Action == v1beta1.RolloutTerminate || now.Action != v1beta1.RolloutTerminate):
		return fmt.Sprintf("status.request: Forbidden: %s asked for %s and KubeVela has not done it yet", pending.By, pending.Action)
	case now.Action == v1beta1.RolloutResume && !waits(old.Status.Workflow, now.Step):
		if now.Step == "" {
			return "status.request: Forbidden: no step waits to be resumed"
		}
		return "status.request.step: Forbidden: step " + now.Step + " does not wait to be resumed"
	}
	return ""
}

// waits reports whether step is suspended, or any where it is "".
func waits(ws *workflowv1alpha1.WorkflowRunStatus, step string) bool {
	if ws == nil {
		return false
	}
	is := func(s workflowv1alpha1.StepStatus) bool {
		return s.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending && (step == "" || s.Name == step)
	}
	return slices.ContainsFunc(ws.Steps, func(s workflowv1alpha1.WorkflowStepStatus) bool {
		return is(s.StepStatus) || slices.ContainsFunc(s.SubStepsStatus, is)
	})
}

func versions(req admission.Request) (ro, old *v1beta1.ClusterRollout, err error) {
	ro, old = &v1beta1.ClusterRollout{}, &v1beta1.ClusterRollout{}
	if err = json.Unmarshal(req.Object.Raw, ro); err == nil && len(req.OldObject.Raw) > 0 {
		err = json.Unmarshal(req.OldObject.Raw, old)
	}
	return ro, old, err
}

// patched answers req with value set at path, leaving the rest of the object as it was sent.
func patched(req admission.Request, value any, path ...string) admission.Response {
	obj := map[string]interface{}{}
	if err := json.Unmarshal(req.Object.Raw, &obj); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	set, err := runtime.DefaultUnstructuredConverter.ToUnstructured(value)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	if err := unstructured.SetNestedField(obj, set, path...); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	raw, err := json.Marshal(obj)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	return admission.PatchResponseFromRaw(req.Object.Raw, raw)
}
