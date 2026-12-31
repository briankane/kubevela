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
	"cmp"
	"context"
	"slices"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Blueprint is what is shown of a ClusterBlueprint. A list leaves out Spec.
type Blueprint struct {
	Metadata Meta `json:"metadata"`
	// Version is the newest, and Description is of what is written now.
	Version     string `json:"version,omitempty"`
	Description string `json:"description,omitempty"`
	// Spec is one version of it, or what is written where it has none.
	Spec *BlueprintSpec `json:"spec,omitempty"`
	// Versions are the newest first.
	Versions   []BlueprintVersion `json:"versions"`
	Clusters   []Follower         `json:"clusters"`
	RequiredBy []RequiredBy       `json:"requiredBy,omitempty"`
	// Rollout is the one that is moving its clusters now.
	Rollout     string      `json:"rollout,omitempty"`
	Unpublished Publication `json:"unpublished"`
}

// BlueprintSpec is a blueprint without the values it sets on its planes.
type BlueprintSpec struct {
	// Version is empty for what is written and not published.
	Version     string                                `json:"version,omitempty"`
	Description string                                `json:"description,omitempty"`
	Planes      []BlueprintPlane                      `json:"planes"`
	Requires    []v1beta1.ClusterBlueprintRequirement `json:"requires,omitempty"`
	// Kubernetes is the lowest version of it that will do for the blueprint and its Deploy planes.
	Kubernetes string `json:"kubernetes,omitempty"`
}

// BlueprintPlane is a plane of a blueprint.
type BlueprintPlane struct {
	Name  string `json:"name"`
	Plane string `json:"plane"`
	// Version is empty where publishing takes the newest.
	Version   string                    `json:"version,omitempty"`
	Stage     v1beta1.ClusterPlaneStage `json:"stage,omitempty"`
	DependsOn []string                  `json:"dependsOn,omitempty"`
	// Sets names the parameters that the blueprint sets. A value can be a password, so none is here.
	Sets []string `json:"sets,omitempty"`
}

// BlueprintVersion is a published version of a blueprint.
type BlueprintVersion struct {
	Version string      `json:"version"`
	Created metav1.Time `json:"created"`
	// Clusters is how many are on it.
	Clusters int `json:"clusters"`
	// Breaks are the clusters that would lose what they require if those that follow the blueprint moved to this version.
	Breaks []Break `json:"breaks,omitempty"`
}

// Follower is a cluster that follows a blueprint.
type Follower struct {
	Name string `json:"name"`
	// Revision is the one it is on. It is left out for a cluster that is on none of this blueprint yet.
	Revision string `json:"revision,omitempty"`
	// Pinned is a cluster that names its revision, which rollouts pass over.
	Pinned bool `json:"pinned,omitempty"`
	// Health is that of its planes, or Disconnected.
	Health string `json:"health,omitempty"`
}

// RequiredBy is a blueprint that requires another, at which versions, and how many clusters it was matched for.
type RequiredBy struct {
	Blueprint string `json:"blueprint"`
	Version   string `json:"version"`
	Clusters  int    `json:"clusters"`
}

// ListBlueprints is the blueprints of a namespace, or of every one where it is "".
func ListBlueprints(ctx context.Context, cli client.Reader, namespace string) ([]*Blueprint, error) {
	f, err := Load(ctx, cli, namespace)
	if err != nil {
		return nil, err
	}
	out := make([]*Blueprint, 0, len(f.Blueprints))
	for _, b := range f.Blueprints {
		out = append(out, f.showBlueprint(b))
	}
	slices.SortFunc(out, func(a, b *Blueprint) int { return byName(a.Metadata, b.Metadata) })
	return out, nil
}

// GetBlueprint is one blueprint, as it is at version or, where that is "", at its newest.
func GetBlueprint(ctx context.Context, cli client.Reader, namespace, name, version string) (*Blueprint, error) {
	f, err := Load(ctx, cli, namespace)
	if err != nil {
		return nil, err
	}
	b := f.Blueprints[types.NamespacedName{Namespace: namespace, Name: name}]
	if b == nil {
		return nil, &NotFoundError{Kind: KindBlueprint, Namespace: namespace, Name: name}
	}
	out := f.showBlueprint(b)
	versions := f.VersionsOf(namespace, name)
	at, err := pickVersion(KindBlueprint, name, version, versions, func(r *v1beta1.ClusterBlueprintRevision) string { return r.Spec.Version })
	switch {
	case err != nil:
		return nil, err
	case at < 0:
		out.Spec = f.showBlueprintSpec(namespace, "", b.Spec)
	default:
		out.Spec = f.showBlueprintSpec(namespace, versions[at].Spec.Version, versions[at].Spec.Blueprint)
	}
	return out, nil
}

// pickVersion is where version is among all, which are the newest first, or where the newest is for "". It is below 0 where that
// is asked for and there is none.
func pickVersion[T any](of Kind, name, version string, all []T, versionOf func(T) string) (int, error) {
	if version == "" {
		return min(len(all), 1) - 1, nil
	}
	at := slices.IndexFunc(all, func(r T) bool { return versionOf(r) == strings.TrimPrefix(version, "v") })
	if at < 0 {
		has := make([]string, len(all))
		for i, r := range all {
			has[i] = versionOf(r)
		}
		return 0, &NoVersionError{Kind: of, Name: name, Version: version, Has: has}
	}
	return at, nil
}

// NoVersionError is a version named of a plane or a blueprint that has no such one.
type NoVersionError struct {
	Kind          Kind
	Name, Version string
	// Has are the versions it has, the newest first.
	Has []string
}

// Error implements error.
func (e *NoVersionError) Error() string {
	if len(e.Has) == 0 {
		return string(e.Kind) + " " + e.Name + " has no published version"
	}
	return string(e.Kind) + " " + e.Name + " has no version " + e.Version + ": it has " + strings.Join(e.Has, ", ")
}

func (f *Fleet) showBlueprint(b *v1beta1.ClusterBlueprint) *Blueprint {
	out := &Blueprint{Metadata: MetaOf(b), Description: b.Spec.Description, Versions: []BlueprintVersion{}, Clusters: f.Followers(b), RequiredBy: f.RequiredBy(b), Unpublished: f.BlueprintPublication(b)}
	if ro := f.RollingOut(b); ro != nil {
		out.Rollout = ro.Name
	}
	all := f.Requiring(b.Namespace)
	for _, r := range f.VersionsOf(b.Namespace, b.Name) {
		out.Versions = append(out.Versions, BlueprintVersion{Version: r.Spec.Version, Created: r.CreationTimestamp, Breaks: Breaks(all, b.Name, r.Name),
			Clusters: len(slices.DeleteFunc(slices.Clone(out.Clusters), func(c Follower) bool { return c.Revision != r.Name }))})
	}
	if len(out.Versions) > 0 {
		out.Version = out.Versions[0].Version
	}
	return out
}

func (f *Fleet) showBlueprintSpec(namespace, version string, b v1beta1.ClusterBlueprintSpec) *BlueprintSpec {
	out := &BlueprintSpec{Version: version, Description: b.Description, Requires: b.Requires, Planes: []BlueprintPlane{}, Kubernetes: f.Kubernetes(namespace, b)}
	for _, p := range b.Planes {
		shown := BlueprintPlane{Name: p.Name, Plane: p.Ref.Name, DependsOn: p.DependsOn}
		if p.Properties != nil {
			set, _ := decoded(p.Properties.Raw).(map[string]any)
			shown.Sets = sortedKeys(set)
		}
		if p.Ref.Revision != "" {
			shown.Version = cmp.Or(clusterrequires.VersionOf(p.Ref.Name, p.Ref.Revision), p.Ref.Revision)
		}
		if r := f.PlaneAt(namespace, p.Ref); r != nil {
			shown.Stage = r.Spec.Plane.StageOf()
		}
		out.Planes = append(out.Planes, shown)
	}
	return out
}

// Followers are the clusters that follow b.
func (f *Fleet) Followers(b *v1beta1.ClusterBlueprint) []Follower {
	out := []Follower{}
	near := f.SpokesIn(b.Namespace)
	for i := range near {
		sc := &near[i]
		if !Follows(sc, b.Name) {
			continue
		}
		c := Follower{Name: sc.Name, Pinned: sc.Spec.BlueprintRef.Revision != "", Health: HealthOf(sc)}
		if at := On(sc); clusterrequires.VersionOf(b.Name, at) != "" {
			c.Revision = at
		}
		out = append(out, c)
	}
	return out
}

// HealthOf is the health of sc's planes, or Disconnected where the cluster does not answer, whatever they were last.
func HealthOf(sc *v1beta1.SpokeCluster) string {
	switch h := sc.Status.Health; {
	case sc.Status.Connection == v1beta1.ConnectionStateDisconnected:
		return string(v1beta1.ConnectionStateDisconnected)
	case h != nil:
		return h.Status
	}
	return ""
}

// NewestIn is the newest version of each blueprint in namespace, by its name.
func (f *Fleet) NewestIn(namespace string) []*v1beta1.ClusterBlueprintRevision {
	var out []*v1beta1.ClusterBlueprintRevision
	for _, b := range f.Blueprints {
		if b.Namespace != namespace {
			continue
		}
		if all := f.VersionsOf(namespace, b.Name); len(all) > 0 {
			out = append(out, all[0])
		}
	}
	slices.SortFunc(out, func(a, b *v1beta1.ClusterBlueprintRevision) int { return strings.Compare(a.Name, b.Name) })
	return out
}

// NewestRequiring is the newest version of each blueprint, where that requires b.
func (f *Fleet) NewestRequiring(b *v1beta1.ClusterBlueprint) []*v1beta1.ClusterBlueprintRevision {
	return slices.DeleteFunc(f.NewestIn(b.Namespace), func(r *v1beta1.ClusterBlueprintRevision) bool {
		return !requires(r.Spec.Blueprint, b.Name)
	})
}

func requires(spec v1beta1.ClusterBlueprintSpec, blueprint string) bool {
	return slices.ContainsFunc(spec.Requires, func(q v1beta1.ClusterBlueprintRequirement) bool { return q.Blueprint == blueprint })
}

// RequiredBy is which blueprints require b, by their newest versions.
func (f *Fleet) RequiredBy(b *v1beta1.ClusterBlueprint) []RequiredBy {
	var out []RequiredBy
	near := f.SpokesIn(b.Namespace)
	for _, by := range f.NewestRequiring(b) {
		for _, q := range by.Spec.Blueprint.Requires {
			row := RequiredBy{Blueprint: BlueprintOf(by), Version: q.Version}
			if q.Blueprint != b.Name || slices.ContainsFunc(out, func(o RequiredBy) bool { return o.Blueprint == row.Blueprint && o.Version == row.Version }) {
				continue
			}
			for i := range near {
				if Follows(&near[i], row.Blueprint) && reliesOn(&near[i], b.Name) {
					row.Clusters++
				}
			}
			out = append(out, row)
		}
	}
	return out
}

// reliesOn is whether sc was matched, for the revision it is on, with a cluster of blueprint.
func reliesOn(sc *v1beta1.SpokeCluster, blueprint string) bool {
	return slices.ContainsFunc(sc.Status.Requirements, func(r v1beta1.SpokeClusterRequirement) bool {
		return r.Revision == On(sc) && r.Blueprint == blueprint && len(r.Clusters) > 0
	})
}

// BlueprintOf is the blueprint that r is a version of, by its name.
func BlueprintOf(r *v1beta1.ClusterBlueprintRevision) string {
	return strings.TrimSuffix(r.Name, tenancy.RevisionName("", r.Spec.Version))
}

// RollingOut is the rollout that is moving the clusters of b now, or nil: the last made, where there are several.
func (f *Fleet) RollingOut(b *v1beta1.ClusterBlueprint) *v1beta1.ClusterRollout {
	var last *v1beta1.ClusterRollout
	for _, r := range f.Rollouts {
		if t := r.Spec.TargetBlueprint; t == nil || t.Name != b.Name || r.Namespace != b.Namespace || r.Over() || r.DeletionTimestamp != nil {
			continue
		}
		if last == nil || cmp.Or(r.CreationTimestamp.Compare(last.CreationTimestamp.Time), strings.Compare(r.Name, last.Name)) > 0 {
			last = r
		}
	}
	return last
}

// PlaneAt is the version that ref names or, where it names none, the newest. It is nil where there is no such one.
func (f *Fleet) PlaneAt(namespace string, ref v1beta1.BlueprintReference) *v1beta1.ClusterPlaneRevision {
	if ref.Revision != "" {
		return f.Planes[types.NamespacedName{Namespace: namespace, Name: ref.Revision}]
	}
	if all := f.PlaneVersionsOf(namespace, ref.Name); len(all) > 0 {
		return all[0]
	}
	return nil
}

// Kubernetes is the lowest version of it that will do for b and its Deploy planes, or "".
func (f *Fleet) Kubernetes(namespace string, b v1beta1.ClusterBlueprintSpec) string {
	needs, _ := clusterplane.NeedsKubernetes(b, func(p v1beta1.ClusterBlueprintPlane) (*v1beta1.ClusterPlaneRevision, error) {
		if r := f.PlaneAt(namespace, p.Ref); r != nil {
			return r, nil
		}
		return nil, &NotFoundError{Kind: KindPlane, Namespace: namespace, Name: p.Ref.Name}
	})
	return needs.Needs
}
