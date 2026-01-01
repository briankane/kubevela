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
	"slices"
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

// What a project wrote before a kind was taken from it is named to it and to its Tenant (KEP-2.36, Narrowing keeps what
// exists).
func TestDefinitionsOfAKindTakenAwayAreListed(t *testing.T) {
	s := kepState()
	s.LocalDefinitions = map[string][]LocalDefinition{
		"payments-api": {{Kind: "component", Name: "checkout"}, {Kind: "trait", Name: "sidecar"}},
		"scoring":      {{Kind: "component", Name: "model"}},
	}
	p := Compute(s)
	want := v1alpha1.ObjectProblem{Kind: "ComponentDefinition", Name: "checkout",
		Reason: "project payments/api may not author component definitions, so its own checkout is not used; it may author [trait policy]"}
	if got := p.Projects["payments-api"].Problems; !slices.Contains(got, want) || slices.ContainsFunc(got, func(o v1alpha1.ObjectProblem) bool { return o.Name == "sidecar" }) {
		t.Errorf("payments/api: %+v", got)
	}
	if got := p.Tenants["payments"].OutsideCeiling; !slices.Contains(got, v1alpha1.ObjectProblem{Kind: "Project", Name: "api", Reason: want.Reason}) {
		t.Errorf("payments: %+v", got)
	}
	if got := p.Projects["scoring"].Problems; len(got) > 0 {
		t.Errorf("risk narrows nothing: %+v", got)
	}
	// Those in a namespace the project shares with its Tenant are the Tenant's.
	s.SharedNamespaces = map[string]string{"payments": "payments-api"}
	if got := Compute(s).Projects["payments-api"].Problems; slices.Contains(got, want) {
		t.Errorf("the Tenant's own: %+v", got)
	}
}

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
