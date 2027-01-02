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
	"time"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func tenantOf(name, parent, admins string) *v1alpha1.Tenant {
	return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{Parent: parent,
		Admins: []v1alpha1.TenantAdmin{{Subject: group(admins)}}}}
}

func secretIn(tenant string) *corev1.Secret {
	return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: tenancy.TenantNamespace(tenant), Name: "db"}, StringData: map[string]string{"password": "x"}}
}

// remove deletes a Tenant and reconciles until it is gone.
func (e *env) remove(name string) {
	e.t.Helper()
	ctx := context.Background()
	if err := e.admin.Delete(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}}); err != nil {
		e.t.Fatal(err)
	}
	e.reconcile()
	if err := e.admin.Get(ctx, client.ObjectKey{Name: name}, &v1alpha1.Tenant{}); !apierrors.IsNotFound(err) {
		e.t.Fatalf("Tenant %s is still there: %v", name, err)
	}
}

func setLabel(ctx context.Context, c client.Client, ns *corev1.Namespace, key, value string, opts ...client.PatchOption) error {
	patch := `{"metadata":{"labels":{"` + key + `":"` + value + `"}}}`
	if value == "" {
		patch = `{"metadata":{"labels":{"` + key + `":null}}}`
	}
	return c.Patch(ctx, ns.DeepCopy(), client.RawPatch("application/merge-patch+json", []byte(patch)), opts...)
}

func TestARemovedTenantsNameIsNotTaken(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	namespaces := &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "namespaces"}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"*"}, APIGroups: []string{""}, Resources: []string{"namespaces"}}}}
	hub := &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "hub"}, Rules: []rbacv1.PolicyRule{
		{Verbs: []string{"*"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"tenants"}}, namespaces.Rules[0]}}
	bind := func(role, g string) *rbacv1.ClusterRoleBinding {
		return &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: role}, Subjects: []rbacv1.Subject{group(g)},
			RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: role}}
	}
	e.create(namespaces, hub, bind("namespaces", "ops"), bind("hub", "hub-admins"))
	e.create(tenantOf("bank", "", "bank-leads"), tenantOf("shop", "", "shop-leads"), tenantOf("cards", "bank", "cards-leads"),
		tenantOf("loans", "bank", "loans-leads"), tenantOf("gone", "", "gone-leads"))
	e.reconcile()
	e.create(secretIn("cards"), secretIn("loans"), secretIn("gone"))
	hubAdmin, shop := e.as("hal", "hub-admins"), e.as("sue", "shop-leads")

	e.remove("cards")
	held := e.namespace("vela-tenant-cards")
	if held.Labels[tenancy.LabelRetired] != "true" {
		t.Errorf("a removed Tenant's namespace is marked retired: %v", held.Labels)
	}
	if got := e.bindings(held.Name); len(got) != 0 {
		t.Errorf("nobody is bound in a removed Tenant's namespace: %v", got)
	}

	for who, c := range map[string]client.Client{"another Tenant's admin": shop, "a hub admin": hubAdmin, "KubeVela itself": e.admin} {
		parent := ""
		if c == shop {
			parent = "shop"
		}
		refused(t, who+" taking the name", "vela-tenant-cards still holds", func() error {
			return c.Create(ctx, tenantOf("cards", parent, "shop-leads"), client.DryRunAll)
		})
	}
	if err := shop.Create(ctx, tenantOf("gifts", "shop", "shop-leads")); err != nil {
		t.Errorf("a new name is free: %v", err)
	}

	t.Run("only a hub admin clears it", func(t *testing.T) {
		// Nobody guards this label, so nothing rests on it.
		eventually(t, "taking off the label that names its Tenant", func() error {
			return setLabel(ctx, e.as("oli", "ops"), held, tenancy.LabelTenantNamespace, "")
		})
		time.Sleep(time.Second)
		for i := 0; i < 5; i++ {
			if err := shop.Create(ctx, tenantOf("cards", "shop", "shop-leads"), client.DryRunAll); err == nil {
				t.Fatal("the name is free without tenant.oam.dev/tenant-namespace")
			}
			time.Sleep(200 * time.Millisecond)
		}
		refused(t, "somebody who may only write namespaces", "tenant.oam.dev/retired", func() error {
			return setLabel(ctx, e.as("oli", "ops"), held, tenancy.LabelRetired, "false", client.DryRunAll)
		})
		refused(t, "a hub admin taking the label off", "tenant.oam.dev/retired", func() error {
			return setLabel(ctx, hubAdmin, held, tenancy.LabelRetired, "", client.DryRunAll)
		})
		refused(t, "a hub admin changing another of the labels", "tenant.oam.dev/retired", func() error {
			return setLabel(ctx, hubAdmin, held, tenancy.LabelTenant, "shop", client.DryRunAll)
		})
		refused(t, "a hub admin retiring a Tenant's namespace", "tenant.oam.dev/retired", func() error {
			return setLabel(ctx, hubAdmin, e.namespace("vela-tenant-shop"), tenancy.LabelRetired, "true", client.DryRunAll)
		})
		eventually(t, "a hub admin clearing the name", func() error { return setLabel(ctx, hubAdmin, held, tenancy.LabelRetired, "false") })
		e.reconcile()
		if got := e.namespace(held.Name).Labels[tenancy.LabelRetired]; got != "false" {
			t.Errorf("a cleared name stays clear: %q", got)
		}
		eventually(t, "taking a cleared name", func() error { return hubAdmin.Create(ctx, tenantOf("cards", "bank", "new-leads")) })
		e.reconcile()
		if _, ok := e.namespace(held.Name).Labels[tenancy.LabelRetired]; ok {
			t.Error("the label goes once a Tenant has the namespace")
		}
		if got := e.bindings(held.Name); !strings.Contains(strings.Join(values(got), ","), "new-leads") {
			t.Errorf("its admins are bound: %v", got)
		}
		if err := e.admin.Get(ctx, client.ObjectKeyFromObject(secretIn("cards")), &corev1.Secret{}); err != nil {
			t.Errorf("what was in it is kept: %v", err)
		}
		e.remove("cards")
		if got := e.namespace(held.Name).Labels[tenancy.LabelRetired]; got != "true" {
			t.Errorf("removed again, it is retired again: %q", got)
		}
	})

	t.Run("removed without its finalizer", func(t *testing.T) {
		loans := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "loans"}}
		if err := e.admin.Patch(ctx, loans, client.RawPatch("application/merge-patch+json", []byte(`{"metadata":{"finalizers":null}}`))); err != nil {
			t.Fatal(err)
		}
		if err := e.admin.Delete(ctx, loans); err != nil {
			t.Fatal(err)
		}
		e.create(tenancy.TenantNamespaceObject("early"))
		e.reconcile()
		if got := e.namespace("vela-tenant-loans").Labels[tenancy.LabelRetired]; got != "true" {
			t.Errorf("it is retired all the same: %q", got)
		}
		if _, ok := e.namespace("vela-tenant-early").Labels[tenancy.LabelRetired]; ok {
			t.Error("a namespace made ahead of its Tenant is not retired")
		}
		e.create(tenantOf("early", "", "early-leads"))
	})

	t.Run("deleted with its namespace", func(t *testing.T) {
		if err := e.admin.Patch(ctx, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "gone"}},
			client.RawPatch("application/merge-patch+json", []byte(`{"spec":{"deletionPolicy":"Delete"}}`))); err != nil {
			t.Fatal(err)
		}
		e.remove("gone")
		// No namespace controller runs here, so it stays terminating.
		if e.namespace("vela-tenant-gone").DeletionTimestamp == nil {
			t.Error("Delete deletes the namespace")
		}
		refused(t, "taking the name while the namespace is going", "vela-tenant-gone still holds", func() error {
			return hubAdmin.Create(ctx, tenantOf("gone", "", "gone-leads"), client.DryRunAll)
		})
	})
}

// A Tenant that got past admission, as before the policy is written, gets nothing in a retired namespace.
func TestATenantGetsNothingInARetiredNamespace(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.r.Exempt = nil
	e.create(tenantOf("cards", "", "cards-leads"), tenantOf("bank", "", "bank-leads"))
	e.reconcile()
	e.create(secretIn("cards"))
	e.remove("cards")

	again := tenantOf("cards", "bank", "other-leads")
	again.Spec.DeletionPolicy = v1alpha1.DeletionPolicyDelete
	e.create(again, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-cards", Name: "api"}})
	setup := &Setup{Client: e.admin}
	pass := func() {
		e.reconcile()
		if _, err := setup.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Name: "cards"}}); err != nil {
			t.Fatal(err)
		}
	}
	pass()
	if got := e.bindings("vela-tenant-cards"); len(got) != 0 {
		t.Errorf("nobody is bound in it: %v", got)
	}
	if err := e.admin.Get(ctx, client.ObjectKey{Name: "cards-api"}, &corev1.Namespace{}); !apierrors.IsNotFound(err) {
		t.Errorf("its projects get no namespace: %v", err)
	}
	var cards v1alpha1.Tenant
	if err := e.admin.Get(ctx, client.ObjectKey{Name: "cards"}, &cards); err != nil {
		t.Fatal(err)
	}
	if c := findCondition(cards.Status.Conditions, "Ready"); c == nil || c.Status != metav1.ConditionFalse || c.Reason != "NamespaceRetired" || !strings.Contains(c.Message, "tenant.oam.dev/retired=false") {
		t.Errorf("it says why, and what a hub admin does: %+v", c)
	}
	if err := e.admin.Delete(ctx, e.project("cards/api")); err != nil {
		t.Fatal(err)
	}
	e.remove("cards")
	if ns := e.namespace("vela-tenant-cards"); ns.DeletionTimestamp != nil || ns.Labels[tenancy.LabelRetired] != "true" {
		t.Errorf("removing it leaves the namespace, which it never had, whatever its deletionPolicy: %v %v", ns.DeletionTimestamp, ns.Labels)
	}
}

func values(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}
