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
	r := shareRole(p, "monitoring", PlatformRole("payments-api"))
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
	if b := bindingsIn(p, "monitoring")[PlatformRole("payments-api")]; !slices.Contains(b, "payments-api/vela-project") {
		t.Errorf("bound to %v", b)
	}
	if shareRole(p, "monitoring", PlatformRole("payments-batch")) != nil {
		t.Error("batch did not take the rule up")
	}
	if shareRole(p, "ingress", PlatformRole("payments-api")) != nil {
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
