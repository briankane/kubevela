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
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	poolmember "github.com/oam-dev/kubevela/pkg/oam/clusterpool"
)

// making is a world where c1, in the pool web, and p1, in none, made themselves with a plane that version 2.0.0 changes, and p2
// was there already.
func making(t *testing.T, in *v1beta1.ClusterPlaneInPlace) *world {
	t.Helper()
	w := newWorld(t)
	ctx := context.Background()
	pool := &v1beta1.ClusterPool{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "web", UID: "web"}}
	require.NoError(t, w.Create(ctx, pool))
	for _, version := range []string{"1.0.0", "2.0.0"} {
		plane := &v1beta1.ClusterPlaneRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eks-v" + version}, Spec: v1beta1.ClusterPlaneRevisionSpec{Version: version, Plane: v1beta1.ClusterPlaneSpec{Stage: v1beta1.ClusterPlaneProvision}}}
		if version == "2.0.0" {
			plane.Spec.Plane.InPlace = in
		}
		require.NoError(t, w.Create(ctx, plane))
		rev := &v1beta1.ClusterBlueprintRevision{}
		require.NoError(t, w.Get(ctx, client.ObjectKey{Namespace: "infra", Name: "standard-v" + version}, rev))
		rev.Spec.Blueprint.Planes = []v1beta1.ClusterBlueprintPlane{{Name: "eks", Ref: v1beta1.BlueprintReference{Name: "eks", Revision: plane.Name}}}
		require.NoError(t, w.Update(ctx, rev))
	}
	for _, name := range []string{"c1", "p1"} {
		w.change(name, func(sc *v1beta1.SpokeCluster) {
			sc.Spec.Mode = v1beta1.SpokeClusterModeProvision
			sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "eks", Stage: v1beta1.ClusterPlaneProvision, Revision: "eks-v1.0.0", Phase: v1beta1.SpokePlaneHealthy}}
			if name == "c1" {
				sc.Labels[v1beta1.LabelClusterPool] = "web"
				sc.OwnerReferences = []metav1.OwnerReference{{APIVersion: "core.oam.dev/v1beta1", Kind: "ClusterPool", Name: "web", UID: "web", Controller: ptr.To(true)}}
			}
		})
	}
	return w
}

// replaces has the pool make name for of, as it does for one that a rollout wants replaced.
func (w *world) replaces(of, name string) {
	w.Helper()
	in := w.get(of).Status.Rollout
	require.NotNil(w, in)
	require.True(w, in.Replace, "%s is not to be replaced", of)
	on := in.To
	if in.PutBack {
		on = in.From
	}
	was := w.get(of)
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name, UID: types.UID(name), Labels: was.Labels, OwnerReferences: was.OwnerReferences,
		Annotations: map[string]string{v1beta1.AnnotationPoolMemberReplaces: of, v1beta1.AnnotationPoolMemberStartsOn: on}}, Spec: was.Spec}
	require.NoError(w, w.Create(context.Background(), sc))
}

// comes has a new cluster come up.
func (w *world) comes(name string) {
	w.Helper()
	w.change(name, func(sc *v1beta1.SpokeCluster) {
		sc.Status.Connection = v1beta1.ConnectionStateConnected
		sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "eks", Stage: v1beta1.ClusterPlaneProvision, Phase: v1beta1.SpokePlaneHealthy,
			Revision: map[string]string{"standard-v1.0.0": "eks-v1.0.0", "standard-v2.0.0": "eks-v2.0.0"}[sc.Assigned()]}}
	})
	w.obey()
}

func (w *world) goes(name string) {
	w.Helper()
	require.NoError(w, w.Delete(context.Background(), w.get(name)))
}

func cluster(ro *v1beta1.ClusterRollout, name string) v1beta1.ClusterRolloutCluster {
	for _, c := range ro.Status.Clusters {
		if c.Name == name {
			return c
		}
	}
	return v1beta1.ClusterRolloutCluster{}
}

func TestAClusterIsReplacedByItsPool(t *testing.T) {
	for name, first := range map[string]bool{"the new one first": false, "the old one first": true} {
		t.Run(name, func(t *testing.T) {
			w := making(t, nil)
			ro := w.begin("r", twoWaves)
			w.pass(ro, 3)
			require.Equal(t, "1 1 1", w.on())
			require.Equal(t, "waiting for its pool to create a new cluster", cluster(ro, "c1").Message)
			require.True(t, w.get("c1").Status.Rollout.Replace)
			if first {
				w.replaces("c1", "c2")
				w.goes("c1")
			} else {
				w.replaces("c1", "c2")
			}
			w.pass(ro, 2)
			got := cluster(ro, "c1")
			require.Equal(t, "c2", got.Replacement)
			require.Contains(t, got.Message, "being created")
			require.Equal(t, types.UID("r"), w.get("c2").Status.Rollout.UID)
			require.Equal(t, v1beta1.RolloutClusterMoving, got.Status)

			w.comes("c2")
			w.until(ro)
			require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
			require.Equal(t, v1beta1.RolloutClusterMoved, cluster(ro, "c1").Status)
			p1, p2 := cluster(ro, "p1"), cluster(ro, "p2")
			require.Equal(t, v1beta1.RolloutClusterPassedOver, p1.Status)
			require.Equal(t, "needs a new cluster: plane eks: an existing cluster can't be moved from 1.0.0 to 2.0.0", p1.Message)
			require.Equal(t, v1beta1.RolloutClusterPassedOver, p2.Status)
			require.Contains(t, p2.Message, "standard-v2.0.0 has Provision planes")
			require.Equal(t, "standard-v1.0.0", w.get("p1").Assigned())
		})
	}
}

// The old cluster stays for as long as what its removal waits for takes, and the rollout doesn't wait for that. It gets no upgrade.
func TestAReplacementWhileTheOldClusterIsHeld(t *testing.T) {
	w := making(t, nil)
	w.drains("drain", "canary")
	w.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Finalizers = []string{v1beta1.SpokeClusterRemovalFinalizer} })
	ro := w.begin("r", twoWaves)
	w.pass(ro, 3)
	w.replaces("c1", "c2")
	w.goes("c1")
	w.pass(ro, 2)
	require.NotNil(t, w.get("c1").DeletionTimestamp)
	require.Equal(t, "c2", cluster(ro, "c1").Replacement)
	w.comes("c2")
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, v1beta1.RolloutClusterMoved, cluster(ro, "c1").Status)
	require.Equal(t, "standard-v1.0.0", w.get("c1").Assigned())
	require.Empty(t, w.upgrades())
}

func TestAClusterThatCanBeUpdatedInPlace(t *testing.T) {
	w := making(t, &v1beta1.ClusterPlaneInPlace{From: "^1.0"})
	ro := w.begin("r", twoWaves)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 1", w.on())
	require.False(t, cluster(ro, "c1").Replace)
}

func TestAPoolThatReplacesOnlyWhatIsDeleted(t *testing.T) {
	w := making(t, nil)
	pool := &v1beta1.ClusterPool{}
	require.NoError(t, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: "web"}, pool))
	pool.Spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{Type: v1beta1.PoolOnDelete}
	require.NoError(t, w.Update(context.Background(), pool))
	ro := w.begin("r", twoWaves)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutClusterPassedOver, cluster(ro, "c1").Status)
	require.Contains(t, cluster(ro, "c1").Message, "Pool web replaces clusters only when they are deleted (OnDelete)")
	require.Nil(t, w.get("c1").Status.Rollout.MovedAt)
}

// One with data on it could never go, so its pool is not asked for another.
func TestAClusterWithDataIsNotReplaced(t *testing.T) {
	for name, tc := range map[string]struct {
		pool     bool
		cluster  string
		replaced bool
	}{"kept": {}, "the pool may lose it": {pool: true, replaced: true}, "the cluster may lose it": {cluster: "true", replaced: true}} {
		t.Run(name, func(t *testing.T) {
			w := making(t, nil)
			ctx := context.Background()
			require.NoError(t, w.Create(ctx, &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "orders"}, Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}))
			sc := w.get("c1")
			sc.Annotations = map[string]string{v1beta1.AnnotationPoolMemberPlaced: "2026-12-29T00:00:00Z", v1beta1.AnnotationDeleteData: tc.cluster}
			require.NoError(t, w.Update(ctx, sc))
			pool := &v1beta1.ClusterPool{}
			require.NoError(t, w.Get(ctx, client.ObjectKey{Namespace: "infra", Name: "web"}, pool))
			pool.Spec.DeleteData = tc.pool
			require.NoError(t, w.Update(ctx, pool))
			ro := w.begin("r", twoWaves)
			w.pass(ro, 3)
			require.Equal(t, tc.replaced, cluster(ro, "c1").Replace)
			if tc.replaced {
				return
			}
			w.until(ro)
			require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
			require.Equal(t, v1beta1.RolloutClusterPassedOver, cluster(ro, "c1").Status)
			require.Contains(t, cluster(ro, "c1").Message, "It is kept for the data on it: shop/orders")
		})
	}
}

// Where the new one is no good, the one it was made for stays after all.
func TestAReplacementIsUndone(t *testing.T) {
	w := making(t, nil)
	w.broken["c2"] = true
	ro := w.begin("r", twoWaves)
	w.pass(ro, 2)
	w.replaces("c1", "c2")
	w.pass(ro, 1)
	w.comes("c2")
	w.pass(ro, 1)
	w.change("c2", func(sc *v1beta1.SpokeCluster) {
		sc.Status.Rollout.MovedAt = &metav1.Time{Time: time.Now().Add(-3 * time.Hour)}
	})
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.False(t, w.get("c1").Status.Rollout.Replace)
	require.True(t, w.get("c1").Status.Rollout.PutBack)
	require.False(t, poolmember.Leaving(w.get("c1")))
	require.True(t, poolmember.Leaving(w.get("c2")))
	require.Empty(t, cluster(ro, "c1").Replacement)
	require.True(t, cluster(ro, "c1").PutBack)
}

// Where the one before has gone, another one is made on the version it had.
func TestAReplacementIsReplacedToUndoIt(t *testing.T) {
	w := making(t, nil)
	ro := w.begin("r", `
- {name: canary, type: roll-clusters, properties: {matchLabels: {tier: canary}}}
- {name: approve, type: suspend}
- {name: undo, type: undo-rollout}`)
	w.pass(ro, 2)
	w.replaces("c1", "c2")
	w.pass(ro, 1)
	w.comes("c2")
	w.goes("c1")
	w.pass(ro, 3)
	require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase, ro.Status.Message)
	w.ask(ro, v1beta1.RolloutResume, "approve")
	w.pass(ro, 3)
	require.True(t, w.get("c2").Status.Rollout.Replace)
	w.replaces("c2", "c3")
	require.Equal(t, "standard-v1.0.0", w.get("c3").Assigned())
	w.pass(ro, 2)
	require.Equal(t, "c3", cluster(ro, "c1").Replacement)
	w.comes("c3")
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.True(t, cluster(ro, "c1").PutBack)
}

// A cluster in no pool that was changed in place can't always go back, and the undo says so.
func TestAnUndoThatNeedsANewCluster(t *testing.T) {
	w := making(t, &v1beta1.ClusterPlaneInPlace{From: "^1.0"})
	ro := w.begin("r", `
- {name: rest, type: roll-clusters, properties: {matchLabels: {tier: prod}}}
- {name: approve, type: suspend}
- {name: undo, type: undo-rollout}`)
	w.pass(ro, 4)
	require.Equal(t, v1beta1.RolloutPaused, ro.Status.Phase, ro.Status.Message)
	w.comes("p1")
	w.ask(ro, v1beta1.RolloutResume, "approve")
	w.until(ro)
	require.Equal(t, v1beta1.RolloutFailed, ro.Status.Phase, ro.Status.Message)
	require.Contains(t, cluster(ro, "p1").Message, "not rolled back: needs a new cluster: plane eks: an existing cluster can't be moved from 2.0.0 to 1.0.0")
	require.Equal(t, "standard-v2.0.0", w.get("p1").Assigned())
}
