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
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	authorizationv1 "k8s.io/api/authorization/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
)

// fleet is a hub whose SpokeClusters do as their blueprint's controller would have them.
type fleet struct {
	*testing.T
	*hub
	// broken are the clusters that do not get healthy on standard-v2.0.0.
	broken map[string]bool
	// denied are the clusters ann may not update.
	denied map[string]bool
}

const twoWaves = `{"blueprint":"standard","waves":[{"name":"canary","matchLabels":{"tier":"canary"}},{"name":"rest"}]}`

func newFleet(t *testing.T) *fleet {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableClusterInfrastructure, true)
	raw, err := os.ReadFile("../../../../../charts/vela-core/operation-templates/blueprint-rollout.yaml")
	require.NoError(t, err)
	raw = regexp.MustCompile(`(?m)^.*\{\{.*\}\}.*\n`).ReplaceAll(raw, nil)
	tmpl := &v2alpha1.OperationTemplate{}
	require.NoError(t, yaml.UnmarshalStrict(raw, tmpl))
	tmpl.Name, tmpl.Namespace = "run", "vela-system"
	objs := []client.Object{tmpl, &v1beta1.ClusterBlueprint{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "standard"}, Status: v1alpha1.PublishedStatus{LatestRevision: "standard-v2.0.0"}}}
	for _, v := range []string{"1.0.0", "2.0.0"} {
		objs = append(objs, &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "standard-v" + v}, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: v}})
	}
	objs = append(objs, &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "edge-v1.0.0"}, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "1.0.0"}})
	for _, s := range []string{"plan-blueprint-rollout", "roll-blueprint-wave", "undo-blueprint-rollout"} {
		objs = append(objs, shippedStep(t, s)...)
	}
	f := &fleet{T: t, hub: newHub(t, objs...), broken: map[string]bool{}, denied: map[string]bool{}}
	f.Client = interceptor.NewClient(f.Client.(client.WithWatch), interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
		if sar, ok := o.(*authorizationv1.SubjectAccessReview); ok {
			sar.Status.Allowed = sar.Spec.User == "ann" && !f.denied[sar.Spec.ResourceAttributes.Name]
			return nil
		}
		return c.Create(ctx, o, opts...)
	}})
	f.prepare(t)
	for name, tier := range map[string]string{"c1": "canary", "p1": "prod", "p2": "prod"} {
		f.join(name, tier, "standard", "standard-v1.0.0")
	}
	f.join("other", "canary", "edge", "edge-v1.0.0")
	f.obey()
	return f
}

func (f *fleet) join(name, tier, blueprint, revision string) {
	f.Helper()
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name, UID: types.UID(name), Labels: map[string]string{"tier": tier}}}
	sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: blueprint}
	sc.Status.AssignedBlueprint = &v1beta1.BlueprintReference{Name: blueprint, Revision: revision}
	sc.Status.Connection = v1beta1.ConnectionStateConnected
	require.NoError(f, f.Client.Create(context.Background(), sc))
}

func (f *fleet) get(name string) *v1beta1.SpokeCluster {
	f.Helper()
	sc := &v1beta1.SpokeCluster{}
	require.NoError(f, f.Client.Get(context.Background(), client.ObjectKey{Namespace: "team", Name: name}, sc))
	return sc
}

func (f *fleet) change(name string, how func(sc *v1beta1.SpokeCluster)) {
	f.Helper()
	sc := f.get(name)
	how(sc)
	status := sc.Status.DeepCopy()
	require.NoError(f, f.Client.Update(context.Background(), sc))
	sc.Status = *status
	require.NoError(f, f.Client.Status().Update(context.Background(), sc))
}

// obey has every connected cluster sent what it is assigned.
func (f *fleet) obey() {
	f.Helper()
	var list v1beta1.SpokeClusterList
	require.NoError(f, f.List(context.Background(), &list))
	for i := range list.Items {
		if list.Items[i].Status.Connection != v1beta1.ConnectionStateConnected {
			continue
		}
		f.change(list.Items[i].Name, func(sc *v1beta1.SpokeCluster) {
			sc.Status.DispatchedRevision, sc.Status.Health = sc.Assigned(), &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
			if f.broken[sc.Name] && sc.Status.DispatchedRevision == "standard-v2.0.0" {
				sc.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing, Message: "plane network: component edge"}
			}
		})
	}
}

// late has the time of whatever was moved run out.
func (f *fleet) late() {
	f.Helper()
	for _, name := range []string{"c1", "p1", "p2"} {
		f.change(name, func(sc *v1beta1.SpokeCluster) {
			if r := sc.Status.Rollout; r != nil && r.MovedAt != nil {
				r.MovedAt = &metav1.Time{Time: r.MovedAt.Add(-time.Hour)}
			}
		})
	}
}

func (f *fleet) begin(name, params string) *v2alpha1.Operation {
	f.Helper()
	op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name, UID: types.UID(name)}, Spec: v2alpha1.OperationSpec{Template: "run", Clusters: []string{localCluster},
		Invoker: &v2alpha1.OperationInvoker{User: "ann"}, Parameters: &runtime.RawExtension{Raw: []byte(params)}}}
	require.NoError(f, f.Client.Create(context.Background(), op))
	return op
}

// until has op looked at, and the clusters obey, until it is over.
func (f *fleet) until(op *v2alpha1.Operation) {
	f.Helper()
	for i := 0; i < 20 && !op.IsTerminal(); i++ {
		f.look(f.T, op, 1)
		f.obey()
	}
	require.True(f, op.IsTerminal(), "%s %+v", op.Status.Message, op.Status.Workflows)
}

// on is the revision each cluster is to be on.
func (f *fleet) on() string {
	f.Helper()
	var out []string
	for _, name := range []string{"c1", "p1", "p2"} {
		out = append(out, strings.TrimSuffix(strings.TrimPrefix(f.get(name).Assigned(), "standard-v"), ".0.0"))
	}
	return strings.Join(out, " ")
}

// wavesOn is what a wave's pass of op says.
func wavesOn(op *v2alpha1.Operation, name string) string {
	for _, s := range op.Status.Workflows[0].Steps {
		for _, sub := range s.SubStepsStatus {
			if sub.Name == name {
				return sub.Message
			}
		}
	}
	return ""
}

func TestARolloutGoesAWaveAtATime(t *testing.T) {
	f := newFleet(t)
	op := f.begin("r", twoWaves)
	f.look(t, op, 4)
	require.Equal(t, "2 1 1", f.on(), "the second wave waits for the first to be healthy")
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)
	in := f.get("p1").Status.Rollout
	require.Equal(t, []string{"r", "rest", "standard-v1.0.0", "standard-v2.0.0"}, []string{in.Operation, in.Wave, in.From, in.To})
	require.Nil(t, in.MovedAt)
	f.until(op)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, "%s %+v", op.Status.Message, op.Status.Workflows)
	require.Equal(t, v1beta1.BlueprintReference{Name: "standard"}, *f.get("c1").Spec.BlueprintRef, "what it is written to follow is nobody's to change")
	require.Equal(t, "2 2 2", f.on())
	require.Contains(t, stepOn(op, "plan"), "3 clusters to move to standard-v2.0.0, in 2 waves")
	require.Equal(t, "edge-v1.0.0", f.get("other").Assigned(), "another blueprint is left alone")
	require.Nil(t, f.get("other").Status.Rollout)
	names := []string{}
	for _, s := range op.Status.Workflows[0].Steps[1].SubStepsStatus {
		names = append(names, s.Name)
	}
	require.Equal(t, []string{"roll-canary", "roll-rest"}, names, "a wave is known by its name")

	again := f.begin("again", twoWaves)
	f.until(again)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, again.Status.Phase, again.Status.Message)
	require.Contains(t, stepOn(again, "plan"), "0 clusters to move to standard-v2.0.0, in 0 waves; 3 are on it")
}

func TestAFailedWavePutsBackWhatWasMoved(t *testing.T) {
	f := newFleet(t)
	f.broken["p1"] = true
	op := f.begin("r", twoWaves)
	for i := 0; i < 5; i++ {
		f.look(t, op, 1)
		f.obey()
	}
	require.Equal(t, "2 2 2", f.on())
	require.Equal(t, v2alpha1.OperationPhaseRunning, op.Status.Phase, op.Status.Message)
	f.late()
	f.until(op)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase, op.Status.Message)
	require.Contains(t, op.Status.Message, "p1: after 10m0s it is not healthy: plane network: component edge")
	require.Equal(t, "1 1 1", f.on())
	require.Contains(t, stepOn(op, "undo"), "3 back on the revision they were on")
	require.True(t, f.get("c1").Status.Rollout.PutBack)
}

// The waves after one that fails are never moved.
func TestAFailedCanaryStopsThere(t *testing.T) {
	f := newFleet(t)
	f.broken["c1"] = true
	op := f.begin("r", twoWaves)
	for i := 0; i < 4; i++ {
		f.look(t, op, 1)
		f.obey()
	}
	f.late()
	f.until(op)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase, op.Status.Message)
	require.Equal(t, "1 1 1", f.on())
	require.Nil(t, f.get("p1").Status.Rollout.MovedAt)
	require.Contains(t, stepOn(op, "undo"), "1 back on the revision they were on")
}

// The cluster's own controller writes its status as soon as its revision changes, so the write after that one is often refused.
func TestARefusedWriteIsMadeAgain(t *testing.T) {
	f := newFleet(t)
	f.broken["c1"] = true
	refuse := map[bool]bool{false: true, true: true}
	f.Client = interceptor.NewClient(f.Client.(client.WithWatch), interceptor.Funcs{SubResourcePatch: func(ctx context.Context, c client.Client, sub string, o client.Object, p client.Patch, opts ...client.SubResourcePatchOption) error {
		if sc, ok := o.(*v1beta1.SpokeCluster); ok && sc.Status.Rollout != nil && sc.Status.Rollout.MovedAt != nil && refuse[sc.Status.Rollout.PutBack] {
			refuse[sc.Status.Rollout.PutBack] = false
			return kerrors.NewConflict(schema.GroupResource{Resource: "spokeclusters"}, o.GetName(), nil)
		}
		return c.SubResource(sub).Patch(ctx, o, p, opts...)
	}})
	op := f.begin("r", twoWaves)
	for i := 0; i < 5; i++ {
		f.look(t, op, 1)
		f.obey()
	}
	f.late()
	f.until(op)
	require.Equal(t, map[bool]bool{false: false, true: false}, refuse)
	require.Equal(t, "1 1 1", f.on())
	require.Contains(t, stepOn(op, "undo"), "1 back on the revision they were on")
}

// KubeVela was away while the time ran out, so what it last saw says nothing of how the cluster is.
func TestTimeRunsOutOnlyOnceLookedAt(t *testing.T) {
	f := newFleet(t)
	op := f.begin("r", twoWaves)
	f.look(t, op, 4)
	pulled := func(ago time.Duration) {
		f.change("c1", func(sc *v1beta1.SpokeCluster) {
			sc.Status.Rollout.MovedAt = &metav1.Time{Time: time.Now().Add(-11 * time.Minute)}
			sc.Status.DispatchedRevision = "standard-v2.0.0"
			sc.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing, LastPulledAt: &metav1.Time{Time: time.Now().Add(-ago)}}
		})
	}
	pulled(5 * time.Minute)
	f.look(t, op, 2)
	require.Equal(t, "2 1 1", f.on())
	require.Contains(t, wavesOn(op, "roll-canary"), "c1: it has not been looked at since its time ran out")
	pulled(0)
	f.look(t, op, 1)
	require.Contains(t, stepOn(op, "roll"), "c1: after 10m0s it is not healthy")
}

func TestAClusterThatLeavesIsPassedOver(t *testing.T) {
	f := newFleet(t)
	op := f.begin("r", twoWaves)
	f.look(t, op, 4)
	require.NoError(t, f.Client.Delete(context.Background(), f.get("p1")))
	// It joined again, which is another cluster to the rollout.
	require.NoError(t, f.Client.Delete(context.Background(), f.get("p2")))
	f.join("p2", "prod", "standard", "standard-v1.0.0")
	f.change("p2", func(sc *v1beta1.SpokeCluster) { sc.CreationTimestamp = metav1.Now() })
	f.until(op)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Contains(t, wavesOn(op, "roll-rest"), "detached meanwhile: p1, p2")
	require.Equal(t, "standard-v1.0.0", f.get("p2").Assigned())
}

// A controller from before status.rollout drops it when it writes the rest, which is not the cluster having left.
func TestAClusterThatLosesItsPlaceFails(t *testing.T) {
	f := newFleet(t)
	op := f.begin("r", twoWaves)
	f.look(t, op, 4)
	f.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.Rollout = nil })
	f.until(op)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase, op.Status.Message)
	require.Contains(t, op.Status.Message, "c1: its status.rollout was removed")
	require.Equal(t, "2 1 1", f.on(), "the waves after it are not moved")
}

func TestAClusterThatLosesItsConnectionFails(t *testing.T) {
	f := newFleet(t)
	op := f.begin("r", twoWaves)
	f.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Status.Connection = v1beta1.ConnectionStateDisconnected })
	f.look(t, op, 4)
	require.Contains(t, wavesOn(op, "roll-canary"), "c1: it is not connected")
	f.late()
	f.until(op)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase, op.Status.Message)
	require.Equal(t, "1 1 1", f.on())
	require.Contains(t, stepOn(op, "undo"), "not connected, and will catch up: c1")
}

func TestOneRolloutAtATime(t *testing.T) {
	f := newFleet(t)
	first := f.begin("first", `{"blueprint":"standard","waves":[{"name":"prod","matchLabels":{"tier":"prod"}}]}`)
	f.look(t, first, 4)
	second := f.begin("second", twoWaves)
	f.until(second)
	require.Equal(t, v2alpha1.OperationPhaseFailed, second.Status.Phase)
	require.Contains(t, second.Status.Message, "p1: it is in the rollout first; p2: it is in the rollout first")
	require.Nil(t, f.get("c1").Status.Rollout, "all of a plan, or none of it")
	require.Equal(t, "1 2 2", f.on())

	// Once the first is over, or gone, its clusters are free.
	f.until(first)
	third := f.begin("third", `{"blueprint":"standard","revision":"standard-v1.0.0"}`)
	f.look(t, third, 3)
	require.Equal(t, "third", f.get("p1").Status.Rollout.Operation)
	require.NoError(t, f.Client.Delete(context.Background(), third))
	f.look(t, third, 2)
	// Another by its name does not have what it had.
	again := f.begin("third", twoWaves)
	again.UID = "another"
	require.NoError(t, f.Client.Update(context.Background(), again))
	fourth := f.begin("fourth", twoWaves)
	f.until(fourth)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, fourth.Status.Phase, fourth.Status.Message)
}

func TestWhoMayRollOut(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(f *fleet, op *v2alpha1.Operation)
		want   string
	}{
		"may not update one of them": {func(f *fleet, _ *v2alpha1.Operation) { f.denied["p2"] = true }, "p2: ann may not update it"},
		"somebody else":              {func(_ *fleet, op *v2alpha1.Operation) { op.Spec.Invoker.User = "bob" }, "c1: bob may not update it"},
		"nobody on record":           {func(_ *fleet, op *v2alpha1.Operation) { op.Spec.Invoker = nil }, "names no invoker"},
		"no such revision": {func(_ *fleet, op *v2alpha1.Operation) {
			op.Spec.Parameters.Raw = []byte(`{"blueprint":"standard","revision":"edge-v1.0.0"}`)
		}, "ClusterBlueprint standard has no revision edge-v1.0.0"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFleet(t)
			op := &v2alpha1.Operation{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "r", UID: "r"}, Spec: v2alpha1.OperationSpec{Template: "run", Clusters: []string{localCluster},
				Invoker: &v2alpha1.OperationInvoker{User: "ann"}, Parameters: &runtime.RawExtension{Raw: []byte(twoWaves)}}}
			tc.change(f, op)
			require.NoError(t, f.Client.Create(context.Background(), op))
			f.until(op)
			require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
			require.Contains(t, op.Status.Message, tc.want)
			require.Equal(t, "1 1 1", f.on())
			require.Nil(t, f.get("c1").Status.Rollout)
		})
	}
}

// Whoever writes a template elsewhere could otherwise have an admin run it for them.
func TestOnlyASystemTemplateRollsOut(t *testing.T) {
	f := newFleet(t)
	tmpl := &v2alpha1.OperationTemplate{}
	require.NoError(t, f.Client.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "run"}, tmpl))
	theirs := &v2alpha1.OperationTemplate{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "run"}, Spec: tmpl.Spec}
	require.NoError(t, f.Client.Create(context.Background(), theirs))
	op := f.begin("r", twoWaves)
	f.until(op)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
	require.Contains(t, op.Status.Message, "only a template in vela-system")
}

func TestWaveLimits(t *testing.T) {
	f := newFleet(t)
	op := f.begin("r", `{"blueprint":"standard","waves":[{"name":"one","matchLabels":{"tier":"prod"},"maxClusters":1},{"name":"all"}]}`)
	f.look(t, op, 4)
	require.Equal(t, "1 2 1", f.on())
	f.until(op)
	require.Equal(t, "2 2 2", f.on())
}

// What somebody sets by hand meanwhile is theirs: the rollout fails, and leaves that cluster as they had it.
func TestAChangeByHandIsLeft(t *testing.T) {
	f := newFleet(t)
	op := f.begin("r", twoWaves)
	f.look(t, op, 4)
	f.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = "standard-v3.0.0" })
	f.until(op)
	require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
	require.Equal(t, "3 1 1", f.on())
	require.True(t, slices.ContainsFunc(op.Status.Workflows[0].Steps, func(s v2alpha1.OperationWorkflowStepStatus) bool {
		return s.Name == "undo" && strings.Contains(s.Message, "c1: somebody changed its blueprint meanwhile, so it is left as it is")
	}))
}

func TestAPinnedClusterIsPassedOver(t *testing.T) {
	f := newFleet(t)
	f.change("p1", func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = "standard-v1.0.0" })
	op := f.begin("r", twoWaves)
	f.until(op)
	require.Equal(t, v2alpha1.OperationPhaseSucceeded, op.Status.Phase, op.Status.Message)
	require.Equal(t, "2 1 2", f.on())
	require.Nil(t, f.get("p1").Status.Rollout)
	require.Contains(t, stepOn(op, "plan"), "2 clusters to move to standard-v2.0.0, in 2 waves; 1 passed over, since their blueprintRef names a revision")
}

// A cluster pinned meanwhile is no longer the rollout's to move, whichever of its two revisions it is pinned to.
func TestAClusterPinnedMeanwhileIsLeft(t *testing.T) {
	for _, to := range []string{"standard-v1.0.0", "standard-v2.0.0"} {
		t.Run(to, func(t *testing.T) {
			f := newFleet(t)
			op := f.begin("r", twoWaves)
			f.look(t, op, 4)
			f.change("c1", func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = to })
			f.until(op)
			require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase, op.Status.Message)
			require.Contains(t, op.Status.Message, "c1: somebody changed its blueprint meanwhile")
			require.Contains(t, stepOn(op, "undo"), "c1: somebody changed its blueprint meanwhile, so it is left as it is")
			require.Equal(t, to, f.get("c1").Assigned())
			require.Equal(t, "standard-v1.0.0", f.get("p1").Assigned())
		})
	}
}
