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
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

// targets works out where each target the project may name points: those of the Tenants above it, outermost first,
// then its own. A name a Tenant above uses is that Tenant's.
func (pl *planner) targets(p *v1alpha1.Project, chain []*v1alpha1.Tenant, res *ProjectResult, granted map[string]bool, problem func(kind, name, reason string)) {
	owner := map[string]string{}
	add := func(list []v1alpha1.Target, tenant string) {
		for _, t := range list {
			if by, taken := owner[t.Name]; taken {
				problem("Target", t.Name, fmt.Sprintf("target %s is Tenant %s's: give this one another name", t.Name, by))
				continue
			}
			owner[t.Name] = tenant
			st := v1alpha1.TargetStatus{Name: t.Name, Tenant: tenant, Environment: t.Environment}
			if st.Environment == "" {
				st.Environment = v1alpha1.DefaultEnvironment
			}
			st.Destinations, st.Message = pl.target(p, chain, t, st.Environment, res, granted)
			res.Targets = append(res.Targets, st)
		}
	}
	for _, t := range chain {
		add(t.Spec.Targets, t.Name)
	}
	add(p.Spec.Targets, "")
}

func (pl *planner) target(p *v1alpha1.Project, chain []*v1alpha1.Tenant, t v1alpha1.Target, environment string, res *ProjectResult, granted map[string]bool) ([]string, string) {
	at := res.EnvironmentDestinations[environment]
	if strings.Contains(environment, "/") {
		if at = pl.others(environment, granted); len(at) == 0 {
			return nil, fmt.Sprintf("%s is not granted environment %s", ProjectRef(p), environment)
		}
	} else if !slices.ContainsFunc(access.ProjectEnvironments(p), func(e v1alpha1.ProjectEnvironment) bool { return e.Name == environment }) {
		return nil, fmt.Sprintf("%s has no environment %s", ProjectRef(p), environment)
	}
	if len(t.Clusters) == 0 && t.ClusterSelector == nil {
		if len(at) == 0 {
			return nil, fmt.Sprintf("environment %s is on no cluster", environment)
		}
		return at, ""
	}
	var why string
	picked := map[string]bool{}
	for _, c := range pl.namedClusters(t.Clusters, chain, func(reason string) { why = reason }) {
		picked[c.Name] = true
	}
	if why != "" {
		return nil, why
	}
	var out []string
	for _, c := range pl.s.Clusters {
		if !picked[c.Name] && !roles.SelectsCluster(v1alpha1.DestinationSelector{ClusterSelector: t.ClusterSelector}, c) {
			continue
		}
		i := slices.IndexFunc(at, func(d string) bool { return strings.HasPrefix(d, c.Name+"/") })
		if i < 0 {
			return nil, fmt.Sprintf("environment %s does not allow cluster %s", environment, c.Name)
		}
		out = append(out, at[i])
	}
	if len(out) == 0 {
		return nil, "no cluster has its labels"
	}
	return out, ""
}

// others are the destinations granted here that are another project's environment, <tenant>/<project>/<name>.
func (pl *planner) others(ref string, granted map[string]bool) []string {
	i := strings.LastIndex(ref, "/")
	var out []string
	for ns, other := range pl.s.Projects {
		if ProjectRef(other) != ref[:i] {
			continue
		}
		for _, e := range pl.s.Environments[ns] {
			if e.Name != ref[i+1:] || e.Phase != v1alpha1.NamespaceReady {
				continue
			}
			for _, c := range pl.s.Clusters {
				if d := c.Name + "/" + e.Namespace; granted[d] {
					out = append(out, d)
				}
			}
		}
	}
	return out
}
