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

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	ctrlrec "github.com/kubevela/pkg/controller/reconciler"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

var triggerNow = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func props(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

func triggersFixture(ns, name string, paused bool) *v1beta1.Application {
	fired := metav1.NewTime(triggerNow.Add(-3 * time.Minute))
	next := metav1.NewTime(triggerNow.Add(2 * time.Hour))
	app := &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
		Spec: v1beta1.ApplicationSpec{
			Components: []common.ApplicationComponent{{Name: "web", Type: "webservice"}},
			Triggers: []v1beta1.ApplicationTrigger{
				{Name: "on-db-rotate",
					Source: v1beta1.ApplicationTriggerSource{Type: "resource-watcher", Properties: props(`{"kind":"Secret","name":"db-creds","events":["update"]}`)},
					Action: v1beta1.ApplicationTriggerAction{Type: "restart-workflow"}},
				{Name: "nightly",
					Source: v1beta1.ApplicationTriggerSource{Type: "cronjob", Properties: props(`{"schedule":"0 2 * * *","timeZone":"Europe/Dublin"}`)},
					Action: v1beta1.ApplicationTriggerAction{Type: "restart-step", Properties: &runtime.RawExtension{Raw: []byte(`{"step":"apply"}`)}}},
				{Name: "weekend-freeze", Suspend: true,
					Source: v1beta1.ApplicationTriggerSource{Type: "cronjob", Properties: props(`{"schedule":"0 18 * * 5"}`)},
					Action: v1beta1.ApplicationTriggerAction{Type: "pause-reconciliation"}},
				{Name: "new-image",
					Source: v1beta1.ApplicationTriggerSource{Type: "oci", Properties: props(`{"registry":"ghcr","repository":"shop/web","version":">=1.0.0"}`)},
					Action: v1beta1.ApplicationTriggerAction{Type: "update-revision", Properties: &runtime.RawExtension{Raw: []byte(`{"version":"$(context.data.tag)"}`)}}},
			},
		},
		Status: common.AppStatus{Triggers: []common.ApplicationTriggerStatus{
			{Name: "on-db-rotate", LastFired: &fired, LastResult: "Succeeded", History: []common.ApplicationTriggerFiring{
				{Time: fired, Result: "Succeeded"},
				{Time: metav1.NewTime(fired.Add(-time.Hour)), Result: "Failed", Message: "workflow is terminated"},
			}},
			{Name: "nightly", NextFire: &next},
			{Name: "weekend-freeze", Suspended: true},
			{Name: "new-image", LastFired: &fired, LastResult: "Failed", Message: "registry ghcr is not granted to namespace prod",
				Observed: &runtime.RawExtension{Raw: []byte(`{"tag":"1.4.0","digest":"sha256:abc","sizes":[1,2]}`)}},
		}},
	}
	if paused {
		app.Labels = map[string]string{ctrlrec.LabelPause: ctrlrec.ValueTrue}
	}
	return app
}

func TestTriggerViewsSayWhenWhatAndHow(t *testing.T) {
	r := require.New(t)
	views := triggerViews(triggersFixture("prod", "checkout", false))
	r.Len(views, 4)
	got := map[string][3]string{}
	for _, v := range views {
		got[v.Name] = [3]string{v.When, v.Does, v.State}
	}
	r.Equal([3]string{"Secret db-creds (update)", "restart-workflow", "Fired"}, got["on-db-rotate"])
	r.Equal([3]string{"0 2 * * * Europe/Dublin", "restart-step apply", "Watching"}, got["nightly"])
	r.Equal([3]string{"0 18 * * 5", "pause-reconciliation", "Suspended"}, got["weekend-freeze"])
	r.Equal([3]string{"ghcr/shop/web >=1.0.0", "update-revision to $(context.data.tag)", "Failed"}, got["new-image"])
}

func TestTriggersATemplateMakesAreShownFromStatus(t *testing.T) {
	app := &v1beta1.Application{Spec: v1beta1.ApplicationSpec{
		Template: &v1beta1.ApplicationTemplateRef{Name: "redis", Version: "1.2.0"},
		Triggers: []v1beta1.ApplicationTrigger{{Name: "ours"}}}}
	app.Status.Triggers = []common.ApplicationTriggerStatus{{Name: "nightly", LastResult: "Succeeded"}, {Name: "ours"}}
	views := triggerViews(app)
	require.Len(t, views, 2)
	require.Equal(t, []string{"nightly", "template", "redis 1.2.0", "Fired"}, []string{views[0].Name, views[0].Source, views[0].When, views[0].State})
	require.Equal(t, "ours", views[1].Name)
	app.Spec.Template = nil
	require.Len(t, triggerViews(app), 1, "what is left in status of a trigger that is gone")
}

func TestTriggerNotYetReportedIsPending(t *testing.T) {
	r := require.New(t)
	app := triggersFixture("prod", "checkout", false)
	app.Status.Triggers = nil
	for _, v := range triggerViews(app) {
		if v.Name == "weekend-freeze" {
			r.Equal("Suspended", v.State, "suspended in spec reads as suspended before status says so")
			continue
		}
		r.Equal("Pending", v.State)
	}
}

func TestStatusOverviewListsTriggersAndWhyOneFailed(t *testing.T) {
	r := require.New(t)
	var out bytes.Buffer
	printTriggersOverview(cmdutil.IOStreams{Out: &out, ErrOut: &out}, triggersFixture("prod", "checkout", false), triggerNow)
	s := out.String()
	r.Contains(s, "Triggers:")
	r.Contains(s, "resource-watcher: Secret db-creds (update)")
	r.Contains(s, "3m ago")
	r.Contains(s, "in 120m")
	r.Contains(s, "new-image: registry ghcr is not granted to namespace prod")
}

func TestStatusOverviewSaysNothingWithoutTriggers(t *testing.T) {
	r := require.New(t)
	var out bytes.Buffer
	app := triggersFixture("prod", "checkout", false)
	app.Spec.Triggers = nil
	printTriggersOverview(cmdutil.IOStreams{Out: &out, ErrOut: &out}, app, triggerNow)
	r.Empty(out.String())
}

func TestStatusSaysReconciliationIsPaused(t *testing.T) {
	r := require.New(t)
	var out bytes.Buffer
	printReconciliation(cmdutil.IOStreams{Out: &out, ErrOut: &out}, triggersFixture("prod", "checkout", false))
	r.Empty(out.String())
	printReconciliation(cmdutil.IOStreams{Out: &out, ErrOut: &out}, triggersFixture("prod", "checkout", true))
	r.Contains(out.String(), "Reconciliation is paused")
	r.Contains(out.String(), "vela app resume checkout -n prod")
}

func TestStatusTriggersShowsHistoryAndWhatWasFound(t *testing.T) {
	r := require.New(t)
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(triggersFixture("prod", "checkout", true)).Build()
	var out bytes.Buffer
	r.NoError(printAppTriggers(cli, "prod", "checkout", "", &out, triggerNow))
	s := out.String()
	r.Contains(s, "Reconciliation is paused")
	r.Contains(s, "Last firings:")
	r.Contains(s, "workflow is terminated")
	r.Contains(s, "Last found: digest=sha256:abc sizes=[1,2] tag=1.4.0")
}

func TestStatusTriggersAsJSON(t *testing.T) {
	r := require.New(t)
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(triggersFixture("prod", "checkout", true)).Build()
	var out bytes.Buffer
	r.NoError(printAppTriggers(cli, "prod", "checkout", "json", &out, triggerNow))
	var got triggersOutput
	r.NoError(json.Unmarshal(out.Bytes(), &got))
	r.True(got.Paused)
	r.Len(got.Triggers, 4)
	r.Equal("on-db-rotate", got.Triggers[0].Name)
	r.Len(got.Triggers[0].Status.History, 2)
}

func TestTriggerListAcrossNamespaces(t *testing.T) {
	r := require.New(t)
	plain := triggersFixture("dev", "cart", false)
	plain.Spec.Triggers = nil
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(
		triggersFixture("prod", "checkout", false), triggersFixture("dev", "checkout", false), plain).Build()

	var out bytes.Buffer
	r.NoError(listTriggers(context.Background(), cli, "", "", "json", &out, triggerNow))
	var all triggerListOutput
	r.NoError(json.Unmarshal(out.Bytes(), &all))
	r.Len(all.Triggers, 8)
	r.Equal("dev", all.Triggers[0].Namespace, "sorted by namespace")

	out.Reset()
	r.NoError(listTriggers(context.Background(), cli, "prod", "", "", &out, triggerNow))
	r.Contains(out.String(), "on-db-rotate")
	r.NotContains(out.String(), "dev ")

	out.Reset()
	r.NoError(listTriggers(context.Background(), cli, "dev", "cart", "", &out, triggerNow))
	r.Contains(out.String(), "No triggers found.")
}
