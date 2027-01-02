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

package application

import (
	"context"
	"errors"
	"slices"
	"testing"

	"cuelang.org/go/cue"
	monitorContext "github.com/kubevela/pkg/monitor/context"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	ctrlEvent "sigs.k8s.io/controller-runtime/pkg/event"

	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
)

// maintains is an Operation on files whose step starts now, in the hub.
func maintains() *v2alpha1.Operation {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "maintain"}}
	op.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "shop", Name: "files"}
	op.Status.Phase = v2alpha1.OperationPhaseRunning
	op.Status.Template = &v2alpha1.OperationTemplateSnapshot{Spec: v2alpha1.OperationTemplateSpec{SuspendTargetReconciliation: true}}
	op.Status.Workflows = []v2alpha1.OperationWorkflowStatus{{Cluster: "local"}}
	op.Status.Starting = []v2alpha1.OperationStepRef{{Cluster: "local", Step: "stop"}}
	return op
}

func (s *shop) paused(cli, live client.Client) (pauses, error) {
	return (&AppHandler{Client: cli, apiReader: live, app: s.app}).findPauses(context.Background())
}

func TestWhatIsPausedIsReadPastTheCache(t *testing.T) {
	s := newShop(t)
	stale := maintains()
	stale.Status.Starting = nil
	cached, live := newShop(t), newShop(t)
	cached.objs, live.objs = append(cached.objs, stale), append(live.objs, maintains())
	p, err := s.paused(cached.hub(), live.hub())
	require.NoError(t, err)
	require.True(t, p.has(inTracker("files", "")))
	require.False(t, p.has(inTracker("web", "")))
	require.False(t, p.has(inTracker("files", "eu")))

	p, err = s.paused(cached.hub(), newShop(t).hub())
	require.NoError(t, err)
	require.Empty(t, p, "it has gone")

	broken := interceptor.NewClient(live.hub().(client.WithWatch), interceptor.Funcs{Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
		return errors.New("no answer")
	}})
	_, err = s.paused(cached.hub(), broken)
	require.ErrorContains(t, err, "no answer", "nothing is put back on a guess")

	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, false)
	p, err = s.paused(live.hub(), live.hub())
	require.NoError(t, err)
	require.Empty(t, p)
}

func TestARefreshLeavesWhatIsPaused(t *testing.T) {
	var applied []string
	apply := pauses{maintains()}.withholding(func(_ context.Context, comp common.ApplicationComponent, _ *cue.Value, cluster, _ string) (*unstructured.Unstructured, []*unstructured.Unstructured, bool, string, error) {
		applied = append(applied, comp.Name+"/"+cluster)
		return &unstructured.Unstructured{}, nil, true, "", nil
	})
	_, _, _, waiting, err := apply(context.Background(), common.ApplicationComponent{Name: "files"}, nil, "", "")
	require.NoError(t, err)
	require.Equal(t, "left as it is until Operation maintain is over", waiting)
	for _, at := range [][2]string{{"web", ""}, {"files", "eu"}} {
		_, _, _, waiting, _ = apply(context.Background(), common.ApplicationComponent{Name: at[0]}, nil, at[1], "")
		require.Empty(t, waiting)
	}
	require.Equal(t, []string{"web/", "files/eu"}, applied)
}

func TestTheApplicationSaysWhatIsPaused(t *testing.T) {
	status := &common.AppStatus{}
	status.SetConditions(condition.ReadyCondition("Render"))
	pauses{maintains()}.report(status)
	require.Equal(t, "component files in local is left as it is until Operation maintain is over", status.GetCondition(operation.ConditionTargetPaused).Message)
	whole := maintains()
	whole.Spec.Target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}
	whole.Status.Template.Spec.Attach.RunOnce = true
	pauses{whole}.report(status)
	require.Equal(t, "the Application is left as it is until Operation maintain is over", status.GetCondition(operation.ConditionTargetPaused).Message)
	pauses(nil).report(status)
	require.Len(t, status.Conditions, 1)
}

func TestAnApplicationWakesWhenItsTargetIsPausedAndLetGo(t *testing.T) {
	op := maintains()
	require.Len(t, migratedApplication(context.Background(), op), 1)
	before := op.DeepCopy()
	before.Status.Starting = nil
	require.True(t, migrationMoved(ctrlEvent.UpdateEvent{ObjectOld: before, ObjectNew: op}))
	require.True(t, migrationMoved(ctrlEvent.UpdateEvent{ObjectOld: op, ObjectNew: over(op)}))
	on := op.DeepCopy()
	on.Status.Starting, on.Status.FirstStepTime = nil, &metav1.Time{}
	on.Status.Workflows[0].Steps = []v2alpha1.OperationWorkflowStepStatus{{WorkflowStepStatus: workflowv1alpha1.WorkflowStepStatus{
		StepStatus: workflowv1alpha1.StepStatus{Name: "stop", Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}
	require.False(t, migrationMoved(ctrlEvent.UpdateEvent{ObjectOld: op, ObjectNew: on}), "it is paused as it was")
}

// drift is a resource keeper that says which of the recorded resources it was told to leave.
type drift struct {
	resourcekeeper.ResourceKeeper
	recorded []v1beta1.ManagedResource
	left     []string
	asked    bool
}

// Compositions holds none.
func (d *drift) Compositions() resourcekeeper.CompositionStore {
	return composition.NewMemoryStore()
}

func (d *drift) StateKeep(_ context.Context, except ...func(v1beta1.ManagedResource) bool) error {
	d.asked = true
	for _, mr := range d.recorded {
		if slices.ContainsFunc(except, func(leave func(v1beta1.ManagedResource) bool) bool { return leave(mr) }) {
			d.left = append(d.left, mr.Component+"/"+mr.Cluster)
		}
	}
	return nil
}

func TestNothingAppliesWhatIsPausedOnceItIsDeployed(t *testing.T) {
	s := newShop(t)
	s.objs = append(s.objs, maintains())
	cli := s.hub()
	files := common.ApplicationComponent{Name: "files"}
	s.app.Spec.Components = []common.ApplicationComponent{files}
	s.app.Status.Services = []common.ApplicationComponentStatus{{Name: "files", WorkloadHealthy: true}}
	keeper := &drift{recorded: []v1beta1.ManagedResource{inTracker("files", ""), inTracker("files", "eu"), inTracker("web", "")}}
	h := &AppHandler{Client: cli, apiReader: cli, app: s.app, services: s.app.Status.Services, resourceKeeper: keeper, deployed: true}
	r := &Reconciler{Client: cli, Recorder: event.NewNopRecorder()}
	ctx := monitorContext.NewTraceContext(context.Background(), "")

	r.stateKeep(ctx, h, s.app)
	require.Equal(t, []string{"files/"}, keeper.left)
	// Neither has a parser, so either would panic if it got as far as rendering files.
	require.NoError(t, h.applyPostDispatchTraits(ctx, nil, nil))
	require.False(t, r.reapplyComponents(ctx, h, nil, nil, s.app, map[string]common.ApplicationComponent{"files": files}), "it is to be looked at again")

	h.apiReader = interceptor.NewClient(cli.(client.WithWatch), interceptor.Funcs{Get: func(context.Context, client.WithWatch, client.ObjectKey, client.Object, ...client.GetOption) error {
		return errors.New("no answer")
	}})
	keeper.asked, h.services = false, nil
	r.stateKeep(ctx, h, s.app)
	require.False(t, keeper.asked)
	require.Contains(t, s.app.Status.GetCondition("StateKeep").Message, "no answer")
	require.ErrorContains(t, h.applyPostDispatchTraits(ctx, nil, nil), "no answer")
	h.deployed = false
	require.NoError(t, h.applyPostDispatchTraits(ctx, nil, nil), "a rollout applies it whatever runs")
}
