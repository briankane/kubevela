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

package tenancy

import (
	"context"
	"strings"
	"testing"

	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
)

func TestLocalDefinitionRefusal(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{LocalDefinitions: []v1alpha1.LocalDefinitionKind{"trait", "policy"}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{LocalDefinitions: []v1alpha1.LocalDefinitionKind{"trait"}},
			Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{LabelTenant: "payments"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "team-x"}},
	).Build()
	req := func(ns string, op admissionv1.Operation) admission.Request {
		return admission.Request{AdmissionRequest: admissionv1.AdmissionRequest{Namespace: ns, Operation: op}}
	}
	ctx := context.Background()
	if msg := LocalDefinitionRefusal(ctx, c, req("payments-api", admissionv1.Create), "trait"); msg != "" {
		t.Errorf("trait is allowed: %s", msg)
	}
	// The project narrows acme's [trait, policy] to [trait]; payments inherits acme's.
	if msg := LocalDefinitionRefusal(ctx, c, req("payments-api", admissionv1.Create), "policy"); !strings.Contains(msg, "may not author policy definitions") {
		t.Errorf("policy is narrowed out by the project: %q", msg)
	}
	if msg := LocalDefinitionRefusal(ctx, c, req("payments-api", admissionv1.Update), "component"); msg == "" {
		t.Error("component is outside acme's list")
	}
	if msg := LocalDefinitionRefusal(ctx, c, req("payments-api", admissionv1.Delete), "component"); msg != "" {
		t.Error("deleting is never refused")
	}
	if msg := LocalDefinitionRefusal(ctx, c, req("team-x", admissionv1.Create), "component"); msg != "" {
		t.Error("outside a project nothing is refused")
	}
}
