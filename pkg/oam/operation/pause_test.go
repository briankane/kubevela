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
	"testing"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// pausing is an Operation on component db in clusters a and b, whose one step runs in a.
func pausing(change func(*v2alpha1.Operation)) *v2alpha1.Operation {
	now := metav1.Now()
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "maintain"}}
	op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "db"}
	op.Status.Phase, op.Status.FirstStepTime = v2alpha1.OperationPhaseRunning, &now
	op.Status.Template = &v2alpha1.OperationTemplateSnapshot{Spec: v2alpha1.OperationTemplateSpec{SuspendTargetReconciliation: true}}
	op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: "a", Steps: stepAt(workflowv1alpha1.WorkflowStepPhaseRunning)}, {Cluster: "b"}}
	if change != nil {
		change(op)
	}
	return op
}

func stepAt(phase workflowv1alpha1.WorkflowStepPhase) []v2alpha1.OperationWorkflowStepStatus {
	return []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "stop", Phase: phase}}}}
}

func TestWhereARunPausesItsTarget(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*v2alpha1.Operation)
		in     []string
	}{
		"in every cluster it is for, once a step runs in one": {in: []string{"a", "b"}},
		"not without the setting":                             {change: func(op *v2alpha1.Operation) { op.Status.Template.Spec.SuspendTargetReconciliation = false }},
		"not before it has read its template":                 {change: func(op *v2alpha1.Operation) { op.Status.Template = nil }},
		"from just before its first step": {in: []string{"a", "b"}, change: func(op *v2alpha1.Operation) {
			op.Status.FirstStepTime, op.Status.Workflows[0].Steps = nil, nil
			op.Status.Starting = []v2alpha1.OperationStepRef{{Cluster: "b", Step: "stop"}}
		}},
		"not while its first step waits for approval": {change: func(op *v2alpha1.Operation) {
			op.Status.Approval = &v2alpha1.OperationApprovalStatus{WaitingFor: []v2alpha1.OperationStepRef{{Cluster: "a", Step: "stop"}}}
		}},
		"not after a restart, until a step runs again": {change: func(op *v2alpha1.Operation) {
			op.Status.FirstStepTime, op.Status.Workflows[0].Steps = nil, stepAt(workflowv1alpha1.WorkflowStepPhaseSucceeded)
		}},
		"not for a step that is skipped": {change: func(op *v2alpha1.Operation) {
			op.Status.Workflows[0].Steps = stepAt(workflowv1alpha1.WorkflowStepPhaseSkipped)
		}},
		"while it is suspended half way": {in: []string{"a", "b"}, change: func(op *v2alpha1.Operation) {
			op.Status.Phase, op.Status.Workflows[0].Phase = v2alpha1.OperationPhaseSuspended, workflowv1alpha1.WorkflowStateSuspending
			op.Status.Workflows[0].Steps = stepAt(workflowv1alpha1.WorkflowStepPhaseSucceeded)
		}},
		"no longer in a cluster it is over in": {in: []string{"b"}, change: func(op *v2alpha1.Operation) {
			op.Status.Workflows[0].Phase = workflowv1alpha1.WorkflowStateFailed
			op.Status.Workflows[1].Steps = stepAt(workflowv1alpha1.WorkflowStepPhaseRunning)
		}},
		"in a cluster it has yet to reach, though it is over in the first": {in: []string{"b"}, change: func(op *v2alpha1.Operation) {
			op.Status.Workflows[0].Phase, op.Status.Workflows[0].Steps = workflowv1alpha1.WorkflowStateSucceeded, stepAt(workflowv1alpha1.WorkflowStepPhaseSucceeded)
		}},
		"no longer once it is over":      {change: func(op *v2alpha1.Operation) { op.Status.Phase = v2alpha1.OperationPhaseFailed }},
		"no longer once it is cancelled": {change: func(op *v2alpha1.Operation) { op.Status.Phase = v2alpha1.OperationPhaseCancelled }},
		"nothing without an Application": {change: func(op *v2alpha1.Operation) { op.Spec.Target = nil }},
	} {
		t.Run(name, func(t *testing.T) { require.Equal(t, c.in, PausedIn(pausing(c.change))) })
	}
}

func TestWhatARunPauses(t *testing.T) {
	op := pausing(nil)
	require.True(t, Pauses(op, "db", "a"))
	require.True(t, Pauses(op, "db", "b"), "it is about to run there")
	require.False(t, Pauses(op, "db", "c"), "it does not run there")
	require.False(t, Pauses(op, "cache", "a"), "another component")
	require.False(t, Pauses(op, "", "a"), "what is no component's")
	whole := pausing(func(op *v2alpha1.Operation) {
		op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}
	})
	require.True(t, Pauses(whole, "cache", "a"))
	require.True(t, Pauses(whole, "", "a"))
	require.False(t, Pauses(whole, "cache", "c"))
	whole.Status.Template.Spec.Attach.RunOnce = true
	require.True(t, Pauses(whole, "cache", "c"), "it runs once for every cluster")
}

func TestWhichRunsMayPauseAnApplication(t *testing.T) {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "shop"}}
	require.True(t, MayPause(pausing(nil), app))
	require.True(t, MayPause(pausing(func(op *v2alpha1.Operation) { op.Status.Template = nil }), app), "its template may say so")
	require.False(t, MayPause(pausing(func(op *v2alpha1.Operation) { op.Namespace = "dev" }), app))
	require.False(t, MayPause(pausing(func(op *v2alpha1.Operation) { op.Spec.Target.Application = "other" }), app))
	require.False(t, MayPause(pausing(func(op *v2alpha1.Operation) { op.Spec.Target = nil }), app))
	require.False(t, MayPause(pausing(func(op *v2alpha1.Operation) { op.Status.Phase = v2alpha1.OperationPhaseSucceeded }), app))
}
