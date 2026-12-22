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
	"sort"
	"strings"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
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
	// AnnotationVelaUXOwner is the VelaUX project's owner, on its Tenant.
	AnnotationVelaUXOwner = "velaux.oam.dev/owner"
	// AnnotationVelaUXTargets are the VelaUX project's named targets, as JSON by name, on its Tenant. They are not
	// the Tenant's targets: those would reach every project below, where each env reaches only its own as pins.
	AnnotationVelaUXTargets = "velaux.oam.dev/targets"
	// AnnotationVelaUXEnv is the VelaUX env a Project is, by name.
	AnnotationVelaUXEnv = "velaux.oam.dev/env"
	// AnnotationVelaUXEnvTargets are the env's target names, as a JSON list, on its Project.
	AnnotationVelaUXEnvTargets = "velaux.oam.dev/env-targets"
	// AnnotationVelaUXMemberRoles are the VelaUX roles no project role stands for, as JSON lists by username, on a
	// Tenant. VelaUX still checks them; tenancy does not.
	AnnotationVelaUXMemberRoles = "velaux.oam.dev/member-roles"
)

// VelaUXTargetInfo is a named target as AnnotationVelaUXTargets holds it.
type VelaUXTargetInfo struct {
	Alias       string                 `json:"alias,omitempty"`
	Description string                 `json:"description,omitempty"`
	Cluster     string                 `json:"cluster"`
	Namespace   string                 `json:"namespace,omitempty"`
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
}

// VelaUXProject is a VelaUX project: it becomes a Tenant.
type VelaUXProject struct {
	Name, Alias, Description, Owner string
	// Namespace holds the project's Configs; it becomes the Tenant's home project.
	Namespace string
}

// VelaUXEnv is a VelaUX env: it becomes a project of its project's Tenant, on its existing namespace.
type VelaUXEnv struct {
	Name, Alias, Description, Project, Namespace string
	Targets                                      []string
}

// VelaUXTarget is a delivery target: a cluster and a namespace, pinned on its env's project.
type VelaUXTarget struct {
	Name, Alias, Description, Project, Cluster, Namespace string
	Variable                                              map[string]interface{}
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

// VelaUXMigration is what migration writes: a Tenant per VelaUX project, a Project per env namespace (adopted,
// nothing moves), and a report of what it could not map.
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

// FromVelaUX maps VelaUX's projects, envs, targets and members onto Tenants and Projects (KEP-2.36, VelaUX; KEP-2.37,
// Migration). Members are the users VelaUX impersonates, by username. A custom role is reported, never guessed.
func FromVelaUX(d VelaUXData) VelaUXMigration {
	var out VelaUXMigration
	d, out.Synced = madeInVelaUX(d)
	report := func(format string, args ...interface{}) {
		out.Report = append(out.Report, fmt.Sprintf(format, args...))
	}
	targets := map[string]VelaUXTarget{}
	named := map[string]map[string]VelaUXTargetInfo{}
	for _, t := range d.Targets {
		targets[t.Project+"/"+t.Name] = t
		if named[t.Project] == nil {
			named[t.Project] = map[string]VelaUXTargetInfo{}
		}
		named[t.Project][t.Name] = VelaUXTargetInfo{Alias: t.Alias, Description: t.Description, Cluster: t.Cluster, Namespace: t.Namespace, Variable: t.Variable}
	}
	byProject := map[string][]v1alpha1.Member{}
	custom := map[string]map[string][]string{}
	for _, m := range d.Members {
		seen := map[v1alpha1.ProjectRole]bool{}
		for _, r := range m.Roles {
			role, ok := VelaUXRoles[r]
			if !ok {
				report("user %s holds custom role %s in VelaUX project %s (permissions %s): VelaUX keeps it, tenancy does not; give them a project role on Tenant %s",
					m.Username, r, m.Project, strings.Join(d.Roles[m.Project][r], ", "), m.Project)
				if custom[m.Project] == nil {
					custom[m.Project] = map[string][]string{}
				}
				custom[m.Project][m.Username] = append(custom[m.Project][m.Username], r)
				continue
			}
			if seen[role] {
				continue
			}
			seen[role] = true
			byProject[m.Project] = append(byProject[m.Project], v1alpha1.Member{Role: role,
				Subject: rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: m.Username}})
		}
	}
	projects := map[string]*v1alpha1.Project{}
	reserved := map[string]bool{}
	project := func(ns, tenant, from string) *v1alpha1.Project {
		if reservedNamespace(ns) {
			if !reserved[ns] {
				reserved[ns] = true
				report("namespace %s, of VelaUX project %s, is KubeVela's own: the Platform Tenant holds it, so add its people there", ns, tenant)
			}
			return nil
		}
		if p, ok := projects[ns]; ok {
			if ProjectTenant(p) != tenant {
				report("namespace %s is used by VelaUX projects %s and %s: it stays in %s; move it by hand", ns, ProjectTenant(p), tenant, ProjectTenant(p))
				return nil
			}
			return p
		}
		p := AdoptingProject(ns, tenant)
		p.Annotations[AnnotationMigratedFrom] = from
		projects[ns] = p
		return p
	}
	for _, up := range d.Projects {
		home := up.Namespace
		if home == "" {
			home = up.Name
		}
		members := byProject[up.Name]
		sort.SliceStable(members, func(i, j int) bool { return members[i].Subject.Name < members[j].Subject.Name })
		t := v1alpha1.Tenant{TypeMeta: metav1.TypeMeta{APIVersion: v1alpha1.SchemeGroupVersion.String(), Kind: "Tenant"},
			ObjectMeta: metav1.ObjectMeta{Name: up.Name, Annotations: map[string]string{AnnotationMigratedFrom: "velaux project " + up.Name}},
			Spec:       v1alpha1.TenantSpec{Members: members}}
		setNonEmpty(t.Annotations, AnnotationAlias, up.Alias)
		setNonEmpty(t.Annotations, AnnotationDescription, up.Description)
		setNonEmpty(t.Annotations, AnnotationVelaUXOwner, up.Owner)
		if !reservedNamespace(home) {
			t.Spec.Namespace = home
		}
		if len(custom[up.Name]) > 0 {
			b, _ := json.Marshal(custom[up.Name])
			t.Annotations[AnnotationVelaUXMemberRoles] = string(b)
		}
		if len(named[up.Name]) > 0 {
			b, _ := json.Marshal(named[up.Name])
			t.Annotations[AnnotationVelaUXTargets] = string(b)
		}
		out.Tenants = append(out.Tenants, t)
		project(home, up.Name, "velaux project "+up.Name+" (its Configs)")
	}
	for _, e := range d.Envs {
		p := project(e.Namespace, e.Project, "velaux env "+e.Name)
		if p == nil {
			continue
		}
		p.Annotations[AnnotationVelaUXEnv] = e.Name
		setNonEmpty(p.Annotations, AnnotationAlias, e.Alias)
		setNonEmpty(p.Annotations, AnnotationDescription, e.Description)
		if len(e.Targets) > 0 {
			b, _ := json.Marshal(e.Targets)
			p.Annotations[AnnotationVelaUXEnvTargets] = string(b)
		}
		for _, name := range e.Targets {
			t, ok := targets[e.Project+"/"+name]
			if !ok {
				report("env %s names target %s, which VelaUX project %s does not have: skipped", e.Name, name, e.Project)
				continue
			}
			if t.Namespace == "" {
				report("target %s names no namespace: pinned as %s/%s, the env's namespace", t.Name, t.Cluster, e.Namespace)
			}
			if pin, ok := VelaUXPin(VelaUXTargetInfo{Cluster: t.Cluster, Namespace: t.Namespace}, e.Namespace); ok {
				p.Spec.AllowedDestinations = append(p.Spec.AllowedDestinations, pin)
			}
		}
	}
	for _, ns := range sortedKeys(projects) {
		out.Projects = append(out.Projects, *projects[ns])
	}
	for i := range out.Tenants {
		AllowWhatProjectsReach(&out.Tenants[i], projects)
	}
	users := make([]string, 0, len(d.PlatformRoles))
	for u := range d.PlatformRoles {
		users = append(users, u)
	}
	sort.Strings(users)
	for _, u := range users {
		report("user %s holds VelaUX platform roles %s: there is no hub membership to map them to yet; bind them as hub admins are bound today",
			u, strings.Join(d.PlatformRoles[u], ", "))
	}
	return out
}

// AllowWhatProjectsReach sets a migrated Tenant's allowed destinations to what its Projects are pinned to, so that
// migrating takes no cluster from them.
func AllowWhatProjectsReach(t *v1alpha1.Tenant, projects map[string]*v1alpha1.Project) {
	envs := map[string]map[string]bool{}
	for _, p := range projects {
		if ProjectTenant(p) != t.Name {
			continue
		}
		for _, d := range p.Spec.AllowedDestinations {
			for _, c := range d.Clusters {
				if envs[c] == nil {
					envs[c] = map[string]bool{}
				}
				for _, e := range d.Envs {
					envs[c][e] = true
				}
			}
		}
	}
	t.Spec.AllowedDestinations = nil
	for _, c := range sortedKeys(envs) {
		t.Spec.AllowedDestinations = append(t.Spec.AllowedDestinations, v1alpha1.DestinationSelector{Clusters: []string{c}, Envs: sortedKeys(envs[c])})
	}
}

// VelaUXPin is the pin a VelaUX target is on the env whose namespace is ns. A target naming no namespace deploys to
// the env's; the env's own namespace on the hub needs no pin.
func VelaUXPin(t VelaUXTargetInfo, ns string) (v1alpha1.DestinationSelector, bool) {
	env := t.Namespace
	if env == "" {
		env = ns
	}
	if t.Cluster == multicluster.ClusterLocalName && env == ns {
		return v1alpha1.DestinationSelector{}, false
	}
	return v1alpha1.DestinationSelector{Clusters: []string{t.Cluster}, Envs: []string{env}}, true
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

// AdoptingProject is the Project of tenant that adopts the VelaUX namespace ns, named for it without the Tenant's
// prefix, so the namespace keeps its name.
func AdoptingProject(ns, tenant string) *v1alpha1.Project {
	name := strings.TrimPrefix(ns, tenant+"-")
	if name == "" {
		name = ns
	}
	return &v1alpha1.Project{TypeMeta: metav1.TypeMeta{APIVersion: v1alpha1.SchemeGroupVersion.String(), Kind: "Project"},
		ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace(tenant), Name: name, Annotations: map[string]string{}},
		Spec:       v1alpha1.ProjectSpec{Namespace: ns}}
}
