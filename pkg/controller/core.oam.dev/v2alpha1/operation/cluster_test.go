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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/kubevela/pkg/util/singleton"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

const tellClusterStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "\(context.name)-\(context.stepName)", namespace: "vela-system"}
	data: {of: "\(context.spokeCluster.name) \(context.spokeCluster.blueprint.version)", in: context.cluster, read: parameter.read}
}}
parameter: read: string
`

// clusterHub has the SpokeCluster east in namespace team, and a template against clusters that waits for approval between
// its two steps, each of which notes what it reads of the cluster.
func clusterHub(t *testing.T) (*hub, *v1beta1.SpokeCluster) {
	t.Helper()
	tmpl := hubTemplate()
	approvedBefore("after")(tmpl)
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster}
	for _, name := range []string{"before", "after"} {
		tmpl.Spec.Workflow.Steps = append(tmpl.Spec.Workflow.Steps, wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "tell",
			Properties: &runtime.RawExtension{Raw: []byte(`{"read":"$(context.spokeCluster.planes.network.outputs.vpc)"}`)}}})
	}
	h := newHub(t, append(installed("vela-system", "tell", tellClusterStep), tmpl)...)
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "east"}}
	require.NoError(t, h.Client.Create(context.Background(), sc))
	h.prepare(t)
	h.output(t, sc, "vpc-1")
	return h, sc
}

// output has the network plane of sc say vpc.
func (h *hub) output(t *testing.T, sc *v1beta1.SpokeCluster, vpc string) {
	t.Helper()
	sc.Status.DispatchedRevision = "base-v1.2.0"
	sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "network", Outputs: map[string]string{"vpc": vpc}}}
	require.NoError(t, h.Client.Status().Update(context.Background(), sc))
}

func (h *hub) against(t *testing.T, name, cluster string) *v2alpha1.Operation {
	t.Helper()
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name, UID: types.UID("uid-" + name)},
		Spec: v2alpha1.OperationSpec{Template: "run", Invoker: &v2alpha1.OperationInvoker{User: "ann"}, Clusters: []string{cluster},
			Target: &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: cluster}}}
	require.NoError(t, h.Client.Create(context.Background(), op))
	return op
}

func TestAnOperationReadsTheClusterItIsAgainst(t *testing.T) {
	h, sc := clusterHub(t)
	first, second := h.against(t, "first", "east"), h.against(t, "second", "east")
	h.look(t, first, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, first.Status.Phase, first.Status.Message)
	require.Equal(t, map[string]string{"of": "east 1.2.0", "in": "east", "read": "vpc-1"}, noted(t, h, "first-before"))

	h.look(t, second, 3)
	require.Equal(t, v2alpha1.OperationPhasePending, second.Status.Phase)
	require.Equal(t, &v2alpha1.OperationWaitsFor{Operation: "first", Cluster: "east"}, second.Status.WaitsFor)
	require.Nil(t, noted(t, h, "second-before"))

	h.output(t, sc, "vpc-2")
	h.request(t, first, "bob", v2alpha1.OperationActionApprove, false)
	h.look(t, first, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, first.Status.Phase, first.Status.Message)
	require.Equal(t, "vpc-2", noted(t, h, "first-after")["read"], "each step reads the cluster as it is then")

	h.look(t, second, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, second.Status.Phase, second.Status.Message)
	require.Equal(t, "vpc-2", noted(t, h, "second-before")["read"])
}

func TestARunFailsWhereItsClusterGoes(t *testing.T) {
	h, sc := clusterHub(t)
	op := h.against(t, "first", "east")
	h.look(t, op, 3)
	require.NoError(t, h.Client.Delete(context.Background(), sc))
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKeyFromObject(op), op))
	h.request(t, op, "bob", v2alpha1.OperationActionApprove, false)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase, op.Status.Message)
	require.Contains(t, op.Status.Message, "no SpokeCluster east in team")
	require.Nil(t, noted(t, h, "first-after"))
}

func TestAStepSeesWhatTheOneBeforeItDidToTheCluster(t *testing.T) {
	ctx := context.Background()
	h, sc := clusterHub(t)
	tmpl := &v2alpha1.OperationTemplate{}
	require.NoError(t, h.Client.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: "run"}, tmpl))
	tmpl.Spec.Approval = nil
	require.NoError(t, h.Client.Update(ctx, tmpl))
	h.Client = interceptor.NewClient(h.Client.(client.WithWatch), interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
		if obj.GetName() == "first-before" {
			sc.Status.Planes[0].Outputs["vpc"] = "vpc-2"
			require.NoError(t, c.Status().Update(ctx, sc))
		}
		return c.Create(ctx, obj, opts...)
	}})
	singleton.KubeClient.Set(h.Client)
	op := h.against(t, "first", "east")
	h.look(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, "vpc-1", noted(t, h, "first-before")["read"])
	require.Equal(t, "vpc-2", noted(t, h, "first-after")["read"])
}

// A step after the cluster is gone runs in the hub, and reads of the cluster what one before it did.
func TestAClustersRemovalOutlivesIt(t *testing.T) {
	ctx := context.Background()
	tmpl := hubTemplate()
	tmpl.Spec.Attach = v2alpha1.OperationAttach{Scope: v2alpha1.OperationAttachScopeCluster, Hook: &v2alpha1.OperationHook{Remove: &v2alpha1.OperationRemoval{}}}
	say := func(name string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "tell",
			Properties: &runtime.RawExtension{Raw: []byte(`{"read":"$(context.spokeCluster.planes.network.outputs.vpc) $(context.removal.destroyed)"}`)}}}
	}
	tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{say("before"),
		{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "remove", Type: opoperation.RemoveStepType}}, say("after")}
	h := newHub(t, append(append(installed("vela-system", "tell", tellClusterStep), tmpl), shippedStep(t, opoperation.RemoveStepType)...)...)
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "east", UID: "live"}}
	require.NoError(t, h.Client.Create(ctx, sc))
	h.prepare(t)
	h.output(t, sc, "vpc-now")
	op := opoperation.NewRemoval("run", v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: "east"}, v2alpha1.OperationRemoved{UID: "live", Namespace: "team",
		Cluster: &v2alpha1.OperationRemovedCluster{Destroyed: true, OperationCluster: v2alpha1.OperationCluster{Blueprint: &v2alpha1.OperationClusterBlueprint{Name: "base", Version: "1.1.0"},
			PlaneOutputs: map[string]map[string]string{"network": {"vpc": "vpc-then"}}}}})
	op.Name, op.UID, op.Spec.Invoker = "bye", "u", &v2alpha1.OperationInvoker{User: "KubeVela"}
	require.NoError(t, h.Client.Create(ctx, op))

	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)
	read := map[string]string{"of": "east 1.1.0", "in": "east", "read": "vpc-then true"}
	require.Equal(t, read, noted(t, h, "bye-before"))
	require.True(t, opoperation.RemovalLetGo(op), "which is how the blueprint controller knows to let it go")
	require.Contains(t, stepOn(op, "remove"), "waits for Cluster east to go")
	require.Nil(t, noted(t, h, "bye-after"))

	require.NoError(t, h.Client.Delete(ctx, sc))
	h.look(t, op, 2)
	require.Equal(t, read, noted(t, h, "bye-after"))
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}
