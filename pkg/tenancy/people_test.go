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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func subject(t *testing.T, v string) rbacv1.Subject {
	t.Helper()
	s, err := ParseSubject(v)
	require.NoError(t, err)
	return s
}

func TestSubjectsAsPeopleWriteThem(t *testing.T) {
	for v, want := range map[string]string{"ann": "user:ann", "user:ann": "user:ann", "oidc:ann@acme.com": "user:oidc:ann@acme.com", "user:group:x": "user:group:x",
		"group:leads": "group:leads", "serviceaccount:ci/deployer": "serviceaccount:ci/deployer"} {
		require.Equal(t, want, SubjectRef(subject(t, v)), v)
	}
	for _, v := range []string{"", "group:", "user:", "serviceaccount:ci", "serviceaccount:/x"} {
		_, err := ParseSubject(v)
		require.Error(t, err, v)
	}
	require.Empty(t, subject(t, "serviceaccount:ci/deployer").APIGroup, "Kubernetes refuses a group on one")
}

func TestMembersAreAddedAndRemoved(t *testing.T) {
	ann, leads := subject(t, "ann"), subject(t, "group:leads")
	was := []v1alpha1.Member{{Subject: leads, Role: "viewer"}}
	m := AddMember(was, ann, "developer")
	require.Equal(t, []v1alpha1.Member{{Subject: leads, Role: "viewer"}, {Subject: ann, Role: "developer"}}, m)
	require.Equal(t, m, AddMember(m, ann, "developer"), "once is enough")
	m = AddMember(m, ann, "", "admin")
	require.Equal(t, v1alpha1.Member{Subject: ann, Role: "developer", Assume: []v1alpha1.ProjectRole{"admin"}}, m[1])
	m = AddMember(m, ann, "operator", "admin")
	require.Len(t, m, 3, "another role is another entry")
	require.Len(t, was, 1, "what was given is left as it was")

	left, had := RemoveMember(m, ann, "developer")
	require.True(t, had)
	require.Equal(t, v1alpha1.Member{Subject: ann, Assume: []v1alpha1.ProjectRole{"admin"}}, left[1], "and keeps what she may assume")
	left, had = RemoveMember(left, ann, "admin")
	require.True(t, had)
	require.Equal(t, []v1alpha1.Member{{Subject: leads, Role: "viewer"}, {Subject: ann, Role: "operator"}}, left)
	left, had = RemoveMember(left, ann)
	require.True(t, had)
	require.Equal(t, was, left)
	_, had = RemoveMember(left, ann)
	require.False(t, had)
	_, had = RemoveMember(left, leads, "admin")
	require.False(t, had)
}

func TestTheRolesSomebodyHoldsAreSet(t *testing.T) {
	ann := subject(t, "ann")
	among := []v1alpha1.ProjectRole{"admin", "developer", "viewer"}
	m := SetHeld([]v1alpha1.Member{{Subject: ann, Role: "developer", Assume: []v1alpha1.ProjectRole{"admin"}}, {Subject: ann, Role: "operator"}}, ann, among, []v1alpha1.ProjectRole{"viewer"})
	require.Equal(t, []v1alpha1.Member{{Subject: ann, Assume: []v1alpha1.ProjectRole{"admin"}}, {Subject: ann, Role: "operator"}, {Subject: ann, Role: "viewer"}}, m)
}

func TestEverybodyWithARoleInAProject(t *testing.T) {
	ann, bob, leads, ci := subject(t, "ann"), subject(t, "bob"), subject(t, "group:leads"), subject(t, "serviceaccount:ci/deployer")
	p := &v1alpha1.Project{Spec: v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Subject: ann, Role: "developer", Assume: []v1alpha1.ProjectRole{"admin"}}, {Subject: ci, Role: "developer"}}}}
	tenant := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Admins: []v1alpha1.TenantAdmin{{Subject: leads}, {Subject: bob, Assume: true}},
		Members: []v1alpha1.Member{{Subject: bob, Role: "viewer"}}}}
	require.Equal(t, []Person{
		{Subject: ann, Holds: "developer", Assumes: []v1alpha1.ProjectRole{"admin"}},
		{Subject: ci, Holds: "developer"},
		{Subject: leads, Holds: "admin", Tenant: "payments"},
		{Subject: bob, Assumes: []v1alpha1.ProjectRole{"admin"}, Tenant: "payments"},
		{Subject: bob, Holds: "viewer", Tenant: "payments"},
	}, People(p, []*v1alpha1.Tenant{tenant}))

	no := false
	tenant.Spec.StandingGrants = &no
	got := People(p, []*v1alpha1.Tenant{tenant})
	require.Equal(t, Person{Subject: ann, Assumes: []v1alpha1.ProjectRole{"admin", "developer"}}, got[0])
	require.Equal(t, v1alpha1.ProjectRole("developer"), got[1].Holds, "a machine keeps its role")
	require.Equal(t, v1alpha1.ProjectRole("admin"), got[2].Holds, "and a Tenant's admins theirs")
}

func TestATenantsAdmins(t *testing.T) {
	ann, leads := subject(t, "ann"), subject(t, "group:leads")
	a := AddAdmin(nil, ann, true)
	a = AddAdmin(a, leads, false)
	require.Equal(t, []v1alpha1.TenantAdmin{{Subject: ann, Assume: true}, {Subject: leads}}, a)
	require.Equal(t, a, AddAdmin(a, ann, false), "nobody is made a standing admin by being added again")
	left, had := RemoveAdmin(a, ann)
	require.True(t, had)
	require.Equal(t, []v1alpha1.TenantAdmin{{Subject: leads}}, left)
	require.Len(t, a, 2)
	_, had = RemoveAdmin(left, ann)
	require.False(t, had)
}
