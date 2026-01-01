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
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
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
		if p := l.Items[i].Spec.Pool; p != nil && p.When == string(when) {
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

// drains has the platform run a template before a cluster of tier moves to 2.0.0.
func (w *world) drains(name, tier string) {
	w.Helper()
	w.r.Operations = true
	tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, ClusterSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"tier": tier}},
		Hook: &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Blueprint: "standard", Namespace: "infra", To: ">=2.0.0"}}}
	require.NoError(w, w.Create(context.Background(), tmpl))
}

// upgrades are the Operations for the upgrade of clusters, by cluster.
func (w *world) upgrades() map[string][]*v2alpha1.Operation {
	w.Helper()
	var l v2alpha1.OperationList
	require.NoError(w, w.List(context.Background(), &l, client.InNamespace("infra")))
	out := map[string][]*v2alpha1.Operation{}
	for i := range l.Items {
		if up := l.Items[i].Spec.Upgrade; up != nil {
			out[l.Items[i].Spec.Target.Name] = append(out[l.Items[i].Spec.Target.Name], &l.Items[i])
		}
	}
	return out
}

// lets has op be at the step that lets its cluster go.
func (w *world) lets(op *v2alpha1.Operation) {
	w.Helper()
	op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: op.Spec.Target.Name, Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
		StepStatus: workflowv1alpha1.StepStatus{ID: "s", Name: "upgrade", Type: opoperation.UpgradeStepType, Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}}}
	w.end(op, v2alpha1.OperationPhaseRunning)
}

func (w *world) upgradeHeld(name string) bool {
	return meta.IsStatusConditionTrue(w.get(name).Status.Conditions, opoperation.ConditionUpgradeHeld)
}

func TestAClusterIsMovedOnceItsUpgradesOperationLetsItGo(t *testing.T) {
	w := newWorld(t)
	w.drains("drain", "prod")
	ro := w.begin("r", twoWaves)
	w.pass(ro, 5)
	require.Equal(t, "2 1 1", w.on(), "no template is for the canary")
	ops := w.upgrades()
	require.Len(t, ops, 2)
	require.Equal(t, v1beta1.RolloutClusterWaiting, cluster(ro, "p1").Status)
	require.Equal(t, "waits for Operation infra/"+ops["p1"][0].Name, cluster(ro, "p1").Message)
	require.True(t, w.upgradeHeld("p1"))
	require.Equal(t, "ann", ops["p1"][0].Spec.Upgrade.ChangedBy.User)

	w.late()
	w.pass(ro, 4)
	require.False(t, ro.Over(), "it has as long as it takes")
	require.Nil(t, cluster(ro, "p1").HeldSince)
	require.Equal(t, "2 1 1", w.on())

	w.lets(ops["p1"][0])
	w.pass(ro, 2)
	require.Equal(t, "2 2 1", w.on())
	require.False(t, w.upgradeHeld("p1"))
	w.lets(ops["p2"][0])
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Equal(t, "2 2 2", w.on())
	require.Len(t, w.upgrades()["p1"], 1)
}

// The clusters that moved go back with nothing run, and what comes next starts an Operation of its own.
func TestAnUpgradesOperationThatFailsIsAClusterThatDid(t *testing.T) {
	w := newWorld(t)
	w.drains("drain", "prod")
	ro := w.begin("r", twoWaves)
	w.pass(ro, 5)
	ops := w.upgrades()
	w.lets(ops["p2"][0])
	w.pass(ro, 1)
	w.end(ops["p1"][0], v2alpha1.OperationPhaseFailed)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Contains(t, ro.Status.Message, "p1: Operation infra/"+ops["p1"][0].Name+" did not succeed;")
	require.Equal(t, "1 1 1", w.on())
	require.False(t, w.upgradeHeld("p1"))
	require.Len(t, w.upgrades()["p2"], 1)

	again := w.begin("again", twoWaves)
	w.pass(again, 5)
	require.Len(t, w.upgrades()["p1"], 2)
	require.False(t, again.Over(), again.Status.Message)
}

// What no Operation can start for has the time that a cluster has to move.
func TestAnUpgradeNobodyCanRun(t *testing.T) {
	w := newWorld(t)
	w.drains("drain", "prod")
	w.drains("export", "prod")
	ro := w.begin("r", twoWaves)
	w.pass(ro, 5)
	require.Empty(t, w.upgrades())
	require.Contains(t, cluster(ro, "p1").Message, "drain, export")
	require.NotNil(t, cluster(ro, "p1").HeldSince)

	require.NoError(t, w.Delete(context.Background(), &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "export"}}))
	w.pass(ro, 1)
	require.Len(t, w.upgrades()["p1"], 1)
	require.Nil(t, cluster(ro, "p1").HeldSince, "its Operation has as long as it takes")
}

func TestAnUpgradesOperationWithOperationsOff(t *testing.T) {
	w := newWorld(t)
	w.drains("drain", "prod")
	w.r.Operations = false
	ro := w.begin("r", twoWaves)
	w.until(ro)
	require.Equal(t, "2 2 2", w.on())
	require.Empty(t, w.upgrades())
}

func TestWhatAPoolRunsBeforeAnUpgradeGoesFirst(t *testing.T) {
	w := pooled(t, v1beta1.PoolBeforeUpdate)
	w.drains("drain", "prod")
	ro := w.begin("r", "")
	w.pass(ro, 4)
	require.Empty(t, w.upgrades()["p1"])
	require.Len(t, w.upgrades()["p2"], 1)
	w.end(w.operations(v1beta1.PoolBeforeUpdate)[0], v2alpha1.OperationPhaseSucceeded)
	w.pass(ro, 2)
	require.Len(t, w.upgrades()["p1"], 1)
	require.Equal(t, "2 1 1", w.on())
	w.lets(w.upgrades()["p1"][0])
	w.lets(w.upgrades()["p2"][0])
	w.until(ro)
	require.Equal(t, v1beta1.RolloutSucceeded, ro.Status.Phase, ro.Status.Message)
	require.Len(t, w.operations(v1beta1.PoolBeforeUpdate), 1)
}

// The mark is what the pool runs its own by, once the rollout is over.
func TestAClusterThatNeverMovedHasNothingToRunAfter(t *testing.T) {
	w := pooled(t, v1beta1.PoolAfterUpdate)
	w.drains("drain", "prod")
	ro := w.begin("r", twoWaves)
	w.pass(ro, 5)
	require.True(t, w.upgradeHeld("p1"))
	require.Empty(t, w.get("p1").Annotations)
	w.end(w.upgrades()["p1"][0], v2alpha1.OperationPhaseFailed)
	w.until(ro)
	require.Equal(t, v1beta1.RolloutRolledBack, ro.Status.Phase, ro.Status.Message)
	require.Empty(t, w.get("p1").Annotations)
	require.Empty(t, w.operations(v1beta1.PoolAfterUpdate))

	again := w.begin("again", twoWaves)
	w.pass(again, 5)
	for _, op := range w.upgrades()["p1"] {
		if !op.IsTerminal() {
			w.lets(op)
		}
	}
	w.pass(again, 4)
	require.Len(t, w.operations(v1beta1.PoolAfterUpdate), 1, "it moved this time")
}

func TestEachRolloutRunsWhatAPoolHasBefore(t *testing.T) {
	w := pooled(t, v1beta1.PoolBeforeUpdate)
	w.drains("drain", "prod")
	ro := w.begin("r", twoWaves)
	w.pass(ro, 5)
	w.end(w.operations(v1beta1.PoolBeforeUpdate)[0], v2alpha1.OperationPhaseSucceeded)
	w.pass(ro, 3)
	w.end(w.upgrades()["p1"][0], v2alpha1.OperationPhaseFailed)
	w.pass(ro, 1)
	require.Len(t, w.operations(v1beta1.PoolBeforeUpdate), 1, "one rollout runs it once")
	w.until(ro)

	again := w.begin("again", twoWaves)
	w.pass(again, 5)
	require.Len(t, w.operations(v1beta1.PoolBeforeUpdate), 2)
	require.Len(t, w.upgrades()["p1"], 1, "its upgrade waits for that")
	require.Equal(t, v1beta1.RolloutClusterWaiting, cluster(again, "p1").Status)
}
