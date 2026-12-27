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

package fleet

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const (
	// PlanesPath, RequiresPath and SharedPath are what properties read the planes before them, the clusters that the blueprint
	// requires, and shared infrastructure by.
	PlanesPath   = "context.planes."
	RequiresPath = "context.requires."
	SharedPath   = "context.shared."
)

// PlaneFlowEnd is a plane of a cluster.
type PlaneFlowEnd struct {
	Of    string `json:"of"`
	Plane string `json:"plane"`
}

// PlaneFlowItem is an output of one plane that another reads. Value is left out until it is known.
type PlaneFlowItem struct {
	Read     string `json:"read"`
	Property string `json:"property"`
	Value    string `json:"value,omitempty"`
}

// PlaneFlow is what one plane reads of another, in its own cluster or one that it requires.
type PlaneFlow struct {
	From  PlaneFlowEnd    `json:"from"`
	To    PlaneFlowEnd    `json:"to"`
	Items []PlaneFlowItem `json:"items"`
}

// Near is whether o is sc, something it uses, or something that uses it.
func Near(sc, o *v1beta1.SpokeCluster) bool {
	return o.UID == sc.UID || o.Namespace == sc.Namespace && (Uses(o, sc) || Uses(sc, o))
}

// requiresCluster is whether sc was matched with the cluster name, by the revision it is on or the one it is to go to.
func requiresCluster(sc *v1beta1.SpokeCluster, name string) bool {
	return slices.ContainsFunc(sc.Status.Requirements, func(r v1beta1.SpokeClusterRequirement) bool {
		return slices.ContainsFunc(r.Clusters, func(c v1beta1.SpokeRequiredCluster) bool { return c.Name == name })
	})
}

// Uses is whether sc has something of o, a cluster that it requires or shared infrastructure.
func Uses(sc, o *v1beta1.SpokeCluster) bool {
	if !clusterrequires.IsShared(o) {
		return requiresCluster(sc, o.Name)
	}
	for _, ref := range sc.Spec.Shared {
		if ref.Name == o.Name {
			return true
		}
	}
	return slices.ContainsFunc(sc.Status.Shared, func(u v1beta1.SharedInfrastructureUse) bool { return u.Infrastructure == o.Name })
}

// PlaneReading is what a plane is given: Given is the values of its parameters that are set, InPlace those that can be changed on
// a cluster that it made, and Reads every expression in it and in them.
type PlaneReading struct {
	Name    string
	Given   map[string]any
	InPlace []string
	Reads   []Read
}

// readings is every plane that sc has, or is to have by the revision it is on, with what each reads. A cluster's planes are given
// some by the blueprint and some by the cluster.
func (f *Fleet) readings(sc *v1beta1.SpokeCluster) []PlaneReading {
	if si := f.Shared[client.ObjectKeyFromObject(sc)]; clusterrequires.IsShared(sc) && si != nil {
		return []PlaneReading{{Name: v1beta1.SharedInfrastructurePlane, Reads: ReadsOf(si.Spec.Plane.Components)}}
	}
	rev := f.RevisionOf(sc)
	if rev == nil {
		return nil
	}
	return f.ReadingsOf(rev, sc.Spec.Properties, func(v1beta1.ClusterPlaneSpec) bool { return true })
}

// ReadingsOf is the planes of rev that want has, with what each reads where a cluster sets properties.
func (f *Fleet) ReadingsOf(rev *v1beta1.ClusterBlueprintRevision, properties *runtime.RawExtension, want func(v1beta1.ClusterPlaneSpec) bool) []PlaneReading {
	var set map[string]any
	if properties != nil {
		set, _ = decoded(properties.Raw).(map[string]any)
	}
	var out []PlaneReading
	for _, p := range rev.Spec.Blueprint.Planes {
		plane := f.Planes[types.NamespacedName{Namespace: rev.Namespace, Name: p.Ref.Revision}]
		if plane == nil || !want(plane.Spec.Plane) {
			continue
		}
		given := map[string]any{}
		if p.Properties != nil {
			if of, ok := decoded(p.Properties.Raw).(map[string]any); ok {
				given = of
			}
		}
		own, _ := set[p.Name].(map[string]any)
		maps.Copy(given, own)
		at := PlaneReading{Name: p.Name, Given: given}
		if in := plane.Spec.Plane.InPlace; in != nil {
			at.InPlace = in.Parameters
		}
		at.Reads = append(ReadsOf(plane.Spec.Plane.Components), ReadsIn("parameter", given)...)
		out = append(out, at)
	}
	return out
}

// Flows is what the planes of sc read, of each other, of the clusters it requires and of shared infrastructure. The expressions
// are those that are written, and the values what the hub last read of the outputs.
func (f *Fleet) Flows(sc *v1beta1.SpokeCluster) []PlaneFlow {
	made := map[string]map[string]string{}
	for _, p := range sc.Status.Planes {
		made[p.Name] = p.Outputs
	}
	var out PlaneFlows
	for _, p := range f.readings(sc) {
		to := PlaneFlowEnd{Of: sc.Name, Plane: p.Name}
		add := func(from PlaneFlowEnd, item PlaneFlowItem) { out.Add(from, to, item) }
		for _, r := range p.Reads {
			if path, ok := strings.CutPrefix(r.Path, PlanesPath); ok {
				// An output's name has no dot in it, so what comes after a second one is not read.
				if parts := strings.Split(path, "."); len(parts) >= 2 {
					add(PlaneFlowEnd{Of: sc.Name, Plane: parts[0]}, PlaneFlowItem{Read: r.Path, Property: r.Property, Value: made[parts[0]][parts[1]]})
				}
				continue
			}
			if path, ok := strings.CutPrefix(r.Path, RequiresPath); ok {
				requiredReads(sc, On(sc), path, r.Property, add)
				continue
			}
			if path, ok := strings.CutPrefix(r.Path, SharedPath); ok {
				sharedReads(sc, path, r, add)
			}
		}
	}
	return out
}

// sharedReads adds what r, whose path after context.shared is path, reads of the shared infrastructure that sc uses.
func sharedReads(sc *v1beta1.SpokeCluster, path string, r Read, add func(PlaneFlowEnd, PlaneFlowItem)) {
	alias, output, _ := strings.Cut(path, ".")
	ref, ok := sc.Spec.Shared[alias]
	if !ok || output == "" {
		return
	}
	item := PlaneFlowItem{Read: r.Path, Property: r.Property}
	for _, u := range sc.Status.Shared {
		if u.Name == alias && u.Infrastructure == ref.Name {
			item.Value = u.Outputs[output]
		}
	}
	add(PlaneFlowEnd{Of: ref.Name, Plane: v1beta1.SharedInfrastructurePlane}, item)
}

// PlaneFlows is flows with one for each pair of planes, which has every item between them once.
type PlaneFlows []PlaneFlow

// Add puts item between from and to.
func (l *PlaneFlows) Add(from, to PlaneFlowEnd, item PlaneFlowItem) {
	i := slices.IndexFunc(*l, func(f PlaneFlow) bool { return f.From == from && f.To == to })
	if i < 0 {
		i, *l = len(*l), append(*l, PlaneFlow{From: from, To: to})
	}
	if at := &(*l)[i]; !slices.Contains(at.Items, item) {
		at.Items = append(at.Items, item)
	}
}

// WholeRead is how an output is named where a plane reads all that a requirement gave.
func WholeRead(requirement string, use v1beta1.ClusterRequirementUse, plane, output string) string {
	if use == v1beta1.RequireAll {
		requirement += "[*]"
	}
	return strings.Join([]string{requirement, "planes", plane, output}, ".")
}

// requiredReads adds what path, after context.requires, reads of each cluster that revision of sc's blueprint is matched with:
// one output, or every output recorded of them where a requirement or its planes are read whole.
func requiredReads(sc *v1beta1.SpokeCluster, revision, path, property string, add func(PlaneFlowEnd, PlaneFlowItem)) {
	parts := strings.Split(path, ".")
	i := slices.IndexFunc(sc.Status.Requirements, func(r v1beta1.SpokeClusterRequirement) bool {
		return r.Revision == revision && r.Name == parts[0]
	})
	if i < 0 || len(parts) > 1 && parts[1] != "planes" {
		return
	}
	need := sc.Status.Requirements[i]
	for _, c := range need.Clusters {
		outputs := map[string]map[string]string{}
		for _, p := range c.Planes {
			outputs[p.Name] = p.Outputs
		}
		if len(parts) > 3 {
			add(PlaneFlowEnd{Of: c.Name, Plane: parts[2]}, PlaneFlowItem{Read: path, Property: property, Value: outputs[parts[2]][parts[3]]})
			continue
		}
		for _, p := range c.Planes {
			if len(parts) == 3 && parts[2] != p.Name {
				continue
			}
			for _, output := range slices.Sorted(maps.Keys(p.Outputs)) {
				add(PlaneFlowEnd{Of: c.Name, Plane: p.Name}, PlaneFlowItem{Read: WholeRead(need.Name, need.Use, p.Name, output), Property: property, Value: p.Outputs[output]})
			}
		}
	}
}

// Read is an expression in a component's properties: the path it reads, and the property it is in, after the component's name
// and, for a trait's, its type.
type Read struct{ Path, Property, Component, Trait string }

// Within is the property as its component, or its trait, has it.
func (r Read) Within() string {
	at := strings.TrimPrefix(r.Property, r.Component+".")
	if r.Trait != "" {
		at = strings.TrimPrefix(at, r.Trait+".")
	}
	return at
}

// ReadsOf is every expression that a plane's components are set up with on a cluster.
func ReadsOf(components []common.ApplicationComponent) []Read {
	var out []Read
	add := func(component, trait string, reads []Read) {
		for _, r := range reads {
			r.Component, r.Trait = component, trait
			out = append(out, r)
		}
	}
	for _, c := range components {
		if c.Properties != nil {
			add(c.Name, "", ReadsIn(c.Name, ForCluster(c, c.Properties.Raw)))
		}
		for _, t := range c.Traits {
			if t.Properties != nil {
				add(c.Name, t.Type, ReadsIn(c.Name+"."+t.Type, decoded(t.Properties.Raw)))
			}
		}
	}
	return out
}

// ForCluster is a component's properties without the TenantPlanes in a k8s-objects component. Those go to the hub as they are
// written, and the expressions in them are for the Tenants that get them.
func ForCluster(c common.ApplicationComponent, raw []byte) any {
	v := decoded(raw)
	props, _ := v.(map[string]any)
	objects, _ := props["objects"].([]any)
	if name, _, _ := strings.Cut(c.Type, "@"); name != "k8s-objects" || objects == nil {
		return v
	}
	for i, o := range objects {
		if m, _ := o.(map[string]any); m["kind"] == "TenantPlane" && strings.HasPrefix(fmt.Sprint(m["apiVersion"]), v1alpha1.Group+"/") {
			objects[i] = nil
		}
	}
	return v
}

// ReadsIn walks a value for its expressions. Of a value only the paths it reads leave here, never the value itself.
func ReadsIn(at string, v any) []Read {
	var out []Read
	switch x := v.(type) {
	case map[string]any:
		for _, k := range slices.Sorted(maps.Keys(x)) {
			out = append(out, ReadsIn(at+"."+k, x[k])...)
		}
	case []any:
		for i, e := range x {
			out = append(out, ReadsIn(at+"."+strconv.Itoa(i), e)...)
		}
	case string:
		paths, err := tenancy.Expressions(x)
		if err != nil {
			return nil
		}
		for _, p := range paths {
			out = append(out, Read{Path: p, Property: at})
		}
	}
	return out
}
