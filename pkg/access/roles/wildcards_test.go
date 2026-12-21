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

package roles

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestWildcardHoldersAreEveryBindingToAWildcardOnKubeVela(t *testing.T) {
	role := func(name string, rules ...rbacv1.PolicyRule) *rbacv1.ClusterRole {
		return &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: name}, Rules: rules}
	}
	ref := func(name string) rbacv1.RoleRef {
		return rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: name}
	}
	c := fake.NewClientBuilder().WithScheme(scheme.Scheme).WithObjects(
		role("cluster-admin", rbacv1.PolicyRule{Verbs: []string{"*"}, APIGroups: []string{"*"}, Resources: []string{"*"}}),
		role("sessions", rbacv1.PolicyRule{Verbs: []string{"*"}, APIGroups: []string{"access.oam.dev"}, Resources: []string{"*"}}),
		role("reader", rbacv1.PolicyRule{Verbs: []string{"get", "list"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"*"}}),
		role("system:controller:gc", rbacv1.PolicyRule{Verbs: []string{"*"}, APIGroups: []string{"*"}, Resources: []string{"*"}}),
		role("one-def", rbacv1.PolicyRule{Verbs: []string{"use"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"componentdefinitions"}, ResourceNames: []string{"webservice"}}),
		role("pods", rbacv1.PolicyRule{Verbs: []string{"*"}, APIGroups: []string{""}, Resources: []string{"pods"}}),
		role("unbound", rbacv1.PolicyRule{Verbs: []string{"*"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"*"}}),
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "admins"}, RoleRef: ref("cluster-admin"),
			Subjects: []rbacv1.Subject{{Kind: rbacv1.GroupKind, Name: "platform"}}},
		&rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "s", Namespace: "shop"}, RoleRef: ref("sessions"),
			Subjects: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: "shop", Name: "bot"}}},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "d"}, RoleRef: ref("one-def"),
			Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, Name: "ann"}}},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "r"}, RoleRef: ref("reader"),
			Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, Name: "cat"}}},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "gc"}, RoleRef: ref("system:controller:gc"),
			Subjects: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: "kube-system", Name: "gc"}}},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "p"}, RoleRef: ref("pods"),
			Subjects: []rbacv1.Subject{{Kind: rbacv1.UserKind, Name: "bob"}}},
	).Build()
	got, err := WildcardHolders(context.Background(), c)
	require.NoError(t, err)
	require.Equal(t, []Wildcard{
		{Role: "cluster-admin", Holders: []string{"group platform (cluster-wide)"}},
		{Role: "sessions", Holders: []string{"serviceaccount shop/bot (in shop)"}},
	}, got)
}
