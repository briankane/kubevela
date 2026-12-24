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
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

func group(n string) rbacv1.Subject { return rbacv1.Subject{Kind: rbacv1.GroupKind, Name: n} }

// kepState is the KEP-2.37 example: acme above payments, with payments-api, payments-batch and payments-shared.
func kepState() State {
	tenants := map[string]*v1alpha1.Tenant{
		"acme": {ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{
			Admins:  []v1alpha1.TenantAdmin{{Subject: group("acme-platform")}},
			Members: []v1alpha1.Member{{Subject: group("acme-sre"), Role: v1alpha1.ProjectRoleOperator}}}},
		"risk": {ObjectMeta: metav1.ObjectMeta{Name: "risk"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}},
		"payments": {ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{
			Parent:  "acme",
			Admins:  []v1alpha1.TenantAdmin{{Subject: group("payments-leads")}},
			Ceiling: []string{roles.RoleDefinitionsStandard, "vela:definitions:category:database"},
			Grants:  []string{roles.RoleDefinitionsStandard},
			Members: []v1alpha1.Member{{Subject: group("payments-oncall"), Role: v1alpha1.ProjectRoleViewer}},
			AllowedDestinations: []v1alpha1.DestinationSelector{{ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"team": "payments"}}, Envs: []string{"payments-*"}},
				{Clusters: []string{"dev"}, Envs: []string{"payments-*"}}},
			Sets:             []v1alpha1.NamedSet{{Name: "payments-eu", Kind: "clusters", Selector: metav1.LabelSelector{MatchLabels: map[string]string{"team": "payments", "region": "eu"}}}},
			LocalDefinitions: []v1alpha1.LocalDefinitionKind{"trait", "policy"},
			ProjectNames:     []string{"api", "batch", "shared"}}},
	}
	projects := map[string]*v1alpha1.Project{
		"payments-api": {ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{
			Members:  []v1alpha1.Member{{Subject: group("payments-api-devs"), Role: v1alpha1.ProjectRoleDeveloper}, {Subject: group("payments-api-authors"), Role: v1alpha1.ProjectRoleAuthor}},
			Grants:   []string{"vela:definitions:category:database"},
			Clusters: []string{"set:payments-eu"}, Envs: []string{"payments-api"},
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"dev"}, Envs: []string{"payments-api-dev"}}},
			Reads:               []string{"batch"}}},
		"payments-batch":  {ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "batch"}, Spec: v1alpha1.ProjectSpec{}},
		"payments-shared": {ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "shared"}, Spec: v1alpha1.ProjectSpec{}},
		"scoring":         {ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "scoring"}, Spec: v1alpha1.ProjectSpec{Namespace: "scoring"}},
	}
	clusters := []roles.Cluster{
		{Name: "dev", Labels: map[string]string{"tier": "dev"}},
		{Name: "prod-eu", Labels: map[string]string{"team": "payments", "region": "eu"}},
		{Name: "prod-us", Labels: map[string]string{"team": "payments", "region": "us"}},
		{Name: "shared-eu", Labels: map[string]string{"team": "platform", "region": "eu"}},
	}
	rolesByName := map[string]rbacv1.ClusterRole{}
	use := func(name, group, resource string, names ...string) {
		rolesByName[name] = rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: name},
			Rules: []rbacv1.PolicyRule{{Verbs: []string{"use"}, APIGroups: []string{group}, Resources: []string{resource}, ResourceNames: names}}}
	}
	use(roles.RoleDefinitionsStandard, "core.oam.dev", "componentdefinitions", "vela-system.webservice")
	use("vela:definitions:category:database", "core.oam.dev", "componentdefinitions", "vela-system.aws-rds")
	use("vela:definitions:privileged", "core.oam.dev", "componentdefinitions", "vela-system.k8s-objects")
	bound := map[string][]string{}
	for n, p := range projects {
		bound[n] = []string{ProjectTenant(p)}
	}
	return State{Tenants: tenants, Projects: projects, Clusters: clusters, Bound: bound,
		Roles: func(n string) (rbacv1.ClusterRole, bool) { r, ok := rolesByName[n]; return r, ok }}
}

func bindingsIn(p Plan, ns string) map[string][]string {
	out := map[string][]string{}
	for _, b := range p.RoleBindings {
		if b.Namespace != ns {
			continue
		}
		for _, s := range b.Subjects {
			who := s.Name
			if s.Kind == rbacv1.ServiceAccountKind {
				who = s.Namespace + "/" + s.Name
			}
			out[b.Name] = append(out[b.Name], who)
		}
		sort.Strings(out[b.Name])
	}
	return out
}

func TestPlanMatchesTheKEPTable(t *testing.T) {
	p := Compute(kepState())
	got := bindingsIn(p, "payments-api")
	want := map[string][]string{
		"vela-project-admin":                 {"acme-platform", "payments-leads"},
		"vela-project-developer":             {"payments-api-devs"},
		"vela-project-viewer":                {"payments-oncall"},
		"vela-project-operator":              {"acme-sre"},
		"vela-project-author":                {"payments-api-authors"},
		"vela-project-author:trait":          {"payments-api-authors"},
		"vela-project-author:policy":         {"payments-api-authors"},
		"vela:definitions:category:database": {"payments-api/vela-project"},
		// payments writes a ceiling, so its own grant is bound here rather than carried by its group.
		"vela:definitions:standard":                     {"payments-api/vela-project"},
		"vela:tenant:payments:clusters:set:payments-eu": {"payments-api/vela-project"},
		"vela:envs:payments-api":                        {"payments-api/vela-project"},
		"vela:destinations:dev.payments-api-dev":        {"payments-api/vela-project"},
		"vela:projects:payments-batch:read":             {"payments-api/vela-project"},
		"vela-deployer":                                 {"payments-api/vela-project"},
		// Operators and up operate on each destination cluster, asked in the project.
		"vela-operate:operator:dev":      {"acme-sre"},
		"vela-operate:operator:local":    {"acme-sre"},
		"vela-operate:operator:prod-eu":  {"acme-sre"},
		"vela-operate:developer:dev":     {"payments-api-devs"},
		"vela-operate:developer:local":   {"payments-api-devs"},
		"vela-operate:developer:prod-eu": {"payments-api-devs"},
		"vela-operate:admin:dev":         {"acme-platform", "payments-leads"},
		"vela-operate:admin:local":       {"acme-platform", "payments-leads"},
		"vela-operate:admin:prod-eu":     {"acme-platform", "payments-leads"},
	}
	for name, subjects := range want {
		if strings.Join(got[name], ",") != strings.Join(subjects, ",") {
			t.Errorf("%s: got %v, want %v", name, got[name], subjects)
		}
	}
	for name := range got {
		if _, ok := want[name]; !ok {
			t.Errorf("unexpected binding %s %v", name, got[name])
		}
	}
	if _, ok := got["vela:clusters:dev"]; ok {
		t.Error("a pin must not bind its cluster: every env in envs would land on it")
	}
	// The Kubernetes half sits in the namespace of the project reached.
	if b := bindingsIn(p, "payments-batch")["vela-share:payments-api:read"]; len(b) != 1 {
		t.Errorf("reach binding in payments-batch: %v", b)
	}
	if got := strings.Join(p.Projects["payments-api"].Destinations, ","); got != "dev/payments-api-dev,prod-eu/payments-api" {
		t.Errorf("destinations %s", got)
	}
	crb := map[string][]rbacv1.Subject{}
	var proxied []string
	for _, b := range p.ClusterRoleBindings {
		crb[b.Name] = b.Subjects
		if b.RoleRef.Name == ProxyRole("prod-eu") {
			for _, s := range b.Subjects {
				proxied = append(proxied, strings.TrimPrefix(s.Namespace+"/"+s.Name, "/"))
			}
		}
	}
	if s := crb["vela:tenant:payments:grant:vela:definitions:standard"]; len(s) != 1 || s[0].Name != "vela:tenant:payments" {
		t.Errorf("tenant grant binding %v", s)
	}
	if s := crb["vela:tenant:payments:admin"]; len(s) != 1 || s[0].Name != "payments-leads" {
		t.Errorf("tenant admin binding %v", s)
	}
	// The project dispatches through the proxy; its members reach their envs through it too (TestPlanDestinationAccess).
	if len(proxied) != 6 || !slices.Contains(proxied, "payments-api/vela-project") {
		t.Errorf("proxy bindings for prod-eu %v", proxied)
	}
	remote := p.RemoteDestinations()
	if got := remote["prod-eu"]["payments-api"]; len(got) != 1 || got[0] != "payments-api" {
		t.Errorf("payments-api env on prod-eu: %v", remote)
	}
	if got := remote["dev"]["payments-api-dev"]; len(got) != 1 {
		t.Errorf("the pin on dev: %v", remote)
	}
	if _, ok := remote["prod-us"]; ok {
		t.Error("nothing is bound on prod-us")
	}
}

func TestOutsideCeilingIsWithheldAndReported(t *testing.T) {
	s := kepState()
	api := s.Projects["payments-api"]
	api.Spec.Grants = append(api.Spec.Grants, "vela:definitions:privileged")
	api.Spec.Clusters = append(api.Spec.Clusters, "shared-eu")
	api.Spec.Reads = append(api.Spec.Reads, "scoring")
	api.Spec.AllowedDestinations = append(api.Spec.AllowedDestinations, v1alpha1.DestinationSelector{Clusters: []string{"dev"}, Envs: []string{"risk-dev"}})
	p := Compute(s)
	got := bindingsIn(p, "payments-api")
	for _, absent := range []string{"vela:definitions:privileged", "vela:clusters:shared-eu", "vela:projects:scoring:read", "vela:destinations:dev.risk-dev"} {
		if _, ok := got[absent]; ok {
			t.Errorf("%s is outside the ceiling and must be withheld", absent)
		}
	}
	if n := len(p.Projects["payments-api"].Problems); n != 4 {
		t.Errorf("want 4 problems, got %d: %v", n, p.Projects["payments-api"].Problems)
	}
	if n := len(p.Tenants["payments"].OutsideCeiling); n != 4 {
		t.Errorf("the tenant reports them too, got %d", n)
	}
}

func TestLocalEnvMayNotBeAnotherProject(t *testing.T) {
	s := kepState()
	s.Clusters = append(s.Clusters, roles.Cluster{Name: "local"})
	s.Tenants["payments"].Spec.AllowedDestinations = append(s.Tenants["payments"].Spec.AllowedDestinations, v1alpha1.DestinationSelector{Clusters: []string{"local"}, Envs: []string{"payments-*"}})
	s.Projects["payments-api"].Spec.AllowedDestinations = append(s.Projects["payments-api"].Spec.AllowedDestinations,
		v1alpha1.DestinationSelector{Clusters: []string{"local"}, Envs: []string{"payments-api-local", "payments-batch"}})
	p := Compute(s)
	destinations := p.Projects["payments-api"].Destinations
	if !contains(destinations, "local/payments-api-local") || contains(destinations, "local/payments-batch") {
		t.Errorf("destinations %v", destinations)
	}
	if _, ok := bindingsIn(p, "payments-batch")[DestinationBinding("payments-api")]; ok {
		t.Error("no binding into another project's namespace")
	}
	if !strings.Contains(fmt.Sprint(p.Projects["payments-api"].Problems), "payments-batch is project payments-batch's namespace") {
		t.Errorf("problems %v", p.Projects["payments-api"].Problems)
	}
}

func TestMoveBindsBothTenantsPeople(t *testing.T) {
	s := kepState()
	s.Tenants["risk"].Spec.Members = []v1alpha1.Member{{Subject: group("risk-oncall"), Role: v1alpha1.ProjectRoleViewer}}
	s.Bound["payments-api"] = []string{"payments", "risk"}
	got := bindingsIn(Compute(s), "payments-api")
	if strings.Join(got["vela-project-viewer"], ",") != "payments-oncall,risk-oncall" {
		t.Errorf("during a move both tenants' viewers are bound: %v", got["vela-project-viewer"])
	}
}

func TestChainProblems(t *testing.T) {
	s := kepState()
	s.Tenants["acme"].Spec.Parent = "payments"
	if msg := ChainProblem("payments", s.Tenants); !strings.Contains(msg, "own ancestor") {
		t.Errorf("cycle: %q", msg)
	}
	if msg := ChainProblem("nope", s.Tenants); !strings.Contains(msg, "does not exist") {
		t.Errorf("missing: %q", msg)
	}
}

func TestCovers(t *testing.T) {
	owner := []rbacv1.PolicyRule{{Verbs: []string{"use"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"componentdefinitions"}}}
	if !Covers(owner, rbacv1.PolicyRule{Verbs: []string{"use"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"componentdefinitions"}, ResourceNames: []string{"x"}}) {
		t.Error("an unnamed rule covers a named one")
	}
	if Covers([]rbacv1.PolicyRule{{Verbs: []string{"use"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"componentdefinitions"}, ResourceNames: []string{"x"}}}, owner[0]) {
		t.Error("a named rule does not cover an unnamed one")
	}
}

func TestPlanOperations(t *testing.T) {
	st := kepState()
	st.Config = roles.Config{DefaultOperations: "vela:operations:module:workflow"}
	st.Tenants["payments"].Spec.Ceiling = append(st.Tenants["payments"].Spec.Ceiling, "vela:operations:module:postgres", "vela:operations:vela-system.pg-failover", "vela:operations:category:database")
	st.Tenants["payments"].Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{
		v1alpha1.ProjectRoleOperator: {OperationImpact: []v1alpha1.OperationImpact{"safe"}, ApproveImpact: []v1alpha1.OperationImpact{"safe"}}}
	st.Tenants["payments"].Spec.Operations = []string{"vela:operations:category:database", "vela:operations:approve", "vela:operations:module:kafka"}
	api := st.Projects["payments-api"]
	api.Spec.Operations = []string{"vela:operations:module:postgres", "vela:operations:vela-system.pg-failover", "vela:operations:module:kafka", "vela:operations:skip"}
	api.Spec.OperateClusters = map[v1alpha1.ProjectRole][]string{v1alpha1.ProjectRoleAdmin: {"prod-eu"}, v1alpha1.ProjectRoleOperator: {"prod-us"}}
	byName := map[string]rbacv1.ClusterRole{}
	for _, n := range []string{"vela:operations:module:postgres", "vela:operations:module:kafka", "vela:operations:module:workflow", "vela:operations:category:database"} {
		byName[n] = rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: n}}
		for _, i := range roles.Impacts {
			byName[roles.ImpactRole(n, i)] = rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: roles.ImpactRole(n, i)}}
		}
	}
	delete(byName, roles.ImpactRole("vela:operations:module:workflow", "disruptive"))
	byName["vela:operations:vela-system.pg-failover"] = rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "vela:operations:vela-system.pg-failover",
		Labels: map[string]string{roles.LabelImpact: "irreversible"}}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"invoke"}, APIGroups: []string{"core.oam.dev"},
		Resources: []string{"operationtemplates"}, ResourceNames: []string{"vela-system.pg-failover"}}}}
	// Only a template that can be held for approval has a role to approve it, and only the levels with one in them.
	for _, n := range []string{"vela:operations:approve:module:postgres:impact:safe", "vela:operations:approve:module:postgres:impact:irreversible",
		"vela:operations:approve:vela-system.pg-failover", "vela:operations:approve", "vela:operations:skip"} {
		byName[n] = rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: n}}
	}
	inner := st.Roles
	st.Roles = func(n string) (rbacv1.ClusterRole, bool) {
		if r, ok := byName[n]; ok {
			return r, true
		}
		return inner(n)
	}
	p := Compute(st)
	got := bindingsIn(p, "payments-api")
	check := func(name string, want ...string) {
		t.Helper()
		if strings.Join(got[name], ",") != strings.Join(want, ",") {
			t.Errorf("%s: got %v, want %v", name, got[name], want)
		}
	}
	// The Tenant narrows operator to safe; developer keeps the default; admin has every impact.
	check("vela-ops:operator:module:postgres:impact:safe", "acme-sre")
	check("vela-ops:operator:module:postgres:impact:disruptive")
	check("vela-ops:developer:module:postgres:impact:disruptive", "payments-api-devs")
	check("vela-ops:developer:module:postgres:impact:irreversible")
	check("vela-ops:admin:module:postgres:impact:irreversible", "acme-platform", "payments-leads")
	// One template goes only to roles whose impacts include its own.
	check("vela-ops:admin:vela-system.pg-failover", "acme-platform", "payments-leads")
	check("vela-ops:developer:vela-system.pg-failover")
	// The hub's default reaches every project, outside the ceiling, through roles that exist.
	check("vela-ops:operator:module:workflow:impact:safe", "acme-sre")
	check("vela-ops:developer:module:workflow:impact:disruptive")
	// What the Tenant gives reaches the project beside its own.
	check("vela-ops:developer:category:database:impact:disruptive", "payments-api-devs")
	// Admins approve every impact unless told otherwise, and nobody else does until a Tenant says so.
	check("vela-ops:admin:approve:module:postgres:impact:irreversible", "acme-platform", "payments-leads")
	check("vela-ops:admin:approve:vela-system.pg-failover", "acme-platform", "payments-leads")
	check("vela-ops:operator:approve:module:postgres:impact:safe", "acme-sre")
	check("vela-ops:operator:approve:module:postgres:impact:irreversible")
	check("vela-ops:developer:approve:module:postgres:impact:safe")
	for name := range got {
		if strings.HasSuffix(name, ":approve") || strings.HasSuffix(name, ":skip") || strings.Contains(name, "approve:category") {
			t.Errorf("%s is bound", name)
		}
	}
	// operateClusters narrows prod-eu to admins; dev keeps every operating role.
	check("vela-operate:admin:prod-eu", "acme-platform", "payments-leads")
	check("vela-operate:developer:prod-eu")
	check("vela-operate:operator:dev", "acme-sre")
	if _, ok := got["vela-ops:operator:impact:safe"]; ok {
		t.Error("a plain impact role is never bound for a module grant")
	}
	var problems []string
	for _, pr := range p.Projects["payments-api"].Problems {
		problems = append(problems, pr.Kind+" "+pr.Name)
	}
	if ps := strings.Join(p.Tenants["payments"].Problems, ";"); !strings.Contains(ps, "vela:operations:approve approves") || !strings.Contains(ps, "vela:operations:module:kafka is outside") {
		t.Errorf("the Tenant is told of its own: %q", ps)
	}
	if strings.Join(problems, ";") != "Operation vela:operations:module:kafka;Operation vela:operations:skip;OperateCluster prod-us" {
		t.Errorf("problems %v: kafka is outside the ceiling, prod-us is not a destination cluster", problems)
	}
	for _, b := range p.RoleBindings {
		if b.Namespace == "payments-api" && strings.HasPrefix(b.Name, "vela-operate:") && b.RoleRef.Name != roles.ClusterOperateRole(roles.ClusterRole(strings.SplitN(b.Name, ":", 3)[2])) {
			t.Errorf("%s binds %s", b.Name, b.RoleRef.Name)
		}
	}
}

func TestPlanDestinationAccess(t *testing.T) {
	envBindings := func(p Plan, cluster, ns string) map[string][]string {
		out := map[string][]string{}
		for _, b := range p.EnvBindings[cluster] {
			if b.Namespace != ns {
				continue
			}
			for _, s := range b.Subjects {
				out[b.Name+" "+b.RoleRef.Name] = append(out[b.Name+" "+b.RoleRef.Name], s.Name)
			}
		}
		return out
	}
	s := kepState()
	p := Compute(s)
	got := envBindings(p, "prod-eu", "payments-api")
	want := map[string]string{
		DestinationAccessBinding("payments-api", "viewer", "logs") + " " + RoleDestinationLogs:                   "payments-oncall",
		DestinationAccessBinding("payments-api", "operator", "logs") + " " + RoleDestinationLogs:                 "acme-sre",
		DestinationAccessBinding("payments-api", "developer", "logs") + " " + RoleDestinationLogs:                "payments-api-devs",
		DestinationAccessBinding("payments-api", "developer", "port-forward") + " " + RoleDestinationPortForward: "payments-api-devs",
		DestinationAccessBinding("payments-api", "developer", "exec") + " " + RoleDestinationExec:                "payments-api-devs",
		DestinationAccessBinding("payments-api", "admin", "exec") + " " + RoleDestinationExec:                    "acme-platform,payments-leads",
	}
	for k, w := range want {
		if strings.Join(got[k], ",") != w {
			t.Errorf("%s: got %v, want %s", k, got[k], w)
		}
	}
	if _, ok := got[DestinationAccessBinding("payments-api", "operator", "exec")+" "+RoleDestinationExec]; ok {
		t.Error("operator has no exec by default")
	}
	if len(envBindings(p, "dev", "payments-api-dev")) == 0 {
		t.Error("the pin's env gets the members' access too")
	}
	proxy := map[string]bool{}
	for _, b := range p.ClusterRoleBindings {
		if b.RoleRef.Name == ProxyRole("prod-eu") {
			for _, s := range b.Subjects {
				proxy[s.Name] = true
			}
		}
	}
	for _, who := range []string{"vela-project", "payments-api-devs", "payments-oncall", "acme-sre"} {
		if !proxy[who] {
			t.Errorf("%s reaches prod-eu through the gateway: %v", who, proxy)
		}
	}

	t.Run("a tenant gives on-call a shell", func(t *testing.T) {
		s := kepState()
		s.Tenants["payments"].Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{
			v1alpha1.ProjectRoleOperator: {DestinationAccess: []v1alpha1.DestinationAccess{"logs", "exec"}}}
		got := envBindings(Compute(s), "prod-eu", "payments-api")
		if strings.Join(got[DestinationAccessBinding("payments-api", "operator", "exec")+" "+RoleDestinationExec], ",") != "acme-sre" {
			t.Errorf("operator exec: %v", got)
		}
	})

	t.Run("under standingGrants false the role's account holds it", func(t *testing.T) {
		s := kepState()
		off := false
		s.Tenants["payments"].Spec.StandingGrants = &off
		got := envBindings(Compute(s), "prod-eu", "payments-api")
		if strings.Join(got[DestinationAccessBinding("payments-api", "developer", "exec")+" "+RoleDestinationExec], ",") != "vela-role-developer" {
			t.Errorf("developer exec under sessions: %v", got)
		}
	})
}

func TestHandWrittenAccessRolesGetTheirRolesOperations(t *testing.T) {
	st := kepState()
	st.Config = roles.Config{DefaultOperations: "vela:operations:module:workflow"}
	byName := map[string]rbacv1.ClusterRole{}
	for _, i := range roles.Impacts {
		n := roles.ImpactRole("vela:operations:module:workflow", i)
		byName[n] = rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: n}}
	}
	inner := st.Roles
	st.Roles = func(n string) (rbacv1.ClusterRole, bool) {
		if r, ok := byName[n]; ok {
			return r, true
		}
		return inner(n)
	}
	st.AccessRoles = map[string][]accessv1alpha1.AccessRole{"payments-api": {
		{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "careful"}, Spec: accessv1alpha1.AccessRoleSpec{Role: "developer"}},
		{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "no-role"}},
	}}
	p := Compute(st)
	got := bindingsIn(p, "payments-api")
	if !slices.Contains(got["vela-ops:developer:module:workflow:impact:disruptive"], "payments-api/vela-role-careful") {
		t.Errorf("careful assumes developer, so it gets developer's operations: %v", got["vela-ops:developer:module:workflow:impact:disruptive"])
	}
	if !slices.Contains(got[OperateBinding(v1alpha1.ProjectRoleDeveloper, "prod-eu")], "payments-api/vela-role-careful") {
		t.Errorf("and developer's clusters: %v", got[OperateBinding(v1alpha1.ProjectRoleDeveloper, "prod-eu")])
	}
	var reaches bool
	for _, b := range p.EnvBindings["prod-eu"] {
		if b.Name == DestinationAccessBinding("payments-api", "developer", "exec") {
			for _, s := range b.Subjects {
				reaches = reaches || s.Name == "vela-role-careful"
			}
		}
	}
	if !reaches {
		t.Error("and developer's access to its destinations")
	}
	for name, who := range got {
		if slices.Contains(who, "payments-api/vela-role-no-role") {
			t.Errorf("an AccessRole with no project role gets nothing: %s", name)
		}
	}
}

func TestSelectorGrantsFollowNamespaceLabels(t *testing.T) {
	st := kepState()
	st.Tenants["acme"].Spec.SelectorGrants = []v1alpha1.SelectorGrant{{
		NamespaceSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "gold"}},
		Grants:            []string{"vela:definitions:category:database", "vela:definitions:privileged"},
	}}
	st.NamespaceLabels = map[string]map[string]string{"payments-shared": {"tier": "gold"}, "payments-batch": {"tier": "bronze"}}
	p := Compute(st)
	sa := "payments-shared/" + access.ProjectServiceAccount
	if got := bindingsIn(p, "payments-shared")["vela:definitions:category:database"]; !slices.Contains(got, sa) {
		t.Errorf("a matching namespace gets the grant: %v", got)
	}
	if _, ok := bindingsIn(p, "payments-shared")["vela:definitions:privileged"]; ok {
		t.Error("a selector grant is held to the ceiling like any grant")
	}
	if !slices.ContainsFunc(p.Projects["payments-shared"].Problems, func(o v1alpha1.ObjectProblem) bool { return o.Name == "vela:definitions:privileged" }) {
		t.Errorf("and the withheld grant is reported: %v", p.Projects["payments-shared"].Problems)
	}
	if _, ok := bindingsIn(p, "payments-batch")["vela:definitions:category:database"]; ok {
		t.Error("a namespace that does not match gets nothing")
	}

	st.NamespaceLabels["payments-shared"] = map[string]string{"tier": "silver"}
	st.NamespaceLabels["old-batch"] = map[string]string{"tier": "gold"}
	batch := st.Projects["payments-batch"]
	batch.Spec.Environments = append(batch.Spec.Environments, v1alpha1.ProjectEnvironment{Name: "old", Namespace: "old-batch"})
	if _, ok := bindingsIn(Compute(st), "payments-batch")["vela:definitions:category:database"]; ok {
		t.Error("an environment refused its namespace brings nothing with it")
	}
	st.Environments = map[string][]v1alpha1.EnvironmentStatus{"payments-batch": {{Name: "default", Namespace: "payments-batch", Phase: v1alpha1.NamespaceReady}, {Name: "old", Namespace: "old-batch", Phase: v1alpha1.NamespaceReady}}}
	if _, ok := bindingsIn(Compute(st), "payments-batch")["vela:definitions:category:database"]; !ok {
		t.Error("a project is one identity, so a namespace its environment holds brings its grants to the project")
	}
	if _, ok := bindingsIn(Compute(st), "payments-shared")["vela:definitions:category:database"]; ok {
		t.Error("relabelled out of the selector, the grant goes")
	}
}

func TestSelectorGrantsMatchAsRestrictionsDid(t *testing.T) {
	chain := []*v1alpha1.Tenant{{Spec: v1alpha1.TenantSpec{SelectorGrants: []v1alpha1.SelectorGrant{
		{Namespaces: []string{"shop-*"}, Grants: []string{"a"}},
		{NamespaceSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"tier": "gold"}}, Grants: []string{"b"}},
		{Grants: []string{"never"}},
	}}}}
	for _, tc := range []struct {
		ns     string
		labels map[string]string
		want   []string
	}{
		{"shop-dev", nil, []string{"a"}},
		{"ops", map[string]string{"tier": "gold"}, []string{"b"}},
		{"shop-prod", map[string]string{"tier": "gold"}, []string{"a", "b"}},
		{"ops", nil, nil},
	} {
		if got := SelectorGrants(chain, tc.ns, tc.labels); !slices.Equal(got, tc.want) {
			t.Errorf("%s %v: %v, want %v", tc.ns, tc.labels, got, tc.want)
		}
	}
}

func TestAMemberHoldsOneRoleAndMayAssumeAnother(t *testing.T) {
	s := kepState()
	pay := s.Tenants["payments"]
	pay.Spec.Members[0].Assume = []v1alpha1.ProjectRole{v1alpha1.ProjectRoleDeveloper}
	pay.Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{
		v1alpha1.ProjectRoleDeveloper: {Sessions: &v1alpha1.SessionLimits{MaxDuration: metav1.Duration{Duration: 15 * time.Minute}, RequireReason: true}}}
	p := Compute(s)

	got := bindingsIn(p, "payments-api")
	if !slices.Contains(got[ProjectRoleName(v1alpha1.ProjectRoleViewer)], "payments-oncall") {
		t.Errorf("on-call keeps viewer standing: %v", got)
	}
	if slices.Contains(got[ProjectRoleName(v1alpha1.ProjectRoleDeveloper)], "payments-oncall") {
		t.Errorf("but holds developer only in a session: %v", got[ProjectRoleName(v1alpha1.ProjectRoleDeveloper)])
	}
	if !slices.Contains(got[ProjectRoleName(v1alpha1.ProjectRoleDeveloper)], "payments-api-devs") {
		t.Errorf("the developers keep developer standing: %v", got[ProjectRoleName(v1alpha1.ProjectRoleDeveloper)])
	}
	var dev *accessv1alpha1.AccessRole
	for i, ar := range p.AccessRoles {
		if ar.Namespace == "payments-api" && ar.Name == "developer" {
			dev = &p.AccessRoles[i]
		}
	}
	if dev == nil {
		t.Fatalf("no developer AccessRole in payments-api: %v", p.AccessRoles)
	}
	if len(dev.Spec.AssumableBy) != 1 || dev.Spec.AssumableBy[0].Name != "payments-oncall" {
		t.Errorf("assumable by on-call only: %v", dev.Spec.AssumableBy)
	}
	if dev.Spec.MaxDuration.Duration != 15*time.Minute || !dev.Spec.RequireReason {
		t.Errorf("the role's session limits: %v, reason %v", dev.Spec.MaxDuration, dev.Spec.RequireReason)
	}
}

func TestSessionLimitsApprovalsAndExemptionsReachTheAccessRole(t *testing.T) {
	s := kepState()
	s.Tenants["acme"].Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{
		v1alpha1.ProjectRoleDeveloper: {Sessions: &v1alpha1.SessionLimits{
			Limits: []v1alpha1.SessionLimit{{Count: 10, Per: metav1.Duration{Duration: 7 * 24 * time.Hour}, Scope: "Role"}}}}}
	pay := s.Tenants["payments"]
	pay.Spec.Members[0].Assume = []v1alpha1.ProjectRole{v1alpha1.ProjectRoleDeveloper}
	pay.Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{
		v1alpha1.ProjectRoleDeveloper: {Sessions: &v1alpha1.SessionLimits{
			Limits: []v1alpha1.SessionLimit{{Count: 3, Per: metav1.Duration{Duration: 24 * time.Hour}}},
			Approval: &v1alpha1.SessionApproval{Count: 1, ExpiresAfter: metav1.Duration{Duration: 30 * time.Minute},
				Approvers: v1alpha1.SessionApprovers{Subjects: []rbacv1.Subject{group("change-board")}, RoleHolders: true}}}}}
	p := Compute(s)

	var dev *accessv1alpha1.AccessRole
	for i, ar := range p.AccessRoles {
		if ar.Namespace == "payments-api" && ar.Name == "developer" {
			dev = &p.AccessRoles[i]
		}
	}
	if dev == nil {
		t.Fatal("no developer AccessRole in payments-api")
	}
	names := func(subjects []rbacv1.Subject) []string {
		var out []string
		for _, s := range subjects {
			out = append(out, s.Name)
		}
		slices.Sort(out)
		return out
	}
	if len(dev.Spec.Limits) != 2 || dev.Spec.Limits[0].Scope != accessv1alpha1.LimitRole || dev.Spec.Limits[1].Scope != accessv1alpha1.LimitPersonAndRole {
		t.Errorf("every Tenant's limits apply, scope defaulting to person and role: %+v", dev.Spec.Limits)
	}
	a := dev.Spec.RequireApproval
	if a == nil || a.Count != 1 || a.ExpiresAfter.Duration != 30*time.Minute {
		t.Fatalf("approval %+v", a)
	}
	if got := names(a.Approvers); !slices.Equal(got, []string{"change-board", "payments-api-devs", "payments-oncall"}) {
		t.Errorf("approvers are the named ones and the role's holders: %v", got)
	}
	// An exemption comes from above the role: the tenants' admins, and the project's admins below admin.
	if got := names(dev.Spec.ExemptionApprovers); !slices.Equal(got, []string{"acme-platform", "payments-leads"}) {
		t.Errorf("exemption approvers %v", got)
	}
	if slices.Contains(names(dev.Spec.ExemptionApprovers), "payments-oncall") {
		t.Error("a peer never grants an exemption")
	}
}

// RBAC only adds, so what a ceiling leaves of the hub's default is written out for each project under it.
func TestATenantsLimitBeatsTheHubsDefault(t *testing.T) {
	core, cue := "core.oam.dev", "cue.oam.dev"
	st := kepState()
	st.Config.DefaultGrant = roles.RoleAll
	base := st.Roles
	extra := map[string]rbacv1.ClusterRole{
		roles.RoleAll:         {Rules: []rbacv1.PolicyRule{{Verbs: []string{"use", "read", "invoke", "operate"}, APIGroups: []string{core, "cluster.core.oam.dev", "access.oam.dev", cue}, Resources: []string{"*"}}}},
		roles.RoleClustersAll: {Rules: []rbacv1.PolicyRule{{Verbs: []string{"use"}, APIGroups: []string{"cluster.core.oam.dev"}, Resources: []string{"virtualclusters"}}}},
		"some":                {Rules: []rbacv1.PolicyRule{{Verbs: []string{"use"}, APIGroups: []string{core}, Resources: []string{"componentdefinitions", "traitdefinitions"}, ResourceNames: []string{"vela-system.aws-rds", "vela-system.k8s-objects"}}}},
	}
	st.Roles = func(n string) (rbacv1.ClusterRole, bool) {
		if r, ok := extra[n]; ok {
			r.Name = n
			return r, true
		}
		return base(n)
	}
	st.Tenants["payments"].Spec.Ceiling = append(st.Tenants["payments"].Spec.Ceiling, roles.RoleClustersAll)
	may := func(p Plan, ns, group, resource, name string) bool {
		for _, b := range p.RoleBindings {
			if b.Namespace != ns || b.Name != DefaultWithinBinding {
				continue
			}
			r, ok := bound(st, p, b.RoleRef.Name)
			if !ok {
				t.Fatalf("%s is bound and not written", b.RoleRef.Name)
			}
			for _, rule := range r.Rules {
				if access.RuleAllows(rule, access.Request{Verb: "use", Group: group, Resource: resource, Name: name}) {
					return true
				}
			}
		}
		return false
	}
	p := Compute(st)
	for _, c := range []struct {
		group, resource, name string
		want                  bool
	}{
		{core, "componentdefinitions", "vela-system.webservice", true},
		{core, "componentdefinitions", "vela-system.aws-rds", true},
		{core, "componentdefinitions", "vela-system.k8s-objects", false},
		{core, "traitdefinitions", "vela-system.scaler", false},
		{cue, "packages/functions", "vela/kube.#Apply", false},
		{"cluster.core.oam.dev", "virtualclusters", "prod-eu", false}, // a default never reaches a cluster
	} {
		if got := may(p, "payments-api", c.group, c.resource, c.name); got != c.want {
			t.Errorf("%s/%s: %v, want %v", c.resource, c.name, got, c.want)
		}
	}
	if got := bindingsIn(p, "payments-api")[DefaultWithinBinding]; !slices.Equal(got, []string{"payments-api/" + access.ProjectServiceAccount}) {
		t.Errorf("bound to the project alone: %v", got)
	}
	if got := bindingsIn(p, "vela-tenant-payments")[DefaultWithinBinding]; !slices.Equal(got, []string{"vela-tenant-payments/" + access.TenantDefinitionAccount}) {
		t.Errorf("and to the Tenant's own definitions: %v", got)
	}
	if len(bindingsIn(p, "scoring")[DefaultWithinBinding]) != 0 {
		t.Error("a project no Tenant limits has the hub's own binding")
	}

	st.Tenants["acme"].Spec.Ceiling = []string{"some"}
	p = Compute(st)
	if may(p, "payments-api", core, "componentdefinitions", "vela-system.webservice") || !may(p, "payments-api", core, "componentdefinitions", "vela-system.aws-rds") {
		t.Error("every ceiling above holds")
	}
	if !may(p, "scoring", core, "componentdefinitions", "vela-system.k8s-objects") {
		t.Error("a project under one ceiling has all it leaves")
	}
	st.Config.DefaultGrant = "none"
	if len(bindingsIn(Compute(st), "payments-api")[DefaultWithinBinding]) != 0 {
		t.Error("no default leaves nothing to share")
	}
}

func TestOnlyAProjectNoTenantLimitsHasTheDefaultGroup(t *testing.T) {
	p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-pay", Name: "web"}}
	open, limited := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "pay"}}, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{Ceiling: []string{"x"}}}
	if !slices.Contains(Membership{Project: p, Chain: []*v1alpha1.Tenant{open}}.Subject().Groups, access.DefaultGroup) {
		t.Error("nothing set means the hub's default")
	}
	if slices.Contains(Membership{Project: p, Chain: []*v1alpha1.Tenant{limited, open}}.Subject().Groups, access.DefaultGroup) {
		t.Error("a limit anywhere above takes the project out of it")
	}
}

// bound is a ClusterRole there is, or that p writes.
func bound(st State, p Plan, name string) (rbacv1.ClusterRole, bool) {
	for _, r := range p.ClusterRoles {
		if r.Name == name {
			return r, true
		}
	}
	return st.Roles(name)
}

// usable are the names the Roles and ClusterRoles bound in ns let account use.
func usable(st State, p Plan, ns string) []string {
	var out []string
	add := func(rules []rbacv1.PolicyRule) {
		for _, r := range rules {
			out = append(out, r.ResourceNames...)
		}
	}
	for _, b := range p.RoleBindings {
		if b.Namespace != ns || !slices.ContainsFunc(b.Subjects, func(s rbacv1.Subject) bool { return s.Name == access.ProjectServiceAccount && s.Namespace == ns }) {
			continue
		}
		if b.RoleRef.Kind == "ClusterRole" {
			if r, ok := bound(st, p, b.RoleRef.Name); ok {
				add(r.Rules)
			}
			continue
		}
		for _, r := range p.Roles {
			if r.Namespace == ns && r.Name == b.RoleRef.Name {
				add(r.Rules)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func TestALimitHoldsWhatALevelAboveGives(t *testing.T) {
	st := kepState()
	st.Tenants["acme"].Spec.Grants = []string{"vela:definitions:privileged", "vela:definitions:category:database"}
	p := Compute(st)
	if got := usable(st, p, "payments-batch"); slices.Contains(got, "vela-system.k8s-objects") || !slices.Contains(got, "vela-system.aws-rds") {
		t.Errorf("payments does not allow privileged, whatever acme gives: %v", got)
	}
	batch := Membership{Project: st.Projects["payments-batch"], Chain: []*v1alpha1.Tenant{st.Tenants["acme"], st.Tenants["payments"]}}
	if slices.ContainsFunc(batch.Subject().Groups, func(g string) bool { return strings.HasPrefix(g, "vela:") }) {
		t.Errorf("a group would carry what the limit leaves out: %v", batch.Subject().Groups)
	}
	if len(p.Projects["payments-batch"].Problems) != 0 {
		t.Errorf("and the project is not told of what it may not have: %v", p.Projects["payments-batch"].Problems)
	}
	scoring := Membership{Project: st.Projects["scoring"], Chain: []*v1alpha1.Tenant{st.Tenants["acme"], st.Tenants["risk"]}}
	if !slices.Contains(scoring.Subject().Groups, access.TenantGroup("acme")) {
		t.Error("with no limit above it, a project has its Tenants' grants by group")
	}
}

func TestALevelGivesWhatOfItIsAllowed(t *testing.T) {
	st := kepState()
	base := st.Roles
	st.Roles = func(n string) (rbacv1.ClusterRole, bool) {
		if n == "vela:definitions:module:aws" {
			return rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: n}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"use"}, APIGroups: []string{"core.oam.dev"},
				Resources: []string{"componentdefinitions"}, ResourceNames: []string{"vela-system.aws-rds", "vela-system.aws-admin"}}}}, true
		}
		return base(n)
	}
	st.Projects["payments-batch"].Spec.Grants = []string{"vela:definitions:module:aws"}
	p := Compute(st)
	if got := usable(st, p, "payments-batch"); !slices.Contains(got, "vela-system.aws-rds") || slices.Contains(got, "vela-system.aws-admin") {
		t.Errorf("a module under a limit is what of it is allowed: %v", got)
	}
	if len(p.Projects["payments-batch"].Problems) != 0 {
		t.Errorf("which is no problem to report: %v", p.Projects["payments-batch"].Problems)
	}
}

// What a limit leaves of a role names each definition, so it is written once for a Tenant and not for each project.
func TestALimitIsNotCopiedToEachProject(t *testing.T) {
	st := scaled(6, 120, 2, 400)
	base := st.Roles
	// The API server fills aggregated roles; do it here for the two used.
	st.Roles = func(n string) (rbacv1.ClusterRole, bool) {
		r, ok := base(n)
		if every := map[string]int{roles.RoleDefinitionsStandard: 1, "vela:definitions:module:m1": 4}[n]; every > 0 {
			for i := 0; i < 400; i += every {
				r.Rules = append(r.Rules, rbacv1.PolicyRule{Verbs: []string{"use"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"componentdefinitions"}, ResourceNames: []string{fmt.Sprintf("vela-system.d%d", i)}})
			}
		}
		return r, ok
	}
	st.Config.DefaultGrant = roles.RoleDefinitionsStandard
	parts := func(ceiling ...string) (n int) {
		st.Tenants["t0"].Spec.Ceiling = ceiling
		p := Compute(st)
		for _, r := range p.Roles {
			if len(r.Rules) > 20 {
				t.Errorf("%s/%s holds %d rules of its own", r.Namespace, r.Name, len(r.Rules))
			}
		}
		for _, r := range p.ClusterRoles {
			if strings.Contains(r.Name, ":within:") {
				n++
			}
		}
		return n
	}
	if n := parts(roles.RoleDefinitionsStandard); n != 0 {
		t.Errorf("a ceiling naming the default needs no other role: %d", n)
	}
	if n := parts("vela:definitions:module:m1"); n == 0 || n > 2 {
		t.Errorf("one for each role narrowed, whatever the projects: %d", n)
	}
}

// An empty list is a role that runs or approves nothing, which is not the same as saying nothing.
func TestARoleMayBeGivenNoImpactAtAll(t *testing.T) {
	var in v1alpha1.Tenant
	if err := json.Unmarshal([]byte(`{"spec":{"projectRoles":{"admin":{"approveImpact":[],"operationImpact":[],"destinationAccess":[]},"operator":{}}}}`), &in); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(&in)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"approveImpact":[]`, `"operationImpact":[]`, `"destinationAccess":[]`, `"operator":{}`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("written back without %s: %s", want, raw)
		}
	}
	chain := []*v1alpha1.Tenant{&in}
	if got := RoleApprovals("admin", chain, roles.Config{}); len(got) != 0 {
		t.Errorf("admin approves %v", got)
	}
	if got := RoleApprovals("operator", chain, roles.Config{}); len(got) != 0 {
		t.Errorf("operator approves %v", got)
	}
	if got := RoleApprovals("admin", nil, roles.Config{}); len(got) != 3 {
		t.Errorf("by default admin approves %v", got)
	}
}
