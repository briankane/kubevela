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

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/oam/rolloutqueue"
)

// Outcome is what a rollout does with a cluster.
type Outcome string

const (
	// Replaces has the pool make a new cluster and delete this one.
	Replaces Outcome = "replaced"
	// Updates changes the cluster as it is.
	Updates Outcome = "updated"
	// Skips leaves the cluster as it is.
	Skips Outcome = "skipped"
	// Waits holds the cluster until what it needs is there.
	Waits Outcome = "waiting"
	// Fails can't move the cluster, and counts it as failed.
	Fails Outcome = "failed"
)

// Preview is what a rollout started now would do.
type Preview struct {
	// Targets are the blueprints asked for, each with the revision it comes to.
	Targets []v1beta1.ClusterRolloutTarget `json:"targets"`
	Changes []Change                       `json:"changes"`
	// Breaks are the clusters that would lose what they require, and Losses the Applications that would lose a plane they need.
	// KubeVela refuses the rollout for either unless it is to break requirements.
	Breaks []Break `json:"breaks,omitempty"`
	Losses []Loss  `json:"losses,omitempty"`
	// LossesUnknown is that the caller may not read what Applications have on the clusters. KubeVela can, as the rollout starts.
	LossesUnknown bool `json:"lossesUnknown,omitempty"`
	// Data is what is on the clusters that would be replaced and may not go with it. They stay until it is gone.
	Data []ClusterData `json:"data,omitempty"`
	// WaitsFor are the rollouts that have to finish before it starts, or before all of what its steps start does.
	WaitsFor []Ahead `json:"waitsFor,omitempty"`
}

// Ahead is a rollout that another has to wait for.
type Ahead struct {
	Name  string                      `json:"name"`
	Phase v1beta1.ClusterRolloutPhase `json:"phase"`
	// Clusters are those it has that the other is for, by name. One that waits itself has none yet.
	Clusters []string `json:"clusters,omitempty"`
}

// Moves is how many clusters the preview has with any of outcomes.
func (p *Preview) Moves(outcomes ...Outcome) int {
	n := 0
	for _, c := range p.Changes {
		if slices.Contains(outcomes, c.What) {
			n += c.Clusters
		}
	}
	return n
}

// Change is what becomes of a cluster, or of those of a pool that the same becomes of.
type Change struct {
	Name string `json:"name"`
	// Kind is ClusterPool where it is that, and not set for a cluster.
	Kind      string `json:"kind,omitempty"`
	Blueprint string `json:"blueprint"`
	Clusters  int    `json:"clusters"`
	// From is the version that they are on.
	From string  `json:"from,omitempty"`
	What Outcome `json:"what"`
	// Why says more of it, where there is more to say.
	Why string `json:"why,omitempty"`
	// DeletesData is that replaced clusters are deleted though there is data on them.
	DeletesData bool `json:"deletesData,omitempty"`
}

// Loss is an Application that would lose planes it needs.
type Loss struct {
	Namespace string   `json:"namespace"`
	Name      string   `json:"name"`
	Planes    []string `json:"planes"`
	Clusters  []string `json:"clusters"`
}

// Preview is what a rollout in namespace to targets would do. A target with no revision is the newest of its blueprint.
func (f *Fleet) Preview(ctx context.Context, cli client.Reader, namespace string, targets []v1beta1.ClusterRolloutTarget) (*Preview, error) {
	out := &Preview{Targets: []v1beta1.ClusterRolloutTarget{}, Changes: []Change{}}
	lost := map[types.NamespacedName]*Loss{}
	near := f.Requiring(namespace)
	var keeps []*v1beta1.SpokeCluster
	for _, target := range targets {
		all := f.VersionsOf(namespace, target.Name)
		i := slices.IndexFunc(all, func(r *v1beta1.ClusterBlueprintRevision) bool {
			return target.Revision == "" || r.Name == target.Revision
		})
		if i < 0 {
			return nil, &NotFoundError{Kind: KindVersion, Namespace: namespace, Name: target.Revision, Blueprint: target.Name}
		}
		rev := all[i]
		out.Targets = append(out.Targets, v1beta1.ClusterRolloutTarget{Name: target.Name, Revision: rev.Name})
		for _, b := range Breaks(near, target.Name, rev.Name) {
			if !slices.Contains(out.Breaks, b) {
				out.Breaks = append(out.Breaks, b)
			}
		}
		for j := range f.Spokes {
			sc := &f.Spokes[j]
			if sc.Namespace != namespace || clusterrequires.IsShared(sc) || !Follows(sc, target.Name) || clusterpool.Leaving(sc) {
				continue
			}
			change, err := f.changeOf(ctx, cli, near, sc, rev)
			if err != nil {
				return nil, err
			}
			known, err := losses(ctx, cli, sc, rev.Name, lost)
			if err != nil {
				return nil, err
			}
			out.LossesUnknown = out.LossesUnknown || !known
			change.Blueprint, change.From = target.Name, clusterrequires.VersionOf(target.Name, On(sc))
			change.Name = sc.Name
			if pool := f.PoolOf(sc); pool != nil {
				change.Name, change.Kind = pool.Name, PoolKind
				if change.What == Replaces {
					if change.DeletesData = pool.Spec.DeleteData || clusterdata.MayDelete(sc); !change.DeletesData {
						keeps = append(keeps, sc)
					}
				}
			}
			same := slices.IndexFunc(out.Changes, func(c Change) bool {
				c.Clusters = 0
				return c == change
			})
			if same < 0 {
				same, out.Changes = len(out.Changes), append(out.Changes, change)
			}
			out.Changes[same].Clusters++
		}
	}
	out.Data = ShowData(clusterdata.Kept(ctx, cli, clusterdata.AtStake(keeps)))
	var err error
	if out.WaitsFor, err = f.waitsFor(namespace, out.Targets); err != nil {
		return nil, err
	}
	slices.SortStableFunc(out.Changes, func(a, b Change) int {
		return cmp.Or(strings.Compare(a.Blueprint, b.Blueprint), strings.Compare(a.Name, b.Name))
	})
	for _, l := range lost {
		slices.Sort(l.Planes)
		slices.Sort(l.Clusters)
		out.Losses = append(out.Losses, *l)
	}
	slices.SortFunc(out.Losses, func(a, b Loss) int {
		return cmp.Or(strings.Compare(a.Namespace, b.Namespace), strings.Compare(a.Name, b.Name))
	})
	return out, nil
}

// waitsFor are the rollouts that one to targets, created now, would wait for: those that run first, and then those that wait
// already. One that another started stands under the name of that, which is the one that has to finish.
func (f *Fleet) waitsFor(namespace string, targets []v1beta1.ClusterRolloutTarget) ([]Ahead, error) {
	var rollouts []v1beta1.ClusterRollout
	for _, ro := range f.Rollouts {
		if ro.Namespace == namespace {
			rollouts = append(rollouts, *ro)
		}
	}
	slices.SortFunc(rollouts, func(a, b v1beta1.ClusterRollout) int { return strings.Compare(a.Name, b.Name) })
	var spokes []v1beta1.SpokeCluster
	for _, sc := range f.Spokes {
		if sc.Namespace == namespace {
			spokes = append(spokes, sc)
		}
	}
	find := rolloutqueue.In(rollouts)
	var out []Ahead
	add := func(ro *v1beta1.ClusterRollout, cluster string) error {
		parent, err := rolloutqueue.Parent(ro, find)
		if err != nil {
			return err
		}
		if parent != nil {
			ro = parent
		}
		i := slices.IndexFunc(out, func(a Ahead) bool { return a.Name == ro.Name })
		if i < 0 {
			i, out = len(out), append(out, Ahead{Name: ro.Name, Phase: ro.Status.Phase})
		}
		if cluster != "" {
			out[i].Clusters = append(out[i].Clusters, cluster)
		}
		return nil
	}
	would := &v1beta1.ClusterRollout{}
	would.Namespace = namespace
	var names []string
	for i := range targets {
		names = append(names, targets[i].Name)
		one := &v1beta1.ClusterRollout{Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &targets[i]}}
		wanted, _, err := rolloutqueue.Wanted(one, spokes)
		if err != nil {
			return nil, err
		}
		for _, sc := range wanted {
			has, err := rolloutqueue.Holder(sc, find)
			if err != nil {
				return nil, err
			}
			if has == nil {
				continue
			}
			if err := add(has, sc.Name); err != nil {
				return nil, err
			}
		}
	}
	if len(targets) == 1 {
		would.Spec.TargetBlueprint = &targets[0]
	} else {
		would.Spec.TargetBlueprints = targets
		for _, ro := range rolloutqueue.Listing(would, rollouts, names) {
			if err := add(ro, ""); err != nil {
				return nil, err
			}
		}
	}
	for _, ro := range rolloutqueue.Ahead(would, rollouts, spokes) {
		if err := add(ro, ""); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// losses adds to all the Applications on sc that need a plane it would not have on revision. known is false where the caller may
// not read what Applications have.
func losses(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, revision string, all map[types.NamespacedName]*Loss) (known bool, err error) {
	if sc.Spec.BlueprintRef.Revision != "" || sc.Assigned() == revision {
		return true, nil
	}
	found, err := planeneeds.Losses(ctx, cli, sc, revision)
	if apierrors.IsForbidden(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, f := range found {
		l := all[f.Application]
		if l == nil {
			l = &Loss{Namespace: f.Application.Namespace, Name: f.Application.Name}
			all[f.Application] = l
		}
		l.Clusters = append(l.Clusters, sc.Name)
		for _, n := range f.Needs {
			if !slices.Contains(l.Planes, n.Plane) {
				l.Planes = append(l.Planes, n.Plane)
			}
		}
	}
	return true, nil
}

// changeOf is what a rollout to rev would do with sc. It looks at what KubeVela does, in the same order.
func (f *Fleet) changeOf(ctx context.Context, cli client.Reader, near clusterrequires.Fleet, sc *v1beta1.SpokeCluster, rev *v1beta1.ClusterBlueprintRevision) (Change, error) {
	is := func(what Outcome, why string) (Change, error) { return Change{What: what, Why: why}, nil }
	switch {
	case sc.Spec.BlueprintRef.Revision != "":
		return is(Skips, "pinned to its version")
	case sc.Assigned() == rev.Name:
		return is(Skips, "already on this version")
	}
	why, err := clusterplane.MisfitAt(ctx, cli, sc, rev.Name)
	if err != nil {
		return Change{}, err
	}
	if why != "" {
		return is(Skips, why)
	}
	if why, err = clusterplane.TooOldFor(ctx, cli, sc, rev.Name); err != nil {
		return Change{}, err
	}
	if why != "" {
		return is(Fails, why)
	}
	read, err := clusterrequires.SharedReads([]any{sc.Spec.Properties, rev.Spec.Blueprint.Planes})
	if err != nil {
		return Change{}, err
	}
	shared := near.Uses(sc.Spec.Shared, sc.Status.Shared)
	if why = cmp.Or(clusterrequires.Missing(read, sc.Spec.Shared), clusterrequires.Unready(shared, false)); why != "" {
		return is(Waits, why)
	}
	needs, err := near.Resolve(sc, rev.Name, rev.Spec.Blueprint.Requires, nil)
	if err != nil {
		return Change{}, err
	}
	if why = clusterrequires.Unmet(needs); why != "" {
		return is(Waits, why)
	}
	if why, err = clusterplane.NeedsNew(ctx, cli, sc, rev.Name, shared, clusterrequires.Values(needs)); err != nil {
		return Change{}, err
	}
	pool := f.PoolOf(sc)
	switch {
	case why == "":
		return is(Updates, "")
	case pool == nil:
		return is(Skips, "not in a pool, and needs a new cluster: "+why)
	case pool.DeletionTimestamp != nil:
		return is(Skips, "its pool is being deleted")
	case pool.Spec.UpdateStrategy != nil && pool.Spec.UpdateStrategy.Type == v1beta1.PoolOnDelete:
		return is(Skips, "its pool replaces clusters only when they are deleted")
	}
	return is(Replaces, why)
}
