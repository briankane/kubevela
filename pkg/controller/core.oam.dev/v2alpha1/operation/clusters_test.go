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
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	coordinationv1 "k8s.io/api/coordination/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/kubevela/pkg/util/singleton"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// whereStep writes one ConfigMap named after the step and the cluster whose workflow it is in.
const whereStep = `
import "vela/kube"
apply: kube.#Apply & {$params: value: {
	apiVersion: "v1"
	kind: "ConfigMap"
	metadata: {name: "\(context.stepName)-\(context.cluster)", namespace: context.namespace}
}}
parameter: {}
`

// regions has shop in the clusters east and west, and a template of steps of types: "where" says it is idempotent,
// "once" does not. broken are the ConfigMaps that cannot be written, and why.
func regions(t *testing.T, change func(*v2alpha1.OperationTemplate), types ...string) (h *hub, broken map[string]error) {
	h = shopHub(t, change, types...)
	once := installed("vela-system", "once", whereStep)
	unsafeStep(once)
	for _, o := range append(installed("vela-system", "where", whereStep), once...) {
		require.NoError(t, h.Client.Create(context.Background(), o))
	}
	h.dispatch(t, "east", "west")
	broken = map[string]error{}
	h.Client = interceptor.NewClient(h.Client.(client.WithWatch), interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
		if err := broken[obj.GetName()]; err != nil {
			return err
		}
		return c.Create(ctx, obj, opts...)
	}})
	singleton.KubeClient.Set(h.Client)
	return h, broken
}

func failFast(tmpl *v2alpha1.OperationTemplate) {
	tmpl.Spec.OnClusterFailure = v2alpha1.OperationClusterFailureFailFast
}

func (h *hub) ordered(of ...string) []string {
	var out []string
	for _, w := range h.writes {
		if name := strings.TrimPrefix(w.what, "team/"); slices.Contains(of, name) {
			out = append(out, name)
		}
	}
	return out
}

func phases(op *v2alpha1.Operation) map[string]string {
	out := map[string]string{}
	for _, ws := range op.Status.Workflows {
		out[ws.Cluster] = string(ws.Phase)
	}
	return out
}

func (h *hub) leases(t *testing.T) map[string]string {
	t.Helper()
	leases, out := &coordinationv1.LeaseList{}, map[string]string{}
	require.NoError(t, h.Client.List(context.Background(), leases, client.InNamespace("team")))
	for _, l := range leases.Items {
		name, _, _ := strings.Cut(ptr.Deref(l.Spec.HolderIdentity, ""), "_")
		out[l.Labels[opoperation.LabelLeaseCluster]] = name
	}
	return out
}

var denied = kerrors.NewForbidden(v2alpha1.SchemeGroupVersion.WithResource("x").GroupResource(), "x", nil)

func TestAnOperationRunsInEachCluster(t *testing.T) {
	h, _ := regions(t, nil, "where", "where")
	op := h.start(t, "first", "west", "east")
	h.look(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, "west", op.Status.Workflows[0].Cluster, "in the order asked for")
	require.Equal(t, map[string]string{"west": "succeeded", "east": "succeeded"}, phases(op))
	require.ElementsMatch(t, []string{"stepa-west", "stepb-west", "stepa-east", "stepb-east"}, h.ordered("stepa-west", "stepb-west", "stepa-east", "stepb-east"))
	require.NotEqual(t, op.Status.Workflows[0].ContextBackend.Name, op.Status.Workflows[1].ContextBackend.Name)
	require.Empty(t, h.leases(t))
}

func TestAFailureInOneClusterLeavesTheOthers(t *testing.T) {
	h, broken := regions(t, nil, "once", "once")
	broken["stepa-east"] = denied
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
	require.Equal(t, "failed in east; succeeded in west", op.Status.Message)
	require.Equal(t, map[string]string{"east": "failed", "west": "succeeded"}, phases(op))

	delete(broken, "stepa-east")
	h.request(t, op, "ann", v2alpha1.OperationActionRestart, false)
	h.look(t, op, 1)
	require.Contains(t, lastAttempt(op).Refused, "it has Succeeded in west")
	require.Contains(t, lastAttempt(op).Refused, "stepa (east, west), stepb (west)")

	one := func(force bool) {
		now := metav1.Now().Rfc3339Copy()
		op.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Cluster: "east", By: "ann", Time: &now, Force: force}
		require.NoError(t, h.Client.Status().Update(context.Background(), op))
		h.look(t, op, 5)
	}
	one(false)
	require.Contains(t, lastAttempt(op).Refused, "this runs stepa (east) again")
	was := op.Status.Workflows[1].DeepCopy()
	one(true)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Empty(t, op.Status.Message)
	require.Equal(t, "east", lastAttempt(op).Cluster)
	require.Equal(t, *was, op.Status.Workflows[1], "west is as it was")
	require.Equal(t, 1, h.wrote("stepa-west"))
}

// spokes has a SpokeCluster for each of connections, by name, in the state given.
func (h *hub) spokes(t *testing.T, connections map[string]v1beta1.ConnectionState) {
	t.Helper()
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableClusterInfrastructure, true)
	for name, state := range connections {
		sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
		require.NoError(t, h.Client.Create(context.Background(), sc))
		sc.Status.Connection = state
		require.NoError(t, h.Client.Status().Update(context.Background(), sc))
	}
}

func TestADisconnectedClusterDoesNotHoldUpTheOthers(t *testing.T) {
	down := map[string]v1beta1.ConnectionState{"east": v1beta1.ConnectionStateDisconnected, "west": v1beta1.ConnectionStateConnected}
	names := []string{"stepa-east", "stepa-west"}

	h, _ := regions(t, nil, "where")
	h.spokes(t, down)
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 4)
	require.Equal(t, "failed in east; succeeded in west", op.Status.Message)
	require.Equal(t, "not run, since the cluster is disconnected", op.Status.Workflows[0].Message)
	require.Equal(t, []string{"stepa-west"}, h.ordered(names...), "nothing is tried in east")

	h, _ = regions(t, failFast, "where")
	h.spokes(t, down)
	op = h.start(t, "first", "east", "west")
	h.look(t, op, 4)
	require.Equal(t, map[string]string{"east": "failed", "west": "terminated"}, phases(op))
	require.Empty(t, h.ordered(names...))

	h, _ = regions(t, nil, "where")
	h.spokes(t, down)
	op = h.start(t, "first", "east")
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "alone it is tried, as an Operation may be what repairs it")

	h, _ = regions(t, nil, "where")
	h.spokes(t, map[string]v1beta1.ConnectionState{"east": v1beta1.ConnectionStateUnknown})
	op = h.start(t, "first", "east", "west")
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "a cluster nobody knows to be down is tried: %s", op.Status.Message)
}

func TestAClusterThatDisconnectsMidRunIsTriedStill(t *testing.T) {
	h, _ := regions(t, approvedBefore("stepb"), "where", "once")
	h.spokes(t, map[string]v1beta1.ConnectionState{"east": v1beta1.ConnectionStateConnected})
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	sc := &v1beta1.SpokeCluster{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "east"}, sc))
	sc.Status.Connection = v1beta1.ConnectionStateDisconnected
	require.NoError(t, h.Client.Status().Update(context.Background(), sc))
	h.look(t, op, 2)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, op.Status.Message)
}

func TestFailFastRunsOneClusterAtATime(t *testing.T) {
	h, broken := regions(t, failFast, "where", "where")
	names := []string{"stepa-west", "stepb-west", "stepa-east", "stepb-east"}
	op := h.start(t, "first", "west", "east")
	h.look(t, op, 6)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, names, h.ordered(names...))

	h, broken = regions(t, failFast, "once", "once")
	broken["stepb-west"] = denied
	op = h.start(t, "first", "west", "east")
	h.look(t, op, 6)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
	require.Equal(t, "failed in west; stopped in east", op.Status.Message)
	require.Equal(t, map[string]string{"west": "failed", "east": "terminated"}, phases(op))
	require.Equal(t, "not run, since it failed in west", op.Status.Workflows[1].Message)
	require.Equal(t, []string{"stepa-west"}, h.ordered(names...))
}

func TestFailFastWaitsForApprovalOfTheClusterItIsAt(t *testing.T) {
	h, _ := regions(t, func(tmpl *v2alpha1.OperationTemplate) {
		failFast(tmpl)
		approvedBefore("stepb")(tmpl)
	}, "where", "once")
	op := h.start(t, "first", "west", "east")
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, "nothing else can go on")
	require.Equal(t, []v2alpha1.OperationStepRef{{Cluster: "west", Step: "stepb"}}, op.Status.Approval.WaitingFor)
	h.request(t, op, "bob", v2alpha1.OperationActionApprove, false)
	h.look(t, op, 6)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Len(t, op.Status.Approval.Approvals, 1)
}

func TestOneApprovalIsForEveryCluster(t *testing.T) {
	h, _ := regions(t, approvedBefore("stepb"), "where", "once")
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	require.Equal(t, "waiting for 1 approval before stepb (east, west)", op.Status.Message)
	require.Empty(t, h.ordered("stepb-east", "stepb-west"))
	h.request(t, op, "bob", v2alpha1.OperationActionApprove, false)
	h.look(t, op, 4)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, []string{"stepb-east", "stepb-west"}, h.ordered("stepb-east", "stepb-west"))
}

func TestATargetIsTakenInEveryClusterBeforeTheFirstStep(t *testing.T) {
	h, _ := regions(t, approvedBefore("stepb"), "where", "once")
	west := h.start(t, "west-only", "west")
	h.look(t, west, 3)
	both := h.start(t, "both", "west", "east")
	h.look(t, both, 3)
	require.Equal(t, v2alpha1.OperationPhasePending, both.Status.Phase)
	require.Equal(t, "waiting for operation west-only, which has the same target in cluster west", both.Status.Message)
	require.Empty(t, both.Status.Workflows)
	require.Zero(t, h.wrote("stepa-east"), "nor in the cluster that is free")
	require.Equal(t, map[string]string{"east": "both", "west": "west-only"}, h.leases(t))

	east := h.start(t, "east-only", "east")
	h.look(t, east, 2)
	require.Contains(t, east.Status.Message, "waiting for operation both")
	h.request(t, both, "ann", v2alpha1.OperationActionTerminate, false)
	h.look(t, both, 2)
	require.Equal(t, map[string]string{"west": "west-only"}, h.leases(t), "one that never started gives up what it had")
	h.look(t, east, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, east.Status.Phase, east.Status.Message)
}

// away has writes to cluster answered as when it cannot be reached, while is says so.
func (h *hub) away(cluster string, is *bool) {
	h.Client = interceptor.NewClient(h.Client.(client.WithWatch), interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
		if *is && strings.HasSuffix(obj.GetName(), "-"+cluster) {
			return kerrors.NewServiceUnavailable("no route to " + cluster)
		}
		return c.Create(ctx, obj, opts...)
	}})
	singleton.KubeClient.Set(h.Client)
}

func TestAClusterOutOfReachHoldsUpNoOther(t *testing.T) {
	h, _ := regions(t, nil, "where")
	is := true
	h.away("east", &is)
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 2)
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)
	require.Equal(t, "succeeded", phases(op)["west"])
	require.Equal(t, map[string]string{"east": "first", "west": "first"}, h.leases(t))
	is = false
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, 1, h.wrote("stepa-west"))
}

func TestAClusterTheTargetLeavesFailsAlone(t *testing.T) {
	h, _ := regions(t, approvedBefore("stepb"), "where", "once")
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	h.dispatch(t, "west")
	h.look(t, op, 1)
	require.Equal(t, "failed", phases(op)["east"])
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase, "west still waits")
	require.Equal(t, "application shop is not in cluster east any more", op.Status.Workflows[0].Message)
	require.Equal(t, []v2alpha1.OperationStepRef{{Cluster: "west", Step: "stepb"}}, op.Status.Approval.WaitingFor)
	h.request(t, op, "bob", v2alpha1.OperationActionApprove, false)
	h.look(t, op, 3)
	require.Equal(t, "failed in east; succeeded in west", op.Status.Message)
	require.Zero(t, h.wrote("stepb-east"))
}

func TestAStopInOneClusterIsInDoubtThereOnly(t *testing.T) {
	h, _ := regions(t, nil, "once")
	op := h.start(t, "first", "east", "west")
	h.stopOn(t, op, "stepa-west")
	h.look(t, op, 2)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	require.Equal(t, []v2alpha1.OperationStepRef{{Cluster: "west", Step: "stepa"}}, op.Status.Starting)
	require.Contains(t, op.Status.Message, "stopped while stepa (west) ran")
	require.Equal(t, "succeeded", phases(op)["east"], "what east did was on record before west began")
	h.request(t, op, "ann", v2alpha1.OperationActionResume, false)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, 1, h.wrote("stepa-east"))
}

func TestARequestComesBeforeTheNextCluster(t *testing.T) {
	h, _ := regions(t, nil, "where")
	asked := false
	inner := h.Client.(client.WithWatch)
	h.Client = interceptor.NewClient(inner, interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
		if obj.GetName() == "stepa-east" {
			asked = true
			op := &v2alpha1.Operation{}
			require.NoError(t, c.Get(ctx, client.ObjectKey{Namespace: "team", Name: "first"}, op))
			now := metav1.Now().Rfc3339Copy()
			op.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate, By: "ann", Time: &now}
			require.NoError(t, c.Status().Update(ctx, op))
		}
		return c.Create(ctx, obj, opts...)
	}})
	singleton.KubeClient.Set(h.Client)
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 3)
	require.True(t, asked)
	require.Equal(t, v2alpha1.OperationPhaseCancelled, op.Status.Phase)
	require.Equal(t, map[string]string{"east": "succeeded", "west": "terminated"}, phases(op))
	require.Zero(t, h.wrote("stepa-west"))
}

func TestARestartInOneClusterWaitsForThatOneOnly(t *testing.T) {
	h, broken := regions(t, nil, "where", "once")
	broken["stepb-east"] = denied
	op := h.start(t, "first", "east", "west")
	h.look(t, op, 5)
	require.Equal(t, "failed in east; succeeded in west", op.Status.Message)
	delete(broken, "stepb-east")

	tmpl := &v2alpha1.OperationTemplate{}
	require.NoError(t, h.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "run"}, tmpl))
	approvedBefore("")(tmpl)
	require.NoError(t, h.Client.Update(context.Background(), tmpl))
	other := h.start(t, "other", "west")
	h.look(t, other, 3)
	require.Equal(t, map[string]string{"west": "other"}, h.leases(t))
	now := metav1.Now().Rfc3339Copy()
	op.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Cluster: "east", By: "ann", Time: &now, Force: true}
	require.NoError(t, h.Client.Status().Update(context.Background(), op))
	h.look(t, op, 5)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, map[string]string{"west": "other"}, h.leases(t))
}

func TestFailFastIsSuspendedWithTheClusterItIsAt(t *testing.T) {
	h, _ := regions(t, failFast, "suspend", "where")
	op := h.start(t, "first", "west", "east")
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	require.Equal(t, map[string]string{"west": "suspending", "east": ""}, phases(op))
	h.request(t, op, "ann", v2alpha1.OperationActionResume, false)
	h.look(t, op, 3)
	require.Equal(t, map[string]string{"west": "succeeded", "east": "suspending"}, phases(op), "each cluster has its own pause")
	require.Equal(t, v2alpha1.OperationPhaseSuspended, op.Status.Phase)
	h.request(t, op, "ann", v2alpha1.OperationActionResume, false)
	h.look(t, op, 3)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
}
