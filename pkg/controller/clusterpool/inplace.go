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

package clusterpool

import (
	"context"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/controller/clusterrollout"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/poolops"
)

// change is what a member is given to be of the template as it is now.
type change struct {
	spec           v1beta1.SpokeClusterSpec
	template, mark string
}

// restOf tells what the template came to for a member, without its properties and what it shares, from others.
func restOf(pool *v1beta1.ClusterPool, is v1beta1.SpokeClusterSpec) (string, error) {
	is.Properties, is.Shared = nil, nil
	t := pool.Spec.Template
	return hashOf(map[string]any{"spec": is, "labels": t.Labels, "placementLabels": t.PlacementLabels})
}

// asItIs settles whether m, which is outdated or has to be replaced, can be brought to the template with its cluster staying.
func (r *Reconciler) asItIs(ctx context.Context, pool *v1beta1.ClusterPool, has given, template string, m *member) error {
	needs := m.spoke.Status.NeedsReplacement != ""
	if !m.outdated && !needs && m.spoke.Annotations[v1beta1.AnnotationPoolMemberRest] != "" {
		return nil
	}
	is, err := resolved(pool, has, m.name, m.index)
	if err != nil {
		return nil //nolint:nilerr // no other member can be made of the template either, which says so
	}
	rest, err := restOf(pool, is)
	if err != nil {
		return err
	}
	if !m.outdated {
		if m.spoke.Annotations[v1beta1.AnnotationPoolMemberRest] == "" {
			if err := r.annotate(ctx, m.spoke, v1beta1.AnnotationPoolMemberRest, rest); err != nil {
				return err
			}
		}
		if needs {
			// What it says may be of properties that it no longer has.
			why, err := r.needsNew(ctx, m.spoke)
			m.outdated = err != nil || why != ""
		}
		return nil
	}
	if m.spoke.Annotations[v1beta1.AnnotationPoolMemberRest] != rest {
		return nil
	}
	next := m.spoke.DeepCopy()
	next.Spec.Properties, next.Spec.Shared = is.Properties, is.Shared
	why, err := r.needsNew(ctx, next)
	if err != nil {
		klog.InfoS("Cannot tell whether a member can be changed as it is, so it is replaced", "cluster", klog.KObj(next), "err", err)
		return nil
	}
	if why == "" {
		m.inPlace = &change{spec: next.Spec, template: template, mark: has.mark}
	}
	return nil
}

func (r *Reconciler) needsNew(ctx context.Context, sc *v1beta1.SpokeCluster) (string, error) {
	fleet, err := clusterrequires.Load(ctx, r.APIReader, sc.Namespace)
	if err != nil {
		return "", err
	}
	return clusterplane.NeedsNew(ctx, r.APIReader, sc, sc.Assigned(), fleet.Uses(sc.Spec.Shared, sc.Status.Shared), clusterrequires.Values(sc.Status.Requirements))
}

// bring brings one of members to the template as it is, once all that are of it already are good, and says what that waits for.
// One that is not ready goes first: nothing is lost by it, and the template may be what puts it right.
func (r *Reconciler) bring(ctx context.Context, pool *v1beta1.ClusterPool, members []*member) ([]string, error) {
	var next *member
	var waits []string
	for _, m := range members {
		if m.outdated {
			if m.inPlace != nil && (next == nil || next.phase == v1beta1.PoolMemberReady && m.phase != v1beta1.PoolMemberReady) {
				next = m
			}
			continue
		}
		ok, why := settled(m.spoke)
		if ok {
			is, err := r.afterUpdate(ctx, pool, m)
			if err != nil {
				return nil, err
			}
			ok, why = is.Over, is.Says
		}
		if !ok {
			waits = append(waits, m.name+": "+why)
		}
	}
	if next == nil {
		return nil, nil
	}
	in, err := clusterrollout.InRollout(ctx, r.APIReader, next.spoke)
	if err != nil {
		return nil, err
	}
	if in {
		waits = append(waits, next.name+" is in a rollout")
	}
	if len(waits) > 0 {
		return []string{"updating to the new template: " + strings.Join(waits, "; ")}, nil
	}
	is, err := r.operations().BeforeUpdate(ctx, pool, next.spoke, next.inPlace.template+next.inPlace.mark)
	if err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if !is.Over {
		next.message = "to be updated, but " + is.Says
		return []string{"updating to the new template: " + next.name + ": " + is.Says}, nil
	}
	was, c := next.spoke.DeepCopy(), next.inPlace
	delete(next.spoke.Annotations, v1beta1.AnnotationPoolMemberUpdating)
	poolops.Updated(pool, next.spoke)
	next.spoke.Spec = c.spec
	metav1.SetMetaDataAnnotation(&next.spoke.ObjectMeta, v1beta1.AnnotationPoolMemberTemplate, c.template)
	metav1.SetMetaDataAnnotation(&next.spoke.ObjectMeta, v1beta1.AnnotationPoolMemberChanged, r.clock().UTC().Format(time.RFC3339))
	delete(next.spoke.Annotations, v1beta1.AnnotationPoolMemberValues)
	if c.mark != "" {
		next.spoke.Annotations[v1beta1.AnnotationPoolMemberValues] = c.mark
	}
	if err := r.Patch(ctx, next.spoke, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{})); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	next.outdated, next.inPlace = false, nil
	return nil, nil
}

// afterUpdate runs what comes after m was changed in place, unless the rollout that changed it does.
func (r *Reconciler) afterUpdate(ctx context.Context, pool *v1beta1.ClusterPool, m *member) (poolops.State, error) {
	if m.spoke.Annotations[v1beta1.AnnotationPoolMemberUpdated] == "" {
		return poolops.State{Over: true}, nil
	}
	in, err := clusterrollout.InRollout(ctx, r.APIReader, m.spoke)
	if err != nil {
		return poolops.State{}, err
	}
	if in {
		return poolops.State{Says: "in a rollout"}, nil
	}
	is, err := r.operations().AfterUpdate(ctx, pool, m.spoke)
	if !is.Over && is.Says != "" {
		m.message = "updated, but " + is.Says
	}
	return is, err
}

// settled is whether sc is ready, and was looked at since it was last changed.
func settled(sc *v1beta1.SpokeCluster) (bool, string) {
	at, err := time.Parse(time.RFC3339, sc.Annotations[v1beta1.AnnotationPoolMemberChanged])
	if h := sc.Status.Health; err == nil && (h == nil || h.LastPulledAt == nil || h.LastPulledAt.Time.Before(at)) {
		return false, "being updated"
	}
	return ready(sc)
}
