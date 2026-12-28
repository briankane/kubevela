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

package multicluster

import (
	"context"
	"fmt"
	"slices"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// PlaceVars is what #PlaceComponents places.
type PlaceVars struct {
	Policies       []string            `json:"policies"`
	InlinePolicies []v1beta1.AppPolicy `json:"inlinePolicies,omitempty"`
	Components     []string            `json:"components,omitempty"`
	MoveOff        []pkgpolicy.MoveOff `json:"moveOff,omitempty"`
}

// PlacedComponents is where components go, in the Application's order.
type PlacedComponents struct {
	Components []PlacedComponent `json:"components"`
}

// PlacedComponent is where one goes.
type PlacedComponent struct {
	Name       string                       `json:"name"`
	Placements []v1alpha1.PlacementDecision `json:"placements"`
}

func inApplication(p oamprovidertypes.RuntimeParams, do string) error {
	if p.Appfile == nil || p.Placements == nil {
		return fmt.Errorf("vela/multicluster.%s works only in the workflow of an Application", do)
	}
	return nil
}

// PlaceComponents decides where components go, as a deploy step does, and records it. It applies nothing.
func PlaceComponents(ctx context.Context, params *oamprovidertypes.Params[PlaceVars]) (*oamprovidertypes.Returns[PlacedComponents], error) {
	if err := inApplication(params.RuntimeParams, "#PlaceComponents"); err != nil {
		return nil, err
	}
	v := params.Params
	executor := &deployWorkflowStepExecutor{cli: params.KubeClient, af: params.Appfile, renderer: params.WorkloadRender, placements: params.Placements,
		parameter: DeployParameter{Policies: v.Policies, InlinePolicies: v.InlinePolicies, MoveOff: v.MoveOff}}
	_, components, placed, err := executor.place(ctx, v.Components)
	if err != nil {
		return nil, err
	}
	out := PlacedComponents{Components: []PlacedComponent{}}
	for _, c := range components {
		out.Components = append(out.Components, PlacedComponent{Name: c.Name, Placements: slices.Concat([]v1alpha1.PlacementDecision{}, placed.At[c.Name])})
	}
	return &oamprovidertypes.Returns[PlacedComponents]{Returns: out}, nil
}

// ComponentVars picks a component, or all of them where it is empty.
type ComponentVars struct {
	Component string `json:"component,omitempty"`
}

// ComponentsPlaced is where components are, in the Application's order.
type ComponentsPlaced struct {
	Components []ComponentPlaced `json:"components"`
}

// ComponentPlaced is where one is.
type ComponentPlaced struct {
	Name string `json:"name"`
	// On are the clusters that have something of it.
	On         []string        `json:"on"`
	Topologies []TopologyPlace `json:"topologies"`
}

// TopologyPlace is where a topology last had the component go.
type TopologyPlace struct {
	Name        string   `json:"name"`
	Clusters    []string `json:"clusters"`
	MinClusters int      `json:"minClusters"`
	Suitable    []string `json:"suitable"`
	Staying     []string `json:"staying"`
	Leaving     []string `json:"leaving"`
	WithoutData []string `json:"withoutData"`
}

// ComponentPlacements reads where components are, and where they were last placed.
func ComponentPlacements(_ context.Context, params *oamprovidertypes.Params[ComponentVars]) (*oamprovidertypes.Returns[ComponentsPlaced], error) {
	if err := inApplication(params.RuntimeParams, "#ComponentPlacements"); err != nil {
		return nil, err
	}
	some := func(c []string) []string { return append([]string{}, c...) }
	out, was := ComponentsPlaced{Components: []ComponentPlaced{}}, params.Placements.Was()
	for _, c := range params.Appfile.Components {
		if params.Params.Component != "" && c.Name != params.Params.Component {
			continue
		}
		on := some(params.Placements.Runs(c.Name))
		slices.Sort(on)
		p := ComponentPlaced{Name: c.Name, On: on, Topologies: []TopologyPlace{}}
		for _, w := range was {
			if w.Component != c.Name {
				continue
			}
			t := TopologyPlace{Name: w.Topology, Clusters: some(w.Clusters), MinClusters: w.MinClusters, Suitable: some(w.Suitable), Staying: some(w.Staying),
				Leaving: some(w.Leaving), WithoutData: some(w.WithoutData)}
			if len(t.Suitable) == 0 {
				t.Suitable = t.Clusters
			}
			p.Topologies = append(p.Topologies, t)
		}
		out.Components = append(out.Components, p)
	}
	if params.Params.Component != "" && len(out.Components) == 0 {
		return nil, fmt.Errorf("vela/multicluster.#ComponentPlacements: the Application has no component %s", params.Params.Component)
	}
	return &oamprovidertypes.Returns[ComponentsPlaced]{Returns: out}, nil
}
