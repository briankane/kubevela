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
	"testing"
	"time"

	velaevent "github.com/crossplane/crossplane-runtime/v2/pkg/event"
	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	ctrlrec "github.com/kubevela/pkg/controller/reconciler"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	core "github.com/oam-dev/kubevela/pkg/controller/core.oam.dev"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/workflow/operation"
)

// asApplications has the planes of the test's cluster be deployed as Applications that are stored, and as nothing else.
func (e *env) asApplications(planes ...string) {
	e.Helper()
	ctx := context.Background()
	var apps []*v1beta1.Application
	for _, plane := range planes {
		app := e.app(plane)
		app.ObjectMeta = metav1.ObjectMeta{Namespace: app.Namespace, Name: app.Name, Labels: app.Labels, Annotations: app.Annotations}
		app.Status = v1beta1.Application{}.Status
		apps = append(apps, app)
	}
	require.NoError(e, e.r.Deliverer.Forget(ctx, e.spoke()))
	sc := e.spoke()
	sc.Status.Planes = nil
	require.NoError(e, e.Status().Update(ctx, sc))
	r := application.NewReconciler(e.Client, e.Client, admin.Scheme(), velaevent.NewNopRecorder(), core.Args{})
	for _, app := range apps {
		e.create(app)
		for range 4 {
			_, err := r.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKeyFromObject(app)})
			require.True(e, err == nil || apierrors.IsConflict(err), "%v", err)
		}
	}
	require.Len(e, e.planeApps(), len(planes))
	e.r.Deliverer = deployer(e.Client)
}

// takenOver runs passes until no plane is an Application any more.
func (e *env) takenOver() {
	e.Helper()
	e.published()
	for range 12 {
		if _, err := e.r.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Namespace: e.ns, Name: e.ns}}); err != nil {
			require.NoError(e, err)
		}
		if len(e.planeApps()) == 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	e.pass()
}

func (e *env) gated() {
	p := e.plane("gate", "1.0.0", "", cm("web", `{}`), cm("late", `{}`))
	p.Spec.Workflow = &v1beta1.Workflow{Steps: []wfTypesv1alpha1.WorkflowStep{
		step("first", "apply-component", `{"component":"web"}`), step("approve", "suspend", `{"message":"Open it?"}`), step("rest", "apply-component", `{"component":"late"}`)}}
	e.create(e.plane("base", "1.0.0", "", cm("base", `{}`)), p, e.blueprint("1.0.0", in("base", ""), in("gate", "", "base")))
	e.follow("")
	e.pass()
	e.asApplications("base", "gate")
}

// What an Application deployed of a plane is the plane's afterwards, as it is, and the Application goes.
func TestTakeOver(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.gated()
	base, web := e.cm("base").UID, e.cm("web").UID
	was := map[string]v1beta1.Application{}
	uids := map[string]bool{}
	for _, app := range e.planeApps() {
		was[app.Labels[LabelPlane]] = app
		uids[string(app.UID)] = true
	}
	require.True(t, was["gate"].Status.Workflow.Suspend)
	e.takenOver()

	require.Equal(t, "base=Healthy@v1.0.0 gate=Progressing@v1.0.0", e.phases())
	require.Equal(t, []any{base, web}, []any{e.cm("base").UID, e.cm("web").UID})
	require.Nil(t, e.cm("base").DeletionTimestamp)
	require.Equal(t, "suspended at step approve: Open it?", e.spoke().Status.Planes[1].Message)
	for plane, app := range was {
		is := e.app(plane)
		require.Equal(t, app.Status.Workflow.StartTime, is.Status.Workflow.StartTime, "it has not run again")
		require.Equal(t, []any{app.Name, app.Generation, app.Status.LatestRevision}, []any{is.Name, is.Generation, is.Status.LatestRevision})
	}
	sc := e.spoke()
	require.Less(t, sc.Status.Planes[0].Run.Order, sc.Status.Planes[1].Run.Order)
	require.NotEmpty(t, e.trackers())
	for _, rt := range e.trackers() {
		require.Equal(t, string(sc.UID), rt.Labels[oam.LabelAppUID])
	}
	var revs v1beta1.ApplicationRevisionList
	require.NoError(t, e.List(ctx, &revs, client.InNamespace(e.ns)))
	require.Len(t, revs.Items, 2)
	var maps corev1.ConfigMapList
	require.NoError(t, e.List(ctx, &maps, client.InNamespace(e.ns)))
	for _, o := range append([]metav1.ObjectMeta{revs.Items[0].ObjectMeta, revs.Items[1].ObjectMeta}, func() (out []metav1.ObjectMeta) {
		for _, m := range maps.Items {
			out = append(out, m.ObjectMeta)
		}
		return out
	}()...) {
		for _, ref := range o.OwnerReferences {
			require.False(t, uids[string(ref.UID)], "%s is still the Application's", o.Name)
		}
	}

	require.NoError(t, operation.ResumeWorkflow(ctx, e.running("gate"), e.app("gate"), ""))
	e.pass()
	require.Equal(t, "base=Healthy@v1.0.0 gate=Healthy@v1.0.0", e.phases())
	require.NotNil(t, e.cm("late"))
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil })
	e.pass()
	e.pass()
	require.Nil(t, e.cm("base"))
	require.Nil(t, e.cm("web"))
	require.Empty(t, e.trackers())
}

// One that is not finished when the controller stops is finished by the next.
func TestTakeOverInterrupted(t *testing.T) {
	e := start(t)
	e.gated()
	web := e.cm("web").UID
	for _, at := range []string{"ResourceTracker", "ApplicationRevision", "ConfigMap", "Application"} {
		fails := func(o client.Object) error {
			if gvk, _ := apiutil.GVKForObject(o, admin.Scheme()); gvk.Kind == at {
				return errors.New("the controller stopped")
			}
			return nil
		}
		e.r.Deliverer = deployer(interceptor.NewClient(e.Client.(client.WithWatch), interceptor.Funcs{
			Patch: func(ctx context.Context, c client.WithWatch, o client.Object, p client.Patch, opts ...client.PatchOption) error {
				if err := fails(o); err != nil && at != "Application" {
					return err
				}
				return c.Patch(ctx, o, p, opts...)
			},
			Delete: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.DeleteOption) error {
				if err := fails(o); err != nil {
					return err
				}
				return c.Delete(ctx, o, opts...)
			}}))
		for range 3 {
			_, _ = e.r.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Namespace: e.ns, Name: e.ns}})
			time.Sleep(20 * time.Millisecond)
		}
		require.Len(t, e.planeApps(), 2, at)
	}
	e.r.Deliverer = deployer(e.Client)
	e.takenOver()
	require.Equal(t, web, e.cm("web").UID)
	require.Equal(t, "base=Healthy@v1.0.0 gate=Progressing@v1.0.0", e.phases())
	require.NoError(t, operation.ResumeWorkflow(context.Background(), e.running("gate"), e.app("gate"), ""))
	e.pass()
	require.Equal(t, "base=Healthy@v1.0.0 gate=Healthy@v1.0.0", e.phases())
}

// An Application that somebody has paused stays theirs until they resume it.
func TestTakeOverPaused(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.create(e.plane("app", "1.0.0", "", cm("web", `{}`)), e.blueprint("1.0.0", in("app", "")))
	e.follow("")
	e.pass()
	e.asApplications("app")
	app := e.planeApps()[0]
	ctrlrec.SetPause(&app, true)
	require.NoError(t, e.Update(ctx, &app))
	for range 4 {
		_, err := e.r.Reconcile(ctx, reconcile.Request{NamespacedName: client.ObjectKey{Namespace: e.ns, Name: e.ns}})
		require.NoError(t, err)
	}
	require.Len(t, e.planeApps(), 1)
	require.Equal(t, "Application "+e.ns+"-app, which has set it up so far, is paused: resume it to have the plane updated", e.spoke().Status.Planes[0].Message)
	app = e.planeApps()[0]
	ctrlrec.SetPause(&app, false)
	require.NoError(t, e.Update(ctx, &app))
	e.takenOver()
	require.Equal(t, "app=Healthy@v1.0.0", e.phases())
}

// A cluster let go of before its Applications were taken over keeps what they deployed.
func TestDetachBeforeTakeOver(t *testing.T) {
	e := start(t)
	e.create(e.plane("app", "1.0.0", "", cm("web", `{}`)), e.blueprint("1.0.0", in("app", "")))
	e.follow("")
	e.pass()
	e.asApplications("app")
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	_, err := e.r.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Namespace: e.ns, Name: e.ns}})
	require.NoError(t, err)
	require.Empty(t, e.planeApps())
	require.Empty(t, e.trackers())
	require.NotNil(t, e.cm("web"))
	require.Nil(t, e.cm("web").DeletionTimestamp)
}

// Nothing is deployed to a paused cluster, and what is there stays.
func TestPausedCluster(t *testing.T) {
	e := start(t)
	e.create(e.plane("app", "1.0.0", "", cm("web", `{"data":{"region":"$(context.cluster.labels.region)"}}`)), e.blueprint("1.0.0", in("app", "")))
	e.follow("")
	e.pass()
	e.change(func(sc *v1beta1.SpokeCluster) { ctrlrec.SetPause(sc, true); sc.Labels["region"] = "us" })
	e.pass()
	require.Equal(t, "eu", e.cm("web").Data["region"])
	e.change(func(sc *v1beta1.SpokeCluster) { ctrlrec.SetPause(sc, false) })
	e.pass()
	require.Equal(t, "us", e.cm("web").Data["region"])
}
