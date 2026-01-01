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
	"encoding/json"
	"fmt"
	"testing"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/accessrules"
)

// scaled is a hub of tenants, five below each top one, each with projects of three members deploying to four of its
// clusters, over defs definitions in fifty modules.
func scaled(tenants, projects, clusters, defs int) State {
	group := func(n string) rbacv1.Subject {
		return rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.GroupKind, Name: n}
	}
	st := State{Tenants: map[string]*v1alpha1.Tenant{}, Projects: map[string]*v1alpha1.Project{}, Bound: map[string][]string{}, Config: roles.Parity()}
	for i := 0; i < clusters; i++ {
		st.Clusters = append(st.Clusters, roles.Cluster{Name: fmt.Sprintf("c%d", i), Labels: map[string]string{"region": fmt.Sprintf("r%d", i%5)}})
	}
	st.Clusters = append(st.Clusters, roles.Cluster{Name: "local"})
	in := roles.Inputs{SystemNamespace: "vela-system", Config: st.Config, Clusters: st.Clusters}
	for i := 0; i < defs; i++ {
		in.Definitions = append(in.Definitions, roles.Definition{Kind: roles.DefinitionKinds[i%3], Namespace: "vela-system", Name: fmt.Sprintf("d%d", i),
			Module: fmt.Sprintf("m%d", i%50), Category: fmt.Sprintf("cat%d", i%10)})
	}
	for i := 0; i < tenants; i++ {
		name := fmt.Sprintf("t%d", i)
		t := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{
			Admins: []v1alpha1.TenantAdmin{{Subject: group(name + "-leads")}}, Grants: []string{"vela:definitions:standard"},
			ClusterScopedRules: []string{"storage"}, PlatformNamespaceRules: []string{"monitoring"},
			AllowedDestinations: []v1alpha1.DestinationSelector{{ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"region": fmt.Sprintf("r%d", i%5)}}, Envs: []string{name + "-*"}}}}}
		if i%6 != 0 {
			t.Spec.Parent = fmt.Sprintf("t%d", i-i%6)
			t.Spec.AllowedDestinations = nil
		}
		st.Tenants[name] = t
	}
	for i := 0; i < projects; i++ {
		tenant := fmt.Sprintf("t%d", i%tenants)
		top := (i % tenants) - (i%tenants)%6
		var names []string
		for c := top % 5; c < clusters && len(names) < 4; c += 5 {
			names = append(names, fmt.Sprintf("c%d", c))
		}
		name := fmt.Sprintf("p%d", i)
		ns := tenant + "-" + name
		st.Projects[ns] = &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: TenantNamespace(tenant)}, Status: v1alpha1.ProjectStatus{Namespace: ns, Phase: v1alpha1.NamespaceReady},
			Spec: v1alpha1.ProjectSpec{Grants: []string{fmt.Sprintf("vela:definitions:module:m%d", i%50)},
				Members:             []v1alpha1.Member{{Subject: group(name + "-devs"), Role: v1alpha1.ProjectRoleDeveloper}, {Subject: group(name + "-ops"), Role: v1alpha1.ProjectRoleOperator}, {Subject: group(name + "-view"), Role: v1alpha1.ProjectRoleViewer}},
				AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: names, Envs: []string{fmt.Sprintf("t%d-%s", top, name)}}}}}
		st.Bound[ns] = []string{tenant}
	}
	all := accessrules.TenantSelection{Tenants: []string{"t0", "t6", "t12"}}
	st.ClusterScopedRules = []accessrules.ClusterScopedRule{{Common: accessrules.Common{Name: "storage"}, TenantSelection: all, Write: []accessrules.KindNames{{Kind: "StorageClass.v1.storage.k8s.io", Names: []string{"*"}}}}}
	st.PlatformRules = []accessrules.PlatformNamespaceRule{{Name: "monitoring", TenantSelection: all, Namespaces: []string{"monitoring"}, ConfigMaps: true}}
	for _, k := range sortedKeys(st.Tenants) {
		in.Tenants = append(in.Tenants, *st.Tenants[k])
	}
	for _, k := range sortedKeys(st.Projects) {
		in.Projects = append(in.Projects, *st.Projects[k])
	}
	byName := map[string]rbacv1.ClusterRole{}
	for _, r := range roles.Desired(in).Roles {
		byName[r.Name] = r
	}
	st.Roles = func(n string) (rbacv1.ClusterRole, bool) { r, ok := byName[n]; return r, ok }
	return st
}

func BenchmarkCompute(b *testing.B) {
	for _, n := range []struct{ tenants, projects, clusters, defs int }{{10, 50, 5, 200}, {50, 500, 20, 500}, {200, 2000, 50, 1000}} {
		st := scaled(n.tenants, n.projects, n.clusters, n.defs)
		p := Compute(st)
		b.Run(fmt.Sprintf("tenants=%d/projects=%d/clusters=%d", n.tenants, n.projects, n.clusters), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				Compute(st)
			}
			env := 0
			for _, e := range p.EnvBindings {
				env += len(e)
			}
			b.ReportMetric(float64(len(p.RoleBindings)+len(p.ClusterRoleBindings)), "hub-bindings")
			b.ReportMetric(float64(env), "spoke-bindings")
		})
	}
}

// etcd refuses an object over 1.5MiB.
func TestNoBindingOutgrowsAnObject(t *testing.T) {
	p := Compute(scaled(20, 4000, 5, 50))
	largest, name := 0, ""
	for i := range p.ClusterRoleBindings {
		raw, err := json.Marshal(p.ClusterRoleBindings[i])
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) > largest {
			largest, name = len(raw), p.ClusterRoleBindings[i].Name
		}
	}
	if largest > 256<<10 {
		t.Errorf("%s is %d KiB with 4,000 projects on 5 clusters", name, largest>>10)
	}
	t.Logf("largest: %s, %d KiB", name, largest>>10)
}
