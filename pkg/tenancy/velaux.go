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
	authorizationv1 "k8s.io/api/authorization/v1"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// What VelaUX keeps on Tenants and Projects that their specs do not hold: names, aliases and descriptions as people
// know them, and its named targets.
const (
	// AnnotationMigratedFrom marks a Tenant or Project written from VelaUX's datastore, with the record it came from.
	AnnotationMigratedFrom = "tenant.oam.dev/migrated-from"
	// AnnotationAlias and AnnotationDescription are a Tenant's or Project's display name and description.
	AnnotationAlias       = "tenant.oam.dev/alias"
	AnnotationDescription = "tenant.oam.dev/description"
	// AnnotationVelaUXOwner is the VelaUX project's owner, on its Project.
	AnnotationVelaUXOwner = "velaux.oam.dev/owner"
	// AnnotationVelaUXEnv is VelaUX's name for the project's default environment, where an env was in its namespace.
	AnnotationVelaUXEnv = "velaux.oam.dev/env"
	// AnnotationVelaUXEnvironments and AnnotationVelaUXTargets are how people know the project's environments and
	// targets, VelaUXInfo as JSON by name.
	AnnotationVelaUXEnvironments = "velaux.oam.dev/environments"
	AnnotationVelaUXTargets      = "velaux.oam.dev/targets"
	// AnnotationVelaUXMemberRoles are the VelaUX roles no project role stands for, as JSON lists by username, on a
	// Project. VelaUX still checks them; tenancy does not.
	AnnotationVelaUXMemberRoles = "velaux.oam.dev/member-roles"
)

// MigratedTenant holds the projects no label assigns to a Tenant, until each is moved to its team's.
const MigratedTenant = "migrated"

// VelaUXInfo is what VelaUX keeps of an environment or target that a Project's spec does not hold.
type VelaUXInfo struct {
	// Name is what VelaUX called it before it was the Project's, where VelaUX's names were unique across the hub.
	Name        string                 `json:"name,omitempty"`
	Alias       string                 `json:"alias,omitempty"`
	Description string                 `json:"description,omitempty"`
	Variable    map[string]interface{} `json:"variable,omitempty"`
}

// VelaUXData is what VelaUX's datastore holds about projects and people, whichever driver stores it. VelaUX fills
// it from its models; vela access migrate from the kubeapi driver's ConfigMaps.
type VelaUXData struct {
	Projects []VelaUXProject
	Envs     []VelaUXEnv
	Targets  []VelaUXTarget
	Members  []VelaUXMember
	// PlatformRoles are users' platform-wide roles, by username.
	PlatformRoles map[string][]string
	// Roles are the custom project roles, by project and name, with their permissions.
	Roles map[string]map[string][]string
	// Labels are those of the namespaces, by name: LabelMigrateTenant on a project's chooses its Tenant.
	Labels map[string]map[string]string
}

// VelaUXProject is a VelaUX project: it becomes a Project.
type VelaUXProject struct {
	Name, Alias, Description, Owner string
	// Namespace holds the project's Configs, and stays the project's own.
	Namespace string
}

// VelaUXEnv is a VelaUX env: it becomes an environment of its Project, on its existing namespace.
type VelaUXEnv struct {
	Name, Alias, Description, Project, Namespace string
	Targets                                      []string
}

// VelaUXTarget is a delivery target: it becomes a target of its Project.
type VelaUXTarget struct {
	Name, Alias, Description, Project, Cluster, Namespace string
	// Known is VelaUX's own name for it, kept on the Project.
	Known    string
	Variable map[string]interface{}
}

// VelaUXMember is a user's roles in a VelaUX project.
type VelaUXMember struct {
	Username, Project string
	Roles             []string
}

// VelaUXRoles map VelaUX's built-in project roles onto project roles.
var VelaUXRoles = map[string]v1alpha1.ProjectRole{
	"project-admin":  v1alpha1.ProjectRoleAdmin,
	"app-developer":  v1alpha1.ProjectRoleDeveloper,
	"project-viewer": v1alpha1.ProjectRoleViewer,
}

// VelaUXMigration is what migration writes: a Project per VelaUX project, its envs the environments (their namespaces
// adopted, nothing moves), the Tenants they go in, and a report of what it could not map.
type VelaUXMigration struct {
	Tenants  []v1alpha1.Tenant
	Projects []v1alpha1.Project
	Report   []string
	// Synced says which envs and targets were left out, having been synced from Applications rather than made in
	// VelaUX: vela access migrate reads their namespaces themselves.
	Synced []string
}

// VelaUXSyncedDescription is the description VelaUX gives a record it syncs from an Application, and
// velauxSyncedTarget the prefix of the targets it makes for one, which carry no description.
const (
	VelaUXSyncedDescription = "Automatically converted from KubeVela Application in Kubernetes."
	velauxSyncedTarget      = "syc-"
)

// madeInVelaUX is d without the envs VelaUX synced, and the targets it synced that no other env uses.
func madeInVelaUX(d VelaUXData) (VelaUXData, []string) {
	var synced []string
	var envs []VelaUXEnv
	used := map[string]bool{}
	for _, e := range d.Envs {
		if e.Description == VelaUXSyncedDescription {
			synced = append(synced, fmt.Sprintf("env %s (namespace %s) was synced from its Applications, not made in VelaUX: run vela access migrate for it", e.Name, e.Namespace))
			continue
		}
		envs = append(envs, e)
		for _, t := range e.Targets {
			used[e.Project+"/"+t] = true
		}
	}
	var targets []VelaUXTarget
	for _, t := range d.Targets {
		if strings.HasPrefix(t.Name, velauxSyncedTarget) && !used[t.Project+"/"+t.Name] {
			synced = append(synced, fmt.Sprintf("target %s was synced from Applications, not made in VelaUX: run vela access migrate for it", t.Name))
			continue
		}
		targets = append(targets, t)
	}
	d.Envs, d.Targets = envs, targets
	return d, synced
}

// FromVelaUX maps VelaUX's projects, envs, targets and members onto Projects, and the Tenants they go in (KEP-2.36,
// VelaUX; KEP-2.37, Migration). Each environment reaches what its env's targets did and no more. Members are the users
// VelaUX impersonates, by username. A custom role is reported, never guessed.
func FromVelaUX(d VelaUXData) VelaUXMigration {
	var out VelaUXMigration
	d, out.Synced = madeInVelaUX(d)
	report := func(format string, args ...interface{}) {
		out.Report = append(out.Report, fmt.Sprintf(format, args...))
	}
	members, custom := velauxMembers(d, report)
	envs, targets := map[string][]VelaUXEnv{}, map[string]map[string]VelaUXTarget{}
	for _, e := range d.Envs {
		envs[e.Project] = append(envs[e.Project], e)
	}
	for _, t := range d.Targets {
		if targets[t.Project] == nil {
			targets[t.Project] = map[string]VelaUXTarget{}
		}
		t.Known = t.Name
		targets[t.Project][t.Name] = t
	}
	held := map[string]string{}
	// claim takes ns for a VelaUX project, or says why it may not.
	claim := func(ns, project, what string) bool {
		switch by, taken := held[ns]; {
		case reservedNamespace(ns):
			report("namespace %s, of VelaUX project %s, is KubeVela's own: the Platform holds it, so add its people there", ns, project)
			return false
		case taken:
			report("%s of VelaUX project %s uses namespace %s, which project %s holds: it is left out; move its Applications by hand", what, project, ns, by)
			return false
		}
		held[ns] = project
		return true
	}
	// Every project's own namespace first: another's env may name it.
	home := map[string]string{}
	for _, up := range d.Projects {
		ns := up.Namespace
		if ns == "" {
			ns = up.Name
		}
		if claim(ns, up.Name, "the namespace") {
			home[up.Name] = ns
		}
	}
	tenants := map[string]*v1alpha1.Tenant{}
	for _, up := range d.Projects {
		tenant := DNSLabel(d.Labels[home[up.Name]][LabelMigrateTenant])
		if tenant == "" {
			tenant = MigratedTenant
		}
		if tenants[tenant] == nil {
			tenants[tenant] = MigrationTenant(tenant, "VelaUX's projects")
		}
		p := &v1alpha1.Project{TypeMeta: metav1.TypeMeta{APIVersion: v1alpha1.SchemeGroupVersion.String(), Kind: "Project"},
			ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace(tenant), Name: DNSLabel(up.Name), Annotations: map[string]string{AnnotationMigratedFrom: "velaux project " + up.Name}},
			Spec:       v1alpha1.ProjectSpec{Namespace: home[up.Name], Members: members[up.Name]}}
		setNonEmpty(p.Annotations, AnnotationAlias, up.Alias)
		setNonEmpty(p.Annotations, AnnotationDescription, up.Description)
		setNonEmpty(p.Annotations, AnnotationVelaUXOwner, up.Owner)
		if len(custom[up.Name]) > 0 {
			b, _ := json.Marshal(custom[up.Name])
			p.Annotations[AnnotationVelaUXMemberRoles] = string(b)
		}
		var mine []VelaUXEnv
		for _, e := range envs[up.Name] {
			if e.Namespace == home[up.Name] || claim(e.Namespace, up.Name, "env "+e.Name) {
				mine = append(mine, e)
			}
		}
		VelaUXEnvironments(p, mine, targets[up.Name], report)
		out.Projects = append(out.Projects, *p)
	}
	for _, name := range sortedKeys(tenants) {
		AllowWhatProjectsReach(tenants[name], out.Projects)
		out.Tenants = append(out.Tenants, *tenants[name])
	}
	for _, u := range sortedKeys(d.PlatformRoles) {
		report("user %s holds VelaUX platform roles %s: there is no hub membership to map them to yet; bind them as hub admins are bound today",
			u, strings.Join(d.PlatformRoles[u], ", "))
	}
	return out
}

// velauxMembers are each VelaUX project's members, and the custom roles no project role stands for by username.
func velauxMembers(d VelaUXData, report func(string, ...interface{})) (map[string][]v1alpha1.Member, map[string]map[string][]string) {
	members := map[string][]v1alpha1.Member{}
	custom := map[string]map[string][]string{}
	for _, m := range d.Members {
		seen := map[v1alpha1.ProjectRole]bool{}
		for _, r := range m.Roles {
			role, ok := VelaUXRoles[r]
			if !ok {
				report("user %s holds custom role %s in VelaUX project %s (permissions %s): VelaUX keeps it, tenancy does not; give them a project role on the project",
					m.Username, r, m.Project, strings.Join(d.Roles[m.Project][r], ", "))
				if custom[m.Project] == nil {
					custom[m.Project] = map[string][]string{}
				}
				custom[m.Project][m.Username] = append(custom[m.Project][m.Username], r)
				continue
			}
			if !seen[role] {
				seen[role] = true
				members[m.Project] = append(members[m.Project], v1alpha1.Member{Role: role,
					Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: m.Username}})
			}
		}
	}
	for _, list := range members {
		sort.SliceStable(list, func(i, j int) bool { return list[i].Subject.Name < list[j].Subject.Name })
	}
	return members, custom
}

// VelaUXEnvironments writes a VelaUX project's envs and their targets on its Project p.
func VelaUXEnvironments(p *v1alpha1.Project, envs []VelaUXEnv, targets map[string]VelaUXTarget, report func(string, ...interface{})) {
	about, aboutTargets := map[string]VelaUXInfo{}, map[string]VelaUXInfo{}
	hub := []string{multicluster.ClusterLocalName}
	project := v1alpha1.ProjectEnvironment{Name: v1alpha1.DefaultEnvironment, Clusters: hub}
	var list []v1alpha1.ProjectEnvironment
	names := map[string]bool{v1alpha1.DefaultEnvironment: true}
	unique := func(name string) string {
		n := name
		for i := 2; names[n]; i++ {
			n = DNSLabel(fmt.Sprintf("%s-%d", name, i))
		}
		names[n] = true
		return n
	}
	used := map[string]bool{}
	for _, e := range envs {
		env := v1alpha1.ProjectEnvironment{Name: v1alpha1.DefaultEnvironment}
		if e.Namespace == p.Spec.Namespace {
			p.Annotations[AnnotationVelaUXEnv] = e.Name
		} else {
			env.Name, env.Namespace = unique(DNSLabel(e.Name)), e.Namespace
			if env.Name != e.Name {
				report("env %s becomes environment %s", e.Name, env.Name)
			}
		}
		if e.Alias != "" || e.Description != "" {
			about[env.Name] = VelaUXInfo{Alias: e.Alias, Description: e.Description}
		}
		means := map[string]string{}
		var extra []v1alpha1.ProjectEnvironment
		for _, name := range e.Targets {
			t, ok := targets[name]
			if !ok {
				report("env %s names target %s, which its VelaUX project does not have: skipped", e.Name, name)
				continue
			}
			if used[name] {
				report("target %s is in more than one env: it stays with the first", name)
				continue
			}
			used[name] = true
			ns := t.Namespace
			if ns == "" {
				ns = e.Namespace
				report("target %s names no namespace: it is %s/%s, the env's namespace", name, t.Cluster, ns)
			}
			at := v1alpha1.DestinationSelector{Clusters: []string{t.Cluster}, Envs: []string{ns}}
			env.AllowedDestinations = append(env.AllowedDestinations, at)
			target := v1alpha1.Target{Name: DNSLabel(name), Environment: env.Name, Clusters: []string{t.Cluster}}
			switch first, there := means[t.Cluster]; {
			case !there:
				means[t.Cluster] = ns
			case first != ns:
				// An environment is one namespace a cluster, so the second is an environment of its own.
				target.Environment = unique(DNSLabel(e.Name + "-" + name))
				extra = append(extra, v1alpha1.ProjectEnvironment{Name: target.Environment, AllowedDestinations: []v1alpha1.DestinationSelector{at}})
				report("target %s is in another namespace of cluster %s than the rest of env %s: it becomes environment %s; rename it if that reads badly",
					name, t.Cluster, e.Name, target.Environment)
			}
			if target.Name != name {
				report("target %s becomes target %s", name, target.Name)
			}
			if t.Known != "" || t.Alias != "" || t.Description != "" || len(t.Variable) > 0 {
				aboutTargets[target.Name] = VelaUXInfo{Name: t.Known, Alias: t.Alias, Description: t.Description, Variable: t.Variable}
			}
			p.Spec.Targets = append(p.Spec.Targets, target)
		}
		// Its own namespace on the hub needs no more than the cluster's name, which project admins may change. On another
		// cluster the namespace is there already, so the destination names it.
		own := v1alpha1.DestinationSelector{Clusters: hub, Envs: []string{e.Namespace}}
		if !slices.ContainsFunc(env.AllowedDestinations, func(d v1alpha1.DestinationSelector) bool { return !reflect.DeepEqual(d, own) }) {
			env.AllowedDestinations, env.Clusters = nil, hub
		}
		if env.Name == v1alpha1.DefaultEnvironment {
			project = env
		} else {
			list = append(list, env)
		}
		list = append(list, extra...)
	}
	for _, name := range sortedKeys(targets) {
		if !used[name] {
			report("target %s is in no env, so it is left out: add it to the project with the environment it is for", name)
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	sort.SliceStable(p.Spec.Targets, func(i, j int) bool { return p.Spec.Targets[i].Name < p.Spec.Targets[j].Name })
	p.Spec.Environments = append([]v1alpha1.ProjectEnvironment{project}, list...)
	for key, infos := range map[string]map[string]VelaUXInfo{AnnotationVelaUXEnvironments: about, AnnotationVelaUXTargets: aboutTargets} {
		if len(infos) > 0 {
			b, _ := json.Marshal(infos)
			p.Annotations[key] = string(b)
		}
	}
}

// MigrationTenant is a Tenant migration writes, with no people: the shared one, or one a label names.
func MigrationTenant(name, from string) *v1alpha1.Tenant {
	t := &v1alpha1.Tenant{TypeMeta: metav1.TypeMeta{APIVersion: v1alpha1.SchemeGroupVersion.String(), Kind: "Tenant"},
		ObjectMeta: metav1.ObjectMeta{Name: name, Annotations: map[string]string{AnnotationMigratedFrom: from}}}
	if name == MigratedTenant {
		t.Annotations[AnnotationAlias] = "Migrated"
	}
	return t
}

// AllowWhatProjectsReach sets a migrated Tenant's allowed destinations to what its Projects' environments reach, so
// that migrating takes no cluster from them and gives them none.
func AllowWhatProjectsReach(t *v1alpha1.Tenant, projects []v1alpha1.Project) {
	at := map[string]map[string]bool{}
	add := func(clusters, envs []string) {
		for _, c := range clusters {
			if at[c] == nil {
				at[c] = map[string]bool{}
			}
			for _, e := range envs {
				at[c][e] = true
			}
		}
	}
	for i := range projects {
		p := &projects[i]
		if ProjectTenant(p) != t.Name {
			continue
		}
		for _, d := range p.Spec.AllowedDestinations {
			add(d.Clusters, d.Envs)
		}
		for _, e := range access.ProjectEnvironments(p) {
			add(e.Clusters, []string{access.EnvironmentNamespace(p, e)})
			for _, d := range e.AllowedDestinations {
				add(d.Clusters, d.Envs)
			}
		}
	}
	t.Spec.AllowedDestinations = nil
	for _, c := range sortedKeys(at) {
		t.Spec.AllowedDestinations = append(t.Spec.AllowedDestinations, v1alpha1.DestinationSelector{Clusters: []string{c}, Envs: sortedKeys(at[c])})
	}
}

var notDNS = regexp.MustCompile(`[^a-z0-9-]+`)

// DNSLabel is s as a DNS label: lower case, other characters as hyphens, at most 63 long; empty where nothing is left.
func DNSLabel(s string) string {
	s = strings.Trim(notDNS.ReplaceAllString(strings.ToLower(s), "-"), "-")
	if len(s) > 63 {
		s = strings.TrimRight(s[:63], "-")
	}
	return s
}

// reservedNamespace reports whether ns is KubeVela's or Kubernetes' own, which no Tenant or Project adopts.
func reservedNamespace(ns string) bool {
	return ns == PlatformTenant() || strings.HasPrefix(ns, "vela-") || strings.HasPrefix(ns, "kube-")
}

func setNonEmpty(m map[string]string, k, v string) {
	if v != "" {
		m[k] = v
	}
}

// VelaUXRoleOf is the built-in VelaUX role that what a person may do in a project namespace amounts to, highest
// first, or "" for none: writing accessroles is an admin's, creating applications a developer's, listing them a
// viewer's.
func VelaUXRoleOf(rules []authorizationv1.ResourceRule) string {
	switch {
	case allows(rules, "create", "access.oam.dev", "accessroles"):
		return "project-admin"
	case allows(rules, "create", "core.oam.dev", "applications"):
		return "app-developer"
	case allows(rules, "list", "core.oam.dev", "applications"):
		return "project-viewer"
	}
	return ""
}

func allows(rules []authorizationv1.ResourceRule, verb, group, resource string) bool {
	has := func(xs []string, x string) bool {
		for _, v := range xs {
			if v == x || v == "*" {
				return true
			}
		}
		return false
	}
	for _, r := range rules {
		if len(r.ResourceNames) == 0 && has(r.Verbs, verb) && has(r.APIGroups, group) && has(r.Resources, resource) {
			return true
		}
	}
	return false
}
