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
	"context"
	"maps"
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// Plane is what is shown of a ClusterPlane. A list leaves out Spec.
type Plane struct {
	Metadata Meta `json:"metadata"`
	// Version is the newest, and Description and Stage are of what is written now.
	Version     string                    `json:"version,omitempty"`
	Description string                    `json:"description,omitempty"`
	Stage       v1beta1.ClusterPlaneStage `json:"stage"`
	// Spec is one version of it, or what is written where it has none.
	Spec *PlaneSpec `json:"spec,omitempty"`
	// Versions are the newest first.
	Versions []PlaneVersion `json:"versions"`
	// UsedBy is every published blueprint version that has the plane.
	UsedBy      []PlaneUse     `json:"usedBy"`
	Clusters    []PlaneCluster `json:"clusters"`
	Unpublished Publication    `json:"unpublished"`
}

// PlaneSpec is what a plane sets up, by name, and not what with. A type is at the version that publishing kept.
type PlaneSpec struct {
	// Version is empty for what is written and not published.
	Version     string                    `json:"version,omitempty"`
	Description string                    `json:"description,omitempty"`
	Stage       v1beta1.ClusterPlaneStage `json:"stage"`
	// InPlace is which changes to a Provision plane a cluster can take without being replaced.
	InPlace *v1beta1.ClusterPlaneInPlace `json:"inPlace,omitempty"`
	// Kubernetes is the lowest version of it that will do, of the hub for a Provision plane.
	Kubernetes string `json:"kubernetes,omitempty"`
	Namespace  string `json:"namespace,omitempty"`
	// Parameters are without their defaults, which can be passwords.
	Parameters []PlaneParameter `json:"parameters,omitempty"`
	Components []PlaneComponent `json:"components"`
	Sources    []PlanePart      `json:"sources,omitempty"`
	Policies   []PlanePart      `json:"policies,omitempty"`
	// Steps are of its workflow. Without one each component is set up once those it depends on are healthy.
	Steps    []Step         `json:"steps,omitempty"`
	Outputs  []PlaneOutput  `json:"outputs,omitempty"`
	Triggers []PlaneTrigger `json:"triggers,omitempty"`
}

// PlaneComponent is a component of a plane.
type PlaneComponent struct {
	Name      string   `json:"name"`
	Type      string   `json:"type"`
	Traits    []string `json:"traits,omitempty"`
	DependsOn []string `json:"dependsOn,omitempty"`
}

// PlanePart is something in a plane with a type.
type PlanePart struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

// PlaneOutput is a value that a plane gives, and the component it is read from.
type PlaneOutput struct {
	Name      string `json:"name"`
	Component string `json:"component"`
}

// PlaneTrigger is an Operation that a plane has started on each of its clusters.
type PlaneTrigger struct {
	Name string `json:"name"`
	// Type is cronjob or resource-watcher, and Source what it is given, such as schedule.
	Type     string         `json:"type"`
	Source   map[string]any `json:"source,omitempty"`
	Filter   string         `json:"filter,omitempty"`
	Template string         `json:"template"`
	// Sets names the template's parameters that it sets. A value can be a password, so none is here.
	Sets []string `json:"sets,omitempty"`
	// ServiceAccount is who starts it.
	ServiceAccount string           `json:"serviceAccount"`
	Cooldown       *metav1.Duration `json:"cooldown,omitempty"`
}

// PlaneVersion is a published version of a plane.
type PlaneVersion struct {
	Version string      `json:"version"`
	Created metav1.Time `json:"created"`
	// Clusters is how many have it.
	Clusters int `json:"clusters"`
}

// PlaneUse is a blueprint version that has a plane, and the plane's revision in it.
type PlaneUse struct {
	Blueprint string `json:"blueprint"`
	Revision  string `json:"revision"`
	// Newest is that Revision is the blueprint's newest.
	Newest bool   `json:"newest,omitempty"`
	Plane  string `json:"plane"`
}

// PlaneCluster is a cluster that has a plane, and which revision.
type PlaneCluster struct {
	Name     string `json:"name"`
	Revision string `json:"revision"`
}

// ListPlanes is the planes of a namespace, or of every one where it is "".
func ListPlanes(ctx context.Context, cli client.Reader, namespace string) ([]*Plane, error) {
	f, err := Load(ctx, cli, namespace)
	if err != nil {
		return nil, err
	}
	var all v1beta1.ClusterPlaneList
	if err := cli.List(ctx, &all, client.InNamespace(namespace)); err != nil {
		return nil, err
	}
	out := make([]*Plane, len(all.Items))
	for i := range all.Items {
		out[i] = f.showPlane(&all.Items[i])
	}
	slices.SortFunc(out, func(a, b *Plane) int { return byName(a.Metadata, b.Metadata) })
	return out, nil
}

// GetPlane is one plane, as it is at version or, where that is "", at its newest.
func GetPlane(ctx context.Context, cli client.Reader, namespace, name, version string) (*Plane, error) {
	p := &v1beta1.ClusterPlane{}
	if err := get(ctx, cli, KindPlane, namespace, name, p); err != nil {
		return nil, err
	}
	f, err := Load(ctx, cli, namespace)
	if err != nil {
		return nil, err
	}
	out := f.showPlane(p)
	versions := f.PlaneVersionsOf(namespace, name)
	at, err := pickVersion(KindPlane, name, version, versions, func(r *v1beta1.ClusterPlaneRevision) string { return r.Spec.Version })
	switch {
	case err != nil:
		return nil, err
	case at < 0:
		out.Spec = showPlaneSpec("", p.Spec)
	default:
		out.Spec = showPlaneSpec(versions[at].Spec.Version, versions[at].Spec.Plane)
	}
	return out, nil
}

func (f *Fleet) showPlane(p *v1beta1.ClusterPlane) *Plane {
	out := &Plane{Metadata: MetaOf(p), Description: p.Spec.Description, Stage: p.Spec.StageOf(), Versions: []PlaneVersion{}, UsedBy: f.PlaneUses(p.Namespace, p.Name),
		Clusters: f.PlaneClusters(p.Namespace, p.Name), Unpublished: f.PlanePublication(p)}
	for _, r := range f.PlaneVersionsOf(p.Namespace, p.Name) {
		out.Versions = append(out.Versions, PlaneVersion{Version: r.Spec.Version, Created: r.CreationTimestamp,
			Clusters: len(slices.DeleteFunc(slices.Clone(out.Clusters), func(c PlaneCluster) bool { return c.Revision != r.Name }))})
	}
	if len(out.Versions) > 0 {
		out.Version = out.Versions[0].Version
	}
	return out
}

func showPlaneSpec(version string, p v1beta1.ClusterPlaneSpec) *PlaneSpec {
	out := &PlaneSpec{Version: version, Description: p.Description, Stage: p.StageOf(), InPlace: p.InPlace, Namespace: p.Namespace, Components: []PlaneComponent{}}
	if p.Workflow != nil {
		out.Steps = showSteps(p.Workflow.Steps)
	}
	if r := p.Requirements; r != nil && r.Kubernetes != nil {
		out.Kubernetes = r.Kubernetes.MinVersion
	}
	out.Parameters, _ = PlaneParameters(p.Parameter)
	for i := range out.Parameters {
		out.Parameters[i].Default = nil
	}
	for _, c := range p.Components {
		is := PlaneComponent{Name: c.Name, Type: c.Type, DependsOn: c.DependsOn}
		for _, t := range c.Traits {
			is.Traits = append(is.Traits, t.Type)
		}
		out.Components = append(out.Components, is)
	}
	for _, x := range p.Sources {
		out.Sources = append(out.Sources, PlanePart{Name: x.Name, Type: x.Type})
	}
	for _, x := range p.Policies {
		out.Policies = append(out.Policies, PlanePart{Name: x.Name, Type: x.Type})
	}
	for _, o := range p.Outputs {
		out.Outputs = append(out.Outputs, PlaneOutput{Name: o.Name, Component: o.ValueFrom.Component})
	}
	for _, t := range p.Triggers {
		out.Triggers = append(out.Triggers, ShowTrigger(t))
	}
	return out
}

// ShowTrigger is t without what its source and its Operation are given, which can be a password.
func ShowTrigger(t v1beta1.ClusterPlaneTrigger) PlaneTrigger {
	out := PlaneTrigger{Name: t.Name, Type: string(t.Source.Type), Filter: t.Filter, Template: t.Operation.Template, ServiceAccount: t.Operation.ServiceAccountName, Cooldown: t.Cooldown}
	if t.Source.Properties != nil {
		out.Source, _ = decoded(t.Source.Properties.Raw).(map[string]any)
	}
	if t.Operation.Parameters != nil {
		set, _ := decoded(t.Operation.Parameters.Raw).(map[string]any)
		out.Sets = sortedKeys(set)
	}
	return out
}

// PlaneTriggers are the triggers of a version of a plane or, without one, of what is written now.
func PlaneTriggers(ctx context.Context, cli client.Reader, namespace, name, version string) ([]PlaneTrigger, error) {
	w, err := readWritten(ctx, cli, KindPlane, namespace, name)
	if err != nil {
		return nil, err
	}
	out, spec := []PlaneTrigger{}, w.(writtenPlane).Spec
	if version != "" {
		got, err := GetPlane(ctx, cli, namespace, name, version)
		if err != nil {
			return nil, err
		}
		return append(out, got.Spec.Triggers...), nil
	}
	for _, t := range spec.Triggers {
		out = append(out, ShowTrigger(t))
	}
	return out, nil
}

// PlaneVersionsOf is the published revisions of a plane, the newest first.
func (f *Fleet) PlaneVersionsOf(namespace, plane string) []*v1beta1.ClusterPlaneRevision {
	var out []*v1beta1.ClusterPlaneRevision
	for _, r := range f.Planes {
		if r.Namespace == namespace && IsPlaneRevisionOf(r, plane) {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b *v1beta1.ClusterPlaneRevision) int { return CompareVersions(b.Spec.Version, a.Spec.Version) })
	return out
}

// PlaneUses is every published blueprint version that has a plane, by blueprint and then the newest first.
func (f *Fleet) PlaneUses(namespace, plane string) []PlaneUse {
	out := []PlaneUse{}
	for _, newest := range f.NewestIn(namespace) {
		blueprint := BlueprintOf(newest)
		for _, r := range f.VersionsOf(namespace, blueprint) {
			for _, x := range r.Spec.Blueprint.Planes {
				if use := (PlaneUse{Blueprint: blueprint, Revision: r.Name, Newest: r == newest, Plane: x.Ref.Revision}); x.Ref.Name == plane && !slices.Contains(out, use) {
					out = append(out, use)
				}
			}
		}
	}
	return out
}

// PlaneClusters are the clusters that have a plane.
func (f *Fleet) PlaneClusters(namespace, plane string) []PlaneCluster {
	out := []PlaneCluster{}
	for _, sc := range f.SpokesIn(namespace) {
		for _, x := range sc.Status.Planes {
			r := f.Planes[types.NamespacedName{Namespace: namespace, Name: x.Revision}]
			if at := (PlaneCluster{Name: sc.Name, Revision: x.Revision}); r != nil && IsPlaneRevisionOf(r, plane) && !slices.Contains(out, at) {
				out = append(out, at)
			}
		}
	}
	return out
}

func sortedKeys(m map[string]any) []string { return slices.Sorted(maps.Keys(m)) }
