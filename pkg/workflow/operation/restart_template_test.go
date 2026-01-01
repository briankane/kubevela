/*
Copyright 2021 The KubeVela Authors.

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
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

// The steps of an Application made from a template are in its revision alone.
func TestAStepATemplateMadeIsRestarted(t *testing.T) {
	ctx := context.Background()
	step := func(name string, after ...string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "suspend", DependsOn: after}}
	}
	status := func(name string, phase workflowv1alpha1.WorkflowStepPhase) workflowv1alpha1.WorkflowStepStatus {
		return workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: name, Phase: phase}}
	}
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "cache", Namespace: "demo"},
		Spec: v1beta1.ApplicationSpec{Template: &v1beta1.ApplicationTemplateRef{Name: "redis", Version: "1.0.0"}}}
	app.Status.LatestRevision = &common.Revision{Name: "cache-v1"}
	app.Status.Workflow = &common.WorkflowStatus{Steps: []workflowv1alpha1.WorkflowStepStatus{
		status("one", workflowv1alpha1.WorkflowStepPhaseSucceeded), status("two", workflowv1alpha1.WorkflowStepPhaseFailed),
		status("three", workflowv1alpha1.WorkflowStepPhaseSucceeded)}}
	ran := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: "cache-v1", Namespace: "demo"}}
	ran.Spec.Application = *app.DeepCopy()
	ran.Spec.Application.Spec.Workflow = &v1beta1.Workflow{Mode: &wfv1alpha1.WorkflowExecuteMode{Steps: workflowv1alpha1.WorkflowModeDAG},
		Steps: []wfv1alpha1.WorkflowStep{step("one"), step("two"), step("three", "two")}}
	cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(app, ran).WithStatusSubresource(app).Build()

	require.NoError(t, NewApplicationWorkflowStepOperator(cli, io.Discard, app).Restart(ctx, "two"))
	now := &v1beta1.Application{}
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(app), now))
	require.Len(t, now.Status.Workflow.Steps, 1, "three runs after two")
	require.Equal(t, "one", now.Status.Workflow.Steps[0].Name)
	require.Nil(t, now.Spec.Workflow, "what the template makes is not written back")
}
