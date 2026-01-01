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

// Package fleet reads the clusters on a hub and what moves them between blueprint versions, starts and acts on rollouts, and
// writes planes and blueprints and publishes them. It does each as whoever its client is, and leaves out of what it shows whatever
// can hold a password, other than to whoever may change it (GetSpec).
package fleet

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// PoolKind is the kind of a ClusterPool.
const PoolKind = "ClusterPool"

// Kind is what a NotFoundError is of.
type Kind string

// The kinds of thing that can be missing.
const (
	KindRollout   Kind = "rollout"
	KindStrategy  Kind = "rollout strategy"
	KindBlueprint Kind = "blueprint"
	// KindVersion is a version of a blueprint, by the name of its revision.
	KindVersion Kind = "version"
	KindPlane   Kind = "plane"
	KindCluster Kind = "cluster"
	KindPool    Kind = "pool"
	KindShared  Kind = "shared infrastructure"
)

// NotFoundError is something named that is not there, or that the caller may not see.
type NotFoundError struct {
	Kind            Kind
	Namespace, Name string
	// Blueprint is the one that a version is not of.
	Blueprint string

	err error
}

// Error implements error.
func (e *NotFoundError) Error() string {
	switch {
	case e.Kind == KindVersion && e.Name == "":
		return fmt.Sprintf("there is no published version of a blueprint %s in namespace %s", e.Blueprint, e.Namespace)
	case e.Kind == KindVersion:
		return fmt.Sprintf("blueprint %s has no version %s", e.Blueprint, e.Name)
	}
	if e.Namespace == "" {
		return fmt.Sprintf("there is no %s %s", e.Kind, e.Name)
	}
	return fmt.Sprintf("there is no %s %s in namespace %s", e.Kind, e.Name, e.Namespace)
}

// Unwrap gives what the API server answered, where it was asked.
func (e *NotFoundError) Unwrap() error { return e.err }

// missing reports whether err is that something of kind is not there.
func missing(err error, kind Kind) bool {
	var gone *NotFoundError
	return errors.As(err, &gone) && gone.Kind == kind
}

// get reads one object, and says of what kind it is where it is not there.
func get(ctx context.Context, cli client.Reader, kind Kind, namespace, name string, into client.Object) error {
	err := cli.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, into)
	if apierrors.IsNotFound(err) {
		return &NotFoundError{Kind: kind, Namespace: namespace, Name: name, err: err}
	}
	return err
}

// Meta is what is shown of an object's metadata.
type Meta struct {
	Name              string            `json:"name"`
	Namespace         string            `json:"namespace,omitempty"`
	CreationTimestamp *metav1.Time      `json:"creationTimestamp,omitempty"`
	Labels            map[string]string `json:"labels,omitempty"`
	// Deleting is whether it was deleted and is not gone yet.
	Deleting bool `json:"deleting,omitempty"`
}

// MetaOf leaves out annotations, one of which can hold the whole object as it was applied.
func MetaOf(o metav1.Object) Meta {
	at := o.GetCreationTimestamp()
	return Meta{Name: o.GetName(), Namespace: o.GetNamespace(), CreationTimestamp: &at, Labels: o.GetLabels(), Deleting: o.GetDeletionTimestamp() != nil}
}

func byName(a, b Meta) int {
	return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Namespace, b.Namespace))
}

// Fleet is SpokeClusters and what was published for them. The maps are by namespace and name, but for Rollouts, by UID.
type Fleet struct {
	// Spokes has shared infrastructure too, in the shape of a cluster. clusterrequires.IsShared tells which is which.
	Spokes     []v1beta1.SpokeCluster
	Shared     map[types.NamespacedName]*v1beta1.SharedInfrastructure
	Pools      []v1beta1.ClusterPool
	Revisions  map[types.NamespacedName]*v1beta1.ClusterBlueprintRevision
	Blueprints map[types.NamespacedName]*v1beta1.ClusterBlueprint
	Rollouts   map[types.UID]*v1beta1.ClusterRollout
	Planes     map[types.NamespacedName]*v1beta1.ClusterPlaneRevision
}

// Load reads the fleet of a namespace, or of every one where it is "".
func Load(ctx context.Context, cli client.Reader, namespace string) (*Fleet, error) {
	var spokes v1beta1.SpokeClusterList
	var revisions v1beta1.ClusterBlueprintRevisionList
	var blueprints v1beta1.ClusterBlueprintList
	var rollouts v1beta1.ClusterRolloutList
	var pools v1beta1.ClusterPoolList
	var planes v1beta1.ClusterPlaneRevisionList
	for _, l := range []client.ObjectList{&spokes, &revisions, &blueprints, &rollouts, &pools, &planes} {
		if err := cli.List(ctx, l, client.InNamespace(namespace)); err != nil {
			return nil, err
		}
	}
	// A KubeVela can have clusters and blueprints and not know of shared infrastructure.
	var shared v1beta1.SharedInfrastructureList
	if err := cli.List(ctx, &shared, client.InNamespace(namespace)); err != nil && !meta.IsNoMatchError(err) {
		return nil, err
	}
	for i := range shared.Items {
		spokes.Items = append(spokes.Items, *clusterrequires.Shared(&shared.Items[i]))
	}
	f := &Fleet{Spokes: spokes.Items, Shared: byKey(shared.Items), Pools: pools.Items, Revisions: byKey(revisions.Items), Blueprints: byKey(blueprints.Items),
		Rollouts: map[types.UID]*v1beta1.ClusterRollout{}, Planes: byKey(planes.Items)}
	for i := range rollouts.Items {
		f.Rollouts[rollouts.Items[i].UID] = &rollouts.Items[i]
	}
	slices.SortFunc(f.Spokes, func(a, b v1beta1.SpokeCluster) int { return strings.Compare(a.Name, b.Name) })
	return f, nil
}

// byKey is items by namespace and name.
func byKey[T any, P interface {
	*T
	client.Object
}](items []T) map[types.NamespacedName]*T {
	out := make(map[types.NamespacedName]*T, len(items))
	for i := range items {
		out[client.ObjectKeyFromObject(P(&items[i]))] = &items[i]
	}
	return out
}

// On is the revision a cluster is on: the one last sent to it or, before any was, the one it is to be on.
func On(sc *v1beta1.SpokeCluster) string {
	return cmp.Or(sc.Status.DispatchedRevision, sc.Assigned())
}

// Follows is whether sc follows blueprint, at whichever version.
func Follows(sc *v1beta1.SpokeCluster, blueprint string) bool {
	return sc.Spec.BlueprintRef != nil && sc.Spec.BlueprintRef.Name == blueprint
}

// IsRevisionOf is whether r is a version of blueprint, which its name says with its version.
func IsRevisionOf(r *v1beta1.ClusterBlueprintRevision, blueprint string) bool {
	return r.Name == tenancy.RevisionName(blueprint, r.Spec.Version)
}

// IsPlaneRevisionOf is whether r is a version of plane, which its name says with its version.
func IsPlaneRevisionOf(r *v1beta1.ClusterPlaneRevision, plane string) bool {
	return r.Name == tenancy.RevisionName(plane, r.Spec.Version)
}

// CompareVersions orders versions by semver, or as text where either is not one.
func CompareVersions(a, b string) int {
	x, errX := semver.NewVersion(a)
	y, errY := semver.NewVersion(b)
	if errX != nil || errY != nil {
		return strings.Compare(a, b)
	}
	return x.Compare(y)
}

// VersionsOf is the published revisions of a blueprint, the newest first.
func (f *Fleet) VersionsOf(namespace, blueprint string) []*v1beta1.ClusterBlueprintRevision {
	var out []*v1beta1.ClusterBlueprintRevision
	for _, r := range f.Revisions {
		if r.Namespace == namespace && IsRevisionOf(r, blueprint) {
			out = append(out, r)
		}
	}
	slices.SortFunc(out, func(a, b *v1beta1.ClusterBlueprintRevision) int {
		return CompareVersions(b.Spec.Version, a.Spec.Version)
	})
	return out
}

// SpokesIn is the clusters and shared infrastructure of namespace.
func (f *Fleet) SpokesIn(namespace string) []v1beta1.SpokeCluster {
	var out []v1beta1.SpokeCluster
	for i := range f.Spokes {
		if f.Spokes[i].Namespace == namespace {
			out = append(out, f.Spokes[i])
		}
	}
	return out
}

// Requiring is what in namespace may require another.
func (f *Fleet) Requiring(namespace string) clusterrequires.Fleet {
	out := clusterrequires.Fleet{Clusters: f.SpokesIn(namespace), Rolling: func(sc *v1beta1.SpokeCluster) (string, error) {
		if sc.Status.Rollout == nil {
			return "", nil
		}
		return clusterrequires.RollingIn(sc, f.Rollouts[sc.Status.Rollout.UID]), nil
	}}
	for i := range f.Pools {
		if f.Pools[i].Namespace == namespace {
			out.Pools = append(out.Pools, f.Pools[i])
		}
	}
	return out
}

// PoolOf is the pool that made sc and keeps it, or nil.
func (f *Fleet) PoolOf(sc *v1beta1.SpokeCluster) *v1beta1.ClusterPool {
	for i := range f.Pools {
		if p := &f.Pools[i]; p.Namespace == sc.Namespace && metav1.IsControlledBy(sc, p) {
			return p
		}
	}
	return nil
}

// Break is a cluster that would lose what it requires: another at Version of the blueprint Requires.
type Break struct {
	Cluster string `json:"cluster"`
	// Kind is ClusterPool where it is that, and not set for a cluster.
	Kind string `json:"kind,omitempty"`
	// Blueprint is the one it follows itself, where that is known.
	Blueprint string `json:"blueprint"`
	Requires  string `json:"requires"`
	Version   string `json:"version"`
}

// Breaks are the clusters that a rollout of revision to every cluster of blueprint would leave without what they require. The
// clusters it would move are those that KubeVela's webhook counts: one that is pinned, or to be on revision already, is not.
func Breaks(all clusterrequires.Fleet, blueprint, revision string) []Break {
	var out []Break
	for i := range all.Clusters {
		sc := &all.Clusters[i]
		if !Follows(sc, blueprint) || sc.Spec.BlueprintRef.Revision != "" || sc.DeletionTimestamp != nil || sc.Assigned() == revision {
			continue
		}
		for _, broken := range all.Broken(sc, blueprint, revision) {
			if b := breakOf(all, blueprint, broken); !slices.Contains(out, b) {
				out = append(out, b)
			}
		}
	}
	return out
}

func breakOf(all clusterrequires.Fleet, requires string, b clusterrequires.Break) Break {
	out := Break{Cluster: b.By, Requires: requires, Version: b.Version}
	var ref *v1beta1.BlueprintReference
	// The space tells a pool from a cluster of the same name.
	if name, isPool := strings.CutPrefix(b.By, "pool "); isPool {
		out.Cluster, out.Kind = name, PoolKind
		if i := slices.IndexFunc(all.Pools, func(p v1beta1.ClusterPool) bool { return p.Name == name }); i >= 0 {
			ref = all.Pools[i].Spec.Template.Spec.BlueprintRef
		}
	} else {
		// A cluster and shared infrastructure can have one name, and then there is no telling which it is.
		named := slices.DeleteFunc(slices.Clone(all.Clusters), func(sc v1beta1.SpokeCluster) bool { return sc.Name != b.By })
		if len(named) == 1 {
			ref = named[0].Spec.BlueprintRef
		}
	}
	if ref != nil {
		out.Blueprint = ref.Name
	}
	return out
}

// CanFollow is an error where a cluster in namespace can't follow ref, since KubeVela takes a blueprint that is not there yet and
// waits.
func CanFollow(ctx context.Context, cli client.Reader, namespace string, ref v1beta1.BlueprintReference) error {
	if err := get(ctx, cli, KindBlueprint, namespace, ref.Name, &v1beta1.ClusterBlueprint{}); err != nil {
		return err
	}
	if ref.Revision == "" {
		return nil
	}
	rev := &v1beta1.ClusterBlueprintRevision{}
	err := get(ctx, cli, KindVersion, namespace, ref.Revision, rev)
	if missing(err, KindVersion) || err == nil && !IsRevisionOf(rev, ref.Name) {
		return &NotFoundError{Kind: KindVersion, Namespace: namespace, Name: ref.Revision, Blueprint: ref.Name, err: err}
	}
	return err
}
