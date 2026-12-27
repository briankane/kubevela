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
	"slices"
	"strings"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// OperatorRoles are the project roles that run operations, as they are listed.
var OperatorRoles = []v1alpha1.ProjectRole{v1alpha1.ProjectRoleAdmin, v1alpha1.ProjectRoleDeveloper, v1alpha1.ProjectRoleOperator}

// Operator is what a project role runs and approves, by impact.
type Operator struct {
	Role         string
	Run, Approve []string
}

// Operators are what each project role runs and approves under the last Tenant of chain, root first.
func Operators(chain []*v1alpha1.Tenant, cfg roles.Config) []Operator {
	impacts := func(of []v1alpha1.OperationImpact) []string {
		out := []string{}
		for _, i := range roles.Impacts {
			if slices.Contains(of, i) {
				out = append(out, string(i))
			}
		}
		return out
	}
	out := make([]Operator, 0, len(OperatorRoles))
	for _, r := range OperatorRoles {
		out = append(out, Operator{Role: string(r), Run: impacts(RoleImpacts(r, chain, cfg)), Approve: impacts(RoleApprovals(r, chain, cfg))})
	}
	return out
}

// SetOperator writes on t what role runs and approves, each nil to go by the level above, and empty for nothing.
func SetOperator(t *v1alpha1.Tenant, role v1alpha1.ProjectRole, run, approve []v1alpha1.OperationImpact) error {
	if !slices.Contains(OperatorRoles, role) {
		return fmt.Errorf("%s is not a role that runs operations", role)
	}
	own := t.Spec.ProjectRoles[role]
	own.OperationImpact, own.ApproveImpact = run, approve
	if own.Sessions == nil && own.OperationImpact == nil && own.ApproveImpact == nil && own.DestinationAccess == nil {
		if delete(t.Spec.ProjectRoles, role); len(t.Spec.ProjectRoles) == 0 {
			t.Spec.ProjectRoles = nil
		}
		return nil
	}
	if t.Spec.ProjectRoles == nil {
		t.Spec.ProjectRoles = map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{}
	}
	t.Spec.ProjectRoles[role] = own
	return nil
}

// OperatedCluster is a cluster a project deploys to and the project roles that run operations there.
type OperatedCluster struct {
	Name  string
	Roles []string
}

// OperatedClusters are the clusters p deploys to, the hub first, where its Applications are.
func OperatedClusters(p *v1alpha1.Project) []OperatedCluster {
	names := []string{}
	for _, d := range p.Status.Destinations {
		if c, _, _ := strings.Cut(d, "/"); c != multicluster.ClusterLocalName && !slices.Contains(names, c) {
			names = append(names, c)
		}
	}
	slices.Sort(names)
	out := []OperatedCluster{}
	for _, c := range append([]string{multicluster.ClusterLocalName}, names...) {
		var only, all []string
		for _, r := range OperatorRoles {
			all = append(all, string(r))
			if slices.Contains(p.Spec.OperateClusters[r], c) {
				only = append(only, string(r))
			}
		}
		if only == nil {
			only = all // one no role is named for is every role's
		}
		out = append(out, OperatedCluster{Name: c, Roles: only})
	}
	return out
}

// SetOperatedCluster writes on p that only the roles of only run operations on cluster.
func SetOperatedCluster(p *v1alpha1.Project, cluster string, only []v1alpha1.ProjectRole) error {
	if !slices.ContainsFunc(OperatedClusters(p), func(c OperatedCluster) bool { return c.Name == cluster }) {
		return fmt.Errorf("project %s does not deploy to %s", ProjectRef(p), cluster)
	}
	for _, r := range only {
		if !slices.Contains(OperatorRoles, r) {
			return fmt.Errorf("%s is not a role that runs operations", r)
		}
	}
	if len(only) == 0 {
		return fmt.Errorf("leave at least one role on %s: a cluster no role is named for is every role's", cluster)
	}
	every := !slices.ContainsFunc(OperatorRoles, func(r v1alpha1.ProjectRole) bool { return !slices.Contains(only, r) })
	next := map[v1alpha1.ProjectRole][]string{}
	for r, cs := range p.Spec.OperateClusters {
		if cs = slices.DeleteFunc(slices.Clone(cs), func(c string) bool { return c == cluster }); len(cs) > 0 {
			next[r] = cs
		}
	}
	for _, r := range OperatorRoles {
		if !every && slices.Contains(only, r) {
			next[r] = append(next[r], cluster)
		}
	}
	if p.Spec.OperateClusters = next; len(next) == 0 {
		p.Spec.OperateClusters = nil
	}
	return nil
}
