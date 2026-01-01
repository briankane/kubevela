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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// DefaultImpacts are the impacts each project role invokes when neither the access-roles Config nor a Tenant
// says otherwise (KEP-2.37, Operations).
var DefaultImpacts = map[v1alpha1.ProjectRole][]v1alpha1.OperationImpact{
	v1alpha1.ProjectRoleOperator:  {"safe", "disruptive"},
	v1alpha1.ProjectRoleDeveloper: {"safe", "disruptive"},
	v1alpha1.ProjectRoleAdmin:     {"safe", "disruptive", "irreversible"},
}

// operatingRoles are the project roles that act on the project's Applications, and so on its clusters.
var operatingRoles = []v1alpha1.ProjectRole{v1alpha1.ProjectRoleOperator, v1alpha1.ProjectRoleDeveloper, v1alpha1.ProjectRoleAdmin}

// RoleImpacts is what a project role may invoke under chain: the nearest Tenant that sets it, else the hub's
// Config, else the default.
func RoleImpacts(role v1alpha1.ProjectRole, chain []*v1alpha1.Tenant, cfg roles.Config) []v1alpha1.OperationImpact {
	for i := len(chain) - 1; i >= 0; i-- {
		if s, ok := chain[i].Spec.ProjectRoles[role]; ok && s.OperationImpact != nil {
			return s.OperationImpact
		}
	}
	if s, ok := cfg.ProjectRoles[role]; ok && s.OperationImpact != nil {
		return s.OperationImpact
	}
	return DefaultImpacts[role]
}

// RoleApprovals is what a project role may approve under chain, found as RoleImpacts is. By default admins approve every
// impact and nobody else any.
func RoleApprovals(role v1alpha1.ProjectRole, chain []*v1alpha1.Tenant, cfg roles.Config) []v1alpha1.OperationImpact {
	for i := len(chain) - 1; i >= 0; i-- {
		if s, ok := chain[i].Spec.ProjectRoles[role]; ok && s.ApproveImpact != nil {
			return s.ApproveImpact
		}
	}
	if s, ok := cfg.ProjectRoles[role]; ok && s.ApproveImpact != nil {
		return s.ApproveImpact
	}
	if role == v1alpha1.ProjectRoleAdmin {
		return roles.Impacts
	}
	return nil
}

const (
	operationsPrefix = "vela:operations:"
	approvesAll      = operationsPrefix + "approve"
	skipsAll         = operationsPrefix + "skip"
)

// approveRole is the role that approves what an operation role runs.
func approveRole(runs string) string {
	return approvesAll + ":" + strings.TrimPrefix(runs, operationsPrefix)
}

func (pl *planner) exists(role string) bool {
	_, ok := pl.s.Roles(role)
	return ok
}

// mayRun says why a project under chain may not be given level to run, or "" when it may.
func (pl *planner) mayRun(level string, chain []*v1alpha1.Tenant) string {
	switch {
	case level == approvesAll || strings.HasPrefix(level, approvesAll+":"):
		return level + " approves operations, and operations names what is run: approveImpact says who approves"
	case level == skipsAll:
		return level + " skips operations, and operations names what is run"
	}
	return WithinCeiling(level, chain, pl.s.Roles)
}

// OperationBinding names the binding of one project role to one operation role.
func OperationBinding(role v1alpha1.ProjectRole, operationRole string) string {
	return "vela-ops:" + string(role) + ":" + strings.TrimPrefix(operationRole, "vela:operations:")
}

// OperateBinding names the binding of one project role to one cluster's operate role.
func OperateBinding(role v1alpha1.ProjectRole, cluster string) string {
	return "vela-operate:" + string(role) + ":" + cluster
}

// operations binds the project's operation levels and its clusters' operate roles to each role's people, so the
// grant and the impact meet in one role and the cluster check is asked in the project.
func (pl *planner) operations(p *v1alpha1.Project, chain []*v1alpha1.Tenant, subjects map[v1alpha1.ProjectRole][]rbacv1.Subject,
	destinations []string, lbl map[string]string, problem func(kind, name, reason string)) {
	ns := ProjectNamespace(p)
	var levels []string
	for _, t := range chain {
		for _, l := range t.Spec.Operations {
			// The Tenant is told of one it may not give.
			if pl.mayRun(l, chain) == "" && !slices.Contains(levels, l) {
				levels = append(levels, l)
			}
		}
	}
	for _, l := range p.Spec.Operations {
		if msg := pl.mayRun(l, chain); msg != "" {
			problem("Operation", l, msg)
			continue
		}
		if !slices.Contains(levels, l) {
			levels = append(levels, l)
		}
	}
	if d := pl.s.Config.DefaultOperations; d != "" && d != "none" {
		levels = append(levels, d)
	}
	controls := false
	for _, role := range operatingRoles {
		who := subjects[role]
		if len(who) == 0 {
			continue
		}
		allowed := map[v1alpha1.OperationImpact]bool{}
		for _, i := range RoleImpacts(role, chain, pl.s.Config) {
			allowed[i] = true
		}
		approved := map[v1alpha1.OperationImpact]bool{}
		for _, i := range RoleApprovals(role, chain, pl.s.Config) {
			approved[i] = true
		}
		for _, l := range levels {
			for _, combined := range pl.combined(l, allowed, problem) {
				pl.bind(ns, OperationBinding(role, combined), combined, lbl, who...)
				controls = controls || pl.invokesControls(combined)
			}
			for _, combined := range pl.combined(l, approved, func(string, string, string) {}) {
				// Only what can be held for approval has a role to approve it.
				if approve := approveRole(combined); pl.exists(approve) {
					pl.bind(ns, OperationBinding(role, approve), approve, lbl, who...)
				}
			}
		}
	}
	if controls {
		pl.bind(ns, RoleWorkflowControls, RoleWorkflowControls, lbl,
			rbacv1.Subject{Kind: rbacv1.ServiceAccountKind, Namespace: oam.SystemDefinitionNamespace, Name: RoleWorkflowControls})
	}

	// Each destination cluster, and the hub, where the project's Applications are, for every operating role unless
	// operateClusters narrows that cluster to some.
	clusters := map[string]bool{multicluster.ClusterLocalName: true}
	for _, t := range destinations {
		c, _, _ := strings.Cut(t, "/")
		clusters[c] = true
	}
	narrowed := map[string]map[v1alpha1.ProjectRole]bool{}
	for role, cs := range p.Spec.OperateClusters {
		for _, c := range cs {
			if !clusters[c] {
				problem("OperateCluster", c, "operateClusters names "+c+", which is not one of the project's destination clusters")
				continue
			}
			if narrowed[c] == nil {
				narrowed[c] = map[v1alpha1.ProjectRole]bool{}
			}
			narrowed[c][role] = true
		}
	}
	names := make([]string, 0, len(clusters))
	for c := range clusters {
		names = append(names, c)
	}
	sort.Strings(names)
	for _, c := range names {
		for _, role := range operatingRoles {
			if len(subjects[role]) == 0 || (narrowed[c] != nil && !narrowed[c][role]) {
				continue
			}
			op := roles.ClusterOperateRole(roles.ClusterRole(c))
			pl.bind(ns, OperateBinding(role, c), op, lbl, subjects[role]...)
		}
	}
}

// workflowControls are the templates in vela-system that run as the RoleWorkflowControls account. KubeVela's controller
// carries out a rollback itself.
var workflowControls = []string{"workflow-suspend", "workflow-resume", "workflow-restart", "workflow-terminate"}

// invokesControls reports whether an operation role invokes any of the workflow controls.
func (pl *planner) invokesControls(role string) bool {
	r, _ := pl.s.Roles(role)
	return slices.ContainsFunc(workflowControls, func(name string) bool {
		req := access.Request{Verb: access.VerbInvoke, Group: "core.oam.dev", Resource: "operationtemplates",
			Name: access.QualifiedName(oam.SystemDefinitionNamespace, name)}
		return slices.ContainsFunc(r.Rules, func(rule rbacv1.PolicyRule) bool { return access.RuleAllows(rule, req) })
	})
}

// combined returns the roles a level becomes at the impacts allowed: the plain impact roles for every template,
// the level's own impact roles for a module or category, and a single template only if its impact is allowed.
func (pl *planner) combined(level string, allowed map[v1alpha1.OperationImpact]bool, problem func(kind, name, reason string)) []string {
	var out []string
	switch {
	case level == roles.RoleOperationsAll || strings.HasPrefix(level, "vela:operations:module:") || strings.HasPrefix(level, "vela:operations:category:"):
		// Only roles vela-access has written: a module with no templates yet is bound once its first appears,
		// since the Tenant controller watches ClusterRoles.
		for _, i := range roles.Impacts {
			if _, ok := pl.s.Roles(roles.ImpactRole(level, i)); allowed[i] && ok {
				out = append(out, roles.ImpactRole(level, i))
			}
		}
	case strings.HasPrefix(level, "vela:operations:"):
		r, ok := pl.s.Roles(level)
		if !ok {
			problem("Operation", level, "role "+level+" does not exist")
			return nil
		}
		if allowed[v1alpha1.OperationImpact(r.Labels[roles.LabelImpact])] {
			out = append(out, level)
		}
	default:
		problem("Operation", level, level+" is not an operations role")
	}
	return out
}
