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
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"sort"
	"strings"
	"time"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/definition/nsrestrict"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// State is what the plan is computed from.
type State struct {
	Tenants map[string]*v1alpha1.Tenant
	// Projects are keyed by hub namespace (ProjectNamespace).
	Projects map[string]*v1alpha1.Project
	Clusters []roles.Cluster
	Roles    RoleLookup
	// Config is the access-roles Config: defaultOperations and the hub's projectRoles.
	Config roles.Config
	// Bound names, for each project to plan, the tenants whose people reach it: its own, or during a move the
	// old and the new. A project not listed (being retired, or its namespace not yet the controller's) gets
	// nothing.
	Bound map[string][]string
	// Environments are each project's environments and whether each holds its namespace, by project namespace. One
	// not listed Ready reaches nothing.
	Environments map[string][]v1alpha1.EnvironmentStatus
	// SharedNamespaces are the namespaces holding each Tenant's shared objects where that is not its own.
	SharedNamespaces map[string]string
	// AccessRoles are the AccessRoles in each project namespace, hand-written ones included: whoever assumes one
	// gets its project role's operations and destination access as well as the role itself.
	AccessRoles map[string][]accessv1alpha1.AccessRole
	// NamespaceLabels are the labels of each hub namespace a project holds, which selector grants match.
	NamespaceLabels map[string]map[string]string
	// Connections are the Platform's, from the namespace-access Configs in vela-system.
	Connections []accessrules.Connection
	// PlatformRules are the Platform's platform-namespace-access rules, from vela-system.
	PlatformRules []accessrules.PlatformNamespaceRule
	// ClusterScopedRules are the Platform's cluster-scoped-access rules for Tenants and projects, from vela-system.
	ClusterScopedRules []accessrules.ClusterScopedRule
	// Kinds are the cluster-scoped kinds a cluster's CRDs define, which group patterns match; nil finds none.
	Kinds func(cluster string) []ClusterKind
	// Names lists the objects of group/resource in a namespace, to resolve a sharing rule's globs; nil lists none.
	Names func(namespace, group, resource string) []string
	// LocalDefinitions are the definitions in each namespace but vela-system.
	LocalDefinitions map[string][]LocalDefinition
}

// Plan is everything the Tenant controller holds.
type Plan struct {
	ClusterRoles []rbacv1.ClusterRole
	// Roles are namespaced: each project's edit Role in its Tenant namespace.
	Roles               []rbacv1.Role
	ClusterRoleBindings []rbacv1.ClusterRoleBinding
	RoleBindings        []rbacv1.RoleBinding
	Projects            map[string]*ProjectResult
	Tenants             map[string]*TenantResult
	// AccessRoles are the roles members assume under standingGrants: false, one per member role per project.
	AccessRoles []accessv1alpha1.AccessRole
	// EnvBindings are members' bindings in each spoke's envs, by cluster, beside the project's deployer binding.
	EnvBindings map[string][]rbacv1.RoleBinding
	// Granted is what the Platform's rules give projects on each cluster, the hub included.
	Granted map[string]ClusterGrants
}

// ProjectResult is a project's status as the plan resolves it.
type ProjectResult struct {
	// Destinations are the allowed pairs as cluster/env.
	Destinations []string
	// EnvironmentDestinations are where each environment is, one <cluster>/<env> a cluster, in the clusters' order.
	EnvironmentDestinations map[string][]string
	// EnvironmentMessages say, by environment, where it would be and is not.
	EnvironmentMessages map[string]string
	Targets             []v1alpha1.TargetStatus
	Problems            []v1alpha1.ObjectProblem
}

// TenantResult is a tenant's status as the plan resolves it.
type TenantResult struct {
	Projects []string
	// Tenants are those directly below it.
	Tenants        []string
	OutsideCeiling []v1alpha1.ObjectProblem
	Problems       []string
}

type planner struct {
	s   State
	p   Plan
	crb map[string]*rbacv1.ClusterRoleBinding
	rb  map[string]*rbacv1.RoleBinding
	env map[string]map[string]*rbacv1.RoleBinding
	// clusters are those the project being planned may be given.
	clusters []roles.Cluster
	// parts are the roles holding part of another under a Tenant's ceilings, by name, false where nothing is left.
	parts map[string]bool
	// within is why each is outside those ceilings, or "" for one they allow whole.
	within map[string]string
}

// Compute works out the plan for s.
func Compute(s State) Plan {
	pl := &planner{s: s, clusters: roles.ClustersFor(s.Clusters, "", false), crb: map[string]*rbacv1.ClusterRoleBinding{}, rb: map[string]*rbacv1.RoleBinding{}, env: map[string]map[string]*rbacv1.RoleBinding{}, parts: map[string]bool{}, within: map[string]string{},
		p: Plan{EnvBindings: map[string][]rbacv1.RoleBinding{}, Projects: map[string]*ProjectResult{}, Tenants: map[string]*TenantResult{}}}
	for _, name := range sortedKeys(s.Tenants) {
		pl.p.Tenants[name] = &TenantResult{}
	}
	for _, name := range sortedKeys(s.Tenants) {
		if above, ok := pl.p.Tenants[s.Tenants[name].Spec.Parent]; ok {
			above.Tenants = append(above.Tenants, name)
		}
	}
	for _, name := range sortedKeys(s.Projects) {
		if t, ok := pl.p.Tenants[ProjectTenant(s.Projects[name])]; ok {
			t.Projects = append(t.Projects, s.Projects[name].Name)
		}
	}
	for _, t := range pl.p.Tenants {
		sort.Strings(t.Projects)
	}
	for _, name := range sortedKeys(s.Tenants) {
		pl.tenant(s.Tenants[name])
	}
	for _, name := range sortedKeys(s.Bound) {
		if p, ok := s.Projects[name]; ok {
			pl.project(p, s.Bound[name])
		}
	}
	pl.sharing()
	pl.platform()
	pl.proxies()
	pl.bindCluster(RoleSessionRequester, RoleSessionRequester, nil, rbacv1.Subject{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: "system:authenticated"})
	// Subjects are gathered as they come and put in order once: some bindings hold every project's people.
	for _, k := range sortedKeys(pl.crb) {
		pl.crb[k].Subjects = inOrder(pl.crb[k].Subjects)
		pl.p.ClusterRoleBindings = append(pl.p.ClusterRoleBindings, *pl.crb[k])
	}
	for _, k := range sortedKeys(pl.rb) {
		pl.rb[k].Subjects = inOrder(pl.rb[k].Subjects)
		pl.p.RoleBindings = append(pl.p.RoleBindings, *pl.rb[k])
	}
	for _, c := range sortedKeys(pl.env) {
		for _, k := range sortedKeys(pl.env[c]) {
			pl.env[c][k].Subjects = inOrder(pl.env[c][k].Subjects)
			pl.p.EnvBindings[c] = append(pl.p.EnvBindings[c], *pl.env[c][k])
		}
	}
	return pl.p
}

func (pl *planner) chain(tenant string) []*v1alpha1.Tenant {
	return roles.Chain(tenant, pl.s.Tenants)
}

func managed(extra map[string]string) map[string]string {
	l := map[string]string{LabelManaged: "true"}
	for k, v := range extra {
		l[k] = v
	}
	return l
}

func clusterRef(name string) rbacv1.RoleRef {
	return rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: name}
}

func (pl *planner) bindCluster(name, role string, lbls map[string]string, subjects ...rbacv1.Subject) {
	b, ok := pl.crb[name]
	if !ok {
		b = &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: managed(lbls)}, RoleRef: clusterRef(role)}
		pl.crb[name] = b
	}
	b.Subjects = append(b.Subjects, subjects...)
}

// byRef finds a Tenant's project by its name.
func (pl *planner) byRef(tenant, name string) *v1alpha1.Project {
	for _, p := range pl.s.Projects {
		if p.Name == name && ProjectTenant(p) == tenant {
			return p
		}
	}
	return nil
}

func (pl *planner) bindRole(namespace, name, role string, lbls map[string]string, subjects ...rbacv1.Subject) {
	pl.bind(namespace, name, role, lbls, subjects...)
	pl.rb[namespace+"/"+name].RoleRef.Kind = "Role"
}

func (pl *planner) bind(namespace, name, role string, lbls map[string]string, subjects ...rbacv1.Subject) {
	key := namespace + "/" + name
	b, ok := pl.rb[key]
	if !ok {
		b = &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name, Labels: managed(lbls)}, RoleRef: clusterRef(role)}
		pl.rb[key] = b
	}
	b.Subjects = append(b.Subjects, subjects...)
}

// shared is the namespace holding tenant's shared Configs, Secrets and definitions.
func (pl *planner) shared(tenant string) string {
	if ns := pl.s.SharedNamespaces[tenant]; ns != "" {
		return ns
	}
	return TenantNamespace(tenant)
}

func (pl *planner) tenant(t *v1alpha1.Tenant) {
	res := pl.p.Tenants[t.Name]
	if msg := ChainProblem(t.Name, pl.s.Tenants); msg != "" {
		res.Problems = append(res.Problems, msg)
		return
	}
	chain := pl.chain(t.Name)
	// The admin role reaches this Tenant and every Tenant below it; their Projects through the Tenant namespaces.
	below := pl.descendants(t.Name)
	rules := []rbacv1.PolicyRule{
		{Verbs: []string{"get", "update", "patch", "delete"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"tenants"}, ResourceNames: below},
		{Verbs: []string{"create"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"tenants"}},
	}
	pl.p.ClusterRoles = append(pl.p.ClusterRoles, rbacv1.ClusterRole{
		ObjectMeta: metav1.ObjectMeta{Name: TenantAdminRole(t.Name), Labels: managed(map[string]string{LabelTenant: t.Name})}, Rules: rules})
	if admins := pl.admins(t); len(admins) > 0 {
		pl.bindCluster(TenantAdminRole(t.Name), TenantAdminRole(t.Name), map[string]string{LabelTenant: t.Name}, admins...)
		for _, d := range below {
			pl.bind(TenantNamespace(d), TenantAdminRole(t.Name), RoleTenantAdmin, map[string]string{LabelTenant: t.Name}, admins...)
			if shared := pl.shared(d); shared != TenantNamespace(d) {
				pl.bind(shared, TenantAdminRole(t.Name), RoleTenantAdmin, map[string]string{LabelTenant: t.Name}, admins...)
			}
			// Every Tenant's definitions are its own admins', and its ancestors'.
			for _, k := range LocalDefinitionKinds(pl.chain(d), &v1alpha1.Project{}) {
				pl.bind(pl.shared(d), RoleAuthorPrefix+string(k), RoleAuthorPrefix+string(k), map[string]string{LabelTenant: d}, admins...)
			}
		}
	}
	for _, ar := range pl.s.AccessRoles[TenantNamespace(t.Name)] {
		if ar.Spec.Role != RoleTenantAuthorName {
			continue
		}
		who := rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: TenantNamespace(t.Name), Name: sessions.RoleAccount(ar.Name)}
		for _, k := range LocalDefinitionKinds(chain, &v1alpha1.Project{}) {
			pl.bind(pl.shared(t.Name), RoleAuthorPrefix+string(k), RoleAuthorPrefix+string(k), map[string]string{LabelTenant: t.Name}, who)
		}
	}
	// Assume-only admins take tenant-admin for a session, under the rules the level above set in adminSessions.
	if assumers := assumeAdmins(t); len(assumers) > 0 {
		spec := accessv1alpha1.AccessRoleSpec{Role: RoleTenantAdminName, AssumableBy: assumers}
		addLimits(&spec, t.Spec.AdminSessions)
		spec = withDefaults(spec)
		var above []rbacv1.Subject
		for _, a := range chain[1:] {
			above = mergeSubjects(above, pl.admins(a))
		}
		if a := spec.RequireApproval; a != nil {
			ap := t.Spec.AdminSessions.Approval.Approvers
			a.Approvers = mergeSubjects(nil, ap.Subjects)
			if ap.RoleHolders {
				a.Approvers = mergeSubjects(a.Approvers, holdingAdmins(t))
			}
			if ap.ProjectAdmins {
				a.Approvers = mergeSubjects(a.Approvers, above)
			}
		}
		if len(spec.Limits) > 0 {
			spec.ExemptionApprovers = above
		}
		pl.p.AccessRoles = append(pl.p.AccessRoles, accessv1alpha1.AccessRole{ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace(t.Name),
			Name: RoleTenantAdminName, Labels: managed(map[string]string{LabelTenant: t.Name})}, Spec: spec})
	}
	group := rbacv1.Subject{APIGroup: rbacv1.GroupName, Kind: rbacv1.GroupKind, Name: access.TenantGroup(t.Name)}
	for _, g := range t.Spec.Grants {
		if _, msg := pl.whatIsLeft(g, chain); msg != "" {
			res.Problems = append(res.Problems, "grant withheld: "+msg)
			if t.Spec.Parent != "" {
				if parent, ok := pl.p.Tenants[t.Spec.Parent]; ok {
					parent.OutsideCeiling = append(parent.OutsideCeiling, v1alpha1.ObjectProblem{Kind: "Tenant", Name: t.Name, Reason: msg})
				}
			}
			continue
		}
		pl.bindCluster(TenantGrantBinding(t.Name, g), g, map[string]string{LabelTenant: t.Name}, group)
	}
	for _, o := range t.Spec.Operations {
		if msg := pl.mayRun(o, chain); msg != "" {
			res.Problems = append(res.Problems, "operation withheld: "+msg)
		}
	}
	account := rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: TenantNamespace(t.Name), Name: access.TenantDefinitionAccount}
	pl.inherited(TenantNamespace(t.Name), chain, map[string]string{LabelTenant: t.Name}, account)
	pl.defaultWithin(TenantNamespace(t.Name), chain, map[string]string{LabelTenant: t.Name}, account)
}

// descendants returns a tenant and every tenant below it, sorted.
func (pl *planner) descendants(name string) []string {
	out := []string{name}
	for _, n := range sortedKeys(pl.s.Tenants) {
		if n == name {
			continue
		}
		for _, a := range pl.chain(n) {
			if a.Name == name {
				out = append(out, n)
				break
			}
		}
	}
	sort.Strings(out)
	return out
}

func saSubject(project string) rbacv1.Subject {
	return rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Name: access.ProjectServiceAccount, Namespace: project}
}

//
//nolint:gocyclo // one flat pass over what a project is given
func (pl *planner) project(p *v1alpha1.Project, bound []string) {
	res := &ProjectResult{}
	tenant, ns := ProjectTenant(p), ProjectNamespace(p)
	pl.p.Projects[ns] = res
	pl.clusters = roles.ClustersFor(pl.s.Clusters, ns, tenant == PlatformTenant())
	problem := func(kind, name, reason string) {
		res.Problems = append(res.Problems, v1alpha1.ObjectProblem{Kind: kind, Name: name, Reason: reason})
		if t, ok := pl.p.Tenants[tenant]; ok {
			t.OutsideCeiling = append(t.OutsideCeiling, v1alpha1.ObjectProblem{Kind: "Project", Name: p.Name, Reason: reason})
		}
	}
	if msg := ChainProblem(tenant, pl.s.Tenants); msg != "" {
		problem("Tenant", tenant, msg)
		return
	}
	chain := pl.chain(tenant)
	if msg := NameWithinCeiling(chain, p.Name); msg != "" {
		problem("Project", p.Name, msg)
	}
	lbl := map[string]string{LabelProject: ns}
	sa := saSubject(ns)

	// People: admins of every tenant above, members of every tenant above, and the project's own members. A member
	// holds their role and may assume the roles they list. Under standingGrants: false anywhere in the chain, members
	// (people and groups, not ServiceAccounts) assume their role for a session instead; tenant admins keep theirs.
	standing := true
	for _, t := range chain {
		standing = standing && t.StandingGrantsEnabled()
	}
	people := map[v1alpha1.ProjectRole][]rbacv1.Subject{}
	assumers := map[v1alpha1.ProjectRole][]rbacv1.Subject{}
	member := func(m v1alpha1.Member) {
		if m.Role != "" {
			if standing || m.Subject.Kind == rbacv1.ServiceAccountKind {
				people[m.Role] = append(people[m.Role], m.Subject)
			} else {
				assumers[m.Role] = append(assumers[m.Role], m.Subject)
			}
		}
		for _, role := range m.Assume {
			assumers[role] = append(assumers[role], m.Subject)
		}
	}
	for _, tn := range bound {
		for _, t := range pl.chain(tn) {
			people[v1alpha1.ProjectRoleAdmin] = append(people[v1alpha1.ProjectRoleAdmin], pl.admins(t)...)
			for _, m := range t.Spec.Members {
				member(m)
			}
		}
	}
	for _, m := range p.Spec.Members {
		member(m)
	}
	for role, subjects := range people {
		if len(subjects) > 0 {
			pl.bind(ns, ProjectRoleName(role), ProjectRoleName(role), lbl, subjects...)
		}
	}
	roleNames := make([]string, 0, len(assumers))
	for role := range assumers {
		roleNames = append(roleNames, string(role))
	}
	sort.Strings(roleNames)
	admins := mergeSubjects(people[v1alpha1.ProjectRoleAdmin], assumers[v1alpha1.ProjectRoleAdmin])
	var tenantAdmins []rbacv1.Subject
	for _, t := range chain {
		tenantAdmins = mergeSubjects(tenantAdmins, pl.admins(t))
	}
	for _, name := range roleNames {
		role := v1alpha1.ProjectRole(name)
		spec := sessionSpec(chain, role)
		spec.Role, spec.AssumableBy = string(role), mergeSubjects(nil, assumers[role])
		if spec.RequireApproval != nil {
			var approvers []rbacv1.Subject
			for _, t := range chain {
				ap := t.Spec.ProjectRoles[role].Sessions
				if ap == nil || ap.Approval == nil {
					continue
				}
				approvers = mergeSubjects(approvers, ap.Approval.Approvers.Subjects)
				if ap.Approval.Approvers.ProjectAdmins {
					approvers = mergeSubjects(approvers, admins)
				}
				if ap.Approval.Approvers.RoleHolders {
					approvers = mergeSubjects(approvers, mergeSubjects(people[role], assumers[role]))
				}
			}
			spec.RequireApproval.Approvers = approvers
		}
		// An exemption from the limits comes from above the role, never a peer: the tenants' admins, and the
		// project's admins for a role below admin.
		if len(spec.Limits) > 0 {
			spec.ExemptionApprovers = tenantAdmins
			if role != v1alpha1.ProjectRoleAdmin {
				spec.ExemptionApprovers = mergeSubjects(tenantAdmins, admins)
			}
		}
		pl.p.AccessRoles = append(pl.p.AccessRoles, accessv1alpha1.AccessRole{
			ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: string(role), Labels: managed(lbl)}, Spec: spec})
	}
	// Whoever is the project's admin, standing or in a session, edits its description, members and environments through a
	// Role in the Tenant namespace.
	edit := ProjectEditRole(p.Name)
	pl.p.Roles = append(pl.p.Roles, rbacv1.Role{
		ObjectMeta: metav1.ObjectMeta{Namespace: p.Namespace, Name: edit, Labels: managed(lbl)},
		Rules:      []rbacv1.PolicyRule{{Verbs: []string{"get", "update", "patch"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"projects"}, ResourceNames: []string{p.Name}}}})

	// Authors get the definition kinds the chain and the project allow.
	if authors := people[v1alpha1.ProjectRoleAuthor]; len(authors) > 0 {
		for _, k := range LocalDefinitionKinds(chain, p) {
			pl.bind(ns, RoleAuthorPrefix+string(k), RoleAuthorPrefix+string(k), lbl, authors...)
		}
	}

	grant := func(role string) {
		if msg := pl.grantWithin(ns, role, chain, lbl, sa); msg != "" {
			problem("Grant", role, msg)
		}
	}
	for _, g := range p.Spec.Grants {
		grant(g)
	}
	pl.inherited(ns, chain, lbl, sa)
	pl.defaultWithin(ns, chain, lbl, sa)
	// The project is one identity, so what a selector gives any hub namespace it holds, it has.
	held := []string{ns}
	for _, e := range p.Spec.Environments {
		if e.Namespace != "" && pl.holds(ns, e.Name) {
			held = append(held, e.Namespace)
		}
	}
	pl.localDefinitions(p, held, chain, problem)
	selected := map[string]bool{}
	for _, at := range held {
		for _, g := range SelectorGrants(chain, at, pl.s.NamespaceLabels[at]) {
			if !selected[g] {
				selected[g] = true
				grant(g)
			}
		}
	}

	// Clusters and envs are granted independently; a pin grants one pair.
	clusters := pl.resolveClusters(p.Spec.Clusters, chain, chain, problem)
	for _, c := range clusters {
		pl.bind(ns, c.role, c.role, lbl, sa)
	}
	destinations := map[string]bool{}
	for _, e := range p.Spec.Envs {
		ok := true
		for _, c := range clusters {
			for _, m := range c.members {
				if msg := DestinationWithinCeiling(chain, m, e); msg != "" {
					problem("Env", e, msg)
					ok = false
				}
			}
		}
		if !ok {
			continue
		}
		pl.bind(ns, roles.EnvRole(e), roles.EnvRole(e), lbl, sa)
		for _, c := range clusters {
			for _, m := range c.members {
				if m.Name == multicluster.ClusterLocalName && e != ns && pl.s.Projects[e] != nil {
					problem("Destination", m.Name+"/"+e, e+" is project "+e+"'s namespace")
					continue
				}
				destinations[m.Name+"/"+e] = true
			}
		}
	}
	for _, ts := range p.Spec.AllowedDestinations {
		for _, c := range pl.clusters {
			if !roles.SelectsCluster(ts, c) {
				continue
			}
			for _, e := range ts.Envs {
				if msg := DestinationWithinCeiling(chain, c, e); msg != "" {
					problem("Destination", c.Name+"/"+e, msg)
					continue
				}
				if c.Name == multicluster.ClusterLocalName && e != ns && pl.s.Projects[e] != nil {
					problem("Destination", c.Name+"/"+e, e+" is project "+e+"'s namespace")
					continue
				}
				role := roles.DestinationRole(c.Name, e)
				// A pin is allowed alone. Binding its cluster too would let every env in envs onto it.
				pl.bind(ns, role, role, lbl, sa)
				destinations[c.Name+"/"+e] = true
			}
		}
	}
	pl.environments(p, chain, clusters, res, destinations, lbl, problem)
	res.Destinations = sortedKeys(destinations)
	pl.targets(p, chain, res, destinations, problem)

	// Operations go to each role's people: its standing members, and its ServiceAccount when members assume it.
	operating := map[v1alpha1.ProjectRole][]rbacv1.Subject{}
	for role, who := range people {
		operating[role] = append(operating[role], who...)
	}
	for role := range assumers {
		operating[role] = append(operating[role], rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: ns, Name: sessions.RoleAccount(string(role))})
	}
	for _, ar := range pl.s.AccessRoles[ns] {
		if role := v1alpha1.ProjectRole(ar.Spec.Role); role != "" && ar.Spec.Role != RoleTenantAdminName && ar.Spec.Role != RoleTenantAuthorName {
			operating[role] = append(operating[role], rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: ns, Name: sessions.RoleAccount(ar.Name)})
		}
	}
	// A Tenant role confers its project role in every project of the Tenant and the Tenants below.
	for _, tn := range bound {
		for _, t := range pl.chain(tn) {
			tns := TenantNamespace(t.Name)
			if tns == ns {
				continue
			}
			for _, ar := range pl.s.AccessRoles[tns] {
				role := v1alpha1.ProjectRole(ar.Spec.Role)
				if role == "" || ar.Spec.Role == RoleTenantAdminName || ar.Spec.Role == RoleTenantAuthorName {
					continue
				}
				who := rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: tns, Name: sessions.RoleAccount(ar.Name)}
				pl.bind(ns, ProjectRoleName(role), ProjectRoleName(role), lbl, who)
				operating[role] = append(operating[role], who)
			}
		}
	}
	if who := operating[v1alpha1.ProjectRoleAdmin]; len(who) > 0 {
		pl.bindRole(p.Namespace, edit, edit, lbl, who...)
	}
	pl.operations(p, chain, operating, res.Destinations, lbl, problem)
	pl.destinationAccess(p, chain, operating, res.Destinations)
	// The identity writes in its own namespace, and in each env it may deploy to on the hub; spokes get theirs
	// through the gateway (RemoteDestinations).
	pl.bind(ns, RoleDeployer, RoleDeployer, lbl, sa)
	pl.hubEnvironments(p, operating, people[v1alpha1.ProjectRoleAuthor], chain, lbl)
	for _, t := range res.Destinations {
		cluster, env, _ := strings.Cut(t, "/")
		if cluster == multicluster.ClusterLocalName && env != ns {
			pl.bind(env, DestinationBinding(ns), RoleDeployer, map[string]string{LabelProject: ns, LabelEnvBinding: "true"}, sa)
		}
	}

	// Reach: reads and uses inside the Tenant, by project name, and what an ancestor shares.
	cross := func(to, verb string) {
		pl.bind(ns, roles.ProjectRole(to, verb), roles.ProjectRole(to, verb), lbl, sa)
		k8s := RoleProjectReader
		if verb == access.VerbUse {
			k8s = RoleProjectUser
		}
		pl.bind(to, ReachBinding(ns, verb), k8s, map[string]string{LabelProject: ns}, sa)
	}
	for verb, list := range map[string][]string{access.VerbRead: p.Spec.Reads, access.VerbUse: p.Spec.Uses} {
		for _, to := range list {
			if target := pl.byRef(tenant, to); target == nil {
				problem("Reach", to, fmt.Sprintf("Tenant %s has no project %s", tenant, to))
			} else {
				cross(ProjectNamespace(target), verb)
			}
		}
	}
}

// proxies lets each project through the hub's cluster proxy to every cluster it has a destination on.
func (pl *planner) proxies() {
	byCluster := map[string][]rbacv1.Subject{}
	for _, name := range sortedKeys(pl.p.Projects) {
		for _, t := range pl.p.Projects[name].Destinations {
			cluster, _, _ := strings.Cut(t, "/")
			if cluster != multicluster.ClusterLocalName {
				byCluster[cluster] = append(byCluster[cluster], saSubject(name))
			}
		}
	}
	for _, c := range sortedKeys(byCluster) {
		pl.p.ClusterRoles = append(pl.p.ClusterRoles, rbacv1.ClusterRole{
			ObjectMeta: metav1.ObjectMeta{Name: ProxyRole(c), Labels: managed(nil)},
			// Every verb: the gateway authorises the proxied request's own verb, on this one cluster.
			Rules: []rbacv1.PolicyRule{{Verbs: []string{rbacv1.VerbAll}, APIGroups: []string{"cluster.core.oam.dev"},
				Resources: []string{"clustergateways/proxy"}, ResourceNames: []string{c}}}})
		pl.bindProxy(c, byCluster[c])
	}
}

// proxyShards is how many bindings hold those who may go through the gateway to one cluster. In one, everyone of
// every project deploying there would outgrow what etcd stores, and be written again for each who joins.
const proxyShards = 16

// bindProxy lets subjects through the gateway to cluster, each in a binding that is the same however many others there are.
func (pl *planner) bindProxy(cluster string, subjects []rbacv1.Subject) {
	for _, s := range subjects {
		h := fnv.New32a()
		_, _ = h.Write([]byte(s.Kind + "/" + s.Namespace + "/" + s.Name))
		pl.bindCluster(fmt.Sprintf("%s:%d", ProxyRole(cluster), h.Sum32()%proxyShards), ProxyRole(cluster), nil, s)
	}
}

// RemoteDestinations are the env bindings to write on each spoke: cluster, then env, then the projects deploying there.
func (p Plan) RemoteDestinations() map[string]map[string][]string {
	out := map[string]map[string][]string{}
	for _, name := range sortedKeys(p.Projects) {
		for _, t := range p.Projects[name].Destinations {
			cluster, env, _ := strings.Cut(t, "/")
			if cluster == multicluster.ClusterLocalName {
				continue
			}
			if out[cluster] == nil {
				out[cluster] = map[string][]string{}
			}
			out[cluster][env] = append(out[cluster][env], name)
		}
	}
	return out
}

type resolvedCluster struct {
	role    string
	members []roles.Cluster
}

// resolveClusters finds the clusters entries name, each a cluster or set:<name>, leaving out those outside ceiling.
// Sets are looked up along chain.
func (pl *planner) resolveClusters(entries []string, ceiling, chain []*v1alpha1.Tenant, problem func(kind, name, reason string)) []resolvedCluster {
	byName := map[string]roles.Cluster{}
	for _, c := range pl.clusters {
		byName[c.Name] = c
	}
	var out []resolvedCluster
	for _, entry := range entries {
		if set, ok := strings.CutPrefix(entry, "set:"); ok {
			rc, found := pl.resolveSet(set, chain)
			if !found {
				problem("Cluster", entry, fmt.Sprintf("no set %s in the tenant or the hub", set))
				continue
			}
			bad := false
			for _, m := range rc.members {
				if msg := ClusterWithinCeiling(ceiling, m); msg != "" {
					problem("Cluster", entry, msg)
					bad = true
				}
			}
			if !bad {
				out = append(out, rc)
			}
			continue
		}
		c, ok := byName[entry]
		if !ok {
			why := fmt.Sprintf("cluster %s is not joined", entry)
			if slices.ContainsFunc(pl.s.Clusters, func(c roles.Cluster) bool { return c.Name == entry }) {
				why = outsideDestinations(entry)
			}
			problem("Cluster", entry, why)
			continue
		}
		if msg := ClusterWithinCeiling(ceiling, c); msg != "" {
			problem("Cluster", entry, msg)
			continue
		}
		out = append(out, resolvedCluster{role: roles.ClusterRole(entry), members: []roles.Cluster{c}})
	}
	return out
}

// resolveSet finds a set by name: the nearest tenant in the chain that names it, else the hub's.
func (pl *planner) resolveSet(name string, chain []*v1alpha1.Tenant) (resolvedCluster, bool) {
	for i := len(chain) - 1; i >= 0; i-- {
		for _, s := range chain[i].Spec.Sets {
			if s.Name == name {
				return resolvedCluster{role: roles.TenantClusterSetRole(chain[i].Name, name), members: pl.members(s.Selector, chain[:i+1])}, true
			}
		}
	}
	r, ok := pl.s.Roles(roles.ClusterSetRole(name))
	if !ok {
		return resolvedCluster{}, false
	}
	rc := resolvedCluster{role: r.Name}
	for _, c := range pl.clusters {
		for _, rule := range r.Rules {
			if contains(rule.ResourceNames, c.Name) {
				rc.members = append(rc.members, c)
			}
		}
	}
	return rc, true
}

func (pl *planner) members(sel metav1.LabelSelector, chain []*v1alpha1.Tenant) []roles.Cluster {
	s, err := metav1.LabelSelectorAsSelector(&sel)
	if err != nil {
		return nil
	}
	var out []roles.Cluster
	for _, c := range pl.clusters {
		if c.Project == "" && s.Matches(labelSet(c.Labels)) && roles.WithinDestinationCeiling(chain, c) {
			out = append(out, c)
		}
	}
	return out
}

// localDefinitions names what is in the namespaces p holds of a kind it may no longer author. Those in a namespace it
// shares with a Tenant are the Tenant's.
func (pl *planner) localDefinitions(p *v1alpha1.Project, held []string, chain []*v1alpha1.Tenant, problem func(kind, name, reason string)) {
	shared := slices.Collect(maps.Values(pl.s.SharedNamespaces))
	allowed := LocalDefinitionKinds(chain, p)
	for _, ns := range held {
		if slices.Contains(shared, ns) {
			continue
		}
		for _, d := range pl.s.LocalDefinitions[ns] {
			if !slices.Contains(allowed, d.Kind) {
				problem(localDefinitionObjects[d.Kind], d.Name, fmt.Sprintf("%s; it may author %v", NotAuthorable(p, d.Kind, d.Name), allowed))
			}
		}
	}
}

// LocalDefinitionKinds is what a project's authors may write: every kind, narrowed by each tenant in the chain
// that lists kinds, then by the project's own list.
func LocalDefinitionKinds(chain []*v1alpha1.Tenant, p *v1alpha1.Project) []v1alpha1.LocalDefinitionKind {
	allowed := append([]v1alpha1.LocalDefinitionKind{}, AllLocalDefinitionKinds...)
	narrow := func(list []v1alpha1.LocalDefinitionKind) {
		if len(list) == 0 {
			return
		}
		var keep []v1alpha1.LocalDefinitionKind
		for _, k := range allowed {
			for _, l := range list {
				if k == l {
					keep = append(keep, k)
				}
			}
		}
		allowed = keep
	}
	for _, t := range chain {
		narrow(t.Spec.LocalDefinitions)
	}
	narrow(p.Spec.LocalDefinitions)
	return allowed
}

func inChain(chain []*v1alpha1.Tenant, name string) bool {
	for _, t := range chain {
		if t.Name == name {
			return true
		}
	}
	return false
}

// mergeSubjects are have and add in order, each once.
func mergeSubjects(have, add []rbacv1.Subject) []rbacv1.Subject {
	return inOrder(append(slices.Clone(have), add...))
}

// inOrder are subjects sorted, each once.
func inOrder(subjects []rbacv1.Subject) []rbacv1.Subject {
	key := func(s rbacv1.Subject) string { return s.Kind + "/" + s.Namespace + "/" + s.Name }
	seen := make(map[string]bool, len(subjects))
	var out []rbacv1.Subject
	for _, s := range subjects {
		if s.Kind != rbacv1.ServiceAccountKind && s.APIGroup == "" {
			s.APIGroup = rbacv1.GroupName
		}
		if k := key(s); !seen[k] {
			seen[k] = true
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return key(out[i]) < key(out[j]) })
	return out
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// SelectorGrants are the roles the chain's selector grants give the project in namespace ns, with these labels.
func SelectorGrants(chain []*v1alpha1.Tenant, ns string, nsLabels map[string]string) []string {
	var out []string
	for _, t := range chain {
		for _, sg := range t.Spec.SelectorGrants {
			r := &common.DefinitionRestrictions{Namespaces: sg.Namespaces, NamespaceSelector: sg.NamespaceSelector}
			if (len(sg.Namespaces) == 0 && sg.NamespaceSelector == nil) || !nsrestrict.Allows(r, ns, nsLabels) {
				continue
			}
			for _, g := range sg.Grants {
				if !contains(out, g) {
					out = append(out, g)
				}
			}
		}
	}
	return out
}

// sessionSpec is the strictest the chain sets on role's sessions: the shortest duration (an hour when none sets
// one), a reason if any asks for one, every Tenant's limits, and approval if any asks for it, from the most
// approvers any asks for, lapsing at the shortest wait. Approvers are the caller's to resolve.
func sessionSpec(chain []*v1alpha1.Tenant, role v1alpha1.ProjectRole) accessv1alpha1.AccessRoleSpec {
	each := make([]*v1alpha1.SessionLimits, 0, len(chain))
	for _, t := range chain {
		each = append(each, t.Spec.ProjectRoles[role].Sessions)
	}
	return strictest(each...)
}

// strictest is every one of each together, approvers aside.
func strictest(each ...*v1alpha1.SessionLimits) accessv1alpha1.AccessRoleSpec {
	var spec accessv1alpha1.AccessRoleSpec
	for _, l := range each {
		addLimits(&spec, l)
	}
	return withDefaults(spec)
}

// addLimits narrows spec by l: the shorter duration, the stricter approval, every limit.
func addLimits(spec *accessv1alpha1.AccessRoleSpec, l *v1alpha1.SessionLimits) {
	if l == nil {
		return
	}
	if d := l.MaxDuration.Duration; d > 0 && (spec.MaxDuration.Duration == 0 || d < spec.MaxDuration.Duration) {
		spec.MaxDuration.Duration = d
	}
	spec.RequireReason = spec.RequireReason || l.RequireReason
	for _, lim := range l.Limits {
		scope := accessv1alpha1.LimitScope(lim.Scope)
		if scope == "" {
			scope = accessv1alpha1.LimitPersonAndRole
		}
		spec.Limits = append(spec.Limits, accessv1alpha1.SessionLimit{Count: lim.Count, Per: lim.Per, Scope: scope})
	}
	if a := l.Approval; a != nil {
		if spec.RequireApproval == nil {
			spec.RequireApproval = &accessv1alpha1.Approval{Count: 1}
		}
		if a.Count > spec.RequireApproval.Count {
			spec.RequireApproval.Count = a.Count
		}
		if d := a.ExpiresAfter.Duration; d > 0 && (spec.RequireApproval.ExpiresAfter.Duration == 0 || d < spec.RequireApproval.ExpiresAfter.Duration) {
			spec.RequireApproval.ExpiresAfter.Duration = d
		}
	}
}

func withDefaults(spec accessv1alpha1.AccessRoleSpec) accessv1alpha1.AccessRoleSpec {
	if spec.MaxDuration.Duration == 0 {
		spec.MaxDuration.Duration = time.Hour
	}
	if a := spec.RequireApproval; a != nil && a.ExpiresAfter.Duration == 0 {
		a.ExpiresAfter.Duration = time.Hour
	}
	return spec
}

// admins are who holds a Tenant's admin rights: its standing admins, and tenant-admin's session account when any
// admin is assume-only.
func (pl *planner) admins(t *v1alpha1.Tenant) []rbacv1.Subject {
	out := holdingAdmins(t)
	if len(assumeAdmins(t)) > 0 {
		out = append(out, rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: TenantNamespace(t.Name), Name: sessions.RoleAccount(RoleTenantAdminName)})
	}
	return out
}

func holdingAdmins(t *v1alpha1.Tenant) []rbacv1.Subject {
	var out []rbacv1.Subject
	for _, a := range t.Spec.Admins {
		if !a.Assume {
			out = append(out, a.Subject)
		}
	}
	return out
}

func assumeAdmins(t *v1alpha1.Tenant) []rbacv1.Subject {
	var out []rbacv1.Subject
	for _, a := range t.Spec.Admins {
		if a.Assume {
			out = append(out, a.Subject)
		}
	}
	return out
}
