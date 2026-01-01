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
package access

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestAHubRolesGrantsAreHeldWhereItSays(t *testing.T) {
	ctx := context.Background()
	c := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	r := &Roles{Client: c, SystemNamespace: "vela-system"}
	role := &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "publisher"},
		Spec: accessv1alpha1.AccessRoleSpec{Grants: []string{"one", "two"}, AssumableBy: []rbacv1.Subject{{Kind: rbacv1.UserKind, Name: "ann"}}}}
	require.NoError(t, c.Create(ctx, role))
	held := func() (hub, namespace []string) {
		_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(role)})
		require.NoError(t, err)
		var crbs rbacv1.ClusterRoleBindingList
		require.NoError(t, c.List(ctx, &crbs))
		for _, b := range crbs.Items {
			hub = append(hub, b.RoleRef.Name)
		}
		var rbs rbacv1.RoleBindingList
		require.NoError(t, c.List(ctx, &rbs))
		for _, b := range rbs.Items {
			if b.RoleRef.Kind == "ClusterRole" {
				require.Equal(t, "vela-system", b.Namespace)
				require.Equal(t, []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: "vela-system", Name: "vela-role-publisher"}}, b.Subjects)
				namespace = append(namespace, b.RoleRef.Name)
			}
		}
		return hub, namespace
	}
	change := func(f func(*accessv1alpha1.AccessRoleSpec)) {
		require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(role), role))
		f(&role.Spec)
		require.NoError(t, c.Update(ctx, role))
	}
	hub, ns := held()
	require.Equal(t, []string{"one", "two"}, hub, "across the hub when it says nothing")
	require.Empty(t, ns)

	change(func(s *accessv1alpha1.AccessRoleSpec) { s.GrantScope = accessv1alpha1.GrantScopeNamespace })
	hub, ns = held()
	require.Empty(t, hub, "nothing across the hub is left behind")
	require.Equal(t, []string{"one", "two"}, ns)

	change(func(s *accessv1alpha1.AccessRoleSpec) { s.Grants = []string{"two"} })
	hub, ns = held()
	require.Empty(t, hub)
	require.Equal(t, []string{"two"}, ns, "a grant taken out goes")

	change(func(s *accessv1alpha1.AccessRoleSpec) { s.GrantScope = accessv1alpha1.GrantScopeHub })
	hub, ns = held()
	require.Equal(t, []string{"two"}, hub)
	require.Empty(t, ns)
}
