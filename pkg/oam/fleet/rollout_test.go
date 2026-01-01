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

package fleet

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

func family() []client.Object {
	return []client.Object{
		rollout("parent", func(r *v1beta1.ClusterRollout) {
			r.Spec.TargetBlueprint = nil
			r.Spec.TargetBlueprints = []v1beta1.ClusterRolloutTarget{{Name: "llm"}, {Name: "workload"}}
			r.Spec.Workflow = &v1beta1.ClusterRolloutWorkflow{Steps: secretSteps()}
			r.Status.Steps = secretSteps()
			r.Status.Workflow = &workflowv1alpha1.WorkflowRunStatus{Steps: []workflowv1alpha1.WorkflowStepStatus{{StepStatus: workflowv1alpha1.StepStatus{Name: "all", Phase: workflowv1alpha1.WorkflowStepPhaseRunning}}}}
			r.Status.TargetBlueprints = []v1beta1.ClusterRolloutTarget{{Name: "llm", Revision: "llm-v1.4.0"}, {Name: "workload", Revision: "workload-v3.1.0"}}
			r.Status.Children = []v1beta1.ClusterRolloutChild{{Name: "kid", UID: "kid", Step: "roll", Blueprint: "llm"}, {Name: "retaken", UID: "gone", Step: "roll"}, {Name: "coming", Step: "roll"}, {Name: "deleted", UID: "deleted", Step: "roll"}}
		}),
		rollout("kid", func(r *v1beta1.ClusterRollout) {
			r.Status.Parent = &v1beta1.ClusterRolloutParent{Name: "parent", UID: "parent", Step: "roll"}
			r.Status.Steps = secretSteps()
			r.Status.Clusters = []v1beta1.ClusterRolloutCluster{{Name: "llm-eu", To: "llm-v1.4.0", Status: v1beta1.RolloutClusterMoving}}
		}),
		rollout("retaken", nil),
	}
}

func TestARolloutIsShownWithThoseItStarted(t *testing.T) {
	cli := hub(nil, family()...)
	got, err := GetRollout(ctx, cli, ns, "parent", false)
	require.NoError(t, err)
	require.Len(t, got.Children, 1, "only one whose UID is the one on record")
	require.Equal(t, "kid", got.Children[0].Metadata.Name)
	require.Equal(t, "parent", got.Children[0].Status.Parent.Name)
	require.Equal(t, "llm-eu", got.Children[0].Status.Clusters[0].Name)
	require.Len(t, got.Status.Children, 4)
	require.Equal(t, "cormac", got.Spec.Invoker.User)
	require.Empty(t, got.May, "it was not asked for")

	steps := got.Status.Steps
	require.Len(t, steps, 2)
	require.Equal(t, "Step all", steps[0].Alias)
	require.Equal(t, "DAG", steps[0].Mode)
	require.Equal(t, "roll-clusters", steps[0].SubSteps[0].Type)
	require.Equal(t, []string{"before"}, steps[1].DependsOn)
	require.Equal(t, "DAG", steps[1].ForEach.Mode)
	require.NotContains(t, shown(t, got), neverShown)

	_, err = GetRollout(ctx, cli, ns, "none", false)
	require.True(t, missing(err, KindRollout))
	require.True(t, apierrors.IsNotFound(err), "what the API server said is kept")
	require.EqualError(t, err, "there is no rollout none in namespace platform")
}

func TestTheRolloutsAreTheNewestFirstWithoutTheirSteps(t *testing.T) {
	objs := family()
	for i, o := range objs {
		o.SetCreationTimestamp(metav1.NewTime(time.Unix(int64(100*i), 0)))
	}
	elsewhere := rollout("elsewhere", nil)
	elsewhere.Namespace = "other"
	cli := hub(nil, append(objs, elsewhere)...)
	got, err := ListRollouts(ctx, cli, ns)
	require.NoError(t, err)
	var names []string
	for _, r := range got {
		names = append(names, r.Metadata.Name)
		require.Empty(t, r.Status.Steps)
		require.Empty(t, r.Status.Clusters)
	}
	require.Equal(t, []string{"retaken", "kid", "parent"}, names)
	require.NotNil(t, got[2].Spec.Workflow, "it still says that its steps are its own")
	require.NotContains(t, shown(t, got), neverShown)
	got, err = ListRollouts(ctx, cli, "")
	require.NoError(t, err)
	require.Len(t, got, 4)
}

func TestWhatWaits(t *testing.T) {
	at := func(name string, phase workflowv1alpha1.WorkflowStepPhase, sub ...workflowv1alpha1.StepStatus) workflowv1alpha1.WorkflowStepStatus {
		return workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: name, Phase: phase}, SubStepsStatus: sub}
	}
	const waits, done = workflowv1alpha1.WorkflowStepPhaseSuspending, workflowv1alpha1.WorkflowStepPhaseSucceeded
	for name, tc := range map[string]struct {
		steps []workflowv1alpha1.WorkflowStepStatus
		want  []string
	}{
		"nothing":                      {steps: []workflowv1alpha1.WorkflowStepStatus{at("roll", done)}},
		"a step":                       {steps: []workflowv1alpha1.WorkflowStepStatus{at("roll", done), at("ask", waits)}, want: []string{"ask"}},
		"one in a group, once":         {steps: []workflowv1alpha1.WorkflowStepStatus{at("group", waits, at("ask", waits).StepStatus, at("tell", done).StepStatus)}, want: []string{"ask"}},
		"a group whose steps say less": {steps: []workflowv1alpha1.WorkflowStepStatus{at("group", waits, at("tell", done).StepStatus)}, want: []string{"group"}},
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, tc.want, (&Rollout{Status: RolloutStatus{Workflow: &Progress{Steps: tc.steps}}}).Waiting())
		})
	}
	require.Empty(t, (&Rollout{}).Waiting())
}

func TestWhatThePersonMayDoToARollout(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*v1beta1.ClusterRollout)
		fail   func(verb, kind string) error
		want   []Act
	}{
		"one that runs":        {want: []Act{ActPause, ActTerminate}},
		"one that is paused":   {change: func(r *v1beta1.ClusterRollout) { r.Spec.Paused = true }, want: []Act{ActUnpause, ActTerminate}},
		"a sub-step waits":     {change: func(r *v1beta1.ClusterRollout) { r.Status.Workflow = waitingFor("ask") }, want: []Act{ActPause, ActResume, ActTerminate}},
		"one that is undone":   {change: func(r *v1beta1.ClusterRollout) { r.Status.Phase = v1beta1.RolloutRollingBack }, want: []Act{ActTerminate}},
		"one that is over":     {change: func(r *v1beta1.ClusterRollout) { r.Status.Phase = v1beta1.RolloutFailed }},
		"the hub lets nothing": {fail: refuse("patch")},
		"the hub takes no request": {fail: refuse("patch status"),
			change: func(r *v1beta1.ClusterRollout) { r.Status.Workflow = waitingFor("ask") }, want: []Act{ActPause}},
	} {
		t.Run(name, func(t *testing.T) {
			cli := hub(tc.fail, rollout("r", tc.change))
			got, err := GetRollout(ctx, cli, ns, "r", true)
			require.NoError(t, err)
			require.Equal(t, tc.want, got.May)
			after := &v1beta1.ClusterRollout{}
			require.NoError(t, cli.Get(ctx, types.NamespacedName{Namespace: ns, Name: "r"}, after))
			require.Nil(t, after.Status.Request, "asking changes nothing")
			require.Equal(t, name == "one that is paused", after.Spec.Paused)
		})
	}
}

func TestActOnARollout(t *testing.T) {
	old := &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutResume, Step: "ask", By: "cormac", Time: ptr.To(metav1.Now())}
	for name, tc := range map[string]struct {
		act    Act
		step   string
		paused bool
		want   *v1beta1.ClusterRolloutRequest
	}{
		"pause":         {act: ActPause, paused: true, want: old},
		"unpause":       {act: ActUnpause, want: old},
		"resume all":    {act: ActResume, want: &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutResume}},
		"resume a step": {act: ActResume, step: "ask", want: &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutResume, Step: "ask"}},
		"terminate":     {act: ActTerminate, step: "ask", want: &v1beta1.ClusterRolloutRequest{Action: v1beta1.RolloutTerminate}},
	} {
		t.Run(name, func(t *testing.T) {
			cli := hub(nil, rollout("r", func(r *v1beta1.ClusterRollout) {
				r.Spec.Paused = tc.act == ActUnpause
				r.Status.Request = old
			}))
			require.NoError(t, ActOnRollout(ctx, cli, ns, "r", tc.act, tc.step))
			after := &v1beta1.ClusterRollout{}
			require.NoError(t, cli.Get(ctx, types.NamespacedName{Namespace: ns, Name: "r"}, after))
			require.Equal(t, tc.paused, after.Spec.Paused)
			if tc.want == old {
				require.Equal(t, "cormac", after.Status.Request.By)
			} else {
				require.Equal(t, tc.want, after.Status.Request, "KubeVela writes who asked and when")
			}
		})
	}
	cli := hub(nil, rollout("r", nil))
	require.ErrorIs(t, ActOnRollout(ctx, cli, ns, "r", "explode", ""), ErrUnknownAct)
	require.True(t, missing(ActOnRollout(ctx, cli, ns, "none", ActPause, ""), KindRollout))
}

func TestStartARollout(t *testing.T) {
	llm := v1beta1.ClusterRolloutTarget{Name: "llm", Revision: "llm-v1.4.0"}
	many := []v1beta1.ClusterRolloutTarget{{Name: "data"}, llm}
	there := []client.Object{strategy("slow"), version("llm", "1.4.0", nil),
		&v1beta1.ClusterBlueprint{ObjectMeta: named("llm")}, &v1beta1.ClusterBlueprint{ObjectMeta: named("data")}}
	for name, tc := range map[string]struct {
		request StartRequest
		named   string
		want    v1beta1.ClusterRolloutSpec
		gone    Kind
		says    string
	}{
		"a version, all at once": {request: StartRequest{TargetBlueprint: &llm, BreakRequirements: true}, named: "llm-v1-4-0-",
			want: v1beta1.ClusterRolloutSpec{TargetBlueprint: &llm, BreakRequirements: true}},
		"the newest, by a strategy": {request: StartRequest{TargetBlueprint: &many[0], Strategy: "slow"}, named: "data-",
			want: v1beta1.ClusterRolloutSpec{TargetBlueprint: &many[0], StrategyRef: &v1beta1.ClusterRolloutStrategyReference{Name: "slow"}}},
		"several, by a strategy": {request: StartRequest{TargetBlueprints: many, Strategy: "slow"}, named: "slow-",
			want: v1beta1.ClusterRolloutSpec{TargetBlueprints: many, StrategyRef: &v1beta1.ClusterRolloutStrategyReference{Name: "slow"}}},
		"several, by its own steps": {request: StartRequest{TargetBlueprints: many, Steps: secretSteps()}, named: "rollout-",
			want: v1beta1.ClusterRolloutSpec{TargetBlueprints: many, Workflow: &v1beta1.ClusterRolloutWorkflow{Steps: secretSteps()}}},
		"no such blueprint": {request: StartRequest{TargetBlueprints: []v1beta1.ClusterRolloutTarget{llm, {Name: "none"}}}, gone: KindBlueprint, says: "there is no blueprint none in namespace platform"},
		"another's version": {request: StartRequest{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "data", Revision: "llm-v1.4.0"}}, gone: KindVersion, says: "blueprint data has no version llm-v1.4.0"},
		"no such version":   {request: StartRequest{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "llm", Revision: "llm-v9.0.0"}}, gone: KindVersion, says: "blueprint llm has no version llm-v9.0.0"},
		"no such strategy":  {request: StartRequest{TargetBlueprint: &llm, Strategy: "none"}, gone: KindStrategy, says: "there is no rollout strategy none in namespace platform"},
	} {
		t.Run(name, func(t *testing.T) {
			cli := hub(nil, there...)
			count := func() int {
				var all v1beta1.ClusterRolloutList
				require.NoError(t, cli.List(ctx, &all))
				return len(all.Items)
			}
			tc.request.Namespace = ns
			_, err := StartRollout(ctx, cli, tc.request, client.DryRunAll)
			require.Equal(t, tc.gone != "", err != nil, "a dry run answers as the start would")
			require.Zero(t, count(), "and keeps nothing")
			made, err := StartRollout(ctx, cli, tc.request)
			if tc.gone != "" {
				require.True(t, missing(err, tc.gone))
				require.EqualError(t, err, tc.says)
				require.Zero(t, count())
				return
			}
			require.NoError(t, err)
			require.True(t, strings.HasPrefix(made.Name, tc.named) && len(made.Name) > len(tc.named), made.Name)
			ro := &v1beta1.ClusterRollout{}
			require.NoError(t, cli.Get(ctx, made, ro))
			require.JSONEq(t, shown(t, tc.want), shown(t, ro.Spec))
			require.Nil(t, ro.Spec.Invoker, "KubeVela writes it")
		})
	}
}

func TestARolloutThatWouldBreakRequirements(t *testing.T) {
	refused := func(why string) error {
		return &apierrors.StatusError{ErrStatus: metav1.Status{Status: metav1.StatusFailure, Code: 403, Reason: metav1.StatusReasonForbidden,
			Message: `admission webhook "validating.core.oam.dev.v1beta1.clusterrollouts" denied the request: ` + why}}
	}
	start := func(why string) error {
		cli := hub(func(verb, _ string) error {
			if verb == "create" {
				return refused(why)
			}
			return nil
		}, &v1beta1.ClusterBlueprint{ObjectMeta: named("data")})
		_, err := StartRollout(ctx, cli, StartRequest{Namespace: ns, TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "data"}})
		return err
	}
	broken := []string{"eu, as Application shop/chat: llm needs the plane serving", "us, as web requires data ^1.0"}
	err := start("spec.targetBlueprint: Forbidden: " + clusterrequires.RolloutBreaks("data-v2.0.0", broken))
	var breaks *BreaksError
	require.ErrorAs(t, err, &breaks)
	require.Equal(t, "updating to data-v2.0.0 breaks what requires the current version: eu, as Application shop/chat: llm needs the plane serving; us, as web requires data ^1.0", breaks.Says)
	require.True(t, apierrors.IsForbidden(err), "it is still what the API server answered")

	require.False(t, errors.As(start("spec.targetBlueprint: Forbidden: another rollout moves these clusters"), &breaks), "any other refusal stands")
}

func TestTheNameOfARolloutFits(t *testing.T) {
	name := rolloutName(StartRequest{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: strings.Repeat("a", 49) + "-b"}})
	require.Equal(t, strings.Repeat("a", 49)+"-", name)
}

func TestARefusalSaysEachOfItsCauses(t *testing.T) {
	refused := func(why string, causes ...metav1.StatusCause) error {
		return &apierrors.StatusError{ErrStatus: metav1.Status{Status: metav1.StatusFailure, Code: 403, Reason: metav1.StatusReasonForbidden,
			Message: `admission webhook "a" denied the request: ` + why, Details: &metav1.StatusDetails{Causes: causes}}}
	}
	may := metav1.StatusCause{Type: metav1.CauseTypeForbidden, Field: "spec.a", Message: "Forbidden: bob may not use a"}
	gone := metav1.StatusCause{Type: metav1.CauseTypeFieldValueNotFound, Field: "spec.b", Message: `Not found: "gone"`}
	for want, tc := range map[string]struct {
		err          error
		notPermitted bool
	}{
		"bob may not use a":                            {refused("spec.a: Forbidden: bob may not use a", may), true},
		`bob may not use a; spec.b: Not found: "gone"`: {refused(`[spec.a: Forbidden: bob may not use a, spec.b: Not found: "gone"]`, may, gone), true},
		`spec.b: Not found: "gone"`:                    {refused(`spec.b: Not found: "gone"`, gone), false},
		"too many":                                     {refused("spec.a: Forbidden: too many"), false},
	} {
		says, ok := Refusal(tc.err)
		require.True(t, ok, want)
		require.Equal(t, want, says)
		require.Equal(t, tc.notPermitted, NotPermitted(tc.err), want)
	}
	_, ok := Refusal(errors.New("no"))
	require.False(t, ok)
}
