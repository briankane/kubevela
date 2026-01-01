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
	"cmp"
	"fmt"
	"slices"
	"strings"

	"k8s.io/utils/ptr"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/utils"
)

// CheckClusterCounts refuses the counts and choices of a topology that can't be met or don't go with the rest of it.
func CheckClusterCounts(spec *v1alpha1.TopologyPolicySpec) error {
	if err := checkElsewhere(spec); err != nil {
		return err
	}
	if !choosesByComponent(spec) {
		return nil
	}
	if spec.Clusters != nil {
		return fmt.Errorf("minClusters, maxClusters and components go with clusterLabelSelector, environment or targets, not with clusters, which names them already")
	}
	if spec.Environment == "" && spec.Targets == nil && GetClusterLabelSelectorInTopology(spec) == nil {
		return fmt.Errorf("minClusters, maxClusters and components need clusterLabelSelector, environment or targets to choose clusters by")
	}
	if spec.MinClusters != nil && *spec.MinClusters < 0 {
		return fmt.Errorf("minClusters can't be less than 0")
	}
	if spec.MaxClusters != nil && *spec.MaxClusters < 1 {
		return fmt.Errorf("maxClusters can't be less than 1")
	}
	if most := maxClusters(spec, ""); most > 0 && minClusters(spec, "") > most {
		return fmt.Errorf("minClusters can't be more than maxClusters")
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
		case c.MaxClusters != nil && *c.MaxClusters < 1:
			return fmt.Errorf("maxClusters of component %s can't be less than 1", c.Name)
		case c.With == "" && maxClusters(spec, c.Name) > 0 && minClusters(spec, c.Name) > maxClusters(spec, c.Name):
			return fmt.Errorf("component %s needs %d clusters and may be on %d", c.Name, minClusters(spec, c.Name), maxClusters(spec, c.Name))
		case c.With == c.Name:
			return fmt.Errorf("component %s can't be with itself", c.Name)
		case c.With != "" && (c.MinClusters != nil || c.MaxClusters != nil || c.StartElsewhereAfter != "" || len(c.ClusterLabelSelector) > 0):
			return fmt.Errorf("component %s goes where %s does, so it can't have minClusters, maxClusters, startElsewhereAfter or clusterLabelSelector", c.Name, c.With)
		case c.With != "" && entryOf(spec, c.With).With != "":
			return fmt.Errorf("component %s is with %s, which is itself with %s: name that one", c.Name, c.With, entryOf(spec, c.With).With)
		}
		names = append(names, c.Name)
	}
	return nil
}

// entryOf is what spec says of component by its name, if anything.
func entryOf(spec *v1alpha1.TopologyPolicySpec, component string) v1alpha1.ComponentClusters {
	for _, c := range spec.Components {
		if c.Name == component {
			return c
		}
	}
	return v1alpha1.ComponentClusters{}
}

func minClusters(spec *v1alpha1.TopologyPolicySpec, component string) int {
	if least := entryOf(spec, component).MinClusters; least != nil {
		return *least
	}
	return ptr.Deref(spec.MinClusters, 0)
}

// maxClusters is 0 where there is no bound.
func maxClusters(spec *v1alpha1.TopologyPolicySpec, component string) int {
	if most := entryOf(spec, component).MaxClusters; most != nil {
		return *most
	}
	return ptr.Deref(spec.MaxClusters, 0)
}

// choosesByComponent says whether spec sends components to other than every cluster it comes to, or counts them.
func choosesByComponent(spec *v1alpha1.TopologyPolicySpec) bool {
	return spec.MinClusters != nil || spec.MaxClusters != nil || len(spec.Components) > 0
}

// CheckReaders refuses a component that needs more clusters than one it reads in its own cluster may be on.
func CheckReaders(spec *v1alpha1.TopologyPolicySpec, dependencies []common.ComponentDependency) error {
	lead := func(c string) string { return cmp.Or(entryOf(spec, c).With, c) }
	for _, d := range dependencies {
		reader, of := lead(d.Component), lead(d.DependsOn)
		if most := maxClusters(spec, of); d.Cluster == "" && !d.EveryPlace && reader != of && most > 0 && minClusters(spec, reader) > most {
			return fmt.Errorf("component %s needs %d clusters, and %s, which it reads or depends on in its own cluster, may be on %d", d.Component, minClusters(spec, reader), d.DependsOn, most)
		}
	}
	return nil
}

// OnePlaceAtMost says whether component goes to one place at most by policies: they have no topology, or one that sends it to
// a single cluster.
func OnePlaceAtMost(policies []v1beta1.AppPolicy, component string) bool {
	topologies := 0
	for _, p := range policies {
		if p.Type != v1alpha1.TopologyPolicyType {
			continue
		}
		spec := &v1alpha1.TopologyPolicySpec{}
		if p.Properties == nil || utils.StrictUnmarshal(p.Properties.Raw, spec) != nil {
			continue
		}
		lead := cmp.Or(entryOf(spec, component).With, component)
		if topologies++; topologies > 1 || maxClusters(spec, lead) != 1 && len(spec.Clusters) != 1 {
			return false
		}
	}
	return true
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

// Staying says which of placements are held on a cluster that no longer suits them. It is empty where none is.
func Staying(placements []common.ComponentPlacement) string {
	var out []string
	for _, p := range placements {
		if len(p.Staying) > 0 {
			out = append(out, fmt.Sprintf("%s stays on %s, without the labels it asks for", p.Component, strings.Join(p.Staying, ", ")))
		}
	}
	return strings.Join(out, "; ")
}
