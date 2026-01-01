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
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func TestRenameKeepsPeopleInUntilItIsFinished(t *testing.T) {
	names := map[string]string{"ann": "oidc:ann", "bob": "oidc:bob"}
	user := func(n string) rbacv1.Subject {
		return rbacv1.Subject{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: n}
	}
	leads := rbacv1.Subject{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "ann"}
	who := func(in []rbacv1.Subject) (out []string) {
		for _, s := range in {
			out = append(out, s.Kind[:1]+":"+s.Name)
		}
		return out
	}
	rename := func(o any, finish bool) bool {
		t.Helper()
		var changed bool
		var err error
		switch x := o.(type) {
		case *v1alpha1.Tenant:
			changed, err = Rename(x, names, finish)
		case *v1alpha1.Project:
			changed, err = Rename(x, names, finish)
		case *accessv1alpha1.AccessRole:
			changed, err = Rename(x, names, finish)
		}
		require.NoError(t, err)
		return changed
	}

	tenant := &v1alpha1.Tenant{Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: user("ann"), Assume: true}, {Subject: leads}},
		ProjectRoles: map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{"admin": {Sessions: &v1alpha1.SessionLimits{Approval: &v1alpha1.SessionApproval{
			Approvers: v1alpha1.SessionApprovers{Subjects: []rbacv1.Subject{user("bob")}}}}}}}}
	approvers := func() []string { return who(tenant.Spec.ProjectRoles["admin"].Sessions.Approval.Approvers.Subjects) }
	require.True(t, rename(tenant, false))
	require.Equal(t, []v1alpha1.TenantAdmin{{Subject: user("ann"), Assume: true}, {Subject: user("oidc:ann"), Assume: true}, {Subject: leads}}, tenant.Spec.Admins)
	require.Equal(t, []string{"U:bob", "U:oidc:bob"}, approvers())
	require.False(t, rename(tenant, false), "a second run changes nothing")
	require.True(t, rename(tenant, true))
	require.Equal(t, []v1alpha1.TenantAdmin{{Subject: user("oidc:ann"), Assume: true}, {Subject: leads}}, tenant.Spec.Admins)
	require.Equal(t, []string{"U:oidc:bob"}, approvers())

	project := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{AnnotationVelaUXMemberRoles: `{"ann":["deployer"],"cat":["x"]}`}},
		Spec: v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Role: "developer", Subject: user("ann")}, {Role: "viewer", Subject: user("bob")}, {Role: "admin", Subject: user("oidc:bob")}}}}
	require.True(t, rename(project, false))
	require.Len(t, project.Spec.Members, 5, "a new name with another role has the old one's too")
	require.JSONEq(t, `{"ann":["deployer"],"oidc:ann":["deployer"],"cat":["x"]}`, project.Annotations[AnnotationVelaUXMemberRoles])
	require.True(t, rename(project, true))
	require.Len(t, project.Spec.Members, 3)
	require.JSONEq(t, `{"oidc:ann":["deployer"],"cat":["x"]}`, project.Annotations[AnnotationVelaUXMemberRoles])

	role := &accessv1alpha1.AccessRole{Spec: accessv1alpha1.AccessRoleSpec{AssumableBy: []rbacv1.Subject{user("ann")}, ExemptionApprovers: []rbacv1.Subject{user("cat")},
		RequireApproval: &accessv1alpha1.Approval{Approvers: []rbacv1.Subject{user("bob")}}}}
	require.False(t, rename(role, true), "one whose new name is not there yet stays")
	require.True(t, rename(role, false))
	require.Equal(t, []string{"U:ann", "U:oidc:ann"}, who(role.Spec.AssumableBy))
	require.Equal(t, []string{"U:bob", "U:oidc:bob"}, who(role.Spec.RequireApproval.Approvers))
	require.Equal(t, []string{"U:cat"}, who(role.Spec.ExemptionApprovers))

	managed := &accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{LabelManaged: "true"}}, Spec: accessv1alpha1.AccessRoleSpec{AssumableBy: []rbacv1.Subject{user("ann")}}}
	require.False(t, rename(managed, false), "one KubeVela writes follows the Tenant")
}
