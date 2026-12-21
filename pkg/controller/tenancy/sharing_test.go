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

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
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
