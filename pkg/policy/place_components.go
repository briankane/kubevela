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
	"maps"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/utils"
)

// Step is what a deploy step has to place.
type Step struct {
	Policies   []v1beta1.AppPolicy
	Components []common.ApplicationComponent
	// Dependencies are the Application's. One that names no cluster holds its component to the clusters of the other.
	Dependencies []common.ComponentDependency
	// Needs are the planes that each component needs of a cluster.
	Needs map[string][]planeneeds.Need
}

// Placed is where a step's components go.
type Placed struct {
	// At are the placements of each component, by its name.
	At map[string][]v1alpha1.PlacementDecision
	// Topologies are the names of the step's topologies.
	Topologies []string
	// Recorded is where components go that a topology says something about.
	Recorded []common.ComponentPlacement
}

// All are the placements of any component, each once.
func (p *Placed) All() []v1alpha1.PlacementDecision {
	var out []v1alpha1.PlacementDecision
	for _, name := range slices.Sorted(maps.Keys(p.At)) {
		out = union(out, p.At[name])
	}
	return out
}

// PlaceComponents decides which of the placements that a step's topologies come to each of its components has.
func PlaceComponents(ctx context.Context, cli client.Client, appNs string, allowCrossNamespace bool, step Step) (*Placed, error) {
	p := &placer{ctx: ctx, cli: cli, step: step, done: map[placing][]v1alpha1.PlacementDecision{}, busy: map[placing]bool{}}
	for _, policy := range step.Policies {
		if policy.Type != v1alpha1.TopologyPolicyType {
			continue
		}
		at, err := GetPlacementsFromTopologyPolicies(ctx, cli, appNs, []v1beta1.AppPolicy{policy}, allowCrossNamespace)
		if err != nil {
			return nil, err
		}
		t := &topology{name: policy.Name, at: at}
		if err := utils.StrictUnmarshal(policy.Properties.Raw, &t.spec); err != nil {
			return nil, fmt.Errorf("failed to parse topology policy %s: %w", policy.Name, err)
		}
		if err := CheckClusterCounts(&t.spec); err != nil {
			return nil, fmt.Errorf("topology policy %s: %w", policy.Name, err)
		}
		if strings.HasPrefix(policy.Name, "inline-") && (t.spec.MinClusters != nil || len(t.spec.Components) > 0) {
			return nil, fmt.Errorf("a topology written into a step can't have minClusters or components: put it in the Application's policies, and name it in the step")
		}
		p.topologies = append(p.topologies, t)
	}
	if len(p.topologies) == 0 {
		p.topologies = []*topology{{at: []v1alpha1.PlacementDecision{{Cluster: multicluster.ClusterLocalName}}}}
	}
	if err := p.readClusters(); err != nil {
		return nil, err
	}

	out := &Placed{At: map[string][]v1alpha1.PlacementDecision{}}
	for _, t := range p.topologies {
		if t.name != "" {
			out.Topologies = append(out.Topologies, t.name)
		}
	}
	for _, c := range step.Components {
		at, err := p.everywhere(c.Name)
		if err != nil {
			return nil, err
		}
		out.At[c.Name] = at
	}
	for _, t := range p.topologies {
		for _, c := range step.Components {
			entry := entryOf(&t.spec, c.Name)
			least := minClusters(&t.spec, t.leader(c.Name))
			if least == 0 && len(entry.ClusterLabelSelector) == 0 && entry.With == "" {
				continue
			}
			at, err := p.place(t, c.Name)
			if err != nil {
				return nil, err
			}
			out.Recorded = append(out.Recorded, common.ComponentPlacement{Component: c.Name, Topology: t.name, Clusters: clustersOf(at), MinClusters: least})
		}
	}
	return out, nil
}

type topology struct {
	name string
	spec v1alpha1.TopologyPolicySpec
	at   []v1alpha1.PlacementDecision
}

// leader is whose clusters component shares, which is itself where it goes with no other.
func (t *topology) leader(component string) string {
	if with := entryOf(&t.spec, component).With; with != "" {
		return with
	}
	return component
}

// named says whether the topology leaves no choice of clusters, so that component not suiting one is an error.
func (t *topology) named(component string) bool {
	if len(entryOf(&t.spec, component).ClusterLabelSelector) > 0 {
		return false
	}
	return t.spec.Clusters != nil || t.spec.Targets != nil || (t.spec.Environment == "" && GetClusterLabelSelectorInTopology(&t.spec) == nil)
}

type placer struct {
	ctx        context.Context //nolint:containedctx // for one call
	cli        client.Client
	step       Step
	topologies []*topology
	labels     map[string]labels.Set
	planes     planeneeds.Clusters
	done       map[placing][]v1alpha1.PlacementDecision
	busy       map[placing]bool
}

type placing struct {
	topology *topology
	leader   string
}

// readClusters reads the labels and planes of clusters where a component asks for any, as KubeVela, which whoever deploys may
// not be allowed to.
func (p *placer) readClusters() error {
	for _, needs := range p.step.Needs {
		if len(needs) > 0 && p.planes == nil {
			var err error
			if p.planes, err = planeneeds.Load(p.ctx, p.cli); err != nil {
				return err
			}
		}
	}
	for _, t := range p.topologies {
		if !slices.ContainsFunc(t.spec.Components, func(c v1alpha1.ComponentClusters) bool { return len(c.ClusterLabelSelector) > 0 }) {
			continue
		}
		hub := multicluster.ContextWithClusterName(request.WithUser(p.ctx, nil), multicluster.ClusterLocalName)
		list, err := multicluster.NewClusterClient(p.cli).List(hub)
		if err != nil {
			return fmt.Errorf("failed to read the labels of clusters: %w", err)
		}
		p.labels = map[string]labels.Set{}
		for _, c := range list.Items {
			p.labels[c.Name] = c.Labels
		}
		return nil
	}
	return nil
}

func (p *placer) has(component string) bool {
	return slices.ContainsFunc(p.step.Components, func(c common.ApplicationComponent) bool { return c.Name == component })
}

// everywhere are the placements of component by all topologies.
func (p *placer) everywhere(component string) ([]v1alpha1.PlacementDecision, error) {
	var out []v1alpha1.PlacementDecision
	for _, t := range p.topologies {
		at, err := p.place(t, component)
		if err != nil {
			return nil, err
		}
		out = union(out, at)
	}
	needs := p.step.Needs[component]
	if len(out) == 0 && len(needs) > 0 && !slices.ContainsFunc(p.topologies, func(t *topology) bool { return t.spec.AllowEmpty }) {
		return nil, fmt.Errorf("%s, which no cluster the topology picks for component %s has", planeneeds.Says(needs), component)
	}
	return out, nil
}

// place are the placements of component by t.
func (p *placer) place(t *topology, component string) ([]v1alpha1.PlacementDecision, error) {
	lead := t.leader(component)
	key := placing{t, lead}
	if at, ok := p.done[key]; ok {
		return at, nil
	}
	if p.busy[key] {
		return nil, fmt.Errorf("component %s goes only where it goes itself, by what it reads, depends on and is with", lead)
	}
	p.busy[key] = true
	defer delete(p.busy, key)

	at := t.at
	if want := labels.Set(entryOf(&t.spec, lead).ClusterLabelSelector); len(want) > 0 {
		at = keep(at, func(d v1alpha1.PlacementDecision) bool { return want.AsSelector().Matches(p.labels[d.Cluster]) })
		if len(at) == 0 && !t.spec.AllowEmpty {
			return nil, fmt.Errorf("component %s: no cluster of topology %s has the labels %s", lead, t.name, want)
		}
	}

	var together []string
	for _, c := range p.step.Components {
		if t.leader(c.Name) == lead {
			together = append(together, c.Name)
		}
	}
	for _, name := range together {
		needs := p.step.Needs[name]
		for _, d := range at {
			if missing := p.planes.Missing(d.Cluster, needs); len(missing) > 0 && t.named(lead) {
				return nil, fmt.Errorf("%s, which cluster %s doesn't have", planeneeds.Says(missing), d.Cluster)
			}
		}
		at = keep(at, func(d v1alpha1.PlacementDecision) bool { return len(p.planes.Missing(d.Cluster, needs)) == 0 })
	}
	for _, name := range together {
		for _, d := range p.beside(name) {
			of := d.DependsOn
			if slices.Contains(together, of) || !p.has(of) {
				continue
			}
			there, err := p.everywhere(of)
			if err != nil {
				return nil, err
			}
			some := len(at) > 0 && len(there) > 0
			at = keep(at, func(a v1alpha1.PlacementDecision) bool {
				return slices.ContainsFunc(there, func(b v1alpha1.PlacementDecision) bool {
					return a.Cluster == b.Cluster && (d.Namespace != "" || a.Namespace == b.Namespace)
				})
			})
			if some && len(at) == 0 && len(p.topologies) == 1 {
				return nil, fmt.Errorf("component %s goes only where %s is, and none of those clusters suits it", name, of)
			}
		}
	}
	p.done[key] = at
	return at, nil
}

// beside are what component reads or depends on in its own cluster.
func (p *placer) beside(component string) []common.ComponentDependency {
	var out []common.ComponentDependency
	for _, c := range p.step.Components {
		if c.Name == component {
			for _, of := range c.DependsOn {
				out = append(out, common.ComponentDependency{DependsOn: of})
			}
		}
	}
	for _, d := range p.step.Dependencies {
		if d.Component == component && d.Cluster == "" {
			out = append(out, d)
		}
	}
	return out
}

func keep(at []v1alpha1.PlacementDecision, which func(v1alpha1.PlacementDecision) bool) []v1alpha1.PlacementDecision {
	return slices.DeleteFunc(slices.Clone(at), func(d v1alpha1.PlacementDecision) bool { return !which(d) })
}

func union(a, b []v1alpha1.PlacementDecision) []v1alpha1.PlacementDecision {
	for _, d := range b {
		if !slices.Contains(a, d) {
			a = append(a, d)
		}
	}
	return a
}
