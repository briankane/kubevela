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
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/people"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// wrapSteps is the test-side counterpart to the package's own unwrapSteps --
// builds fixture Steps from plain engine-shaped WorkflowStepStatus entries.
func wrapSteps(steps ...workflowv1alpha1.WorkflowStepStatus) []v2alpha1.OperationWorkflowStepStatus {
	out := make([]v2alpha1.OperationWorkflowStepStatus, len(steps))
	for i, s := range steps {
		out[i] = v2alpha1.OperationWorkflowStepStatus{WorkflowStepStatus: s}
	}
	return out
}

// engineShape extracts the subset of ws that used to live on the inlined
// WorkflowRunStatus, for tests that assert against that shape directly.
func engineShape(ws v2alpha1.OperationWorkflowStatus) workflowv1alpha1.WorkflowRunStatus {
	return workflowv1alpha1.WorkflowRunStatus{Suspend: ws.Suspend, Steps: unwrapSteps(ws.Steps)}
}

func operationTestClient(t *testing.T, objects ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))
	return fake.NewClientBuilder().
		WithScheme(scheme).
		WithStatusSubresource(&v2alpha1.Operation{}).
		WithObjects(objects...).
		Build()
}

// act does action to op as the controller does, and stores the result.
func act(ctx context.Context, cli client.Client, op *v2alpha1.Operation, action v2alpha1.OperationAction, step string) error {
	if err := Apply(ctx, cli, cli, op, &v2alpha1.OperationRequest{Action: action, Step: step, Force: action == v2alpha1.OperationActionRestart}); err != nil {
		return err
	}
	return cli.Status().Update(ctx, op)
}

func TestOperationSuspend(t *testing.T) {
	ctx := context.Background()

	testCases := map[string]struct {
		op          *v2alpha1.Operation
		step        string
		expected    workflowv1alpha1.WorkflowRunStatus
		expectedErr string
	}{
		"terminated": {
			op: &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{Name: "terminated"},
				Status:     v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSucceeded},
			},
			expectedErr: "is Succeeded, and only a Running one can be suspended",
		},
		"suspend all": {
			op: &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{Name: "suspend-all"},
				Status: v2alpha1.OperationStatus{
					Phase: v2alpha1.OperationPhaseRunning,
					Workflows: []v2alpha1.OperationWorkflowStatus{{
						Steps: wrapSteps(
							workflowv1alpha1.WorkflowStepStatus{
								StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseRunning},
								SubStepsStatus: []workflowv1alpha1.StepStatus{
									{Name: "sub1", Phase: workflowv1alpha1.WorkflowStepPhaseRunning},
								},
							},
							workflowv1alpha1.WorkflowStepStatus{
								StepStatus: workflowv1alpha1.StepStatus{Name: "step2", Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded},
							},
						),
					}},
				},
			},
			expected: workflowv1alpha1.WorkflowRunStatus{
				Suspend: true,
				Steps: []workflowv1alpha1.WorkflowStepStatus{
					{
						StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending},
						SubStepsStatus: []workflowv1alpha1.StepStatus{
							{Name: "sub1", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending},
						},
					},
					{
						StepStatus: workflowv1alpha1.StepStatus{Name: "step2", Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded},
					},
				},
			},
		},
		"suspend specific step": {
			step: "step1",
			op: &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{Name: "suspend-step"},
				Status: v2alpha1.OperationStatus{
					Phase: v2alpha1.OperationPhaseRunning,
					Workflows: []v2alpha1.OperationWorkflowStatus{{
						Steps: wrapSteps(
							workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseRunning}},
							workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step2", Phase: workflowv1alpha1.WorkflowStepPhaseRunning}},
						),
					}},
				},
			},
			expected: workflowv1alpha1.WorkflowRunStatus{
				Suspend: true,
				Steps: []workflowv1alpha1.WorkflowStepStatus{
					{StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}},
					{StepStatus: workflowv1alpha1.StepStatus{Name: "step2", Phase: workflowv1alpha1.WorkflowStepPhaseRunning}},
				},
			},
		},
		"step not found": {
			step: "missing",
			op: &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{Name: "step-not-found"},
				Status: v2alpha1.OperationStatus{
					Phase:     v2alpha1.OperationPhaseRunning,
					Workflows: []v2alpha1.OperationWorkflowStatus{{}},
				},
			},
			expectedErr: "has run no step missing",
		},
		"no workflow started yet": {
			op: &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{Name: "not-started"},
				Status:     v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhasePending},
			},
			expectedErr: "is Pending, and only a Running one can be suspended",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			r := require.New(t)
			cli := operationTestClient(t)
			r.NoError(cli.Create(ctx, tc.op))

			var err error
			if tc.step == "" {
				err = act(ctx, cli, tc.op, "suspend", "")
			} else {
				err = act(ctx, cli, tc.op, "suspend", tc.step)
			}
			if tc.expectedErr != "" {
				r.Error(err)
				r.Contains(err.Error(), tc.expectedErr)
				return
			}
			r.NoError(err)

			got := &v2alpha1.Operation{}
			r.NoError(cli.Get(ctx, client.ObjectKeyFromObject(tc.op), got))
			r.Equal(tc.expected, engineShape(got.Status.Workflows[0]))
		})
	}
}

func TestOperationResume(t *testing.T) {
	ctx := context.Background()

	testCases := map[string]struct {
		op          *v2alpha1.Operation
		step        string
		expected    workflowv1alpha1.WorkflowRunStatus
		expectedErr string
	}{
		"not suspended": {
			// A hard error, not a silent no-op: the CLI unconditionally
			// polls to terminal after Resume returns nil, so no-op'ing here
			// would let that poll misreport some unrelated later
			// completion as if this resume caused it.
			op: &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{Name: "not-suspended"},
				Status: v2alpha1.OperationStatus{
					Phase:     v2alpha1.OperationPhaseRunning,
					Workflows: []v2alpha1.OperationWorkflowStatus{{}},
				},
			},
			expectedErr: "is Running, and only a Suspended one can be resumed",
		},
		"resume all": {
			op: &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{Name: "resume-all"},
				Status: v2alpha1.OperationStatus{
					Phase: v2alpha1.OperationPhaseSuspended,
					Workflows: []v2alpha1.OperationWorkflowStatus{{
						Suspend: true,
						Steps: wrapSteps(
							workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}},
						),
					}},
				},
			},
			expected: workflowv1alpha1.WorkflowRunStatus{
				Steps: []workflowv1alpha1.WorkflowStepStatus{
					{StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseRunning}},
				},
			},
		},
		"resume specific step": {
			step: "step1",
			op: &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{Name: "resume-step"},
				Status: v2alpha1.OperationStatus{
					Phase: v2alpha1.OperationPhaseSuspended,
					Workflows: []v2alpha1.OperationWorkflowStatus{{
						Suspend: true,
						Steps: wrapSteps(
							workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}},
							workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step2", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}},
						),
					}},
				},
			},
			expected: workflowv1alpha1.WorkflowRunStatus{
				Steps: []workflowv1alpha1.WorkflowStepStatus{
					{StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseRunning}},
					{StepStatus: workflowv1alpha1.StepStatus{Name: "step2", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}},
				},
			},
		},
		"step not found": {
			step: "missing",
			op: &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{Name: "resume-not-found"},
				Status: v2alpha1.OperationStatus{
					Phase:     v2alpha1.OperationPhaseSuspended,
					Workflows: []v2alpha1.OperationWorkflowStatus{{Suspend: true}},
				},
			},
			expectedErr: "has run no step missing",
		},
	}

	for name, tc := range testCases {
		t.Run(name, func(t *testing.T) {
			r := require.New(t)
			cli := operationTestClient(t)
			r.NoError(cli.Create(ctx, tc.op))

			var err error
			if tc.step == "" {
				err = act(ctx, cli, tc.op, "resume", "")
			} else {
				err = act(ctx, cli, tc.op, "resume", tc.step)
			}
			if tc.expectedErr != "" {
				r.Error(err)
				r.Contains(err.Error(), tc.expectedErr)
				return
			}
			r.NoError(err)

			got := &v2alpha1.Operation{}
			r.NoError(cli.Get(ctx, client.ObjectKeyFromObject(tc.op), got))
			r.False(got.Status.Workflows[0].Suspend)
			r.Equal(tc.expected, engineShape(got.Status.Workflows[0]))
		})
	}
}

func TestOperationTerminate(t *testing.T) {
	ctx := context.Background()
	r := require.New(t)
	cli := operationTestClient(t)
	op := &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Name: "terminate-me"},
		Status: v2alpha1.OperationStatus{
			Phase: v2alpha1.OperationPhaseRunning,
			Workflows: []v2alpha1.OperationWorkflowStatus{{
				Suspend: true,
				Steps: []v2alpha1.OperationWorkflowStepStatus{
					{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
						StepStatus:     workflowv1alpha1.StepStatus{Name: "running-step", Phase: workflowv1alpha1.WorkflowStepPhaseRunning},
						SubStepsStatus: []workflowv1alpha1.StepStatus{{Name: "suspending-sub", Phase: workflowv1alpha1.WorkflowStepPhaseSuspending}},
					}},
					{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{
						Name: "already-succeeded", Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded,
					}}},
				},
			}},
		},
	}
	r.NoError(cli.Create(ctx, op))

	r.NoError(act(ctx, cli, op, "terminate", ""))

	got := &v2alpha1.Operation{}
	r.NoError(cli.Get(ctx, client.ObjectKeyFromObject(op), got))
	r.Equal(v2alpha1.OperationPhaseCancelled, got.Status.Phase)
	r.NotNil(got.Status.CompletionTime, "a terminated Operation must be eligible for TTL cleanup immediately")
	r.True(got.Status.Workflows[0].Terminated)
	r.False(got.Status.Workflows[0].Suspend)

	steps := got.Status.Workflows[0].Steps
	r.Equal(workflowv1alpha1.WorkflowStepPhaseFailed, steps[0].Phase, "a still-Running step must be flipped to Failed, not left reading as in-progress on a terminal Operation")
	r.Equal(wfTypes.StatusReasonTerminate, steps[0].Reason)
	r.Len(steps[0].Attempts, 1, "the run that was cut short is on record")
	r.Equal(workflowv1alpha1.WorkflowStepPhaseFailed, steps[0].SubStepsStatus[0].Phase, "a still-Suspending sub-step must likewise be flipped to Failed")
	r.Equal(wfTypes.StatusReasonTerminate, steps[0].SubStepsStatus[0].Reason)
	r.Equal(workflowv1alpha1.WorkflowStepPhaseSucceeded, steps[1].Phase, "an already-terminal step must be left alone")
}

func TestOperationRestartGuards(t *testing.T) {
	ctx := context.Background()

	t.Run("is Running: terminate or suspend it before restarting it", func(t *testing.T) {
		r := require.New(t)
		cli := operationTestClient(t)
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{Name: "running"},
			Status:     v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseRunning},
		}
		r.NoError(cli.Create(ctx, op))
		err := act(ctx, cli, op, "restart", "")
		r.ErrorContains(err, "is Running: terminate or suspend it before restarting it")
	})

	t.Run("no workflow started yet", func(t *testing.T) {
		r := require.New(t)
		cli := operationTestClient(t)
		op := &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{Name: "pending"},
			Status:     v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhasePending},
		}
		r.NoError(cli.Create(ctx, op))
		err := act(ctx, cli, op, "restart", "")
		r.ErrorContains(err, "is Pending")
	})
}

func TestOperationRestartWholeWorkflow(t *testing.T) {
	ctx := context.Background()
	r := require.New(t)
	cli := operationTestClient(t)

	op := &v2alpha1.Operation{
		ObjectMeta: metav1.ObjectMeta{Name: "whole-restart", Namespace: "default"},
		Status: v2alpha1.OperationStatus{
			Phase:          v2alpha1.OperationPhaseFailed,
			Message:        "boom",
			Template:       &v2alpha1.OperationTemplateSnapshot{},
			CompletionTime: &metav1.Time{},
			Workflows: []v2alpha1.OperationWorkflowStatus{{
				Cluster:        "local",
				Terminated:     true,
				Finished:       true,
				ContextBackend: &corev1.ObjectReference{Name: "whole-restart-context", Namespace: "default"},
				// .Attempts pre-populated on each entry, simulating what the
				// controller's recordStepCompletion already logged when
				// each step first finished (this test only exercises
				// restartFrom's own snapshot-then-wipe logic, not that
				// controller-side recording).
				Steps: []v2alpha1.OperationWorkflowStepStatus{
					{
						WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded, Message: "ok"}},
						Attempts:           []v2alpha1.OperationStepAttempt{{AttemptNumber: 1, Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded, Message: "ok"}},
					},
					{
						WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step2", Phase: workflowv1alpha1.WorkflowStepPhaseFailed, Message: "failed hard"}},
						Attempts:           []v2alpha1.OperationStepAttempt{{AttemptNumber: 1, Phase: workflowv1alpha1.WorkflowStepPhaseFailed, Message: "failed hard"}},
					},
				},
			}},
		},
	}
	r.NoError(cli.Create(ctx, op))
	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: "whole-restart-context", Namespace: "default"},
		Data:       map[string]string{"vars": "{}"},
	}
	r.NoError(cli.Create(ctx, cm))

	r.NoError(act(ctx, cli, op, "restart", ""))

	got := &v2alpha1.Operation{}
	r.NoError(cli.Get(ctx, client.ObjectKeyFromObject(op), got))
	r.Equal(v2alpha1.OperationPhaseRunning, got.Status.Phase)
	r.Nil(got.Status.CompletionTime)
	r.Empty(got.Status.Message, "a restart must clear the prior run's failure message, not leave it stuck")
	gotWS := got.Status.Workflows[0]
	r.False(gotWS.Terminated)
	r.False(gotWS.Finished)
	r.False(gotWS.Suspend)
	r.Nil(gotWS.ContextBackend)
	r.Empty(gotWS.Steps)
	r.True(gotWS.StartTime.IsZero())
	r.True(gotWS.EndTime.IsZero())

	// Prior attempts are preserved even though the live Steps were wiped.
	r.Equal([]v2alpha1.OperationStepAttempt{{AttemptNumber: 1, Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded, Message: "ok"}},
		got.Status.Workflows[0].StepAttempts["step1"])
	r.Equal([]v2alpha1.OperationStepAttempt{{AttemptNumber: 1, Phase: workflowv1alpha1.WorkflowStepPhaseFailed, Message: "failed hard"}},
		got.Status.Workflows[0].StepAttempts["step2"])

	// The old context-backend ConfigMap is deleted, not just orphaned.
	err := cli.Get(ctx, client.ObjectKeyFromObject(cm), &corev1.ConfigMap{})
	r.True(kerrors.IsNotFound(err))
}

func TestOperationRestartFromStep(t *testing.T) {
	ctx := context.Background()

	steps := []oamv1alpha1.WorkflowStep{
		{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "step1", Outputs: oamv1alpha1.StepOutputs{{Name: "step1-output1"}}}},
		{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "step2", Outputs: oamv1alpha1.StepOutputs{{Name: "step2-output1"}}}},
		{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "step3", Outputs: oamv1alpha1.StepOutputs{{Name: "step3-output1"}}}},
	}
	vars := map[string]any{
		"step1-output1": "step1-output1",
		"step2-output1": "step2-output1",
		"step3-output1": "step3-output1",
	}

	newOp := func(name string, phase workflowv1alpha1.WorkflowStepPhase) *v2alpha1.Operation {
		return &v2alpha1.Operation{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "default"},
			Status: v2alpha1.OperationStatus{
				Phase:    v2alpha1.OperationPhaseFailed,
				Template: &v2alpha1.OperationTemplateSnapshot{Spec: v2alpha1.OperationTemplateSpec{Workflow: v2alpha1.OperationWorkflow{WorkflowSpec: oamv1alpha1.WorkflowSpec{Steps: steps}}}},
				Workflows: []v2alpha1.OperationWorkflowStatus{{
					ContextBackend: &corev1.ObjectReference{Name: name + "-context", Namespace: "default"},
					// A real terminal run leaves these set -- a --step
					// restart has to clear them itself (see the
					// "resets whole-run flags" subtest below), the same
					// way the whole-workflow path's full wipe does
					// implicitly.
					Terminated:   true,
					Finished:     true,
					Suspend:      true,
					Phase:        workflowv1alpha1.WorkflowStateFailed,
					Message:      "boom",
					SuspendState: "some-suspend-state",
					EndTime:      metav1.Time{Time: time.Now()},
					// .Attempts pre-populated on each entry, simulating
					// what the controller's recordStepCompletion already
					// logged when each step first finished.
					Steps: []v2alpha1.OperationWorkflowStepStatus{
						{
							WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded}},
							Attempts:           []v2alpha1.OperationStepAttempt{{AttemptNumber: 1, Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded}},
						},
						{
							WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step2", Phase: phase}},
							Attempts:           []v2alpha1.OperationStepAttempt{{AttemptNumber: 1, Phase: phase}},
						},
						{
							WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step3", Phase: workflowv1alpha1.WorkflowStepPhaseFailed}},
							Attempts:           []v2alpha1.OperationStepAttempt{{AttemptNumber: 1, Phase: workflowv1alpha1.WorkflowStepPhaseFailed}},
						},
					},
				}},
			},
		}
	}

	// Deliberate divergence from upstream CleanStatusFromStep: restarting a
	// Succeeded (or Skipped) step is allowed, not just a Failed one.
	for _, phase := range []workflowv1alpha1.WorkflowStepPhase{
		workflowv1alpha1.WorkflowStepPhaseFailed,
		workflowv1alpha1.WorkflowStepPhaseSucceeded,
		workflowv1alpha1.WorkflowStepPhaseSkipped,
	} {
		t.Run("restarts step regardless of phase "+string(phase), func(t *testing.T) {
			r := require.New(t)
			cli := operationTestClient(t)
			op := newOp("restart-step-"+string(phase), phase)
			r.NoError(cli.Create(ctx, op))

			b, err := json.Marshal(vars)
			r.NoError(err)
			cm := &corev1.ConfigMap{
				ObjectMeta: metav1.ObjectMeta{Name: op.Name + "-context", Namespace: "default"},
				Data:       map[string]string{"vars": string(b)},
			}
			r.NoError(cli.Create(ctx, cm))

			r.NoError(act(ctx, cli, op, "restart", "step2"))

			got := &v2alpha1.Operation{}
			r.NoError(cli.Get(ctx, client.ObjectKeyFromObject(op), got))

			// step1 (before the restart point), including its already-
			// recorded attempt, is untouched; step2 and step3 (the target
			// and everything after it, in sequential mode) are gone from
			// the live status -- they'll re-run from scratch.
			r.Equal([]v2alpha1.OperationWorkflowStepStatus{
				{
					WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step1", Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded}},
					Attempts:           []v2alpha1.OperationStepAttempt{{AttemptNumber: 1, Phase: workflowv1alpha1.WorkflowStepPhaseSucceeded}},
				},
			}, got.Status.Workflows[0].Steps)

			r.Len(got.Status.Workflows[0].StepAttempts["step2"], 1)
			r.Equal(phase, got.Status.Workflows[0].StepAttempts["step2"][0].Phase)
			r.Len(got.Status.Workflows[0].StepAttempts["step3"], 1)

			// step1's recorded output survives; step2 and step3's are cleared,
			// so a restarted step2 still sees step1's output via `inputs`.
			gotCM := &corev1.ConfigMap{}
			r.NoError(cli.Get(ctx, client.ObjectKey{Name: op.Name + "-context", Namespace: "default"}, gotCM))
			r.JSONEq(`{"step1-output1":"step1-output1"}`, gotCM.Data["vars"])

			r.Equal(v2alpha1.OperationPhaseRunning, got.Status.Phase)

			// Regression: a --step restart must clear the whole-run
			// Terminated/Suspend/Finished/EndTime flags left by the prior
			// terminal run, exactly like RestartFromStep does upstream --
			// otherwise the engine reports the run terminated/failed again
			// on the very next reconcile no matter how the restarted step
			// itself turns out.
			ws := got.Status.Workflows[0]
			r.False(ws.Terminated, "Terminated must be cleared by a --step restart")
			r.False(ws.Suspend, "Suspend must be cleared by a --step restart")
			r.False(ws.Finished, "Finished must be cleared by a --step restart")
			r.True(ws.EndTime.IsZero(), "EndTime must be cleared by a --step restart")
			r.Empty(ws.Phase, "Phase must be cleared by a --step restart, not left at the prior run's terminal phase")
			r.Empty(ws.Message, "Message must be cleared by a --step restart, not left at the prior run's failure message")
			r.Empty(ws.SuspendState, "SuspendState must be cleared by a --step restart")
		})
	}

	t.Run("tolerates an already-deleted context-backend ConfigMap", func(t *testing.T) {
		r := require.New(t)
		cli := operationTestClient(t)
		op := newOp("restart-step-no-configmap", workflowv1alpha1.WorkflowStepPhaseFailed)
		r.NoError(cli.Create(ctx, op))
		// Deliberately not creating the context-backend ConfigMap the
		// status references -- it may already be gone (e.g. GC'd), and
		// that must not abort the restart.

		r.NoError(act(ctx, cli, op, "restart", "step2"))

		got := &v2alpha1.Operation{}
		r.NoError(cli.Get(ctx, client.ObjectKeyFromObject(op), got))
		r.Equal(v2alpha1.OperationPhaseRunning, got.Status.Phase)
		r.Len(got.Status.Workflows[0].Steps, 1)
	})

	t.Run("step not found", func(t *testing.T) {
		r := require.New(t)
		cli := operationTestClient(t)
		op := newOp("restart-missing-step", workflowv1alpha1.WorkflowStepPhaseFailed)
		r.NoError(cli.Create(ctx, op))
		err := act(ctx, cli, op, "restart", "no-such-step")
		r.ErrorContains(err, "has run no step no-such-step")
	})

	// Regression: a step restarted a *second* time must carry forward its
	// full attempt history (1, 2, ...), not just the latest one --
	// numbering itself is recordStepCompletion's job
	// (pkg/controller/.../operation/generator.go, covered by
	// TestRecordStepCompletion there); snapshotAttempts here only needs to
	// preserve whatever it's handed.
	t.Run("second restart of the same step: full attempt history carried forward, not just the latest", func(t *testing.T) {
		r := require.New(t)
		cli := operationTestClient(t)
		op := newOp("restart-twice", workflowv1alpha1.WorkflowStepPhaseFailed)
		r.NoError(cli.Create(ctx, op))

		b, err := json.Marshal(vars)
		r.NoError(err)
		cm := &corev1.ConfigMap{
			ObjectMeta: metav1.ObjectMeta{Name: op.Name + "-context", Namespace: "default"},
			Data:       map[string]string{"vars": string(b)},
		}
		r.NoError(cli.Create(ctx, cm))

		r.NoError(act(ctx, cli, op, "restart", "step2"))

		got := &v2alpha1.Operation{}
		r.NoError(cli.Get(ctx, client.ObjectKeyFromObject(op), got))
		r.Len(got.Status.Workflows[0].StepAttempts["step2"], 1)

		// Simulate the controller's reconcile in between: step2 reappears,
		// fails again, and recordStepCompletion appends attempt 2 onto the
		// pending attempt 1 it reattached -- exactly what
		// operationWorkflowStatusFromEngine does.
		firstAttempt := got.Status.Workflows[0].StepAttempts["step2"]
		got.Status.Workflows[0].Steps = append(got.Status.Workflows[0].Steps, v2alpha1.OperationWorkflowStepStatus{
			WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "step2", Phase: workflowv1alpha1.WorkflowStepPhaseFailed}},
			Attempts:           append(firstAttempt, v2alpha1.OperationStepAttempt{AttemptNumber: 2, Phase: workflowv1alpha1.WorkflowStepPhaseFailed}),
		})
		got.Status.Workflows[0].StepAttempts = nil
		got.Status.Phase = v2alpha1.OperationPhaseFailed
		r.NoError(cli.Status().Update(ctx, got))

		r.NoError(act(ctx, cli, got, "restart", "step2"))

		final := &v2alpha1.Operation{}
		r.NoError(cli.Get(ctx, client.ObjectKeyFromObject(op), final))
		attempts := final.Status.Workflows[0].StepAttempts["step2"]
		require.Len(t, attempts, 2)
		assert.EqualValues(t, 1, attempts[0].AttemptNumber)
		assert.EqualValues(t, 2, attempts[1].AttemptNumber)
	})
}

func TestWhatMayBeAskedOfARun(t *testing.T) {
	phases := []v2alpha1.OperationPhase{"", v2alpha1.OperationPhaseRunning, v2alpha1.OperationPhaseSuspended,
		v2alpha1.OperationPhaseSucceeded, v2alpha1.OperationPhaseFailed, v2alpha1.OperationPhaseCancelled}
	for _, tc := range []struct {
		request v2alpha1.OperationRequest
		allowed []v2alpha1.OperationPhase
	}{
		{v2alpha1.OperationRequest{Action: "restart"}, []v2alpha1.OperationPhase{"Suspended", "Failed", "Cancelled"}},
		{v2alpha1.OperationRequest{Action: "restart", Force: true}, []v2alpha1.OperationPhase{"Suspended", "Succeeded", "Failed", "Cancelled"}},
		{v2alpha1.OperationRequest{Action: "restart", Step: "a", Force: true}, []v2alpha1.OperationPhase{"Suspended", "Succeeded", "Failed", "Cancelled"}},
		{v2alpha1.OperationRequest{Action: "resume"}, []v2alpha1.OperationPhase{"Suspended"}},
		{v2alpha1.OperationRequest{Action: "suspend"}, []v2alpha1.OperationPhase{"Running"}},
		{v2alpha1.OperationRequest{Action: "terminate"}, []v2alpha1.OperationPhase{"", "Running", "Suspended"}},
		{v2alpha1.OperationRequest{Action: "terminate", Step: "a"}, nil},
		{v2alpha1.OperationRequest{Action: "resume", Force: true}, nil},
		{v2alpha1.OperationRequest{Action: "resume", Step: "b"}, nil},
		{v2alpha1.OperationRequest{Action: "approve", By: "bob"}, nil},
		{v2alpha1.OperationRequest{Action: "delete"}, nil},
	} {
		var allowed []v2alpha1.OperationPhase
		for _, phase := range phases {
			op := &v2alpha1.Operation{Status: v2alpha1.OperationStatus{Phase: phase, Workflows: []v2alpha1.OperationWorkflowStatus{{
				Steps: wrapSteps(workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: "a"}})}}}}
			if Check(op, &tc.request, nil) == nil {
				allowed = append(allowed, phase)
			}
		}
		assert.Equal(t, tc.allowed, allowed, "%+v", tc.request)
	}
}

func TestARunThatNeverStartedStartsOver(t *testing.T) {
	cli := operationTestClient(t)
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "early"}, Status: v2alpha1.OperationStatus{
		Phase: v2alpha1.OperationPhaseFailed, Message: "no template", CompletionTime: &metav1.Time{Time: time.Now()}}}
	require.NoError(t, Apply(context.Background(), cli, cli, op, &v2alpha1.OperationRequest{Action: "restart"}))
	require.Equal(t, v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhasePending, Approval: &v2alpha1.OperationApprovalStatus{}}, op.Status)
}

func TestAskingReplacesTheWholeRequest(t *testing.T) {
	ctx, cli := context.Background(), operationTestClient(t)
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "run"}, Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseSuspended,
		Request: &v2alpha1.OperationRequest{Action: "restart", Step: "a", Force: true, By: "bob", Time: &metav1.Time{Time: time.Now()}}}}
	require.NoError(t, cli.Create(ctx, op))
	require.NoError(t, Ask(ctx, cli, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate}))
	require.Equal(t, &v2alpha1.OperationRequest{Action: "terminate"}, op.Status.Request)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
}

func TestAnUnsafeStepRunsAgainOnlyByForce(t *testing.T) {
	step := func(name, typ string, subs ...string) oamv1alpha1.WorkflowStep {
		s := oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: typ}}
		for _, sub := range subs {
			s.SubSteps = append(s.SubSteps, oamv1alpha1.WorkflowStepBase{Name: sub, Type: sub})
		}
		return s
	}
	ran := func(name string, phase workflowv1alpha1.WorkflowStepPhase, subs ...string) workflowv1alpha1.WorkflowStepStatus {
		out := workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: name, Phase: phase}}
		for _, sub := range subs {
			out.SubStepsStatus = append(out.SubStepsStatus, workflowv1alpha1.StepStatus{Name: sub, Phase: phase})
		}
		return out
	}
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "failover"}, Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed,
		Template: &v2alpha1.OperationTemplateSnapshot{Spec: v2alpha1.OperationTemplateSpec{Workflow: v2alpha1.OperationWorkflow{WorkflowSpec: oamv1alpha1.WorkflowSpec{
			Steps: []oamv1alpha1.WorkflowStep{step("promote", "promote"), step("both", "step-group", "read", "write"), step("say", "notify"), step("last", "read")}}}}},
		Workflows: []v2alpha1.OperationWorkflowStatus{{Steps: wrapSteps(ran("promote", "succeeded"), ran("both", "failed", "read", "write"),
			ran("say", "skipped"), ran("last", "failed"))}},
	}}
	safe := &oamoperation.Assessment{Repeatable: map[string]bool{"read": true, "step-group": true}}
	for from, again := range map[string]string{"": "promote, write", "both": "write", "write": "write", "say": "", "last": ""} {
		restart := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: from}
		err := Check(op, restart, safe)
		if again == "" {
			assert.NoError(t, err, from)
			continue
		}
		require.Error(t, err, from)
		assert.Contains(t, err.Error(), "needs force: this runs "+again+" again", from)
		restart.Force = true
		assert.NoError(t, Check(op, restart, safe), from)
	}
	assert.Len(t, op.Status.Workflows[0].Steps[1].SubStepsStatus, 2, "asking changes nothing")
}

func TestWhatMayBeAskedOfOneCluster(t *testing.T) {
	over := workflowv1alpha1.WorkflowRunPhase(workflowv1alpha1.WorkflowStateFailed)
	on := func(phase v2alpha1.OperationPhase, suspended bool, clusters ...string) *v2alpha1.Operation {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "run"}, Spec: v2alpha1.OperationSpec{Clusters: clusters}, Status: v2alpha1.OperationStatus{Phase: phase}}
		for _, c := range clusters {
			op.Status.Workflows = append(op.Status.Workflows, v2alpha1.OperationWorkflowStatus{Cluster: c})
		}
		if op.IsTerminal() {
			op.Status.Workflows[0].Phase = over
		}
		op.Status.Workflows[0].Suspend = suspended
		return op
	}
	restart := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Cluster: "east"}
	for name, tc := range map[string]struct {
		op      *v2alpha1.Operation
		request v2alpha1.OperationRequest
		refused string
	}{
		"a restart once it is over":             {on("Failed", false, "east", "west"), restart, ""},
		"not while the others go on":            {on("Suspended", false, "east", "west"), restart, "one cluster is restarted once the run is over"},
		"the only one is the whole run":         {on("Suspended", false, "east"), restart, ""},
		"not one it does not run in":            {on("Failed", false, "west"), restart, "does not run in cluster east"},
		"no other action":                       {on("Running", false, "east", "west"), v2alpha1.OperationRequest{Action: "suspend", Cluster: "east"}, "only a restart may name a cluster"},
		"a resume while another cluster runs":   {on("Running", true, "east", "west"), v2alpha1.OperationRequest{Action: "resume"}, ""},
		"but not when nothing in it is held up": {on("Running", false, "east", "west"), v2alpha1.OperationRequest{Action: "resume"}, "only a Suspended one can be resumed"},
	} {
		t.Run(name, func(t *testing.T) {
			err := Check(tc.op, &tc.request, nil)
			if tc.refused == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.refused)
			}
		})
	}
}

// dispatched is a run that backed up three components, of which one failed, and then said so.
func dispatched(phase v2alpha1.OperationPhase) *v2alpha1.Operation {
	step := func(name, typ, properties string) oamv1alpha1.WorkflowStep {
		return oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: typ, Properties: &runtime.RawExtension{Raw: []byte(properties)}}}
	}
	ran := func(name string) workflowv1alpha1.WorkflowStepStatus {
		return workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: name, Phase: "succeeded"}}
	}
	child := func(name, step string, phase v2alpha1.OperationPhase) v2alpha1.OperationChild {
		return v2alpha1.OperationChild{Name: name, Step: step, Phase: phase, Message: "said"}
	}
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "nightly"}, Status: v2alpha1.OperationStatus{Phase: phase,
		Template: &v2alpha1.OperationTemplateSnapshot{Namespace: "vela-system"},
		Workflows: []v2alpha1.OperationWorkflowStatus{{Phase: workflowv1alpha1.WorkflowStateSucceeded, Steps: wrapSteps(ran("check"), ran("back-up"), ran("tell")),
			Children: []v2alpha1.OperationChild{child("a", "check", "Succeeded"), child("b", "back-up", "Succeeded"), child("c", "back-up", "Failed"), child("d", "tell", "Succeeded")}}},
	}}
	op.Status.Template.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{
		step("check", "dispatch-operations", `{"template":"check"}`), step("back-up", "dispatch-operations", `{"template":"back-up"}`), step("tell", "dispatch-operations", `{"template":"tell"}`)}
	return op
}

func TestARestartForgetsTheChildrenOfTheStepsItRunsAgain(t *testing.T) {
	cli := operationTestClient(t)
	for name, tc := range map[string]struct {
		request v2alpha1.OperationRequest
		left    []string
		steps   int
	}{
		"all of them":               {},
		"from a step":               {request: v2alpha1.OperationRequest{Step: "back-up"}, left: []string{"a Succeeded said"}, steps: 1},
		"only the failed":           {request: v2alpha1.OperationRequest{FailedOnly: true}, left: []string{"a Succeeded said", "b Succeeded said", "c  "}, steps: 1},
		"only the failed of a step": {request: v2alpha1.OperationRequest{FailedOnly: true, Step: "back-up"}, left: []string{"a Succeeded said", "b Succeeded said", "c  "}, steps: 1},
	} {
		t.Run(name, func(t *testing.T) {
			op := dispatched(v2alpha1.OperationPhaseSucceeded)
			tc.request.Action, tc.request.Force, tc.request.By = v2alpha1.OperationActionRestart, true, "ann"
			require.NoError(t, Apply(context.Background(), cli, cli, op, &tc.request))
			var left []string
			for _, c := range op.Status.Workflows[0].Children {
				left = append(left, c.Name+" "+string(c.Phase)+" "+c.Message)
			}
			require.Equal(t, tc.left, left)
			require.Len(t, op.Status.Workflows[0].Steps, tc.steps)
			require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase)
			require.Equal(t, &v2alpha1.OperationApprovalStatus{RestartedBy: "ann"}, op.Status.Approval)
		})
	}
}

func TestWhatMayBeAskedAboutChildren(t *testing.T) {
	safe := func(op *v2alpha1.Operation) *oamoperation.Assessment {
		a, err := oamoperation.Assess(op.Status.Template, nil)
		require.NoError(t, err)
		a.Repeatable["dispatch-operations"] = true
		return a
	}
	restart := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, FailedOnly: true}
	op := dispatched(v2alpha1.OperationPhaseSucceeded)
	require.NoError(t, Check(op, restart, safe(op)), "what Succeeded is not run again, so it takes no force")
	require.ErrorContains(t, Check(op, &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart}, safe(op)), "it has Succeeded")
	require.EqualError(t, Check(op, &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionResume, FailedOnly: true}, nil), "failedOnly applies to a restart only")
	require.ErrorContains(t, Check(op, &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, FailedOnly: true, Step: "tell"}, safe(op)), "did not succeed")

	op.Status.Workflows[0].Children[2].Phase = v2alpha1.OperationPhaseSucceeded
	require.EqualError(t, Check(op, restart, safe(op)), "operation nightly started no other Operation that did not succeed")

	op = dispatched(v2alpha1.OperationPhaseCancelled)
	op.Status.Workflows[0].Children[2].Phase = v2alpha1.OperationPhaseRunning
	for _, r := range []*v2alpha1.OperationRequest{restart, {Action: v2alpha1.OperationActionRestart, Force: true}} {
		require.EqualError(t, Check(op, r, safe(op)), "operation nightly started c, not over yet: terminate it, or wait, before restarting it")
	}
}

func TestAChildItsParentRestartsIsNotApprovedAgain(t *testing.T) {
	cli := operationTestClient(t)
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "child"}, Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed}}
	require.NoError(t, Apply(context.Background(), cli, cli, op, &v2alpha1.OperationRequest{Action: "restart", By: "ann", StepSession: "s2"}))
	require.Nil(t, op.Status.Approval)

	// Of a template that takes a grant of its own, it is, and not by whoever restarted its parent.
	op.Status = v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhaseFailed, Template: &v2alpha1.OperationTemplateSnapshot{Spec: v2alpha1.OperationTemplateSpec{RequireDirectGrant: true}}}
	require.NoError(t, Apply(context.Background(), cli, cli, op, &v2alpha1.OperationRequest{Action: "restart", By: "ann", StepSession: "s2"}))
	require.Equal(t, "ann", op.Status.Approval.RestartedBy)
}

func TestAMigrationThatSucceededIsNotRunAgain(t *testing.T) {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "move"}}
	op.Spec.Migration = &v2alpha1.OperationMove{From: "aws/v1/bucket", To: "gcp/v1/bucket", Revision: "shop-v1"}
	op.Spec.Target = &v2alpha1.OperationTarget{Name: "web"}
	force := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Force: true}
	op.Status.Phase = v2alpha1.OperationPhaseSucceeded
	require.ErrorContains(t, Check(op, force, nil), "has migrated web to gcp/v1/bucket")
	op.Spec.Migration.Part = "web/store"
	require.ErrorContains(t, Check(op, force, nil), "has migrated web/store to gcp/v1/bucket")
	op.Status.Phase = v2alpha1.OperationPhaseFailed
	if err := Check(op, force, nil); err != nil {
		require.NotContains(t, err.Error(), "has migrated")
	}
}

func TestWhoeverChangedTheTypeDoesNotApproveItsMigration(t *testing.T) {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "move"}}
	op.Spec.Invoker = &v2alpha1.OperationInvoker{User: "vela-core"}
	op.Spec.Migration = &v2alpha1.OperationMove{From: "aws/v1/bucket", To: "gcp/v1/bucket", Revision: "shop-v1", ChangedBy: "ann"}
	op.Status.Phase = v2alpha1.OperationPhaseRunning
	op.Status.Approval = &v2alpha1.OperationApprovalStatus{Needed: 1, WaitingFor: []v2alpha1.OperationStepRef{{Step: "drop"}}}
	require.True(t, op.AwaitsApproval())
	asks := func(who string) error {
		return CheckApprover(op, &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionApprove, By: who}, people.Links{})
	}
	require.ErrorContains(t, asks("ann"), "type was changed by ann, so somebody else must approve it")
	require.NoError(t, asks("bob"))

	op.Spec.Migration.Part = "web/store"
	require.ErrorContains(t, asks("ann"), "migrates a part of the component that was last changed by ann, so somebody else must approve it")
	require.NoError(t, asks("bob"))
	op.Spec.Migration.ChangedBy = ""
	require.NoError(t, asks("ann"), "nobody is on record")
}

func TestOnlyAChangeThatWaitsIsLetGoOnWithoutItsOperation(t *testing.T) {
	skip := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionSkip, By: "ann", Time: &metav1.Time{Time: time.Now()}}
	run := func(phase v2alpha1.OperationPhase) *v2alpha1.Operation {
		op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "move"}}
		op.Spec.Migration = &v2alpha1.OperationMove{From: "aws/v1/bucket", To: "gcp/v1/bucket", Revision: "shop-v1"}
		op.Status.Phase = phase
		op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: "local"}}
		return op
	}
	for _, phase := range []v2alpha1.OperationPhase{"", v2alpha1.OperationPhasePending, v2alpha1.OperationPhaseRunning, v2alpha1.OperationPhaseSuspended} {
		op := run(phase)
		require.False(t, op.LetsGo())
		require.NoError(t, Apply(context.Background(), nil, nil, op, skip), phase)
		require.Equal(t, v2alpha1.OperationPhaseCancelled, op.Status.Phase)
		require.Equal(t, "skipped by ann", op.Status.Message)
		require.Equal(t, &v2alpha1.OperationSkipped{By: "ann", Time: *skip.Time}, op.Status.Skipped)
		require.True(t, op.LetsGo())
	}
	failed := run(v2alpha1.OperationPhaseFailed)
	failed.Status.Message = "no such bucket"
	require.NoError(t, Apply(context.Background(), nil, nil, failed, skip))
	require.Equal(t, v2alpha1.OperationPhaseFailed, failed.Status.Phase, "it did fail")
	require.Equal(t, "no such bucket", failed.Status.Message)
	require.True(t, failed.LetsGo())

	require.ErrorContains(t, Check(failed, skip, nil), "was skipped already")
	restart := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Force: true}
	require.ErrorContains(t, Check(failed, restart, nil), "was skipped, and what waited for it has gone on")
	require.ErrorContains(t, Check(run(v2alpha1.OperationPhaseSucceeded), skip, nil), "has Succeeded")
	step := *skip
	step.Step = "copy"
	require.ErrorContains(t, Check(run(v2alpha1.OperationPhaseRunning), &step, nil), "names no step")
	plain := run(v2alpha1.OperationPhaseFailed)
	plain.Spec.Migration = nil
	require.ErrorContains(t, Check(plain, skip, nil), "nothing waits for operation move")
}

func TestARemovalThatSucceededIsNotRunAgain(t *testing.T) {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "remove-acme"}}
	op.Spec.Removal = &v2alpha1.OperationRemoved{UID: "live"}
	op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}
	force := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Force: true}
	op.Status.Phase = v2alpha1.OperationPhaseSucceeded
	require.EqualError(t, Check(op, force, nil), "operation remove-acme has removed Tenant acme")
	op.Status.Phase = v2alpha1.OperationPhaseFailed
	require.NoError(t, Check(op, force, nil))
}

func TestAnUpgradeThatSucceededIsNotRunAgain(t *testing.T) {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "upgrade-kafka"}}
	op.Spec.Upgrade = &v2alpha1.OperationUpgraded{UID: "live", From: "1.0.0", To: "2.0.0"}
	op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "kafka"}
	force := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Force: true}
	op.Status.Phase = v2alpha1.OperationPhaseSucceeded
	require.EqualError(t, Check(op, force, nil), "operation upgrade-kafka has upgraded addon kafka to 2.0.0")
	op.Status.Phase = v2alpha1.OperationPhaseFailed
	require.NoError(t, Check(op, force, nil))
}

// KubeVela started what a change waits for, and goes on with it itself whoever restarts it.
func TestARestartOfAChangeStaysKubeVelas(t *testing.T) {
	bob := &v2alpha1.OperationInvoker{User: "bob"}
	for name, c := range map[string]struct {
		spec v2alpha1.OperationSpec
		want *v2alpha1.OperationInvoker
	}{
		"somebody's":  {v2alpha1.OperationSpec{}, bob},
		"a migration": {v2alpha1.OperationSpec{Migration: &v2alpha1.OperationMove{}}, &v2alpha1.OperationInvoker{User: "vela"}},
	} {
		began := metav1.Now()
		op := &v2alpha1.Operation{Spec: c.spec, Status: v2alpha1.OperationStatus{FirstStepTime: &began}}
		op.Spec.Invoker = &v2alpha1.OperationInvoker{User: "vela"}
		goOnFor(op, &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Invoker: bob})
		require.Equal(t, c.want, op.CurrentInvoker(), name)
		require.Equal(t, c.want == bob, op.Status.FirstStepTime == nil, name)
	}
}

func TestWhatAPoolWaitsForIsSkippedAndNotRunAgain(t *testing.T) {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Name: "export"}}
	op.Spec.Pool = &v2alpha1.OperationPool{Name: "web", Cluster: "web-0", When: "beforeRemove"}
	op.Status.Phase = v2alpha1.OperationPhaseFailed
	restart := &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Force: true}
	require.NoError(t, Check(op, restart, nil))
	require.NoError(t, Check(op, &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionSkip, By: "ann"}, nil))
	op.Status.Phase = v2alpha1.OperationPhaseSucceeded
	require.ErrorContains(t, Check(op, restart, nil), "operation export has Succeeded, and pool web has gone on")
}
