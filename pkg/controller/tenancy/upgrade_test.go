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

package tenancy

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func upgradeHook(name, from, to string) *v2alpha1.OperationTemplate {
	tmpl := goodbye(name, v2alpha1.OperationAttachScopeTenant)
	tmpl.Spec.Attach.Hook = &v2alpha1.OperationHook{Upgrade: &v2alpha1.OperationUpgrade{Blueprint: "standard", From: from, To: to}}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "go", Type: operation.UpgradeStepType}}}
	return tmpl
}

func atUpgrade() v2alpha1.OperationStatus {
	step := workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{ID: "g", Name: "go", Type: operation.UpgradeStepType, Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}
	return v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseRunning, Workflows: []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: step}}}}}
}

func inPhase(phase v2alpha1.OperationPhase) v2alpha1.OperationStatus {
	return v2alpha1.OperationStatus{Phase: phase}
}

// publishes is version of the blueprint standard, whose one plane says that version in each project.
func (e *setupEnv) publishes(version string) {
	e.t.Helper()
	ctx := context.Background()
	p := plane("notes", version, `{}`, v1alpha1.PlaneScopes{Project: scope(cm("note", `{"data":{"version":"`+version+`"}}`))})
	b := blueprint("standard", version, inBlueprint("notes", version))
	for _, o := range []client.Object{p, b} {
		live := o.DeepCopyObject().(client.Object)
		if err := e.admin.Get(ctx, client.ObjectKeyFromObject(o), live); err != nil {
			e.create(o)
		} else {
			o.SetResourceVersion(live.GetResourceVersion())
			require.NoError(e.t, e.admin.Update(ctx, o))
		}
	}
	e.pass()
}

// has is the version that the project in namespace was set up with.
func (e *setupEnv) has(namespace string) string {
	e.t.Helper()
	c := e.cm(namespace, "note")
	if c == nil {
		return ""
	}
	return c.Data["version"]
}

func (e *setupEnv) upgradeHeld(tenant string) string {
	e.t.Helper()
	c := meta.FindStatusCondition(e.tenant(tenant).Status.Conditions, operation.ConditionUpgradeHeld)
	if c == nil {
		return ""
	}
	require.Equal(e.t, metav1.ConditionTrue, c.Status)
	return c.Reason
}

// upgrades are the Operations that upgrade tenant to version, whether or not they are over.
func (e *setupEnv) upgrades(tenant, version string) []*v2alpha1.Operation {
	e.t.Helper()
	all, err := operation.UpgradesOf(context.Background(), e.admin, e.tenant(tenant))
	require.NoError(e.t, err)
	var out []*v2alpha1.Operation
	for _, op := range all {
		if op.Spec.Upgrade.To == version {
			out = append(out, op)
		}
	}
	return out
}

func (e *setupEnv) upgrade(tenant, version string) *v2alpha1.Operation {
	e.t.Helper()
	ops := e.upgrades(tenant, version)
	require.Len(e.t, ops, 1)
	return ops[0]
}

func newProject(tenant, name string) *v1alpha1.Project {
	return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: tenancy.TenantNamespace(tenant), Name: name}}
}

func upgradeSetup(t *testing.T, hooks ...client.Object) *setupEnv {
	t.Helper()
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, true)
	e := startSetup(t)
	acme := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{AllowedDestinations: anywhere("local"), DeletionPolicy: v1alpha1.DeletionPolicyDelete}}
	acme.Spec.Attributes = map[string]string{"tier": "gold"}
	e.create(acme, newProject("acme", "api"))
	e.create(hooks...)
	e.follow("standard")
	e.publishes("1.2.0")
	require.Equal(t, "1.2.0", e.has("acme-api"), "a first blueprint waits for nothing")
	require.Empty(t, e.upgradeHeld("acme"))
	return e
}

func TestATenantStaysOnItsVersionUntilItsOperationSaysGo(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "<1.3.0", ">=1.3.0"))
	was := e.tenant("acme").Status.Blueprint
	e.publishes("1.3.0")
	require.Equal(t, "1.2.0", e.has("acme-api"))
	require.Equal(t, tenancy.RemovalWaitingForOperation, e.upgradeHeld("acme"))
	require.Equal(t, was, e.tenant("acme").Status.Blueprint)

	op := e.upgrade("acme", "1.3.0")
	require.Equal(t, "vela-system", op.Namespace)
	require.Equal(t, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}, op.Spec.Target)
	up := op.Spec.Upgrade
	require.Equal(t, []string{"1.2.0", "1.3.0", "standard-v1.2.0", "vela-tenant-acme"}, []string{up.From, up.To, up.Revision, up.Namespace})
	require.Equal(t, []string{"acme"}, up.Tenant.Path)
	require.Equal(t, map[string]string{"tier": "gold"}, up.Tenant.Attributes)
	require.Len(t, up.Tenant.Projects, 1)

	t.Run("and is kept as that version has it", func(t *testing.T) {
		e.create(newProject("acme", "web"))
		e.pass()
		require.Equal(t, "1.2.0", e.has("acme-web"), "a new project gets what the others have")
	})
	t.Run("also once it failed", func(t *testing.T) {
		e.say(op, inPhase(v2alpha1.OperationPhaseFailed))
		require.Equal(t, tenancy.RemovalOperationFailed, e.upgradeHeld("acme"))
		require.Equal(t, "1.2.0", e.has("acme-api"))
		require.Len(t, e.upgrades("acme", "1.3.0"), 1)
	})
	t.Run("and moves at the step", func(t *testing.T) {
		e.say(op, atUpgrade())
		require.Equal(t, "1.3.0", e.has("acme-api"))
		require.Equal(t, "1.3.0", e.has("acme-web"))
		require.Empty(t, e.upgradeHeld("acme"))
		now := e.tenant("acme").Status.Blueprint
		require.Equal(t, "standard-v1.3.0", now.Revision)
		require.NotNil(t, now.Since)
	})
}

func TestASkippedUpgradeGoesOn(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	e.publishes("1.3.0")
	status := inPhase(v2alpha1.OperationPhaseCancelled)
	status.Skipped = &v2alpha1.OperationSkipped{By: "ann", Time: metav1.Now()}
	e.say(e.upgrade("acme", "1.3.0"), status)
	require.Equal(t, "1.3.0", e.has("acme-api"))
}

func TestWhatHoldsNoTenant(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ">=2.0.0"))
	e.publishes("1.3.0")
	require.Equal(t, "1.3.0", e.has("acme-api"), "no template is for it")

	e.changeTenant("acme", func(t *v1alpha1.Tenant) {
		t.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "standard", Revision: "standard-v1.2.0"}
	})
	require.Equal(t, "1.2.0", e.has("acme-api"), "it goes back at once")
	require.Empty(t, e.upgradeHeld("acme"))

	e.create(plane("other", "3.0.0", `{}`, v1alpha1.PlaneScopes{Project: scope(cm("other", `{}`))}), blueprint("gold", "3.0.0", inBlueprint("other", "3.0.0")))
	e.pass()
	e.changeTenant("acme", func(t *v1alpha1.Tenant) { t.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "gold"} })
	require.NotNil(t, e.cm("acme-api", "other"), "another blueprint is no upgrade")
	require.Empty(t, e.upgrades("acme", "3.0.0"))
}

func TestThePlatformsTenantIsNotHeld(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	e.changeTenant(tenancy.PlatformTenant(), func(t *v1alpha1.Tenant) { t.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "standard"} })
	require.Equal(t, "standard-v1.2.0", e.tenant(tenancy.PlatformTenant()).Status.Blueprint.Revision)
	e.publishes("1.3.0")
	require.Equal(t, "standard-v1.3.0", e.tenant(tenancy.PlatformTenant()).Status.Blueprint.Revision)
	require.Empty(t, e.upgrades(tenancy.PlatformTenant(), "1.3.0"))
	require.Equal(t, "1.2.0", e.has("acme-api"))
}

func TestANewerVersionTakesOverAnUpgradeThatWaits(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	e.publishes("1.3.0")
	first := e.upgrade("acme", "1.3.0")
	e.publishes("1.4.0")
	require.Equal(t, "1.2.0", e.has("acme-api"))
	asked := e.upgrade("acme", "1.3.0").Status.Request
	require.NotNil(t, asked)
	require.Equal(t, []string{string(v2alpha1.OperationActionTerminate), "Tenant acme"}, []string{string(asked.Action), asked.By})
	next := e.upgrade("acme", "1.4.0")
	require.NotEqual(t, first.Name, next.Name)
	require.Equal(t, "1.2.0", next.Spec.Upgrade.From)
}

func TestANewerVersionWaitsForAnUpgradeThatWent(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	e.publishes("1.3.0")
	op := e.upgrade("acme", "1.3.0")
	e.say(op, atUpgrade())
	e.publishes("1.4.0")
	require.Equal(t, "1.3.0", e.has("acme-api"), "its last steps are of 1.3.0")
	require.Nil(t, e.upgrade("acme", "1.3.0").Status.Request)
	require.Empty(t, e.upgrades("acme", "1.4.0"))

	e.say(op, inPhase(v2alpha1.OperationPhaseSucceeded))
	require.Equal(t, "1.3.0", e.upgrade("acme", "1.4.0").Spec.Upgrade.From)
	require.Equal(t, "1.3.0", e.has("acme-api"))
}

func TestAnUpgradeThatIsTakenBackEnds(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	e.publishes("1.3.0")
	first := e.upgrade("acme", "1.3.0")
	pin := func(revision string) {
		e.changeTenant("acme", func(t *v1alpha1.Tenant) {
			t.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "standard", Revision: revision}
		})
	}
	pin("standard-v1.2.0")
	require.Empty(t, e.upgradeHeld("acme"))
	require.NotNil(t, e.upgrade("acme", "1.3.0").Status.Request)
	e.say(first, inPhase(v2alpha1.OperationPhaseCancelled))

	pin("standard-v1.3.0")
	require.Len(t, e.upgrades("acme", "1.3.0"), 2, "it is tried anew")
	require.Equal(t, "1.2.0", e.has("acme-api"))
}

func TestATenantThatWentBackIsHeldAgain(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	e.publishes("1.3.0")
	op := e.upgrade("acme", "1.3.0")
	e.say(op, atUpgrade())
	e.say(op, inPhase(v2alpha1.OperationPhaseSucceeded))
	require.Equal(t, "1.3.0", e.has("acme-api"))
	pin := func(revision string) {
		e.changeTenant("acme", func(t *v1alpha1.Tenant) {
			t.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "standard", Revision: revision}
		})
	}
	// When it came to be on a version is known to the second.
	time.Sleep(time.Second)
	pin("standard-v1.2.0")
	require.Equal(t, "1.2.0", e.has("acme-api"))
	pin("standard-v1.3.0")
	require.Equal(t, "1.2.0", e.has("acme-api"))
	require.Len(t, e.upgrades("acme", "1.3.0"), 2)
}

func TestTheTenantAboveMovesFirst(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	below := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "below"}, Spec: v1alpha1.TenantSpec{Parent: "acme", AllowedDestinations: anywhere("local")}}
	e.create(below, newProject("below", "app"))
	e.pass()
	require.Equal(t, "1.2.0", e.has("below-app"))

	e.publishes("1.3.0")
	require.Equal(t, tenancy.RemovalWaitingForOthers, e.upgradeHeld("below"))
	require.Empty(t, e.upgrades("below", "1.3.0"))
	op := e.upgrade("acme", "1.3.0")
	e.say(op, atUpgrade())
	require.Equal(t, "1.3.0", e.has("acme-api"))
	require.Equal(t, tenancy.RemovalWaitingForOthers, e.upgradeHeld("below"), "not before that is over")
	e.say(op, inPhase(v2alpha1.OperationPhaseSucceeded))
	require.Equal(t, "1.2.0", e.has("below-app"))
	require.Equal(t, []string{"acme", "below"}, e.upgrade("below", "1.3.0").Spec.Upgrade.Tenant.Path)
}

// withBelow is upgradeSetup with a Tenant below acme that names the blueprint itself, at revision or the newest.
func withBelow(t *testing.T, revision string, hooks ...client.Object) *setupEnv {
	t.Helper()
	e := upgradeSetup(t, hooks...)
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "below"}, Spec: v1alpha1.TenantSpec{Parent: "acme", AllowedDestinations: anywhere("local"),
		BlueprintRef: &v1alpha1.BlueprintRef{Name: "standard", Revision: revision}}}, newProject("below", "app"))
	e.pass()
	require.Equal(t, "1.2.0", e.has("below-app"))
	return e
}

func TestTheTenantAboveMovesFirstWhicheverIsLookedAtFirst(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	// It comes before acme in every pass.
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "aa"}, Spec: v1alpha1.TenantSpec{Parent: "acme", AllowedDestinations: anywhere("local")}}, newProject("aa", "app"))
	e.pass()
	e.publishes("1.3.0")
	require.Empty(t, e.upgrades("aa", "1.3.0"))
	require.Len(t, e.upgrades("acme", "1.3.0"), 1)
	require.Equal(t, tenancy.RemovalWaitingForOthers, e.upgradeHeld("aa"))
}

func TestATenantAboveThatStaysIsNotWaitedFor(t *testing.T) {
	e := withBelow(t, "", upgradeHook("up", "", ""))
	e.changeTenant("acme", func(t *v1alpha1.Tenant) {
		t.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "standard", Revision: "standard-v1.2.0"}
	})
	e.publishes("1.3.0")
	require.Empty(t, e.upgradeHeld("acme"))
	e.say(e.upgrade("below", "1.3.0"), atUpgrade())
	require.Equal(t, "1.3.0", e.has("below-app"))
	require.Equal(t, "1.2.0", e.has("acme-api"))
}

func TestATenantAboveThatIsThereIsNotWaitedFor(t *testing.T) {
	e := withBelow(t, "standard-v1.2.0", upgradeHook("up", "", ""))
	e.publishes("1.3.0")
	op := e.upgrade("acme", "1.3.0")
	e.say(op, atUpgrade())
	e.say(op, inPhase(v2alpha1.OperationPhaseSucceeded))
	e.publishes("1.4.0")
	require.Equal(t, tenancy.RemovalWaitingForOperation, e.upgradeHeld("acme"), "on its way to 1.4.0")

	e.changeTenant("below", func(t *v1alpha1.Tenant) { t.Spec.BlueprintRef.Revision = "standard-v1.3.0" })
	e.say(e.upgrade("below", "1.3.0"), atUpgrade())
	require.Equal(t, "1.3.0", e.has("below-app"))
}

func TestATenantAboveThatIsHeldIsWaitedForWithoutItsTemplate(t *testing.T) {
	hook := upgradeHook("up", "", "")
	e := withBelow(t, "", hook)
	e.publishes("1.3.0")
	e.say(e.upgrade("acme", "1.3.0"), inPhase(v2alpha1.OperationPhaseFailed))
	require.NoError(t, e.admin.Delete(context.Background(), hook))
	e.pass()
	require.Equal(t, "1.2.0", e.has("acme-api"))
	require.Equal(t, "1.2.0", e.has("below-app"))
	require.Equal(t, tenancy.RemovalWaitingForOthers, e.upgradeHeld("below"))
}

func TestATenantThatIsDeletedIsNotUpgraded(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""), goodbye("bye", v2alpha1.OperationAttachScopeTenant))
	e.publishes("1.3.0")
	op := e.upgrade("acme", "1.3.0")
	acme := e.tenant("acme")
	uid := e.remove(acme)
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}
	require.NotNil(t, e.upgrade("acme", "1.3.0").Status.Request)
	require.Nil(t, e.removal(target, uid), "it waits for the upgrade to end")
	require.Contains(t, e.held(acme).Message, op.Name)
	e.say(op, inPhase(v2alpha1.OperationPhaseCancelled))
	require.NotNil(t, e.removal(target, uid))
	require.Equal(t, "1.2.0", e.has("acme-api"))
	require.Len(t, e.upgrades("acme", "1.3.0"), 1)
}

func TestAVersionThatIsGoneIsNotMovedFrom(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	e.publishes("1.3.0")
	require.NoError(t, e.admin.Delete(context.Background(), &v1alpha1.TenantBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "standard-v1.2.0"}}))
	e.pass()
	require.Equal(t, "1.2.0", e.has("acme-api"))
	require.Equal(t, reasonRevisionMissing, ready(e.tenant("acme")).Reason)
	require.Equal(t, "standard-v1.2.0", e.tenant("acme").Status.Blueprint.Revision)
	require.Equal(t, tenancy.RemovalWaitingForOperation, e.upgradeHeld("acme"))
	e.say(e.upgrade("acme", "1.3.0"), atUpgrade())
	require.Equal(t, "1.3.0", e.has("acme-api"))
}

func TestTwoTemplatesForOneUpgradeHoldIt(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""), upgradeHook("up-too", "", ""))
	e.publishes("1.3.0")
	require.Equal(t, tenancy.RemovalOperationRefused, e.upgradeHeld("acme"))
	require.Equal(t, "1.2.0", e.has("acme-api"))
}

func TestAFailedUpgradeIsRestartedThroughItsTenant(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	ctx := context.Background()
	e.changeTenant("acme", func(t *v1alpha1.Tenant) { t.Spec.Admins = []v1alpha1.TenantAdmin{{Subject: group("leads")}} })
	lead, passer := e.as("lee", "leads"), e.as("pat", "nobody")
	mark := func(c client.Client, by string) error {
		return c.Patch(ctx, e.tenant("acme"), client.RawPatch(types.MergePatchType, []byte(`{"metadata":{"annotations":{"`+tenancy.AnnotationRestartUpgrade+`":"`+by+`"}}}`)))
	}
	refuses := func(why string, c client.Client, by string) {
		t.Helper()
		eventually(t, "a refusal: "+why, func() error {
			if err := mark(c, by); err == nil || !strings.Contains(err.Error(), why) {
				return fmt.Errorf("got %v", err)
			}
			return nil
		})
	}
	refuses("nothing to restart", lead, "lee")
	e.publishes("1.3.0")
	refuses("nothing to restart", lead, "lee")
	op := e.upgrade("acme", "1.3.0")
	failed := inPhase(v2alpha1.OperationPhaseFailed)
	failed.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{
		{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{ID: "b", Name: "backup", Type: "x", Phase: workflowv1alpha1.WorkflowStepPhaseFailed}}}}}}
	e.say(op, failed)
	require.Equal(t, tenancy.RemovalOperationFailed, e.upgradeHeld("acme"))
	require.Equal(t, "1.2.0", e.has("acme-api"))

	refuses("their own name", lead, "somebody")
	refuses("forbidden", passer, "pat")
	require.NoError(t, tenancy.RestartUpgrade(ctx, lead, e.tenant("acme")))
	e.pass()
	require.Empty(t, e.tenant("acme").Annotations[tenancy.AnnotationRestartUpgrade])
	asked := e.upgrade("acme", "1.3.0").Status.Request
	require.NotNil(t, asked)
	require.Equal(t, []string{string(v2alpha1.OperationActionRestart), "backup", "lee"}, []string{string(asked.Action), asked.Step, asked.By})
	require.Equal(t, tenancy.RemovalWaitingForOperation, e.upgradeHeld("acme"))

	t.Run("a mark that comes too late only goes", func(t *testing.T) {
		e.say(op, atUpgrade())
		require.NoError(t, mark(e.admin, "lee"))
		e.pass()
		require.Empty(t, e.tenant("acme").Annotations[tenancy.AnnotationRestartUpgrade])
		require.Nil(t, e.upgrade("acme", "1.3.0").Status.Request)
	})
}

func TestAnUpgradeSaysWhoMovedItsTenant(t *testing.T) {
	e := upgradeSetup(t, upgradeHook("up", "", ""))
	ctx := context.Background()
	by := func(who string, at time.Time) string {
		return `{"user":"` + who + `","time":"` + at.UTC().Format(time.RFC3339) + `"}`
	}
	publishes := func(version, who string) {
		b := &v1alpha1.TenantBlueprint{}
		require.NoError(t, e.admin.Get(ctx, client.ObjectKeyFromObject(blueprint("standard", version)), b))
		p := plane("notes", version, `{}`, v1alpha1.PlaneScopes{Project: scope(cm("note", `{"data":{"version":"`+version+`"}}`))})
		live := p.DeepCopy()
		require.NoError(t, e.admin.Get(ctx, client.ObjectKeyFromObject(p), live))
		p.SetResourceVersion(live.GetResourceVersion())
		require.NoError(t, e.admin.Update(ctx, p))
		to := blueprint("standard", version, inBlueprint("notes", version))
		to.SetResourceVersion(b.GetResourceVersion())
		metav1.SetMetaDataAnnotation(&to.ObjectMeta, oam.AnnotationVersionChangedBy, by(who, time.Now()))
		require.NoError(t, e.admin.Update(ctx, to))
		e.pass()
	}
	moved := func(version string) string {
		t.Helper()
		who := e.upgrade("acme", version).Spec.Upgrade.ChangedBy
		if who == nil {
			return ""
		}
		return who.User
	}
	follows := func(who string, at time.Time, revision string) {
		e.changeTenant("acme", func(t *v1alpha1.Tenant) {
			t.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "standard", Revision: revision}
			metav1.SetMetaDataAnnotation(&t.ObjectMeta, oam.AnnotationVersionChangedBy, by(who, at))
		})
	}
	publishes("1.3.0", "ann")
	require.Equal(t, "ann", moved("1.3.0"), "whoever published what it follows")
	e.publishes("1.4.0")
	require.Empty(t, moved("1.4.0"), "nobody is on record")
	follows("bob", time.Now().Add(-time.Hour), "")
	publishes("1.5.0", "ann")
	require.Equal(t, "ann", moved("1.5.0"), "it was published after bob had it follow")
	follows("bob", time.Now(), "standard-v1.2.0")
	publishes("1.6.0", "ann")
	follows("bob", time.Now(), "standard-v1.6.0")
	require.Equal(t, "bob", moved("1.6.0"), "bob pinned it")
	follows("bob", time.Now(), "standard-v1.2.0")
	publishes("1.7.0", "ann")
	follows("cat", time.Now().Add(time.Hour), "")
	require.Equal(t, "cat", moved("1.7.0"), "cat had it follow what was there already")
}
