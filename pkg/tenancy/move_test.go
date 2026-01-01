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

// A grant the new Tenant allows part of is a loss, though a project under that Tenant would be given the part.
func TestAMoveIsNotCutToWhatIsLeft(t *testing.T) {
	use := func(name string, defs ...string) rbacv1.ClusterRole {
		return rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: name}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"use"}, APIGroups: []string{"core.oam.dev"},
			Resources: []string{"componentdefinitions"}, ResourceNames: defs}}}
	}
	have := map[string]rbacv1.ClusterRole{"both": use("both", "vela-system.a", "vela-system.b"), "one": use("one", "vela-system.a")}
	tenants := map[string]*v1alpha1.Tenant{"shop": {ObjectMeta: metav1.ObjectMeta{Name: "shop"}},
		"risk": {ObjectMeta: metav1.ObjectMeta{Name: "risk"}, Spec: v1alpha1.TenantSpec{Ceiling: []string{"one"}}}}
	in := func(tenant, grant string) (State, Plan) {
		s := State{Tenants: tenants, Projects: map[string]*v1alpha1.Project{"shop-web": {ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-" + tenant, Name: "web"},
			Spec: v1alpha1.ProjectSpec{Namespace: "shop-web", Grants: []string{grant}}}}, Bound: map[string][]string{"shop-web": {tenant}},
			Roles: func(n string) (rbacv1.ClusterRole, bool) { r, ok := have[n]; return r, ok }}
		return s, Compute(s)
	}
	for grant, want := range map[string]int{"both": 1, "one": 0} {
		_, before := in("shop", grant)
		s, after := in("risk", grant)
		require.Empty(t, after.Projects["shop-web"].Problems, "the planner gives the part and says nothing")
		require.Len(t, MoveProblems(s, before, after, "shop-web", "shop"), want, grant)
	}
}
