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
	"github.com/oam-dev/kubevela/pkg/access"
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

// ClusterScopedRole names the ClusterRole, and its binding, holding the cluster-scoped kinds the Platform's rules give
// the project whose hub namespace is project.
func ClusterScopedRole(project string) string { return "vela-cluster-scoped:" + project }

// ClusterKind is a cluster-scoped kind a CRD defines.
type ClusterKind struct{ Group, Kind, Resource string }

// ClusterGrants are what the Platform's rules give projects on one cluster.
type ClusterGrants struct {
	ClusterRoles        []rbacv1.ClusterRole
	ClusterRoleBindings []rbacv1.ClusterRoleBinding
	Roles               []rbacv1.Role
	RoleBindings        []rbacv1.RoleBinding
}

// platform writes what the Platform's rules give each project that takes them, on each cluster they cover that it
// deploys to, and on the hub: a Role in each platform namespace, which the project's identity holds; and the
// cluster-scoped kinds, which only the group KubeVela asserts holds, as RBAC cannot hold a write to a name.
func (pl *planner) platform() {
	pl.p.Granted = map[string]ClusterGrants{}
	for _, ns := range sortedKeys(pl.s.Bound) {
		p, ok := pl.s.Projects[ns]
		if !ok {
			continue
		}
		hub := accessrules.Namespace{Name: ns, Annotations: NamespaceAnnotations(p, pl.s.Tenants)}
		clusters := map[string]bool{multicluster.ClusterLocalName: true}
		if res := pl.p.Projects[ns]; res != nil {
			for _, d := range res.Destinations {
				c, _, _ := strings.Cut(d, "/")
				clusters[c] = true
			}
		}
		for _, cluster := range sortedKeys(clusters) {
			g := pl.p.Granted[cluster]
			pl.platformNamespaces(&g, cluster, hub)
			pl.clusterScoped(&g, cluster, hub)
			if len(g.Roles)+len(g.ClusterRoles) > 0 {
				pl.p.Granted[cluster] = g
			}
		}
	}
}

func covers(clusters []string, cluster string) bool {
	return len(clusters) == 0 || slices.Contains(clusters, cluster)
}

func grantLabels(project string) map[string]string {
	return managed(map[string]string{LabelProject: project, LabelPlatformRule: "true"})
}

func (pl *planner) platformNamespaces(g *ClusterGrants, cluster string, hub accessrules.Namespace) {
	reads := func(group, resource string) rbacv1.PolicyRule {
		return rbacv1.PolicyRule{Verbs: []string{"get", "list"}, APIGroups: []string{group}, Resources: []string{resource}}
	}
	byNamespace := map[string][]rbacv1.PolicyRule{}
	for _, r := range pl.s.PlatformRules {
		if !platformTakes(r, hub) || !covers(r.Clusters, cluster) {
			continue
		}
		var rules []rbacv1.PolicyRule
		if r.ConfigMaps {
			rules = append(rules, reads("", "configmaps"))
		}
		if r.Configs {
			rules = append(rules, reads("config.oam.dev", "configs"))
		}
		if r.Secrets {
			rules = append(rules, reads("", "secrets"))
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
	name := PlatformRole(hub.Name)
	for _, target := range sortedKeys(byNamespace) {
		meta := metav1.ObjectMeta{Namespace: target, Name: name, Labels: grantLabels(hub.Name)}
		g.Roles = append(g.Roles, rbacv1.Role{ObjectMeta: meta, Rules: byNamespace[target]})
		g.RoleBindings = append(g.RoleBindings, rbacv1.RoleBinding{ObjectMeta: meta,
			RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: name}, Subjects: []rbacv1.Subject{saSubject(hub.Name)}})
	}
}

func (pl *planner) clusterScoped(g *ClusterGrants, cluster string, hub accessrules.Namespace) {
	var rules []rbacv1.PolicyRule
	seen := map[string]bool{}
	add := func(verbs []string, kind string) {
		for _, k := range pl.kinds(cluster, kind) {
			id := strings.Join(verbs, ",") + " " + k.Group + "/" + k.Resource
			if !seen[id] {
				seen[id] = true
				rules = append(rules, rbacv1.PolicyRule{Verbs: verbs, APIGroups: []string{k.Group}, Resources: []string{k.Resource}})
			}
		}
	}
	for _, r := range pl.s.ClusterScopedRules {
		if !takes(r.TenantSelection, r.Name, accessrules.AnnotationClusterScopedRules, hub) || !covers(r.Clusters, cluster) {
			continue
		}
		for _, w := range r.Write {
			add([]string{"get", "create", "update", "patch", "delete"}, w.Kind)
		}
		for _, k := range r.Read {
			add([]string{"get", "list", "watch"}, k)
		}
	}
	if len(rules) == 0 {
		return
	}
	meta := metav1.ObjectMeta{Name: ClusterScopedRole(hub.Name), Labels: grantLabels(hub.Name)}
	g.ClusterRoles = append(g.ClusterRoles, rbacv1.ClusterRole{ObjectMeta: meta, Rules: rules})
	g.ClusterRoleBindings = append(g.ClusterRoleBindings, rbacv1.ClusterRoleBinding{ObjectMeta: meta, RoleRef: clusterRef(meta.Name),
		Subjects: []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: access.ClusterScopedGroup(hub.Name)}}})
}

// kinds are what a rule's entry names on cluster: every kind its CRDs define in the groups under a pattern, *.<group>, or
// the one named, whose plural its CRD gives, or else is the usual one.
func (pl *planner) kinds(cluster, entry string) []ClusterKind {
	var defined []ClusterKind
	if pl.s.Kinds != nil {
		defined = pl.s.Kinds(cluster)
	}
	if pattern, ok := strings.CutPrefix(entry, "*."); ok {
		var out []ClusterKind
		for _, k := range defined {
			if strings.HasSuffix(k.Group, "."+pattern) {
				out = append(out, k)
			}
		}
		return out
	}
	group, resource := kindResource(entry)
	kind, _, _ := strings.Cut(entry, ".")
	for _, k := range defined {
		if k.Group == group && k.Kind == kind {
			return []ClusterKind{k}
		}
	}
	return []ClusterKind{{Group: group, Kind: kind, Resource: resource}}
}

// platformTakes reports whether r applies to the project marked on hub: named directly, or below a Tenant it
// names and taken up by the project or a Tenant of its.
func platformTakes(r accessrules.PlatformNamespaceRule, hub accessrules.Namespace) bool {
	return takes(r.TenantSelection, r.Name, accessrules.AnnotationPlatformNamespaceRules, hub)
}

// takes is platformTakes for a rule of either kind, whose names taken are under annotation.
func takes(sel accessrules.TenantSelection, name, annotation string, hub accessrules.Namespace) bool {
	if slices.Contains(sel.Projects, hub.Annotations[accessrules.AnnotationProjectRef]) {
		return true
	}
	if !slices.Contains(strings.Split(hub.Annotations[annotation], ","), name) {
		return false
	}
	return slices.ContainsFunc(strings.Split(hub.Annotations[accessrules.AnnotationTenantChain], ","), func(t string) bool { return slices.Contains(sel.Tenants, t) })
}
