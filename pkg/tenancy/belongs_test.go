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
	"k8s.io/utils/ptr"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func TestWhatSomebodyBelongsTo(t *testing.T) {
	who := func(s string) rbacv1.Subject { return subject(t, s) }
	tenants := map[string]*v1alpha1.Tenant{}
	add := func(name string, spec v1alpha1.TenantSpec) {
		tenants[name] = &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: spec}
	}
	add("acme", v1alpha1.TenantSpec{})
	add("payments", v1alpha1.TenantSpec{Parent: "acme", Admins: []v1alpha1.TenantAdmin{{Subject: who("lead"), Assume: true}}, Members: []v1alpha1.Member{{Subject: who("group:oncall"), Role: "viewer"}}})
	add("cards", v1alpha1.TenantSpec{Parent: "payments", StandingGrants: ptr.To(false)})
	add("retail", v1alpha1.TenantSpec{Parent: "acme"})
	add("lost", v1alpha1.TenantSpec{Parent: "gone", Admins: []v1alpha1.TenantAdmin{{Subject: who("lead")}}})
	var projects []*v1alpha1.Project
	project := func(tenant, name string, members ...v1alpha1.Member) {
		projects = append(projects, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace(tenant), Name: name}, Spec: v1alpha1.ProjectSpec{Members: members}})
	}
	project("retail", "shop", v1alpha1.Member{Subject: who("bob"), Role: "developer"}, v1alpha1.Member{Subject: who("serviceaccount:ci/bot"), Role: "developer"})
	project("retail", "secret-plans")
	project("cards", "issue")
	project("payments", "api", v1alpha1.Member{Subject: who("lead"), Role: "developer"})
	project("lost", "x")

	said := func(user string, groups ...string) []string {
		var out []string
		in, of := Belongs(user, groups, tenants, projects)
		line := func(name string, b Belonging) {
			for _, r := range b.Holds {
				name += " " + r
			}
			for _, r := range b.Assumes {
				name += " (" + r + ")"
			}
			out = append(out, name)
		}
		for _, b := range in {
			line(b.Tenant.Name, b)
		}
		for _, b := range of {
			line(ProjectRef(b.Project), b)
		}
		return out
	}
	require.Equal(t, []string{"acme", "payments (tenant-admin)", "cards (tenant-admin)", "cards/issue (admin)", "payments/api developer (admin)"}, said("lead"),
		"an admin belongs to all below, is told of what is above, and has nothing from a Tenant whose chain is broken")
	require.Equal(t, []string{"acme", "payments viewer", "cards (viewer)", "cards/issue (viewer)", "payments/api viewer"}, said("eve", "oncall"), "where nothing is standing, it is assumed")
	require.Equal(t, []string{"acme", "retail", "retail/shop developer"}, said("bob"), "of one project and no other in its Tenant")
	require.Equal(t, []string{"acme", "retail", "retail/shop developer"}, said("system:serviceaccount:ci:bot"))
	require.Empty(t, said("oncall"), "a username is not a group")
	require.Empty(t, said("nobody", "system:authenticated"))
}
