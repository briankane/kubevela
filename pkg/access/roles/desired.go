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

// Package roles computes the ClusterRoles vela-access writes (KEP-2.37, Generated roles) from what the
// hub holds. It is pure: the controller gathers the inputs, calls Desired, and makes the cluster match.
package roles

import (
	"regexp"
	"slices"
	"sort"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// Labels and annotations vela-access writes on its roles, and only it.
const (
	LabelManaged    = "access.oam.dev/managed"
	LabelKind       = "access.oam.dev/kind"
	LabelModule     = "access.oam.dev/module"
	LabelCategory   = "access.oam.dev/category"
	LabelPrivileged = "access.oam.dev/privileged"
	// LabelVersion is the API version a crate ships a definition under, and LabelPrerelease is set where that is an
	// alpha or a beta.
	LabelVersion    = "access.oam.dev/version"
	LabelPrerelease = "access.oam.dev/prerelease"
	AnnotationName  = "access.oam.dev/name"
	// AnnotationDeprecated marks the role of a deprecated definition or package: "true", or what to use instead.
	AnnotationDeprecated = "access.oam.dev/deprecated"
	// AnnotationType is what Applications write for it, where that is not the definition's own name.
	AnnotationType = "access.oam.dev/type"
)

// The fixed role names.
const (
	RoleAll = "vela:all"
	// RoleAllUse is vela:all without running Operations: what a defaultGrant of vela:all binds.
	RoleAllUse              = "vela:all:use"
	RoleSystem              = "vela:system"
	RoleDefinitionsAll      = "vela:definitions:all"
	RoleDefinitionsStandard = "vela:definitions:standard"
	// RoleDefinitionsPrivileged is what RoleDefinitionsStandard leaves out.
	RoleDefinitionsPrivileged = "vela:definitions:privileged"
	RolePackagesAll           = "vela:packages:all"
	RolePlanesAll             = "vela:planes:all"
	RoleClustersAll           = "vela:clusters:all"
	DefaultGrantBinding       = "vela:default-grant"
)

// API groups the checks name.
const (
	GroupCore    = "core.oam.dev"
	GroupCluster = "cluster.core.oam.dev"
	GroupAccess  = "access.oam.dev"
	GroupCue     = "cue.oam.dev"
)

// DefinitionKind is one of the five definition kinds, by its role segment.
type DefinitionKind struct {
	Segment  string // components, traits, ...
	Resource string // componentdefinitions, ...
	Label    string // componentdefinition, ...
}

// DefinitionKinds are the definition kinds roles are written for.
var DefinitionKinds = []DefinitionKind{
	{"components", "componentdefinitions", "componentdefinition"},
	{"traits", "traitdefinitions", "traitdefinition"},
	{"policies", "policydefinitions", "policydefinition"},
	{"workflowsteps", "workflowstepdefinitions", "workflowstepdefinition"},
	{"sources", "sourcedefinitions", "sourcedefinition"},
}

// KindByResource finds a definition kind by its resource.
func KindByResource(resource string) (DefinitionKind, bool) {
	for _, k := range DefinitionKinds {
		if k.Resource == resource {
			return k, true
		}
	}
	return DefinitionKind{}, false
}

// ShippedPrivileged are definitions kept out of vela:definitions:standard on every hub.
var ShippedPrivileged = []string{"componentdefinitions/k8s-objects", "componentdefinitions/ref-objects"}

// Definition is a definition as roles see it.
type Definition struct {
	Kind      DefinitionKind
	Namespace string
	Name      string
	// Module and Category come from KubeVela's own fields: the crate a definition was installed from,
	// and its declared category.
	Module   string
	Category string
	// Deprecated is set for one its author marked so, or that nothing ships any more.
	Deprecated bool
	// Type is what Applications write for a crate's definition, <crate>/<line>/<name>.
	Type string
}

// Cluster is a joined cluster and its labels.
type Cluster struct {
	Name   string
	Labels map[string]string
	// Project is the hub namespace of the one project the cluster is for, NoProject where it is for none but the
	// Platform's, and empty where whoever is allowed it may use it.
	Project string
}

// NoProject is the Project of a cluster that no Tenant's project may use.
const NoProject = "-"

// Inputs is everything the roles are computed from.
type Inputs struct {
	Config      Config
	Definitions []Definition
	Clusters    []Cluster
	Projects    []v1alpha1.Project
	Tenants     []v1alpha1.Tenant
	Packages    []Package
	Planes      []string // <home>.<name>
	// OperationTemplates are KEP-2.15's, where their CRD is installed.
	OperationTemplates []OperationTemplate
	// ApplicationTemplates are KEP-2.9's, where their CRD is installed.
	ApplicationTemplates []ApplicationTemplate
	// SystemNamespace is where the hub catalog lives, vela-system.
	SystemNamespace string
}

// Output is what vela-access should hold.
type Output struct {
	Roles    []rbacv1.ClusterRole
	Bindings []rbacv1.ClusterRoleBinding
	// Problems are things the inputs ask for that cannot be written, reported on the Config or a Tenant.
	Problems []string
}

type builder struct {
	in    Inputs
	roles map[string]*rbacv1.ClusterRole
	out   Output
}

// Desired computes the roles and bindings vela-access holds for in.
func Desired(in Inputs) Output {
	b := &builder{in: in, roles: map[string]*rbacv1.ClusterRole{}}
	b.wildcards()
	b.definitions()
	b.clusters()
	b.operateClusters()
	b.projects()
	b.operations()
	b.templates()
	b.approvals()
	b.packages()
	b.named(in.Planes, "vela:planes:", GroupCore, "tenantplanes")
	b.defaultGrant()
	names := make([]string, 0, len(b.roles))
	for n := range b.roles {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		r := b.roles[n]
		if max := in.Config.Limits.MaxRulesPerRole; max > 0 && len(r.Rules) > max {
			b.out.Problems = append(b.out.Problems, n+": more rules than limits.maxRulesPerRole, truncated")
			r.Rules = r.Rules[:max]
		}
		b.out.Roles = append(b.out.Roles, *r)
	}
	return b.out
}

func (b *builder) add(name string, rules []rbacv1.PolicyRule, lbls map[string]string) *rbacv1.ClusterRole {
	l := map[string]string{LabelManaged: "true"}
	for k, v := range lbls {
		l[k] = v
	}
	r := &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: l}, Rules: rules}
	b.roles[name] = r
	return r
}

func (b *builder) aggregate(name string, selectors ...metav1.LabelSelector) {
	r := b.add(name, nil, nil)
	r.AggregationRule = &rbacv1.AggregationRule{ClusterRoleSelectors: selectors}
}

func rule(verbs []string, group, resource string, names ...string) rbacv1.PolicyRule {
	return rbacv1.PolicyRule{Verbs: verbs, APIGroups: []string{group}, Resources: []string{resource}, ResourceNames: names}
}

var kubevelaVerbs = []string{access.VerbUse, access.VerbRead, access.VerbInvoke, access.VerbOperate}

func (b *builder) wildcards() {
	c := b.in.Config
	all := []rbacv1.PolicyRule{{Verbs: kubevelaVerbs, APIGroups: []string{GroupCore, GroupCluster, GroupAccess, GroupCue}, Resources: []string{"*"}}}
	b.add(RoleSystem, all, nil)
	if c.Wildcards.All {
		b.add(RoleAll, all, nil)
		b.add(RoleAllUse, []rbacv1.PolicyRule{{Verbs: []string{access.VerbUse, access.VerbRead}, APIGroups: all[0].APIGroups, Resources: all[0].Resources}}, nil)
	}
	if c.Wildcards.Definitions {
		var res []string
		for _, k := range DefinitionKinds {
			res = append(res, k.Resource)
			b.add("vela:definitions:"+k.Segment+":all", []rbacv1.PolicyRule{rule([]string{access.VerbUse}, GroupCore, k.Resource)}, nil)
		}
		b.add(RoleDefinitionsAll, []rbacv1.PolicyRule{{Verbs: []string{access.VerbUse}, APIGroups: []string{GroupCore}, Resources: res}}, nil)
	}
	if c.Wildcards.Packages {
		b.add(RolePackagesAll, []rbacv1.PolicyRule{{Verbs: []string{access.VerbUse}, APIGroups: []string{GroupCue}, Resources: []string{"packages", ResourceFunctions}}}, nil)
	}
	if c.Wildcards.Clusters {
		b.add(RoleClustersAll, []rbacv1.PolicyRule{rule([]string{access.VerbUse}, GroupCluster, "virtualclusters")}, nil)
	}
	b.add(RolePlanesAll, []rbacv1.PolicyRule{rule([]string{access.VerbUse}, GroupCore, "tenantplanes")}, nil)
}

var labelValue = regexp.MustCompile(`[^a-z0-9._-]+`)

// LabelValue makes s safe as a label value: lower case, other characters dashed, at most 63 bytes.
func LabelValue(s string) string {
	v := strings.Trim(labelValue.ReplaceAllString(strings.ToLower(s), "-"), "-._")
	if len(v) > 63 {
		v = strings.TrimRight(v[:63], "-._")
	}
	return v
}

// DefinitionRole names the per-thing role for a definition.
func DefinitionRole(k DefinitionKind, namespace, name string) string {
	return definitionsPrefix + k.Segment + ":" + access.QualifiedName(namespace, name)
}

func (b *builder) definitions() {
	privileged := map[string]bool{}
	for _, p := range append(append([]string{}, ShippedPrivileged...), b.in.Config.Privileged...) {
		privileged[p] = true
	}
	for _, d := range b.in.Definitions {
		q := access.QualifiedName(d.Namespace, d.Name)
		lbls := map[string]string{}
		// Only the hub catalog joins the levels: a project's own definitions are granted one by one, so a
		// project author cannot place a definition in a level someone else holds.
		if d.Namespace == b.in.SystemNamespace {
			lbls[LabelKind] = d.Kind.Label
			if privileged[d.Kind.Resource+"/"+d.Name] {
				lbls[LabelPrivileged] = "true"
			}
			if m := LabelValue(d.Module); m != "" {
				lbls[LabelModule] = m
				if v := versionOf(d.Type); v != "" {
					lbls[LabelVersion] = v
					if IsPrerelease(v) {
						lbls[LabelPrerelease] = "true"
					}
				}
			}
			if c := LabelValue(d.Category); c != "" {
				lbls[LabelCategory] = c
			}
			b.levels(d.Kind, lbls)
		}
		r := b.add(DefinitionRole(d.Kind, d.Namespace, d.Name), []rbacv1.PolicyRule{rule([]string{access.VerbUse}, GroupCore, d.Kind.Resource, q)}, lbls)
		r.Annotations = map[string]string{AnnotationName: d.Namespace + "/" + d.Name}
		if d.Deprecated {
			r.Annotations[AnnotationDeprecated] = "true"
		}
		if d.Type != "" {
			r.Annotations[AnnotationType] = d.Type
		}
	}
	var kinds []string
	for _, k := range DefinitionKinds {
		kinds = append(kinds, k.Label)
	}
	anyKind := metav1.LabelSelectorRequirement{Key: LabelKind, Operator: metav1.LabelSelectorOpIn, Values: kinds}
	b.aggregate(RoleDefinitionsStandard, metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{anyKind, notPrivileged}})
	b.aggregate(RoleDefinitionsPrivileged, metav1.LabelSelector{MatchLabels: map[string]string{LabelPrivileged: "true"}, MatchExpressions: []metav1.LabelSelectorRequirement{anyKind}})
}

var apiVersion = regexp.MustCompile(`^v[0-9]+((alpha|beta)[0-9]+)?$`)

// IsVersion reports whether s is an API version a crate may ship definitions under.
func IsVersion(s string) bool { return apiVersion.MatchString(s) }

// IsPrerelease reports whether an API version is an alpha or a beta.
func IsPrerelease(version string) bool {
	return strings.Contains(version, "alpha") || strings.Contains(version, "beta")
}

// versionOf is the API version in what Applications write for a crate's definition, <crate>/<version>/<name>, or "".
func versionOf(written string) string {
	if parts := strings.Split(written, "/"); len(parts) == 3 && IsVersion(parts[1]) {
		return parts[1]
	}
	return ""
}

var stable = metav1.LabelSelectorRequirement{Key: LabelPrerelease, Operator: metav1.LabelSelectorOpDoesNotExist}

var notPrivileged = metav1.LabelSelectorRequirement{Key: LabelPrivileged, Operator: metav1.LabelSelectorOpDoesNotExist}

// levels writes the levels a catalogue definition with these labels is in: its module, its category and where the two
// meet, each across the types and for its own; its module's version and prereleases; and its type's standard or
// privileged definitions. A module's levels hold its stable versions, all but the one for prereleases.
func (b *builder) levels(kind DefinitionKind, lbls map[string]string) {
	module, category := lbls[LabelModule], lbls[LabelCategory]
	if !b.in.Config.Levels.Modules {
		module = ""
	}
	if !b.in.Config.Levels.Categories {
		category = ""
	}
	of := func(suffix string, selected map[string]string, and ...metav1.LabelSelectorRequirement) {
		b.aggregate(definitionsPrefix+suffix, metav1.LabelSelector{MatchLabels: selected, MatchExpressions: and})
		byKind := map[string]string{LabelKind: kind.Label}
		for k, v := range selected {
			byKind[k] = v
		}
		b.aggregate(definitionsPrefix+kind.Segment+":"+suffix, metav1.LabelSelector{MatchLabels: byKind, MatchExpressions: and})
	}
	prerelease := lbls[LabelPrerelease] == "true"
	if module != "" && !prerelease {
		of("module:"+module, map[string]string{LabelModule: module}, stable)
	}
	if module != "" && prerelease {
		of("module:"+module+":prerelease", map[string]string{LabelModule: module, LabelPrerelease: "true"})
	}
	if v := lbls[LabelVersion]; module != "" && v != "" {
		of("module:"+module+":"+v, map[string]string{LabelModule: module, LabelVersion: v})
	}
	if category != "" {
		of("category:"+category, map[string]string{LabelCategory: category})
	}
	if module != "" && category != "" && !prerelease {
		of("module:"+module+":category:"+category, map[string]string{LabelModule: module, LabelCategory: category}, stable)
	}
	if lbls[LabelPrivileged] == "true" {
		b.aggregate(definitionsPrefix+kind.Segment+":privileged", metav1.LabelSelector{MatchLabels: map[string]string{LabelKind: kind.Label, LabelPrivileged: "true"}})
	} else {
		b.aggregate(definitionsPrefix+kind.Segment+":standard", metav1.LabelSelector{MatchLabels: map[string]string{LabelKind: kind.Label}, MatchExpressions: []metav1.LabelSelectorRequirement{notPrivileged}})
	}
}

const definitionsPrefix = "vela:definitions:"

// ClusterRole names the per-cluster role.
func ClusterRole(cluster string) string { return "vela:clusters:" + cluster }

// ClusterSetRole names a hub set's role.
func ClusterSetRole(set string) string { return "vela:clusters:set:" + set }

// TenantClusterSetRole names a tenant set's role.
func TenantClusterSetRole(tenant, set string) string {
	return "vela:tenant:" + tenant + ":clusters:set:" + set
}

// EnvRole names the role for an env on any granted cluster.
func EnvRole(env string) string { return "vela:envs:" + env }

// DestinationRole names the role for one pinned cluster and env.
func DestinationRole(cluster, env string) string { return "vela:destinations:" + cluster + "." + env }

// ProjectRole names the role to read or use a project: verb is read or use.
func ProjectRole(project, verb string) string { return "vela:projects:" + project + ":" + verb }

func (b *builder) clusters() {
	use := []string{access.VerbUse}
	for _, c := range b.in.Clusters {
		b.add(ClusterRole(c.Name), []rbacv1.PolicyRule{rule(use, GroupCluster, "virtualclusters", c.Name)}, nil)
	}
	for _, s := range b.in.Config.Sets {
		b.add(ClusterSetRole(s.Name), []rbacv1.PolicyRule{rule(use, GroupCluster, "virtualclusters", b.match(s.Selector, nil)...)}, nil)
	}
	byName := map[string]*v1alpha1.Tenant{}
	for i := range b.in.Tenants {
		byName[b.in.Tenants[i].Name] = &b.in.Tenants[i]
	}
	for i := range b.in.Tenants {
		t := &b.in.Tenants[i]
		chain := Chain(t.Name, byName)
		for _, s := range t.Spec.Sets {
			members := b.match(s.Selector, func(c Cluster) bool { return WithinDestinationCeiling(chain, c) })
			b.add(TenantClusterSetRole(t.Name, s.Name), []rbacv1.PolicyRule{rule(use, GroupCluster, "virtualclusters", members...)}, nil)
		}
	}
}

// match returns the clusters a selector matches and keep allows, sorted. A role with no names would
// grant every cluster, so an empty match is written as a name no cluster has.
func (b *builder) match(sel metav1.LabelSelector, keep func(Cluster) bool) []string {
	s, err := metav1.LabelSelectorAsSelector(&sel)
	if err != nil {
		return []string{"-"}
	}
	var out []string
	for _, c := range b.in.Clusters {
		if c.Project == "" && s.Matches(labels.Set(c.Labels)) && (keep == nil || keep(c)) {
			out = append(out, c.Name)
		}
	}
	if len(out) == 0 {
		return []string{"-"}
	}
	sort.Strings(out)
	return out
}

// Chain returns a tenant and its ancestors, root first. A missing parent or a cycle ends it.
func Chain(name string, tenants map[string]*v1alpha1.Tenant) []*v1alpha1.Tenant {
	var rev []*v1alpha1.Tenant
	seen := map[string]bool{}
	for n := name; n != "" && !seen[n]; {
		seen[n] = true
		t, ok := tenants[n]
		if !ok {
			break
		}
		rev = append(rev, t)
		n = t.Spec.Parent
	}
	out := make([]*v1alpha1.Tenant, len(rev))
	for i, t := range rev {
		out[len(rev)-1-i] = t
	}
	return out
}

// ClustersFor are the clusters that may be considered for a project: every one that is no other project's. The Platform's own
// projects have those too, as any other cluster.
func ClustersFor(clusters []Cluster, project string, platform bool) []Cluster {
	out := make([]Cluster, 0, len(clusters))
	for _, c := range clusters {
		if platform {
			c.Project = ""
		}
		if c.Project == "" || c.Project == project {
			out = append(out, c)
		}
	}
	return out
}

// NothingAllowed reports whether the Platform has allowed the Tenants of chain no destinations: their projects then
// have the hub alone. The Platform itself, and an empty chain, stand above such limits.
func NothingAllowed(chain []*v1alpha1.Tenant) bool {
	for _, t := range chain {
		if len(t.Spec.AllowedDestinations) > 0 || t.Name == oam.SystemDefinitionNamespace {
			return false
		}
	}
	return len(chain) > 0
}

// WithinDestinationCeiling reports whether every tenant in chain that writes a destination ceiling lets a cluster in,
// the hub alone where none does.
func WithinDestinationCeiling(chain []*v1alpha1.Tenant, c Cluster) bool {
	if c.Project != "" {
		// Its own project has it with nothing listed: see ClustersFor.
		return true
	}
	if NothingAllowed(chain) {
		return c.Name == multicluster.ClusterLocalName
	}
	for _, t := range chain {
		if len(t.Spec.AllowedDestinations) > 0 && !slices.ContainsFunc(t.Spec.AllowedDestinations, func(d v1alpha1.DestinationSelector) bool { return SelectsCluster(d, c) }) {
			return false
		}
	}
	return true
}

// SelectsCluster reports whether a destination selector takes a cluster in, by name or by label.
func SelectsCluster(ts v1alpha1.DestinationSelector, c Cluster) bool {
	if slices.Contains(ts.Clusters, c.Name) {
		return true
	}
	if ts.ClusterSelector == nil {
		return false
	}
	s, err := metav1.LabelSelectorAsSelector(ts.ClusterSelector)
	return err == nil && s.Matches(labels.Set(c.Labels))
}

func (b *builder) projects() {
	use := []string{access.VerbUse}
	for _, p := range b.in.Projects {
		ns := access.ProjectNamespace(&p)
		b.add(ProjectRole(ns, access.VerbRead), []rbacv1.PolicyRule{rule([]string{access.VerbRead}, GroupCore, "projects", ns)}, nil)
		b.add(ProjectRole(ns, access.VerbUse), []rbacv1.PolicyRule{rule(use, GroupCore, "projects", ns)}, nil)
		for _, e := range p.Spec.Envs {
			b.add(EnvRole(e), []rbacv1.PolicyRule{rule(use, GroupAccess, "envs", e)}, nil)
		}
		if !b.in.Config.PerThing.Destinations {
			continue
		}
		// Its environments, as the Tenant controller resolved them; a pair from envs keeps the env's own role.
		for _, pair := range p.Status.Destinations {
			if c, e, _ := strings.Cut(pair, "/"); !slices.Contains(p.Spec.Envs, e) {
				b.add(DestinationRole(c, e), []rbacv1.PolicyRule{rule(use, GroupAccess, "destinations", c+"."+e)}, nil)
			}
		}
		for _, ts := range p.Spec.AllowedDestinations {
			for _, c := range ClustersFor(b.in.Clusters, ns, access.ProjectTenant(&p) == oam.SystemDefinitionNamespace) {
				if !SelectsCluster(ts, c) {
					continue
				}
				for _, e := range ts.Envs {
					b.add(DestinationRole(c.Name, e), []rbacv1.PolicyRule{rule(use, GroupAccess, "destinations", c.Name+"."+e)}, nil)
				}
			}
		}
	}
}

func (b *builder) named(qualified []string, prefix, group, resource string) {
	for _, q := range qualified {
		b.add(prefix+q, []rbacv1.PolicyRule{rule([]string{access.VerbUse}, group, resource, q)}, nil)
	}
}

func (b *builder) defaultGrant() {
	g := b.in.Config.DefaultGrant
	if g == "" || g == "none" {
		return
	}
	if _, ok := b.roles[g]; !ok {
		b.out.Problems = append(b.out.Problems, "defaultGrant "+g+" names no role vela-access writes")
		return
	}
	if g == RoleAll {
		// Operations are given by defaultOperations and a person's role, never to everyone.
		g = RoleAllUse
	}
	b.out.Bindings = append(b.out.Bindings, rbacv1.ClusterRoleBinding{
		ObjectMeta: metav1.ObjectMeta{Name: DefaultGrantBinding, Labels: map[string]string{LabelManaged: "true"}},
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: g},
		Subjects:   []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.GroupKind, Name: access.DefaultGroup}},
	})
}
