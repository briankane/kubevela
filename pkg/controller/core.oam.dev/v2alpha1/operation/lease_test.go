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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	coordinationv1 "k8s.io/api/coordination/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// shopHub is a riskyHub whose template runs against an Application, with the Application shop in namespace team.
func shopHub(t *testing.T, change func(*v2alpha1.OperationTemplate), types ...string) *hub {
	h := riskyHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeApplication
		if change != nil {
			change(tmpl)
		}
	}, types...)
	require.NoError(t, h.Client.Create(context.Background(), shop()))
	h.dispatch(t, localCluster)
	h.prepare(t)
	return h
}

func shop() *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop"}}
}

// dispatch has shop's one component, web, in clusters and nowhere else.
func (h *hub) dispatch(t *testing.T, clusters ...string) {
	t.Helper()
	tracked := appkeeper.NewAppResourceTracker(shop())
	rt, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeRoot)
	require.NoError(t, err)
	rt.SetLabels(tracked.TrackerLabels())
	require.NoError(t, client.IgnoreNotFound(h.Client.Delete(context.Background(), rt.DeepCopy())))
	for _, c := range clusters {
		mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: "web"}}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "apps/v1", "Deployment", "team", "web", c
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
	}
	require.NoError(t, h.Client.Create(context.Background(), rt))
}

// start creates an Operation on shop, for look to reconcile. It runs in the hub unless given clusters.
func (h *hub) start(t *testing.T, name string, clusters ...string) *v2alpha1.Operation {
	t.Helper()
	if len(clusters) == 0 {
		clusters = []string{localCluster}
	}
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name, UID: types.UID("uid-" + name)},
		Spec: v2alpha1.OperationSpec{Template: "run", Invoker: &v2alpha1.OperationInvoker{User: "ann"}, Clusters: clusters,
			Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "shop"}}}
	require.NoError(t, h.Client.Create(context.Background(), op))
	return op
}

// look reconciles op times over, whatever state it is in.
func (h *hub) look(t *testing.T, op *v2alpha1.Operation, times int) reconcile.Result {
	t.Helper()
	r := &Reconciler{Client: h.Client, APIReader: h.Client, StepClient: h.Client, Recorder: nopRecorder}
	var res reconcile.Result
	for i := 0; i < times; i++ {
		var err error
		res, err = r.Reconcile(context.Background(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(op)})
		require.NoError(t, err)
	}
	fresh := &v2alpha1.Operation{}
	if err := h.Client.Get(context.Background(), client.ObjectKeyFromObject(op), fresh); client.IgnoreNotFound(err) != nil {
		require.NoError(t, err)
	} else if err == nil {
		*op = *fresh
	}
	return res
}

// holder is who has shop's Lease, or "".
func (h *hub) holder(t *testing.T) string {
	t.Helper()
	leases := &coordinationv1.LeaseList{}
	require.NoError(t, h.Client.List(context.Background(), leases, client.InNamespace("team")))
	if len(leases.Items) == 0 {
		return ""
	}
	require.Len(t, leases.Items, 1, "one Lease for one target")
	name, _, _ := strings.Cut(ptr.Deref(leases.Items[0].Spec.HolderIdentity, ""), "_")
	return name
}

func (h *hub) request(t *testing.T, op *v2alpha1.Operation, who string, action v2alpha1.OperationAction, force bool) {
	t.Helper()
	now := metav1.Now().Rfc3339Copy()
	op.Status.Request = &v2alpha1.OperationRequest{Action: action, By: who, Time: &now, Force: force}
	if action == v2alpha1.OperationActionRestart {
		op.Status.Request.Invoker = &v2alpha1.OperationInvoker{User: who}
	}
	require.NoError(t, h.Client.Status().Update(context.Background(), op))
}

func TestOneOperationAtATimeOnATarget(t *testing.T) {
	h := shopHub(t, approvedBefore("stepb"), "note", "risky")
	first, second := h.start(t, "first"), h.start(t, "second")
	h.look(t, first, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, first.Status.Phase, first.Status.Message)
	require.Equal(t, "first", h.holder(t))
	require.True(t, meta.IsStatusConditionTrue(first.Status.Conditions, v2alpha1.OperationConditionLeaseHeld))

	res := h.look(t, second, 3)
	require.Equal(t, v2alpha1.OperationPhasePending, second.Status.Phase)
	require.Equal(t, "waiting for operation first, which has the same target", second.Status.Message)
	require.Equal(t, &v2alpha1.OperationWaitsFor{Operation: "first", Cluster: "local"}, second.Status.WaitsFor)
	require.NotZero(t, res.RequeueAfter)
	require.True(t, second.Status.StartTime.IsZero(), "it has not started")
	require.Empty(t, second.Status.Workflows, "it ran nothing")

	h.request(t, first, "bob", v2alpha1.OperationActionApprove, false)
	h.look(t, first, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, first.Status.Phase, first.Status.Message)
	require.Empty(t, h.holder(t))
	require.True(t, first.Status.Workflows[0].Finished)
	require.True(t, meta.IsStatusConditionFalse(first.Status.Conditions, v2alpha1.OperationConditionLeaseHeld))

	h.look(t, second, 3)
	require.Equal(t, "second", h.holder(t))
	require.Equal(t, v2alpha1.OperationPhaseSuspended, second.Status.Phase)
	require.Nil(t, second.Status.WaitsFor)
	require.EqualValues(t, "succeeded", second.Status.Workflows[0].Steps[0].Phase)
}

func TestATemplateMayLetOperationsOverlap(t *testing.T) {
	h := shopHub(t, func(tmpl *v2alpha1.OperationTemplate) {
		tmpl.Spec.Concurrency = v2alpha1.OperationConcurrencyAllow
		approvedBefore("")(tmpl)
	}, "risky")
	first, second := h.start(t, "first"), h.start(t, "second")
	h.look(t, first, 3)
	h.look(t, second, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, second.Status.Phase, second.Status.Message)
	require.Empty(t, h.holder(t))
}

func TestARestartWaitsItsTurn(t *testing.T) {
	h := shopHub(t, approvedBefore(""), "risky")
	first, second := h.start(t, "first"), h.start(t, "second")
	h.look(t, first, 3)
	h.request(t, first, "ann", v2alpha1.OperationActionTerminate, false)
	h.look(t, first, 2)
	require.Equal(t, v2alpha1.OperationPhaseCancelled, first.Status.Phase)
	require.Empty(t, h.holder(t), "a terminated run gives its target up")

	h.look(t, second, 3)
	h.request(t, first, "ann", v2alpha1.OperationActionRestart, true)
	h.look(t, first, 2)
	require.Equal(t, v2alpha1.OperationPhasePending, first.Status.Phase)
	require.Contains(t, first.Status.Message, "waiting for operation second")
	require.Equal(t, "second", h.holder(t))
}

// A run cut short keeps its target however long KubeVela was away; what is over, or gone, or another of the same name, does not.
func TestALeaseIsHeldByALiveOperationNotByTheClock(t *testing.T) {
	for name, c := range map[string]struct {
		change func(*testing.T, *hub, *v2alpha1.Operation)
		waits  bool
	}{
		"renewed long ago": {func(t *testing.T, h *hub, _ *v2alpha1.Operation) {
			leases := &coordinationv1.LeaseList{}
			require.NoError(t, h.Client.List(context.Background(), leases))
			leases.Items[0].Spec.RenewTime = &metav1.MicroTime{}
			require.NoError(t, h.Client.Update(context.Background(), &leases.Items[0]))
		}, true},
		"over, but not yet released": {func(t *testing.T, h *hub, op *v2alpha1.Operation) {
			op.Status.Phase = v2alpha1.OperationPhaseFailed
			require.NoError(t, h.Client.Status().Update(context.Background(), op))
		}, false},
		"gone": {func(t *testing.T, h *hub, op *v2alpha1.Operation) {
			op.Finalizers = nil
			require.NoError(t, h.Client.Update(context.Background(), op))
			require.NoError(t, h.Client.Delete(context.Background(), op))
		}, false},
		"another of its name": {func(t *testing.T, h *hub, op *v2alpha1.Operation) {
			op.Finalizers = nil
			require.NoError(t, h.Client.Update(context.Background(), op))
			require.NoError(t, h.Client.Delete(context.Background(), op))
			again := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: op.Namespace, Name: op.Name, UID: "other"}, Spec: op.Spec}
			require.NoError(t, h.Client.Create(context.Background(), again))
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			h := shopHub(t, approvedBefore(""), "risky")
			first, second := h.start(t, "first"), h.start(t, "second")
			h.look(t, first, 3)
			c.change(t, h, first)
			h.look(t, second, 3)
			if c.waits {
				require.Equal(t, v2alpha1.OperationPhasePending, second.Status.Phase)
				require.Equal(t, "first", h.holder(t))
				return
			}
			require.Equal(t, v2alpha1.OperationPhaseSuspended, second.Status.Phase, second.Status.Message)
			require.Equal(t, "second", h.holder(t))
			h.look(t, first, 1)
			require.Equal(t, "second", h.holder(t), "whoever had it does not release another's")
		})
	}
}

func TestADeletedOperationLetsItsTargetGo(t *testing.T) {
	h := shopHub(t, approvedBefore("stepb"), "note", "risky")
	op := h.start(t, "first")
	h.look(t, op, 3)
	require.Contains(t, op.Finalizers, v2alpha1.OperationFinalizer)
	require.NoError(t, h.Client.Delete(context.Background(), op))
	h.look(t, op, 1)
	require.Empty(t, h.holder(t))
	require.Error(t, h.Client.Get(context.Background(), client.ObjectKeyFromObject(op), &v2alpha1.Operation{}), "and goes")
	require.Zero(t, h.wrote("note-stepb"))
}

func TestARunWhoseTargetGoesFails(t *testing.T) {
	h := shopHub(t, approvedBefore("stepb"), "note", "risky")
	op := h.start(t, "first")
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	require.NoError(t, h.Client.Delete(context.Background(), &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "shop"}}))
	op.Status.Workflows[0].Steps[1].Phase = "running"
	op.Status.Approval = nil
	require.NoError(t, h.Client.Status().Update(context.Background(), op))
	h.look(t, op, 1)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
	require.Equal(t, `target application "shop" is not there`, op.Status.Message)
	steps := op.Status.Workflows[0].Steps
	require.EqualValues(t, "succeeded", steps[0].Phase)
	require.EqualValues(t, "failed", steps[1].Phase)
	require.Equal(t, "TargetDeleted", steps[1].Reason)
	require.Empty(t, h.holder(t))
}

func TestOnlyWhatIsAskedWakesTheController(t *testing.T) {
	base := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Generation: 1}}
	for name, c := range map[string]struct {
		change func(*v2alpha1.Operation)
		wakes  bool
	}{
		"its own status": {func(o *v2alpha1.Operation) { o.Status.Phase = v2alpha1.OperationPhaseRunning }, false},
		"a finalizer":    {func(o *v2alpha1.Operation) { controllerutil.AddFinalizer(o, "x") }, false},
		"a request":      {func(o *v2alpha1.Operation) { o.Status.Request = &v2alpha1.OperationRequest{} }, true},
		"a deletion":     {func(o *v2alpha1.Operation) { o.DeletionTimestamp = ptr.To(metav1.Now()) }, true},
		"a changed spec": {func(o *v2alpha1.Operation) { o.Generation = 2 }, true},
	} {
		is := base.DeepCopy()
		c.change(is)
		require.Equal(t, c.wakes, asksSomething(event.UpdateEvent{ObjectOld: base, ObjectNew: is}), name)
	}
	asked := base.DeepCopy()
	asked.Status.Request = &v2alpha1.OperationRequest{}
	require.False(t, asksSomething(event.UpdateEvent{ObjectOld: asked, ObjectNew: base}), "an answered request")
}

func TestLeaseNames(t *testing.T) {
	op := func(ns string, target v2alpha1.OperationTarget) *v2alpha1.Operation {
		return &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: ns}, Spec: v2alpha1.OperationSpec{Target: &target}}
	}
	app, component := v2alpha1.OperationTargetApplication, v2alpha1.OperationTargetComponent
	seen := map[string]bool{}
	for _, o := range []*v2alpha1.Operation{
		op("a", v2alpha1.OperationTarget{Kind: app, Name: "x"}), op("b", v2alpha1.OperationTarget{Kind: app, Name: "x"}),
		op("a", v2alpha1.OperationTarget{Kind: component, Application: "x", Name: "x"}), op("a", v2alpha1.OperationTarget{Kind: component, Application: "x", Name: "y"}),
	} {
		for _, cluster := range []string{"local", "east"} {
			seen[opoperation.LeaseName(o, cluster)] = true
		}
	}
	require.Len(t, seen, 8)
}

func TestOneThatIsCalledOffWaitsForNothing(t *testing.T) {
	h := shopHub(t, approvedBefore("stepb"), "note", "risky")
	first, second := h.start(t, "first"), h.start(t, "second")
	h.look(t, first, 3)
	h.look(t, second, 3)
	require.NotNil(t, second.Status.WaitsFor)
	require.False(t, first.Status.Workflows[0].Finished, "it waits for approval")
	h.request(t, first, "bob", v2alpha1.OperationActionTerminate, false)
	h.look(t, first, 1)
	require.True(t, first.Status.Workflows[0].Finished)
	h.request(t, second, "bob", v2alpha1.OperationActionTerminate, false)
	h.look(t, second, 2)
	require.Equal(t, v2alpha1.OperationPhaseCancelled, second.Status.Phase)
	require.Nil(t, second.Status.WaitsFor)
}

func TestWithOperationsOffOnlyADeletedOneIsLookedAt(t *testing.T) {
	ctx, h := context.Background(), shopHub(t, approvedBefore("stepb"), "note", "risky")
	kept, gone := h.start(t, "kept"), h.start(t, "gone")
	h.look(t, gone, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, gone.Status.Phase, gone.Status.Message)
	require.Equal(t, "gone", h.holder(t))

	require.NoError(t, h.Client.Delete(ctx, gone))
	off := &Reconciler{Client: h.Client, APIReader: h.Client, TearDownOnly: true}
	for _, op := range []*v2alpha1.Operation{kept, gone} {
		for range 3 {
			_, err := off.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(op)})
			require.NoError(t, err)
		}
	}
	require.True(t, kerrors.IsNotFound(h.Client.Get(ctx, client.ObjectKeyFromObject(gone), &v2alpha1.Operation{})))
	require.Empty(t, h.holder(t), "its target is free")
	require.NoError(t, h.Client.Get(ctx, client.ObjectKeyFromObject(kept), kept))
	require.Empty(t, kept.Status.Phase, "it does not start")
}
