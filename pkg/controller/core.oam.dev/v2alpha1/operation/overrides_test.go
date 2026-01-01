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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/kubevela/workflow/pkg/cue/process"
	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

const readStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "read-\(context.cluster)", namespace: context.namespace}
	data: {
		live: context.output.metadata.name
		size: context.componentParams.size
	}
}}
parameter: {}
`

func policy(name, typ, properties string) v1beta1.AppPolicy {
	return v1beta1.AppPolicy{Name: name, Type: typ, Properties: &runtime.RawExtension{Raw: []byte(properties)}}
}

func deploying(name, properties string) wfv1alpha1.WorkflowStep {
	return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "deploy", Properties: &runtime.RawExtension{Raw: []byte(properties)}}}
}

// disks is a hub whose Application store has component media in clusters, as change leaves it. The object of a size is
// called media-<size>, and live are those there.
func disks(t *testing.T, change func(*v1beta1.Application), live map[string]string) *hub {
	t.Helper()
	disk := &v1beta1.ComponentDefinition{TypeMeta: metav1.TypeMeta{APIVersion: "core.oam.dev/v1beta1", Kind: "ComponentDefinition"}, ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "disk"}}
	disk.Spec.Workload = common.WorkloadTypeDescriptor{Definition: common.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}}
	disk.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: `output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "media-\(parameter.size)"}
parameter: size: string`}}
	tmpl := hubTemplate("read")
	tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeComponent
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "store"}}
	app.Spec.Components = []common.ApplicationComponent{{Name: "media", Type: "disk", Properties: &runtime.RawExtension{Raw: []byte(`{"size":"small"}`)}}}
	change(app)
	tracked := appkeeper.NewAppResourceTracker(app)
	rt, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeRoot)
	require.NoError(t, err)
	rt.SetLabels(tracked.TrackerLabels())
	objs := append([]client.Object{tmpl, disk, app, rt}, installed("vela-system", "read", readStep)...)
	objs = append(objs, shippedStep(t, "deploy")...)
	made := map[string]bool{}
	for cluster, name := range live {
		mr := v1beta1.ManagedResource{OAMObjectReference: common.OAMObjectReference{Component: "media"}}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Cluster = "v1", "ConfigMap", "team", name, cluster
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, mr)
		if !made[name] {
			objs = append(objs, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name}})
			made[name] = true
		}
		objs = append(objs, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: cluster,
			Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate", clustercommon.LabelKeyClusterEndpointType: "Const"}}})
	}
	h := newHub(t, objs...)
	h.prepare(t)
	return h
}

// reads runs an Operation on media in each of clusters, and is what its step read there: the object, and the size.
func (h *hub) reads(t *testing.T, clusters ...string) map[string][2]string {
	t.Helper()
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "look", UID: "u"}, Spec: v2alpha1.OperationSpec{
		Template: "run", Invoker: &v2alpha1.OperationInvoker{User: "ann"}, Clusters: clusters,
		Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "store", Name: "media"}}}
	require.NoError(t, h.Client.Create(context.Background(), op))
	h.look(t, op, 6)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %+v", op.Status.Message, op.Status.Workflows)
	out := map[string][2]string{}
	for _, c := range clusters {
		cm := &corev1.ConfigMap{}
		require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: "read-" + c}, cm))
		out[c] = [2]string{cm.Data["live"], cm.Data["size"]}
	}
	return out
}

func TestAStepReadsTheComponentAsItsClusterHasIt(t *testing.T) {
	large := policy("large", "override", `{"components":[{"name":"media","properties":{"size":"large"}}]}`)
	east, west := policy("east", "topology", `{"clusters":["east"]}`), policy("west", "topology", `{"clusters":["west"]}`)
	both := policy("both", "topology", `{"clusters":["east","west"]}`)
	small, big := [2]string{"media-small", "small"}, [2]string{"media-large", "large"}
	steps := func(ss ...wfv1alpha1.WorkflowStep) *v1beta1.Workflow { return &v1beta1.Workflow{Steps: ss} }

	for name, tc := range map[string]struct {
		policies   []v1beta1.AppPolicy
		workflow   *v1beta1.Workflow
		skipped    string
		in         string
		east, west [2]string
	}{
		"no override": {[]v1beta1.AppPolicy{both}, nil, "", "", small, small},
		"one the workflow KubeVela writes applies everywhere": {[]v1beta1.AppPolicy{both, large}, nil, "", "", big, big},
		"in the cluster of its deploy step": {[]v1beta1.AppPolicy{east, west, large},
			steps(deploying("e", `{"policies":["east"]}`), deploying("w", `{"policies":["west","large"]}`)), "", "", small, big},
		"in a step group": {[]v1beta1.AppPolicy{east, west, large},
			steps(wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "all", Type: "step-group"}, SubSteps: []wfv1alpha1.WorkflowStepBase{
				deploying("e", `{"policies":["east"]}`).WorkflowStepBase, deploying("w", `{"policies":["west","large"]}`).WorkflowStepBase}}), "", "", small, big},
		"the last step to deploy there says": {[]v1beta1.AppPolicy{both, west, large},
			steps(deploying("all", `{"policies":["both","large"]}`), deploying("w", `{"policies":["west"]}`)), "", "", big, small},
		"a step that was skipped does not": {[]v1beta1.AppPolicy{both, west, large},
			steps(deploying("all", `{"policies":["both"]}`), deploying("w", `{"policies":["west","large"]}`)), "w", "store-v1", small, small},
		"nor one skipped in its step group": {[]v1beta1.AppPolicy{east, west, large},
			steps(wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "all", Type: "step-group"}, SubSteps: []wfv1alpha1.WorkflowStepBase{
				deploying("e", `{"policies":["east"]}`).WorkflowStepBase, deploying("w", `{"policies":["west","large"]}`).WorkflowStepBase}}), "all/w", "store-v1", small, small},
		"nor one in a step group that was skipped": {[]v1beta1.AppPolicy{east, west, large},
			steps(wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "all", Type: "step-group"}, SubSteps: []wfv1alpha1.WorkflowStepBase{
				deploying("e", `{"policies":["east"]}`).WorkflowStepBase, deploying("w", `{"policies":["west","large"]}`).WorkflowStepBase}}), "all", "store-v1", small, small},
		"but for one skipped in another revision": {[]v1beta1.AppPolicy{both, west, large},
			steps(deploying("all", `{"policies":["both"]}`), deploying("w", `{"policies":["west","large"]}`)), "w", "store-v2", small, big},
		"nor one whose override leaves the component out": {[]v1beta1.AppPolicy{both, west, policy("none", "override", `{"selector":["other"]}`), large},
			steps(deploying("all", `{"policies":["both","large"]}`), deploying("w", `{"policies":["west","none"]}`)), "", "", big, big},
	} {
		t.Run(name, func(t *testing.T) {
			h := disks(t, func(app *v1beta1.Application) {
				app.Spec.Policies, app.Spec.Workflow = tc.policies, tc.workflow
				if tc.skipped != "" {
					skip := workflowv1alpha1.StepStatus{Name: tc.skipped, Phase: workflowv1alpha1.WorkflowStepPhaseSkipped}
					ran := workflowv1alpha1.WorkflowStepStatus{StepStatus: skip}
					if group, sub, ok := strings.Cut(tc.skipped, "/"); ok {
						skip.Name = sub
						ran = workflowv1alpha1.WorkflowStepStatus{StepStatus: workflowv1alpha1.StepStatus{Name: group}, SubStepsStatus: []workflowv1alpha1.StepStatus{skip}}
					}
					app.Status.Workflow = &common.WorkflowStatus{AppRevision: tc.in, Steps: []workflowv1alpha1.WorkflowStepStatus{ran}}
				}
			}, map[string]string{"east": tc.east[0], "west": tc.west[0]})
			require.Equal(t, map[string][2]string{"east": tc.east, "west": tc.west}, h.reads(t, "east", "west"))
		})
	}
}

func TestAStepReadsTheTypeAndTraitsAnOverrideGives(t *testing.T) {
	to := policy("to", "override", `{"components":[{"name":"media","type":"tape","properties":{"size":"huge"},"traits":[{"type":"label"}]}]}`)
	h := disks(t, func(app *v1beta1.Application) {
		app.Spec.Policies = []v1beta1.AppPolicy{policy("both", "topology", `{"clusters":["east"]}`), to}
	}, map[string]string{"east": "tape-huge"})
	tape := &v1beta1.ComponentDefinition{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "disk"}, tape))
	tape.Name, tape.ResourceVersion = "tape", ""
	tape.Spec.Schematic.CUE.Template = `output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "tape-\(parameter.size)"}
parameter: size: string`
	require.NoError(t, h.Client.Create(context.Background(), tape))
	label := &v1beta1.TraitDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "label"}}
	label.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: `outputs: tag: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "tag"}
parameter: {}`}}
	require.NoError(t, h.Client.Create(context.Background(), label))
	require.NoError(t, h.Client.Create(context.Background(), &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "tag"}}))
	rts := &v1beta1.ResourceTrackerList{}
	require.NoError(t, h.Client.List(context.Background(), rts))
	mr := rts.Items[0].Spec.ManagedResources[0]
	mr.Name, mr.Trait = "tag", "label"
	rts.Items[0].Spec.ManagedResources = append(rts.Items[0].Spec.ManagedResources, mr)
	require.NoError(t, h.Client.Update(context.Background(), &rts.Items[0]))

	pCtx, err := h.contextIn(t, h.Client, "east")
	require.NoError(t, err)
	require.Equal(t, "tape", pCtx.GetData("componentType"))
	require.Equal(t, map[string]interface{}{"size": "huge"}, pCtx.GetData("componentParams"))
	require.Contains(t, pCtx.GetData("outputs"), "tag")
}

func TestAClusterThatCannotBeLookedUpIsWaitedFor(t *testing.T) {
	h := disks(t, func(app *v1beta1.Application) {
		app.Spec.Policies = []v1beta1.AppPolicy{policy("both", "topology", `{"clusters":["east"]}`), policy("large", "override", `{"components":[{"name":"media","properties":{"size":"large"}}]}`)}
	}, map[string]string{"east": "media-large"})
	_, err := h.contextIn(t, interceptor.NewClient(h.Client.(client.WithWatch), interceptor.Funcs{Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
		if key.Name == "east" {
			return kerrors.NewServiceUnavailable("no answer")
		}
		return c.Get(ctx, key, obj, opts...)
	}}), "east")
	require.ErrorContains(t, err, "find what component media is in cluster east")
	require.True(t, opoperation.Passing(err), "%v", err)
}

// contextIn is what the steps of an Operation on media read in cluster, looked up with c.
func (h *hub) contextIn(t *testing.T, c client.Client, cluster string) (process.Context, error) {
	t.Helper()
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "look"}, Spec: v2alpha1.OperationSpec{
		Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "store", Name: "media"}}}
	op.Status.Template = &v2alpha1.OperationTemplateSnapshot{Spec: v2alpha1.OperationTemplateSpec{Attach: v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeComponent}}}
	op.Status.StartTime = metav1.Now()
	target, err := (&Reconciler{Client: c, APIReader: c}).resolveTarget(context.Background(), op, &op.Status.Template.Spec)
	require.NoError(t, err)
	return buildProcessContext(context.Background(), op, &v2alpha1.OperationWorkflowStatus{Cluster: cluster, Namespace: "team"}, target)
}
