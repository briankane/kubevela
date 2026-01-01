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
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func TestAnAdoptedNamespaceIsLeftAlone(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	owned := map[string]string{"app.kubernetes.io/managed-by": "terraform"}
	e.create(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "migrated"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "shop-prod-eu", Labels: owned, Annotations: map[string]string{"owner": "tf"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "shop-dev"}},
	)
	before := e.namespace("shop-prod-eu")
	e.create(
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-migrated", Name: "orders"}, Spec: v1alpha1.ProjectSpec{Namespace: "shop-prod-eu"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-migrated", Name: "dev"}, Spec: v1alpha1.ProjectSpec{Namespace: "shop-dev",
			Adoption: &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: []string{tenancy.LabelTenant}}}}},
	)
	e.reconcile()

	t.Run("held, bound, and not written", func(t *testing.T) {
		if p := e.project("migrated/orders"); p.Status.Phase != v1alpha1.NamespaceReady || p.Status.Namespace != "shop-prod-eu" {
			t.Errorf("status %+v", p.Status)
		}
		if len(e.bindings("shop-prod-eu")) == 0 {
			t.Error("the project's bindings are written in it")
		}
		after := e.namespace("shop-prod-eu")
		if after.ResourceVersion != before.ResourceVersion || !reflect.DeepEqual(after.Labels, before.Labels) {
			t.Errorf("the namespace was written: %v %v", after.Labels, after.Annotations)
		}
	})

	t.Run("adoption.write lets the listed keys through, only them", func(t *testing.T) {
		ns := e.namespace("shop-dev")
		if ns.Labels[tenancy.LabelTenant] != "migrated" {
			t.Errorf("labels %v", ns.Labels)
		}
		if len(ns.Annotations) != 0 {
			t.Errorf("annotations were not listed: %v", ns.Annotations)
		}
	})

	t.Run("a later Project naming the namespace is a conflict", func(t *testing.T) {
		time.Sleep(time.Second) // creation timestamps are to the second
		e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "risk"}},
			&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "orders"}, Spec: v1alpha1.ProjectSpec{Namespace: "shop-prod-eu"}})
		e.reconcile()
		if p := e.project("risk/orders"); p.Status.Phase != v1alpha1.NamespaceConflict || p.Status.Namespace != "" {
			t.Errorf("status %+v", p.Status)
		}
		if p := e.project("migrated/orders"); p.Status.Phase != v1alpha1.NamespaceReady {
			t.Errorf("the holder keeps it: %+v", p.Status)
		}
		_ = e.admin.Delete(ctx, e.project("risk/orders"))
		e.reconcile()
	})

	t.Run("retiring it is recorded on the Tenant, not the namespace", func(t *testing.T) {
		if err := e.admin.Delete(ctx, e.project("migrated/orders")); err != nil {
			t.Fatal(err)
		}
		e.reconcile()
		var tn v1alpha1.Tenant
		_ = e.admin.Get(ctx, client.ObjectKey{Name: "migrated"}, &tn)
		if !slices.Contains(tn.Status.Retired, "shop-prod-eu") {
			t.Errorf("retired %v", tn.Status.Retired)
		}
		if after := e.namespace("shop-prod-eu"); after.ResourceVersion != before.ResourceVersion {
			t.Errorf("the namespace was written on retiring: %v", after.Labels)
		}
		if len(e.bindings("shop-prod-eu")) != 0 {
			t.Error("bindings left behind")
		}
		m, _ := tenancy.Lookup(ctx, e.admin, "shop-prod-eu")
		if !m.Retired {
			t.Error("Lookup reads it as retired")
		}
	})

	t.Run("adopting it again releases the hold", func(t *testing.T) {
		e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-migrated", Name: "orders"}, Spec: v1alpha1.ProjectSpec{Namespace: "shop-prod-eu"}})
		e.reconcile()
		var tn v1alpha1.Tenant
		_ = e.admin.Get(ctx, client.ObjectKey{Name: "migrated"}, &tn)
		if slices.Contains(tn.Status.Retired, "shop-prod-eu") {
			t.Errorf("still retired %v", tn.Status.Retired)
		}
		if p := e.project("migrated/orders"); p.Status.Phase != v1alpha1.NamespaceReady {
			t.Errorf("status %+v", p.Status)
		}
	})
}

func TestATenantKeepsItsSharedObjectsInAnExistingNamespace(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	tenant := func(name string) *v1alpha1.Tenant {
		var tn v1alpha1.Tenant
		if err := e.admin.Get(ctx, client.ObjectKey{Name: name}, &tn); err != nil {
			t.Fatal(err)
		}
		return &tn
	}
	e.create(
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "shop"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "shop"}, Spec: v1alpha1.TenantSpec{Namespace: "shop", DeletionPolicy: v1alpha1.DeletionPolicyDelete}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "plain"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "early"}, Spec: v1alpha1.TenantSpec{Namespace: "not-there"}},
	)
	before := e.namespace("shop")
	e.reconcile()
	e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "home"}, Spec: v1alpha1.ProjectSpec{Namespace: "shop"}})
	e.reconcile()

	t.Run("claimed, shared with its own Project, and reported", func(t *testing.T) {
		tn := tenant("shop")
		if tn.Status.Namespace != "shop" {
			t.Errorf("status.namespace %q", tn.Status.Namespace)
		}
		if c := findCondition(tn.Status.Conditions, "SharedWithProject"); c == nil || c.Status != metav1.ConditionTrue || !strings.Contains(c.Message, "shop/home") {
			t.Errorf("SharedWithProject %+v", c)
		}
		if p := e.project("shop/home"); p.Status.Phase != v1alpha1.NamespaceReady {
			t.Errorf("project %+v", p.Status)
		}
		if after := e.namespace("shop"); after.ResourceVersion != before.ResourceVersion {
			t.Errorf("the namespace was written: %v", after.Labels)
		}
	})
	t.Run("without one, the Tenant's own namespace", func(t *testing.T) {
		if ns := tenant("plain").Status.Namespace; ns != "vela-tenant-plain" {
			t.Errorf("status.namespace %q", ns)
		}
	})
	t.Run("a namespace that is not there is not claimed", func(t *testing.T) {
		tn := tenant("early")
		if c := findCondition(tn.Status.Conditions, "NamespaceConflict"); tn.Status.Namespace != "vela-tenant-early" || c == nil || !strings.Contains(c.Message, "does not exist") {
			t.Errorf("%q %+v", tn.Status.Namespace, c)
		}
	})
	t.Run("another Tenant, or its Project, cannot take it", func(t *testing.T) {
		e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "rival"}, Spec: v1alpha1.TenantSpec{Namespace: "shop"}},
			&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vault"}},
			&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "bank"}, Spec: v1alpha1.TenantSpec{Namespace: "vault"}})
		e.reconcile()
		if c := findCondition(tenant("rival").Status.Conditions, "NamespaceConflict"); c == nil || !strings.Contains(c.Message, "Tenant shop") {
			t.Errorf("rival %+v", c)
		}
		e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-rival", Name: "vault"}, Spec: v1alpha1.ProjectSpec{Namespace: "vault"}})
		e.reconcile()
		if p := e.project("rival/vault"); p.Status.Phase != v1alpha1.NamespaceConflict {
			t.Errorf("a Project in a namespace another Tenant claimed: %+v", p.Status)
		}
	})
	t.Run("only a hub admin points a Tenant at an existing namespace", func(t *testing.T) {
		e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "led"}, Spec: v1alpha1.TenantSpec{
			Admins: []v1alpha1.TenantAdmin{{Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: "lee"}}}}},
			&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "led-child"}, Spec: v1alpha1.TenantSpec{Parent: "led"}})
		e.reconcile()
		child := tenant("led-child")
		child.Spec.Namespace = "vault"
		if err := e.as("lee").Update(ctx, child); err == nil || !strings.Contains(err.Error(), "hub admin sets it") {
			t.Errorf("a parent Tenant's admin: %v", err)
		}
		child = tenant("led-child")
		child.Spec.Namespace = "kube-public"
		if err := e.as("root", "system:masters").Update(ctx, child); err == nil || !strings.Contains(err.Error(), "KubeVela's and Kubernetes'") {
			t.Errorf("a reserved namespace: %v", err)
		}
	})
	t.Run("removing the Project under Delete leaves the Tenant its namespace", func(t *testing.T) {
		if err := e.admin.Delete(ctx, e.project("shop/home")); err != nil {
			t.Fatal(err)
		}
		e.reconcile()
		if ns := e.namespace("shop"); ns.DeletionTimestamp != nil {
			t.Error("the Tenant's namespace was deleted with its Project")
		}
		if !slices.Contains(tenant("shop").Status.Retired, "shop") {
			t.Errorf("nothing deploys there with no project: %v", tenant("shop").Status.Retired)
		}
		if c := findCondition(tenant("shop").Status.Conditions, "SharedWithProject"); c != nil {
			t.Errorf("no longer shared: %+v", c)
		}
	})
}

func TestAdoptionWriteTakesWildcards(t *testing.T) {
	ns := &corev1.Namespace{}
	may := func(key string, write ...string) bool {
		return mayLabel(ns, &v1alpha1.Project{Spec: v1alpha1.ProjectSpec{Adoption: &v1alpha1.Adoption{Write: v1alpha1.AdoptionWrite{Labels: write}}}}, key)
	}
	shared := tenancy.LabelProjectPrefix + "shop-web"
	for name, ok := range map[string]bool{
		"each prefix covers its own keys":     may(tenancy.LabelTenant, "tenant.oam.dev/*") && may(shared, "project.tenant.oam.dev/*"),
		"one prefix does not cover the other": !may(shared, "tenant.oam.dev/*") && !may(tenancy.LabelTenant, "project.tenant.oam.dev/*"),
		"an exact key covers itself":          may(tenancy.LabelTenant, tenancy.LabelTenant) && !may(tenancy.LabelProject, tenancy.LabelTenant),
		"nothing listed is nothing written":   !may(tenancy.LabelTenant),
		"part of a name may be fixed as well": may(shared, "project.tenant.oam.dev/shop-*") && !may(shared, "project.tenant.oam.dev/risk-*"),
	} {
		if !ok {
			t.Error(name)
		}
	}
}
