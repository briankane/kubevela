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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/sources"
)

// ranAs is a run of the steps a, both (with the sub-steps x and y) and c, each of which ended as phases says. One that
// phases leaves out has not run.
func ranAs(mode oamv1alpha1.WorkflowMode, phases map[string]workflowv1alpha1.WorkflowStepPhase) *v2alpha1.Operation {
	base := func(name string) oamv1alpha1.WorkflowStepBase {
		return oamv1alpha1.WorkflowStepBase{Name: name, Type: "read", Outputs: oamv1alpha1.StepOutputs{{Name: name + "-said"}}}
	}
	both := oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "both", Type: "step-group"},
		SubSteps: []oamv1alpha1.WorkflowStepBase{base("x"), base("y")}}
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "failover", Namespace: "team"}, Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed,
		Template: &v2alpha1.OperationTemplateSnapshot{}}}
	op.Status.Template.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: base("a")}, both, {WorkflowStepBase: base("c")}}
	ws := v2alpha1.OperationWorkflowStatus{Phase: workflowv1alpha1.WorkflowStateFailed, Terminated: true, Finished: true,
		Mode: oamv1alpha1.WorkflowExecuteMode{Steps: mode, SubSteps: workflowv1alpha1.WorkflowModeStep}}
	status := func(name string) workflowv1alpha1.StepStatus {
		s := workflowv1alpha1.StepStatus{ID: name, Name: name, Phase: phases[name]}
		if s.Phase == workflowv1alpha1.WorkflowStepPhaseFailed {
			s.Reason = "FailedAfterRetries"
		}
		return s
	}
	for _, s := range op.Status.Template.Spec.Workflow.Steps {
		if phases[s.Name] == "" {
			continue
		}
		st := workflowv1alpha1.WorkflowStepStatus{StepStatus: status(s.Name)}
		for _, sub := range s.SubSteps {
			if phases[sub.Name] != "" {
				st.SubStepsStatus = append(st.SubStepsStatus, status(sub.Name))
			}
		}
		ws.Steps = append(ws.Steps, wrapSteps(st)...)
	}
	op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{ws}
	return op
}

var repeatable = &oamoperation.Assessment{Repeatable: map[string]bool{"read": true, "step-group": true}}

type phases = map[string]workflowv1alpha1.WorkflowStepPhase

func TestAStepRunsAloneOnlyWhereTheRestIsOver(t *testing.T) {
	const alone = "operation failover cannot run step "
	for name, tc := range map[string]struct {
		mode    oamv1alpha1.WorkflowMode
		ran     phases
		step    string
		refused string
	}{
		"the rest succeeded":                      {ran: phases{"a": "failed", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "succeeded"}, step: "a"},
		"one was skipped on its own account":      {ran: phases{"a": "succeeded", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "skipped"}, step: "a"},
		"one was skipped because it failed":       {ran: phases{"a": "failed", "both": "skipped", "c": "succeeded"}, step: "a", refused: alone + "a alone: both was skipped when it failed. Restart from it instead"},
		"one after it failed":                     {ran: phases{"a": "succeeded", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "failed"}, step: "a", refused: alone + "a alone: c failed. Restart from it instead"},
		"one before it failed":                    {ran: phases{"a": "failed", "both": "skipped", "c": "failed"}, step: "c"},
		"some have not run":                       {ran: phases{"a": "succeeded"}, step: "a", refused: alone + "a alone: both has not finished, c has not finished. Restart from it instead"},
		"one waits":                               {ran: phases{"a": "succeeded", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "suspending"}, step: "a", refused: alone + "a alone: c has not finished. Restart from it instead"},
		"a sub-step, the rest over":               {ran: phases{"a": "succeeded", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "succeeded"}, step: "x"},
		"a sub-step another was skipped for":      {ran: phases{"a": "succeeded", "both": "failed", "x": "failed", "y": "skipped", "c": "skipped"}, step: "x", refused: alone + "x alone: y was skipped when it failed, c was skipped when it failed. Restart from it instead"},
		"as a DAG, one that does not wait for it": {mode: workflowv1alpha1.WorkflowModeDAG, ran: phases{"a": "failed", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "failed"}, step: "a"},
		"as a DAG, one that would go on":          {mode: workflowv1alpha1.WorkflowModeDAG, ran: phases{"a": "failed", "c": "succeeded"}, step: "a", refused: alone + "a alone: both has not finished. Restart from it instead"},
	} {
		t.Run(name, func(t *testing.T) {
			if tc.mode == "" {
				tc.mode = workflowv1alpha1.WorkflowModeStep
			}
			op := ranAs(tc.mode, tc.ran)
			for _, force := range []bool{false, true} {
				err := Check(op, &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: tc.step, Only: true, Force: force}, repeatable)
				if tc.refused == "" {
					require.NoError(t, err)
				} else {
					require.EqualError(t, err, tc.refused, "force or not")
				}
			}
		})
	}
}

func TestWhatOnlyAndRefreshInputsGoWith(t *testing.T) {
	op := ranAs(workflowv1alpha1.WorkflowModeStep, phases{"a": "succeeded", "both": "succeeded", "c": "succeeded"})
	for _, tc := range []struct {
		request v2alpha1.OperationRequest
		refused string
	}{
		{v2alpha1.OperationRequest{Action: "restart", Only: true}, "only runs one step again, so it takes a step"},
		{v2alpha1.OperationRequest{Action: "restart", Only: true, Step: "a", FailedOnly: true}, "only and failedOnly do not go together"},
		{v2alpha1.OperationRequest{Action: "resume", Only: true, Step: "a"}, "only applies to a restart only"},
		{v2alpha1.OperationRequest{Action: "resume", RefreshInputs: true}, "refreshInputs applies to a restart only"},
	} {
		require.EqualError(t, Check(op, &tc.request, repeatable), tc.refused)
	}
}

func TestOnlyTheStepRunAloneIsAskedToBeSafe(t *testing.T) {
	op := ranAs(workflowv1alpha1.WorkflowModeStep, phases{"a": "failed", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "succeeded"})
	op.Status.Template.Spec.Workflow.Steps[2].Type = "promote"
	restart := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: "a"}
	require.ErrorContains(t, Check(op, restart, repeatable), "this runs c again")
	restart.Only = true
	require.NoError(t, Check(op, restart, repeatable))
	restart.Step = "c"
	require.ErrorContains(t, Check(op, restart, repeatable), "this runs c again")
}

func TestAStepRunAloneLeavesTheRestAsItWas(t *testing.T) {
	ctx := context.Background()
	for step, tc := range map[string]struct {
		steps, subs []string
		both        workflowv1alpha1.WorkflowStepPhase
		vars        []string
		attempted   string
	}{
		"a": {steps: []string{"both", "c"}, subs: []string{"x", "y"}, both: "succeeded", vars: []string{"x-said", "y-said", "c-said"}},
		"x": {steps: []string{"a", "both", "c"}, subs: []string{"y"}, both: "running", vars: []string{"a-said", "y-said", "c-said"}},
	} {
		t.Run(step, func(t *testing.T) {
			op := ranAs(workflowv1alpha1.WorkflowModeStep, phases{"a": "succeeded", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "succeeded"})
			ws := &op.Status.Workflows[0]
			ws.ContextBackend = &corev1.ObjectReference{Name: "kept", Namespace: "team"}
			ws.Children = []v2alpha1.OperationChild{{Name: "of-" + step, Step: step, Phase: "Succeeded"}, {Name: "of-c", Step: "c", Phase: "Succeeded"}}
			ws.Sources = []v2alpha1.OperationSourceStatus{{Name: "dr"}}
			cli := operationTestClient(t, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "kept", Namespace: "team"}, Data: map[string]string{
				"vars": `{"a-said": 1, "x-said": 1, "y-said": 1, "c-said": 1}`, sources.PinnedSourcesKey: "{}"}})
			require.NoError(t, Apply(ctx, cli, cli, op, &v2alpha1.OperationRequest{Action: "restart", Step: step, Only: true, Force: true}))

			var steps, subs []string
			for _, s := range op.Status.Workflows[0].Steps {
				steps = append(steps, s.Name)
				if s.Name == "both" {
					require.Equal(t, tc.both, s.Phase)
				}
				for _, sub := range s.SubStepsStatus {
					subs = append(subs, sub.Name)
				}
			}
			require.Equal(t, tc.steps, steps)
			require.Equal(t, tc.subs, subs)
			require.False(t, ws.Terminated || ws.Finished)
			require.Len(t, ws.Children, 1)
			require.Equal(t, "of-c", ws.Children[0].Name)
			require.Len(t, ws.Sources, 1)
			cm := &corev1.ConfigMap{}
			require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "team", Name: "kept"}, cm))
			for _, v := range []string{"a-said", "x-said", "y-said", "c-said"} {
				if contains(tc.vars, v) {
					require.Contains(t, cm.Data["vars"], v)
				} else {
					require.NotContains(t, cm.Data["vars"], v)
				}
			}
			require.Contains(t, cm.Data, sources.PinnedSourcesKey, "what it read of its sources stays")
		})
	}
}

func contains(in []string, s string) bool {
	for _, i := range in {
		if i == s {
			return true
		}
	}
	return false
}

func TestARestartThatRefreshesDropsWhatTheRunReadOfItsSources(t *testing.T) {
	ctx, asked := context.Background(), metav1.NewTime(time.Date(2026, 8, 6, 2, 0, 0, 0, time.UTC))
	for _, step := range []string{"", "c"} {
		t.Run("from "+step, func(t *testing.T) {
			op := ranAs(workflowv1alpha1.WorkflowModeStep, phases{"a": "succeeded", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "failed"})
			ws := &op.Status.Workflows[0]
			ws.ContextBackend = &corev1.ObjectReference{Name: "kept", Namespace: "team"}
			ws.Sources = []v2alpha1.OperationSourceStatus{{Name: "dr"}}
			cli := operationTestClient(t, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "kept", Namespace: "team"}, Data: map[string]string{
				"vars": `{"a-said": 1}`, sources.PinnedSourcesKey: "{}"}})
			require.NoError(t, Apply(ctx, cli, cli, op, &v2alpha1.OperationRequest{Action: "restart", Step: step, RefreshInputs: true, Force: true, Time: &asked}))
			require.Empty(t, ws.Sources)
			require.Equal(t, &asked, ws.SourcesRefreshedAt)
			cm := &corev1.ConfigMap{}
			if err := cli.Get(ctx, client.ObjectKey{Namespace: "team", Name: "kept"}, cm); step != "" {
				require.NoError(t, err)
				require.NotContains(t, cm.Data, sources.PinnedSourcesKey)
				require.Contains(t, cm.Data["vars"], "a-said")
			}

			// A later restart without it takes what the shared cache holds by then.
			op.Status.Phase = v2alpha1.OperationPhaseFailed
			require.NoError(t, Apply(ctx, cli, cli, op, &v2alpha1.OperationRequest{Action: "restart", Force: true}))
			require.Nil(t, ws.SourcesRefreshedAt)
		})
	}
}

func TestARefusalSaysWhichStepsAreInTheWay(t *testing.T) {
	op := ranAs(workflowv1alpha1.WorkflowModeStep, phases{"a": "succeeded", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "failed"})
	op.Status.Template.Spec.Workflow.Steps[2].Type = "promote"
	op.Status.Workflows[0].Cluster = "eu-1.dev"
	c := v2alpha1.OperationStepRef{Cluster: "eu-1.dev", Step: "c"}
	restart := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: "a"}

	causes := oamoperation.Causes(Check(op, restart, repeatable))
	require.Equal(t, []metav1.StatusCause{{Type: oamoperation.CauseNotRepeatable, Field: "status.workflows[eu-1.dev].steps[c]", Message: "no definition says step c is safe to run again"}}, causes)
	ref, ok := oamoperation.StepOf(causes[0])
	require.True(t, ok)
	require.Equal(t, c, ref)

	restart.Only = true
	require.Equal(t, []metav1.StatusCause{{Type: oamoperation.CauseNotAlone, Field: "status.workflows[eu-1.dev].steps[c]", Message: "c failed"}},
		oamoperation.Causes(Check(op, restart, repeatable)))

	op.Status.Phase, op.Status.Workflows[0].Phase = v2alpha1.OperationPhaseSucceeded, workflowv1alpha1.WorkflowStateSucceeded
	op.Status.Workflows[0].Steps[2].Phase = "succeeded"
	restart.Only = false
	causes = oamoperation.Causes(Check(op, restart, repeatable))
	require.Len(t, causes, 2)
	require.Equal(t, metav1.StatusCause{Type: oamoperation.CauseSucceeded, Field: "status.workflows[eu-1.dev]", Message: "it has Succeeded"}, causes[0])
	require.Equal(t, oamoperation.CauseNotRepeatable, causes[1].Type)
	_, ok = oamoperation.StepOf(causes[0])
	require.False(t, ok, "a cluster is not a step")

	require.Empty(t, oamoperation.Causes(Check(op, &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionResume}, repeatable)))
	require.Empty(t, oamoperation.Causes(nil))
}
