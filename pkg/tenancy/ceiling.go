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
	"path"

	rbacv1 "k8s.io/api/rbac/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

// Covers reports whether owner's rules allow everything rule allows, request by request.
func Covers(owner []rbacv1.PolicyRule, rule rbacv1.PolicyRule) bool {
	names := rule.ResourceNames
	if len(names) == 0 {
		names = []string{""}
	}
	for _, v := range rule.Verbs {
		for _, g := range rule.APIGroups {
			for _, res := range rule.Resources {
				for _, n := range names {
					req := access.Request{Verb: v, Group: g, Resource: res, Name: n}
					ok := false
					for _, o := range owner {
						if access.RuleAllows(o, req) {
							ok = true
							break
						}
					}
					if !ok {
						return false
					}
				}
			}
		}
	}
	return true
}

// RoleLookup finds a ClusterRole by name, its aggregated rules filled in.
type RoleLookup func(name string) (rbacv1.ClusterRole, bool)

// WithinCeiling reports why a role may not be granted under chain, or "" when it may. Each tenant in the chain
// that writes a ceiling must hold a role in it that covers this one.
func WithinCeiling(role string, chain []*v1alpha1.Tenant, lookup RoleLookup) string {
	want, ok := lookup(role)
	if !ok {
		return fmt.Sprintf("role %s does not exist", role)
	}
	for _, t := range chain {
		if len(t.Spec.Ceiling) == 0 {
			continue
		}
		if !ceilingCovers(t.Spec.Ceiling, want, lookup) {
			return fmt.Sprintf("%s is outside Tenant %s's ceiling", role, t.Name)
		}
	}
	return ""
}

func ceilingCovers(ceiling []string, want rbacv1.ClusterRole, lookup RoleLookup) bool {
	var owner []rbacv1.PolicyRule
	for _, c := range ceiling {
		if c == want.Name {
			return true
		}
		if r, ok := lookup(c); ok {
			owner = append(owner, r.Rules...)
		}
	}
	if len(want.Rules) == 0 {
		return false
	}
	for _, rule := range want.Rules {
		if !Covers(owner, rule) {
			return false
		}
	}
	return true
}

// DestinationWithinCeiling reports why env on cluster is outside chain's destinations, or "" when it is inside. Each
// tenant that writes destinations must hold one selecting the cluster with an env pattern matching env; where none
// does, a project has its own environments on the hub and nothing it is granted.
func DestinationWithinCeiling(chain []*v1alpha1.Tenant, c roles.Cluster, env string) string {
	if roles.NothingAllowed(chain) {
		return nothingAllowed(chain)
	}
	for _, t := range chain {
		if len(t.Spec.AllowedDestinations) == 0 {
			continue
		}
		in := false
		for _, ts := range t.Spec.AllowedDestinations {
			if roles.SelectsCluster(ts, c) && envMatches(ts.Envs, env) {
				in = true
				break
			}
		}
		if !in {
			return fmt.Sprintf("env %s on cluster %s is outside Tenant %s's destinations", env, c.Name, t.Name)
		}
	}
	return ""
}

// ClusterWithinCeiling reports why a cluster is outside chain's destinations, or "" when some destination selects it.
func ClusterWithinCeiling(chain []*v1alpha1.Tenant, c roles.Cluster) string {
	if roles.WithinDestinationCeiling(chain, c) {
		return ""
	}
	if roles.NothingAllowed(chain) {
		return nothingAllowed(chain)
	}
	return outsideDestinations(c.Name)
}

func outsideDestinations(cluster string) string {
	return fmt.Sprintf("cluster %s is outside the Tenant's destinations", cluster)
}

func nothingAllowed(chain []*v1alpha1.Tenant) string {
	return fmt.Sprintf("the Platform allows Tenant %s no destinations, so its projects have the hub alone: a hub admin sets allowedDestinations on it", chain[0].Name)
}

func envMatches(patterns []string, env string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, env); ok {
			return true
		}
	}
	return false
}

// NameWithinCeiling reports why a project name is outside chain's projectNames, or "" when it is inside.
func NameWithinCeiling(chain []*v1alpha1.Tenant, name string) string {
	for _, t := range chain {
		if len(t.Spec.ProjectNames) > 0 && !envMatches(t.Spec.ProjectNames, name) {
			return fmt.Sprintf("project name %s is outside Tenant %s's projectNames", name, t.Name)
		}
	}
	return ""
}

// ChainProblem reports a tenant chain that is broken: a missing parent, a cycle, or too deep.
func ChainProblem(name string, tenants map[string]*v1alpha1.Tenant) string {
	seen := map[string]bool{}
	depth := 0
	for n := name; n != ""; {
		if seen[n] {
			return fmt.Sprintf("tenant %s is its own ancestor", n)
		}
		seen[n] = true
		t, ok := tenants[n]
		if !ok {
			return fmt.Sprintf("tenant %s does not exist", n)
		}
		depth++
		if depth > MaxDepth {
			return fmt.Sprintf("tenant %s is more than %d deep", name, MaxDepth)
		}
		n = t.Spec.Parent
	}
	return ""
}
