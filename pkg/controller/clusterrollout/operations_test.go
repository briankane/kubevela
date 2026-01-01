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

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// pooled has p1 be in a pool that runs a template at each of when.
func pooled(t *testing.T, when ...v1beta1.ClusterPoolOperationWhen) *world {
	t.Helper()
	w := newWorld(t)
	pool := &v1beta1.ClusterPool{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "web", UID: "web"}}
	for _, at := range when {
		pool.Spec.Operations = append(pool.Spec.Operations, v1beta1.ClusterPoolOperation{When: at, Template: "run", ServiceAccountName: "ops"})
	}
	require.NoError(t, w.Create(context.Background(), pool))
	w.change("p1", func(sc *v1beta1.SpokeCluster) {
		sc.Labels[v1beta1.LabelClusterPool] = "web"
		sc.OwnerReferences = []metav1.OwnerReference{{APIVersion: "core.oam.dev/v1beta1", Kind: "ClusterPool", Name: "web", UID: "web", Controller: ptr.To(true)}}
	})
	return w
}

// operations are those started at when, oldest first.
func (w *world) operations(when v1beta1.ClusterPoolOperationWhen) (out []*v2alpha1.Operation) {
	w.Helper()
	var l v2alpha1.OperationList
	require.NoError(w, w.List(context.Background(), &l, client.InNamespace("infra")))
	for i := range l.Items {
		if l.Items[i].Spec.Pool.When == string(when) {
			out = append(out, &l.Items[i])
		}
	}
	return out
}

func (w *world) end(op *v2alpha1.Operation, phase v2alpha1.OperationPhase) {
	w.Helper()
	op.Status.Phase = phase
	require.NoError(w, w.Status().Update(context.Background(), op))
}

func TestAClusterIsMovedOnceWhatItsPoolRunsBeforeIsOver(t *testing.T) {
	w := pooled(t, v1beta1.PoolBeforeUpdate)
	ro := w.begin("r", "")
	w.pass(ro, 6)
	require.Equal(t, "2 1 2", w.on())
	started := w.operations(v1beta1.PoolBeforeUpdate)
	require.Len(t, started, 1)
	require.Equal(t, []string{"p1"}, started[0].Spec.Clusters)
	require.Equal(t, "system:serviceaccount:infra:ops", w.wrote[started[0].Name])
	require.Equal(t, v1beta1.RolloutClusterWaiting, cluster(ro, "p1").Status)
	require.Equal(t, "waiting for Operation "+started[0].Name, cluster(ro, "p1").Message)

	w.end(started[0], v2alpha1.OperationPhaseFailed)
	w.late()
	w.pass(ro, 4)
	require.False(t, ro.Over(), "it has as long as it takes")
	require.Nil(t, cluster(ro, "p1").HeldSince)
	require.Equal(t, "2 1 2", w.on())
	require.Equal(t, "Operation "+started[0].Name+" failed", cluster(ro, "p1").Message)

	started = w.operations(v1beta1.PoolBeforeUpdate)
	w.end(started[0], v2alpha1.OperationPhaseSucceeded)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 2", w.on())
	require.Len(t, w.operations(v1beta1.PoolBeforeUpdate), 1)
	require.Empty(t, w.get("p1").Annotations)
}

func TestAClusterIsDoneOnceWhatItsPoolRunsAfterIsOver(t *testing.T) {
	w := pooled(t, v1beta1.PoolAfterUpdate)
	ro := w.begin("r", "")
	w.pass(ro, 6)
	require.Equal(t, "2 2 2", w.on())
	require.False(t, ro.Over())
	started := w.operations(v1beta1.PoolAfterUpdate)
	require.Len(t, started, 1)
	require.Equal(t, v1beta1.RolloutClusterMoving, cluster(ro, "p1").Status)
	require.Equal(t, "waiting for Operation "+started[0].Name, cluster(ro, "p1").Message)
	w.end(started[0], v2alpha1.OperationPhaseSucceeded)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Empty(t, w.get("p1").Annotations)
}

func TestWhatFailsAfterAnUpdateIsUndoneWithNothingRun(t *testing.T) {
	w := pooled(t, v1beta1.PoolBeforeUpdate, v1beta1.PoolAfterUpdate)
	ro := w.begin("r", twoWaves)
	w.pass(ro, 5)
	w.end(w.operations(v1beta1.PoolBeforeUpdate)[0], v2alpha1.OperationPhaseSucceeded)
	w.pass(ro, 4)
	after := w.operations(v1beta1.PoolAfterUpdate)
	require.Len(t, after, 1)
	w.end(after[0], v2alpha1.OperationPhaseFailed)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Contains(t, ro.Status.Message, "p1: Operation "+after[0].Name+" failed")
	require.Equal(t, "1 1 1", w.on())
	require.Len(t, w.operations(v1beta1.PoolBeforeUpdate), 1)
	require.Len(t, w.operations(v1beta1.PoolAfterUpdate), 1)
	require.Empty(t, w.get("p1").Annotations)
}
