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
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func upgrades(addon, from, to string) v2alpha1.OperationAttach {
	return v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeAddon,
		Hook: &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Addon: addon, From: from, To: to}}}
}

func upgradeNamed(name, from, to string) *v2alpha1.OperationTemplate {
	t := templateIn("vela-system", name, plain("job"), plain(UpgradeStepType))
	t.Spec.Attach, t.Spec.RunAs = upgrades("kafka", from, to), &v2alpha1.OperationRunAs{ServiceAccountName: "upgrades"}
	return t
}

// ofBlueprint makes a template one for up, an upgrade of a Tenant.
func ofBlueprint(up v2alpha1.OperationUpgrade) func(*v2alpha1.OperationTemplate) {
	return func(o *v2alpha1.OperationTemplate) {
		o.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeTenant, Hook: &v2alpha1.OperationHook{Upgrade: &up}}
	}
}

// ofClusters makes a template one for up, an upgrade of the clusters in region, or of every one.
func ofClusters(region string, up v2alpha1.OperationUpgrade) func(*v2alpha1.OperationTemplate) {
	return func(o *v2alpha1.OperationTemplate) {
		o.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, Hook: &v2alpha1.OperationHook{Upgrade: &up}}
		if region != "" {
			o.Spec.Attach.ClusterSelector = &metav1.LabelSelector{MatchLabels: map[string]string{"region": region}}
		}
	}
}

func addonApp(version string) *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-kafka", UID: "live",
		Labels: map[string]string{"addons.oam.dev/name": "kafka", "addons.oam.dev/version": version}}}
}

func addonRevision(name, version string, finished time.Duration) *v1beta1.ApplicationRevision {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name,
		Labels: map[string]string{"app.oam.dev/name": "addon-kafka", "addons.oam.dev/version": version}}}
	rev.Status.Workflow = &apicommon.WorkflowStatus{EndTime: metav1.NewTime(time.Unix(1000, 0).Add(finished))}
	rev.Status.Succeeded = finished > 0
	return rev
}

func TestWhatAnUpgradeMaySay(t *testing.T) {
	for name, tc := range map[string]struct {
		change  func(*v2alpha1.OperationTemplate)
		refused string
	}{
		"between ranges":      {func(*v2alpha1.OperationTemplate) {}, ""},
		"between any version": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach = upgrades("kafka", "", "") }, ""},
		"of no addon":         {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Hook.Upgrade.Addon = "" }, "spec.attach.hook.upgrade.addon: Required"},
		"of a Tenant": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Scope = v2alpha1.OperationAttachScopeApplication },
			"attach.hook.upgrade is for scope Addon"},
		"of a Tenant's blueprint":       {ofBlueprint(v2alpha1.OperationUpgrade{Blueprint: "standard", From: "<2.0.0", To: ">=2.0.0"}), ""},
		"of a blueprint in a namespace": {ofBlueprint(v2alpha1.OperationUpgrade{Blueprint: "standard", Namespace: "platform"}), ""},
		"of clusters' blueprint":        {ofClusters("eu", v2alpha1.OperationUpgrade{Blueprint: "std", From: "<2.0.0"}), ""},
		"of every cluster's blueprint":  {ofClusters("", v2alpha1.OperationUpgrade{Blueprint: "std", Namespace: "infra"}), ""},
		"of a cluster and no blueprint": {ofClusters("", v2alpha1.OperationUpgrade{}), "spec.attach.hook.upgrade.blueprint: Required"},
		"of a cluster and an addon":     {ofClusters("", v2alpha1.OperationUpgrade{Blueprint: "std", Addon: "kafka"}), "spec.attach.hook.upgrade.addon: Forbidden: it is for scope Addon"},
		"of a Tenant and no blueprint":  {ofBlueprint(v2alpha1.OperationUpgrade{}), "spec.attach.hook.upgrade.blueprint: Required"},
		"of a Tenant and an addon":      {ofBlueprint(v2alpha1.OperationUpgrade{Blueprint: "standard", Addon: "kafka"}), "spec.attach.hook.upgrade.addon: Forbidden: it is for scope Addon"},
		"of an addon and a blueprint": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Hook.Upgrade.Blueprint = "standard" },
			"spec.attach.hook.upgrade.blueprint: Forbidden: it is for scope Tenant or Cluster"},
		"of an addon in a namespace": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Hook.Upgrade.Namespace = "platform" },
			"spec.attach.hook.upgrade.namespace: Forbidden: it is for scope Tenant or Cluster"},
		"of a Project": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Scope = v2alpha1.OperationAttachScopeProject },
			"attach.hook.upgrade is for scope Addon, Tenant or Cluster"},
		"from what is no range": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Hook.Upgrade.From = "old" }, "spec.attach.hook.upgrade.from: Invalid"},
		"to what is no range":   {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Hook.Upgrade.To = ">=two" }, "spec.attach.hook.upgrade.to: Invalid"},
		"with a removal": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.Hook.Remove = &v2alpha1.OperationRemoval{Addon: "kafka"}
		}, "it names one change"},
		"with no account": {func(o *v2alpha1.OperationTemplate) { o.Spec.RunAs = nil }, "spec.runAs.serviceAccountName: Required"},
		"with nothing that upgrades": {func(o *v2alpha1.OperationTemplate) { o.Spec.Workflow.Steps = o.Spec.Workflow.Steps[:1] },
			"an upgrade needs an upgrade-target step"},
		"that removes": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Workflow.Steps = append(o.Spec.Workflow.Steps, plain(RemoveStepType))
		}, "remove-target is for a template with attach.hook.remove"},
	} {
		t.Run(name, func(t *testing.T) {
			tmpl := upgradeNamed("up", "<2.0.0", ">=2.0.0")
			tc.change(tmpl)
			errs := CheckHook(tmpl)
			if tc.refused == "" {
				require.Empty(t, errs)
				return
			}
			require.Contains(t, errs.ToAggregate().Error(), tc.refused)
		})
	}
	none := upgradeNamed("up", "", "")
	none.Spec.Attach.Hook, none.Spec.Workflow.Steps = nil, none.Spec.Workflow.Steps[:1]
	require.Contains(t, CheckHook(none).ToAggregate().Error(), "give attach.hook.remove or attach.hook.upgrade")
	require.Contains(t, CheckHook(templateIn("vela-system", "backup", plain(UpgradeStepType))).ToAggregate().Error(), "upgrade-target is for a template with attach.hook.upgrade")
}

func TestWhichUpgradeATemplateIsFor(t *testing.T) {
	for _, tc := range []struct {
		from, to, was, is string
		want              bool
	}{
		{"<2.0.0", ">=2.0.0", "1.9.0", "2.0.0", true},
		{"<2.0.0", ">=2.0.0", "v1.9.0", "v2.1.0", true},
		{"<2.0.0", ">=2.0.0", "1.8.0", "1.9.0", false},
		{"<2.0.0", ">=2.0.0", "2.0.0", "2.1.0", false},
		{"<2.0.0", ">=2.0.0", "1.9.0", "2.0.0-beta.1", false},
		{"<2.0.0", ">=2.0.0", "2.0.0-beta.1", "2.0.0", true},
		{"", "", "1.0.0", "1.0.1", true},
		{"", "", "1.0.0", "2.0.0-beta.1", true},
		{"", "", "1.0.1", "1.0.0", false},
		{"", "", "1.0.0", "1.0.0", false},
		{"", "", "1.0.0", "v1.0.0", false},
	} {
		attach := upgrades("kafka", tc.from, tc.to)
		got, err := Upgrades(&attach, AddonUpgrade("kafka"), tc.was, tc.is)
		require.NoError(t, err)
		require.Equal(t, tc.want, got, "%q to %q: %s to %s", tc.from, tc.to, tc.was, tc.is)
		got, err = Upgrades(&attach, AddonUpgrade("redis"), tc.was, tc.is)
		require.NoError(t, err)
		require.False(t, got)
	}
	attach := upgrades("kafka", "", "")
	_, err := Upgrades(&attach, AddonUpgrade("kafka"), "main", "1.0.0")
	require.ErrorContains(t, err, `version "main"`)
	_, err = Upgrades(&attach, AddonUpgrade("kafka"), "1.0.0", "main")
	require.ErrorContains(t, err, `version "main"`)
	drain := removesAddon("kafka")
	got, err := Upgrades(&drain, AddonUpgrade("kafka"), "1.0.0", "2.0.0")
	require.NoError(t, err)
	require.False(t, got)
}

func TestOneTemplateIsForAnUpgrade(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		from, to string
		meets    bool
	}{
		{"<2.0.0", ">=2.0.0", true},
		{"", "", true},
		{"1.4.x", "", true},
		{"^1.2.0", "2.1.0", true},
		{"<=1.9.9", ">2.0.0", true},
		{"<2.0.0", "<2.0.0", false},
		{">=2.0.0", ">=3.0.0", false},
		{"~2.1.0", "", false},
		{"<1.0.0", "<1.5.0", false},
	} {
		c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(upgradeNamed("two", "<2.0.0", ">=2.0.0"), addonRemoval("drain", "kafka")).Build()
		other, err := UpgradesAlso(ctx, c, upgradeNamed("up", tc.from, tc.to))
		require.NoError(t, err)
		require.Equal(t, tc.meets, other == "two", "%q to %q", tc.from, tc.to)
		other, err = UpgradesAlso(ctx, c, upgradeNamed("two", tc.from, tc.to))
		require.NoError(t, err)
		require.Empty(t, other, "itself")
	}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(upgradeNamed("two", "<2.0.0", ">=2.0.0"), upgradeNamed("three", "<3.0.0", ">=3.0.0")).Build()
	got, err := FindUpgrade(ctx, c, AddonUpgrade("kafka"), "1.0.0", "2.0.0")
	require.NoError(t, err)
	require.Equal(t, "two", got.Name)
	got, err = FindUpgrade(ctx, c, AddonUpgrade("kafka"), "1.0.0", "1.5.0")
	require.NoError(t, err)
	require.Nil(t, got)
	_, err = FindUpgrade(ctx, c, AddonUpgrade("kafka"), "1.0.0", "3.0.0")
	require.ErrorContains(t, err, "upgrade of addon kafka from 1.0.0 to 3.0.0: three, two")
	require.Equal(t, "addon kafka is upgraded from <2.0.0 to >=2.0.0", RunsWhen(ptrTo(upgrades("kafka", "<2.0.0", ">=2.0.0"))))
	require.Equal(t, "addon kafka is upgraded", RunsWhen(ptrTo(upgrades("kafka", "", ""))))
	require.Equal(t, "addon kafka is removed", RunsWhen(ptrTo(removesAddon("kafka"))))
}

func TestRangesMeetOnlyWhereAnUpgradeCanBeOfBoth(t *testing.T) {
	at := func(from, to string) *v2alpha1.OperationUpgrade {
		return &v2alpha1.OperationUpgrade{Addon: "kafka", From: from, To: to}
	}
	require.False(t, upgradesMeet(at(">=2.0.0", ""), at("", "<=2.0.0")), "going from 2 or later to 2 or earlier is no upgrade")
	require.True(t, upgradesMeet(at(">=2.0.0", ""), at("", "<=2.0.1")))
}

func ptrTo[T any](v T) *T { return &v }

func TestAnUpgradeStartsAtTheVersionThatFinishedLast(t *testing.T) {
	ctx := context.Background()
	move := func(to string, revisions ...client.Object) *v2alpha1.OperationUpgraded {
		c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(revisions...).Build()
		up, err := FindMove(ctx, c, addonApp(to), to)
		require.NoError(t, err)
		return up
	}
	one, two, broken := addonRevision("r1", "1.0.0", time.Hour), addonRevision("r2", "2.0.0", 2*time.Hour), addonRevision("r3", "3.0.0", 0)
	require.Nil(t, move("1.0.0"), "it is being installed")
	require.Nil(t, move("3.0.0", broken), "it never was installed")
	require.Equal(t, &v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-system", From: "1.0.0", To: "2.0.0", Revision: "r1"}, move("2.0.0", one))
	require.Equal(t, "2.0.0", move("4.0.0", one, two, broken).From)
	require.Nil(t, move("2.0.0", one, two))
}

func TestTheOperationOfAnUpgrade(t *testing.T) {
	up := v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-system", From: "1.0.0", To: "2.0.0", Revision: "r1", Clusters: []string{"eu", "local"}}
	op := NewUpgrade("up", addonApp("2.0.0"), *addonKafka, up, nil)
	require.Regexp(t, "^upgrade-kafka-[0-9a-f]+$", op.Name)
	require.True(t, op.Hooked())
	require.True(t, metav1.IsControlledBy(op, addonApp("")))
	for _, change := range []func(*v2alpha1.OperationUpgraded){
		func(o *v2alpha1.OperationUpgraded) { o.To = "3.0.0" }, func(o *v2alpha1.OperationUpgraded) { o.From = "1.1.0" },
		func(o *v2alpha1.OperationUpgraded) { o.Revision = "r3" }, func(o *v2alpha1.OperationUpgraded) { o.UID = "older" }} {
		other := up
		change(&other)
		require.NotEqual(t, op.Name, NewUpgrade("up", addonApp("2.0.0"), *addonKafka, other, nil).Name)
	}
	require.Equal(t, map[string]interface{}{"addon": "kafka", "from": "1.0.0", "to": "2.0.0", "namespace": "vela-system", "clusters": []interface{}{"eu", "local"}}, UpgradeContext(addonKafka, &up))
	schema, ok := StepContext(&upgradeNamed("up", "", "").Spec).FieldValue(velaprocess.ContextUpgrade)
	require.True(t, ok)
	require.NoError(t, schema.Unify(schema.Context().Encode(UpgradeContext(addonKafka, &v2alpha1.OperationUpgraded{}))).Err())
	_, ok = StepContext(&addonRemoval("drain", "kafka").Spec).FieldValue(velaprocess.ContextUpgrade)
	require.False(t, ok)
}

func TestWhatHoldsAnUpgrade(t *testing.T) {
	ctx := context.Background()
	app := addonApp("2.0.0")
	up := v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-system", From: "1.0.0", To: "2.0.0", Revision: "r1"}
	hold := func(objs ...client.Object) (Hold, client.Client) {
		c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).Build()
		got, err := HoldUpgrade(ctx, c, app, *addonKafka, up, true, "")
		require.NoError(t, err)
		return got, c
	}
	got, _ := hold(upgradeNamed("up", ">=2.0.0", ""))
	require.Equal(t, Hold{Reason: tenancy.RemovalReleased}, got)
	got, _ = hold(upgradeNamed("one", "", ""), upgradeNamed("two", "", ""))
	require.True(t, got.Held)
	require.Equal(t, tenancy.RemovalOperationRefused, got.Reason)
	got, c := hold(upgradeNamed("up", "", ""))
	require.True(t, got.Held)
	op := NewUpgrade("", app, *addonKafka, up, nil)
	require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(op), op))
	require.Equal(t, "up", op.Spec.Template)
	require.Equal(t, "waits for Operation vela-system/"+op.Name, got.Message)

	stands := func(phase v2alpha1.OperationPhase, step workflowv1alpha1.WorkflowStepPhase) Hold {
		op.ResourceVersion, op.Status.Phase = "", phase
		op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
			StepStatus: workflowv1alpha1.StepStatus{ID: "s", Type: UpgradeStepType, Phase: step}}}}}}
		got, _ := hold(op)
		return got
	}
	require.True(t, stands(v2alpha1.OperationPhaseRunning, workflowv1alpha1.WorkflowStepPhasePending).Held)
	require.Equal(t, tenancy.RemovalOperationFailed, stands(v2alpha1.OperationPhaseFailed, "").Reason)
	require.Equal(t, tenancy.RemovalOperationFailed, stands(v2alpha1.OperationPhaseFailed, workflowv1alpha1.WorkflowStepPhaseSkipped).Reason, "what comes before it failed")
	require.False(t, stands(v2alpha1.OperationPhaseRunning, workflowv1alpha1.WorkflowStepPhaseRunning).Held)
	require.False(t, stands(v2alpha1.OperationPhaseSucceeded, workflowv1alpha1.WorkflowStepPhaseSucceeded).Held)
	require.False(t, stands(v2alpha1.OperationPhaseFailed, workflowv1alpha1.WorkflowStepPhaseSucceeded).Held, "the new version is there by then")
	other := op.DeepCopy()
	other.OwnerReferences = nil
	got, _ = hold(other)
	require.Contains(t, got.Message, "is another: delete it")
}

func TestAnUpgradeTriedAgainHasAnOperationOfItsOwn(t *testing.T) {
	ctx := context.Background()
	app := addonApp("2.0.0")
	up := v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-system", From: "1.0.0", To: "2.0.0", Revision: "r1"}
	first := func(phase v2alpha1.OperationPhase, asked ...v2alpha1.OperationAttempt) *v2alpha1.Operation {
		op := NewUpgrade("up", app, *addonKafka, up, nil)
		op.CreationTimestamp = metav1.NewTime(time.Unix(100, 0))
		op.Status.Phase, op.Status.Attempts = phase, asked
		return op
	}
	ended := v2alpha1.OperationAttempt{Action: v2alpha1.OperationActionTerminate, By: "Application " + app.Name}
	ending := first(v2alpha1.OperationPhaseRunning)
	ending.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate, By: "Application " + app.Name}
	skipped := first(v2alpha1.OperationPhaseFailed)
	skipped.Status.Skipped = &v2alpha1.OperationSkipped{}
	for name, tc := range map[string]struct {
		op    *v2alpha1.Operation
		held  bool
		again bool
	}{
		"one that failed, while it is held":            {op: first(v2alpha1.OperationPhaseFailed), held: true},
		"one that failed, once it was cancelled":       {op: first(v2alpha1.OperationPhaseFailed), again: true},
		"one that runs already":                        {op: first(v2alpha1.OperationPhaseRunning)},
		"one that was let go":                          {op: skipped},
		"one KubeVela ended for another version":       {op: first(v2alpha1.OperationPhaseCancelled, ended), held: true, again: true},
		"one KubeVela has asked to end":                {op: ending, again: true},
		"one somebody ended themselves":                {op: first(v2alpha1.OperationPhaseCancelled, v2alpha1.OperationAttempt{Action: v2alpha1.OperationActionTerminate, By: "jo"}), held: true},
		"one somebody ran again since KubeVela did so": {op: first(v2alpha1.OperationPhaseRunning, ended, v2alpha1.OperationAttempt{Action: v2alpha1.OperationActionRestart, By: "jo"}), held: true},
		"one KubeVela would not run again since":       {op: first(v2alpha1.OperationPhaseCancelled, ended, v2alpha1.OperationAttempt{Action: v2alpha1.OperationActionRestart, By: "jo", Refused: "no"}), held: true, again: true},
	} {
		t.Run(name, func(t *testing.T) {
			c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(upgradeNamed("up", "", ""), tc.op).Build()
			got, err := HoldUpgrade(ctx, c, app, *addonKafka, up, tc.held, "")
			require.NoError(t, err)
			ops := &v2alpha1.OperationList{}
			require.NoError(t, c.List(ctx, ops))
			current, err := CurrentUpgrade(ctx, c, app, &up)
			require.NoError(t, err)
			if !tc.again {
				require.Len(t, ops.Items, 1)
				require.Equal(t, tc.op.Name, current.Name)
				return
			}
			require.Len(t, ops.Items, 2)
			next := NewUpgrade("up", app, *addonKafka, up, tc.op)
			require.NotEqual(t, tc.op.Name, next.Name)
			require.Equal(t, "waits for Operation vela-system/"+next.Name, got.Message)
			// The fake client gives the new one no time, and the API server one that may be the same.
			next.CreationTimestamp = metav1.NewTime(time.Unix(101, 0))
			require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(next), next))
		})
	}
}

func TestTheCurrentUpgradeIsTheLastOneStarted(t *testing.T) {
	ctx := context.Background()
	app := addonApp("2.0.0")
	up := v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-system", From: "1.0.0", To: "2.0.0", Revision: "r1"}
	at := func(op *v2alpha1.Operation, sec int64) *v2alpha1.Operation {
		op.CreationTimestamp = metav1.NewTime(time.Unix(sec, 0))
		return op
	}
	one := NewUpgrade("up", app, *addonKafka, up, nil)
	one.Status.Phase = v2alpha1.OperationPhaseCancelled
	one.Status.Attempts = []v2alpha1.OperationAttempt{{Action: v2alpha1.OperationActionTerminate, By: "Application " + app.Name}}
	two := NewUpgrade("up", app, *addonKafka, up, one)
	other := up
	other.To = "3.0.0"
	three := at(NewUpgrade("up", app, *addonKafka, other, nil), 900)
	foreign := at(NewUpgrade("up", app, *addonKafka, up, two), 901)
	foreign.OwnerReferences = nil
	for _, times := range [][2]int64{{100, 200}, {100, 100}} {
		c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(at(one.DeepCopy(), times[0]), at(two.DeepCopy(), times[1]), three, foreign).Build()
		got, err := CurrentUpgrade(ctx, c, app, &up)
		require.NoError(t, err)
		require.Equal(t, two.Name, got.Name)
	}
	got, err := CurrentUpgrade(ctx, fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(three.DeepCopy()).Build(), app, &up)
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestATemplateWrittenMidRolloutHoldsNothing(t *testing.T) {
	ctx := context.Background()
	up := v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-system", From: "1.0.0", To: "2.0.0", Revision: "r1"}
	published := func(o client.Object, as string) client.Object {
		if as != "" {
			o.SetAnnotations(map[string]string{oam.AnnotationPublishVersion: as})
		}
		return o
	}
	for name, tc := range map[string]struct {
		app, revision, version string
		held                   bool
	}{
		"it is being rolled out":      {"p2", "p2", "2.0.0", false},
		"another go at that version":  {"p3", "p2", "2.0.0", true},
		"the version that is there":   {"p2", "p2", "1.0.0", true},
		"neither says which go it is": {"", "", "2.0.0", true},
	} {
		t.Run(name, func(t *testing.T) {
			app := addonApp("2.0.0")
			published(app, tc.app)
			c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(upgradeNamed("up", "", ""), published(addonRevision("r2", tc.version, 0), tc.revision)).Build()
			got, err := HoldUpgrade(ctx, c, app, *addonKafka, up, true, "")
			require.NoError(t, err)
			require.Equal(t, tc.held, got.Held)
		})
	}
}

func TestWhichTenantUpgradeATemplateIsFor(t *testing.T) {
	ctx := context.Background()
	at := func(name string, up v2alpha1.OperationUpgrade) *v2alpha1.OperationTemplate {
		tmpl := upgradeNamed(name, "", "")
		ofBlueprint(up)(tmpl)
		return tmpl
	}
	standard, theirs := at("standard", v2alpha1.OperationUpgrade{Blueprint: "standard", From: "<2.0.0", To: ">=2.0.0"}), at("theirs", v2alpha1.OperationUpgrade{Blueprint: "standard", Namespace: "platform"})
	addon := upgradeNamed("addon", "", "")
	addon.Spec.Attach.Hook.Upgrade.Addon = "standard"
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(standard, theirs, addon).Build()
	find := func(of Upgradable, from, to string) string {
		got, err := FindUpgrade(ctx, c, of, from, to)
		require.NoError(t, err)
		if got == nil {
			return ""
		}
		return got.Name
	}
	require.Equal(t, "standard", find(TenantUpgrade("vela-system", "standard"), "1.0.0", "2.0.0"))
	require.Empty(t, find(TenantUpgrade("vela-system", "standard"), "1.0.0", "1.1.0"))
	require.Empty(t, find(TenantUpgrade("vela-system", "gold"), "1.0.0", "2.0.0"))
	require.Equal(t, "theirs", find(TenantUpgrade("platform", "standard"), "1.0.0", "1.1.0"))
	require.Equal(t, "addon", find(AddonUpgrade("standard"), "1.0.0", "2.0.0"))

	for want, up := range map[string]v2alpha1.OperationUpgrade{
		"standard": {Blueprint: "standard", Namespace: "vela-system"}, "theirs": {Blueprint: "standard", Namespace: "platform"}, "": {Blueprint: "gold"}} {
		other, err := UpgradesAlso(ctx, c, at("new", up))
		require.NoError(t, err)
		require.Equal(t, want, other)
	}
	require.Equal(t, "a Tenant's blueprint standard is upgraded from <2.0.0 to >=2.0.0", RunsWhen(&standard.Spec.Attach))
}

func TestTheOperationOfATenantsUpgrade(t *testing.T) {
	ctx := context.Background()
	acme := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme", UID: "live"}}
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}
	since, later := metav1.NewTime(time.Unix(100, 0)), metav1.NewTime(time.Unix(200, 0))
	up := v2alpha1.OperationUpgraded{UID: "live", Namespace: "vela-tenant-acme", From: "1.2.0", To: "1.3.0", Revision: "standard-v1.2.0", Clusters: []string{"eu"},
		Tenant: &v2alpha1.OperationUpgradedTenant{Blueprint: "standard", BlueprintNamespace: "vela-system", Since: &since, Path: []string{"corp", "acme"}, Attributes: map[string]string{"tier": "gold"},
			Projects: []v2alpha1.OperationRemovedProject{{Name: "api", Namespace: "acme-api", Environments: map[string]v2alpha1.OperationRemovedEnvironment{"prod": {Namespace: "acme-api", Clusters: []string{"eu"}}}}}}}
	op := NewUpgrade("up", acme, target, up, nil)
	require.Equal(t, "vela-system", op.Namespace)
	require.True(t, metav1.IsControlledBy(op, acme))
	require.Equal(t, "Tenant", op.OwnerReferences[0].Kind)
	for _, change := range []func(*v2alpha1.OperationUpgradedTenant){
		func(o *v2alpha1.OperationUpgradedTenant) { o.Since = &later }, func(o *v2alpha1.OperationUpgradedTenant) { o.Since = nil },
		func(o *v2alpha1.OperationUpgradedTenant) { o.Blueprint = "gold" }, func(o *v2alpha1.OperationUpgradedTenant) { o.BlueprintNamespace = "platform" }} {
		other := *up.DeepCopy()
		change(other.Tenant)
		require.NotEqual(t, op.Name, NewUpgrade("up", acme, target, other, nil).Name)
		c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(op.DeepCopy()).Build()
		got, err := CurrentUpgrade(ctx, c, acme, &other)
		require.NoError(t, err)
		require.Nil(t, got, "it is another upgrade")
		got, err = CurrentUpgrade(ctx, c, acme, &up)
		require.NoError(t, err)
		require.Equal(t, op.Name, got.Name)
	}

	tmpl := upgradeNamed("up", "", "")
	ofBlueprint(v2alpha1.OperationUpgrade{Blueprint: "standard"})(tmpl)
	schema, ok := StepContext(&tmpl.Spec).FieldValue(velaprocess.ContextUpgrade)
	require.True(t, ok)
	reads := UpgradeContext(&target, &up)
	require.NoError(t, schema.Unify(schema.Context().Encode(reads)).Err())
	require.Equal(t, "standard", reads["blueprint"])
	require.NotContains(t, reads, "addon")
	require.Len(t, reads["projects"], 1)
	info := ChangedInfo(op)
	require.Equal(t, "acme", info.Tenant.Name)
	require.Equal(t, []string{"corp", "acme"}, info.Tenant.Path)
	require.Equal(t, map[string]string{"tier": "gold"}, info.Tenant.Attributes)
}

func TestWhichClusterUpgradeATemplateIsFor(t *testing.T) {
	ctx := context.Background()
	named := func(name, region string, up v2alpha1.OperationUpgrade) *v2alpha1.OperationTemplate {
		tmpl := upgradeNamed(name, "", "")
		ofClusters(region, up)(tmpl)
		return tmpl
	}
	eu, us := named("eu", "eu", v2alpha1.OperationUpgrade{Blueprint: "std", Namespace: "infra", To: ">=2.0.0"}), named("us", "us", v2alpha1.OperationUpgrade{Blueprint: "std", Namespace: "infra"})
	tenants := upgradeNamed("tenants", "", "")
	ofBlueprint(v2alpha1.OperationUpgrade{Blueprint: "std", Namespace: "infra"})(tenants)
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(eu, us, tenants).Build()
	find := func(region string, of Upgradable, from, to string) string {
		sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Name: "c", Labels: map[string]string{"region": region}}}
		got, err := FindClusterUpgrade(ctx, cli, sc, of, from, to)
		require.NoError(t, err)
		if got == nil {
			return ""
		}
		return got.Name
	}
	std := ClusterUpgrade("infra", "std")
	require.Equal(t, "eu", find("eu", std, "1.0.0", "2.0.0"))
	require.Empty(t, find("eu", std, "1.0.0", "1.1.0"))
	require.Equal(t, "us", find("us", std, "1.0.0", "1.1.0"))
	require.Empty(t, find("asia", std, "1.0.0", "2.0.0"))
	require.Empty(t, find("us", ClusterUpgrade("", "std"), "1.0.0", "2.0.0"), "the blueprint of vela-system")
	require.Equal(t, "a cluster's blueprint infra/std is upgraded to >=2.0.0", RunsWhen(&eu.Spec.Attach))

	also := func(tmpl *v2alpha1.OperationTemplate) string {
		other, err := UpgradesAlso(ctx, cli, tmpl)
		require.NoError(t, err)
		return other
	}
	require.Empty(t, also(named("any", "", v2alpha1.OperationUpgrade{Blueprint: "std", Namespace: "infra"})), "they may have no cluster in common")
	require.Equal(t, "us", also(named("again", "us", v2alpha1.OperationUpgrade{Blueprint: "std", Namespace: "infra"})))

	require.NoError(t, cli.Create(ctx, named("any", "", v2alpha1.OperationUpgrade{Blueprint: "std", Namespace: "infra"})))
	_, err := FindClusterUpgrade(ctx, cli, &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"region": "us"}}}, std, "1.0.0", "2.0.0")
	require.ErrorContains(t, err, "any, us")
}

func TestTheOperationOfAClustersUpgrade(t *testing.T) {
	since, later := metav1.NewTime(time.Unix(1000, 0)), metav1.NewTime(time.Unix(2000, 0))
	eu := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "eu", UID: "live"}}
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "eu"}
	up := v2alpha1.OperationUpgraded{UID: "live", Namespace: "infra", From: "1.0.0", To: "2.0.0", Revision: "std-v1.0.0", Clusters: []string{"eu"},
		Cluster: &v2alpha1.OperationUpgradedCluster{Blueprint: "std", Since: &since}}
	op := NewUpgrade("run", eu, target, up, nil)
	require.Equal(t, "infra", op.Namespace)
	require.Equal(t, []string{"eu"}, op.Spec.Clusters)
	require.Equal(t, "SpokeCluster", op.OwnerReferences[0].Kind)
	require.Equal(t, "SpokeCluster eu", EndedFor(eu))
	require.Equal(t, ClusterUpgrade("infra", "std"), UpgradableOf(&target, &up))
	for _, change := range []func(*v2alpha1.OperationUpgradedCluster){
		func(o *v2alpha1.OperationUpgradedCluster) { o.Since = &later }, func(o *v2alpha1.OperationUpgradedCluster) { o.Since = nil },
		func(o *v2alpha1.OperationUpgradedCluster) { o.Blueprint = "edge" }} {
		other := *up.DeepCopy()
		change(other.Cluster)
		require.NotEqual(t, op.Name, NewUpgrade("run", eu, target, other, nil).Name)
		require.False(t, sameUpgrade(&up, &other))
	}
	require.True(t, sameUpgrade(&up, up.DeepCopy()))
	require.Equal(t, map[string]interface{}{"blueprint": "std", "from": "1.0.0", "to": "2.0.0", "namespace": "infra"}, UpgradeContext(&target, &up))
	require.Equal(t, `close({blueprint: string, from: string, to: string, namespace: string})`, UpgradeContextSchema(v2alpha1.OperationAttachScopeCluster))
}
