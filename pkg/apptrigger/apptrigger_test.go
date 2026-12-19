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
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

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

func noop(string) engine.Action { return engine.ActionFunc(nil) }

func TestBuildPinsAWatchToTheApplication(t *testing.T) {
	b := Build(app(watch("on-secret", `{"apiVersion":"v1","kind":"Secret","name":"db"}`)), DefaultSettings(), noop)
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
		"a kind not allowed": {watch("x", `{"apiVersion":"apps/v1","kind":"Deployment"}`), "may watch v1/Secret, v1/ConfigMap only"},
		"another namespace":  {watch("x", `{"apiVersion":"v1","kind":"Secret","namespace":"kube-system"}`), "own namespace only"},
		"another cluster":    {watch("x", `{"apiVersion":"v1","kind":"Secret","clusters":["prod"]}`), "the hub only"},
		"an unknown source":  {v1beta1.ApplicationTrigger{Name: "x", Source: v1beta1.ApplicationTriggerSource{Type: "webhook-trigger"}, Action: v1beta1.ApplicationTriggerAction{Type: ActionRestartWorkflow}}, "no source type"},
		"an unknown action": {func() v1beta1.ApplicationTrigger {
			t := watch("x", `{"apiVersion":"v1","kind":"Secret"}`)
			t.Action.Type = "patch-resource"
			return t
		}(), "restart-workflow"},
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
			b := Build(app(ok, c.trigger), DefaultSettings(), noop)
			require.Len(t, b.Triggers, 1, "the good trigger still runs")
			require.Len(t, b.Refused, 1)
			require.Equal(t, "spec.triggers[1]", b.Refused[1].Field[:len("spec.triggers[1]")])
			require.Contains(t, b.Refused[1].Error(), c.want)
		})
	}
}

func TestBuildRefusesATwiceUsedName(t *testing.T) {
	b := Build(app(watch("x", `{"apiVersion":"v1","kind":"Secret"}`), watch("x", `{"apiVersion":"v1","kind":"ConfigMap"}`)), DefaultSettings(), noop)
	require.Len(t, b.Triggers, 1)
	require.Contains(t, b.Errors().ToAggregate().Error(), "Duplicate value")
}

func TestASuspendedTriggerIsCheckedButDoesNotRun(t *testing.T) {
	s := watch("paused", `{"apiVersion":"v1","kind":"Secret"}`)
	s.Suspend = true
	a := app(s)
	b := Build(a, DefaultSettings(), noop)
	require.Empty(t, b.Triggers)
	require.Empty(t, b.Refused)
	st := Status(a, nil, b.Refused)
	require.Len(t, st, 1)
	require.True(t, st[0].Suspended)
}

func TestStatusInSpecOrder(t *testing.T) {
	a := app(watch("first", `{"apiVersion":"v1","kind":"Secret"}`), watch("bad", `{"apiVersion":"v1","kind":"Pod"}`))
	b := Build(a, DefaultSettings(), noop)
	fired := time.Date(2026, 12, 19, 2, 0, 0, 500, time.UTC)
	st := Status(a, []engine.TriggerStatus{{Name: "first", LastFired: &fired, LastResult: engine.ResultSucceeded}}, b.Refused)
	require.Len(t, st, 2)
	require.Equal(t, "first", st[0].Name)
	require.Equal(t, "Succeeded", st[0].LastResult)
	require.True(t, st[0].LastFired.Time.Equal(fired.Truncate(time.Second)))
	require.Equal(t, "bad", st[1].Name)
	require.Contains(t, st[1].Message, "may watch v1/Secret, v1/ConfigMap only")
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
