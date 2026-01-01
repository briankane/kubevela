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
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
)

func roleAccount(tenant, role string) string {
	return TenantNamespace(tenant) + "/" + sessions.RoleAccount(role)
}

func accessRole(p Plan, ns, name string) *accessv1alpha1.AccessRole {
	for i := range p.AccessRoles {
		if p.AccessRoles[i].Namespace == ns && p.AccessRoles[i].Name == name {
			return &p.AccessRoles[i]
		}
	}
	return nil
}

func TestAnAssumeOnlyTenantAdminTakesTenantAdminForASession(t *testing.T) {
	s := kepState()
	pay := s.Tenants["payments"]
	pay.Spec.Admins = []v1alpha1.TenantAdmin{{Subject: group("payments-leads"), Assume: true}}
	pay.Spec.AdminSessions = &v1alpha1.SessionLimits{MaxDuration: metav1.Duration{Duration: 30 * time.Minute}, RequireReason: true,
		Approval: &v1alpha1.SessionApproval{Approvers: v1alpha1.SessionApprovers{Subjects: []rbacv1.Subject{group("acme-platform")}}}}
	p := Compute(s)

	ar := accessRole(p, "vela-tenant-payments", RoleTenantAdminName)
	if ar == nil {
		t.Fatalf("no %s AccessRole in vela-tenant-payments: %v", RoleTenantAdminName, p.AccessRoles)
	}
	if ar.Spec.Role != RoleTenantAdminName || ar.Spec.MaxDuration.Duration != 30*time.Minute || !ar.Spec.RequireReason ||
		ar.Spec.RequireApproval == nil || !slices.ContainsFunc(ar.Spec.RequireApproval.Approvers, func(s rbacv1.Subject) bool { return s.Name == "acme-platform" }) {
		t.Errorf("session rules are the level above's: %+v", ar.Spec)
	}
	if len(ar.Spec.AssumableBy) != 1 || ar.Spec.AssumableBy[0].Name != "payments-leads" {
		t.Errorf("assumable by the assume-only admins: %v", ar.Spec.AssumableBy)
	}

	crb := map[string][]string{}
	for _, b := range p.ClusterRoleBindings {
		for _, s := range b.Subjects {
			crb[b.Name] = append(crb[b.Name], s.Namespace+"/"+s.Name)
		}
	}
	if got := crb[TenantAdminRole("payments")]; !slices.Contains(got, roleAccount("payments", RoleTenantAdminName)) || slices.Contains(got, "/payments-leads") {
		t.Errorf("the session account holds the Tenant's admin role, the people do not: %v", got)
	}
	if got := bindingsIn(p, "vela-tenant-payments")[TenantAdminRole("payments")]; !slices.Contains(got, roleAccount("payments", RoleTenantAdminName)) {
		t.Errorf("and its Projects, in the Tenant namespace: %v", got)
	}
	if got := bindingsIn(p, "payments-api")[ProjectRoleName(v1alpha1.ProjectRoleAdmin)]; !slices.Contains(got, roleAccount("payments", RoleTenantAdminName)) || slices.Contains(got, "payments-leads") {
		t.Errorf("and admin in every project below: %v", got)
	}
}

func TestATenantRoleGivesItsRoleInEveryProjectBelow(t *testing.T) {
	s := kepState()
	s.AccessRoles = map[string][]accessv1alpha1.AccessRole{"vela-tenant-acme": {{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "oncall"},
		Spec: accessv1alpha1.AccessRoleSpec{Role: string(v1alpha1.ProjectRoleOperator), AssumableBy: []rbacv1.Subject{group("sre")}}}}}
	p := Compute(s)
	for _, ns := range []string{"payments-api", "payments-batch", "scoring"} {
		if got := bindingsIn(p, ns)[ProjectRoleName(v1alpha1.ProjectRoleOperator)]; !slices.Contains(got, roleAccount("acme", "oncall")) {
			t.Errorf("acme's oncall is operator in %s: %v", ns, got)
		}
	}
}

func TestTenantDefinitionsAreWrittenByItsAdminsAndTenantAuthors(t *testing.T) {
	s := kepState()
	s.Tenants["payments"].Spec.LocalDefinitions = []v1alpha1.LocalDefinitionKind{"component", "trait"}
	s.AccessRoles = map[string][]accessv1alpha1.AccessRole{"vela-tenant-payments": {{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "defs"},
		Spec: accessv1alpha1.AccessRoleSpec{Role: RoleTenantAuthorName, AssumableBy: []rbacv1.Subject{group("payments-platform")}}}}}
	p := Compute(s)
	got := bindingsIn(p, "vela-tenant-payments")
	for _, k := range []string{"component", "trait"} {
		if b := got[RoleAuthorPrefix+k]; !slices.Contains(b, "payments-leads") || !slices.Contains(b, "acme-platform") || !slices.Contains(b, roleAccount("payments", "defs")) {
			t.Errorf("%s definitions in payments' namespace: %v", k, b)
		}
	}
	if _, ok := got[RoleAuthorPrefix+"workflowstep"]; ok {
		t.Error("only the kinds payments' localDefinitions allow")
	}
	if b := bindingsIn(p, "vela-tenant-acme")[RoleAuthorPrefix+"component"]; slices.Contains(b, "payments-leads") {
		t.Error("nothing in the Tenant above")
	}
}

// An author's role names a resource the hub serves, or it lets nobody write anything.
func TestAuthorsMayWriteEachKindTheyAreGiven(t *testing.T) {
	served := map[string]bool{}
	crds, err := filepath.Glob("../../charts/vela-core/crds/core.oam.dev_*.yaml")
	require.NoError(t, err)
	for _, f := range crds {
		served[strings.TrimSuffix(strings.TrimPrefix(filepath.Base(f), "core.oam.dev_"), ".yaml")] = true
	}
	authors := 0
	for _, cr := range ShippedRoles() {
		if !strings.HasPrefix(cr.Name, RoleAuthorPrefix) {
			continue
		}
		authors++
		for _, rule := range cr.Rules {
			for _, resource := range rule.Resources {
				require.True(t, served[resource], "%s names %s", cr.Name, resource)
			}
		}
	}
	require.Equal(t, len(AllLocalDefinitionKinds), authors)
}

// Someone approving from outside a project opens the Operation they were asked about and answers it, and no more.
func TestTheOperationApproverOnlyOpensAndAnswers(t *testing.T) {
	var rules []rbacv1.PolicyRule
	for _, cr := range ShippedRoles() {
		if cr.Name == RoleOperationApprover {
			rules = cr.Rules
		}
	}
	require.Equal(t, []rbacv1.PolicyRule{
		{Verbs: []string{"get"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"operations"}},
		{Verbs: []string{"patch"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"operations/status"}},
	}, rules)
}

func TestTheWorkflowControlsAccountReachesOnlyProjectsThatMayUseThem(t *testing.T) {
	invoke := func(name string, templates ...string) rbacv1.ClusterRole {
		return rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{roles.LabelImpact: "safe"}},
			Rules: []rbacv1.PolicyRule{{Verbs: []string{"invoke"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"operationtemplates"}, ResourceNames: templates}}}
	}
	module := "vela:operations:module:workflow"
	safe := roles.ImpactRole(module, "safe")
	bound := func(defaults string, granted []string, impacts []v1alpha1.OperationImpact, written ...rbacv1.ClusterRole) []string {
		st := kepState()
		st.Config = roles.Config{DefaultOperations: defaults}
		if impacts != nil {
			st.Config.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{}
			for _, r := range operatingRoles {
				st.Config.ProjectRoles[r] = v1alpha1.ProjectRoleSettings{OperationImpact: impacts}
			}
		}
		st.Tenants["payments"].Spec.Ceiling = append(st.Tenants["payments"].Spec.Ceiling, granted...)
		st.Projects["payments-api"].Spec.Operations = granted
		inner := st.Roles
		st.Roles = func(n string) (rbacv1.ClusterRole, bool) {
			for _, r := range written {
				if r.Name == n {
					return r, true
				}
			}
			return inner(n)
		}
		var in []string
		for _, b := range Compute(st).RoleBindings {
			if b.Name != RoleWorkflowControls {
				continue
			}
			require.Equal(t, rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: RoleWorkflowControls}, b.RoleRef)
			require.Equal(t, []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: "vela-system", Name: "vela-workflow-controls"}}, b.Subjects)
			in = append(in, b.Namespace)
		}
		return in
	}
	controls := invoke(safe, "vela-system.workflow-resume", "vela-system.workflow-suspend")
	require.Contains(t, bound(module, nil, nil, controls), "payments-api", "the hub's default")
	require.Empty(t, bound("none", nil, nil, controls), "no project was given them")
	require.Empty(t, bound(module, nil, nil, invoke(safe, "vela-system.other")), "none is installed")
	require.Empty(t, bound(module, nil, []v1alpha1.OperationImpact{"irreversible"}, controls), "nobody's impacts allow one")
	one := "vela:operations:vela-system.workflow-suspend"
	require.Equal(t, []string{"payments-api"}, bound("none", []string{one}, nil, invoke(one, "vela-system.workflow-suspend")), "one template, one project")
	// A template of that name elsewhere, or one KubeVela's controller carries out, is no reason to let the account in.
	other := "vela:operations:payments-api.workflow-suspend"
	require.Empty(t, bound("none", []string{other}, nil, invoke(other, "payments-api.workflow-suspend")))
	rollback := "vela:operations:vela-system.workflow-rollback"
	require.Empty(t, bound("none", []string{rollback}, nil, invoke(rollback, "vela-system.workflow-rollback")))
}

func TestTheWorkflowControlsRoleWritesOnlyAnApplicationsStatus(t *testing.T) {
	i := slices.IndexFunc(ShippedRoles(), func(r rbacv1.ClusterRole) bool { return r.Name == RoleWorkflowControls })
	require.GreaterOrEqual(t, i, 0)
	require.Equal(t, []rbacv1.PolicyRule{
		{Verbs: []string{"get"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"applications"}},
		{Verbs: []string{"get", "patch", "update"}, APIGroups: []string{"core.oam.dev"}, Resources: []string{"applications/status"}},
	}, ShippedRoles()[i].Rules)
}

// A project's Applications and own namespace are on the hub wherever it deploys, so an Operation on them runs there.
func TestAProjectsPeopleOperateOnTheHubWhereverItDeploys(t *testing.T) {
	st := kepState()
	require.NotContains(t, Compute(st).Projects["payments-api"].Destinations, "local/payments-api")
	got := bindingsIn(Compute(st), "payments-api")
	require.Equal(t, []string{"acme-sre"}, got["vela-operate:operator:local"])
	require.NotEmpty(t, got["vela-operate:developer:local"])

	st.Projects["payments-api"].Spec.OperateClusters = map[v1alpha1.ProjectRole][]string{v1alpha1.ProjectRoleAdmin: {"local"}}
	p := Compute(st)
	got = bindingsIn(p, "payments-api")
	require.NotEmpty(t, got["vela-operate:admin:local"])
	require.Empty(t, got["vela-operate:operator:local"], "narrowed, as any cluster is")
	for _, problem := range p.Projects["payments-api"].Problems {
		require.NotEqual(t, "OperateCluster", problem.Kind, problem.Name)
	}
}

// Whoever is a project's admin now edits it: its people and environments are theirs to say.
func TestWhoEditsAProject(t *testing.T) {
	no := false
	user := func(n string) rbacv1.Subject {
		return rbacv1.Subject{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: n}
	}
	account := "ServiceAccount payments-api/" + sessions.RoleAccount("admin")
	for name, c := range map[string]struct {
		change func(t *v1alpha1.Tenant, p *v1alpha1.Project)
		want   []string
	}{
		"nobody, with no admins": {func(*v1alpha1.Tenant, *v1alpha1.Project) {}, nil},
		"its own admin": {func(_ *v1alpha1.Tenant, p *v1alpha1.Project) {
			p.Spec.Members = []v1alpha1.Member{{Role: "admin", Subject: user("ann")}}
		}, []string{"User /ann"}},
		"an admin of every project of its Tenant": {func(tn *v1alpha1.Tenant, _ *v1alpha1.Project) {
			tn.Spec.Members = []v1alpha1.Member{{Role: "admin", Subject: user("ann")}}
		}, []string{"User /ann"}},
		"whoever assumes admin, and only while they do": {func(_ *v1alpha1.Tenant, p *v1alpha1.Project) {
			p.Spec.Members = []v1alpha1.Member{{Role: "viewer", Assume: []v1alpha1.ProjectRole{"admin"}, Subject: user("ann")}}
		}, []string{account}},
		"nobody standing where the Tenant has no standing roles": {func(tn *v1alpha1.Tenant, p *v1alpha1.Project) {
			tn.Spec.StandingGrants = &no
			p.Spec.Members = []v1alpha1.Member{{Role: "admin", Subject: user("ann")}}
		}, []string{account}},
		"no developer": {func(_ *v1alpha1.Tenant, p *v1alpha1.Project) {
			p.Spec.Members = []v1alpha1.Member{{Role: "developer", Subject: user("ann")}}
		}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			s := kepState()
			for _, tn := range s.Tenants {
				tn.Spec.Admins, tn.Spec.Members = nil, nil
			}
			c.change(s.Tenants["payments"], s.Projects["payments-api"])
			var got []string
			for _, b := range Compute(s).RoleBindings {
				if b.Name == ProjectEditRole("api") && b.Namespace == "vela-tenant-payments" {
					for _, x := range b.Subjects {
						got = append(got, x.Kind+" "+x.Namespace+"/"+x.Name)
					}
				}
			}
			require.ElementsMatch(t, c.want, got)
		})
	}
}
