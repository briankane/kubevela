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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// A move that would cut what a project has is refused, and one that fits later goes through.
func TestAMoveThatDoesNotFitIsRefused(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.reconcile()
	e.create(role("vela:definitions:standard"), role("vela:definitions:category:database"))
	both := []v1alpha1.TenantAdmin{{Subject: group("both")}}
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "shop"}, Spec: v1alpha1.TenantSpec{Admins: both}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "risk"}, Spec: v1alpha1.TenantSpec{Admins: both, Ceiling: []string{"vela:definitions:standard"}}})
	e.reconcile()
	e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "web"}, Spec: v1alpha1.ProjectSpec{Grants: []string{"vela:definitions:category:database"}}})
	e.reconcile()
	before := e.bindings("shop-web")

	c := e.as("bo", "both")
	move := func() *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "web", Annotations: map[string]string{tenancy.AnnotationMovedFrom: "shop"}},
			Spec: v1alpha1.ProjectSpec{Namespace: "shop-web", Grants: []string{"vela:definitions:category:database"}}}
	}
	eventually(t, "an admin of both writes the move", func() error { return c.Create(ctx, move()) })
	e.reconcile()
	e.reconcile()
	in := e.project("risk/web")
	ready := findCondition(in.Status.Conditions, "Ready")
	require.NotNil(t, ready)
	require.Equal(t, tenancy.ReasonMoveRefused, ready.Reason)
	require.Contains(t, ready.Message, "vela:definitions:category:database")
	require.Empty(t, in.Status.Namespace)
	old := e.project("shop/web")
	require.Nil(t, old.DeletionTimestamp)
	require.Equal(t, "shop-web", old.Status.Namespace)
	require.Equal(t, before, e.bindings("shop-web"), "nobody loses or gains anything")

	// What the old Tenant withholds as well is no reason to stay.
	e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-shop", Name: "odd"}, Spec: v1alpha1.ProjectSpec{Grants: []string{"vela:definitions:nosuch"}}})
	e.reconcile()
	require.NoError(t, c.Create(ctx, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "odd", Annotations: map[string]string{tenancy.AnnotationMovedFrom: "shop"}},
		Spec: v1alpha1.ProjectSpec{Namespace: "shop-odd", Grants: []string{"vela:definitions:nosuch"}}}))
	e.reconcile()
	require.Equal(t, "shop-odd", e.project("risk/odd").Status.Namespace, "%+v", e.project("risk/odd").Status)

	// Taking the refused one back leaves the project as it was.
	require.NoError(t, c.Delete(ctx, in))
	e.reconcile()
	require.Error(t, e.admin.Get(ctx, client.ObjectKeyFromObject(in), &v1alpha1.Project{}))
	require.Equal(t, "shop-web", e.project("shop/web").Status.Namespace)
	require.Equal(t, before, e.bindings("shop-web"))

	require.NoError(t, c.Create(ctx, move()))
	e.reconcile()
	risk := &v1alpha1.Tenant{}
	require.NoError(t, e.admin.Get(ctx, client.ObjectKey{Name: "risk"}, risk))
	risk.Spec.Ceiling = append(risk.Spec.Ceiling, "vela:definitions:category:database")
	require.NoError(t, e.admin.Update(ctx, risk))
	e.reconcile()
	e.reconcile()
	require.Equal(t, "shop-web", e.project("risk/web").Status.Namespace, "%+v", e.project("risk/web").Status)
	require.True(t, findCondition(e.project("risk/web").Status.Conditions, "Ready").Status == metav1.ConditionTrue)
}
