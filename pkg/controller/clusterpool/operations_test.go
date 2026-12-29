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
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// runs has the pool run a template at each of when.
func runs(when ...v1beta1.ClusterPoolOperationWhen) func(p *v1beta1.ClusterPool) {
	return func(p *v1beta1.ClusterPool) {
		p.Spec.Operations = nil
		for _, at := range when {
			p.Spec.Operations = append(p.Spec.Operations, v1beta1.ClusterPoolOperation{When: at, Template: "run", ServiceAccountName: "ops"})
		}
	}
}

// operations are those started at when, by the cluster each is for.
func (w *world) operations(when v1beta1.ClusterPoolOperationWhen) map[string][]*v2alpha1.Operation {
	w.Helper()
	var l v2alpha1.OperationList
	require.NoError(w, w.Client.List(context.Background(), &l))
	out := map[string][]*v2alpha1.Operation{}
	for i := range l.Items {
		if op := &l.Items[i]; op.Spec.Pool.When == string(when) {
			out[op.Spec.Pool.Cluster] = append(out[op.Spec.Pool.Cluster], op)
		}
	}
	return out
}

// end has every Operation at when that runs end in phase, and says how many did.
func (w *world) end(when v1beta1.ClusterPoolOperationWhen, phase v2alpha1.OperationPhase) (n int) {
	w.Helper()
	for _, all := range w.operations(when) {
		for _, op := range all {
			if !op.IsTerminal() {
				op.Status.Phase = phase
				require.NoError(w, w.Status().Update(context.Background(), op))
				n++
			}
		}
	}
	return n
}

func (w *world) skip(op *v2alpha1.Operation) {
	w.Helper()
	op.Status.Skipped = &v2alpha1.OperationSkipped{By: "ann", Time: metav1.Now()}
	require.NoError(w, w.Status().Update(context.Background(), op))
}

func (w *world) message(name string) string {
	w.Helper()
	for _, m := range w.pool().Status.Members {
		if m.Name == name {
			return string(m.Phase) + ": " + m.Message
		}
	}
	return "gone"
}

func TestAMemberIsOpenedOnceItsOperationsAreOver(t *testing.T) {
	w := newWorld(t, runs(v1beta1.PoolJoin))
	w.turn(8)
	require.Equal(t, "2 wanted, 2 there, 0 ready", w.counts())
	require.Zero(t, w.where())
	require.Len(t, w.operations(v1beta1.PoolJoin), 2)
	first := w.names()[0]
	require.Contains(t, w.message(first), "Joining: waiting for Operation "+first+"-run-")
	require.Equal(t, 2, w.end(v1beta1.PoolJoin, v2alpha1.OperationPhaseSucceeded))
	w.turn(4)
	require.Equal(t, "2 wanted, 2 there, 2 ready", w.counts())
	require.Equal(t, 2, w.where())
}

func TestNoMemberGoesForOneWhoseOperationFailed(t *testing.T) {
	w := newWorld(t, nil)
	w.turn(8)
	was := w.names()
	w.edit(runs(v1beta1.PoolJoin))
	w.turn(3)
	require.Empty(t, w.operations(v1beta1.PoolJoin), "those there are in use already")
	w.edit(version("standard-v1.1.0"))
	w.turn(8)
	require.Equal(t, 1, w.end(v1beta1.PoolJoin, v2alpha1.OperationPhaseFailed))
	w.turn(8)
	require.Len(t, w.names(), 3)
	require.Subset(t, w.names(), was)
	for w.end(v1beta1.PoolJoin, v2alpha1.OperationPhaseSucceeded); ; {
		for _, all := range w.operations(v1beta1.PoolJoin) {
			if op := all[0]; !op.LetsGo() && op.IsTerminal() {
				w.skip(op)
			}
		}
		w.turn(20)
		if w.end(v1beta1.PoolJoin, v2alpha1.OperationPhaseSucceeded) == 0 {
			break
		}
	}
	require.Len(t, w.names(), 2)
	require.NotSubset(t, was, w.names()[:1])
}

func TestAMemberThatIsToGoStaysOpenUntilItsOperationsAreOver(t *testing.T) {
	w := newWorld(t, runs(v1beta1.PoolBeforeRemove))
	w.turn(8)
	w.resize(1)
	w.turn(6)
	require.Equal(t, "1 wanted, 2 there, 2 ready", w.counts())
	require.Equal(t, 2, w.where())
	started := w.operations(v1beta1.PoolBeforeRemove)
	require.Len(t, started, 1, "only the one that goes")
	require.Equal(t, 1, w.end(v1beta1.PoolBeforeRemove, v2alpha1.OperationPhaseFailed))
	w.turn(6)
	require.Equal(t, 2, w.where())
	for name, ops := range started {
		require.Equal(t, "Ready: to be removed, but Operation "+ops[0].Name+" failed", w.message(name))
		w.skip(w.operations(v1beta1.PoolBeforeRemove)[name][0])
		w.turn(8)
		require.NotContains(t, w.names(), name)
	}
	require.Equal(t, "1 wanted, 1 there, 1 ready", w.counts())
	require.Len(t, w.operations(v1beta1.PoolBeforeRemove), 1)
}

func TestAMemberThatIsToStayAfterAllDoes(t *testing.T) {
	w := newWorld(t, runs(v1beta1.PoolBeforeRemove))
	w.turn(8)
	was := w.names()
	w.resize(1)
	w.turn(3)
	w.resize(2)
	w.turn(3)
	w.end(v1beta1.PoolBeforeRemove, v2alpha1.OperationPhaseSucceeded)
	w.turn(6)
	require.Equal(t, was, w.names())
	require.Equal(t, 2, w.where())
	for _, n := range was {
		require.Equal(t, "Ready: ", w.message(n))
		require.Empty(t, w.spoke(n).Annotations[v1beta1.AnnotationPoolMemberGoing])
	}
	w.time = w.time.Add(1)
	w.resize(1)
	w.turn(3)
	n := 0
	for _, all := range w.operations(v1beta1.PoolBeforeRemove) {
		n += len(all)
	}
	require.Equal(t, 2, n, "it is another time")
}

func TestOnlyAsManyWaitToGoAsAreToGo(t *testing.T) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(4)); runs(v1beta1.PoolBeforeRemove)(p) })
	w.turn(12)
	w.resize(2)
	w.turn(4)
	require.Len(t, w.operations(v1beta1.PoolBeforeRemove), 2)
	w.resize(3)
	w.turn(4)
	marked := slices.DeleteFunc(w.names(), func(n string) bool { return w.spoke(n).Annotations[v1beta1.AnnotationPoolMemberGoing] == "" })
	require.Len(t, marked, 1)
	w.end(v1beta1.PoolBeforeRemove, v2alpha1.OperationPhaseSucceeded)
	w.turn(8)
	require.Len(t, w.names(), 3)
	require.NotContains(t, w.names(), marked[0])
}

func TestAMemberWithDataHasNothingRunBeforeItIsToGo(t *testing.T) {
	w := newWorld(t, runs(v1beta1.PoolBeforeRemove))
	w.turn(8)
	w.data = map[string]bool{w.names()[0]: true, w.names()[1]: true}
	w.resize(1)
	w.turn(4)
	require.Empty(t, w.operations(v1beta1.PoolBeforeRemove))
	w.data = nil
	w.turn(3)
	started := w.operations(v1beta1.PoolBeforeRemove)
	require.Len(t, started, 1)
	for name := range started {
		// The Operation leaves a claim behind.
		w.data = map[string]bool{name: true}
	}
	w.end(v1beta1.PoolBeforeRemove, v2alpha1.OperationPhaseSucceeded)
	w.turn(1)
	for name := range started {
		require.Contains(t, w.names(), name)
		require.Empty(t, w.spoke(name).Annotations[v1beta1.AnnotationPoolMemberLeaving])
	}
}

func TestAReplacedMemberWaitsAndSoDoesTheNext(t *testing.T) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(3)); runs(v1beta1.PoolBeforeRemove)(p) })
	w.turn(12)
	w.edit(version("standard-v1.1.0"))
	w.turn(20)
	require.Len(t, w.names(), 4, "one more than the size, as maxSurge says")
	require.Len(t, w.operations(v1beta1.PoolBeforeRemove), 1)
	for range 3 {
		require.Equal(t, 1, w.end(v1beta1.PoolBeforeRemove, v2alpha1.OperationPhaseSucceeded))
		w.turn(20)
	}
	require.Zero(t, w.end(v1beta1.PoolBeforeRemove, v2alpha1.OperationPhaseSucceeded))
	require.Equal(t, "3 wanted, 3 there, 3 ready", w.counts())
	require.Len(t, w.operations(v1beta1.PoolBeforeRemove), 3)
}

func TestADeletedPoolRunsThemOnEveryMemberThatWasInUse(t *testing.T) {
	w := newWorld(t, runs(v1beta1.PoolBeforeRemove))
	w.turn(8)
	w.stuck = true
	w.resize(3)
	w.turn(2)
	require.Len(t, w.names(), 3)
	require.NoError(t, w.Client.Delete(context.Background(), w.pool()))
	w.turn(6)
	require.Len(t, w.names(), 2, "nothing was ever on the third")
	require.Len(t, w.operations(v1beta1.PoolBeforeRemove), 2)
	require.Equal(t, 2, w.end(v1beta1.PoolBeforeRemove, v2alpha1.OperationPhaseSucceeded))
	w.turn(8)
	require.Empty(t, w.spokes())
}

func TestTheOneThatWasPickedStaysPicked(t *testing.T) {
	w := newWorld(t, runs(v1beta1.PoolBeforeRemove))
	w.turn(8)
	w.resize(1)
	w.turn(3)
	started := w.operations(v1beta1.PoolBeforeRemove)
	require.Len(t, started, 1)
	w.down = func(sc *v1beta1.SpokeCluster) bool { return started[sc.Name] == nil }
	w.turn(4)
	require.Len(t, w.operations(v1beta1.PoolBeforeRemove), 1, "one that is not ready would have gone first")
	w.end(v1beta1.PoolBeforeRemove, v2alpha1.OperationPhaseSucceeded)
	w.turn(8)
	for name := range started {
		require.NotContains(t, w.names(), name)
	}
}

func TestAMemberIsNotChangedUntilWhatComesBeforeIsOver(t *testing.T) {
	w := growing(t, runs(v1beta1.PoolBeforeUpdate))
	w.edit(asks("3", "10.0.0.0/16", "info"))
	w.turn(4)
	require.Zero(t, w.having(`"nodes":"3"`))
	started := w.operations(v1beta1.PoolBeforeUpdate)
	require.Len(t, started, 1, "one after the other")
	require.Equal(t, 1, w.end(v1beta1.PoolBeforeUpdate, v2alpha1.OperationPhaseFailed))
	w.turn(3)
	require.Zero(t, w.having(`"nodes":"3"`))
	for name, ops := range started {
		require.Equal(t, "Ready: to be updated, but Operation "+ops[0].Name+" failed", w.message(name))
		w.skip(w.operations(v1beta1.PoolBeforeUpdate)[name][0])
	}
	w.turn(4)
	require.Equal(t, 1, w.having(`"nodes":"3"`))
	require.Equal(t, 1, w.end(v1beta1.PoolBeforeUpdate, v2alpha1.OperationPhaseSucceeded))
	w.watch(10, w.updated(2))
	require.Equal(t, 2, w.having(`"nodes":"3"`))
	for _, sc := range w.spokes() {
		require.NotContains(t, sc.Annotations, v1beta1.AnnotationPoolMemberUpdating)
	}

	// What ran the last time it was changed to this is not of this time.
	w.edit(asks("1", "10.0.0.0/16", "info"))
	for range 2 {
		w.turn(4)
		require.Equal(t, 1, w.end(v1beta1.PoolBeforeUpdate, v2alpha1.OperationPhaseSucceeded))
	}
	w.turn(4)
	w.edit(asks("3", "10.0.0.0/16", "info"))
	w.turn(4)
	require.Zero(t, w.having(`"nodes":"3"`))
	require.Equal(t, 1, w.end(v1beta1.PoolBeforeUpdate, v2alpha1.OperationPhaseSucceeded))
}

func TestTheNextIsChangedOnceWhatComesAfterIsOver(t *testing.T) {
	w := growing(t, nil)
	w.edit(asks("2", "10.0.0.0/16", "info"))
	w.watch(10, w.updated(2))
	w.edit(runs(v1beta1.PoolAfterUpdate))
	w.turn(4)
	require.Empty(t, w.operations(v1beta1.PoolAfterUpdate), "those there were changed before it was added")
	w.edit(asks("3", "10.0.0.0/16", "info"))
	w.turn(6)
	require.Equal(t, 1, w.having(`"nodes":"3"`))
	started := w.operations(v1beta1.PoolAfterUpdate)
	require.Len(t, started, 1)
	for name, ops := range started {
		require.Equal(t, "Ready: updated, but waiting for Operation "+ops[0].Name, w.message(name))
	}
	for range 2 {
		require.Equal(t, 1, w.end(v1beta1.PoolAfterUpdate, v2alpha1.OperationPhaseSucceeded))
		w.turn(6)
	}
	require.Equal(t, 2, w.having(`"nodes":"3"`))
	require.Zero(t, w.end(v1beta1.PoolAfterUpdate, v2alpha1.OperationPhaseSucceeded))
	require.Empty(t, w.pool().Status.Message)
}
