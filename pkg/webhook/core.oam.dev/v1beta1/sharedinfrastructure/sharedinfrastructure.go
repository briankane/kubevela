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

// Package sharedinfrastructure refuses to take a SharedInfrastructure from those that require it.
package sharedinfrastructure

import (
	"context"
	"encoding/json"
	"net/http"

	admissionv1 "k8s.io/api/admission/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// ValidatingPath is where the API server sends SharedInfrastructures.
const ValidatingPath = "/validating-core-oam-dev-v1beta1-sharedinfrastructures"

// Register serves ValidatingPath.
func Register(mgr manager.Manager) {
	mgr.GetWebhookServer().Register(ValidatingPath, &webhook.Admission{Handler: Validator{Reader: mgr.GetAPIReader()}})
}

// Validator checks a SharedInfrastructure against what else is in its namespace, which Reader reads past the cache.
type Validator struct{ Reader client.Reader }

// Handle implements admission.Handler.
func (h Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	var was, next *v1beta1.SpokeCluster
	for raw, into := range map[*[]byte]**v1beta1.SpokeCluster{&req.OldObject.Raw: &was, &req.Object.Raw: &next} {
		if len(*raw) == 0 {
			continue
		}
		si := &v1beta1.SharedInfrastructure{}
		if err := json.Unmarshal(*raw, si); err != nil {
			return admission.Errored(http.StatusBadRequest, err)
		}
		*into = clusterrequires.Shared(si)
	}
	var warnings []string
	var err error
	switch {
	case req.Operation == admissionv1.Create && next != nil:
		err = clusterrequires.AdmitName(ctx, h.Reader, next)
	case req.Operation == admissionv1.Update && was != nil && next != nil:
		warnings, err = clusterrequires.AdmitChange(ctx, h.Reader, was, next)
	case req.Operation == admissionv1.Delete && was != nil && req.UserInfo.Username != clusterrequires.NamespaceController:
		warnings, err = clusterrequires.AdmitChange(ctx, h.Reader, was, nil)
	}
	if err != nil {
		return admission.Denied(err.Error())
	}
	return admission.Allowed("").WithWarnings(warnings...)
}
