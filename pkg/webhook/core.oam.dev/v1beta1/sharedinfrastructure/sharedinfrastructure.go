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

// Package sharedinfrastructure refuses to take a SharedInfrastructure, or what it gives, from those that use it, and a
// workflow in one with a step that would always be skipped.
package sharedinfrastructure

import (
	"context"
	"encoding/json"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/stepif"
	"github.com/oam-dev/kubevela/pkg/webhook/core.oam.dev/v1beta1/clusterplane"
)

// ValidatingPath is where the API server sends SharedInfrastructures.
const ValidatingPath = "/validating-core-oam-dev-v1beta1-sharedinfrastructures"

// Register serves ValidatingPath.
func Register(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: Validator{Reader: mgr.GetAPIReader(), Plane: clusterplane.New(mgr.GetClient())}})
}

// Validator checks a SharedInfrastructure against what else is in its namespace, which Reader reads past the cache, and holds
// whoever writes the triggers in it to what Plane does for a ClusterPlane's.
type Validator struct {
	Reader client.Reader
	Plane  *clusterplane.Validator
}

// Handle implements admission.Handler.
func (h Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	var was, next *v1beta1.SharedInfrastructure
	for raw, into := range map[*[]byte]**v1beta1.SharedInfrastructure{&req.OldObject.Raw: &was, &req.Object.Raw: &next} {
		if len(*raw) == 0 {
			continue
		}
		*into = &v1beta1.SharedInfrastructure{}
		if err := json.Unmarshal(*raw, *into); err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
	}
	switch {
	case req.Operation == admissionv1.Create && next != nil:
	case req.Operation == admissionv1.Update && was != nil && next != nil:
		if equality.Semantic.DeepEqual(was.Spec, next.Spec) {
			return admission.Allowed("")
		}
	case req.Operation == admissionv1.Delete && was != nil && req.UserInfo.Username != clusterrequires.NamespaceController:
		next = nil
	default:
		return admission.Allowed("")
	}
	if next != nil && (was == nil || !equality.Semantic.DeepEqual(was.Spec.Plane.Workflow, next.Spec.Plane.Workflow)) {
		if err := stepif.CheckFilled(field.NewPath("spec", "plane", "workflow"), next.Spec.Plane.Workflow).ToAggregate(); err != nil {
			return admission.Denied(err.Error())
		}
	}
	warnings, err := clusterrequires.AdmitShared(ctx, h.Reader, was, next)
	if err != nil {
		return admission.Denied(err.Error())
	}
	if next == nil || was != nil && equality.Semantic.DeepEqual(was.Spec.Plane.Triggers, next.Spec.Plane.Triggers) {
		return admission.Allowed("").WithWarnings(warnings...)
	}
	answer := h.Plane.Triggers(ctx, req, field.NewPath("spec", "plane", "triggers"), next.Spec.Plane.Triggers)
	return answer.WithWarnings(warnings...)
}
