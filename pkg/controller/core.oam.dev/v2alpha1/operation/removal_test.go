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
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// tellStep writes down what a step of a removal reads.
const tellStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "\(context.stepName)", namespace: context.namespace}
	data: {tenant: context.tenant.name, project: context.project.name, first: context.removal.projects[0].namespace, read: parameter.read}
}}
parameter: read: string
`

func removalHub(t *testing.T, target v2alpha1.OperationTarget, live client.Object) (*hub, *v2alpha1.Operation) {
	t.Helper()
	say := func(name string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "note",
			Properties: &runtime.RawExtension{Raw: []byte(`{"read":"$(context.tenant.attributes.tier) $(context.removal.projects[0].name)"}`)}}}
	}
	tmpl := hubTemplate()
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScope(target.Kind), Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{say("before"),
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: opoperation.RemoveStepType}}, say("after")}
	objs := append([]client.Object{tmpl, live}, installed("vela-system", "note", tellStep)...)
	h := newHub(t, append(objs, shippedStep(t, opoperation.RemoveStepType)...)...)
	h.prepare(t)
	op := opoperation.NewRemoval("run", target, v2alpha1.OperationRemoved{UID: "live", Namespace: "acme-api", TenantPath: []string{"acme"}, TenantAttributes: map[string]string{"tier": "gold"},
		Projects: []v2alpha1.OperationRemovedProject{{Name: "api", Namespace: "acme-api"}}})
	op.UID, op.Spec.Invoker = "u", &v2alpha1.OperationInvoker{User: "KubeVela"}
	require.NoError(t, h.Client.Create(context.Background(), op))
	return h, op
}

func noted(t *testing.T, h *hub, name string) map[string]string {
	t.Helper()
	cm := &corev1.ConfigMap{}
	require.NoError(t, client.IgnoreNotFound(h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, cm)))
	return cm.Data
}

func TestARemovalWaitsUntilTheTargetIsGone(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		target  v2alpha1.OperationTarget
		live    client.Object
		project string
	}{
		"a Tenant":  {v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme", UID: "live"}}, ""},
		"a Project": {v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetProject, Tenant: "acme", Name: "api"}, &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "api", UID: "live"}}, "api"},
	} {
		t.Run(name, func(t *testing.T) {
			h, op := removalHub(t, tc.target, tc.live)
			h.look(t, op, 3)
			require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)
			read := map[string]string{"tenant": "acme", "project": tc.project, "first": "acme-api", "read": "gold api"}
			require.Equal(t, read, noted(t, h, "before"))
			require.True(t, opoperation.Removing(op), "which is how the Tenant controller knows to let it go")
			require.Contains(t, stepOn(op, "remove"), "waits for "+string(tc.target.Kind)+" "+tc.target.Name+" to go")
			require.Nil(t, noted(t, h, "after"))

			require.NoError(t, h.Client.Delete(ctx, tc.live))
			h.look(t, op, 2)
			require.Equal(t, read, noted(t, h, "after"), "what it was is still there to read")
			require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
		})
	}
}

func TestARemovalIsHeldWhileItsOwnStepWaitsForApproval(t *testing.T) {
	ctx := context.Background()
	h, op := removalHub(t, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme", UID: "live"}})
	tmpl := &v2alpha1.OperationTemplate{}
	require.NoError(t, h.Client.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: hubTemplate().Name}, tmpl))
	approvedBefore("remove")(tmpl)
	require.NoError(t, h.Client.Update(ctx, tmpl))
	op.Spec.Removal.RemovedBy = &v2alpha1.OperationActor{User: "ann"}
	require.NoError(t, h.Client.Update(ctx, op))

	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)
	require.NotNil(t, noted(t, h, "before"))
	require.False(t, opoperation.RemovalLetGo(op), "nobody has approved it")
	require.False(t, opoperation.ReachedRemoval(op))

	h.askAs(t, op, "ann", v2alpha1.OperationActionApprove, false)
	require.Contains(t, lastAttempt(op).Refused, "somebody else must approve")
	require.False(t, opoperation.RemovalLetGo(op))
	h.askAs(t, op, "bob", v2alpha1.OperationActionApprove, false)
	require.True(t, opoperation.RemovalLetGo(op), op.Status.Message)
}

func TestAnotherOfTheNameIsNotWaitedFor(t *testing.T) {
	h, op := removalHub(t, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetTenant, Name: "acme"}, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme", UID: "newer"}})
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}

// tellAddonStep writes down what a step of an addon's removal reads.
const tellAddonStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "\(context.stepName)", namespace: context.namespace}
	data: {addon: context.removal.addon, version: context.removal.version, first: context.removal.clusters[0], read: parameter.read}
}}
parameter: read: string
`

// addonHub is a hub with the addon kafka, which is being removed with the steps before, remove and those of after.
func addonHub(t *testing.T, after ...string) (*hub, *v2alpha1.Operation, *v1beta1.Application) {
	t.Helper()
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "addon-kafka", UID: "live"}}
	say := func(name string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "note",
			Properties: &runtime.RawExtension{Raw: []byte(`{"read":"$(context.removal.addon) $(context.removal.version)"}`)}}}
	}
	tmpl := hubTemplate()
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeAddon, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{Addon: "kafka"}}}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{say("before"), {WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: opoperation.RemoveStepType}}}
	for _, name := range after {
		tmpl.Spec.Workflow.Steps = append(tmpl.Spec.Workflow.Steps, say(name))
	}
	h := newHub(t, append(append([]client.Object{tmpl, app}, installed("vela-system", "note", tellAddonStep)...), shippedStep(t, opoperation.RemoveStepType)...)...)
	h.prepare(t)
	op := opoperation.NewRemoval("run", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: "kafka"}, v2alpha1.OperationRemoved{UID: "live", Namespace: "vela-system",
		Addon: &v2alpha1.OperationRemovedAddon{Version: "1.2.0", Clusters: []string{"eu"}}})
	op.UID, op.Spec.Invoker = "u", &v2alpha1.OperationInvoker{User: "KubeVela"}
	require.NoError(t, h.Client.Create(context.Background(), op))
	return h, op, app
}

func TestAnAddonsRemovalWaitsUntilItsApplicationIsGone(t *testing.T) {
	h, op, app := addonHub(t, "after")
	h.look(t, op, 3)
	read := map[string]string{"addon": "kafka", "version": "1.2.0", "first": "eu", "read": "kafka 1.2.0"}
	require.Equal(t, read, noted(t, h, "before"))
	require.True(t, opoperation.Removing(op))
	require.Contains(t, stepOn(op, "remove"), "waits for Addon kafka to go")
	require.Nil(t, noted(t, h, "after"))

	require.NoError(t, h.Client.Delete(context.Background(), app))
	h.look(t, op, 2)
	require.Equal(t, read, noted(t, h, "after"))
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}

func TestAnAddonMayShipTheStepsOfItsRemoval(t *testing.T) {
	ctx := context.Background()
	h, op, app := addonHub(t, "after")
	h.look(t, op, 3)
	require.True(t, opoperation.Removing(op))
	for _, o := range installed("vela-system", "note", "") {
		require.NoError(t, h.Client.Delete(ctx, o))
	}
	require.NoError(t, h.Client.Delete(ctx, app))
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.NotNil(t, noted(t, h, "after"), "those that follow it too")
}

func TestAnApplicationsRemovalBacksItUpAndOutlivesIt(t *testing.T) {
	ctx := context.Background()
	say := func(name string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "tell",
			Properties: &runtime.RawExtension{Raw: []byte(`{"text":"$(context.appName) had $(context.removal.components.map(c, c.name + ' ' + c.type).join(', '))"}`)}}}
	}
	s := newStore(t, func(run, _ *v2alpha1.OperationTemplate) {
		run.Spec.Attach.Hook = &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}
	}, say("before"), dispatchStep("save", saveDatabases), wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: opoperation.RemoveStepType}}, say("after"))
	for _, o := range append(shippedStep(t, opoperation.RemoveStepType), installed("vela-system", "tell", `
import "vela/kube"
apply: kube.#Apply & {$params: value: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: context.stepName, namespace: context.namespace}, data: text: parameter.text}}
parameter: text: string
`)...) {
		require.NoError(t, s.Client.Create(ctx, o))
	}
	app := s.deletes(t)
	op := opoperation.NewRemoval("run", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "store"}, v2alpha1.OperationRemoved{UID: app.UID, Namespace: "team",
		Application: &v2alpha1.OperationRemovedApplication{Clusters: []string{"local"}, Components: []v2alpha1.OperationRemovedComponent{{Name: "orders", Type: "db"}, {Name: "media", Type: "bucket"}}}})
	op.Spec.Invoker = &v2alpha1.OperationInvoker{User: "KubeVela"}
	require.NoError(t, s.Client.Create(ctx, op))
	said := func(name string) string {
		cm := &corev1.ConfigMap{}
		require.NoError(t, client.IgnoreNotFound(s.Client.Get(ctx, client.ObjectKey{Namespace: "team", Name: name}, cm)))
		return cm.Data["text"]
	}
	rounds := func(times int) {
		for range times {
			for _, name := range s.children(t) {
				s.look(t, &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name}}, 1)
			}
		}
		s.look(t, op, 0)
	}
	rounds(6)
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)
	require.Equal(t, 1, s.wrote("saved-orders"))
	require.Equal(t, 1, s.wrote("saved-users"))
	require.True(t, opoperation.Removing(op))
	require.Contains(t, stepOn(op, "remove"), "waits for Application store to go")
	require.Empty(t, said("after"))

	// Its trackers and revisions go before it does.
	require.NoError(t, s.Client.DeleteAllOf(ctx, &v1beta1.ResourceTracker{}))
	rounds(2)
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)

	app.Finalizers = nil
	require.NoError(t, s.Client.Update(ctx, app))
	rounds(3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, "store had orders db, media bucket", said("before"))
	require.Equal(t, said("before"), said("after"))
}

// What an Application's removal dispatches is for all of it: in each cluster it is in, and each has to succeed.
func TestAnApplicationsRemovalDispatchesInEachClusterAndTakesNoFailure(t *testing.T) {
	const eastOrders, localOrders = "run-save-orders-east", "run-save-orders-local"
	for name, tt := range map[string]struct {
		properties string
		children   []string
		after      string
		phase      v2alpha1.OperationPhase
	}{
		"as it comes": {properties: saveDatabases, children: []string{eastOrders, localOrders, "run-save-users-local"},
			after: "2 of 3 Operations succeeded; Operation " + eastOrders + " failed: disk full, and 3 must", phase: v2alpha1.OperationPhaseFailed},
		"in the cluster it names": {properties: `{"selector":{"componentType":"db"},"template":"save","cluster":"east"}`, children: []string{eastOrders},
			after: "0 of 1 Operations succeeded; Operation " + eastOrders + " failed: disk full, and 1 must", phase: v2alpha1.OperationPhaseFailed},
		"told to go on": {properties: `{"selector":{"componentType":"db"},"template":"save","onChildFailure":"continue"}`,
			children: []string{eastOrders, localOrders, "run-save-users-local"},
			after:    "2 of 3 Operations succeeded; Operation " + eastOrders + " failed: disk full", phase: v2alpha1.OperationPhaseRunning},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			s := newStore(t, func(run, _ *v2alpha1.OperationTemplate) {
				run.Spec.Attach.Hook = &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}
			}, dispatchStep("save", tt.properties), wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: opoperation.RemoveStepType}})
			for _, o := range shippedStep(t, opoperation.RemoveStepType) {
				require.NoError(t, s.Client.Create(ctx, o))
			}
			require.NoError(t, s.Client.Create(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "east",
				Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate"}}}))
			// The orders are in east too, and the users are not.
			trackers := &v1beta1.ResourceTrackerList{}
			require.NoError(t, s.Client.List(ctx, trackers))
			for i := range trackers.Items {
				mr := *trackers.Items[i].Spec.ManagedResources[0].DeepCopy()
				mr.Cluster = "east"
				trackers.Items[i].Spec.ManagedResources = append(trackers.Items[i].Spec.ManagedResources, mr)
				require.NoError(t, s.Client.Update(ctx, &trackers.Items[i]))
			}
			app := s.deletes(t)
			op := opoperation.NewRemoval("run", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "store"}, v2alpha1.OperationRemoved{UID: app.UID, Namespace: "team",
				Application: &v2alpha1.OperationRemovedApplication{Clusters: []string{"east", "local"}}})
			op.Name, op.Spec.Invoker = "run", &v2alpha1.OperationInvoker{User: "KubeVela"}
			require.NoError(t, s.Client.Create(ctx, op))
			s.look(t, op, 1)
			var got []string
			for _, c := range s.children(t) {
				if c != "run" {
					got = append(got, c)
				}
			}
			require.Equal(t, tt.children, got, op.Status.Message)
			for _, c := range got {
				require.Equal(t, []string{map[bool]string{true: "east", false: "local"}[c == eastOrders]}, s.child(t, c).Spec.Clusters)
				if c == eastOrders {
					s.ends(t, c, v2alpha1.OperationPhaseFailed, "disk full")
				} else {
					s.ends(t, c, v2alpha1.OperationPhaseSucceeded, "")
				}
			}
			s.look(t, op, 2)
			require.Contains(t, stepOn(op, "save"), tt.after)
			require.Equal(t, tt.phase, op.Status.Phase, op.Status.Message)
			require.Equal(t, tt.phase == v2alpha1.OperationPhaseRunning, opoperation.Removing(op))
		})
	}
}
