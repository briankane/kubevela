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
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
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
