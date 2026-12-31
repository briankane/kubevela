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
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/oam"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// backUpStep records what a step reads of the component before it goes, and tellLeftStep what it reads after.
const (
	backUpStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "\(context.stepName)", namespace: context.appNamespace}
	data: {live: context.output.metadata.name, namespace: context.namespace, app: context.appName, revision: context.appRevision, read: parameter.read}
}}
parameter: read: string
`
	tellLeftStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "\(context.stepName)", namespace: context.appNamespace}
	data: {name: context.componentName, type: context.componentType, app: context.appName, revision: context.appRevision, removed: context.removal.type, read: parameter.read}
}}
parameter: read: string
`
)

// departure is component media of Application store, which leaves the hub: store-v2 no longer has it.
type departure struct {
	*move
	app *v1beta1.Application
}

func newDeparture(t *testing.T, namespace string) *departure {
	t.Helper()
	say := func(name, typ, read string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: typ, Properties: &runtime.RawExtension{Raw: []byte(fmt.Sprintf(`{"read":%q}`, read))}}}
	}
	tmpl := hubTemplate()
	tmpl.Spec.RunAs = nil
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent, AllowedComponentTypes: []string{"s3"}, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{say("before", "back-up", "$(context.output.metadata.name) of $(context.removal.component)"),
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: opoperation.RemoveStepType}}, say("after", "tell-left", "$(context.componentName) in $(context.cluster)")}
	objs := append([]client.Object{tmpl, bucket("s3", "on-s3")}, installed("vela-system", "back-up", backUpStep)...)
	objs = append(append(objs, installed("vela-system", "tell-left", tellLeftStep)...), shippedStep(t, opoperation.RemoveStepType)...)
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "store", UID: "store", Generation: 2}}
	for i, components := range [][]common.ApplicationComponent{{{Name: "media", Type: "s3"}}, {}} {
		rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: fmt.Sprintf("store-v%d", i+1), Labels: map[string]string{oam.LabelAppName: "store"}}}
		app.Spec.Components = components
		rev.Spec.Application = *app.DeepCopy()
		rev.Spec.ComponentDefinitions = map[string]*v1beta1.ComponentDefinition{"s3": bucket("s3", "on-s3")}
		objs = append(objs, rev)
		app.Status.LatestRevision = &common.Revision{Name: rev.Name, Revision: int64(i + 1)}
	}
	d := &departure{move: &move{hub: newHub(t, append(objs, app)...)}, app: app}
	d.prepare(t)
	d.made(t, namespace, "on-s3", "on-s3-extra")
	d.tracks(t, 1, true, d.record(namespace, "on-s3"), d.record(namespace, "on-s3-extra"))
	d.tracks(t, 2, false)
	d.op = opoperation.NewLeaving("run", app, opoperation.Left{Component: "media", Cluster: localCluster, Is: v2alpha1.OperationLeavingComponent{Type: "s3", Revision: "store-v1", Namespace: namespace}}, 0)
	d.op.UID, d.op.Spec.Invoker = "u", &v2alpha1.OperationInvoker{User: "KubeVela"}
	require.NoError(t, d.Client.Create(context.Background(), d.op))
	return d
}

func (d *departure) record(namespace, name string) v1beta1.ManagedResource {
	mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: "media"}}
	mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "v1", "ConfigMap", namespace, name, localCluster
	return mr
}

func (d *departure) made(t *testing.T, namespace string, names ...string) {
	t.Helper()
	for _, name := range names {
		require.NoError(t, client.IgnoreAlreadyExists(d.Client.Create(context.Background(), &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name,
			Labels: map[string]string{oam.LabelAppName: "store", oam.LabelAppNamespace: "team"}}})))
	}
}

func (d *departure) goes(t *testing.T, namespace string, names ...string) {
	t.Helper()
	for _, name := range names {
		require.NoError(t, d.Client.Delete(context.Background(), &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}}))
	}
}

// tracks records what the rollout of store's generation applied, which is to go or not.
func (d *departure) tracks(t *testing.T, generation int64, going bool, of ...v1beta1.ManagedResource) {
	t.Helper()
	ctx := context.Background()
	app := d.app.DeepCopy()
	app.Generation = generation
	tracked := appkeeper.NewAppResourceTracker(app)
	rt, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeVersioned)
	require.NoError(t, err)
	labels := tracked.TrackerLabels()
	labels[oam.LabelAppRevision] = fmt.Sprintf("store-v%d", generation)
	rt.SetLabels(labels)
	rt.Finalizers, rt.Spec.ManagedResources = []string{resourcetracker.Finalizer}, of
	require.NoError(t, d.Client.Create(ctx, rt))
	if going {
		require.NoError(t, d.Client.Delete(ctx, rt))
	}
}

func TestAComponentIsReadAsItLeavesAndIsWaitedFor(t *testing.T) {
	for _, namespace := range []string{"team", "elsewhere"} {
		t.Run("in "+namespace, func(t *testing.T) {
			d := newDeparture(t, namespace)
			// Its Application may have had an Operation of its own first, which let it go.
			d.app.Status.SetConditions(condition.Condition{Type: tenancy.ConditionRemovalHeld, Status: corev1.ConditionFalse})
			require.NoError(t, d.Client.Update(context.Background(), d.app))
			d.look(t, d.op, 3)
			require.Equal(t, v2alpha1.OperationPhaseRunning, d.op.Status.Phase, d.op.Status.Message)
			require.Equal(t, map[string]string{"live": "on-s3", "namespace": namespace, "app": "store", "revision": "store-v1", "read": "on-s3 of media"}, d.said(t, "before"))
			require.True(t, opoperation.Removing(d.op), "which is how the garbage collection knows to let it go")
			require.Contains(t, d.step("remove"), "waits for component media to go from cluster local: ConfigMap on-s3 is still there")

			d.goes(t, namespace, "on-s3")
			d.look(t, d.op, 1)
			require.Contains(t, d.step("remove"), "ConfigMap on-s3-extra is still there")
			require.Nil(t, d.said(t, "after"))

			d.goes(t, namespace, "on-s3-extra")
			d.look(t, d.op, 2)
			require.Equal(t, map[string]string{"name": "media", "type": "s3", "app": "store", "revision": "store-v1", "removed": "s3", "read": "media in local"}, d.said(t, "after"))
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, d.op.Status.Phase, d.op.Status.Message)
		})
	}
}

func TestWhatIsWaitedForUntilAComponentHasLeft(t *testing.T) {
	ctx := context.Background()
	for name, change := range map[string]func(*testing.T, *departure){
		"it is gone": func(t *testing.T, d *departure) {
			d.goes(t, "team", "on-s3", "on-s3-extra")
		},
		"it is somebody else's now": func(t *testing.T, d *departure) {
			for _, name := range []string{"on-s3", "on-s3-extra"} {
				cm := &corev1.ConfigMap{}
				require.NoError(t, d.Client.Get(ctx, client.ObjectKey{Namespace: "team", Name: name}, cm))
				cm.Labels[oam.LabelAppName] = "other"
				require.NoError(t, d.Client.Update(ctx, cm))
			}
		},
		"its Application is gone": func(t *testing.T, d *departure) {
			require.NoError(t, d.Client.Delete(ctx, d.app))
		},
		"what is in another namespace is not of this one": func(t *testing.T, d *departure) {
			d.goes(t, "team", "on-s3", "on-s3-extra")
			d.made(t, "dr", "on-s3")
			d.tracks(t, 0, true, d.record("dr", "on-s3"), d.record("team", "on-s3"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			d := newDeparture(t, "team")
			d.look(t, d.op, 3)
			require.True(t, opoperation.Removing(d.op), d.op.Status.Message)
			change(t, d)
			d.look(t, d.op, 2)
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, d.op.Status.Phase, d.op.Status.Message)
		})
	}
}

func TestAComponentThatIsBackIsNotRemoved(t *testing.T) {
	ctx := context.Background()
	d := newDeparture(t, "team")
	rev := &v1beta1.ApplicationRevision{}
	require.NoError(t, d.Client.Get(ctx, client.ObjectKey{Namespace: "team", Name: "store-v2"}, rev))
	rev.Spec.Application.Spec.Components = []common.ApplicationComponent{{Name: "media", Type: "s3"}}
	require.NoError(t, d.Client.Update(ctx, rev))
	rts := &v1beta1.ResourceTrackerList{}
	require.NoError(t, d.Client.List(ctx, rts))
	for i := range rts.Items {
		if rt := &rts.Items[i]; rt.Spec.ApplicationGeneration == 2 {
			rt.Spec.ManagedResources = []v1beta1.ManagedResource{d.record("team", "on-s3")}
			require.NoError(t, d.Client.Update(ctx, rt))
		}
	}
	d.look(t, d.op, 3)
	require.Equal(t, v2alpha1.OperationPhaseFailed, d.op.Status.Phase)
	require.Contains(t, d.op.Status.Message, "media is no longer to be removed from cluster local: Application store has it there again")
	require.Nil(t, d.said(t, "before"))
}

func TestTheTimeoutOfARemovalEndsOnceItLetsGo(t *testing.T) {
	d := newDeparture(t, "team")
	d.hooked(t, time.Hour, v2alpha1.OperationOnTimeoutHold)
	d.aged(t, 0)
	d.look(t, d.op, 3)
	require.True(t, opoperation.Removing(d.op), d.op.Status.Message)
	d.aged(t, 61*time.Minute)
	d.look(t, d.op, 1)
	require.Equal(t, v2alpha1.OperationPhaseRunning, d.op.Status.Phase, "nothing waits for it any more: it waits itself")
	d.goes(t, "team", "on-s3", "on-s3-extra")
	d.look(t, d.op, 2)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, d.op.Status.Phase, d.op.Status.Message)
}
