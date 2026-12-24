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
	for name, tc := range map[string]struct {
		after []string
		phase v2alpha1.OperationPhase
		says  string
	}{
		"that run before it goes":   {nil, v2alpha1.OperationPhaseSucceeded, ""},
		"but not those that follow": {[]string{"after"}, v2alpha1.OperationPhaseFailed, "step type note: DefinitionRevision vela-system/note-v1, which the Operation started with, is gone"},
	} {
		t.Run(name, func(t *testing.T) {
			h, op, app := addonHub(t, tc.after...)
			h.look(t, op, 3)
			require.True(t, opoperation.Removing(op))
			for _, o := range installed("vela-system", "note", "") {
				require.NoError(t, h.Client.Delete(ctx, o))
			}
			require.NoError(t, h.Client.Delete(ctx, app))
			h.look(t, op, 3)
			require.Equal(t, tc.phase, op.Status.Phase, op.Status.Message)
			require.Contains(t, op.Status.Message, tc.says)
			require.Nil(t, noted(t, h, "after"))
		})
	}
}
