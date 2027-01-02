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

package apptrigger

import (
	"context"
	"testing"
	"time"

	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func app(triggers ...v1beta1.ApplicationTrigger) *v1beta1.Application {
	return &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "shop", UID: "uid-1"},
		Spec:       v1beta1.ApplicationSpec{Triggers: triggers},
	}
}

func watch(name, props string) v1beta1.ApplicationTrigger {
	return v1beta1.ApplicationTrigger{
		Name:   name,
		Source: v1beta1.ApplicationTriggerSource{Type: engine.SourceTypeResourceWatcher, Properties: &runtime.RawExtension{Raw: []byte(props)}},
		Action: v1beta1.ApplicationTriggerAction{Type: ActionRestartWorkflow},
	}
}

func noop(v1beta1.ApplicationTriggerAction) (engine.Action, error) {
	return engine.ActionFunc(nil), nil
}

func TestBuildPinsAWatchToTheApplication(t *testing.T) {
	b := Build(context.Background(), app(watch("on-secret", `{"apiVersion":"v1","kind":"Secret","name":"db"}`)), DefaultSettings(), noop, nil)
	require.Empty(t, b.Refused)
	require.Len(t, b.Triggers, 1)
	r := b.Triggers[0].Source.Resource
	require.Equal(t, "shop", r.Namespace, "an unset namespace is the Application's")
	require.Equal(t, "db", r.Name)
	require.Equal(t, DefaultDebounce, b.Triggers[0].Debounce)
}

func TestBuildRefuses(t *testing.T) {
	cases := map[string]struct {
		trigger v1beta1.ApplicationTrigger
		want    string
	}{
		"a kind not allowed": {watch("x", `{"apiVersion":"apps/v1","kind":"Deployment"}`), "may watch v1/Secret, v1/ConfigMap, config.oam.dev/v1alpha1/Config, core.oam.dev/v1beta1/Application only"},
		"another namespace":  {watch("x", `{"apiVersion":"v1","kind":"Secret","namespace":"kube-system"}`), "own namespace only"},
		"another cluster":    {watch("x", `{"apiVersion":"v1","kind":"Secret","clusters":["prod"]}`), "the hub only"},
		"an unknown source":  {v1beta1.ApplicationTrigger{Name: "x", Source: v1beta1.ApplicationTriggerSource{Type: "webhook-trigger"}, Action: v1beta1.ApplicationTriggerAction{Type: ActionRestartWorkflow}}, "is a TriggerDefinition, which cannot be read here"},
		"an unknown action": {func() v1beta1.ApplicationTrigger {
			t := watch("x", `{"apiVersion":"v1","kind":"Secret"}`)
			t.Action.Type = "Not A Name"
			return t
		}(), "RFC 1123"},
		"properties that do not parse": {func() v1beta1.ApplicationTrigger {
			t := watch("x", `{"apiVersion":"v1","kind":"Secret"}`)
			t.Action = v1beta1.ApplicationTriggerAction{Type: "stamp", Properties: &runtime.RawExtension{Raw: []byte(`{"a":"$(context."}`)}}
			return t
		}(), "properties"},
		"a bad schedule": {v1beta1.ApplicationTrigger{Name: "x", Action: v1beta1.ApplicationTriggerAction{Type: ActionRestartWorkflow},
			Source: v1beta1.ApplicationTriggerSource{Type: engine.SourceTypeCron, Properties: &runtime.RawExtension{Raw: []byte(`{"schedule":"never"}`)}}}, "schedule"},
		"a bad filter": {func() v1beta1.ApplicationTrigger {
			t := watch("x", `{"apiVersion":"v1","kind":"Secret"}`)
			t.Filter = "$("
			return t
		}(), "filter"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ok := watch("ok", `{"apiVersion":"v1","kind":"ConfigMap"}`)
			b := Build(context.Background(), app(ok, c.trigger), DefaultSettings(), noop, nil)
			require.Len(t, b.Triggers, 1, "the good trigger still runs")
			require.Len(t, b.Refused, 1)
			require.Equal(t, "spec.triggers[1]", b.Refused[1].Field[:len("spec.triggers[1]")])
			require.Contains(t, b.Refused[1].Error(), c.want)
		})
	}
}

// A project's own trigger is named at the index it is written at, not after the template's.
func TestARefusedTriggersStatusPointsAtWhatIsWritten(t *testing.T) {
	made := watch("theirs", `{"apiVersion":"v1","kind":"ConfigMap"}`)
	made.FromTemplate = true
	bad := watch("ours", `{"apiVersion":"v1","kind":"ConfigMap"}`)
	bad.Filter = "$("
	a := app(made, bad)
	a.Spec.Template = &v1beta1.ApplicationTemplateRef{Name: "store", Version: "1.0.0"}
	st := Status(a, nil, Build(context.Background(), a, DefaultSettings(), noop, nil))
	require.Contains(t, st[1].Message, "spec.triggers[0]: ")
}

func TestBuildRefusesATwiceUsedName(t *testing.T) {
	b := Build(context.Background(), app(watch("x", `{"apiVersion":"v1","kind":"Secret"}`), watch("x", `{"apiVersion":"v1","kind":"ConfigMap"}`)), DefaultSettings(), noop, nil)
	require.Len(t, b.Triggers, 1)
	require.Contains(t, b.Errors().ToAggregate().Error(), "Duplicate value")
}

func TestASuspendedTriggerIsCheckedButDoesNotRun(t *testing.T) {
	s := watch("paused", `{"apiVersion":"v1","kind":"Secret"}`)
	s.Suspend = true
	a := app(s)
	b := Build(context.Background(), a, DefaultSettings(), noop, nil)
	require.Empty(t, b.Triggers)
	require.Empty(t, b.Refused)
	st := Status(a, nil, b)
	require.Len(t, st, 1)
	require.True(t, st[0].Suspended)
}

func TestStatusInSpecOrder(t *testing.T) {
	a := app(watch("first", `{"apiVersion":"v1","kind":"Secret"}`), watch("bad", `{"apiVersion":"v1","kind":"Pod"}`))
	b := Build(context.Background(), a, DefaultSettings(), noop, nil)
	fired := time.Date(2026, 12, 19, 2, 0, 0, 500, time.UTC)
	st := Status(a, []engine.TriggerStatus{{Name: "first", LastFired: &fired, LastResult: engine.ResultSucceeded}}, b)
	require.Len(t, st, 2)
	require.Equal(t, "first", st[0].Name)
	require.Equal(t, "Succeeded", st[0].LastResult)
	require.True(t, st[0].LastFired.Time.Equal(fired.Truncate(time.Second)))
	require.Equal(t, "bad", st[1].Name)
	require.Contains(t, st[1].Message, "may watch v1/Secret, v1/ConfigMap, config.oam.dev/v1alpha1/Config, core.oam.dev/v1beta1/Application only")
}

func TestStatusCarriesTheHistory(t *testing.T) {
	a := app(watch("first", `{"apiVersion":"v1","kind":"Secret"}`))
	b := Build(context.Background(), a, DefaultSettings(), noop, nil)
	late, early := time.Date(2026, 12, 20, 2, 0, 1, 700, time.UTC), time.Date(2026, 12, 20, 2, 0, 0, 0, time.UTC)
	st := Status(a, []engine.TriggerStatus{{Name: "first", History: []engine.Firing{
		{Time: late, Result: engine.ResultDropped, Error: "cooling down"},
		{Time: early, Result: engine.ResultSucceeded},
	}}}, b)
	require.Len(t, st[0].History, 2)
	require.Equal(t, "Dropped", st[0].History[0].Result)
	require.Equal(t, "cooling down", st[0].History[0].Message)
	require.True(t, st[0].History[0].Time.Time.Equal(late.Truncate(time.Second)))
	require.Equal(t, "Succeeded", st[0].History[1].Result)
}

func TestRestartWorkflowSchedulesARestartAndLeavesMetadata(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	stored := app()
	stored.Annotations = map[string]string{"app.oam.dev/restart-workflow": "1h"}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(&v1beta1.Application{}).WithObjects(stored).Build()

	before := time.Now().Add(-time.Second)
	require.NoError(t, RestartWorkflow{Client: cli}.Run(context.Background(), engine.Event{Owner: Owner(stored)}))
	got := &v1beta1.Application{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(stored), got))
	require.NotNil(t, got.Status.WorkflowRestartScheduledAt)
	require.True(t, got.Status.WorkflowRestartScheduledAt.After(before))
	require.Equal(t, "1h", got.Annotations["app.oam.dev/restart-workflow"], "the user's own restart schedule stays")
}

func TestPauseAndResumeReconciliation(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	stored := app()
	stored.Labels = map[string]string{"team": "shop"}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(stored).Build()
	ctx := context.Background()
	got := &v1beta1.Application{}

	require.NoError(t, Reconciliation{Client: cli, Pause: true}.Run(ctx, engine.Event{Owner: Owner(stored)}))
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(stored), got))
	require.Equal(t, "true", got.Labels["controller.core.oam.dev/pause"])
	require.Equal(t, "shop", got.Labels["team"], "other labels stay")

	require.NoError(t, Reconciliation{Client: cli}.Run(ctx, engine.Event{Owner: Owner(stored)}))
	require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(stored), got))
	require.NotContains(t, got.Labels, "controller.core.oam.dev/pause")
	require.Equal(t, "shop", got.Labels["team"])

	other := Owner(stored)
	other.UID = "another"
	require.Error(t, Reconciliation{Client: cli, Pause: true}.Run(ctx, engine.Event{Owner: other}),
		"an Application made again since the trigger was synced is left alone")
}

func TestBuildReconciliationActions(t *testing.T) {
	pause := watch("freeze", `{"apiVersion":"v1","kind":"ConfigMap","name":"freeze"}`)
	pause.Action = v1beta1.ApplicationTriggerAction{Type: ActionPauseReconciliation}
	resume := watch("thaw", `{"apiVersion":"v1","kind":"ConfigMap","name":"thaw"}`)
	resume.Action = v1beta1.ApplicationTriggerAction{Type: ActionResumeReconciliation}
	b := Build(context.Background(), app(pause, resume), DefaultSettings(), noop, nil)
	require.Empty(t, b.Refused)
}

func pinned(version string, triggers ...v1beta1.ApplicationTrigger) *v1beta1.Application {
	a := app(triggers...)
	a.Annotations = map[string]string{"app.oam.dev/publishVersion": version}
	return a
}

func updateRevision(version string) v1beta1.ApplicationTrigger {
	t := watch("new-revision", `{"apiVersion":"v1","kind":"ConfigMap","name":"release"}`)
	t.Action = v1beta1.ApplicationTriggerAction{Type: ActionUpdateRevision}
	if version != "" {
		t.Action.Properties = &runtime.RawExtension{Raw: []byte(`{"version":"` + version + `"}`)}
	}
	return t
}

func TestBuildUpdateRevisionRules(t *testing.T) {
	b := Build(context.Background(), pinned("41", updateRevision("")), DefaultSettings(), noop, nil)
	require.Empty(t, b.Refused)

	b = Build(context.Background(), pinned("41", updateRevision("$(context.data.data.release)")), DefaultSettings(), noop, nil)
	require.Empty(t, b.Refused)

	b = Build(context.Background(), app(updateRevision("")), DefaultSettings(), noop, nil)
	require.Contains(t, b.Errors().ToAggregate().Error(), "set app.oam.dev/publishVersion first")

	b = Build(context.Background(), pinned("41", updateRevision("$(context.data.")), DefaultSettings(), noop, nil)
	require.Contains(t, b.Errors().ToAggregate().Error(), "spec.triggers[0].action.properties")
}

func runUpdateRevision(t *testing.T, stored *v1beta1.Application, version string, ctx map[string]interface{}) (*v1beta1.Application, error) {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(stored).Build()
	a, err := NewUpdateRevision(cli, cli, version)
	require.NoError(t, err)
	runErr := a.Run(context.Background(), engine.Event{Owner: Owner(stored), Context: ctx})
	got := &v1beta1.Application{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(stored), got))
	return got, runErr
}

func TestUpdateRevisionBumpsAnInteger(t *testing.T) {
	got, err := runUpdateRevision(t, pinned("41"), "", nil)
	require.NoError(t, err)
	require.Equal(t, "42", got.Annotations["app.oam.dev/publishVersion"])
}

func TestUpdateRevisionRefusesToGuessANonInteger(t *testing.T) {
	got, err := runUpdateRevision(t, pinned("v1.4"), "", nil)
	require.ErrorContains(t, err, `"v1.4" is not an integer`)
	require.Equal(t, "v1.4", got.Annotations["app.oam.dev/publishVersion"])
}

func TestUpdateRevisionReadsTheVersionFromTheEvent(t *testing.T) {
	ev := map[string]interface{}{"data": map[string]interface{}{"data": map[string]interface{}{"release": "2026.12.19"}}}
	got, err := runUpdateRevision(t, pinned("2026.12.18"), "$(context.data.data.release)", ev)
	require.NoError(t, err)
	require.Equal(t, "2026.12.19", got.Annotations["app.oam.dev/publishVersion"])

	got, err = runUpdateRevision(t, pinned("2026.12.19"), "$(context.data.data.release)", ev)
	require.NoError(t, err)
	require.Equal(t, "2026.12.19", got.Annotations["app.oam.dev/publishVersion"], "the same version writes nothing")
}

func TestUpdateRevisionTakesALiteralAndAMixedVersion(t *testing.T) {
	ev := map[string]interface{}{"data": map[string]interface{}{"data": map[string]interface{}{"build": "77"}}}
	got, err := runUpdateRevision(t, pinned("1"), "release-$(context.data.data.build)", ev)
	require.NoError(t, err)
	require.Equal(t, "release-77", got.Annotations["app.oam.dev/publishVersion"])
}

func TestUpdateRevisionRefusesAnEmptyVersion(t *testing.T) {
	ev := map[string]interface{}{"data": map[string]interface{}{"data": map[string]interface{}{"release": ""}}}
	got, err := runUpdateRevision(t, pinned("41"), "$(context.data.data.release)", ev)
	require.ErrorContains(t, err, "rendered empty")
	require.Equal(t, "41", got.Annotations["app.oam.dev/publishVersion"])
}

func TestUpdateRevisionRefusesARecreatedApplication(t *testing.T) {
	stored := pinned("41")
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(stored).Build()
	a, err := NewUpdateRevision(cli, cli, "")
	require.NoError(t, err)
	owner := Owner(stored)
	owner.UID = "an-earlier-one"
	require.ErrorContains(t, a.Run(context.Background(), engine.Event{Owner: owner}), "made again")
}

func TestSetSuspendedSetsOneTrigger(t *testing.T) {
	r := require.New(t)
	app := &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Name: "checkout", Namespace: "prod"},
		Spec:       v1beta1.ApplicationSpec{Triggers: []v1beta1.ApplicationTrigger{{Name: "nightly"}, {Name: "on-db-rotate"}}},
	}
	scheme := runtime.NewScheme()
	r.NoError(v1beta1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(app).Build()
	key := k8stypes.NamespacedName{Namespace: "prod", Name: "checkout"}

	changed, err := SetSuspended(context.Background(), c, key, "nightly", true)
	r.NoError(err)
	r.True(changed)
	got := &v1beta1.Application{}
	r.NoError(c.Get(context.Background(), key, got))
	r.True(got.Spec.Triggers[0].Suspend)
	r.False(got.Spec.Triggers[1].Suspend)

	changed, err = SetSuspended(context.Background(), c, key, "nightly", true)
	r.NoError(err)
	r.False(changed, "already suspended")

	_, err = SetSuspended(context.Background(), c, key, "missing", true)
	r.ErrorContains(err, `no trigger "missing"`)

	got.Spec.Template = &v1beta1.ApplicationTemplateRef{Name: "web", Version: "1.0.0"}
	got.Status.Triggers = []common.ApplicationTriggerStatus{{Name: "theirs"}}
	r.NoError(c.Update(context.Background(), got))
	_, err = SetSuspended(context.Background(), c, key, "theirs", true)
	r.ErrorContains(err, "is made by its template, web")
}

func TestSetPausedSaysWhetherItChanged(t *testing.T) {
	r := require.New(t)
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "checkout", Namespace: "prod"}}
	scheme := runtime.NewScheme()
	r.NoError(v1beta1.AddToScheme(scheme))
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(app).Build()
	key := k8stypes.NamespacedName{Namespace: "prod", Name: "checkout"}
	changed, err := SetPaused(context.Background(), c, key, "", true)
	r.NoError(err)
	r.True(changed)
	changed, err = SetPaused(context.Background(), c, key, "", true)
	r.NoError(err)
	r.False(changed)
	changed, err = SetPaused(context.Background(), c, key, "", false)
	r.NoError(err)
	r.True(changed)
}

func TestBuildHandsTheEngineWhatStatusRecorded(t *testing.T) {
	a := app(watch("on-secret", `{"apiVersion":"v1","kind":"Secret","name":"db"}`), watch("fresh", `{"apiVersion":"v1","kind":"ConfigMap"}`))
	fired := metav1.NewTime(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
	next := metav1.NewTime(fired.Add(time.Hour))
	a.Status.Triggers = []common.ApplicationTriggerStatus{{
		Name: "on-secret", LastFired: &fired, LastResult: "Failed", Message: "workflow is terminated", NextFire: &next,
		Observed: found(`{"tag":"1.4.0"}`),
		History:  []common.ApplicationTriggerFiring{{Time: fired, Result: "Failed", Message: "workflow is terminated"}},
	}}
	b := Build(context.Background(), a, DefaultSettings(), noop, nil)
	require.Len(t, b.Triggers, 2)
	r := b.Triggers[0].Recorded
	require.NotNil(t, r)
	require.Equal(t, fired.Time, *r.LastFired)
	require.Equal(t, engine.ResultFailed, r.LastResult)
	require.Equal(t, "workflow is terminated", r.LastError)
	require.Equal(t, map[string]interface{}{"tag": "1.4.0"}, r.Observed)
	require.Equal(t, []engine.Firing{{Time: fired.Time, Result: engine.ResultFailed, Error: "workflow is terminated"}}, r.History)
	require.Nil(t, b.Triggers[1].Recorded, "a trigger status has not reported has no record")
}

func TestARecordedMessageIsAnErrorOnlyAfterAFailure(t *testing.T) {
	a := app(watch("on-secret", `{"apiVersion":"v1","kind":"Secret","name":"db"}`))
	fired := metav1.NewTime(time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC))
	a.Status.Triggers = []common.ApplicationTriggerStatus{{Name: "on-secret", LastFired: &fired, LastResult: "Succeeded", Message: "waiting for kind Widget"}}
	require.Empty(t, Build(context.Background(), a, DefaultSettings(), noop, nil).Triggers[0].Recorded.LastError)
}
