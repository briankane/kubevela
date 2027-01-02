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
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"maps"
	"slices"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/utils"
)

// Before is where components went until now.
type Before interface {
	// Was are where topologies last had components go.
	Was() []common.ComponentPlacement
	// Runs are the clusters that component has something on.
	Runs(component string) []string
	// MayLeave says whether somebody allowed component to leave cluster, whatever holds it there.
	MayLeave(component, cluster string) bool
}

// Step is what a deploy step has to place.
type Step struct {
	// App is the Application's name.
	App        string
	Policies   []v1beta1.AppPolicy
	Components []common.ApplicationComponent
	// Dependencies are the Application's. One that names no cluster holds its component to the clusters of the other.
	Dependencies []common.ComponentDependency
	// Needs are the planes that each component needs of a cluster.
	Needs map[string][]planeneeds.Need
	// Before may be nil, for what was never placed.
	Before Before
	// Follows has the Application placed again when its topologies come to other clusters, which takes a record of them.
	Follows bool
	// MoveOff are the clusters that components don't go to in this step, whatever their topologies say.
	MoveOff []MoveOff
}

// MoveOff has Component leave Cluster, or not go there.
type MoveOff struct {
	Component string `json:"component"`
	Cluster   string `json:"cluster"`
	// WithData has it leave even where there is data beside it, or where nobody can tell.
	WithData bool `json:"withData,omitempty"`
}

// Placed is where a step's components go.
type Placed struct {
	// At are the placements of each component, by its name.
	At map[string][]v1alpha1.PlacementDecision
	// By are those of each of the step's topologies, by its name, for what goes by one of them alone.
	By map[string]map[string][]v1alpha1.PlacementDecision
	// Topologies are the names of the step's topologies.
	Topologies []string
	// Came is where those of the Application's topologies come to that find clusters by themselves, where it follows them.
	Came []common.TopologyPlaces
	// Recorded is where components go that a topology says something about, or that don't go everywhere.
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

// PlaceComponents decides which of the placements that a step's topologies come to each of its components has. With an error
// after it has found them, it still returns what Came.
func PlaceComponents(ctx context.Context, cli client.Client, appNs string, allowCrossNamespace bool, step Step) (*Placed, error) {
	p := &placer{ctx: ctx, hub: multicluster.ContextWithClusterName(request.WithUser(ctx, nil), multicluster.ClusterLocalName),
		cli: cli, appNs: appNs, step: step, done: map[placing]*choice{}, busy: map[placing]bool{}}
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
		if strings.HasPrefix(policy.Name, inlinePrefix) && choosesByComponent(&t.spec) {
			return nil, fmt.Errorf("a topology written into a step can't have minClusters, maxClusters or components: put it in the Application's policies, and name it in the step")
		}
		p.topologies = append(p.topologies, t)
	}
	if len(p.topologies) == 0 {
		p.topologies = []*topology{{at: []v1alpha1.PlacementDecision{{Cluster: multicluster.ClusterLocalName}}}}
	}
	if step.Before != nil {
		p.was = step.Before.Was()
	}
	for _, m := range step.MoveOff {
		if !p.has(m.Component) {
			return nil, fmt.Errorf("moveOff: there is no component %s in this step", m.Component)
		}
		if m.Cluster == "" {
			return nil, fmt.Errorf("moveOff: component %s has to say which cluster it leaves", m.Component)
		}
	}
	for _, needs := range step.Needs {
		p.needsPlanes = p.needsPlanes || len(needs) > 0
	}

	out := &Placed{At: map[string][]v1alpha1.PlacementDecision{}, By: map[string]map[string][]v1alpha1.PlacementDecision{}}
	for _, t := range p.topologies {
		if t.name != "" {
			out.Topologies = append(out.Topologies, t.name)
		}
		if p.follows(t) {
			out.Came = append(out.Came, common.TopologyPlaces{Name: t.name, Places: placesOf(t.at)})
		}
	}
	came := &Placed{Came: out.Came}
	for _, c := range step.Components {
		at, err := p.everywhere(c.Name)
		if err != nil {
			return came, err
		}
		out.At[c.Name] = at
	}
	for _, t := range p.topologies {
		out.By[t.name] = map[string][]v1alpha1.PlacementDecision{}
		for _, c := range step.Components {
			got, err := p.place(t, c.Name)
			if err != nil {
				return came, err
			}
			out.By[t.name][c.Name] = got.at
			lead := t.leader(c.Name)
			least := minClusters(&t.spec, lead)
			if t.name == "" || !p.follows(t) && least == 0 && maxClusters(&t.spec, lead) == 0 && lead == c.Name && len(entryOf(&t.spec, lead).ClusterLabelSelector) == 0 && len(got.at) == len(t.at) {
				continue
			}
			on := clustersOf(got.at)
			r := common.ComponentPlacement{Component: c.Name, Topology: t.name, Clusters: on, MinClusters: least, Selection: t.selection(lead),
				Staying: slices.DeleteFunc(slices.Clone(got.staying), func(c string) bool { return !slices.Contains(on, c) })}
			if len(got.suitable) > len(on) {
				r.Suitable = got.suitable
			}
			if len(r.Staying) == 0 {
				r.Staying = nil
			}
			r.Leaving = p.movedFrom(t, c.Name, on)
			out.Recorded = append(out.Recorded, r)
		}
	}
	return out, nil
}

// inlinePrefix is what the names of the topologies begin with that are written into a step.
const inlinePrefix = "inline-"

type topology struct {
	name string
	spec v1alpha1.TopologyPolicySpec
	at   []v1alpha1.PlacementDecision
}

// Finds says whether spec finds its clusters by itself, so that they can change under an Application.
func Finds(spec *v1alpha1.TopologyPolicySpec) bool {
	return spec.Clusters == nil && (spec.Environment != "" || spec.Targets != nil || GetClusterLabelSelectorInTopology(spec) != nil)
}

func (p *placer) follows(t *topology) bool {
	return p.step.Follows && t.name != "" && !strings.HasPrefix(t.name, inlinePrefix) && Finds(&t.spec)
}

// placesOf are placements as TopologyPlaces has them, sorted.
func placesOf(at []v1alpha1.PlacementDecision) []string {
	out := make([]string, 0, len(at))
	for _, d := range at {
		place := d.Cluster
		if d.Namespace != "" {
			place += "/" + d.Namespace
		}
		out = append(out, place)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// ComesTo is where the topology policy t comes to now for an Application in appNs, as TopologyPlaces has it.
func ComesTo(ctx context.Context, cli client.Client, appNs string, t v1beta1.AppPolicy) ([]string, error) {
	at, err := GetPlacementsFromTopologyPolicies(ctx, cli, appNs, []v1beta1.AppPolicy{t}, true)
	return placesOf(at), err
}

// leader is whose clusters component shares, which is itself where it goes with no other.
func (t *topology) leader(component string) string {
	return cmp.Or(entryOf(&t.spec, component).With, component)
}

// named says whether the topology leaves no choice of clusters, so that component not suiting one is an error.
func (t *topology) named(component string) bool {
	if len(entryOf(&t.spec, component).ClusterLabelSelector) > 0 || maxClusters(&t.spec, component) > 0 {
		return false
	}
	return t.spec.Clusters != nil || t.spec.Targets != nil || (t.spec.Environment == "" && GetClusterLabelSelectorInTopology(&t.spec) == nil)
}

// selection is a hash of what t asks of the clusters for component.
func (t *topology) selection(component string) string {
	raw, _ := json.Marshal([]any{t.spec.Environment, t.spec.Targets, GetClusterLabelSelectorInTopology(&t.spec), entryOf(&t.spec, component).ClusterLabelSelector})
	h := fnv.New64a()
	_, _ = h.Write(raw)
	return fmt.Sprintf("%x", h.Sum64())
}

// namespaces are those a component can be in by t.
func (t *topology) namespaces(appNs string) []string {
	var out []string
	for _, all := range PlacementNamespaces(t.at, appNs) {
		out = append(out, all...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

type placer struct {
	ctx         context.Context //nolint:containedctx // for one call
	hub         context.Context //nolint:containedctx // ctx as KubeVela itself
	cli         client.Client
	appNs       string
	step        Step
	topologies  []*topology
	was         []common.ComponentPlacement
	needsPlanes bool
	done        map[placing]*choice
	busy        map[placing]bool

	labels map[string]labels.Set
	spokes planeneeds.Clusters
	load   map[string]map[string]bool
}

type placing struct {
	topology *topology
	leader   string
}

// choice is where a component goes by one topology, with the clusters that suit it and those it stays on although they don't.
type choice struct {
	at                []v1alpha1.PlacementDecision
	suitable, staying []string
}

// known reads the clusters there are, with their labels, as KubeVela, which whoever deploys may not be allowed to.
func (p *placer) known() (map[string]labels.Set, error) {
	if p.labels != nil {
		return p.labels, nil
	}
	list, err := multicluster.NewClusterClient(p.cli).List(p.hub)
	if err != nil {
		return nil, fmt.Errorf("failed to read the labels of clusters: %w", err)
	}
	p.labels = map[string]labels.Set{}
	for _, c := range list.Items {
		p.labels[c.Name] = c.Labels
	}
	return p.labels, nil
}

// members reads the SpokeClusters, by the cluster's name.
func (p *placer) members() (planeneeds.Clusters, error) {
	if p.spokes != nil {
		return p.spokes, nil
	}
	var err error
	if p.spokes, err = planeneeds.Load(p.ctx, p.cli); meta.IsNoMatchError(err) && !p.needsPlanes {
		p.spokes, err = planeneeds.Clusters{}, nil
	}
	return p.spokes, err
}

func (p *placer) has(component string) bool {
	return slices.ContainsFunc(p.step.Components, func(c common.ApplicationComponent) bool { return c.Name == component })
}

// recorded is where t last had component go, if it did.
func (p *placer) recorded(t *topology, component string) *common.ComponentPlacement {
	i := slices.IndexFunc(p.was, func(w common.ComponentPlacement) bool { return w.Topology == t.name && w.Component == component })
	if i < 0 {
		return nil
	}
	return &p.was[i]
}

// mayLeave says whether component, and with it those that share its clusters by t, may leave cluster with data beside it.
func (p *placer) mayLeave(t *topology, component, cluster string) bool {
	return p.step.Before != nil && p.step.Before.MayLeave(component, cluster) ||
		slices.ContainsFunc(p.step.MoveOff, func(m MoveOff) bool {
			return m.WithData && m.Cluster == cluster && t.leader(m.Component) == t.leader(component)
		})
}

// movesOff are the clusters that component is to leave by t, with those that share its clusters.
func (p *placer) movesOff(t *topology, component string) []string {
	var out []string
	for _, m := range p.step.MoveOff {
		if t.leader(m.Component) == t.leader(component) && !slices.Contains(out, m.Cluster) {
			out = append(out, m.Cluster)
		}
	}
	return out
}

// movedFrom are those that component still has something on, of the clusters it is to leave.
func (p *placer) movedFrom(t *topology, component string, on []string) []string {
	if p.step.Before == nil {
		return nil
	}
	runs := p.step.Before.Runs(component)
	var out []string
	for _, c := range p.movesOff(t, component) {
		if slices.Contains(runs, c) && !slices.Contains(on, c) {
			out = append(out, c)
		}
	}
	return out
}

// everywhere are the placements of component by all topologies.
func (p *placer) everywhere(component string) ([]v1alpha1.PlacementDecision, error) {
	var out []v1alpha1.PlacementDecision
	for _, t := range p.topologies {
		got, err := p.place(t, component)
		if err != nil {
			return nil, err
		}
		out = union(out, got.at)
	}
	needs := p.step.Needs[component]
	if len(out) == 0 && len(needs) > 0 && !slices.ContainsFunc(p.topologies, func(t *topology) bool { return t.spec.AllowEmpty }) {
		return nil, fmt.Errorf("%s, which no cluster the topology picks for component %s has", planeneeds.Says(needs), component)
	}
	return out, nil
}

// place is where component goes by t, with those that share its clusters.
func (p *placer) place(t *topology, component string) (*choice, error) {
	lead := t.leader(component)
	key := placing{t, lead}
	if got := p.done[key]; got != nil {
		return got, nil
	}
	if p.busy[key] {
		return nil, fmt.Errorf("component %s goes only where it goes itself, by what it reads, depends on and is with", lead)
	}
	p.busy[key] = true
	defer delete(p.busy, key)

	got, err := p.suits(t, lead)
	if err != nil {
		return nil, err
	}
	var together []string
	for _, c := range p.step.Components {
		if t.leader(c.Name) == lead {
			together = append(together, c.Name)
		}
	}
	for _, name := range together {
		if err := p.withPlanes(t, got, lead, name); err != nil {
			return nil, err
		}
	}
	if err := p.leaves(t, got, lead); err != nil {
		return nil, err
	}
	if err := p.moveOff(t, got, lead, together); err != nil {
		return nil, err
	}
	for _, name := range together {
		if err := p.withRead(got, name, together); err != nil {
			return nil, err
		}
	}
	if err := p.choose(t, got, lead, together); err != nil {
		return nil, err
	}
	p.done[key] = got
	return got, nil
}

// suits are the placements of t whose cluster has the labels that component asks for, or had them when it went there.
func (p *placer) suits(t *topology, component string) (*choice, error) {
	got := &choice{at: t.at}
	want := labels.Set(entryOf(&t.spec, component).ClusterLabelSelector)
	if len(want) == 0 {
		return got, nil
	}
	known, err := p.known()
	if err != nil {
		return nil, err
	}
	was := p.recorded(t, component)
	for _, c := range clustersOf(t.at) {
		if want.AsSelector().Matches(known[c]) || was == nil || was.Selection != t.selection(component) || !slices.Contains(was.Clusters, c) || p.mayLeave(t, component, c) {
			continue
		}
		got.staying = append(got.staying, c)
	}
	got.at = keep(t.at, func(d v1alpha1.PlacementDecision) bool {
		return want.AsSelector().Matches(known[d.Cluster]) || slices.Contains(got.staying, d.Cluster)
	})
	if len(got.at) == 0 && !t.spec.AllowEmpty {
		return nil, fmt.Errorf("component %s: no cluster of topology %s has the labels %s", component, t.name, want)
	}
	return got, nil
}

// withPlanes leaves got the clusters that have what component needs, which goes where lead does.
func (p *placer) withPlanes(t *topology, got *choice, lead, component string) error {
	needs := p.step.Needs[component]
	if len(needs) == 0 {
		return nil
	}
	clusters, err := p.members()
	if err != nil {
		return err
	}
	if t.named(lead) {
		for _, d := range got.at {
			if missing := clusters.Missing(d.Cluster, needs); len(missing) > 0 {
				return fmt.Errorf("%s, which cluster %s doesn't have", planeneeds.Says(missing), d.Cluster)
			}
		}
	}
	got.at = keep(got.at, func(d v1alpha1.PlacementDecision) bool { return len(clusters.Missing(d.Cluster, needs)) == 0 })
	return nil
}

// leaves refuses to have component leave a cluster that no longer suits it while there is data beside it. What the data
// belongs to can't be told, so any in the namespace counts. A changed topology, and a cluster that is on its way out, are meant.
func (p *placer) leaves(t *topology, got *choice, component string) error {
	was := p.recorded(t, component)
	if was == nil || was.Selection != t.selection(component) {
		return nil
	}
	on := clustersOf(got.at)
	for _, c := range was.Clusters {
		if slices.Contains(on, c) || p.mayLeave(t, component, c) {
			continue
		}
		data, err := p.data(t, c)
		if err != nil {
			return err
		}
		if data != nil {
			return fmt.Errorf("component %s is on cluster %s, which no longer suits it, and moving it could lose data: %s. Annotate the Application with %s: \"%s/%s\" to move it all the same",
				component, c, data.What(), oam.AnnotationMoveOff, component, c)
		}
	}
	return nil
}

// data is what a component may have beside it on cluster by t, or nil for nothing. A cluster that is on its way out, or gone, has
// nothing that staying would keep.
func (p *placer) data(t *topology, cluster string) (*clusterdata.Data, error) {
	known, err := p.known()
	if err != nil {
		return nil, err
	}
	if _, there := known[cluster]; !there && cluster != multicluster.ClusterLocalName {
		return nil, nil
	}
	members, err := p.members()
	if err != nil {
		return nil, err
	}
	if sc := members[cluster]; sc != nil && clusterpool.Leaving(sc) {
		return nil, nil
	}
	return clusterdata.On(p.hub, p.cli, cluster, t.namespaces(p.appNs)...), nil
}

// moveOff leaves got none of the clusters that the step has lead, or any of those together with it, leave. It refuses while there
// is data beside one that is there.
func (p *placer) moveOff(t *topology, got *choice, lead string, together []string) error {
	var left []string
	for _, c := range p.movesOff(t, lead) {
		if !slices.Contains(clustersOf(got.at), c) {
			continue
		}
		left = append(left, c)
		there := slices.ContainsFunc(together, func(name string) bool {
			was := p.recorded(t, name)
			return was != nil && slices.Contains(was.Clusters, c) || p.step.Before != nil && slices.Contains(p.step.Before.Runs(name), c)
		})
		if !there || p.mayLeave(t, lead, c) {
			continue
		}
		data, err := p.data(t, c)
		if err != nil {
			return err
		}
		if data != nil {
			return fmt.Errorf("moving component %s off cluster %s could lose data: %s. Set withData in its moveOff to move it all the same", lead, c, data.What())
		}
	}
	if len(left) == 0 {
		return nil
	}
	got.at = keep(got.at, func(d v1alpha1.PlacementDecision) bool { return !slices.Contains(left, d.Cluster) })
	if len(got.at) == 0 && !t.spec.AllowEmpty {
		return fmt.Errorf("component %s has no cluster of topology %s to go to once it is off %s", lead, cmp.Or(t.name, "(none)"), strings.Join(left, ", "))
	}
	return nil
}

// withRead leaves got the placements that have what component reads or depends on in its own cluster.
func (p *placer) withRead(got *choice, component string, together []string) error {
	for _, d := range p.beside(component) {
		if slices.Contains(together, d.DependsOn) || !p.has(d.DependsOn) {
			continue
		}
		there, err := p.everywhere(d.DependsOn)
		if err != nil {
			return err
		}
		some := len(got.at) > 0 && len(there) > 0
		got.at = keep(got.at, func(a v1alpha1.PlacementDecision) bool {
			return slices.ContainsFunc(there, func(b v1alpha1.PlacementDecision) bool {
				return a.Cluster == b.Cluster && (d.Namespace != "" || a.Namespace == b.Namespace)
			})
		})
		if some && len(got.at) == 0 && len(p.topologies) == 1 {
			return fmt.Errorf("component %s goes only where %s is, and none of those clusters suits it", component, d.DependsOn)
		}
	}
	return nil
}

// choose leaves got no more clusters than component may be on: those it is on, then those that are ready, then those with the
// fewest components, then by name. One that it is on and that has not answered for too long comes after any that is known to be up.
func (p *placer) choose(t *topology, got *choice, component string, together []string) error {
	got.suitable = clustersOf(got.at)
	most := maxClusters(&t.spec, component)
	if most == 0 || len(got.suitable) <= most {
		return nil
	}
	was := p.recorded(t, component)
	if was == nil && !p.has(component) {
		return fmt.Errorf("component %s goes where %s does, which has no cluster yet: deploy %s first, or in the same step", together[0], component, component)
	}
	var on []string
	switch {
	case was != nil:
		on = was.Clusters
	case p.step.Before != nil:
		on = p.step.Before.Runs(component)
	}
	members, err := p.members()
	if err != nil {
		return err
	}
	load, err := p.components(together)
	if err != nil {
		return err
	}
	givenUp := map[string]bool{}
	if was != nil {
		for _, c := range on {
			if at, may := givenUpAt(&t.spec, was, c, members); may && !time.Now().Before(at) {
				givenUp[c] = true
			}
		}
	}
	rank := func(c string) int {
		switch {
		case slices.Contains(on, c) && !givenUp[c]:
			return 0
		case takes(c, members) || len(givenUp) == 0 && members[c] == nil:
			return 1
		case givenUp[c]:
			return 2
		}
		return 3
	}
	order := slices.Clone(got.suitable)
	slices.SortStableFunc(order, func(a, b string) int {
		return cmp.Or(
			rank(a)-rank(b),
			load[a]-load[b])
	})
	chosen := order[:most]
	got.at = keep(got.at, func(d v1alpha1.PlacementDecision) bool { return slices.Contains(chosen, d.Cluster) })
	return nil
}

// components is how many components each cluster has, of all Applications, but for those of this one in except.
func (p *placer) components(except []string) (map[string]int, error) {
	if p.load == nil {
		var apps v1beta1.ApplicationList
		if err := p.cli.List(p.hub, &apps); err != nil {
			return nil, fmt.Errorf("failed to count the components of clusters: %w", err)
		}
		p.load = map[string]map[string]bool{}
		for i := range apps.Items {
			app := &apps.Items[i]
			own := app.Namespace == p.appNs && app.Name == p.step.App
			for _, s := range app.Status.Services {
				if !own || !p.has(s.Name) {
					p.counts(cmp.Or(s.Cluster, multicluster.ClusterLocalName), app.Namespace+"/"+app.Name+"/"+s.Name)
				}
			}
			for _, w := range app.Status.Placements {
				for _, c := range w.Clusters {
					if !own {
						p.counts(c, app.Namespace+"/"+app.Name+"/"+w.Component)
					}
				}
			}
		}
	}
	out := map[string]int{}
	for c, all := range p.load {
		out[c] = len(all)
	}
	// This Application's own by what is decided of them, and by what was where nothing is yet.
	for _, c := range p.step.Components {
		if slices.Contains(except, c.Name) {
			continue
		}
		on := map[string]bool{}
		for _, t := range p.topologies {
			if got := p.done[placing{t, t.leader(c.Name)}]; got != nil {
				for _, d := range got.at {
					on[d.Cluster] = true
				}
			} else if was := p.recorded(t, c.Name); was != nil {
				for _, d := range was.Clusters {
					on[d] = true
				}
			}
		}
		for cluster := range on {
			out[cluster]++
		}
	}
	return out, nil
}

func (p *placer) counts(cluster, component string) {
	if p.load[cluster] == nil {
		p.load[cluster] = map[string]bool{}
	}
	p.load[cluster][component] = true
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
		if d.Component == component && d.Cluster == "" && !d.EveryPlace {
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
