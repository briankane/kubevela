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

// Package rolloutqueue says which ClusterRollouts wait for which. A rollout has all of its clusters or none, so it waits for
// those that have any of them, and of those that wait for the same ones the oldest goes first.
package rolloutqueue

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterpool"
)

// Find reads a rollout by its name, in the namespace of the one that is asked about. It is nil where there is none.
type Find func(name string) (*v1beta1.ClusterRollout, error)

// In finds rollouts among those of one namespace.
func In(all []v1beta1.ClusterRollout) Find {
	return func(name string) (*v1beta1.ClusterRollout, error) {
		if i := slices.IndexFunc(all, func(ro v1beta1.ClusterRollout) bool { return ro.Name == name }); i >= 0 {
			return &all[i], nil
		}
		return nil, nil
	}
}

// Replaced reports whether a rollout has sc's pool make a new cluster for it.
func Replaced(sc *v1beta1.SpokeCluster) bool {
	return sc.Status.Rollout != nil && sc.Status.Rollout.Replace
}

// Wanted are the clusters of all, shared infrastructure in that shape among them, that ro, which
// has a targetBlueprint, is for, and how many it passes over since their blueprintRef names a revision.
func Wanted(ro *v1beta1.ClusterRollout, all []v1beta1.SpokeCluster) (of []*v1beta1.SpokeCluster, pinned int, err error) {
	selector := labels.Everything()
	if ro.Spec.ClusterSelector != nil {
		if selector, err = metav1.LabelSelectorAsSelector(ro.Spec.ClusterSelector); err != nil {
			return nil, 0, fmt.Errorf("clusterSelector: %w", err)
		}
	}
	for i := range all {
		sc := &all[i]
		ref := sc.Spec.BlueprintRef
		if clusterpool.Leaving(sc) || Replaced(sc) || ref == nil || ref.Name != ro.Spec.TargetBlueprint.Name || !selector.Matches(labels.Set(sc.Labels)) {
			continue
		}
		if ref.Revision != "" {
			pinned++
			continue
		}
		of = append(of, sc)
	}
	return of, pinned, nil
}

// Holder is the rollout that has sc, or nil. One that is over has it for as long as the rollout that started it goes on, which
// may yet undo it.
func Holder(sc *v1beta1.SpokeCluster, find Find) (*v1beta1.ClusterRollout, error) {
	if sc == nil || sc.Status.Rollout == nil || Replaced(sc) {
		return nil, nil
	}
	ro, err := find(sc.Status.Rollout.Name)
	if err != nil || ro == nil || ro.UID != sc.Status.Rollout.UID || ro.DeletionTimestamp != nil {
		return nil, err
	}
	if ro.Over() {
		if parent, err := Parent(ro, find); err != nil || parent == nil {
			return nil, err
		}
	}
	return ro, nil
}

// Parent is the rollout that started ro, or nil where none did, or that is gone or over.
func Parent(ro *v1beta1.ClusterRollout, find Find) (*v1beta1.ClusterRollout, error) {
	is := ro.Status.Parent
	if is == nil {
		return nil, nil
	}
	parent, err := find(is.Name)
	if err != nil || parent == nil || parent.UID != is.UID || parent.DeletionTimestamp != nil || parent.Over() {
		return nil, err
	}
	return parent, nil
}

// Listing are those of all that have started, are not over and list one of blueprints, other than ro.
func Listing(ro *v1beta1.ClusterRollout, all []v1beta1.ClusterRollout, blueprints []string) []*v1beta1.ClusterRollout {
	var out []*v1beta1.ClusterRollout
	for i := range all {
		o := &all[i]
		if o.UID == ro.UID || o.Status.StartTime == nil || o.Over() || o.DeletionTimestamp != nil {
			continue
		}
		if slices.ContainsFunc(blueprints, func(b string) bool { return lists(o.Status.TargetBlueprints, b) }) {
			out = append(out, o)
		}
	}
	return out
}

func lists(targets []v1beta1.ClusterRolloutTarget, blueprint string) bool {
	return slices.ContainsFunc(targets, func(t v1beta1.ClusterRolloutTarget) bool { return t.Name == blueprint })
}

// Ahead are those of all that wait for others already, are older than ro and want some of what it wants, the oldest first. A
// ro that is not created yet, and so has no UID, is the newest.
//
// None is ahead of a rollout that another started: the one that started it keeps clusters that those ahead may wait for.
func Ahead(ro *v1beta1.ClusterRollout, all []v1beta1.ClusterRollout, clusters []v1beta1.SpokeCluster) []*v1beta1.ClusterRollout {
	if ro.Status.Parent != nil {
		return nil
	}
	var out []*v1beta1.ClusterRollout
	for i := range all {
		if o := &all[i]; o.UID != ro.UID && o.Namespace == ro.Namespace && queued(o) && (ro.UID == "" || older(o, ro) < 0) && overlap(ro, o, clusters) {
			out = append(out, o)
		}
	}
	slices.SortFunc(out, older)
	return out
}

// queued is whether nothing but other rollouts keeps ro from starting.
func queued(ro *v1beta1.ClusterRollout) bool {
	return ro.Status.Phase == v1beta1.RolloutPending && len(ro.Status.WaitsFor) > 0 && !ro.Spec.Paused && ro.DeletionTimestamp == nil
}

func older(a, b *v1beta1.ClusterRollout) int {
	return cmp.Or(a.CreationTimestamp.Compare(b.CreationTimestamp.Time), strings.Compare(a.Name, b.Name))
}

// overlap is whether a and b want a cluster that is the same. What the steps of one that starts others come to is not known,
// so that wants every cluster of the blueprints it lists.
func overlap(a, b *v1beta1.ClusterRollout, clusters []v1beta1.SpokeCluster) bool {
	switch {
	case a.Spec.TargetBlueprint == nil && b.Spec.TargetBlueprint == nil:
		return slices.ContainsFunc(a.Spec.TargetBlueprints, func(t v1beta1.ClusterRolloutTarget) bool { return lists(b.Spec.TargetBlueprints, t.Name) })
	case a.Spec.TargetBlueprint == nil:
		return overlap(b, a, clusters)
	case b.Spec.TargetBlueprint != nil && a.Spec.TargetBlueprint.Name != b.Spec.TargetBlueprint.Name:
		return false
	}
	// One whose selector can't be read is refused when it is looked at next.
	of, _, err := Wanted(a, clusters)
	if err != nil || len(of) == 0 {
		return false
	}
	if b.Spec.TargetBlueprint == nil {
		return lists(b.Spec.TargetBlueprints, a.Spec.TargetBlueprint.Name)
	}
	others, _, err := Wanted(b, clusters)
	return err == nil && slices.ContainsFunc(of, func(sc *v1beta1.SpokeCluster) bool { return slices.Contains(others, sc) })
}
