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
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	kruisev1alpha1 "github.com/openkruise/rollouts/api/v1alpha1"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

type whoKey struct{}

// controlled is a hub with the Application shop, whose component web is a Rollout. writes says who made each, readers who read
// shop, and failing are the errors the next writes to shop's status meet.
type controlled struct {
	client.Client
	writes  []string
	readers []string
	failing []error
}

func newControlled(t *testing.T, st *apicommon.WorkflowStatus, phase kruisev1alpha1.RolloutPhase, paused bool, more ...client.Object) *controlled {
	t.Helper()
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop"}}
	app.Status.Workflow = st
	mr := v1beta1.ManagedResource{OAMObjectReference: apicommon.OAMObjectReference{Component: "web"}}
	mr.APIVersion, mr.Kind, mr.Namespace, mr.Name = kruisev1alpha1.SchemeGroupVersion.String(), "Rollout", "team", "web"
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "shop-v1-team", Labels: map[string]string{oam.LabelAppName: "shop", oam.LabelAppNamespace: "team"}},
		Spec: v1beta1.ResourceTrackerSpec{Type: v1beta1.ResourceTrackerTypeVersioned, ManagedResources: []v1beta1.ManagedResource{mr}}}
	rollout := &kruisev1alpha1.Rollout{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "web"}}
	rollout.Status.Phase, rollout.Spec.Strategy.Paused = phase, paused
	h := &controlled{}
	note := func(ctx context.Context, obj client.Object) {
		who, _ := ctx.Value(whoKey{}).(string)
		h.writes = append(h.writes, who+" "+obj.GetName())
	}
	fails := func() error {
		if len(h.failing) == 0 {
			return nil
		}
		err := h.failing[0]
		h.failing = h.failing[1:]
		return err
	}
	h.Client = fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(append(more, app, rt, rollout)...).WithStatusSubresource(&v1beta1.Application{}).
		WithInterceptorFuncs(interceptor.Funcs{
			Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
				if who, ok := ctx.Value(whoKey{}).(string); ok && key.Name == "shop" {
					h.readers = append(h.readers, who)
				}
				return c.Get(ctx, key, obj, opts...)
			},
			Update: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.UpdateOption) error {
				note(ctx, obj)
				return c.Update(ctx, obj, opts...)
			},
			SubResourceUpdate: func(ctx context.Context, c client.Client, sub string, obj client.Object, opts ...client.SubResourceUpdateOption) error {
				if err := fails(); err != nil {
					return err
				}
				note(ctx, obj)
				return c.SubResource(sub).Update(ctx, obj, opts...)
			},
			SubResourcePatch: func(ctx context.Context, c client.Client, sub string, obj client.Object, patch client.Patch, opts ...client.SubResourcePatchOption) error {
				if err := fails(); err != nil {
					return err
				}
				note(ctx, obj)
				return c.SubResource(sub).Patch(ctx, obj, patch, opts...)
			},
		}).Build()
	return h
}

func (h *controlled) does(action WorkflowAction, step string) (string, error) {
	as := func(who string) context.Context { return context.WithValue(context.Background(), whoKey{}, who) }
	return ControlWorkflow(as("account"), as("kubevela"), h.Client, client.ObjectKey{Namespace: "team", Name: "shop"}, WorkflowControl{Action: action, Step: step})
}

func (h *controlled) workflow(t *testing.T) *apicommon.WorkflowStatus {
	t.Helper()
	app := &v1beta1.Application{}
	require.NoError(t, h.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "shop"}, app))
	return app.Status.Workflow
}

func (h *controlled) paused(t *testing.T) bool {
	t.Helper()
	rollout := &kruisev1alpha1.Rollout{}
	require.NoError(t, h.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "web"}, rollout))
	return rollout.Spec.Strategy.Paused
}

func running() *apicommon.WorkflowStatus {
	return &apicommon.WorkflowStatus{Steps: []workflowv1alpha1.WorkflowStepStatus{{StepStatus: workflowv1alpha1.StepStatus{Name: "deploy", Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}
}

func suspended() *apicommon.WorkflowStatus {
	st := running()
	st.Suspend, st.Steps[0].Phase = true, workflowv1alpha1.WorkflowStepPhaseSuspending
	return st
}

func inPhase(phase workflowv1alpha1.WorkflowStepPhase) *apicommon.WorkflowStatus {
	st := running()
	st.Steps[0].Phase = phase
	return st
}

// gates is a workflow with a group of two gates in the phase given, beside another.
func gates(phase workflowv1alpha1.WorkflowStepPhase) *apicommon.WorkflowStatus {
	gate := func(name string) workflowv1alpha1.StepStatus {
		return workflowv1alpha1.StepStatus{Name: name, Phase: phase}
	}
	return &apicommon.WorkflowStatus{Suspend: phase == workflowv1alpha1.WorkflowStepPhaseSuspending, Steps: []workflowv1alpha1.WorkflowStepStatus{
		{StepStatus: gate("group"), SubStepsStatus: []workflowv1alpha1.StepStatus{gate("east"), gate("west")}}, {StepStatus: gate("other")}}}
}

func TestOneStepIsControlled(t *testing.T) {
	const on, off = workflowv1alpha1.WorkflowStepPhaseRunning, workflowv1alpha1.WorkflowStepPhaseSuspending
	for action, tc := range map[WorkflowAction]struct {
		from, to workflowv1alpha1.WorkflowStepPhase
		did      string
	}{WorkflowResume: {off, on, "resumed"}, WorkflowSuspend: {on, off, "suspended"}} {
		for _, step := range []string{"other", "west"} {
			t.Run(string(action)+" "+step, func(t *testing.T) {
				h := newControlled(t, gates(tc.from), kruisev1alpha1.RolloutPhaseProgressing, action == WorkflowResume)
				message, err := h.does(action, step)
				require.NoError(t, err)
				require.Equal(t, tc.did+" step "+step+" of the workflow of Application shop", message)
				once := h.workflow(t)
				phases := map[string]workflowv1alpha1.WorkflowStepPhase{}
				for _, s := range once.Steps {
					phases[s.Name] = s.Phase
					for _, sub := range s.SubStepsStatus {
						phases[sub.Name] = sub.Phase
					}
				}
				require.Equal(t, tc.to, phases[step])
				require.Equal(t, tc.from, phases["east"], "its neighbour is left as it was")
				require.Equal(t, action == WorkflowResume, h.paused(t), "the rollouts are the whole workflow's")
				require.Equal(t, []string{"account shop"}, h.writes)

				message, err = h.does(action, step)
				require.NoError(t, err, "a step cut short is run again")
				require.Contains(t, message, "already")
				require.Equal(t, once, h.workflow(t))
				require.Len(t, h.writes, 1)
			})
		}
	}
}

// Between the two goes, the resumed step may have finished.
func TestAResumedStepThatIsOverIsResumedAlready(t *testing.T) {
	h := newControlled(t, inPhase(workflowv1alpha1.WorkflowStepPhaseSucceeded), kruisev1alpha1.RolloutPhaseHealthy, false)
	message, err := h.does(WorkflowResume, "deploy")
	require.NoError(t, err)
	require.Contains(t, message, "already")
	require.Empty(t, h.writes)
}

func TestTheAccountControlsTheWorkflowAndKubeVelaItsRollouts(t *testing.T) {
	h := newControlled(t, running(), kruisev1alpha1.RolloutPhaseProgressing, false)
	message, err := h.does(WorkflowSuspend, "")
	require.NoError(t, err)
	require.Equal(t, "suspended the workflow of Application shop", message)
	require.True(t, h.workflow(t).Suspend)
	require.Equal(t, workflowv1alpha1.WorkflowStepPhaseSuspending, h.workflow(t).Steps[0].Phase)
	require.True(t, h.paused(t))
	require.Equal(t, []string{"account shop", "kubevela web"}, h.writes, "nothing is paused for an account that may not suspend")

	h.writes = nil
	_, err = h.does(WorkflowResume, "")
	require.NoError(t, err)
	require.False(t, h.workflow(t).Suspend)
	require.Equal(t, workflowv1alpha1.WorkflowStepPhaseRunning, h.workflow(t).Steps[0].Phase)
	require.False(t, h.paused(t))
	require.Equal(t, []string{"account shop", "kubevela web"}, h.writes)
}

func TestAnAccountThatMayNotLeavesTheRolloutsBe(t *testing.T) {
	h := newControlled(t, running(), kruisev1alpha1.RolloutPhaseProgressing, false)
	h.failing = []error{kerrors.NewForbidden(v1beta1.SchemeGroupVersion.WithResource("applications").GroupResource(), "shop", nil)}
	_, err := h.does(WorkflowSuspend, "")
	require.True(t, kerrors.IsForbidden(err), err)
	require.False(t, h.paused(t))
	require.Empty(t, h.writes)
}

func TestAControlReadsAgainAfterAConflict(t *testing.T) {
	h := newControlled(t, running(), kruisev1alpha1.RolloutPhaseHealthy, false)
	h.failing = []error{kerrors.NewConflict(v1beta1.SchemeGroupVersion.WithResource("applications").GroupResource(), "shop", nil)}
	_, err := h.does(WorkflowRestart, "")
	require.NoError(t, err)
	require.Nil(t, h.workflow(t))
	require.Equal(t, []string{"account shop"}, h.writes)
	require.Equal(t, []string{"account", "account"}, h.readers)
}

// A step cut short is run again, so each control is the same done twice.
func TestAControlDoneTwiceIsDoneOnce(t *testing.T) {
	for action, st := range map[WorkflowAction]*apicommon.WorkflowStatus{
		WorkflowSuspend: running(), WorkflowResume: suspended(), WorkflowRestart: running(), WorkflowTerminate: running(),
	} {
		t.Run(string(action), func(t *testing.T) {
			h := newControlled(t, st, kruisev1alpha1.RolloutPhaseHealthy, false)
			_, err := h.does(action, "")
			require.NoError(t, err)
			once := h.workflow(t)
			_, err = h.does(action, "")
			require.NoError(t, err)
			require.Equal(t, once, h.workflow(t))
			if action == WorkflowTerminate || action == WorkflowRestart {
				require.Len(t, h.writes, 1)
			}
		})
	}
}

func TestTerminate(t *testing.T) {
	h := newControlled(t, running(), kruisev1alpha1.RolloutPhaseHealthy, false)
	_, err := h.does(WorkflowTerminate, "")
	require.NoError(t, err)
	require.True(t, h.workflow(t).Terminated)
	require.Equal(t, []string{"account shop"}, h.writes)

	h = newControlled(t, &apicommon.WorkflowStatus{Finished: true}, kruisev1alpha1.RolloutPhaseHealthy, false)
	message, err := h.does(WorkflowTerminate, "")
	require.NoError(t, err)
	require.Equal(t, "the workflow of Application shop is over already", message)
	require.False(t, h.workflow(t).Terminated, "one that finished did not fail")
}

func TestWhatCannotBeControlled(t *testing.T) {
	over := running()
	over.Terminated = true
	for name, tc := range map[string]struct {
		st     *apicommon.WorkflowStatus
		action WorkflowAction
		step   string
		why    string
	}{
		"suspend what has no workflow":   {action: WorkflowSuspend, why: "the Application shop has no workflow yet"},
		"resume what has no workflow":    {action: WorkflowResume, why: "the Application shop has no workflow yet"},
		"terminate what has no workflow": {action: WorkflowTerminate, why: "the Application shop has no workflow yet"},
		"suspend what was terminated":    {st: over, action: WorkflowSuspend, why: "was terminated"},
		"resume what was terminated":     {st: over, action: WorkflowResume, why: "was terminated"},
		"suspend no such step":           {st: running(), action: WorkflowSuspend, step: "nope", why: "has no step nope"},
		"resume no such step":            {st: suspended(), action: WorkflowResume, step: "nope", why: "has no step nope"},
		"suspend a step that is over":    {st: inPhase(workflowv1alpha1.WorkflowStepPhaseSucceeded), action: WorkflowSuspend, step: "deploy", why: "is not running: it is succeeded"},
		"resume a step yet to start":     {st: inPhase(workflowv1alpha1.WorkflowStepPhasePending), action: WorkflowResume, step: "deploy", why: "has not started"},
		"terminate one step":             {st: running(), action: WorkflowTerminate, step: "deploy", why: "terminate takes no step"},
		"roll back what is running":      {st: running(), action: WorkflowRollback, why: "can not rollback a running workflow"},
		"something else":                 {st: running(), action: "delete", why: `there is no action "delete"`},
	} {
		t.Run(name, func(t *testing.T) {
			h := newControlled(t, tc.st, kruisev1alpha1.RolloutPhaseProgressing, false)
			_, err := h.does(tc.action, tc.step)
			require.ErrorContains(t, err, tc.why)
			require.Empty(t, h.writes)
		})
	}
}

func TestKubeVelaRollsBack(t *testing.T) {
	good := v1beta1.ApplicationSpec{Components: []apicommon.ApplicationComponent{{Name: "web", Type: "webservice"}}}
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop-v1"}}
	rev.Spec.Application.Spec = good
	h := newControlled(t, &apicommon.WorkflowStatus{Terminated: true}, kruisev1alpha1.RolloutPhaseHealthy, false, rev)
	app := &v1beta1.Application{}
	require.NoError(t, h.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "shop"}, app))
	app.Status.LatestRevision = &apicommon.Revision{Name: "shop-v1", Revision: 1}
	require.NoError(t, h.Client.Status().Update(context.Background(), app))
	h.writes = nil

	message, err := h.does(WorkflowRollback, "")
	require.NoError(t, err)
	require.Equal(t, "rolled Application shop back", message)
	require.NotContains(t, h.readers, "account")
	require.Equal(t, []string{"kubevela shop"}, h.writes)
	require.NoError(t, h.Get(context.Background(), client.ObjectKeyFromObject(app), app))
	require.Equal(t, good, app.Spec)
}

func TestKubeVelaRestartsFromOneStep(t *testing.T) {
	st := running()
	st.Steps[0].Phase, st.Finished = workflowv1alpha1.WorkflowStepPhaseFailed, true
	h := newControlled(t, st, kruisev1alpha1.RolloutPhaseHealthy, false)
	app := &v1beta1.Application{}
	require.NoError(t, h.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "shop"}, app))
	app.Spec.Workflow = &v1beta1.Workflow{Steps: steps("deploy")}
	require.NoError(t, h.Update(context.Background(), app))
	h.writes = nil

	message, err := h.does(WorkflowRestart, "deploy")
	require.NoError(t, err)
	require.Equal(t, "restarted the workflow of Application shop from step deploy", message)
	require.Equal(t, []string{"kubevela shop"}, h.writes)
	require.False(t, h.workflow(t).Finished)
	require.Empty(t, h.workflow(t).Steps)

	_, err = h.does(WorkflowRestart, "nope")
	require.ErrorContains(t, err, "nope")
}

func steps(names ...string) []wfv1alpha1.WorkflowStep {
	var out []wfv1alpha1.WorkflowStep
	for _, n := range names {
		out = append(out, wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: n, Type: "suspend"}})
	}
	return out
}
