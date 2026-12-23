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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	workflowoperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
)

// noteStep writes one ConfigMap named after the step.
const noteStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "note-\(context.stepName)", namespace: context.namespace}
}}
parameter: {}
`

func noteHub(t *testing.T) *hub {
	objs := []client.Object{hubTemplate("note", "note")}
	return newHub(t, append(objs, installed("vela-system", "note", noteStep)...)...)
}

func (h *hub) ask(t *testing.T, op *v2alpha1.Operation, request v2alpha1.OperationRequest) {
	t.Helper()
	now := metav1.Now().Rfc3339Copy()
	request.By, request.Time = "ann", &now
	op.Status.Request = &request
	require.NoError(t, h.Client.Status().Update(context.Background(), op))
	h.settle(t, op)
}

func TestARestartedStepRunsAtOnce(t *testing.T) {
	h := noteHub(t)
	op := h.run(t, "")
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Empty(t, op.Status.Attempts)
	before := op.Status.Workflows[0].Steps

	h.ask(t, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Step: "stepb", Force: true})
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	after := op.Status.Workflows[0].Steps
	require.Equal(t, before[0].ID, after[0].ID, "stepa was left as it was")
	require.NotEqual(t, before[1].ID, after[1].ID)
	require.Len(t, after[1].Attempts, 2)
	require.Len(t, op.Status.Attempts, 1)
	done := op.Status.Attempts[0]
	require.Equal(t, "ann", done.By)
	require.Equal(t, "stepb", done.Step)
	require.NotNil(t, done.StartTime)
	require.Equal(t, op.Status.CompletionTime, done.EndTime, "over when the run is")
}

func TestARequestThatNoLongerFitsIsRefusedOnRecord(t *testing.T) {
	h := noteHub(t)
	op := h.run(t, "")
	h.ask(t, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate})
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase)
	require.Nil(t, op.Status.Request)
	require.Contains(t, op.Status.Attempts[0].Refused, "already Succeeded")
	require.NotNil(t, op.Status.Attempts[0].EndTime)
}

func TestTheLastFiftyAttemptsAreKept(t *testing.T) {
	h := noteHub(t)
	op := h.run(t, "")
	op.Status.Attempts = make([]v2alpha1.OperationAttempt, maxAttempts)
	for i := range op.Status.Attempts {
		op.Status.Attempts[i].Action = v2alpha1.OperationActionResume
	}
	h.ask(t, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate})
	require.Len(t, op.Status.Attempts, maxAttempts)
	require.EqualValues(t, 1, op.Status.DroppedAttempts)
	require.Equal(t, v2alpha1.OperationActionTerminate, op.Status.Attempts[maxAttempts-1].Action)
}

// A terminate asked for while a step runs is done next, and what the step did stays on record.
func TestARequestMadeDuringAStepIsNotLost(t *testing.T) {
	h := noteHub(t)
	asked, inner := false, h.Client.(client.WithWatch)
	h.Client = interceptor.NewClient(inner, interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
		if obj.GetName() == "note-stepa" && !asked {
			asked = true
			op := &v2alpha1.Operation{}
			require.NoError(t, c.Get(ctx, client.ObjectKey{Namespace: "team", Name: "run-1"}, op))
			require.NoError(t, workflowoperation.Ask(ctx, c, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate}))
		}
		return c.Create(ctx, obj, opts...)
	}})
	op := h.run(t, "")
	require.True(t, asked)
	require.Nil(t, op.Status.Request)
	require.Equal(t, v2alpha1.OperationActionTerminate, op.Status.Attempts[0].Action)
	require.NotEmpty(t, op.Status.Workflows[0].Steps[0].Attempts, "stepa ran, and the record says so")
}
