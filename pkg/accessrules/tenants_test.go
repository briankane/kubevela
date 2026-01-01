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

package accessrules

import (
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

var (
	serviceMonitor = schema.GroupKind{Group: "monitoring.coreos.com", Kind: "ServiceMonitor"}
	namespaceKind  = schema.GroupKind{Kind: "Namespace"}
)

// project is a project's hub namespace as the Tenant controller marks it.
func project(ref, chain string, clusterRules, platformRules string) Namespace {
	return Namespace{Name: "ns-" + ref, Annotations: map[string]string{
		AnnotationProjectRef: ref, AnnotationTenantChain: chain,
		AnnotationClusterScopedRules: clusterRules, AnnotationPlatformNamespaceRules: platformRules}}
}

const tenantRules = `{"rules":[
	{"name":"payments-crossplane","tenants":["acme"],"clusters":["dev"],"enforceTenantPrefix":true,
	 "write":[{"kind":"*.aws.upbound.io","names":["*"]}],"read":["Namespace.v1"]},
	{"name":"search-indexer-role","projects":["search/indexer"],
	 "write":[{"kind":"ClusterRole.v1.rbac.authorization.k8s.io","names":["search-indexer-*"]}]}]}`

func TestATenantWideClusterScopedRuleIsACeiling(t *testing.T) {
	s := NewSet(part(t, "vela-system", TemplateClusterScopedAccess, tenantRules))
	taken := project("payments/api", "payments,acme", "payments-crossplane", "")
	notTaken := project("payments/batch", "payments,acme", "", "")

	require.NotNil(t, s.ClusterScoped(now, renderscope.Write, taken, bucket), "acme covers payments below it, and api took it")
	require.Nil(t, s.ClusterScoped(now, renderscope.Write, notTaken, bucket), "batch did not take it")
	require.NotNil(t, s.ClusterScoped(now, renderscope.Read, taken, namespaceKind))
	require.Nil(t, s.ClusterScoped(now, renderscope.Write, Namespace{Name: "plain", Annotations: map[string]string{AnnotationClusterScopedRules: "payments-crossplane"}}, bucket),
		"a namespace no project owns never matches a Tenant rule")

	require.NotNil(t, s.ClusterScopedObject(now, taken, "dev", bucket, "payments-orders"))
	require.Nil(t, s.ClusterScopedObject(now, taken, "dev", bucket, "orders"), "enforceTenantPrefix: the project's own Tenant first")
	require.Nil(t, s.ClusterScopedObject(now, taken, "dev", bucket, "acme-orders"), "the prefix is the nearest Tenant, not the rule's")
	require.Nil(t, s.ClusterScopedObject(now, taken, "prod-eu", bucket, "payments-orders"), "clusters narrows the rule")
}

func TestAProjectRuleAppliesDirectlyByName(t *testing.T) {
	s := NewSet(part(t, "vela-system", TemplateClusterScopedAccess, tenantRules))
	indexer := project("search/indexer", "search", "", "")
	require.NotNil(t, s.ClusterScopedObject(now, indexer, "local", clusterRole, "search-indexer-reader"), "no opt-in needed")
	require.Nil(t, s.ClusterScopedObject(now, indexer, "local", clusterRole, "cluster-admin"), "writes name their objects")
	require.Nil(t, s.ClusterScopedObject(now, project("search/other", "search", "", ""), "local", clusterRole, "search-indexer-reader"))
}

func TestOneOldRuleStillCoversNamesAndClusters(t *testing.T) {
	s := NewSet(part(t, "vela-system", TemplateClusterScopedAccess, `{"rules":[
		{"name":"old","namespaces":{"names":["team-a"]},"write":["ClusterRole.v1.rbac.authorization.k8s.io"]}]}`))
	require.NotNil(t, s.ClusterScopedObject(now, ns("team-a", nil), "prod", clusterRole, "anything"))
}

func TestTenantRulesRefuse(t *testing.T) {
	for name, props := range map[string]string{
		"both namespaces and tenants":   `{"rules":[{"name":"r","namespaces":{"names":["a"]},"tenants":["t"],"write":[{"kind":"ClusterRole.v1.rbac.authorization.k8s.io","names":["x"]}]}]}`,
		"a Tenant write without names":  `{"rules":[{"name":"r","tenants":["t"],"write":["ClusterRole.v1.rbac.authorization.k8s.io"]}]}`,
		"a project not tenant/project":  `{"rules":[{"name":"r","projects":["indexer"],"read":["Namespace.v1"]}]}`,
		"a cluster set":                 `{"rules":[{"name":"r","tenants":["t"],"clusters":["set:eu"],"read":["Namespace.v1"]}]}`,
		"a prefix on a namespaces rule": `{"rules":[{"name":"r","namespaces":{"names":["a"]},"enforceTenantPrefix":true,"read":["Namespace.v1"]}]}`,
	} {
		_, err := Parse("vela-system", "c", TemplateClusterScopedAccess, []byte(props))
		require.Error(t, err, name)
	}
}

const platformRules = `{"rules":[
	{"name":"payments-monitoring","tenants":["payments"],"namespaces":["monitoring"],"configMaps":true,
	 "rules":[{"kinds":["ServiceMonitor.v1.monitoring.coreos.com"],"verbs":["get","list","create","update"]}]}]}`

func TestAPlatformNamespaceRule(t *testing.T) {
	s := NewSet(part(t, "vela-system", TemplatePlatformNamespaceAccess, platformRules))
	api := project("payments/api", "payments,acme", "", "payments-monitoring")
	monitoring := ns("monitoring", nil)

	require.NotNil(t, s.CrossNamespace(now, renderscope.Write, api, monitoring, serviceMonitor))
	require.NotNil(t, s.CrossNamespace(now, renderscope.Read, api, monitoring, configMap), "the configMaps switch reads")
	require.Nil(t, s.CrossNamespace(now, renderscope.Write, api, monitoring, configMap), "and only reads")
	require.Nil(t, s.CrossNamespace(now, renderscope.Write, api, monitoring, deployment), "only the kinds it names")
	require.Nil(t, s.CrossNamespace(now, renderscope.Write, project("payments/batch", "payments,acme", "", ""), monitoring, serviceMonitor), "a ceiling until taken")
	require.Nil(t, s.CrossNamespace(now, renderscope.Write, api, ns("ingress", nil), serviceMonitor))

	owned := Namespace{Name: "monitoring", Annotations: map[string]string{AnnotationProjectRef: "ops/monitoring"}}
	require.Nil(t, s.CrossNamespace(now, renderscope.Write, api, owned, serviceMonitor), "never a project's namespace")
}

func TestPlatformNamespaceRulesRefuse(t *testing.T) {
	for name, props := range map[string]string{
		"a Tenant namespace":    `{"rules":[{"name":"r","tenants":["t"],"namespaces":["vela-tenant-x"],"configs":true}]}`,
		"the system namespace":  `{"rules":[{"name":"r","tenants":["t"],"namespaces":["vela-system"],"configs":true}]}`,
		"no one":                `{"rules":[{"name":"r","namespaces":["monitoring"],"configs":true}]}`,
		"nothing opened":        `{"rules":[{"name":"r","tenants":["t"],"namespaces":["monitoring"]}]}`,
		"a verb with no kind":   `{"rules":[{"name":"r","tenants":["t"],"namespaces":["m"],"rules":[{"kinds":[],"verbs":["get"]}]}]}`,
		"outside the system ns": "",
	} {
		ns := "vela-system"
		if props == "" {
			ns, props = "team-a", platformRules
		}
		_, err := Parse(ns, "c", TemplatePlatformNamespaceAccess, []byte(props))
		require.Error(t, err, name)
	}
}

func TestAnExpiredPlatformRuleIsReported(t *testing.T) {
	s := NewSet(part(t, "vela-system", TemplatePlatformNamespaceAccess, `{"rules":[{"name":"old","projects":["a/b"],"namespaces":["m"],"configs":true,"expires":"2027-01-01"}]}`))
	require.Equal(t, []Source{{Config: "vela-system/c", Rule: "old"}}, s.Expired(now))
	require.Nil(t, s.ConfigRead(now, project("a/b", "a", "", ""), ns("m", nil), "t", "x"), "and grants nothing")
}

// A rule kept in the list and given to nobody, which is not the same as one that forgets to say.
func TestARuleMayBeForNobody(t *testing.T) {
	for template, rule := range map[string]string{
		TemplateClusterScopedAccess:     `"write":[{"kind":"StorageClass.v1.storage.k8s.io","names":["*"]}]`,
		TemplatePlatformNamespaceAccess: `"namespaces":["monitoring"],"configMaps":true`,
	} {
		p, err := Parse("vela-system", "rules", template, []byte(`{"rules":[{"name":"kept","tenants":[],`+rule+`}]}`))
		require.NoError(t, err, template)
		require.NotNil(t, p)
		_, err = Parse("vela-system", "rules", template, []byte(`{"rules":[{"name":"kept",`+rule+`}]}`))
		require.Error(t, err, template)
	}
	r := ClusterScopedRule{TenantSelection: TenantSelection{Tenants: []string{}}}
	sel, err := compileTenantSelection(r.TenantSelection, "x")
	require.NoError(t, err)
	require.True(t, r.selectsTenants(), "never read as a rule selecting namespaces")
	require.False(t, sel.matches(Namespace{Name: "payments-api", Annotations: map[string]string{AnnotationProjectRef: "payments/api", AnnotationTenantChain: "payments", AnnotationClusterScopedRules: "kept"}}, "kept", AnnotationClusterScopedRules))
}
