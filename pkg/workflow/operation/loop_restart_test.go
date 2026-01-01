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

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

type passes [][2]string

// looped is a run of loop and then of tell, which was skipped if loop failed. ran are the loop's passes and how each ended.
func looped(loop oamv1alpha1.WorkflowStep, phase workflowv1alpha1.WorkflowStepPhase, ran passes) *v2alpha1.Operation {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "nightly", Namespace: "team"}, Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed,
		Template: &v2alpha1.OperationTemplateSnapshot{}}}
	op.Status.Template.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{loop, {WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "tell", Type: "read"}}}
	st, tell := workflowv1alpha1.WorkflowStepStatus{StepStatus: stepRan(loop.Name, phase)}, stepRan("tell", workflowv1alpha1.WorkflowStepPhaseSkipped)
	st.ID = "loop-id"
	if phase == workflowv1alpha1.WorkflowStepPhaseSucceeded {
		tell.Phase = phase
	}
	for _, p := range ran {
		st.SubStepsStatus = append(st.SubStepsStatus, stepRan(p[0], workflowv1alpha1.WorkflowStepPhase(p[1])))
	}
	op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Phase: workflowv1alpha1.WorkflowStateFailed, ContextBackend: &corev1.ObjectReference{Name: "kept", Namespace: "team"},
		Mode: oamv1alpha1.WorkflowExecuteMode{Steps: workflowv1alpha1.WorkflowModeStep, SubSteps: workflowv1alpha1.WorkflowModeStep}, Steps: wrapSteps(st, workflowv1alpha1.WorkflowStepStatus{StepStatus: tell})}}
	return op
}

func stepRan(name string, phase workflowv1alpha1.WorkflowStepPhase) workflowv1alpha1.StepStatus {
	s := workflowv1alpha1.StepStatus{ID: name, Name: name, Phase: phase}
	if phase == workflowv1alpha1.WorkflowStepPhaseFailed {
		s.Reason = "FailedAfterRetries"
	}
	return s
}

func loop(mode oamv1alpha1.WorkflowMode, key []string, subs ...string) oamv1alpha1.WorkflowStep {
	s := oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "save", Type: "read"},
		ForEach: &oamv1alpha1.ForEach{Mode: mode, Key: key, Items: &apiextensionsv1.JSON{Raw: []byte(`[1,2,3]`)}}}
	for _, sub := range subs {
		s.Type = "step-group"
		s.Mode = workflowv1alpha1.WorkflowModeStep
		s.SubSteps = append(s.SubSteps, oamv1alpha1.WorkflowStepBase{Name: sub, Type: "read"})
	}
	return s
}

func left(op *v2alpha1.Operation) []string {
	var out []string
	for _, s := range op.Status.Workflows[0].Steps {
		out = append(out, s.Name)
		for _, sub := range s.SubStepsStatus {
			out = append(out, sub.Name)
		}
	}
	return out
}

func TestARestartFromAPassOfALoop(t *testing.T) {
	ctx := context.Background()
	key := []string{"name"}
	for name, tc := range map[string]struct {
		loop oamv1alpha1.WorkflowStep
		ran  passes
		vars map[string]string
		step string
		left []string
	}{
		"in order, runs it and the passes after it": {loop: loop("", nil), ran: passes{{"save-0", "succeeded"}, {"save-1", "failed"}, {"save-2", "skipped"}}, step: "save-1",
			left: []string{"save", "save-0"}},
		"in parallel, runs it alone": {loop: loop(workflowv1alpha1.WorkflowModeDAG, nil), ran: passes{{"save-0", "succeeded"}, {"save-1", "failed"}, {"save-2", "succeeded"}}, step: "save-1",
			left: []string{"save", "save-0", "save-2"}},
		"of a group, from the sub-step on": {loop: loop("", nil, "dump", "copy"), ran: passes{{"save-0-dump", "succeeded"}, {"save-0-copy", "failed"}, {"save-1-dump", "skipped"}, {"save-1-copy", "skipped"}}, step: "save-0-copy",
			left: []string{"save", "save-0-dump"}},
		"named by its item's key": {loop: loop("", key), ran: passes{{"save-eu", "failed"}, {"save-us", "skipped"}}, vars: map[string]string{"loop-id.for-each-keys": `["eu","us"]`}, step: "save-eu",
			left: []string{"save"}},
		"the whole loop": {loop: loop("", nil), ran: passes{{"save-0", "succeeded"}, {"save-1", "failed"}}, step: "save"},
	} {
		t.Run(name, func(t *testing.T) {
			op := looped(tc.loop, workflowv1alpha1.WorkflowStepPhaseFailed, tc.ran)
			data := map[string]string{"vars": `{}`, "loop-id.for-each-items": `[1,2,3]`}
			for k, v := range tc.vars {
				data[k] = v
			}
			cli := operationTestClient(t, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "kept", Namespace: "team"}, Data: data})
			require.NoError(t, Apply(ctx, cli, cli, op, &v2alpha1.OperationRequest{Action: "restart", Step: tc.step, Force: true}))
			require.Equal(t, tc.left, left(op))
			cm := &corev1.ConfigMap{}
			require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "team", Name: "kept"}, cm))
			if tc.step == "save" {
				require.NotContains(t, cm.Data, "loop-id.for-each-items", "its list is worked out again")
			} else {
				require.Contains(t, cm.Data, "loop-id.for-each-items", "it goes on with the same items")
				require.Equal(t, workflowv1alpha1.WorkflowStepPhaseRunning, op.Status.Workflows[0].Steps[0].Phase)
			}
		})
	}
}

func TestAPassRunsAloneOnlyWhereTheRestIsOver(t *testing.T) {
	const failed, succeeded = workflowv1alpha1.WorkflowStepPhaseFailed, workflowv1alpha1.WorkflowStepPhaseSucceeded
	key := []string{"name"}
	for name, tc := range map[string]struct {
		loop    oamv1alpha1.WorkflowStep
		phase   workflowv1alpha1.WorkflowStepPhase
		reason  string
		ran     passes
		step    string
		left    []string
		refused string
	}{
		"the rest succeeded": {loop: loop("", nil), phase: succeeded, ran: passes{{"save-0", "succeeded"}, {"save-1", "succeeded"}}, step: "save-0", left: []string{"save", "save-1", "tell"}},
		"by key":             {loop: loop("", key), phase: succeeded, ran: passes{{"save-eu", "succeeded"}, {"save-us", "succeeded"}}, step: "save-eu", left: []string{"save", "save-us", "tell"}},
		"a step of a group": {loop: loop("", nil, "dump", "copy"), phase: succeeded, ran: passes{{"save-0-dump", "succeeded"}, {"save-0-copy", "succeeded"}, {"save-1-dump", "succeeded"}, {"save-1-copy", "succeeded"}},
			step: "save-0-dump", left: []string{"save", "save-0-copy", "save-1-dump", "save-1-copy", "tell"}},
		"later passes were skipped for it": {loop: loop("", nil), phase: failed, ran: passes{{"save-0", "failed"}, {"save-1", "skipped"}}, step: "save-0",
			refused: "save-1 was skipped when it failed, tell was skipped when it failed"},
		"by key, later passes were skipped for it": {loop: loop("", key), phase: failed, ran: passes{{"save-eu", "failed"}, {"save-us", "skipped"}}, step: "save-eu",
			refused: "save-us was skipped when it failed, tell was skipped when it failed"},
		"the loop was cut short": {loop: loop("", nil), phase: failed, reason: "Terminate", ran: passes{{"save-0", "succeeded"}}, step: "save-0",
			refused: "save has not finished"},
	} {
		t.Run(name, func(t *testing.T) {
			op := looped(tc.loop, tc.phase, tc.ran)
			if tc.reason != "" {
				op.Status.Workflows[0].Steps[0].Reason = tc.reason
			}
			data := map[string]string{"vars": `{}`}
			if tc.loop.ForEach.Key != nil {
				data["loop-id.for-each-keys"] = `["eu","us"]`
			}
			cli := operationTestClient(t, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "kept", Namespace: "team"}, Data: data})
			err := Apply(context.Background(), cli, cli, op, &v2alpha1.OperationRequest{Action: "restart", Step: tc.step, Only: true, Force: true})
			if tc.refused != "" {
				require.EqualError(t, err, "operation nightly cannot run step "+tc.step+" alone: "+tc.refused+". Restart from it instead")
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.left, left(op))
		})
	}
}

func TestALoopIsAsSafeToRunAgainAsWhatItRepeats(t *testing.T) {
	alike := loop("", []string{"name"}, "db-copy", "copy")
	alike.SubSteps[0].Type = "write"
	for name, tc := range map[string]struct {
		loop  oamv1alpha1.WorkflowStep
		ran   passes
		safe  []string
		step  string
		again string
	}{
		"a safe step":                                 {loop: loop("", nil), ran: passes{{"save-0", "succeeded"}, {"save-1", "failed"}}, safe: []string{"read"}, step: "save-1"},
		"by key":                                      {loop: loop("", []string{"name"}), ran: passes{{"save-eu", "succeeded"}, {"save-us", "failed"}}, safe: []string{"read"}, step: "save-us"},
		"an unsafe one is named by the pass":          {loop: loop("", nil), ran: passes{{"save-0", "succeeded"}, {"save-1", "failed"}}, step: "save-1", again: "save-1"},
		"or once, where the whole loop is":            {loop: loop("", nil), ran: passes{{"save-0", "succeeded"}, {"save-1", "failed"}}, step: "save", again: "save"},
		"as is what an unsafe group repeats":          {loop: loop("", nil, "dump", "copy"), ran: passes{{"save-0-dump", "succeeded"}, {"save-0-copy", "succeeded"}, {"save-1-dump", "failed"}}, safe: []string{"step-group"}, step: "save", again: "dump, copy"},
		"where one sub-step's name ends in another's": {loop: alike, ran: passes{{"save-eu-db-copy", "failed"}}, safe: []string{"step-group", "read"}, step: "save-eu-db-copy", again: "save-eu-db-copy"},
	} {
		t.Run(name, func(t *testing.T) {
			safe := &oamoperation.Assessment{Repeatable: map[string]bool{}}
			for _, s := range tc.safe {
				safe.Repeatable[s] = true
			}
			err := Check(looped(tc.loop, workflowv1alpha1.WorkflowStepPhaseFailed, tc.ran), &v2alpha1.OperationRequest{Action: "restart", Step: tc.step}, safe)
			if tc.again == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, "this runs "+tc.again+" again")
			}
		})
	}
}

func TestInParallelARestartTakesTheStepsThatReadItsOutput(t *testing.T) {
	op := ranAs(workflowv1alpha1.WorkflowModeDAG, phases{"a": "failed", "both": "succeeded", "x": "succeeded", "y": "succeeded", "c": "succeeded"})
	op.Status.Template.Spec.Workflow.Steps[2].Properties = &runtime.RawExtension{Raw: []byte(`{"from":"$(steps.a.outputs['a-said'])"}`)}
	cli := operationTestClient(t)
	require.NoError(t, Apply(context.Background(), cli, cli, op, &v2alpha1.OperationRequest{Action: "restart", Step: "a", Force: true}))
	require.Equal(t, []string{"both", "x", "y"}, left(op))
}
