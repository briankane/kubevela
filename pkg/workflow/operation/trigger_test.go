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

package operation

import (
	"context"
	"testing"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/apptrigger"
)

func triggerApp(wf *common.WorkflowStatus) *v1beta1.Application {
	return &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "shop"},
		Status:     common.AppStatus{Workflow: wf},
	}
}

func step(name string, phase workflowv1alpha1.WorkflowStepPhase) workflowv1alpha1.WorkflowStepStatus {
	return workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: name, Phase: phase}}
}

func operate(t *testing.T, stored *v1beta1.Application, action v1beta1.ApplicationTriggerAction) (*v1beta1.Application, error) {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(stored).WithStatusSubresource(stored).Build()
	live := &v1beta1.Application{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(stored), live))
	err := NewTriggerOperator(cli).Operate(context.Background(), live, action)
	got := &v1beta1.Application{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(stored), got))
	return got, err
}

func TestTriggerOperatorLeavesAFinishedWorkflow(t *testing.T) {
	for _, typ := range []string{apptrigger.ActionSuspend, apptrigger.ActionTerminate, apptrigger.ActionResume} {
		got, err := operate(t, triggerApp(&common.WorkflowStatus{Finished: true, Terminated: true,
			Steps: []workflowv1alpha1.WorkflowStepStatus{step("deploy", workflowv1alpha1.WorkflowStepPhaseSucceeded)}}),
			v1beta1.ApplicationTriggerAction{Type: typ})
		require.NoError(t, err, typ)
		require.False(t, got.Status.Workflow.Suspend, typ)
	}
	_, err := operate(t, triggerApp(nil), v1beta1.ApplicationTriggerAction{Type: apptrigger.ActionSuspend})
	require.NoError(t, err, "a workflow that has not run has nothing to suspend")
}

func TestTriggerOperatorTerminatesARunningWorkflow(t *testing.T) {
	got, err := operate(t, triggerApp(&common.WorkflowStatus{
		Steps: []workflowv1alpha1.WorkflowStepStatus{step("deploy", workflowv1alpha1.WorkflowStepPhaseRunning)}}),
		v1beta1.ApplicationTriggerAction{Type: apptrigger.ActionTerminate})
	require.NoError(t, err)
	require.True(t, got.Status.Workflow.Terminated)
	require.Equal(t, workflowv1alpha1.WorkflowStepPhaseFailed, got.Status.Workflow.Steps[0].Phase)
}

func TestTriggerOperatorResumesASuspendedStep(t *testing.T) {
	got, err := operate(t, triggerApp(&common.WorkflowStatus{Suspend: true,
		Steps: []workflowv1alpha1.WorkflowStepStatus{
			step("deploy", workflowv1alpha1.WorkflowStepPhaseSucceeded),
			step("approve", workflowv1alpha1.WorkflowStepPhaseSuspending),
		}}),
		v1beta1.ApplicationTriggerAction{Type: apptrigger.ActionResume, Step: "approve"})
	require.NoError(t, err)
	require.False(t, got.Status.Workflow.Suspend)
	require.Equal(t, workflowv1alpha1.WorkflowStepPhaseRunning, got.Status.Workflow.Steps[1].Phase)
}

func TestTriggerOperatorSuspendsARunningWorkflow(t *testing.T) {
	got, err := operate(t, triggerApp(&common.WorkflowStatus{
		Steps: []workflowv1alpha1.WorkflowStepStatus{step("deploy", workflowv1alpha1.WorkflowStepPhaseRunning)}}),
		v1beta1.ApplicationTriggerAction{Type: apptrigger.ActionSuspend})
	require.NoError(t, err)
	require.True(t, got.Status.Workflow.Suspend)
}
