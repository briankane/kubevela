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

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func removes(scope v2alpha1.OperationAttachScope) v2alpha1.OperationAttach {
	return v2alpha1.OperationAttach{Scope: scope, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
}

func removalNamed(name string, scope v2alpha1.OperationAttachScope) *v2alpha1.OperationTemplate {
	t := templateIn("vela-system", name, plain("job"), plain(RemoveStepType))
	t.Spec.Attach, t.Spec.RunAs = removes(scope), &v2alpha1.OperationRunAs{ServiceAccountName: "offboarding"}
	return t
}

func TestWhatARemovalMaySay(t *testing.T) {
	for name, tc := range map[string]struct {
		change  func(*v2alpha1.OperationTemplate)
		refused string
	}{
		"of a Tenant":  {func(*v2alpha1.OperationTemplate) {}, ""},
		"of a Project": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Scope = v2alpha1.OperationAttachScopeProject }, ""},
		"of an Application": {func(o *v2alpha1.OperationTemplate) { o.Spec.Attach.Scope = v2alpha1.OperationAttachScopeApplication },
			"attach.hook.remove is for scope Tenant or Project"},
		"scope of a Tenant with no hook": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Attach.Hook, o.Spec.Workflow.Steps = nil, o.Spec.Workflow.Steps[:1]
		}, "give attach.hook.remove"},
		"with no account":     {func(o *v2alpha1.OperationTemplate) { o.Spec.RunAs = nil }, "spec.runAs.serviceAccountName: Required"},
		"outside vela-system": {func(o *v2alpha1.OperationTemplate) { o.Namespace = "team" }, "found in vela-system only"},
		"with nothing that removes": {func(o *v2alpha1.OperationTemplate) { o.Spec.Workflow.Steps = o.Spec.Workflow.Steps[:1] },
			"a removal needs a remove-target step"},
		"that removes twice": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Workflow.Steps = append(o.Spec.Workflow.Steps, plain(RemoveStepType))
		}, "spec.workflow.steps[2]: Forbidden: it goes once"},
		"that migrates": {func(o *v2alpha1.OperationTemplate) {
			o.Spec.Workflow.Steps = append(o.Spec.Workflow.Steps, plain(MigrateStepType))
		}, "migrate-component is for a template with attach.hook.migrate"},
	} {
		t.Run(name, func(t *testing.T) {
			tmpl := removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant)
			tc.change(tmpl)
			errs := CheckHook(tmpl)
			if tc.refused == "" {
				require.Empty(t, errs)
				return
			}
			require.Len(t, errs, 1)
			require.Contains(t, errs[0].Error(), tc.refused)
		})
	}
	stray := templateIn("vela-system", "backup", plain(RemoveStepType))
	require.Contains(t, CheckHook(stray).ToAggregate().Error(), "remove-target is for a template with attach.hook.remove")
	dispatches := removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant)
	dispatches.Spec.Workflow.Steps = append(dispatches.Spec.Workflow.Steps, plain(DispatchStepType))
	require.ErrorContains(t, CheckDispatches(&dispatches.Spec), "a removal has no one Application")
}

func TestTheTemplateOfARemoval(t *testing.T) {
	ctx := context.Background()
	tenant, project := removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant), removalNamed("bye", v2alpha1.OperationAttachScopeProject)
	theirs := removalNamed("mine", v2alpha1.OperationAttachScopeTenant)
	theirs.Namespace = "team"
	hub := func(objs ...client.Object) client.Client {
		return fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).Build()
	}
	c := hub(tenant, project, theirs, migrationNamed("up", "a", "b"))
	got, err := FindRemoval(ctx, c, v2alpha1.OperationAttachScopeTenant)
	require.NoError(t, err)
	require.Equal(t, "vela-system/goodbye", got.Namespace+"/"+got.Name)
	got, err = FindRemoval(ctx, c, v2alpha1.OperationAttachScopeProject)
	require.NoError(t, err)
	require.Equal(t, "bye", got.Name)
	got, err = FindRemoval(ctx, hub(project), v2alpha1.OperationAttachScopeTenant)
	require.NoError(t, err)
	require.Nil(t, got)

	again := removalNamed("again", v2alpha1.OperationAttachScopeTenant)
	other, err := RemovesAlso(ctx, c, again)
	require.NoError(t, err)
	require.Equal(t, "goodbye", other)
	other, err = RemovesAlso(ctx, c, tenant)
	require.NoError(t, err)
	require.Empty(t, other)
	_, err = FindRemoval(ctx, hub(tenant, again), v2alpha1.OperationAttachScopeTenant)
	require.ErrorContains(t, err, "removal of a Tenant: again, goodbye")
}

func TestTheOperationOfARemoval(t *testing.T) {
	tenant := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}
	name := func(target v2alpha1.OperationTarget, uid string) string {
		return NewRemoval("goodbye", target, v2alpha1.OperationRemoved{UID: types.UID(uid)}).Name
	}
	require.Regexp(t, "^remove-acme-[0-9a-f]+$", name(tenant, "1"))
	require.Equal(t, name(tenant, "1"), name(tenant, "1"))
	require.NotEqual(t, name(tenant, "1"), name(tenant, "2"), "one made again under the name")
	require.Regexp(t, "^remove-acme-api-[0-9a-f]+$", name(v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: "acme", Name: "api"}, "3"))

	op := NewRemoval("goodbye", tenant, v2alpha1.OperationRemoved{UID: "1"})
	require.Equal(t, "vela-system", op.Namespace)
	require.Equal(t, []string{"local"}, op.Spec.Clusters)
	require.True(t, op.Hooked())
	require.False(t, Removing(op))
	at := func(typ string, phase workflowv1alpha1.WorkflowStepPhase) {
		op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Steps: []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
			StepStatus: workflowv1alpha1.StepStatus{ID: "s", Type: typ, Phase: phase}}}}}}
	}
	at("job", workflowv1alpha1.WorkflowStepPhaseRunning)
	require.False(t, Removing(op))
	at(RemoveStepType, workflowv1alpha1.WorkflowStepPhasePending)
	require.False(t, Removing(op))
	at(RemoveStepType, workflowv1alpha1.WorkflowStepPhaseRunning)
	require.True(t, Removing(op))
	op.Status.Phase = v2alpha1.OperationPhaseCancelled
	require.False(t, Removing(op))
}

func TestWhatTheStepsOfARemovalRead(t *testing.T) {
	removed := v2alpha1.OperationRemoved{UID: "1", Namespace: "acme-api", TenantPath: []string{"root", "acme"}, TenantAttributes: map[string]string{"tier": "gold"},
		Projects: []v2alpha1.OperationRemovedProject{{Name: "api", Namespace: "acme-api", Environments: map[string]v2alpha1.OperationRemovedEnvironment{"prod": {Namespace: "acme-prod", Clusters: []string{"eu"}}}}}}
	project := NewRemoval("bye", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: "acme", Name: "api"}, removed)
	info := RemovedInfo(project)
	require.Equal(t, tenancyctx.Tenant{Name: "acme", Path: []string{"root", "acme"}, Attributes: map[string]string{"tier": "gold"}}, info.Tenant)
	require.Equal(t, tenancyctx.Project{Name: "api", Attributes: map[string]string{}, Environments: map[string]tenancyctx.Environment{"prod": {Namespace: "acme-prod", Clusters: []string{"eu"}}}}, info.Project)
	tenant := NewRemoval("goodbye", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}, removed)
	require.Empty(t, RemovedInfo(tenant).Project.Name, "which project would it be")

	got := RemovalContext(&removed)
	require.Equal(t, map[string]interface{}{"namespace": "acme-api", "projects": []interface{}{map[string]interface{}{"name": "api", "namespace": "acme-api",
		"attributes": map[string]interface{}{}, "environments": map[string]interface{}{"prod": map[string]interface{}{"namespace": "acme-prod", "clusters": []interface{}{"eu"}}}}}}, got)

	reads := func(tmpl *v2alpha1.OperationTemplate) bool {
		_, ok := StepContext(&tmpl.Spec).FieldValue(velaprocess.ContextRemoval)
		return ok
	}
	require.True(t, reads(removalNamed("goodbye", v2alpha1.OperationAttachScopeTenant)))
	require.False(t, reads(templateIn("vela-system", "backup", plain("job"))))
}
