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

package clusterblueprint

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// drained is a cluster on version 1.0.0 of a blueprint that has 1.1.0 and 2.0.0 too, and a template for its upgrade to 2.0.0.
func drained(t *testing.T) *env {
	t.Helper()
	e := start(t)
	agent := e.plane("mon", "1.0.0", "", cm("agent", `{"data":{"v":"1"}}`))
	bp := e.blueprint("1.0.0", in("mon", "1.0.0"))
	e.create(agent, bp)
	e.published()
	for _, version := range []string{"1.1.0", "2.0.0", "2.1.0"} {
		e.republish(agent, v1alpha1.AnnotationPlaneVersion, version, func() {
			agent.Spec.Components = e.plane("mon", version, "", cm("agent", `{"data":{"v":"`+version+`"}}`)).Spec.Components
		})
		e.published()
		e.republish(bp, v1alpha1.AnnotationBlueprintVersion, version, func() { bp.Spec.Planes[0].Ref.Revision = "mon-v" + version })
		e.published()
	}
	tmpl := e.exported()
	require.NoError(t, admin.Get(context.Background(), client.ObjectKeyFromObject(tmpl), tmpl))
	tmpl.Spec.Attach.Hook = &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Blueprint: "std", Namespace: e.ns, To: ">=2.0.0"}}
	tmpl.Spec.Workflow.Steps[0].Type = operation.UpgradeStepType
	require.NoError(t, admin.Update(context.Background(), tmpl))
	e.follow("std-v1.0.0")
	e.pass()
	require.Equal(t, "std-v1.0.0", e.spoke().Status.DispatchedRevision)
	return e
}

func upgradesNow(op *v2alpha1.Operation) {
	removing(op)
	op.Status.Workflows[0].Steps[0].Type = operation.UpgradeStepType
}

func (e *env) upgradeHeld() string {
	e.Helper()
	if c := meta.FindStatusCondition(e.spoke().Status.Conditions, tenancy.ConditionUpgradeHeld); c != nil {
		return c.Reason
	}
	return ""
}

func TestAnUpgradeStaysOnItsVersionUntilItsOperationLetsItGo(t *testing.T) {
	e := drained(t)
	since := e.spoke().Status.DispatchedAt
	require.NotNil(t, since)
	e.pass()
	require.Equal(t, since, e.spoke().Status.DispatchedAt)

	named := e.spoke()
	metav1.SetMetaDataAnnotation(&named.ObjectMeta, oam.AnnotationVersionChangedBy, `{"user":"ann"}`)
	require.NoError(t, admin.Update(context.Background(), named))
	e.follow("std-v2.0.0")
	e.pass()
	ops := e.removals()
	require.Len(t, ops, 1)
	up := ops[0].Spec.Upgrade
	require.Equal(t, "ann", up.ChangedBy.User)
	require.Equal(t, "1.0.0 2.0.0 std-v1.0.0 std", up.From+" "+up.To+" "+up.Revision+" "+up.Cluster.Blueprint)
	require.True(t, since.Equal(up.Cluster.Since))
	sc := e.spoke()
	require.Equal(t, "std-v1.0.0", sc.Status.DispatchedRevision)
	require.Equal(t, "1", e.cm("agent").Data["v"])
	require.Equal(t, v1beta1.SpokeProgressing, sc.Status.Health.Status)
	require.Equal(t, "waiting to receive std-v2.0.0: waits for Operation "+e.ns+"/"+ops[0].Name, sc.Status.Health.Message)
	require.Equal(t, tenancy.RemovalWaitingForOperation, e.upgradeHeld())

	e.ends(v2alpha1.OperationPhaseFailed, nil)
	e.pass()
	require.Equal(t, "1", e.cm("agent").Data["v"], "a failed one lets nothing go")
	require.Equal(t, tenancy.RemovalOperationFailed, e.upgradeHeld())
	require.Len(t, e.removals(), 1)

	e.ends(v2alpha1.OperationPhaseRunning, upgradesNow)
	e.pass()
	sc = e.spoke()
	require.Equal(t, "std-v2.0.0", sc.Status.DispatchedRevision)
	require.Equal(t, "2.0.0", e.cm("agent").Data["v"])
	require.Empty(t, e.upgradeHeld())
	require.Nil(t, e.removals()[0].Status.Request, "it has steps to run yet")
	require.Equal(t, v1beta1.SpokeHealthy, sc.Status.Health.Status)

	e.follow("std-v2.1.0")
	e.pass()
	require.Nil(t, e.removals()[0].Status.Request)
	require.Len(t, e.removals(), 1)
	require.Equal(t, "2.0.0", e.cm("agent").Data["v"])
	require.Contains(t, e.spoke().Status.Health.Message, ops[0].Name+", of its upgrade to 2.0.0")
	e.ends(v2alpha1.OperationPhaseSucceeded, nil)
	e.pass()
	require.Len(t, e.removals(), 2)
	require.Equal(t, "2.0.0", e.cm("agent").Data["v"])
}

func TestAnUpgradeThatNothingHolds(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(e *env)
		to     string
	}{
		"no-template-for-it": {func(*env) {}, "1.1.0"},
		"turned-off":         {func(e *env) { e.r.Operations = false }, "2.0.0"},
		"skipped": {func(e *env) {
			e.follow("std-v2.0.0")
			e.once()
			e.ends(v2alpha1.OperationPhaseFailed, skipped)
		}, "2.0.0"},
	} {
		t.Run(name, func(t *testing.T) {
			e := drained(t)
			tc.change(e)
			e.follow("std-v" + tc.to)
			e.pass()
			require.Equal(t, tc.to, e.cm("agent").Data["v"])
			require.Empty(t, e.upgradeHeld())
		})
	}
}

// Whoever has the cluster stay where it is has the Operation end, and the same upgrade later has one of its own.
func TestAnUpgradeTakenBack(t *testing.T) {
	e := drained(t)
	e.follow("std-v2.0.0")
	e.once()
	e.follow("std-v1.0.0")
	e.pass()
	op := e.removals()[0]
	require.Equal(t, v2alpha1.OperationActionTerminate, op.Status.Request.Action)
	require.Empty(t, e.upgradeHeld())
	require.Equal(t, v1beta1.SpokeHealthy, e.spoke().Status.Health.Status)

	e.ends(v2alpha1.OperationPhaseCancelled, nil)
	e.follow("std-v2.0.0")
	e.pass()
	require.Len(t, e.removals(), 2)
	require.Equal(t, "1", e.cm("agent").Data["v"])
}

func TestAClusterThatIsDeletedIsNotUpgraded(t *testing.T) {
	e := drained(t)
	e.follow("std-v2.0.0")
	e.once()
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.once()
	require.True(t, e.isGone())
	require.Equal(t, v2alpha1.OperationActionTerminate, e.removals()[0].Status.Request.Action)
}

// What a rollout moved, or puts back, was held by the rollout, if by anything.
func TestARolloutHoldsItsOwnClusters(t *testing.T) {
	e := drained(t)
	e.follow("")
	e.assign("std-v2.0.0")
	now := metav1.Now()
	sc := e.spoke()
	sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "r", UID: "r", From: "std-v1.0.0", To: "std-v2.0.0", MovedAt: &now}
	require.NoError(t, e.Status().Update(context.Background(), sc))
	e.pass()
	require.Empty(t, e.removals())
	require.Equal(t, "2.0.0", e.cm("agent").Data["v"])
}

// The Operation of a cluster that waits its turn in a rollout runs for as long as the rollout does.
func TestARolloutThatIsOverEndsWhatItStarted(t *testing.T) {
	e := drained(t)
	ctx := context.Background()
	e.follow("")
	e.assign("std-v1.0.0")
	ro := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "r"}, Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "std"}, Invoker: &v1beta1.ClusterRolloutInvoker{User: "ann"}}}
	e.create(ro)
	sc := e.spoke()
	sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "r", UID: ro.UID, From: "std-v1.0.0", To: "std-v2.0.0"}
	sc.Status.Conditions = append(sc.Status.Conditions, metav1.Condition{Type: tenancy.ConditionUpgradeHeld, Status: metav1.ConditionTrue, Reason: tenancy.RemovalWaitingForOperation, LastTransitionTime: metav1.Now()})
	require.NoError(t, e.Status().Update(ctx, sc))
	op := operation.NewUpgrade("export-"+e.ns, sc, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: e.ns},
		v2alpha1.OperationUpgraded{UID: sc.UID, Namespace: e.ns, From: "1.0.0", To: "2.0.0", Revision: "std-v1.0.0", Cluster: &v2alpha1.OperationUpgradedCluster{Blueprint: "std"}}, nil)
	e.create(op)
	e.once()
	require.Nil(t, e.removals()[0].Status.Request)
	require.NotEmpty(t, e.upgradeHeld())
	require.Equal(t, "std-v1.0.0", e.spoke().Status.DispatchedRevision)

	was := ro.DeepCopy()
	// One that started it, and goes on, still has the cluster, and won't move it.
	whole := ro.DeepCopy()
	whole.ObjectMeta = metav1.ObjectMeta{Namespace: e.ns, Name: "whole"}
	e.create(whole)
	ro.Status.Parent = &v1beta1.ClusterRolloutParent{Name: "whole", UID: whole.UID}
	ro.Status.Phase = v1beta1.RolloutFailed
	ro.Status.Clusters = []v1beta1.ClusterRolloutCluster{{Name: e.ns, UID: sc.UID, To: "std-v2.0.0", Status: v1beta1.RolloutClusterWaiting}}
	require.NoError(t, e.Status().Update(ctx, ro))
	require.True(t, ends.Update(event.UpdateEvent{ObjectOld: was, ObjectNew: ro}))
	require.False(t, ends.Update(event.UpdateEvent{ObjectOld: ro, ObjectNew: ro}))
	require.Equal(t, types.NamespacedName{Namespace: e.ns, Name: e.ns}, rolledOut(ctx, ro)[0].NamespacedName)
	e.once()
	require.Equal(t, v2alpha1.OperationActionTerminate, e.removals()[0].Status.Request.Action)
	require.Empty(t, e.upgradeHeld())
}
