/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

const tellUpgradeStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "\(context.stepName)", namespace: context.namespace}
	data: {move: "\(context.upgrade.addon) \(context.upgrade.from) \(context.upgrade.to) \(context.upgrade.clusters[0])", read: parameter.read}
}}
parameter: read: string
`

func kafkaRevision(name, version string, finished int64) *v1beta1.ApplicationRevision {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name,
		Labels: map[string]string{"app.oam.dev/name": "addon-kafka", "addons.oam.dev/version": version}}}
	rev.Status.Succeeded = finished > 0
	rev.Status.Workflow = &common.WorkflowStatus{EndTime: metav1.NewTime(time.Unix(finished, 0))}
	return rev
}

func upgradeHub(t *testing.T) (*hub, *v2alpha1.Operation, *v1beta1.Application) {
	t.Helper()
	say := func(name string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "note",
			Properties: &runtime.RawExtension{Raw: []byte(`{"read":"$(context.upgrade.from) $(context.upgrade.to)"}`)}}}
	}
	tmpl := hubTemplate()
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeAddon, Hook: &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Addon: "kafka"}}}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{say("before"),
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "upgrade", Type: opoperation.UpgradeStepType}}, say("after")}
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-kafka", UID: "live",
		Labels: map[string]string{"addons.oam.dev/name": "kafka", "addons.oam.dev/version": "2.0.0"}}}
	objs := append([]client.Object{tmpl, app, kafkaRevision("r1", "1.0.0", 100), kafkaRevision("r2", "2.0.0", 0)}, installed("vela-system", "note", tellUpgradeStep)...)
	h := newHub(t, append(objs, shippedStep(t, opoperation.UpgradeStepType)...)...)
	h.prepare(t)
	op := opoperation.NewUpgrade("run", app, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "kafka"},
		v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-system", From: "1.0.0", To: "2.0.0", Revision: "r1", Clusters: []string{"local"}}, nil)
	op.UID, op.Spec.Invoker = "u", &v2alpha1.OperationInvoker{User: "KubeVela"}
	require.NoError(t, h.Client.Create(context.Background(), op))
	return h, op, app
}

func TestAnUpgradeWaitsUntilTheNewVersionIsRolledOut(t *testing.T) {
	ctx := context.Background()
	h, op, _ := upgradeHub(t)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)
	read := map[string]string{"move": "kafka 1.0.0 2.0.0 local", "read": "1.0.0 2.0.0"}
	require.Equal(t, read, noted(t, h, "before"))
	require.True(t, opoperation.UpgradeLetGo(op), "which is how the Application controller knows to roll it out")
	require.Contains(t, stepOn(op, "upgrade"), "waits for version 2.0.0 of addon kafka to be rolled out")
	require.Nil(t, noted(t, h, "after"))

	rev := &v1beta1.ApplicationRevision{}
	require.NoError(t, h.Client.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "r2"}, rev))
	rev.Status.Succeeded, rev.Status.Workflow = true, &common.WorkflowStatus{EndTime: metav1.NewTime(time.Unix(200, 0))}
	require.NoError(t, h.Client.Update(ctx, rev))
	h.look(t, op, 2)
	require.Equal(t, read, noted(t, h, "after"))
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}

func TestAnUpgradeEndsWhereTheAddonGoesElsewhere(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		change func(*testing.T, client.Client, *v1beta1.Application)
		says   string
	}{
		"to another version": {func(t *testing.T, c client.Client, app *v1beta1.Application) {
			app.Labels["addons.oam.dev/version"] = "3.0.0"
			require.NoError(t, c.Update(ctx, app))
		}, "addon kafka is to be at version 3.0.0 now, not 2.0.0"},
		"away": {func(t *testing.T, c client.Client, app *v1beta1.Application) {
			require.NoError(t, c.Delete(ctx, app))
		}, "addon kafka is being removed, or was"},
	} {
		t.Run(name, func(t *testing.T) {
			h, op, app := upgradeHub(t)
			h.look(t, op, 3)
			require.NoError(t, h.Client.Get(ctx, client.ObjectKeyFromObject(app), app))
			tc.change(t, h.Client, app)
			h.look(t, op, 2)
			require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
			require.Contains(t, stepOn(op, "upgrade"), tc.says)
			require.Nil(t, noted(t, h, "after"))
		})
	}
}

const tellTenantStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "\(context.stepName)", namespace: context.namespace}
	data: {move: "\(context.upgrade.blueprint) \(context.upgrade.projects[0].name)", read: parameter.read}
}}
parameter: read: string
`

func tenantUpgradeHub(t *testing.T) (*hub, *v2alpha1.Operation, *v1alpha1.Tenant) {
	t.Helper()
	say := func(name string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "note",
			Properties: &runtime.RawExtension{Raw: []byte(`{"read":"$(context.tenant.name) $(context.tenant.attributes.tier) $(context.upgrade.to)"}`)}}}
	}
	tmpl := hubTemplate()
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeTenant, Hook: &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Blueprint: "standard"}}}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{say("before"),
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "upgrade", Type: opoperation.UpgradeStepType}}, say("after")}
	acme := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme", UID: "live"}}
	acme.Status.Blueprint = &v1alpha1.BlueprintStatus{Name: "standard", Namespace: "vela-system", Revision: "standard-v1.2.0"}
	acme.Status.Conditions = []metav1.Condition{{Type: "BlueprintReady", Status: metav1.ConditionTrue}}
	objs := append([]client.Object{tmpl, acme}, installed("vela-system", "note", tellTenantStep)...)
	h := newHub(t, append(objs, shippedStep(t, opoperation.UpgradeStepType)...)...)
	h.prepare(t)
	op := opoperation.NewUpgrade("run", acme, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"},
		v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-tenant-acme", From: "1.2.0", To: "1.3.0", Revision: "standard-v1.2.0",
			Tenant: &v2alpha1.OperationUpgradedTenant{Blueprint: "standard", BlueprintNamespace: "vela-system", Path: []string{"acme"}, Attributes: map[string]string{"tier": "gold"},
				Projects: []v2alpha1.OperationRemovedProject{{Name: "api", Namespace: "acme-api"}}}}, nil)
	op.UID, op.Spec.Invoker = "u", &v2alpha1.OperationInvoker{User: "KubeVela"}
	require.NoError(t, h.Client.Create(context.Background(), op))
	return h, op, acme
}

func TestATenantsUpgradeWaitsUntilItsVersionIsSetUp(t *testing.T) {
	ctx := context.Background()
	h, op, acme := tenantUpgradeHub(t)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)
	read := map[string]string{"move": "standard api", "read": "acme gold 1.3.0"}
	require.Equal(t, read, noted(t, h, "before"))
	require.True(t, opoperation.UpgradeLetGo(op))
	require.Contains(t, stepOn(op, "upgrade"), "waits for Tenant acme to move to version 1.3.0 of blueprint standard")

	stands := func(is metav1.ConditionStatus, says string) {
		require.NoError(t, h.Client.Get(ctx, client.ObjectKeyFromObject(acme), acme))
		acme.Status.Blueprint.Revision = "standard-v1.3.0"
		acme.Status.Conditions = []metav1.Condition{{Type: "BlueprintReady", Status: is, Message: says}}
		require.NoError(t, h.Client.Update(ctx, acme))
		h.look(t, op, 2)
	}
	stands(metav1.ConditionFalse, "plane notes is not healthy")
	require.Contains(t, stepOn(op, "upgrade"), "to be set up for Tenant acme: plane notes is not healthy")
	require.Nil(t, noted(t, h, "after"))
	stands(metav1.ConditionTrue, "")
	require.Equal(t, read, noted(t, h, "after"))
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}

func TestATenantsUpgradeEndsWhereItGoesElsewhere(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		change func(*v1alpha1.Tenant)
		says   string
	}{
		"to another version":   {func(t *v1alpha1.Tenant) { t.Status.Blueprint.Revision = "standard-v1.4.0" }, "Tenant acme is on standard-v1.4.0 now, not on version 1.3.0"},
		"to another blueprint": {func(t *v1alpha1.Tenant) { t.Status.Blueprint.Name = "gold" }, "Tenant acme follows blueprint standard no more"},
		"to none":              {func(t *v1alpha1.Tenant) { t.Status.Blueprint = nil }, "Tenant acme follows blueprint standard no more"},
		"away":                 {nil, "Tenant acme is being removed, or was"},
		"away, and is another": {func(t *v1alpha1.Tenant) { t.UID = "another" }, "Tenant acme is being removed, or was"},
	} {
		t.Run(name, func(t *testing.T) {
			h, op, acme := tenantUpgradeHub(t)
			h.look(t, op, 3)
			require.NoError(t, h.Client.Get(ctx, client.ObjectKeyFromObject(acme), acme))
			if tc.change == nil {
				require.NoError(t, h.Client.Delete(ctx, acme))
			} else {
				tc.change(acme)
				require.NoError(t, h.Client.Update(ctx, acme))
			}
			h.look(t, op, 2)
			require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
			require.Contains(t, stepOn(op, "upgrade"), tc.says)
			require.Nil(t, noted(t, h, "after"))
		})
	}
}

func clusterUpgradeHub(t *testing.T) (*hub, *v2alpha1.Operation, *v1beta1.SpokeCluster) {
	t.Helper()
	say := func(name string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "note",
			Properties: &runtime.RawExtension{Raw: []byte(`{"read":"$(context.spokeCluster.name) $(context.spokeCluster.blueprint.version) $(context.upgrade.from)"}`)}}}
	}
	tmpl := hubTemplate()
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, Hook: &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Blueprint: "std", Namespace: "infra"}}}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{say("before"),
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "upgrade", Type: opoperation.UpgradeStepType}}, say("after")}
	eu := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu", UID: "live"}, Spec: v1beta1.SpokeClusterSpec{BlueprintRef: &v1beta1.BlueprintReference{Name: "std", Revision: "std-v2.0.0"}}}
	eu.Status.Connection, eu.Status.DispatchedRevision = v1beta1.ConnectionStateConnected, "std-v1.0.0"
	eu.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
	step := strings.ReplaceAll(tellTenantStep, `\(context.upgrade.blueprint) \(context.upgrade.projects[0].name)`, `\(context.upgrade.blueprint) \(context.upgrade.to)`)
	step = strings.ReplaceAll(step, "namespace: context.namespace", `namespace: "vela-system"`)
	objs := append([]client.Object{tmpl, eu}, installed("vela-system", "note", step)...)
	h := newHub(t, append(objs, shippedStep(t, opoperation.UpgradeStepType)...)...)
	h.prepare(t)
	op := opoperation.NewUpgrade("run", eu, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"},
		v2alpha1.OperationUpgraded{UID: "live", Namespace: "infra", From: "1.0.0", To: "2.0.0", Revision: "std-v1.0.0", Clusters: []string{"eu"},
			Cluster: &v2alpha1.OperationUpgradedCluster{Blueprint: "std"}}, nil)
	op.UID, op.Spec.Invoker = "u", &v2alpha1.OperationInvoker{User: "KubeVela"}
	require.NoError(t, h.Client.Create(context.Background(), op))
	return h, op, eu
}

func TestAClustersUpgradeWaitsUntilItsVersionIsHealthy(t *testing.T) {
	ctx := context.Background()
	h, op, eu := clusterUpgradeHub(t)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)
	require.Equal(t, map[string]string{"move": "std 2.0.0", "read": "eu 1.0.0 1.0.0"}, noted(t, h, "before"))
	require.True(t, opoperation.UpgradeLetGo(op))
	require.Contains(t, stepOn(op, "upgrade"), "waits for cluster eu to be sent version 2.0.0 of blueprint std")

	stands := func(is, says string) {
		require.NoError(t, h.Client.Get(ctx, client.ObjectKeyFromObject(eu), eu))
		eu.Status.DispatchedRevision, eu.Status.Health = "std-v2.0.0", &v1beta1.SpokeClusterHealth{Status: is, Message: says}
		require.NoError(t, h.Client.Status().Update(ctx, eu))
		h.look(t, op, 2)
	}
	stands(v1beta1.SpokeProgressing, "plane mon: component agent")
	require.Contains(t, stepOn(op, "upgrade"), "to be healthy on cluster eu: plane mon: component agent")
	require.Nil(t, noted(t, h, "after"))
	stands(v1beta1.SpokeHealthy, "")
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, map[string]string{"move": "std 2.0.0", "read": "eu 2.0.0 1.0.0"}, noted(t, h, "after"))
}

func TestAClustersUpgradeEndsWhereItGoesElsewhere(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		change func(*v1beta1.SpokeCluster)
		says   string
	}{
		"to another version":   {func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = "std-v3.0.0" }, "cluster eu is not to be on version 2.0.0 now"},
		"to another blueprint": {func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Name = "edge" }, "cluster eu is on blueprint std no more"},
		"to none":              {func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil }, "cluster eu is on blueprint std no more"},
		"away":                 {nil, "no SpokeCluster eu in infra"},
		"away, and is another": {func(sc *v1beta1.SpokeCluster) { sc.UID = "another" }, "cluster eu is being removed, or was"},
	} {
		t.Run(name, func(t *testing.T) {
			h, op, eu := clusterUpgradeHub(t)
			h.look(t, op, 3)
			require.NoError(t, h.Client.Get(ctx, client.ObjectKeyFromObject(eu), eu))
			if tc.change == nil {
				require.NoError(t, h.Client.Delete(ctx, eu))
			} else {
				tc.change(eu)
				require.NoError(t, h.Client.Update(ctx, eu))
			}
			h.look(t, op, 2)
			require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
			require.Contains(t, stepOn(op, "upgrade")+op.Status.Message, tc.says)
			require.Nil(t, noted(t, h, "after"))
		})
	}
}
