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
	"fmt"
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// InUseError is a plane, a blueprint or shared infrastructure that can't be deleted for what uses it.
type InUseError struct {
	Kind Kind
	Name string
	// By are what uses it, such as "cluster eu".
	By []string
}

// Error implements error.
func (e *InUseError) Error() string {
	return fmt.Sprintf("%s %s is in use by %s", e.Kind, e.Name, strings.Join(e.By, ", "))
}

// Removal is what deleting a plane or a blueprint takes with it.
type Removal struct {
	// Versions are its own, the newest first.
	Versions []string `json:"versions"`
	// Breaks are the older versions of blueprints that need it, such as "gpu 1.0.0". No cluster can be moved to one afterwards.
	Breaks []string `json:"breaks,omitempty"`

	of   written
	revs []client.Object
}

// Removing is what deleting a plane or a blueprint would do. It is an InUseError where a cluster, a pool, a rollout, or a
// blueprint as it is written or at its newest version, needs it. A pool takes its clusters with it, and nothing keeps it.
func Removing(ctx context.Context, cli client.Reader, of Kind, namespace, name string) (*Removal, error) {
	w, err := readWritten(ctx, cli, of, namespace, name)
	if err != nil {
		return nil, err
	}
	f, err := Load(ctx, cli, namespace)
	if err != nil {
		return nil, err
	}
	out := &Removal{of: w}
	var by []string
	switch of {
	case KindPool:
	case KindShared:
		for _, u := range f.SharedUsers(namespace, name) {
			by = append(by, u.String())
		}
	case KindPlane:
		for _, r := range f.PlaneVersionsOf(namespace, name) {
			out.Versions, out.revs = append(out.Versions, r.Spec.Version), append(out.revs, r)
		}
		by, out.Breaks = f.needPlane(namespace, name)
	default:
		for _, r := range f.VersionsOf(namespace, name) {
			out.Versions, out.revs = append(out.Versions, r.Spec.Version), append(out.revs, r)
		}
		by, out.Breaks = f.needBlueprint(namespace, name)
	}
	if len(by) > 0 {
		slices.Sort(by)
		return nil, &InUseError{Kind: of, Name: name, By: slices.Compact(by)}
	}
	return out, nil
}

// Revisions are the names of the versions it deletes.
func (r *Removal) Revisions() []string {
	out := make([]string, len(r.revs))
	for i, rev := range r.revs {
		out[i] = rev.GetName()
	}
	return out
}

// Keeps is whether what shared infrastructure set up stays once it is deleted.
func (r *Removal) Keeps() bool {
	s, shared := r.of.(writtenShared)
	return shared && s.Spec.DeletionPolicy == v1beta1.SharedDeletionPolicyOrphan
}

// Remove deletes the plane or the blueprint, and then its versions. KubeVela would make the newest again if it went first.
func (r *Removal) Remove(ctx context.Context, cli client.Client) error {
	o := r.of.object()
	uid := o.GetUID()
	if err := cli.Delete(ctx, o, client.Preconditions{UID: &uid}); err != nil {
		return err
	}
	for i, rev := range r.revs {
		if err := cli.Delete(ctx, rev); err != nil && !apierrors.IsNotFound(err) {
			left := make([]string, 0, len(r.revs)-i)
			for _, x := range r.revs[i:] {
				left = append(left, x.GetName())
			}
			return fmt.Errorf("%s %s is deleted, but these versions of it are still there: %s: %w", r.of.kind(), o.GetName(), strings.Join(left, ", "), err)
		}
	}
	return nil
}

func isCalled(sc *v1beta1.SpokeCluster) string {
	if clusterrequires.IsShared(sc) {
		return "shared infrastructure " + sc.Name
	}
	return "cluster " + sc.Name
}

// needPlane is what uses a plane now, and the versions of blueprints that nothing is on and that have it.
func (f *Fleet) needPlane(namespace, plane string) (by, old []string) {
	for _, sc := range f.SpokesIn(namespace) {
		if slices.ContainsFunc(sc.Status.Planes, func(p v1beta1.SpokeClusterPlane) bool {
			r := f.PlaneAt(namespace, v1beta1.BlueprintReference{Revision: p.Revision})
			return p.Revision != "" && r != nil && IsPlaneRevisionOf(r, plane)
		}) {
			by = append(by, isCalled(&sc))
		}
	}
	has := func(b v1beta1.ClusterBlueprintSpec) bool {
		return slices.ContainsFunc(b.Planes, func(p v1beta1.ClusterBlueprintPlane) bool { return p.Ref.Name == plane })
	}
	more, old := f.needIn(namespace, "", has)
	return append(by, more...), old
}

// needBlueprint is what uses a blueprint now, and the versions of others that nothing is on and that require it.
func (f *Fleet) needBlueprint(namespace, blueprint string) (by, old []string) {
	near := f.SpokesIn(namespace)
	for i := range near {
		sc := &near[i]
		// One that was told to follow another is on this one until it is sent that.
		is := f.Revisions[types.NamespacedName{Namespace: namespace, Name: On(sc)}]
		if Follows(sc, blueprint) || is != nil && IsRevisionOf(is, blueprint) {
			by = append(by, isCalled(sc))
		}
	}
	for i := range f.Pools {
		p := &f.Pools[i]
		if ref := p.Spec.Template.Spec.BlueprintRef; p.Namespace == namespace && ref != nil && ref.Name == blueprint {
			by = append(by, "pool "+p.Name)
		}
	}
	for _, r := range f.underWay(namespace) {
		if slices.ContainsFunc(targetsOf(r), func(t v1beta1.ClusterRolloutTarget) bool { return t.Name == blueprint }) {
			by = append(by, "rollout "+r.Name)
		}
	}
	more, old := f.needIn(namespace, blueprint, func(b v1beta1.ClusterBlueprintSpec) bool { return requires(b, blueprint) })
	return append(by, more...), old
}

// needIn sorts the blueprints that need something, other than the one called except, into those that do as they are written, at
// their newest version or at one that is in use, and versions that are none of those.
func (f *Fleet) needIn(namespace, except string, needs func(v1beta1.ClusterBlueprintSpec) bool) (by, old []string) {
	on := map[string]bool{}
	for _, sc := range f.SpokesIn(namespace) {
		on[On(&sc)], on[sc.Assigned()] = true, true
	}
	for i := range f.Pools {
		if ref := f.Pools[i].Spec.Template.Spec.BlueprintRef; f.Pools[i].Namespace == namespace && ref != nil {
			on[ref.Revision] = true
		}
	}
	for _, r := range f.underWay(namespace) {
		for _, t := range targetsOf(r) {
			on[t.Revision] = true
		}
	}
	for _, b := range f.Blueprints {
		if b.Namespace == namespace && b.Name != except && needs(b.Spec) {
			by = append(by, "blueprint "+b.Name)
		}
	}
	newest := map[string]bool{}
	for _, r := range f.NewestIn(namespace) {
		newest[r.Name] = true
	}
	for _, r := range f.Revisions {
		blueprint := BlueprintOf(r)
		if r.Namespace != namespace || blueprint == except || !needs(r.Spec.Blueprint) {
			continue
		}
		if newest[r.Name] || on[r.Name] {
			by = append(by, "blueprint "+blueprint+" "+r.Spec.Version)
		} else {
			old = append(old, blueprint+" "+r.Spec.Version)
		}
	}
	slices.Sort(old)
	return by, old
}

func (f *Fleet) underWay(namespace string) []*v1beta1.ClusterRollout {
	var out []*v1beta1.ClusterRollout
	for _, r := range f.Rollouts {
		if r.Namespace == namespace && !r.Over() {
			out = append(out, r)
		}
	}
	return out
}

// targetsOf is what ro moves clusters to, as it was asked for and as it was settled.
func targetsOf(ro *v1beta1.ClusterRollout) []v1beta1.ClusterRolloutTarget {
	out := append(slices.Clone(ro.Spec.TargetBlueprints), ro.Status.TargetBlueprints...)
	if t := ro.Spec.TargetBlueprint; t != nil {
		out = append(out, *t, v1beta1.ClusterRolloutTarget{Name: t.Name, Revision: ro.Status.TargetRevision})
	}
	return out
}
