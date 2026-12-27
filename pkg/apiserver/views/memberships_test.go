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
package views_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	authenticationv1 "k8s.io/api/authentication/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestMembershipSaysNothingOfWhatSomebodyIsNotIn(t *testing.T) {
	user := func(n string) rbacv1.Subject {
		return rbacv1.Subject{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: n}
	}
	bad := []metav1.Condition{{Type: "Ready", Status: metav1.ConditionFalse, Reason: "CeilingViolated", Message: "retail's business"}}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "retail", Annotations: map[string]string{"tenant.oam.dev/alias": "Retail"}}, Status: v1alpha1.TenantStatus{Conditions: bad, Projects: []string{"plans", "shop"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-retail", Name: "plans"}, Spec: v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Subject: user("ann"), Role: "admin"}}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-retail", Name: "shop"}, Spec: v1alpha1.ProjectSpec{Description: "Sells", Members: []v1alpha1.Member{{Subject: user("bob"), Role: "developer"}}},
			Status: v1alpha1.ProjectStatus{Destinations: []string{"local/retail-shop"}, Environments: []v1alpha1.EnvironmentStatus{{Name: "default", Namespace: "retail-shop"}}}},
	).Build()
	got, err := (&views.Members{Client: c}).Of(context.Background(), authenticationv1.UserInfo{Username: "bob"})
	require.NoError(t, err)
	alias := got.Status.Tenants[0].Alias
	require.Equal(t, api.MembershipStatus{
		Tenants: []api.TenantMembership{{Name: "retail", Alias: alias, Projects: []string{"shop"}}},
		Projects: []api.ProjectMembership{{Tenant: "retail", Name: "shop", Description: "Sells", Namespace: "retail-shop", Status: "Pending", Roles: []string{"developer"},
			Environments: map[string]string{"default": "retail-shop"}, Destinations: []string{"local/retail-shop"}}},
	}, got.Status)
	got, err = (&views.Members{Client: c}).Of(context.Background(), authenticationv1.UserInfo{Username: "eve"})
	require.NoError(t, err)
	require.Empty(t, got.Status)
}
