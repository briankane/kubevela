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

package policy

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/utils"
)

// CheckClusterCounts refuses the counts of a topology that can't be met or don't go with the rest of it.
func CheckClusterCounts(spec *v1alpha1.TopologyPolicySpec) error {
	if spec.MinClusters == nil && len(spec.Components) == 0 {
		return nil
	}
	if spec.Clusters != nil {
		return fmt.Errorf("minClusters and components go with clusterLabelSelector, environment or targets, not with clusters, which names them already")
	}
	if spec.Environment == "" && spec.Targets == nil && GetClusterLabelSelectorInTopology(spec) == nil {
		return fmt.Errorf("minClusters and components need clusterLabelSelector, environment or targets to choose clusters by")
	}
	if spec.MinClusters != nil && *spec.MinClusters < 0 {
		return fmt.Errorf("minClusters can't be less than 0")
	}
	var names []string
	for _, c := range spec.Components {
		switch {
		case c.Name == "":
			return fmt.Errorf("each of components needs a name")
		case slices.Contains(names, c.Name):
			return fmt.Errorf("component %s is there twice", c.Name)
		case c.MinClusters != nil && *c.MinClusters < 0:
			return fmt.Errorf("minClusters of component %s can't be less than 0", c.Name)
		}
		names = append(names, c.Name)
	}
	return nil
}

func minClusters(spec *v1alpha1.TopologyPolicySpec, component string) int {
	least := spec.MinClusters
	for _, c := range spec.Components {
		if c.Name == component && c.MinClusters != nil {
			least = c.MinClusters
		}
	}
	if least == nil {
		return 0
	}
	return *least
}

// CountedPlacements are where components go of the clusters in placements, by each topology in policies that says how many
// clusters they need. topologies are the names of all in policies.
func CountedPlacements(ctx context.Context, cli client.Client, appNs string, policies []v1beta1.AppPolicy, components []common.ApplicationComponent, placements []v1alpha1.PlacementDecision) (topologies []string, at []common.ComponentPlacement, err error) {
	for _, p := range policies {
		if p.Type != v1alpha1.TopologyPolicyType || p.Properties == nil {
			continue
		}
		topologies = append(topologies, p.Name)
		spec := &v1alpha1.TopologyPolicySpec{}
		if err := utils.StrictUnmarshal(p.Properties.Raw, spec); err != nil {
			return nil, nil, fmt.Errorf("failed to parse topology policy %s: %w", p.Name, err)
		}
		if spec.MinClusters == nil && len(spec.Components) == 0 {
			continue
		}
		if err := CheckClusterCounts(spec); err != nil {
			return nil, nil, fmt.Errorf("topology policy %s: %w", p.Name, err)
		}
		if strings.HasPrefix(p.Name, "inline-") {
			return nil, nil, fmt.Errorf("a topology written into a step can't have minClusters or components: put it in the Application's policies, and name it in the step")
		}
		own, err := GetPlacementsFromTopologyPolicies(ctx, cli, appNs, []v1beta1.AppPolicy{p}, true)
		if err != nil {
			return nil, nil, err
		}
		clusters := clustersOf(own)
		in := clustersOf(placements)
		clusters = slices.DeleteFunc(clusters, func(c string) bool { return !slices.Contains(in, c) })
		for _, c := range components {
			if least := minClusters(spec, c.Name); least > 0 {
				at = append(at, common.ComponentPlacement{Component: c.Name, Topology: p.Name, Clusters: slices.Clone(clusters), MinClusters: least})
			}
		}
	}
	return topologies, at, nil
}

// clustersOf are the clusters of placements, each once, by name.
func clustersOf(placements []v1alpha1.PlacementDecision) []string {
	var out []string
	for _, p := range placements {
		out = append(out, p.Cluster)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// BelowMinimum says which of placements have fewer clusters than they need: "website: 1 of 2 clusters". It is empty where
// none has.
func BelowMinimum(placements []common.ComponentPlacement) string {
	var out []string
	for _, p := range placements {
		if len(p.Clusters) < p.MinClusters {
			out = append(out, fmt.Sprintf("%s: %d of %d clusters", p.Component, len(p.Clusters), p.MinClusters))
		}
	}
	return strings.Join(out, ", ")
}
