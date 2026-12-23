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
	"sort"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// PlatformRole names the Role, in a platform namespace, holding what platform-namespace-access rules give the
// project whose hub namespace is project.
func PlatformRole(project string) string { return "vela-platform:" + project }

// NamespaceAnnotations are what the Tenant controller writes on a project's hub namespace for access rules that
// select Tenants and projects to match.
func NamespaceAnnotations(p *v1alpha1.Project, tenants map[string]*v1alpha1.Tenant) map[string]string {
	chain := roles.Chain(ProjectTenant(p), tenants)
	names := make([]string, 0, len(chain))
	// A project takes the rules it names and those its Tenants take for every project below them.
	clusterScoped, platform := slices.Clone(p.Spec.ClusterScopedRules), slices.Clone(p.Spec.PlatformNamespaceRules)
	for i := len(chain) - 1; i >= 0; i-- {
		names = append(names, chain[i].Name)
		clusterScoped = append(clusterScoped, chain[i].Spec.ClusterScopedRules...)
		platform = append(platform, chain[i].Spec.PlatformNamespaceRules...)
	}
	sorted := func(l []string) string {
		out := slices.Clone(l)
		sort.Strings(out)
		return strings.Join(slices.Compact(out), ",")
	}
	return map[string]string{
		accessrules.AnnotationProjectRef:             ProjectRef(p),
		accessrules.AnnotationTenantChain:            strings.Join(names, ","),
		accessrules.AnnotationClusterScopedRules:     sorted(clusterScoped),
		accessrules.AnnotationPlatformNamespaceRules: sorted(platform),
	}
}

// platform writes, for each project a platform-namespace-access rule takes on the hub, a Role in each namespace
// it names, bound to the project's identity. Admission checks the same rules; this holds what KubeVela writes as
// the project to them too.
func (pl *planner) platform() {
	for _, ns := range sortedKeys(pl.s.Bound) {
		p, ok := pl.s.Projects[ns]
		if !ok {
			continue
		}
		hub := accessrules.Namespace{Name: ns, Annotations: NamespaceAnnotations(p, pl.s.Tenants)}
		byNamespace := map[string][]rbacv1.PolicyRule{}
		for _, r := range pl.s.PlatformRules {
			if !platformTakes(r, hub) || (len(r.Clusters) > 0 && !slices.Contains(r.Clusters, multicluster.ClusterLocalName)) {
				continue
			}
			var rules []rbacv1.PolicyRule
			if r.ConfigMaps {
				rules = append(rules, rbacv1.PolicyRule{Verbs: []string{"get", "list"}, APIGroups: []string{""}, Resources: []string{"configmaps"}})
			}
			if r.Configs {
				rules = append(rules, rbacv1.PolicyRule{Verbs: []string{"get", "list"}, APIGroups: []string{"config.oam.dev"}, Resources: []string{"configs"}})
			}
			for _, k := range r.Rules {
				for _, kind := range k.Kinds {
					group, resource := kindResource(kind)
					rules = append(rules, rbacv1.PolicyRule{Verbs: k.Verbs, APIGroups: []string{group}, Resources: []string{resource}})
				}
			}
			for _, target := range r.Namespaces {
				byNamespace[target] = append(byNamespace[target], rules...)
			}
		}
		for _, target := range sortedKeys(byNamespace) {
			name := PlatformRole(ns)
			lbl := map[string]string{LabelProject: ns}
			pl.p.Roles = append(pl.p.Roles, rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: target, Name: name, Labels: managed(lbl)}, Rules: byNamespace[target]})
			pl.bindRole(target, name, name, lbl, saSubject(ns))
		}
	}
}

// platformTakes reports whether r applies to the project marked on hub: named directly, or below a Tenant it
// names and taken up by the project or a Tenant of its.
func platformTakes(r accessrules.PlatformNamespaceRule, hub accessrules.Namespace) bool {
	if slices.Contains(r.Projects, hub.Annotations[accessrules.AnnotationProjectRef]) {
		return true
	}
	if !slices.Contains(strings.Split(hub.Annotations[accessrules.AnnotationPlatformNamespaceRules], ","), r.Name) {
		return false
	}
	return slices.ContainsFunc(strings.Split(hub.Annotations[accessrules.AnnotationTenantChain], ","), func(t string) bool { return slices.Contains(r.Tenants, t) })
}
