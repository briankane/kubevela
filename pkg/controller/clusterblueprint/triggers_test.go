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

package clusterblueprint

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/dynamic"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
)

func nightly(change func(t *v1beta1.ClusterPlaneTrigger)) v1beta1.ClusterPlaneTrigger {
	t := v1beta1.ClusterPlaneTrigger{Name: "nightly", Source: v1beta1.ClusterPlaneTriggerSource{Type: v1beta1.PlaneTriggerSchedule, Properties: raw(`{"schedule":"$(parameter.at)","timeZone":"Europe/Dublin"}`)},
		Operation: v1beta1.ClusterPlaneTriggerOperation{Template: "backup", ServiceAccountName: "ops", Parameters: raw(`{"bucket":"b-$(context.cluster.labels.region)"}`)}}
	if change != nil {
		change(&t)
	}
	return t
}

func TestTriggersProblem(t *testing.T) {
	watch := func(props string) func(*v1beta1.ClusterPlaneTrigger) {
		return func(t *v1beta1.ClusterPlaneTrigger) {
			t.Source = v1beta1.ClusterPlaneTriggerSource{Type: v1beta1.PlaneTriggerResource, Properties: raw(props)}
		}
	}
	for name, c := range map[string]struct {
		change func(*v1beta1.ClusterPlaneTrigger)
		want   string
	}{
		"a schedule from a parameter": {},
		"a watch":                     {change: watch(`{"apiVersion":"v1","kind":"ConfigMap","name":"$(parameter.at)"}`)},
		"a bad schedule":              {change: func(t *v1beta1.ClusterPlaneTrigger) { t.Source.Properties = raw(`{"schedule":"nightly"}`) }, want: "schedule"},
		"a bad filter":                {change: func(t *v1beta1.ClusterPlaneTrigger) { t.Filter = "context.(" }, want: "filter"},
		"a source":                    {change: func(t *v1beta1.ClusterPlaneTrigger) { t.Operation.Parameters = raw(`{"key":"$(source.db.password)"}`) }, want: "$(source.db.password) can't be read in a trigger"},
		"a Secret":                    {change: watch(`{"apiVersion":"v1","kind":"Secret"}`), want: "a Secret can't be watched"},
		"a kind read":                 {change: watch(`{"apiVersion":"v1","kind":"$(parameter.at)"}`), want: "write them out"},
		"elsewhere":                   {change: watch(`{"apiVersion":"v1","kind":"ConfigMap","namespace":"default"}`), want: "leave namespace and clusters out"},
		"another cluster":             {change: watch(`{"apiVersion":"v1","kind":"ConfigMap","clusters":["x"]}`), want: "leave namespace and clusters out"},
	} {
		t.Run(name, func(t *testing.T) {
			err := triggersProblem(v1beta1.ClusterPlaneSpec{Triggers: []v1beta1.ClusterPlaneTrigger{nightly(c.change)}})
			if c.want == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, c.want)
		})
	}
	require.ErrorContains(t, triggersProblem(v1beta1.ClusterPlaneSpec{Triggers: []v1beta1.ClusterPlaneTrigger{nightly(nil), nightly(nil)}}), "declared twice")
}

// triggered has e run triggers, and collects who created Operations, or refuses them.
type triggered struct {
	*env
	t      *Triggers
	by     []string
	refuse error
}

func (e *env) triggered(off string) *triggered {
	e.Helper()
	out := &triggered{env: e}
	cli := interceptor.NewClient(admin, interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
		if out.refuse != nil {
			return out.refuse
		}
		who, _ := auth.NamedUserFrom(ctx)
		out.by = append(out.by, who.GetName())
		return c.Create(ctx, o, opts...)
	}})
	dyn, err := dynamic.NewForConfig(restConfig)
	require.NoError(e, err)
	out.t, err = newTriggers(cli, admin, dyn, admin.RESTMapper(), off)
	require.NoError(e, err)
	e.r.Triggers = out.t
	return out
}

func (e *triggered) status() []v1beta1.SpokeClusterTrigger {
	e.Helper()
	e.t.flush(context.Background())
	return e.spoke().Status.Triggers
}

// fires has the schedule fire at a time.
func (e *triggered) fires(at string) error {
	e.Helper()
	when, err := time.Parse(time.RFC3339, at)
	require.NoError(e, err)
	return e.on(engineOwner(false, types.NamespacedName{Namespace: e.ns, Name: e.ns}), engine.CronEvent{TimeFired: metav1.NewTime(when)})
}

func (e *triggered) on(o engine.Owner, data any) error {
	e.Helper()
	sc, err := e.t.owner(context.Background(), o)
	require.NoError(e, err)
	var shared *v1beta1.SharedInfrastructure
	if o.Kind == v1beta1.SharedInfrastructureKind {
		shared = e.si(o.Name)
	}
	run, _, err := e.t.workOut(context.Background(), o, sc, shared)
	require.NoError(e, err)
	require.Len(e, run, 1)
	return run[0].Action.Run(context.Background(), engine.Event{Owner: o, Trigger: run[0].Name, Context: map[string]any{"data": data}})
}

func (e *triggered) operations() []v2alpha1.Operation {
	e.Helper()
	var list v2alpha1.OperationList
	require.NoError(e, e.List(context.Background(), &list, client.InNamespace(e.ns)))
	return list.Items
}

func (e *triggered) finish(name string) {
	e.Helper()
	op := &v2alpha1.Operation{}
	require.NoError(e, e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: name}, op))
	op.Status.Phase = v2alpha1.OperationPhaseSucceeded
	require.NoError(e, e.Status().Update(context.Background(), op))
}

func (e *triggered) database(version string, change func(t *v1beta1.ClusterPlaneTrigger)) *v1beta1.ClusterPlane {
	p := e.plane("db", version, `at: *"0 2 * * *" | string`, cm("web", `{}`))
	p.Spec.Triggers = []v1beta1.ClusterPlaneTrigger{nightly(change)}
	return p
}

// A cluster has the triggers of the planes it was sent, and each firing starts one Operation on it.
func TestTriggerStartsAnOperation(t *testing.T) {
	e := start(t).triggered("")
	plane := e.database("1.0.0", nil)
	e.create(plane, e.blueprint("1.0.0", in("db", "")))
	e.follow("std-v1.0.0")
	e.pass()
	st := e.status()
	require.Len(t, st, 1)
	require.Equal(t, "db/nightly", st[0].Plane+"/"+st[0].Name)
	require.Empty(t, st[0].Message)
	require.Equal(t, "0 2 * * * Europe/Dublin backup", st[0].Schedule+" "+st[0].TimeZone+" "+st[0].Template)

	require.NoError(t, e.fires("2026-12-25T02:00:00Z"))
	ops := e.operations()
	require.Len(t, ops, 1)
	require.Equal(t, []string{e.ns}, ops[0].Spec.Clusters)
	require.Equal(t, "backup", ops[0].Spec.Template)
	require.JSONEq(t, `{"bucket":"b-eu"}`, string(ops[0].Spec.Parameters.Raw))
	require.Equal(t, map[string]string{LabelTriggerCluster: e.ns, LabelPlane: "db", LabelTrigger: "nightly"}, ops[0].Labels)
	require.Equal(t, []string{"system:serviceaccount:" + e.ns + ":ops"}, e.by)
	st = e.status()
	require.Len(t, st[0].History, 1)
	require.Equal(t, v1beta1.SpokeTriggerStarted, st[0].History[0].Result)
	require.Equal(t, ops[0].Name, st[0].History[0].Operation)

	// Another KubeVela that saw the same minute.
	require.NoError(t, e.fires("2026-12-25T02:00:03Z"))
	require.Len(t, e.operations(), 1)
	// The next night, with the last one still running.
	require.ErrorContains(t, e.fires("2026-12-26T02:00:00Z"), "has not finished")
	require.Equal(t, v1beta1.SpokeTriggerSkipped, e.status()[0].History[0].Result)
	e.finish(ops[0].Name)
	require.NoError(t, e.fires("2026-12-27T02:00:00Z"))
	require.Len(t, e.operations(), 2)

	// What the ServiceAccount may not do is said.
	for _, op := range e.operations() {
		e.finish(op.Name)
	}
	e.refuse = errors.New("ops may not invoke backup")
	require.Error(t, e.fires("2026-12-28T02:00:00Z"))
	last := e.status()[0].History
	require.Len(t, last, 5)
	require.Equal(t, "Failed ops may not invoke backup", string(last[0].Result)+" "+last[0].Message)
	e.refuse = nil
	e.connected(v1beta1.ConnectionStateDisconnected)
	require.ErrorContains(t, e.fires("2026-12-29T02:00:00Z"), "not connected")
	require.Len(t, e.status()[0].History, 5)
	e.connected(v1beta1.ConnectionStateConnected)

	// KubeVela starts again, and knows what fired.
	again := e.env.triggered("")
	again.once()
	require.Equal(t, last[0].Time.Unix(), again.status()[0].History[1].Time.Unix())

	// The next version has no trigger, and a cluster loses it when it gets that.
	e.republish(plane, "plane.oam.dev/publishVersion", "2.0.0", func() { plane.Spec.Triggers = nil })
	bp := e.blueprint("2.0.0", in("db", "2.0.0"))
	bp.Name = "std"
	have := &v1beta1.ClusterBlueprint{}
	require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(bp), have))
	e.published()
	e.republish(have, "blueprint.oam.dev/publishVersion", "2.0.0", func() { have.Spec = bp.Spec })
	e.pass()
	require.Len(t, again.status(), 1)
	e.follow("std-v2.0.0")
	e.pass()
	require.Empty(t, again.status())
}

func TestTriggerThatCannotRun(t *testing.T) {
	e := start(t).triggered("")
	e.create(e.database("1.0.0", func(t *v1beta1.ClusterPlaneTrigger) {
		t.Operation.Parameters = raw(`{"tier":"$(context.cluster.labels.tier)"}`)
	}), e.blueprint("1.0.0", in("db", "")))
	e.follow("std-v1.0.0")
	e.pass()
	require.Equal(t, "db=Healthy@v1.0.0", e.phases())
	require.Contains(t, e.status()[0].Message, "tier")
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Labels["tier"] = "gold" })
	e.pass()
	require.Empty(t, e.status()[0].Message)

	off := e.env.triggered("Operations are not enabled in KubeVela")
	off.once()
	require.Equal(t, "Operations are not enabled in KubeVela", off.status()[0].Message)
}

// Shared infrastructure has its triggers run on the hub.
func TestTriggerOfSharedInfrastructure(t *testing.T) {
	e := start(t).onHub().triggered("")
	e.hub.Triggers = e.t
	e.create(e.shared("vpc-eu", func(si *v1beta1.SharedInfrastructure) {
		si.Spec.Plane.Triggers = []v1beta1.ClusterPlaneTrigger{nightly(func(t *v1beta1.ClusterPlaneTrigger) {
			t.Source.Properties, t.Operation.Parameters = raw(`{"schedule":"0 2 * * *"}`), raw(`{"range":"10.0.0.0/16","of":"$(context.infrastructure.name)"}`)
		})}
	}))
	e.settle("vpc-eu")
	o := engineOwner(true, types.NamespacedName{Namespace: e.ns, Name: "vpc-eu"})
	require.NoError(t, e.on(o, engine.CronEvent{TimeFired: metav1.Now()}))
	ops := e.operations()
	require.Len(t, ops, 1)
	require.Equal(t, []string{"local"}, ops[0].Spec.Clusters)
	require.JSONEq(t, `{"range":"10.0.0.0/16","of":"vpc-eu"}`, string(ops[0].Spec.Parameters.Raw))
	require.Equal(t, "vpc-eu", ops[0].Labels[LabelTriggerInfrastructure])
	e.t.flush(context.Background())
	require.Len(t, e.si("vpc-eu").Status.Triggers[0].History, 1)
	// Its reconcile leaves them there.
	e.settle("vpc-eu")
	require.Len(t, e.si("vpc-eu").Status.Triggers[0].History, 1)

	require.NoError(t, e.Delete(context.Background(), e.si("vpc-eu")))
	e.settle("vpc-eu")
	require.Empty(t, e.t.known[o])
}

// againstACluster is the template backup, whose Operations have a cluster for their target.
func againstACluster(ns string) *v2alpha1.OperationTemplate {
	tmpl := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "backup"}}
	tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeCluster
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "wait", Type: "suspend"}}}
	return tmpl
}

func TestTriggerOfATemplateAgainstACluster(t *testing.T) {
	e := start(t).triggered("")
	e.create(againstACluster(e.ns), e.database("1.0.0", nil), e.blueprint("1.0.0", in("db", "")))
	e.follow("std-v1.0.0")
	e.pass()
	e.status()
	require.NoError(t, e.fires("2026-12-25T02:00:00Z"))
	ops := e.operations()
	require.Len(t, ops, 1)
	require.Equal(t, &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: e.ns}, ops[0].Spec.Target)
}

// What shared infrastructure runs is on the hub, where there is no cluster to be against.
func TestTriggerOfSharedInfrastructureAgainstACluster(t *testing.T) {
	hub := start(t).onHub().triggered("")
	hub.hub.Triggers = hub.t
	hub.create(againstACluster(hub.ns), hub.shared("vpc-eu", func(si *v1beta1.SharedInfrastructure) {
		si.Spec.Plane.Triggers = []v1beta1.ClusterPlaneTrigger{nightly(func(t *v1beta1.ClusterPlaneTrigger) {
			t.Source.Properties, t.Operation.Parameters = raw(`{"schedule":"0 2 * * *"}`), nil
		})}
	}))
	hub.settle("vpc-eu")
	o := engineOwner(true, types.NamespacedName{Namespace: hub.ns, Name: "vpc-eu"})
	require.ErrorContains(t, hub.on(o, engine.CronEvent{TimeFired: metav1.Now()}), "OperationTemplate backup runs against a cluster, and this is run in the hub")
	require.Empty(t, hub.operations())
}

// A changed object fires a trigger through the engine, once it has been left alone.
func TestTriggerWatches(t *testing.T) {
	e := start(t).triggered("")
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	go func() { _ = e.t.engine.Start(ctx) }()
	e.create(e.database("1.0.0", func(t *v1beta1.ClusterPlaneTrigger) {
		t.Source = v1beta1.ClusterPlaneTriggerSource{Type: v1beta1.PlaneTriggerResource, Properties: raw(`{"apiVersion":"v1","kind":"ConfigMap","name":"backup-now","events":["update"]}`)}
		t.Filter = `context.data.data.go == "yes"`
	}), e.blueprint("1.0.0", in("db", "")), &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "backup-now"}, Data: map[string]string{"go": "no"}})
	e.follow("std-v1.0.0")
	e.pass()
	time.Sleep(2 * time.Second)
	e.fact("backup-now", map[string]string{"go": "yes"})
	require.Eventually(t, func() bool { return len(e.operations()) == 1 }, 25*time.Second, 200*time.Millisecond, "%+v", e.t.engine.Status(engineOwner(false, types.NamespacedName{Namespace: e.ns, Name: e.ns})))
	require.Eventually(t, func() bool {
		s := e.status()
		return len(s) == 1 && len(s[0].History) == 1 && s[0].Watches == "ConfigMap backup-now"
	}, 5*time.Second, 200*time.Millisecond)
}

func TestBadTriggerIsNotPublished(t *testing.T) {
	e := start(t)
	bad := e.plane("db", "1.0.0", "", cm("web", `{}`))
	bad.Spec.Triggers = []v1beta1.ClusterPlaneTrigger{nightly(func(t *v1beta1.ClusterPlaneTrigger) { t.Source.Properties = raw(`{"schedule":"nightly"}`) })}
	e.create(bad)
	e.published()
	require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(bad), bad))
	require.Empty(t, bad.Status.LatestRevision)
}

func TestOperationName(t *testing.T) {
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Name: strings.Repeat("a.b", 25), UID: "u"}}
	ev := engine.Event{Context: map[string]any{"data": engine.CronEvent{TimeFired: metav1.Now()}}}
	name := operationName(sc, "db", "nightly", ev)
	require.LessOrEqual(t, len(name), 63)
	require.NotContains(t, name, ".")
	require.NotEqual(t, name, operationName(sc, "db", "weekly", ev))
}
