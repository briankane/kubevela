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
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/event"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// sayStep records what a step reads of the component, by itself and through an expression.
const sayStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "\(context.stepName)", namespace: context.namespace}
	data: {
		live: context.output.metadata.name
		type: context.componentType
		revision: context.appRevision
		move: "\(context.migration.from) to \(context.migration.to)"
		of: context.components[0].type
		read: parameter.read
	}
}}
parameter: read: string
`

type move struct {
	*hub
	op *v2alpha1.Operation
}

func bucket(name, object string) *v1beta1.ComponentDefinition {
	def := &v1beta1.ComponentDefinition{TypeMeta: metav1.TypeMeta{APIVersion: "core.oam.dev/v1beta1", Kind: "ComponentDefinition"}, ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
	def.Spec.Workload = common.WorkloadTypeDescriptor{Definition: common.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}}
	def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: fmt.Sprintf(`output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: %q}
outputs: extra: {apiVersion: "v1", kind: "ConfigMap", metadata: name: %q}
parameter: {}`, object, object+"-extra")}}
	return def
}

// newMove has component media of Application store change from s3 to gcs. Only what s3 made is there.
func newMove(t *testing.T) *move {
	t.Helper()
	say := func(name string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "say",
			Properties: &runtime.RawExtension{Raw: []byte(`{"read":"$(context.output.metadata.name) $(context.migration.to)"}`)}}}
	}
	tmpl := hubTemplate()
	tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeComponent
	tmpl.Spec.Attach.Hook = &v2alpha1.OperationHook{Migrate: &v2alpha1.OperationMigration{From: "s3", To: "gcs", Leftovers: v2alpha1.OperationLeftoversKeep}}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{say("before"),
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "migrate", Type: opoperation.MigrateStepType}}, say("after")}

	objs := append([]client.Object{tmpl, bucket("s3", "on-s3"), bucket("gcs", "on-gcs")}, installed("vela-system", "say", sayStep)...)
	objs = append(objs, shippedStep(t, opoperation.MigrateStepType)...)
	for i, typ := range []string{"s3", "gcs"} {
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "store"}}
		app.Spec.Components = []common.ApplicationComponent{{Name: "media", Type: typ}}
		rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: fmt.Sprintf("store-v%d", i+1), Labels: map[string]string{"app.oam.dev/name": "store"}}}
		rev.Spec.Application = *app.DeepCopy()
		rev.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{typ: bucket(typ, "on-"+typ)}
		objs = append(objs, rev)
		if typ == "gcs" {
			app.Generation = 2
			app.Status.LatestRevision = &common.Revision{Name: rev.Name, Revision: 2}
			objs = append(objs, app)
		}
	}
	m := &move{hub: newHub(t, objs...)}
	m.prepare(t)
	m.has(t, "on-s3")
	m.op = &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "store-media", UID: "u"}, Spec: v2alpha1.OperationSpec{
		Template: "run", Invoker: &v2alpha1.OperationInvoker{User: "KubeVela"}, Clusters: []string{localCluster},
		Target:    &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "store", Name: "media"},
		Migration: &v2alpha1.OperationMove{From: "s3", To: "gcs", Revision: "store-v1"}}}
	require.NoError(t, m.Client.Create(context.Background(), m.op))
	return m
}

// has makes the objects called names, each recorded as media's by the rollout of store that applied it: what s3 made by the
// first, what gcs made by the second, which is the one going on.
func (m *move) has(t *testing.T, names ...string) {
	t.Helper()
	ctx := context.Background()
	for _, name := range names {
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "store", Generation: 1}}
		if name == "on-gcs" {
			app.Generation = 2
		}
		tracked := appkeeper.NewAppResourceTracker(app)
		rt, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeVersioned)
		require.NoError(t, err)
		rt.SetLabels(tracked.TrackerLabels())
		for _, made := range []string{name, name + "-extra"} {
			live := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: made}}
			require.NoError(t, client.IgnoreAlreadyExists(m.Client.Create(ctx, live)))
			mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: "media"}}
			mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "v1", "ConfigMap", "team", made, localCluster
			rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
		}
		require.NoError(t, client.IgnoreAlreadyExists(m.Client.Create(ctx, rt)))
	}
}

// said is what the step called name recorded, or nil.
func (m *move) said(t *testing.T, name string) map[string]string {
	t.Helper()
	cm := &corev1.ConfigMap{}
	require.NoError(t, client.IgnoreNotFound(m.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: name}, cm)))
	return cm.Data
}

// tells has the rollout say how media stands for the running step.
func (m *move) tells(t *testing.T, healthy bool, message string) {
	t.Helper()
	m.op.Status.Migration = &v2alpha1.OperationMigrationStatus{StepSession: opoperation.Migrating(m.op), Healthy: healthy, Message: message}
	require.NoError(t, m.Client.Status().Update(context.Background(), m.op))
}

func (m *move) step(name string) string {
	return stepOn(m.op, name)
}

var (
	onS3  = map[string]string{"live": "on-s3", "type": "s3", "of": "s3", "revision": "store-v1", "move": "s3 to gcs", "read": "on-s3 gcs"}
	onGCS = map[string]string{"live": "on-gcs", "type": "gcs", "of": "gcs", "revision": "store-v2", "move": "s3 to gcs", "read": "on-gcs gcs"}
)

func TestAMigrationReadsTheOldTypeAndThenTheNew(t *testing.T) {
	m := newMove(t)
	m.look(t, m.op, 3)
	require.Equal(t, v2alpha1.OperationPhaseRunning, m.op.Status.Phase, m.op.Status.Message)
	require.Equal(t, onS3, m.said(t, "before"))
	require.NotEmpty(t, opoperation.Migrating(m.op), "which is how the rollout knows to apply it")
	require.Contains(t, m.step("migrate"), "waits for media to be applied as gcs")

	m.tells(t, false, "no quota")
	m.look(t, m.op, 1)
	require.Contains(t, m.step("migrate"), "waits for media to be applied as gcs and healthy: no quota")
	m.tells(t, false, "")
	m.look(t, m.op, 1)
	require.NotContains(t, m.step("migrate"), "quota")
	require.Nil(t, m.said(t, "after"))

	m.has(t, "on-s3", "on-gcs")
	m.tells(t, true, "")
	m.look(t, m.op, 1)
	require.Equal(t, onGCS, m.said(t, "after"), "in the same reconcile as the step before it")
	m.look(t, m.op, 1)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, m.op.Status.Phase, m.op.Status.Message)
	require.Empty(t, opoperation.Migrating(m.op))
}

// A step may take away what the component made; the rest of it is still read.
func TestWhatAStepTookAwayIsNotReadAnyMore(t *testing.T) {
	m, ctx := newMove(t), context.Background()
	gone := func(name string) {
		t.Helper()
		require.NoError(t, m.Client.Delete(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name}}))
	}
	read := func(c client.Client) (map[string]interface{}, error) {
		t.Helper()
		r := &Reconciler{Client: c, APIReader: c}
		target, err := r.resolveTarget(ctx, m.op, &m.op.Status.Template.Spec)
		require.NoError(t, err)
		pCtx, err := buildProcessContext(ctx, m.op, &m.op.Status.Workflows[0], target)
		if err != nil {
			return nil, err
		}
		return map[string]interface{}{"output": pCtx.GetData("output"), "outputs": pCtx.GetData("outputs"), "status": pCtx.GetData("status")}, nil
	}

	gone("on-s3-extra")
	m.look(t, m.op, 3)
	require.Equal(t, v2alpha1.OperationPhaseRunning, m.op.Status.Phase, m.op.Status.Message)
	require.Equal(t, onS3, m.said(t, "before"))
	got, err := read(m.Client)
	require.NoError(t, err)
	require.NotNil(t, got["output"])
	require.Empty(t, got["outputs"])
	require.Equal(t, map[string]interface{}{"healthy": false, "message": "ConfigMap on-s3-extra is gone", "details": map[string]interface{}{}}, got["status"])

	gone("on-s3")
	got, err = read(m.Client)
	require.NoError(t, err)
	require.Nil(t, got["output"])
	require.Equal(t, "ConfigMap on-s3 is gone, ConfigMap on-s3-extra is gone", got["status"].(map[string]interface{})["message"])

	_, err = read(interceptor.NewClient(m.Client.(client.WithWatch), interceptor.Funcs{Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
		if key.Name == "on-s3" {
			return errors.New("no answer")
		}
		return c.Get(ctx, key, obj, opts...)
	}}))
	require.ErrorContains(t, err, "no answer", "which says nothing of whether it is there")
}

func TestWhatIsSaidOfAnEarlierRunOfTheStepDoesNotCount(t *testing.T) {
	m := newMove(t)
	m.look(t, m.op, 3)
	m.op.Status.Migration = &v2alpha1.OperationMigrationStatus{StepSession: "an earlier one", Healthy: true}
	require.NoError(t, m.Client.Status().Update(context.Background(), m.op))
	m.look(t, m.op, 2)
	require.Equal(t, v2alpha1.OperationPhaseRunning, m.op.Status.Phase)
	require.Nil(t, m.said(t, "after"))
}

func TestAMigrationReadsTheNewTypeInAReconcileOfItsOwn(t *testing.T) {
	m := newMove(t)
	m.look(t, m.op, 3)
	m.has(t, "on-s3", "on-gcs")
	for i := range m.op.Status.Workflows[0].Steps {
		if s := &m.op.Status.Workflows[0].Steps[i]; s.Name == "migrate" {
			s.Phase, s.Reason = "succeeded", ""
		}
	}
	require.True(t, opoperation.Migrated(m.op))
	r := &Reconciler{Client: m.Client, APIReader: m.Client}
	target, err := r.resolveTarget(context.Background(), m.op, &m.op.Status.Template.Spec)
	require.NoError(t, err)
	require.Equal(t, "gcs", target.component.Type)
	require.Equal(t, "store-v2", target.handler.CurrentAppRevision().Name)
}

func TestAMigrationNobodyWantsAnyMoreRunsNoStep(t *testing.T) {
	for name, tc := range map[string]struct {
		now  []common.ApplicationComponent
		says string
	}{
		"put back":  {[]common.ApplicationComponent{{Name: "other", Type: "gcs"}, {Name: "media", Type: "s3"}}, "Application store has it as s3"},
		"taken out": {[]common.ApplicationComponent{{Name: "other", Type: "gcs"}}, "Application store has no such component"},
	} {
		t.Run(name, func(t *testing.T) {
			m := newMove(t)
			rev := &v1beta1.ApplicationRevision{}
			require.NoError(t, m.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "store-v2"}, rev))
			rev.Spec.Application.Spec.Components = tc.now
			require.NoError(t, m.Client.Update(context.Background(), rev))
			m.look(t, m.op, 3)
			require.Equal(t, v2alpha1.OperationPhaseFailed, m.op.Status.Phase)
			require.Contains(t, m.op.Status.Message, "media is no longer to be migrated to gcs: "+tc.says)
			require.Nil(t, m.said(t, "before"))
		})
	}
}

func TestAMigrationWithoutTheOldRevisionFails(t *testing.T) {
	m := newMove(t)
	require.NoError(t, m.Client.Delete(context.Background(), &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "store-v1"}}))
	m.look(t, m.op, 3)
	require.Equal(t, v2alpha1.OperationPhaseFailed, m.op.Status.Phase)
	require.Contains(t, m.op.Status.Message, `get ApplicationRevision "store-v1", which has the type the component is migrated from`)
}

func TestOnlyAMigrationMigrates(t *testing.T) {
	done := false
	op := &v2alpha1.Operation{Spec: v2alpha1.OperationSpec{Target: &v2alpha1.OperationTarget{Name: "media"}}}
	got := migration(op, func() { done = true })("")
	require.True(t, got.Failed)
	require.False(t, done)
}

func TestWhatTheRolloutSaysWakesAMigration(t *testing.T) {
	was, is := &v2alpha1.Operation{}, &v2alpha1.Operation{}
	require.False(t, asksSomething(event.UpdateEvent{ObjectOld: was, ObjectNew: is}))
	is.Status.Migration = &v2alpha1.OperationMigrationStatus{StepSession: "s"}
	require.True(t, asksSomething(event.UpdateEvent{ObjectOld: was, ObjectNew: is}))
}

// hooked has m's template wait as hook says.
func (m *move) hooked(t *testing.T, timeout time.Duration, then v2alpha1.OperationOnTimeout) {
	t.Helper()
	tmpl := &v2alpha1.OperationTemplate{}
	require.NoError(t, m.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "run"}, tmpl))
	tmpl.Spec.Attach.Hook.Timeout, tmpl.Spec.Attach.Hook.OnTimeout = &metav1.Duration{Duration: timeout}, then
	require.NoError(t, m.Client.Update(context.Background(), tmpl))
}

// aged has m's Operation be created that long ago.
func (m *move) aged(t *testing.T, by time.Duration) {
	t.Helper()
	require.NoError(t, m.Client.Get(context.Background(), client.ObjectKeyFromObject(m.op), m.op))
	m.op.CreationTimestamp = metav1.NewTime(time.Now().Add(-by))
	require.NoError(t, m.Client.Update(context.Background(), m.op))
}

func TestAChangeWaitsAsLongAsItsTemplateSays(t *testing.T) {
	for name, then := range map[string]v2alpha1.OperationOnTimeout{"holds": "", "goes on": v2alpha1.OperationOnTimeoutContinue} {
		t.Run(name, func(t *testing.T) {
			m := newMove(t)
			m.hooked(t, time.Hour, then)
			m.aged(t, 50*time.Minute)
			m.look(t, m.op, 3)
			require.Equal(t, v2alpha1.OperationPhaseRunning, m.op.Status.Phase)
			m.aged(t, 61*time.Minute)
			m.look(t, m.op, 1)
			require.Equal(t, v2alpha1.OperationPhaseCancelled, m.op.Status.Phase)
			require.Equal(t, "did not succeed within 1h0m0s", m.op.Status.Message)
			require.Equal(t, then == v2alpha1.OperationOnTimeoutContinue, m.op.LetsGo())
			if m.op.LetsGo() {
				require.Empty(t, m.op.Status.Skipped.By)
			}
		})
	}
}

func TestAFailedHookIsGivenTheRestOfItsTime(t *testing.T) {
	m := newMove(t)
	m.hooked(t, time.Hour, v2alpha1.OperationOnTimeoutContinue)
	m.aged(t, 0)
	m.look(t, m.op, 1)
	m.op.Status.Phase, m.op.Status.Message = v2alpha1.OperationPhaseFailed, "no such bucket"
	m.op.Status.CompletionTime = &metav1.Time{Time: time.Now()}
	require.NoError(t, m.Client.Status().Update(context.Background(), m.op))
	m.aged(t, 50*time.Minute)
	require.InDelta(t, 10*time.Minute, m.look(t, m.op, 1).RequeueAfter, float64(time.Minute))
	require.False(t, m.op.LetsGo())

	m.aged(t, 61*time.Minute)
	m.look(t, m.op, 1)
	require.True(t, m.op.LetsGo())
	require.Equal(t, v2alpha1.OperationPhaseFailed, m.op.Status.Phase)
	require.Equal(t, "no such bucket", m.op.Status.Message)
}

func TestARestartStartsTheWaitAgain(t *testing.T) {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{CreationTimestamp: metav1.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}}
	at := func(min int) *metav1.Time {
		return &metav1.Time{Time: op.CreationTimestamp.Add(time.Duration(min) * time.Minute)}
	}
	hook := &v2alpha1.OperationHook{Timeout: &metav1.Duration{Duration: time.Hour}}
	require.Equal(t, at(60).Time, *deadline(op, hook))
	op.Status.Attempts = []v2alpha1.OperationAttempt{{Action: v2alpha1.OperationActionRestart, StartTime: at(5)}, {Action: v2alpha1.OperationActionRestart, StartTime: at(20)},
		{Action: v2alpha1.OperationActionRestart, StartTime: at(30), Refused: "no"}, {Action: v2alpha1.OperationActionResume, StartTime: at(40)}}
	require.Equal(t, at(80).Time, *deadline(op, hook))
	require.Nil(t, deadline(op, &v2alpha1.OperationHook{}))
	require.Nil(t, deadline(op, nil))
}

func TestASkipEndsTheRunAndIsOnRecord(t *testing.T) {
	m := newMove(t)
	m.look(t, m.op, 2)
	m.askAs(t, m.op, "ann", v2alpha1.OperationActionSkip, false)
	require.Equal(t, v2alpha1.OperationPhaseCancelled, m.op.Status.Phase)
	require.Equal(t, "ann", m.op.Status.Skipped.By)
	require.Empty(t, lastAttempt(m.op).Refused)
	require.Equal(t, v2alpha1.OperationActionSkip, lastAttempt(m.op).Action)
	require.NotNil(t, lastAttempt(m.op).EndTime)
}

func TestASkipOfAFailedRunIsOverWhenItIsAskedFor(t *testing.T) {
	m := newMove(t)
	m.look(t, m.op, 1)
	m.op.Status.Phase, m.op.Status.CompletionTime = v2alpha1.OperationPhaseFailed, &metav1.Time{Time: time.Now().Add(-time.Hour)}
	require.NoError(t, m.Client.Status().Update(context.Background(), m.op))
	m.askAs(t, m.op, "ann", v2alpha1.OperationActionSkip, false)
	require.WithinDuration(t, time.Now(), lastAttempt(m.op).EndTime.Time, time.Minute)
}

func TestWhatAPoolWaitsForHasTheTimeThePoolGivesIt(t *testing.T) {
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{CreationTimestamp: metav1.NewTime(time.Now().Add(-time.Hour))}}
	op.Spec.Pool = &v2alpha1.OperationPool{Name: "web", Cluster: "web-0", When: "join"}
	hook, err := (&Reconciler{}).hookOf(context.Background(), op)
	require.NoError(t, err)
	require.Nil(t, deadline(op, hook))
	op.Spec.Pool.Timeout = &metav1.Duration{Duration: time.Minute}
	hook, err = (&Reconciler{}).hookOf(context.Background(), op)
	require.NoError(t, err)
	require.Equal(t, op.CreationTimestamp.Add(time.Minute), *deadline(op, hook))
	require.True(t, due(op, hook))
	expire(op, hook)
	require.Equal(t, v2alpha1.OperationPhaseCancelled, op.Status.Phase)
	require.False(t, op.LetsGo(), "the pool still waits")
}
