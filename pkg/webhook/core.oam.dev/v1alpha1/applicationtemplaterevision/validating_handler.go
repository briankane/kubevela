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

// Package applicationtemplaterevision keeps the published versions of templates that Applications run (KEP-2.9).
package applicationtemplaterevision

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/kubevela/pkg/controller/sharding"
	admissionv1 "k8s.io/api/admission/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Path is where the API server sends deletes of ApplicationTemplateRevisions.
const Path = "/validating-core-oam-dev-v1alpha1-applicationtemplaterevisions"

// named is how many Applications a refusal names.
const named = 3

// RegisterValidatingHandler serves Path. A sharded cache holds only its own shard's Applications, so under sharding they
// are read live.
func RegisterValidatingHandler(mgr manager.Manager) {
	var reader client.Reader = mgr.GetClient()
	if sharding.EnableSharding {
		reader = mgr.GetAPIReader()
	}
	mgr.GetWebhookServer().Register(Path, &webhook.Admission{Handler: &Validator{Reader: reader}})
}

// Validator refuses to delete a version that an Application is made from: its spec could not be rendered again.
type Validator struct {
	Reader client.Reader
}

// Handle implements admission.Handler.
func (v *Validator) Handle(ctx context.Context, req admission.Request) admission.Response {
	if req.Operation != admissionv1.Delete || req.Namespace != oam.SystemDefinitionNamespace {
		return admission.Allowed("")
	}
	apps := &v1beta1.ApplicationList{}
	if err := v.Reader.List(ctx, apps, client.UnsafeDisableDeepCopy); err != nil {
		return admission.Errored(http.StatusInternalServerError, err)
	}
	var users []string
	for i := range apps.Items {
		app := &apps.Items[i]
		// One being deleted is not rendered again.
		if ref := app.Spec.Template; ref != nil && app.DeletionTimestamp.IsZero() && tenancy.RevisionName(ref.Name, ref.Version) == req.Name {
			users = append(users, app.Namespace+"/"+app.Name)
		}
	}
	if len(users) == 0 {
		return admission.Allowed("")
	}
	slices.Sort(users)
	said := strings.Join(users[:min(named, len(users))], ", ")
	if more := len(users) - named; more > 0 {
		said += fmt.Sprintf(" and %d more", more)
	}
	return admission.Denied(fmt.Sprintf("%s is in use by %s: move them to another version first", req.Name, said))
}
