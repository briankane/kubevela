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

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func TestSharingAcrossAConnection(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.create(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "data"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "risk"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-data", Name: "warehouse"}, Spec: v1alpha1.ProjectSpec{
			SharingRules: []v1alpha1.SharingRule{{With: v1alpha1.SharingTargets{Tenants: []string{"risk"}}, Configs: []string{"warehouse-*"}}}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "scoring"}},
	)
	e.reconcile()
	e.create(&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "data-warehouse", Name: "warehouse-dsn"}})
	role := func() *rbacv1.Role {
		var r rbacv1.Role
		if err := e.admin.Get(ctx, client.ObjectKey{Namespace: "data-warehouse", Name: tenancy.ShareRole("risk-scoring")}, &r); err != nil {
			return nil
		}
		return &r
	}

	t.Run("nothing until the Platform connects the Tenants", func(t *testing.T) {
		if role() != nil {
			t.Error("shared without a connection")
		}
		var p v1alpha1.Project
		_ = e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-data", Name: "warehouse"}, &p)
		if !strings.Contains(statusText(p), "no connection from data to risk") {
			t.Errorf("status: %+v", p.Status)
		}
	})

	e.create(&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "connections"},
		Spec: configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: "namespace-access"},
			Properties: &runtime.RawExtension{Raw: []byte(`{"connections":[{"name":"data-to-risk","from":"data","to":"risk","configs":true}]}`)}}})
	e.reconcile()

	t.Run("then the owner's rule binds what exists", func(t *testing.T) {
		r := role()
		if r == nil {
			t.Fatal("no share Role")
		}
		if strings.Join(r.Rules[0].ResourceNames, ",") != "warehouse-dsn" {
			t.Errorf("rules %+v", r.Rules)
		}
		if got := e.bindings("data-warehouse")[tenancy.ShareRole("risk-scoring")]; got != "vela-project" {
			t.Errorf("bound to %q", got)
		}
	})

	t.Run("and a Config made later is added", func(t *testing.T) {
		e.create(&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "data-warehouse", Name: "warehouse-keys"}})
		e.reconcile()
		if r := role(); r == nil || strings.Join(r.Rules[0].ResourceNames, ",") != "warehouse-dsn,warehouse-keys" {
			t.Errorf("rules %+v", r)
		}
	})

	t.Run("taking the connection away stops the share", func(t *testing.T) {
		_ = e.admin.Delete(ctx, &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "connections"}})
		e.reconcile()
		if role() != nil {
			t.Error("still shared")
		}
	})
}

// statusText is every condition message on a Project.
func statusText(p v1alpha1.Project) string {
	var out []string
	for _, c := range p.Status.Conditions {
		out = append(out, c.Message)
	}
	return strings.Join(out, " | ")
}

func TestPlatformRulesReachTheProjectsThatTakeThem(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.create(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{
			ClusterScopedRules: []string{"payments-crossplane"}, PlatformNamespaceRules: []string{"payments-monitoring"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "batch"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "monitoring"}},
		&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "platform-namespaces"},
			Spec: configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: "platform-namespace-access"},
				Properties: &runtime.RawExtension{Raw: []byte(`{"rules":[{"name":"payments-monitoring","tenants":["acme"],"namespaces":["monitoring"],"configMaps":true}]}`)}}},
	)
	e.reconcile()

	t.Run("the project namespace says who it is and what it took", func(t *testing.T) {
		a := e.namespace("payments-api").Annotations
		if a[accessrules.AnnotationProjectRef] != "payments/api" || a[accessrules.AnnotationTenantChain] != "payments,acme" ||
			a[accessrules.AnnotationClusterScopedRules] != "payments-crossplane" || a[accessrules.AnnotationPlatformNamespaceRules] != "payments-monitoring" {
			t.Errorf("annotations %v", a)
		}
		if _, ok := e.namespace("payments-batch").Annotations[accessrules.AnnotationClusterScopedRules]; ok {
			t.Error("batch took nothing")
		}
	})

	t.Run("the hub holds the platform rule as RBAC", func(t *testing.T) {
		if got := e.bindings("monitoring")[tenancy.PlatformRole("payments-api")]; got != "vela-project" {
			t.Errorf("bound to %q", got)
		}
		if _, ok := e.bindings("monitoring")[tenancy.PlatformRole("payments-batch")]; ok {
			t.Error("batch did not take it up")
		}
	})

	t.Run("a cluster-scoped kind is held by the group KubeVela asserts, and goes with the rule", func(t *testing.T) {
		rules := &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "cluster-rules"},
			Spec: configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: "cluster-scoped-access"},
				Properties: &runtime.RawExtension{Raw: []byte(`{"rules":[{"name":"payments-crossplane","tenants":["payments"],"write":[{"kind":"StorageClass.v1.storage.k8s.io","names":["*"]}]},
					{"name":"payments-crossplane-old","tenants":["payments"],"expires":"2020-01-01","read":["Node.v1"]}]}`)}}}
		e.create(rules)
		for i := 0; i < 2; i++ { // and a second pass leaves it alone
			e.reconcile()
			b := &rbacv1.ClusterRoleBinding{}
			if err := e.admin.Get(ctx, client.ObjectKey{Name: tenancy.ClusterScopedRole("payments-api")}, b); err != nil {
				t.Fatal(err)
			}
			if len(b.Subjects) != 1 || b.Subjects[0].Kind != rbacv1.GroupKind || b.Subjects[0].Name != "vela:cluster-scoped:payments-api" {
				t.Errorf("bound to %v", b.Subjects)
			}
			r := &rbacv1.ClusterRole{}
			if err := e.admin.Get(ctx, client.ObjectKey{Name: b.RoleRef.Name}, r); err != nil || len(r.Rules) != 1 || r.Rules[0].Resources[0] != "storageclasses" {
				t.Errorf("role %v: %v", r.Rules, err)
			}
			if i == 0 {
				if err := e.admin.Get(ctx, client.ObjectKey{Name: tenancy.ClusterScopedRole("payments-batch")}, b); !apierrors.IsNotFound(err) {
					t.Errorf("batch took nothing: %v", err)
				}
			}
		}
		if err := e.admin.Delete(ctx, rules); err != nil {
			t.Fatal(err)
		}
		e.reconcile()
		if err := e.admin.Get(ctx, client.ObjectKey{Name: tenancy.ClusterScopedRole("payments-api")}, &rbacv1.ClusterRoleBinding{}); !apierrors.IsNotFound(err) {
			t.Errorf("still bound: %v", err)
		}
	})

	t.Run("nobody else writes those annotations", func(t *testing.T) {
		refused(t, "a hub admin widens a project's rules", "tenant.oam.dev annotations", func() error {
			ns := e.namespace("payments-batch")
			if ns.Annotations == nil {
				ns.Annotations = map[string]string{}
			}
			ns.Annotations[accessrules.AnnotationClusterScopedRules] = "payments-crossplane"
			return e.as("hub", "system:masters").Update(ctx, ns)
		})
	})

	t.Run("taking the rule up again from the Project", func(t *testing.T) {
		var p v1alpha1.Project
		_ = e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-payments", Name: "api"}, &p)
		p.Spec.PlatformNamespaceRules = nil
		if err := e.admin.Update(ctx, &p); err != nil {
			t.Fatal(err)
		}
		e.reconcile()
		if _, ok := e.bindings("monitoring")[tenancy.PlatformRole("payments-api")]; ok {
			t.Error("still bound")
		}
		if _, ok := e.namespace("payments-api").Annotations[accessrules.AnnotationPlatformNamespaceRules]; ok {
			t.Error("still annotated")
		}
	})
}
