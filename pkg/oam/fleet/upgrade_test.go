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
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func on(revision string) *v1beta1.SpokeCluster {
	return &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu", UID: "live"},
		Spec:   v1beta1.SpokeClusterSpec{BlueprintRef: &v1beta1.BlueprintReference{Name: "std"}},
		Status: v1beta1.SpokeClusterStatus{Connection: v1beta1.ConnectionStateConnected, DispatchedRevision: revision}}
}

func upgrading() *v2alpha1.OperationTemplate {
	return &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "drain"}, Spec: v2alpha1.OperationTemplateSpec{
		Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, Hook: &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Blueprint: "std", Namespace: "infra", To: ">=2.0.0"}}}}}
}

// reached has op be at its upgrade-target step.
func reached(op *v2alpha1.Operation) {
	op.Status.Phase = v2alpha1.OperationPhaseRunning
	op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: "eu", Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
		StepStatus: workflowv1alpha1.StepStatus{ID: "s", Name: "upgrade", Type: operation.UpgradeStepType, Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}}}
}

func TestWhatTheUpgradeOfAClusterWaitsFor(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		from, to string
		change   func(sc *v1beta1.SpokeCluster)
		reason   string
		starts   bool
	}{
		"a later version":            {from: "std-v1.0.0", to: "std-v2.0.0", reason: tenancy.RemovalWaitingForOperation, starts: true},
		"one no template is for":     {from: "std-v1.0.0", to: "std-v1.1.0"},
		"an earlier one":             {from: "std-v3.0.0", to: "std-v2.0.0"},
		"the one it is on":           {from: "std-v2.0.0", to: "std-v2.0.0"},
		"its first":                  {to: "std-v2.0.0"},
		"another blueprint's before": {from: "edge-v1.0.0", to: "std-v2.0.0"},
		"while it is not connected": {from: "std-v1.0.0", to: "std-v2.0.0", reason: tenancy.RemovalWaitingForOthers,
			change: func(sc *v1beta1.SpokeCluster) { sc.Status.Connection = v1beta1.ConnectionStateDisconnected }},
		"not connected, and no template is for it": {from: "std-v1.0.0", to: "std-v1.1.0",
			change: func(sc *v1beta1.SpokeCluster) { sc.Status.Connection = v1beta1.ConnectionStateDisconnected }},
	} {
		t.Run(name, func(t *testing.T) {
			sc := on(tc.from)
			if tc.change != nil {
				tc.change(sc)
			}
			cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(sc, upgrading()).WithStatusSubresource(sc).Build()
			hold, err := HoldUpgrade(ctx, cli, sc, tc.to, nil)
			require.NoError(t, err)
			require.Equal(t, tc.reason != "", hold.Held, hold.Message)
			if tc.reason != "" {
				require.Equal(t, tc.reason, hold.Reason)
			}
			var ops v2alpha1.OperationList
			require.NoError(t, cli.List(ctx, &ops))
			require.Equal(t, tc.starts, len(ops.Items) == 1)

			require.NoError(t, SayUpgrade(ctx, cli, sc, hold))
			require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(sc), sc))
			require.Equal(t, hold.Held, meta.IsStatusConditionTrue(sc.Status.Conditions, operation.ConditionUpgradeHeld))
		})
	}
}

// The next upgrade waits for what the last one has still to run on the version it brought, and the last runs on through it.
func TestAnUpgradeWaitsForTheOneBeforeIt(t *testing.T) {
	ctx := context.Background()
	sc := on("std-v1.0.0")
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(sc, upgrading()).WithStatusSubresource(sc, &v2alpha1.Operation{}).Build()
	_, err := HoldUpgrade(ctx, cli, sc, "std-v2.0.0", nil)
	require.NoError(t, err)
	op := func() *v2alpha1.Operation {
		var ops v2alpha1.OperationList
		require.NoError(t, cli.List(ctx, &ops))
		require.Len(t, ops.Items, 1)
		return &ops.Items[0]
	}
	last := op()
	reached(last)
	require.NoError(t, cli.Status().Update(ctx, last))
	hold, err := HoldUpgrade(ctx, cli, sc, "std-v2.0.0", nil)
	require.NoError(t, err)
	require.False(t, hold.Held)

	sc.Status.DispatchedRevision = "std-v2.0.0"
	hold, err = HoldUpgrade(ctx, cli, sc, "std-v2.1.0", nil)
	require.NoError(t, err)
	require.True(t, hold.Held)
	require.Equal(t, "waits for Operation infra/"+last.Name+", of its upgrade to 2.0.0", hold.Message)
	require.NoError(t, EndUpgrades(ctx, cli, sc, "std-v2.0.0", "std-v2.1.0"))
	require.Nil(t, op().Status.Request)
	hold, err = HoldUpgrade(ctx, cli, sc, "std-v1.0.0", nil)
	require.NoError(t, err)
	require.False(t, hold.Held, "going back waits for nothing")

	require.NoError(t, EndUpgrades(ctx, cli, sc, "std-v1.0.0", ""))
	require.Equal(t, v2alpha1.OperationActionTerminate, op().Status.Request.Action)
	require.Equal(t, "SpokeCluster eu", op().Status.Request.By)
}

func TestWhereAClusterGoes(t *testing.T) {
	sc := on("std-v1.0.0")
	sc.Status.AssignedBlueprint = &v1beta1.BlueprintReference{Name: "std", Revision: "std-v1.0.0"}
	require.False(t, GoesTo(sc, "std-v2.0.0"))
	sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "r", To: "std-v2.0.0"}
	require.True(t, GoesTo(sc, "std-v2.0.0"))
	require.True(t, GoesTo(sc, "std-v1.0.0"))
	now := metav1.Now()
	for name, change := range map[string]func(sc *v1beta1.SpokeCluster){
		"moved":             func(sc *v1beta1.SpokeCluster) { sc.Status.Rollout.MovedAt = &now },
		"put back":          func(sc *v1beta1.SpokeCluster) { sc.Status.Rollout.PutBack = true },
		"pinned":            func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = "std-v1.0.0" },
		"another blueprint": func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Name = "edge" },
		"no blueprint":      func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil },
	} {
		t.Run(name, func(t *testing.T) {
			sc := sc.DeepCopy()
			change(sc)
			require.Empty(t, Awaited(sc))
			require.False(t, GoesTo(sc, "std-v2.0.0"))
		})
	}
}

func TestWhatIsSaidOfAnUpgrade(t *testing.T) {
	ctx := context.Background()
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(upgrading()).WithStatusSubresource(&v2alpha1.Operation{}, &v1beta1.SpokeCluster{}).Build()

	sc := on("std-v1.0.0")
	tmpl, up, err := BeforeUpgrade(ctx, cli, sc, "std-v2.0.0")
	require.NoError(t, err)
	require.Equal(t, "drain", tmpl.Name)
	require.Equal(t, "1.0.0 to 2.0.0", up.From+" to "+up.To)
	for name, to := range map[string]string{"one it is not for": "std-v1.5.0", "where it is": "std-v1.0.0", "another blueprint": "gpu-v2.0.0", "none": ""} {
		tmpl, up, err := BeforeUpgrade(ctx, cli, sc, to)
		require.NoError(t, err, name)
		require.Nil(t, tmpl, name)
		require.Nil(t, up, name)
	}

	up, op, err := Upgrading(ctx, cli, sc)
	require.NoError(t, err)
	require.Nil(t, up, "nothing says that it waits")
	require.Nil(t, op)

	for name, asks := range map[string]func(sc *v1beta1.SpokeCluster){
		"by hand": func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = "std-v2.0.0" },
		"in a rollout": func(sc *v1beta1.SpokeCluster) {
			sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "r", To: "std-v2.0.0"}
		},
	} {
		t.Run(name, func(t *testing.T) {
			sc := on("std-v1.0.0")
			sc.Name, sc.UID = sc.Name+"-"+name[:2], sc.UID+"-"+"x"
			asks(sc)
			require.NoError(t, cli.Create(ctx, sc))
			hold, err := HoldUpgrade(ctx, cli, sc, "std-v2.0.0", nil)
			require.NoError(t, err)
			require.NoError(t, SayUpgrade(ctx, cli, sc, hold))
			up, op, err := Upgrading(ctx, cli, sc)
			require.NoError(t, err)
			require.Equal(t, "2.0.0", up.To)
			require.Equal(t, hold.Operation, op.Namespace+"/"+op.Name)
			waits, err := Awaits(ctx, cli, sc, op)
			require.NoError(t, err)
			require.True(t, waits)

			before := op.DeepCopy()
			before.Name = "one-before"
			waits, err = Awaits(ctx, cli, sc, before)
			require.NoError(t, err)
			require.False(t, waits, "another was started since")

			sc.Spec.BlueprintRef.Revision, sc.Status.Rollout = "std-v1.0.0", nil
			waits, err = Awaits(ctx, cli, sc, op)
			require.NoError(t, err)
			require.False(t, waits, "it is to stay where it is")
		})
	}
}
