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
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// riskyHub has the template "run" with a step of each of types: "note" says it is idempotent, "risky" says nothing.
func riskyHub(t *testing.T, change func(*v2alpha1.OperationTemplate), types ...string) *hub {
	tmpl := hubTemplate(types...)
	if change != nil {
		change(tmpl)
	}
	risky := installed("vela-system", "risky", noteStep)
	unsafeStep(risky)
	return newHub(t, append(append([]client.Object{tmpl}, installed("vela-system", "note", noteStep)...), risky...)...)
}

// unsafeStep has the definition that installed made say nothing of whether it is idempotent.
func unsafeStep(objs []client.Object) {
	objs[1].(*v1beta1.DefinitionRevision).Spec.WorkflowStepDefinition.Spec.Idempotent = nil
}

func (h *hub) askAs(t *testing.T, op *v2alpha1.Operation, who string, action v2alpha1.OperationAction, force bool) {
	t.Helper()
	now := metav1.Now().Rfc3339Copy()
	op.Status.Request = &v2alpha1.OperationRequest{Action: action, By: who, Time: &now, Force: force}
	require.NoError(t, h.Client.Status().Update(context.Background(), op))
	h.settle(t, op)
}

func (h *hub) wrote(name string) (n int) {
	for _, w := range h.writes {
		if w.what == "team/"+name {
			n++
		}
	}
	return n
}

func lastAttempt(op *v2alpha1.Operation) v2alpha1.OperationAttempt {
	return op.Status.Attempts[len(op.Status.Attempts)-1]
}

func TestARiskyStepWaitsForSomebodyElse(t *testing.T) {
	h := riskyHub(t, nil, "note", "risky", "risky")
	op := h.run(t, "")
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	require.Equal(t, "waiting for 1 approval before stepb", op.Status.Message)
	require.Equal(t, []v2alpha1.OperationStepRef{{Cluster: localCluster, Step: "stepb"}}, op.Status.Approval.WaitingFor)
	require.Equal(t, 1, h.wrote("note-stepa"), "the steps before it run, so an approver sees how far it got")
	require.Zero(t, h.wrote("note-stepb"))

	h.askAs(t, op, "ann", v2alpha1.OperationActionApprove, false)
	require.Contains(t, lastAttempt(op).Refused, "created by ann, so somebody else must approve it")
	h.askAs(t, op, "bob", v2alpha1.OperationActionResume, false)
	require.Contains(t, lastAttempt(op).Refused, "waits for approval")
	require.Zero(t, h.wrote("note-stepb"), "a resume is no way round it")

	h.askAs(t, op, "bob", v2alpha1.OperationActionApprove, false)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Empty(t, op.Status.Message)
	require.Equal(t, 1, h.wrote("note-stepb"))
	require.Equal(t, 1, h.wrote("note-stepc"), "one approval is for the run, not for each step")
	require.Equal(t, "bob", op.Status.Approval.Approvals[0].By)
	require.Empty(t, op.Status.Approval.WaitingFor)
	require.NotNil(t, lastAttempt(op).EndTime)
}

func TestAnApprovalTakesAsManyPeopleAsItAsksFor(t *testing.T) {
	h := riskyHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		tmpl.Spec.Approval = &v2alpha1.OperationApproval{Count: ptr.To(int32(2))}
	}, "risky")
	op := h.run(t, "")
	require.Equal(t, "waiting for 2 approvals before stepa", op.Status.Message)
	h.askAs(t, op, "bob", v2alpha1.OperationActionApprove, false)
	require.Equal(t, "waiting for 1 approval before stepa", op.Status.Message)
	h.askAs(t, op, "bob", v2alpha1.OperationActionApprove, false)
	require.Contains(t, lastAttempt(op).Refused, "bob has approved operation run-1 already")
	require.Zero(t, h.wrote("note-stepa"))
	h.askAs(t, op, "carol", v2alpha1.OperationActionApprove, false)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase)
}

func TestAStepThatWouldBeSkippedAsksNobody(t *testing.T) {
	h := riskyHub(t, func(tmpl *v2alpha1.OperationTemplate) { tmpl.Spec.Workflow.Steps[0].If = "false" }, "risky", "note")
	op := h.run(t, "")
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Nil(t, op.Status.Approval)
	require.Zero(t, h.wrote("note-stepa"))
}

func TestWaitingForApprovalIsNotPartOfAStepsTimeout(t *testing.T) {
	h := riskyHub(t, func(tmpl *v2alpha1.OperationTemplate) { tmpl.Spec.Workflow.Steps[0].Timeout = "10m" }, "risky")
	op := h.run(t, "")
	op.Status.Workflows[0].Steps[0].FirstExecuteTime = metav1.NewTime(time.Now().Add(-time.Hour))
	require.NoError(t, h.Client.Status().Update(context.Background(), op))
	h.settle(t, op)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)
	h.askAs(t, op, "bob", v2alpha1.OperationActionApprove, false)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}

func TestAnApprovalThatNeverComesLapses(t *testing.T) {
	h := riskyHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		tmpl.Spec.Approval = &v2alpha1.OperationApproval{ExpiresAfter: &metav1.Duration{Duration: time.Hour}}
	}, "risky")
	op := h.run(t, "")
	require.WithinDuration(t, op.Status.Approval.Since.Add(time.Hour), op.Status.Approval.ExpiresAt.Time, time.Second)
	expires := op.Status.Approval.ExpiresAt.DeepCopy()
	h.settle(t, op)
	require.True(t, expires.Equal(op.Status.Approval.ExpiresAt), "looking again does not put it off")

	op.Status.Approval.ExpiresAt = &metav1.Time{Time: time.Now().Add(-time.Second)}
	h.askAs(t, op, "bob", v2alpha1.OperationActionApprove, false)
	require.Contains(t, lastAttempt(op).Refused, "and is over")
	require.Equal(t, v2alpha1.OperationPhaseCancelled, op.Status.Phase)
	require.Contains(t, op.Status.Message, "not approved by")
	require.Zero(t, h.wrote("note-stepa"))
	require.Empty(t, op.Status.Workflows[0].Steps[0].Attempts, "it never started")

	h.askAs(t, op, "bob", v2alpha1.OperationActionRestart, false)
	require.Empty(t, lastAttempt(op).Refused, "and so needs no force to start")
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
}

func TestARestartIsApprovedAgain(t *testing.T) {
	h := riskyHub(t, nil, "risky")
	op := h.run(t, "")
	h.askAs(t, op, "bob", v2alpha1.OperationActionApprove, false)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)

	h.askAs(t, op, "bob", v2alpha1.OperationActionRestart, true)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	require.Equal(t, 1, h.wrote("note-stepa"))
	h.askAs(t, op, "bob", v2alpha1.OperationActionApprove, false)
	require.Contains(t, lastAttempt(op).Refused, "restarted by bob")
	h.askAs(t, op, "ann", v2alpha1.OperationActionApprove, false)
	require.Contains(t, lastAttempt(op).Refused, "created by ann")
	h.askAs(t, op, "carol", v2alpha1.OperationActionApprove, false)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}

func TestARiskyGroupWaitsBeforeAnyOfItRuns(t *testing.T) {
	h := riskyHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "both", Type: "step-group"},
			SubSteps: []wfv1alpha1.WorkflowStepBase{{Name: "safe", Type: "note"}, {Name: "not", Type: "risky"}}}}
	})
	op := h.run(t, "")
	require.Equal(t, []v2alpha1.OperationStepRef{{Cluster: localCluster, Step: "both"}}, op.Status.Approval.WaitingFor)
	require.Zero(t, h.wrote("note-safe"))
	h.askAs(t, op, "bob", v2alpha1.OperationActionApprove, false)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, 1, h.wrote("note-not"))
}

func TestStepsBesideAHeldOneGoOn(t *testing.T) {
	h := riskyHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		tmpl.Spec.Workflow.Mode = &wfv1alpha1.WorkflowExecuteMode{Steps: workflowv1alpha1.WorkflowModeDAG}
	}, "risky", "note", "risky")
	op := h.run(t, "")
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	require.Equal(t, []v2alpha1.OperationStepRef{{Cluster: localCluster, Step: "stepa"}, {Cluster: localCluster, Step: "stepc"}}, op.Status.Approval.WaitingFor)
	require.Equal(t, 1, h.wrote("note-stepb"))
	h.askAs(t, op, "bob", v2alpha1.OperationActionApprove, false)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}

func TestAHeldRunIsLookedAtWhenItsApprovalLapses(t *testing.T) {
	h := riskyHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		tmpl.Spec.Approval = &v2alpha1.OperationApproval{ExpiresAfter: &metav1.Duration{Duration: 10 * time.Second}}
	}, "risky")
	op := h.run(t, "")
	r := &Reconciler{Client: h.Client, APIReader: h.Client, StepClient: h.Client}
	result, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(op)})
	require.NoError(t, err)
	require.LessOrEqual(t, result.RequeueAfter, 10*time.Second)
}
