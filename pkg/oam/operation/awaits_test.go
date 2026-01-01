/*
Copyright 2027 The KubeVela Authors.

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
	"testing"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestAStepThatWaitsForApprovalLetsNothingGo(t *testing.T) {
	for name, c := range map[string]struct {
		step   string
		letsGo func(*v2alpha1.Operation) bool
	}{
		"removal":   {RemoveStepType, RemovalLetGo},
		"reached":   {RemoveStepType, ReachedRemoval},
		"upgrade":   {UpgradeStepType, UpgradeLetGo},
		"migration": {MigrateStepType, func(op *v2alpha1.Operation) bool { return Migrating(op) != "" }},
	} {
		t.Run(name, func(t *testing.T) {
			step := v2alpha1.OperationWorkflowStepStatus{}
			step.Name, step.Type, step.ID, step.Phase = "go", c.step, "id", workflowv1alpha1.WorkflowStepPhaseRunning
			op := &v2alpha1.Operation{}
			op.Status.Phase = v2alpha1.OperationPhaseSuspended
			op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: "spoke", Steps: []v2alpha1.OperationWorkflowStepStatus{step}}}
			op.Status.Approval = &v2alpha1.OperationApprovalStatus{Needed: 1, WaitingFor: []v2alpha1.OperationStepRef{{Cluster: "spoke", Step: "go"}}}
			require.False(t, c.letsGo(op), "it waits for somebody to approve it")

			op.Status.Approval.WaitingFor[0].Cluster = "local"
			require.True(t, c.letsGo(op), "it is the step in another cluster that waits")

			op.Status.Approval.WaitingFor = nil
			require.True(t, c.letsGo(op), "it was approved")
		})
	}
}

func TestAnUpgradeThatWasNotApprovedDoesNotGo(t *testing.T) {
	step := v2alpha1.OperationWorkflowStepStatus{}
	step.Name, step.Type, step.Phase = "go", UpgradeStepType, workflowv1alpha1.WorkflowStepPhaseFailed
	op := &v2alpha1.Operation{}
	op.Status.Phase = v2alpha1.OperationPhaseFailed
	op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: "local", Steps: []v2alpha1.OperationWorkflowStepStatus{step}}}
	require.True(t, UpgradeLetGo(op), "the step ran, and failed once the upgrade had gone")
	op.Status.Approval = &v2alpha1.OperationApprovalStatus{Needed: 1, WaitingFor: []v2alpha1.OperationStepRef{{Cluster: "local", Step: "go"}}}
	require.False(t, UpgradeLetGo(op), "somebody rejected it before the step ran")
}
