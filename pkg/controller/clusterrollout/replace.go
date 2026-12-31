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

package clusterrollout

import (
	"fmt"
	"time"

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/clusterplane"
	poolmember "github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/rolloutqueue"
)

// uidOf is the UID of the cluster that stands for c now.
func uidOf(c *v1beta1.ClusterRolloutCluster) types.UID {
	if c.Replacement != "" {
		return c.ReplacementUID
	}
	return c.UID
}

// standIns puts the cluster that stands for each replaced one of ro in live under the name of the one it replaced, and notes
// those that have none yet.
func (f *fleet) standIns(live map[string]*v1beta1.SpokeCluster) error {
	f.awaits = map[string]bool{}
	made := map[string]*v1beta1.SpokeCluster{}
	for _, sc := range live {
		if of := sc.Annotations[v1beta1.AnnotationPoolMemberReplaces]; of != "" && !poolmember.Leaving(sc) {
			made[of] = sc
		}
	}
	for i := range f.ro.Status.Clusters {
		c := &f.ro.Status.Clusters[i]
		for {
			last := c.Name
			if c.Replacement != "" {
				last = c.Replacement
			}
			sc := live[last]
			if sc != nil && sc.UID != uidOf(c) {
				sc = nil
			}
			if sc != nil && f.mine(sc) && rolloutqueue.Replaced(sc) {
				in := sc.Status.Rollout
				c.Replace, c.From, c.MovedAt, c.PutBack = true, in.From, in.MovedAt, in.PutBack
			} else if sc != nil || !c.Replace {
				if c.Replacement != "" {
					live[c.Name] = sc
				}
				break
			}
			next := made[last]
			if next == nil {
				next = made[c.Name]
			}
			if next == nil || next.Name == last || !f.mine(next) && next.Status.Rollout != nil {
				f.awaits[c.Name] = true
				live[c.Name] = sc
				break
			}
			if !f.mine(next) {
				err := f.mark(next, &v1beta1.SpokeClusterRollout{Name: f.ro.Name, UID: f.ro.UID, Step: c.Step, From: c.From, To: c.To,
					MovedAt: ptr.To(metav1.Now()), PutBack: c.PutBack, BreakRequirements: f.ro.Spec.BreakRequirements})
				if kerrors.IsConflict(err) || kerrors.IsNotFound(err) {
					f.awaits[c.Name] = true
					live[c.Name] = sc
					break
				}
				if err != nil {
					return err
				}
			}
			c.Replacement, c.ReplacementUID, c.HealthySince = next.Name, next.UID, nil
		}
	}
	return nil
}

// needsNew says why it takes a new cluster to have sc on revision, or "". pool is the one that would make it, or "" where none
// does.
func (f *fleet) needsNew(sc *v1beta1.SpokeCluster, revision string, requires map[string]any) (why, pool string, err error) {
	why, err = clusterplane.NeedsNew(f.ctx, f.APIReader, sc, revision, f.all.Uses(sc.Spec.Shared, sc.Status.Shared), requires)
	if err != nil || why == "" {
		return "", "", err
	}
	why = "needs a new cluster: " + why
	of := &v1beta1.ClusterPool{}
	name := sc.Labels[v1beta1.LabelClusterPool]
	if name == "" {
		return why, "", nil
	}
	if err := f.APIReader.Get(f.ctx, client.ObjectKey{Namespace: sc.Namespace, Name: name}, of); err != nil {
		return why, "", client.IgnoreNotFound(err)
	}
	if of.DeletionTimestamp != nil || !metav1.IsControlledBy(sc, of) {
		return why, "", nil
	}
	if u := of.Spec.UpdateStrategy; u != nil && u.Type == v1beta1.PoolOnDelete {
		return fmt.Sprintf("%s. Pool %s replaces clusters only when they are deleted (OnDelete)", why, name), "", nil
	}
	// Its pool would keep it beside the new one, which nothing would then make room for.
	if !of.Spec.DeleteData {
		if data := clusterdata.Kept(f.ctx, f.Client, clusterdata.AtStake([]*v1beta1.SpokeCluster{sc})); len(data) > 0 {
			return why + ". It is kept for the data on it: " + data[0].What(), "", nil
		}
	}
	return why, name, nil
}

// replace has the pool of sc, which stands for c, make a new cluster for it.
func (f *fleet) replace(c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster, step string, back bool) error {
	was, now := sc.DeepCopy(), metav1.Now()
	in := sc.Status.Rollout
	in.Step, in.MovedAt, in.PutBack, in.Replace = step, &now, back, true
	if err := clusterrequires.PatchStatus(f.ctx, f.Client, sc, was, true); err != nil {
		return err
	}
	c.Replace, c.MovedAt, c.PutBack = true, &now, back
	f.awaits[c.Name] = true
	return nil
}

// restore has the cluster that c was at first stand for it again, where it is still there, and the new one go. sc is what stands
// for c now. It returns nil where that can't be.
func (f *fleet) restore(c *v1beta1.ClusterRolloutCluster, sc *v1beta1.SpokeCluster) (*v1beta1.SpokeCluster, error) {
	first := &v1beta1.SpokeCluster{}
	if err := f.APIReader.Get(f.ctx, client.ObjectKey{Namespace: f.ro.Namespace, Name: c.Name}, first); err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	if first.UID != c.UID || poolmember.Leaving(first) || !f.mine(first) || first.Assigned() != c.From {
		return nil, nil
	}
	if in := first.Status.Rollout; in.Replace || !in.PutBack {
		was, now := first.DeepCopy(), metav1.Now()
		in.MovedAt, in.PutBack, in.Replace = &now, true, false
		if err := clusterrequires.PatchStatus(f.ctx, f.Client, first, was, true); err != nil {
			return nil, err
		}
	}
	if c.Replacement != "" && sc != nil && sc.Name == c.Replacement {
		if err := client.IgnoreNotFound(poolmember.Leave(f.ctx, f.Client, sc)); err != nil {
			return nil, err
		}
	}
	c.Replace, c.Replacement, c.ReplacementUID, c.HealthySince = false, "", "", nil
	delete(f.awaits, c.Name)
	return first, nil
}

// await waits for the pool of c to make a new cluster for it.
func (w *wave) await(c *v1beta1.ClusterRolloutCluster) {
	why := "waiting for its pool to create a new cluster"
	if c.MovedAt != nil && time.Since(c.MovedAt.Time) > w.Timeout {
		w.bad(c, fmt.Sprintf("timed out after %s: %s", w.Timeout, why))
		return
	}
	c.Status, c.Message = v1beta1.RolloutClusterMoving, why
	w.waiting = append(w.waiting, c.Name+": "+why)
}
