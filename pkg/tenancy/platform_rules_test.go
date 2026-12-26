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
	"slices"
	"strings"
	"testing"

	"github.com/oam-dev/kubevela/pkg/accessrules"
)

func TestAProjectNamespaceCarriesWhatRulesMatch(t *testing.T) {
	s := kepState()
	api := s.Projects["payments-api"]
	api.Spec.ClusterScopedRules = []string{"payments-crossplane"}
	api.Spec.PlatformNamespaceRules = []string{"payments-monitoring", "b"}
	got := NamespaceAnnotations(api, s.Tenants)
	want := map[string]string{
		accessrules.AnnotationProjectRef:             "payments/api",
		accessrules.AnnotationTenantChain:            "payments,acme",
		accessrules.AnnotationClusterScopedRules:     "payments-crossplane",
		accessrules.AnnotationPlatformNamespaceRules: "b,payments-monitoring",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}

func TestAPlatformNamespaceRuleIsBoundOnTheHub(t *testing.T) {
	s := kepState()
	s.Projects["payments-api"].Spec.PlatformNamespaceRules = []string{"payments-monitoring"}
	s.PlatformRules = []accessrules.PlatformNamespaceRule{
		{Name: "payments-monitoring", TenantSelection: accessrules.TenantSelection{Tenants: []string{"payments"}},
			Namespaces: []string{"monitoring"}, ConfigMaps: true,
			Rules: []accessrules.ConnectionRule{{Kinds: []string{"ServiceMonitor.v1.monitoring.coreos.com"}, Verbs: []string{"get", "create"}}}},
		{Name: "spokes-only", TenantSelection: accessrules.TenantSelection{Projects: []string{"payments/api"}, Clusters: []string{"prod-eu"}},
			Namespaces: []string{"ingress"}, ConfigMaps: true},
	}
	p := Compute(s)
	hub := Plan{Roles: p.Granted["local"].Roles, RoleBindings: p.Granted["local"].RoleBindings}
	r := shareRole(hub, "monitoring", PlatformRole("payments-api"))
	if r == nil {
		t.Fatal("no Role in monitoring")
	}
	var got []string
	for _, rule := range r.Rules {
		got = append(got, rule.APIGroups[0]+"/"+rule.Resources[0]+":"+strings.Join(rule.Verbs, ","))
	}
	if strings.Join(got, " ") != "/configmaps:get,list monitoring.coreos.com/servicemonitors:get,create" {
		t.Errorf("rules %v", got)
	}
	if b := bindingsIn(hub, "monitoring")[PlatformRole("payments-api")]; !slices.Contains(b, "payments-api/vela-project") {
		t.Errorf("bound to %v", b)
	}
	if shareRole(hub, "monitoring", PlatformRole("payments-batch")) != nil {
		t.Error("batch did not take the rule up")
	}
	if shareRole(hub, "ingress", PlatformRole("payments-api")) != nil {
		t.Error("a rule narrowed to other clusters writes nothing on the hub")
	}
}

func TestAProjectTakesTheRulesItsTenantsTakeForAll(t *testing.T) {
	s := kepState()
	s.Tenants["acme"].Spec.ClusterScopedRules = []string{"storage"}
	s.Tenants["payments"].Spec.ClusterScopedRules = []string{"crossplane", "storage"}
	s.Tenants["payments"].Spec.PlatformNamespaceRules = []string{"monitoring"}
	api := s.Projects["payments-api"]
	api.Spec.ClusterScopedRules = []string{"roles"}
	got := NamespaceAnnotations(api, s.Tenants)
	if got[accessrules.AnnotationClusterScopedRules] != "crossplane,roles,storage" || got[accessrules.AnnotationPlatformNamespaceRules] != "monitoring" {
		t.Errorf("annotations %v", got)
	}
	// Taking one is no grant: the Platform's rule has to name the Tenant, or one above it.
	r := accessrules.PlatformNamespaceRule{Name: "monitoring", TenantSelection: accessrules.TenantSelection{Tenants: []string{"search"}}}
	hub := accessrules.Namespace{Name: "payments-api", Annotations: got}
	if platformTakes(r, hub) {
		t.Error("a rule for another Tenant applies to payments")
	}
	r.Tenants = []string{"acme"}
	if !platformTakes(r, hub) {
		t.Error("a rule for the Tenant above does not apply")
	}
}

func ruledState() State {
	s := kepState()
	s.Projects["payments-api"].Spec.ClusterScopedRules = []string{"storage", "crossplane"}
	s.Projects["payments-api"].Spec.PlatformNamespaceRules = []string{"monitoring"}
	payments := accessrules.TenantSelection{Tenants: []string{"payments"}}
	s.PlatformRules = []accessrules.PlatformNamespaceRule{{Name: "monitoring", TenantSelection: payments, Namespaces: []string{"monitoring"}, ConfigMaps: true, Secrets: true}}
	narrowed := payments
	narrowed.Clusters = []string{"prod-eu"}
	s.ClusterScopedRules = []accessrules.ClusterScopedRule{
		{Common: accessrules.Common{Name: "storage"}, TenantSelection: narrowed, Write: []accessrules.KindNames{{Kind: "StorageClass.v1.storage.k8s.io", Names: []string{"*"}}}},
		{Common: accessrules.Common{Name: "crossplane"}, TenantSelection: payments, Write: []accessrules.KindNames{{Kind: "*.aws.upbound.io", Names: []string{"*"}}}, Read: []string{"Namespace.v1"}},
		{Common: accessrules.Common{Name: "other"}, TenantSelection: accessrules.TenantSelection{Tenants: []string{"search"}}, Read: []string{"Node.v1"}},
	}
	s.Kinds = func(cluster string) []ClusterKind {
		if cluster == "local" {
			return []ClusterKind{{Group: "s3.aws.upbound.io", Kind: "Bucket", Resource: "buckets"}, {Group: "example.org", Kind: "Thing", Resource: "things"}}
		}
		return nil
	}
	return s
}

func rulesOf(g ClusterGrants) string {
	var out []string
	for _, r := range g.ClusterRoles {
		for _, x := range r.Rules {
			out = append(out, r.Name+" "+x.APIGroups[0]+"/"+x.Resources[0]+":"+strings.Join(x.Verbs, ","))
		}
	}
	return strings.Join(out, "\n")
}

func TestClusterScopedKindsAreBoundToTheGroupKubeVelaAssertsOnEachClusterCovered(t *testing.T) {
	p := Compute(ruledState())
	name := ClusterScopedRole("payments-api")
	want := name + " s3.aws.upbound.io/buckets:get,create,update,patch,delete\n" + name + " /namespaces:get,list,watch"
	if got := rulesOf(p.Granted["local"]); got != want {
		t.Errorf("local: %s\nwant %s", got, want)
	}
	want = name + " storage.k8s.io/storageclasses:get,create,update,patch,delete\n" + name + " /namespaces:get,list,watch"
	if got := rulesOf(p.Granted["prod-eu"]); got != want {
		t.Errorf("prod-eu: %s\nwant %s", got, want)
	}
	if _, ok := p.Granted["prod-us"]; ok {
		t.Error("the project deploys nothing to prod-us")
	}
	for cluster, g := range p.Granted {
		for _, b := range g.ClusterRoleBindings {
			if len(b.Subjects) != 1 || b.Subjects[0].Kind != "Group" || b.Subjects[0].Name != "vela:cluster-scoped:payments-api" || b.RoleRef.Name != name {
				t.Errorf("%s: %s binds %v to %v", cluster, b.Name, b.RoleRef, b.Subjects)
			}
		}
	}
}

func TestAPlatformNamespaceIsBoundOnEveryClusterTheProjectDeploysTo(t *testing.T) {
	p := Compute(ruledState())
	for _, cluster := range []string{"local", "dev", "prod-eu"} {
		g := p.Granted[cluster]
		if len(g.Roles) != 1 || len(g.RoleBindings) != 1 || g.Roles[0].Namespace != "monitoring" || g.RoleBindings[0].Subjects[0].Name != "vela-project" {
			t.Errorf("%s: roles %v bindings %v", cluster, g.Roles, g.RoleBindings)
			continue
		}
		if r := g.Roles[0].Rules; len(r) != 2 || r[1].Resources[0] != "secrets" {
			t.Errorf("%s: %v", cluster, r)
		}
	}
}
