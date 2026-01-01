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
// Package deletedby keeps who deleted something on it, since Kubernetes does not: whoever it is may not approve the Operation
// Package versionchange has a Tenant, a TenantBlueprint or a SpokeCluster say who last moved it to another version, or published one.
package versionchange

import (
	"context"
	"encoding/json"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/features"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v2alpha1/operation"
)

// MutatingPath is where the API server sends what may change a version.
const MutatingPath = "/mutating-core-oam-dev-v1beta1-versionchanges"

// Register serves MutatingPath.
func Register(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(MutatingPath, &webhook.Admission{Handler: Recorder{Self: &operation.Self{Client: mgr.GetClient()}, Live: mgr.GetAPIReader()}})
}

// Recorder writes who changes a version on what it is of, and keeps anybody from writing that themselves.
type Recorder struct {
	Self *operation.Self
	// Live reads sessions, past the cache.
	Live client.Reader
}

// Handle implements admission.Handler.
func (h Recorder) Handle(ctx context.Context, req admission.Request) admission.Response {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || req.SubResource != "" {
		return admission.Allowed("")
	}
	is, was := &unstructured.Unstructured{}, &unstructured.Unstructured{Object: map[string]interface{}{}}
	if err := json.Unmarshal(req.Object.Raw, &is.Object); err != nil {
		return admission.Errored(http.StatusBadRequest, err)
	}
	if req.Operation == admissionv1.Update {
		if err := json.Unmarshal(req.OldObject.Raw, &was.Object); err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
	}
	changed := false
	switch {
	case req.Kind.Kind == "TenantBlueprint":
		changed = was.GetAnnotations()[v1alpha1.AnnotationBlueprintVersion] != is.GetAnnotations()[v1alpha1.AnnotationBlueprintVersion]
	case req.Operation == admissionv1.Update:
		of := func(u *unstructured.Unstructured) any {
			ref, _, _ := unstructured.NestedFieldNoCopy(u.Object, "spec", "blueprintRef")
			return ref
		}
		changed = !equality.Semantic.DeepEqual(of(was), of(is))
	}
	var by *v2alpha1.OperationActor
	if changed {
		self, err := h.Self.Is(ctx, req.UserInfo)
		if err != nil {
			return admission.Errored(http.StatusInternalServerError, err)
		}
		if !self {
			person, err := people.Behind(ctx, h.Live, req.UserInfo)
			if err != nil {
				return admission.Errored(http.StatusInternalServerError, err)
			}
			now := metav1.Now()
			by = &v2alpha1.OperationActor{User: req.UserInfo.Username, Person: person, Time: &now}
		}
	}
	if !oamoperation.RecordVersion(was, is, changed, by) {
		return admission.Allowed("")
	}
	raw, err := json.Marshal(is.Object)
	if err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	return admission.PatchResponseFromRaw(req.Object.Raw, raw)
}
