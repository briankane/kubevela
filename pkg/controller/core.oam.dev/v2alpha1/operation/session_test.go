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
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

const (
	onCall       = "system:serviceaccount:team:vela-role-on-call"
	sessionEnded = "the session of role on-call that ann started it from has ended, so it was not run: assume the role again and start a new Operation"
)

// session opens the session of on-call that ann's Operations are started from.
func (h *hub) session(t *testing.T, name string) *accessv1alpha1.AccessSession {
	t.Helper()
	s := &accessv1alpha1.AccessSession{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name, Annotations: map[string]string{"access.oam.dev/user": "ann"}},
		Spec: accessv1alpha1.AccessSessionSpec{Role: "on-call"},
		Status: accessv1alpha1.AccessSessionStatus{Phase: accessv1alpha1.SessionOpen, CredentialID: "JTI=" + name,
			ExpiresAt: &metav1.Time{Time: time.Now().Add(time.Hour)}}}
	require.NoError(t, h.Client.Create(context.Background(), s))
	return s
}

func (h *hub) endSession(t *testing.T, s *accessv1alpha1.AccessSession) {
	t.Helper()
	s.Status.Phase = accessv1alpha1.SessionEnded
	require.NoError(t, h.Client.Update(context.Background(), s))
}

// startIn creates an Operation on shop from s.
func (h *hub) startIn(t *testing.T, s *accessv1alpha1.AccessSession, name string) *v2alpha1.Operation {
	t.Helper()
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name, UID: types.UID("uid-" + name)},
		Spec: v2alpha1.OperationSpec{Template: "run", Clusters: []string{localCluster},
			Invoker: &v2alpha1.OperationInvoker{User: onCall, Person: "ann", Credential: s.Status.CredentialID},
			Target:  &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}}}
	require.NoError(t, h.Client.Create(context.Background(), op))
	return op
}

// Whatever an Operation waited for, it does not start once the session it was started from has ended.
func TestAnOperationIsRefusedOnceItsSessionEnds(t *testing.T) {
	for name, c := range map[string]struct {
		template func(*v2alpha1.OperationTemplate)
		// waits is the phase it waits in, and goOn lets it go on.
		waits v2alpha1.OperationPhase
		goOn  func(*testing.T, *hub, *v2alpha1.Operation)
	}{
		"approval": {approvedBefore(""), v2alpha1.OperationPhaseSuspended, func(t *testing.T, h *hub, op *v2alpha1.Operation) {
			h.request(t, op, "bob", v2alpha1.OperationActionApprove, false)
		}},
		"a start delay": {delayed(time.Hour), v2alpha1.OperationPhaseSuspended, func(t *testing.T, h *hub, op *v2alpha1.Operation) {
			h.elapse(t, op)
		}},
		"a resume": {startSuspended, v2alpha1.OperationPhaseSuspended, func(t *testing.T, h *hub, op *v2alpha1.Operation) {
			h.request(t, op, "bob", v2alpha1.OperationActionResume, false)
		}},
	} {
		for _, ended := range []bool{false, true} {
			t.Run(name+map[bool]string{false: ", open", true: ", ended"}[ended], func(t *testing.T) {
				h := shopHub(t, c.template, "note")
				s := h.session(t, "first")
				op := h.startIn(t, s, "run-1")
				h.look(t, op, 3)
				require.Equal(t, c.waits, op.Status.Phase, op.Status.Message)
				require.Nil(t, op.Status.FirstStepTime, "a step that waits has not run")
				if ended {
					h.endSession(t, s)
					h.session(t, "newer")
				}
				c.goOn(t, h, op)
				h.look(t, op, 3)
				if !ended {
					require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
					require.NotNil(t, op.Status.FirstStepTime)
					return
				}
				require.Equal(t, v2alpha1.OperationPhaseCancelled, op.Status.Phase)
				require.Equal(t, sessionEnded, op.Status.Message)
				require.Zero(t, h.wrote("note-stepa"))
				require.Empty(t, h.holder(t), "its target is free")

				h.request(t, op, "bob", v2alpha1.OperationActionRestart, true)
				h.look(t, op, 3)
				require.NotEqual(t, v2alpha1.OperationPhaseCancelled, op.Status.Phase, "it is bob's to run now")
			})
		}
	}
}

func TestOneThatWaitsForATargetIsRefusedOnceItsSessionEnds(t *testing.T) {
	h := shopHub(t, approvedBefore(""), "note")
	first := h.start(t, "first")
	h.look(t, first, 2)
	s := h.session(t, "first")
	op := h.startIn(t, s, "second")
	h.look(t, op, 2)
	require.Equal(t, v2alpha1.OperationPhasePending, op.Status.Phase)
	h.endSession(t, s)
	h.look(t, op, 2)
	require.Equal(t, v2alpha1.OperationPhaseCancelled, op.Status.Phase)
	require.Equal(t, sessionEnded, op.Status.Message)
	require.Equal(t, "first", h.holder(t))
}

// Once a step has run, the rest go on without the session, an approval among them included.
func TestARunOutlivesItsSession(t *testing.T) {
	h := shopHub(t, approvedBefore("stepb"), "note", "note")
	s := h.session(t, "first")
	op := h.startIn(t, s, "run-1")
	h.look(t, op, 3)
	require.Equal(t, 1, h.wrote("note-stepa"))
	require.NotNil(t, op.Status.FirstStepTime)
	h.endSession(t, s)
	h.look(t, op, 2)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)
	h.request(t, op, "bob", v2alpha1.OperationActionApprove, false)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)

	h.request(t, op, "carol", v2alpha1.OperationActionRestart, true)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)
	require.Len(t, op.Status.Workflows[0].Steps[0].Attempts, 2)
	require.NotNil(t, op.Status.FirstStepTime)
}

// restartIn has bob restart op in s, from step, as if its steps ran a while ago.
func (h *hub) restartIn(t *testing.T, op *v2alpha1.Operation, s *accessv1alpha1.AccessSession, step string) {
	t.Helper()
	now, before := metav1.Now().Rfc3339Copy(), metav1.NewTime(time.Now().Add(-time.Minute))
	for i := range op.Status.Workflows {
		for j := range op.Status.Workflows[i].Steps {
			at := &op.Status.Workflows[i].Steps[j]
			at.FirstExecuteTime, at.LastExecuteTime = before, before
		}
	}
	op.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: step, Force: true, By: onCall, Person: "bob", Time: &now,
		Invoker: &v2alpha1.OperationInvoker{User: onCall, Person: "bob", Credential: s.Status.CredentialID}}
	require.NoError(t, h.Client.Status().Update(context.Background(), op))
}

// A restart needs the session it was made from until the first step it runs, as a new Operation does.
func TestARestartIsRefusedOnceItsSessionEnds(t *testing.T) {
	const ended = "the session of role on-call that bob restarted it from has ended, so it was not run: assume the role again and restart it"
	for _, step := range []string{"", "stepb"} {
		for _, over := range []bool{false, true} {
			t.Run("from "+step+map[bool]string{false: ", open", true: ", ended"}[over], func(t *testing.T) {
				before := "stepb"
				if step == "" {
					before = ""
				}
				h := shopHub(t, approvedBefore(before), "note", "note")
				op := h.start(t, "run-1")
				h.look(t, op, 3)
				h.request(t, op, "carol", v2alpha1.OperationActionApprove, false)
				h.look(t, op, 3)
				require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)

				s := h.session(t, "bobs")
				h.restartIn(t, op, s, step)
				h.look(t, op, 3)
				require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)
				require.Nil(t, op.Status.FirstStepTime, "the steps before it ran for the run it had")
				require.Equal(t, "bob", op.Status.Attempts[len(op.Status.Attempts)-1].Person)
				if over {
					h.endSession(t, s)
				}
				h.request(t, op, "carol", v2alpha1.OperationActionApprove, false)
				h.look(t, op, 3)
				if over {
					require.Equal(t, v2alpha1.OperationPhaseCancelled, op.Status.Phase)
					require.Equal(t, ended, op.Status.Message)
					require.Equal(t, 1, h.wrote("note-stepb"))
					return
				}
				require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
				require.NotNil(t, op.Status.FirstStepTime)
			})
		}
	}
}

// A step that KubeVela stopped during may have done its work, so what runs it again is no start.
func TestARunCutShortInItsFirstStepOutlivesItsSession(t *testing.T) {
	h := shopHub(t, nil, "note")
	s := h.session(t, "first")
	op := h.startIn(t, s, "run-1")
	op.Status.Starting = []v2alpha1.OperationStepRef{{Cluster: localCluster, Step: "stepa"}}
	require.NoError(t, h.Client.Status().Update(context.Background(), op))
	h.look(t, op, 2)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	require.NotNil(t, op.Status.FirstStepTime)
}

func TestASkippedStepIsNoStart(t *testing.T) {
	h := shopHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		tmpl.Spec.Workflow.Steps[0].If = "false"
		approvedBefore("stepb")(tmpl)
	}, "note", "note")
	s := h.session(t, "first")
	op := h.startIn(t, s, "run-1")
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)
	require.Nil(t, op.Status.FirstStepTime)
	h.endSession(t, s)
	h.look(t, op, 2)
	require.Equal(t, sessionEnded, op.Status.Message)
}

// The run that dispatched a child has started, so the child goes on with it.
func TestAChildNeedsNoSession(t *testing.T) {
	h := shopHub(t, nil, "note")
	s := h.session(t, "first")
	h.endSession(t, s)
	op := h.startIn(t, s, "child")
	r := &Reconciler{APIReader: h.Client}
	why, err := r.sessionOver(context.Background(), op)
	require.NoError(t, err)
	require.Equal(t, sessionEnded, why)
	op.Labels = map[string]string{v2alpha1.LabelOperationParent: "parent"}
	op.OwnerReferences = []metav1.OwnerReference{{APIVersion: v2alpha1.SchemeGroupVersion.String(), Kind: v2alpha1.OperationKind, Name: "parent", UID: "p", Controller: ptr.To(true)}}
	why, err = r.sessionOver(context.Background(), op)
	require.NoError(t, err)
	require.Empty(t, why)

	op.Status.Restarted = &v2alpha1.OperationRestarted{OperationInvoker: *op.Spec.Invoker, StepSession: "1"}
	why, err = r.sessionOver(context.Background(), op)
	require.NoError(t, err)
	require.Empty(t, why, "nor when its parent restarts it")
	op.Status.Restarted.StepSession = ""
	why, err = r.sessionOver(context.Background(), op)
	require.NoError(t, err)
	require.NotEmpty(t, why, "but one that a person restarts does")
}

// noSessions cannot say what sessions there are.
type noSessions struct{ client.Client }

func (n noSessions) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if _, ok := list.(*accessv1alpha1.AccessSessionList); ok {
		return errors.New("the API server is busy")
	}
	return n.Client.List(ctx, list, opts...)
}

func TestWithSessionsUnreadItNeitherRunsNorIsRefused(t *testing.T) {
	h := shopHub(t, nil, "note")
	op := h.startIn(t, h.session(t, "first"), "run-1")
	r := &Reconciler{Client: h.Client, APIReader: noSessions{h.Client}, StepClient: h.Client, Recorder: nopRecorder}
	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(op)})
	require.ErrorContains(t, err, "the API server is busy")
	require.Zero(t, h.wrote("note-stepa"))
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}
