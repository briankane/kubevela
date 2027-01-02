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
	"maps"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// Shared is what is shown of a SharedInfrastructure: what is shown of a cluster, whose one plane is on the hub, and more.
type Shared struct {
	*Cluster `json:",inline"`

	DeletionPolicy v1beta1.SharedDeletionPolicy `json:"deletionPolicy"`
	Plane          *PlaneSpec                   `json:"plane"`
	UsedBy         []SharedUser                 `json:"usedBy"`
}

// SharedUser is something that names shared infrastructure.
type SharedUser struct {
	Name string `json:"name"`
	// Kind is ClusterPool or SharedInfrastructure where it is that, and not set for a cluster.
	Kind string `json:"kind,omitempty"`
}

// String is what it is and its name.
func (u SharedUser) String() string {
	switch u.Kind {
	case PoolKind:
		return string(KindPool) + " " + u.Name
	case v1beta1.SharedInfrastructureKind:
		return string(KindShared) + " " + u.Name
	}
	return string(KindCluster) + " " + u.Name
}

// ShowAllShared is all shared infrastructure, by name.
func (f *Fleet) ShowAllShared() []*Shared {
	out := []*Shared{}
	for i := range f.Spokes {
		if sc := &f.Spokes[i]; clusterrequires.IsShared(sc) {
			out = append(out, f.ShowShared(sc))
		}
	}
	slices.SortFunc(out, func(a, b *Shared) int { return byName(a.Metadata, b.Metadata) })
	return out
}

// FindShared is the shared infrastructure called name, in the shape of a cluster.
func (f *Fleet) FindShared(namespace, name string) (*v1beta1.SpokeCluster, error) {
	for i := range f.Spokes {
		if sc := &f.Spokes[i]; clusterrequires.IsShared(sc) && sc.Namespace == namespace && sc.Name == name {
			return sc, nil
		}
	}
	return nil, &NotFoundError{Kind: KindShared, Namespace: namespace, Name: name}
}

// ShowShared is what is shown of sc, which is one that FindShared gives.
func (f *Fleet) ShowShared(sc *v1beta1.SpokeCluster) *Shared {
	si := f.Shared[client.ObjectKeyFromObject(sc)]
	return &Shared{Cluster: f.ShowCluster(sc, ""), DeletionPolicy: cmp.Or(si.Spec.DeletionPolicy, v1beta1.SharedDeletionPolicyDelete),
		Plane: showPlaneSpec("", si.Spec.Plane.Plane()), UsedBy: f.SharedUsers(si.Namespace, si.Name)}
}

// SharedUsers is what names the shared infrastructure called name.
func (f *Fleet) SharedUsers(namespace, name string) []SharedUser {
	out := []SharedUser{}
	for _, by := range f.Requiring(namespace).UsedBy(name) {
		user := SharedUser{Name: by}
		// The space tells a pool from a cluster of the same name.
		if pool, isPool := strings.CutPrefix(by, "pool "); isPool {
			user = SharedUser{Name: pool, Kind: PoolKind}
		} else if f.Shared[types.NamespacedName{Namespace: namespace, Name: by}] != nil {
			user.Kind = v1beta1.SharedInfrastructureKind
		}
		out = append(out, user)
	}
	return out
}

// SharedReader is a pool whose clusters are made with outputs of shared infrastructure, so that another value of one replaces
// them. Waits is that the pool leaves them until they go for another reason.
type SharedReader struct {
	Pool  string   `json:"pool"`
	Reads []string `json:"reads"`
	Waits bool     `json:"waits,omitempty"`
}

// SharedReaders are the pools whose Provision planes read the shared infrastructure called name.
func (f *Fleet) SharedReaders(namespace, name string) []SharedReader {
	var out []SharedReader
	for i := range f.Pools {
		pool := &f.Pools[i]
		if pool.Namespace != namespace {
			continue
		}
		if reads := f.readsOfShared(pool, name); len(reads) > 0 {
			out = append(out, SharedReader{Pool: pool.Name, Reads: reads, Waits: waits(&pool.Spec)})
		}
	}
	return out
}

func (f *Fleet) readsOfShared(pool *v1beta1.ClusterPool, name string) []string {
	rev, spec := f.StartsOn(pool), pool.Spec.Template.Spec
	if rev == nil {
		return nil
	}
	found := map[string]bool{}
	for _, p := range f.ReadingsOf(rev, spec.Properties, provisions) {
		for _, r := range p.Reads {
			path, ok := strings.CutPrefix(r.Path, SharedPath)
			if alias, output, _ := strings.Cut(path, "."); ok && output != "" && spec.Shared[alias].Name == name {
				found[output] = true
			}
		}
	}
	return slices.Sorted(maps.Keys(found))
}

// SharedTriggers are the triggers of the shared infrastructure called name.
func SharedTriggers(ctx context.Context, cli client.Reader, namespace, name string) ([]PlaneTrigger, error) {
	si := &v1beta1.SharedInfrastructure{}
	if err := get(ctx, cli, KindShared, namespace, name, si); err != nil {
		return nil, err
	}
	out := []PlaneTrigger{}
	for _, t := range si.Spec.Plane.Triggers {
		out = append(out, ShowTrigger(t))
	}
	return out, nil
}
