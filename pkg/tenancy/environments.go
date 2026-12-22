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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// environmentClusters are the clusters a project's environments may use: those its Tenants' allowed destinations
// select, or the hub alone where no Tenant in chain writes any, narrowed by the project's own clusters.
func (pl *planner) environmentClusters(p *v1alpha1.Project, chain []*v1alpha1.Tenant, granted []resolvedCluster) []roles.Cluster {
	platform := ProjectTenant(p) == PlatformTenant()
	var out []roles.Cluster
	for _, c := range pl.s.Clusters {
		// The Platform deploys anywhere, but its namespace is no environment to make on other clusters.
		if platform && c.Name != multicluster.ClusterLocalName || !roles.WithinDestinationCeiling(chain, c) {
			continue
		}
		if len(p.Spec.Clusters) == 0 || slices.ContainsFunc(granted, func(g resolvedCluster) bool { return hasCluster(g.members, c.Name) }) {
			out = append(out, c)
		}
	}
	return out
}

func hasCluster(list []roles.Cluster, name string) bool {
	return slices.ContainsFunc(list, func(c roles.Cluster) bool { return c.Name == name })
}

// environments binds the project's own environments, each as pins on the clusters it may use, with no grant. One
// whose namespace another project holds reaches nothing.
func (pl *planner) environments(p *v1alpha1.Project, chain []*v1alpha1.Tenant, granted []resolvedCluster, res *ProjectResult,
	destinations map[string]bool, lbl map[string]string, problem func(kind, name, reason string)) {
	ns := ProjectNamespace(p)
	base := pl.environmentClusters(p, chain, granted)
	res.Owned = map[string]string{}
	res.EnvironmentDestinations = map[string][]string{}
	allow := func(cluster, env string) bool {
		key := cluster + "/" + env
		if destinations[key] {
			return false
		}
		destinations[key] = true
		role := roles.DestinationRole(cluster, env)
		pl.bind(ns, role, role, lbl, saSubject(ns))
		return true
	}
	for _, e := range access.ProjectEnvironments(p) {
		held := slices.ContainsFunc(pl.s.Environments[ns], func(s v1alpha1.EnvironmentStatus) bool {
			return s.Name == e.Name && s.Phase == v1alpha1.NamespaceReady
		})
		if !held {
			continue
		}
		if len(e.AllowedDestinations) > 0 {
			for _, c := range pl.s.Clusters {
				found := false
				for _, s := range e.AllowedDestinations {
					if !roles.SelectsCluster(s, c) {
						continue
					}
					for _, env := range s.Envs {
						if msg := DestinationWithinCeiling(chain, c, env); msg != "" {
							problem("Environment", e.Name, msg)
							continue
						}
						allow(c.Name, env)
						// The first on a cluster is what the environment means there; the others are only allowed.
						if !found {
							found = true
							res.EnvironmentDestinations[e.Name] = append(res.EnvironmentDestinations[e.Name], c.Name+"/"+env)
						}
					}
				}
			}
			continue
		}
		env := access.EnvironmentNamespace(p, e)
		clusters := base
		if len(e.Clusters) > 0 {
			clusters = nil
			for _, want := range pl.namedClusters(e.Clusters, chain, func(reason string) {
				problem("Environment", e.Name, fmt.Sprintf("environment %s: %s", e.Name, reason))
			}) {
				if !hasCluster(base, want.Name) {
					problem("Environment", e.Name, fmt.Sprintf("environment %s may not use cluster %s: its project or Tenant does not allow it", e.Name, want.Name))
					continue
				}
				clusters = append(clusters, want)
			}
		}
		for _, c := range clusters {
			res.EnvironmentDestinations[e.Name] = append(res.EnvironmentDestinations[e.Name], c.Name+"/"+env)
			if c.Name == multicluster.ClusterLocalName && env == ns {
				continue
			}
			// One granted, or adopted by a hub admin, needs no mark of the project's.
			if allow(c.Name, env) && e.Namespace == "" {
				res.Owned[c.Name+"/"+env] = e.Name
			}
		}
	}
}

// namedClusters resolves clusters by name or as set:<name>, in the hub's order.
func (pl *planner) namedClusters(entries []string, chain []*v1alpha1.Tenant, problem func(reason string)) []roles.Cluster {
	named := map[string]bool{}
	for _, rc := range pl.resolveClusters(entries, nil, chain, func(_, _, reason string) { problem(reason) }) {
		for _, c := range rc.members {
			named[c.Name] = true
		}
	}
	var out []roles.Cluster
	for _, c := range pl.s.Clusters {
		if named[c.Name] {
			out = append(out, c)
		}
	}
	return out
}
