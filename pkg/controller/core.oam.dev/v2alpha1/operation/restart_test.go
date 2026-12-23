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
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/kubevela/pkg/util/singleton"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// noApprovals has steps no definition says are safe to repeat run without anybody's approval.
func noApprovals(t *testing.T) { approvals(t, 0) }

// approvals has a step nobody vouches for wait for n people.
func approvals(t *testing.T, n int32) {
	was := opoperation.Approvals
	opoperation.Approvals = n
	t.Cleanup(func() { opoperation.Approvals = was })
}

// stopDuring reconciles op with KubeVela stopping as step writes: before the write, or after it, and before anything is
// recorded.
func (h *hub) stopDuring(t *testing.T, op *v2alpha1.Operation, step string, after bool) {
	t.Helper()
	h.stopWriting(t, op, "note-"+step, after)
}

// stopOn is stopDuring, before the ConfigMap called name is written.
func (h *hub) stopOn(t *testing.T, op *v2alpha1.Operation, name string) {
	t.Helper()
	h.stopWriting(t, op, name, false)
}

func (h *hub) stopWriting(t *testing.T, op *v2alpha1.Operation, name string, after bool) {
	t.Helper()
	stopped, inner := false, h.Client.(client.WithWatch)
	broken := interceptor.NewClient(inner, interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
		if obj.GetName() == name && !stopped {
			stopped = true
			if after {
				_ = c.Create(ctx, obj, opts...)
			}
			panic("KubeVela stops here")
		}
		return c.Create(ctx, obj, opts...)
	}, SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
		if stopped {
			return fmt.Errorf("KubeVela is not running")
		}
		return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
	}})
	singleton.KubeClient.Set(broken)
	defer singleton.KubeClient.Set(h.Client)
	r := &Reconciler{Client: broken, APIReader: broken, StepClient: broken, Recorder: nopRecorder}
	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(op)})
	require.ErrorContains(t, err, "KubeVela is not running")
	require.True(t, stopped)
}

func TestAnUnsafeStepIsNotRunAgainAfterAStop(t *testing.T) {
	noApprovals(t)
	for _, after := range []bool{false, true} {
		t.Run(fmt.Sprintf("written=%v", after), func(t *testing.T) {
			h := shopHub(t, nil, "note", "risky", "note")
			op := h.start(t, "first")
			h.stopDuring(t, op, "stepb", after)
			written := h.wrote("note-stepb")

			h.look(t, op, 3)
			require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)
			require.Equal(t, []v2alpha1.OperationStepRef{{Cluster: localCluster, Step: "stepb"}}, op.Status.Starting)
			require.Contains(t, op.Status.Message, "KubeVela stopped while stepb ran")
			require.Equal(t, written, h.wrote("note-stepb"))
			require.Equal(t, "first", h.holder(t), "it keeps its target")

			h.request(t, op, "ann", v2alpha1.OperationActionRestart, false)
			h.look(t, op, 1)
			require.Contains(t, lastAttempt(op).Refused, "this runs stepb again")

			h.request(t, op, "ann", v2alpha1.OperationActionResume, false)
			h.look(t, op, 3)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
			require.Empty(t, op.Status.Starting)
		})
	}
}

func TestASafeStepIsRunAgainAfterAStop(t *testing.T) {
	h := shopHub(t, nil, "note", "note")
	op := h.start(t, "first")
	h.stopDuring(t, op, "stepb", true)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}

func TestARunCutShortCanBeEnded(t *testing.T) {
	noApprovals(t)
	h := shopHub(t, nil, "risky")
	op := h.start(t, "first")
	h.stopDuring(t, op, "stepa", true)
	h.look(t, op, 1)
	h.request(t, op, "ann", v2alpha1.OperationActionTerminate, false)
	h.look(t, op, 2)
	require.Equal(t, v2alpha1.OperationPhaseCancelled, op.Status.Phase)
	require.Equal(t, []v2alpha1.OperationStepRef{{Cluster: localCluster, Step: "stepa"}}, op.Status.Starting, "which step it was stays on record")
	h.request(t, op, "ann", v2alpha1.OperationActionRestart, false)
	h.look(t, op, 1)
	require.Contains(t, lastAttempt(op).Refused, "this runs stepa again")
	h.request(t, op, "ann", v2alpha1.OperationActionRestart, true)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Empty(t, op.Status.Starting)
}

func TestAnUnsafeStepDoesNotRunUnrecorded(t *testing.T) {
	noApprovals(t)
	h := shopHub(t, nil, "risky")
	op := h.start(t, "first")
	deaf, inner := true, h.Client.(client.WithWatch)
	h.Client = interceptor.NewClient(inner, interceptor.Funcs{SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
		if raw, _ := patch.Data(obj); deaf && string(raw) == `{"status":{"starting":[{"cluster":"local","step":"stepa"}]}}` {
			return kerrors.NewServiceUnavailable("away")
		}
		return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
	}})
	h.look(t, op, 1)
	require.Zero(t, h.wrote("note-stepa"))
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase)
	require.Contains(t, op.Status.Workflows[0].Steps[0].Message, "its start could not be recorded")
	deaf = false
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}

// The engine tries a failed step again by itself. Where the step may have done its work, that is for a person to say.
func TestAnUnsafeStepIsNotTriedAgainWhenItFails(t *testing.T) {
	noApprovals(t)
	for name, c := range map[string]struct {
		steps []wfv1alpha1.WorkflowStep
		want  v2alpha1.OperationPhase
		tries int
	}{
		"unsafe":            {[]wfv1alpha1.WorkflowStep{stepOf("stepa", "risky")}, v2alpha1.OperationPhaseFailed, 1},
		"unsafe in a group": {[]wfv1alpha1.WorkflowStep{groupOf("g", stepOf("stepa", "risky").WorkflowStepBase)}, v2alpha1.OperationPhaseFailed, 1},
		"safe beside it":    {[]wfv1alpha1.WorkflowStep{groupOf("g", stepOf("stepa", "note").WorkflowStepBase, stepOf("stepb", "risky").WorkflowStepBase)}, v2alpha1.OperationPhaseSucceeded, 3},
		"unsafe in a loop":  {[]wfv1alpha1.WorkflowStep{loopOf("step", "a", "risky")}, v2alpha1.OperationPhaseFailed, 1},
		"safe":              {[]wfv1alpha1.WorkflowStep{stepOf("stepa", "note")}, v2alpha1.OperationPhaseSucceeded, 3},
	} {
		t.Run(name, func(t *testing.T) {
			h := shopHub(t, func(tmpl *v2alpha1.OperationTemplate) { tmpl.Spec.Workflow.Steps = c.steps })
			tries, inner := 0, h.Client.(client.WithWatch)
			h.Client = interceptor.NewClient(inner, interceptor.Funcs{Create: func(ctx context.Context, cl client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
				if name := obj.GetName(); name == "note-stepa" || name == "note-step-0" {
					if tries++; tries < 3 {
						return kerrors.NewServiceUnavailable("away")
					}
				}
				return cl.Create(ctx, obj, opts...)
			}})
			singleton.KubeClient.Set(h.Client)
			op := h.start(t, "first")
			h.look(t, op, 5)
			require.Equal(t, c.want, op.Status.Phase, op.Status.Message)
			require.Equal(t, c.tries, tries)
			require.Empty(t, op.Status.Starting)
		})
	}
}

func stepOf(name, typ string) wfv1alpha1.WorkflowStep {
	return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: typ}}
}

func loopOf(name, item, typ string) wfv1alpha1.WorkflowStep {
	s := stepOf(name, typ)
	s.ForEach = &wfv1alpha1.ForEach{Items: &apiextensionsv1.JSON{Raw: []byte(`["` + item + `"]`)}}
	return s
}

func groupOf(name string, subs ...wfv1alpha1.WorkflowStepBase) wfv1alpha1.WorkflowStep {
	g := stepOf(name, "step-group")
	g.SubSteps = subs
	return g
}

func TestWhatStepsDidIsRecordedThroughABadSpell(t *testing.T) {
	noApprovals(t)
	h := shopHub(t, nil, "risky")
	op := h.start(t, "first")
	left, inner := 2, h.Client.(client.WithWatch)
	h.Client = interceptor.NewClient(inner, interceptor.Funcs{SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
		if h.wrote("note-stepa") > 0 && left > 0 {
			left--
			return kerrors.NewServiceUnavailable("away")
		}
		return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
	}})
	h.look(t, op, 3)
	require.Zero(t, left)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, 1, h.wrote("note-stepa"))
}
