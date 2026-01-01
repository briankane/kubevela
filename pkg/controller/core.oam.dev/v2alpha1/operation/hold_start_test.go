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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func delayed(by time.Duration) func(*v2alpha1.OperationTemplate) {
	return func(tmpl *v2alpha1.OperationTemplate) { tmpl.Spec.StartDelay = &metav1.Duration{Duration: by} }
}

func startSuspended(tmpl *v2alpha1.OperationTemplate) { tmpl.Spec.StartSuspended = true }

// elapse has op's start delay be over.
func (h *hub) elapse(t *testing.T, op *v2alpha1.Operation) {
	t.Helper()
	op.Status.StartsAt = &metav1.Time{Time: time.Now().Add(-time.Second)}
	require.NoError(t, h.Client.Status().Update(context.Background(), op))
}

func TestARunThatStartsSuspendedWaitsToBeResumed(t *testing.T) {
	h, _ := regions(t, startSuspended, "where")
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	require.Equal(t, "waiting to be resumed before its first step", op.Status.Message)
	require.Empty(t, h.ordered("stepa-east", "stepa-west"))

	h.request(t, op, "ann", v2alpha1.OperationActionResume, false)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Empty(t, op.Status.Message)
	require.Len(t, h.ordered("stepa-east", "stepa-west"), 2)

	h.request(t, op, "ann", v2alpha1.OperationActionRestart, true)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "whoever restarts it means it to run")
}

func TestARunThatStartsSuspendedIsResumedInEveryClusterAtOnce(t *testing.T) {
	h, _ := regions(t, func(tmpl *v2alpha1.OperationTemplate) {
		startSuspended(tmpl)
		failFast(tmpl)
	}, "where")
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	h.request(t, op, "ann", v2alpha1.OperationActionResume, false)
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}

func TestAStartDelayRunsOutByItself(t *testing.T) {
	h := shopHub(t, delayed(20*time.Second), "note")
	op := h.start(t, "first")
	res := h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	require.WithinDuration(t, time.Now().Add(20*time.Second), op.Status.StartsAt.Time, 3*time.Second)
	require.Equal(t, "starts at "+op.Status.StartsAt.UTC().Format(time.RFC3339)+": terminate it to cancel, or resume it to start now", op.Status.Message)
	require.Greater(t, res.RequeueAfter, 10*time.Second)
	require.LessOrEqual(t, res.RequeueAfter, 21*time.Second, "it is looked at as soon as it may start")
	at := op.Status.StartsAt.DeepCopy()
	h.look(t, op, 2)
	require.True(t, at.Equal(op.Status.StartsAt), "looking again does not put it off")
	require.Zero(t, h.wrote("note-stepa"))
	require.Equal(t, "first", h.holder(t), "nothing else changes its target meanwhile")

	h.elapse(t, op)
	h.look(t, op, 2)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Nil(t, op.Status.StartsAt)
	require.Empty(t, op.Status.Message)

	h.request(t, op, "ann", v2alpha1.OperationActionRestart, true)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "a restart waits for nothing")
	require.Len(t, op.Status.Workflows[0].Steps[0].Attempts, 2)
}

func TestADelayedRunIsCancelledOrStartedAtOnce(t *testing.T) {
	for action, came := range map[v2alpha1.OperationAction]struct {
		to  v2alpha1.OperationPhase
		ran int
	}{
		v2alpha1.OperationActionTerminate: {v2alpha1.OperationPhaseCancelled, 0},
		v2alpha1.OperationActionResume:    {v2alpha1.OperationPhaseSucceeded, 1},
		v2alpha1.OperationActionRestart:   {v2alpha1.OperationPhaseSucceeded, 1},
	} {
		t.Run(string(action), func(t *testing.T) {
			h := shopHub(t, delayed(time.Hour), "note")
			op := h.start(t, "first")
			h.look(t, op, 2)
			h.request(t, op, "ann", action, false)
			h.look(t, op, 3)
			require.Empty(t, lastAttempt(op).Refused)
			require.Equal(t, came.to, op.Status.Phase, op.Status.Message)
			require.Equal(t, came.ran, h.wrote("note-stepa"))
			require.Nil(t, op.Status.StartsAt)
			require.Empty(t, h.holder(t))
		})
	}
}

func TestADelayAndAnApprovalRunOutTogether(t *testing.T) {
	h := shopHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		delayed(time.Hour)(tmpl)
		approvedBefore("")(tmpl)
	}, "note", "note")
	op := h.start(t, "first")
	h.look(t, op, 3)
	require.Equal(t, "waiting for 1 approval before stepa", op.Status.Message)
	require.NotNil(t, op.Status.StartsAt)
	h.request(t, op, "bob", v2alpha1.OperationActionApprove, false)
	h.look(t, op, 3)
	require.Contains(t, op.Status.Message, "starts at ", "an approval that comes sooner does not cut it short")
	require.Zero(t, h.wrote("note-stepa"))
	h.elapse(t, op)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)

	other := h.start(t, "other")
	h.look(t, other, 3)
	h.elapse(t, other)
	h.look(t, other, 2)
	require.Equal(t, "waiting for 1 approval before stepa", other.Status.Message)
	h.request(t, other, "bob", v2alpha1.OperationActionApprove, false)
	h.look(t, other, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, other.Status.Phase, "one that comes later finds it over")
}

func TestADelayHoldsTheStepsBeforeAnApproval(t *testing.T) {
	h := shopHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		delayed(time.Hour)(tmpl)
		approvedBefore("stepb")(tmpl)
	}, "note", "note")
	op := h.start(t, "first")
	h.look(t, op, 3)
	require.Contains(t, op.Status.Message, "starts at ")
	require.Zero(t, h.wrote("note-stepa"))
}

func TestAChildStartsWhenItsParentStartsIt(t *testing.T) {
	for name, change := range map[string]func(*v2alpha1.OperationTemplate){"suspended": startSuspended, "delayed": delayed(time.Hour)} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t, func(_, save *v2alpha1.OperationTemplate) { change(save) }, dispatchStep("save", saveDatabases))
			op := s.begin(t)
			s.round(t, op, 6)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
		})
	}
}
