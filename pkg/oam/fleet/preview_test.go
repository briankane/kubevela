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

package fleet

import (
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func preview(t *testing.T, cli client.Client, targets ...v1beta1.ClusterRolloutTarget) (*Preview, error) {
	t.Helper()
	f, err := Load(ctx, cli, ns)
	require.NoError(t, err)
	return f.Preview(ctx, cli, ns, targets)
}

func TestWhatARolloutWouldDo(t *testing.T) {
	made := func(name, on string, change func(*v1beta1.SpokeCluster)) *v1beta1.SpokeCluster {
		sc := cluster(name, "gpu", on)
		sc.Spec.Mode = v1beta1.SpokeClusterModeProvision
		sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "nodes", Stage: v1beta1.ClusterPlaneProvision, Revision: "nodes-v1.0.0", Phase: v1beta1.SpokePlaneHealthy}}
		if change != nil {
			change(sc)
		}
		return sc
	}
	in := func(pool string) func(*v1beta1.SpokeCluster) {
		return func(sc *v1beta1.SpokeCluster) {
			sc.OwnerReferences = []metav1.OwnerReference{{APIVersion: "core.oam.dev/v1beta1", Kind: PoolKind, Name: pool, UID: named(pool).UID, Controller: ptr.To(true)}}
		}
	}
	pool := func(name string, how v1beta1.ClusterPoolUpdateStrategyType) *v1beta1.ClusterPool {
		return &v1beta1.ClusterPool{ObjectMeta: named(name), Spec: v1beta1.ClusterPoolSpec{UpdateStrategy: &v1beta1.ClusterPoolUpdateStrategy{Type: how}}}
	}
	nodes := func(version string) *v1beta1.ClusterPlaneRevision {
		r := planeVersion("nodes", version)
		r.Spec.Plane.Stage = v1beta1.ClusterPlaneProvision
		return r
	}
	newer := planeVersion("serve", "3.0.0")
	newer.Spec.Plane.Requirements = &v1beta1.ClusterPlaneRequirements{Kubernetes: &v1beta1.KubernetesRequirement{MinVersion: "1.33"}}
	shares := planeAt("serve", "3.0.0")
	shares.Properties = &runtime.RawExtension{Raw: []byte(`{"zone":"$(context.shared.net.zone)"}`)}
	cli := hub(nil, nodes("1.0.0"), nodes("2.0.0"), newer,
		version("gpu", "1.0.0", nil, planeAt("nodes", "1.0.0")),
		version("gpu", "2.0.0", nil, planeAt("nodes", "1.0.0"), planeAt("serve", "3.0.0")),
		version("gpu", "3.0.0", nil, planeAt("nodes", "2.0.0")),
		version("gpu", "4.0.0", nil, planeAt("nodes", "1.0.0"), shares),
		pool("llm", v1beta1.PoolRollingUpdate), pool("kept", v1beta1.PoolOnDelete),
		made("llm-1", "gpu-v1.0.0", in("llm")), made("llm-2", "gpu-v1.0.0", in("llm")), made("llm-3", "gpu-v2.0.0", in("llm")), made("kept-1", "gpu-v1.0.0", in("kept")),
		made("alone", "gpu-v1.0.0", nil), made("held", "gpu-v1.0.0", func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Revision = "gpu-v1.0.0" }),
		made("old", "gpu-v1.0.0", func(sc *v1beta1.SpokeCluster) { sc.Status.ClusterInfo.KubernetesVersion = "v1.31.0" }),
		made("goes", "gpu-v1.0.0", func(sc *v1beta1.SpokeCluster) {
			sc.Annotations = map[string]string{v1beta1.AnnotationPoolMemberLeaving: "2026-12-27T00:00:00Z"}
		}),
		cluster("another", "llm", "llm-v1.3.0"))
	type row struct {
		name     string
		clusters int
		from     string
		what     Outcome
	}
	rows := func(p *Preview, err error) (out []row) {
		require.NoError(t, err)
		for _, c := range p.Changes {
			require.Equal(t, "gpu", c.Blueprint)
			require.Equal(t, c.Name == "llm" || c.Name == "kept", c.Kind == PoolKind, c.Name)
			require.Equal(t, c.What == Updates, c.Why == "", "%s: %s", c.Name, c.Why)
			out = append(out, row{c.Name, c.Clusters, c.From, c.What})
		}
		return out
	}
	require.Equal(t, []row{{"alone", 1, "1.0.0", Updates}, {"held", 1, "1.0.0", Skips}, {"kept", 1, "1.0.0", Updates}, {"llm", 2, "1.0.0", Updates}, {"llm", 1, "2.0.0", Skips}, {"old", 1, "1.0.0", Fails}},
		rows(preview(t, cli, v1beta1.ClusterRolloutTarget{Name: "gpu", Revision: "gpu-v2.0.0"})), "a plane that runs on the cluster is added to it")
	replaces, err := preview(t, cli, v1beta1.ClusterRolloutTarget{Name: "gpu", Revision: "gpu-v3.0.0"})
	require.Equal(t, []row{{"alone", 1, "1.0.0", Skips}, {"held", 1, "1.0.0", Skips}, {"kept", 1, "1.0.0", Skips}, {"llm", 2, "1.0.0", Replaces}, {"llm", 1, "2.0.0", Replaces}, {"old", 1, "1.0.0", Skips}},
		rows(replaces, err), "only a pool can replace one")
	require.Equal(t, 3, replaces.Moves(Replaces, Updates))

	placed := func(sc *v1beta1.SpokeCluster) {
		in("llm")(sc)
		sc.Annotations = map[string]string{v1beta1.AnnotationPoolMemberPlaced: "2026-12-27T00:00:00Z"}
	}
	claim := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "pg-1"}, Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}
	for _, deletes := range []bool{false, true} {
		llm := pool("llm", v1beta1.PoolRollingUpdate)
		llm.Spec.DeleteData = deletes
		got, err := preview(t, hub(nil, nodes("1.0.0"), nodes("2.0.0"), version("gpu", "1.0.0", nil, planeAt("nodes", "1.0.0")), version("gpu", "3.0.0", nil, planeAt("nodes", "2.0.0")),
			llm, made("llm-1", "gpu-v1.0.0", placed), claim), v1beta1.ClusterRolloutTarget{Name: "gpu"})
		require.NoError(t, err)
		require.Equal(t, Replaces, got.Changes[0].What)
		require.Equal(t, deletes, got.Changes[0].DeletesData)
		if deletes {
			require.Empty(t, got.Data)
		} else {
			require.Equal(t, []ClusterData{{Cluster: "llm-1", Claims: []string{"shop/pg-1"}}}, got.Data, "it stays until its data is gone")
		}
	}

	newest, err := preview(t, cli, v1beta1.ClusterRolloutTarget{Name: "gpu"})
	require.NoError(t, err)
	require.Equal(t, []v1beta1.ClusterRolloutTarget{{Name: "gpu", Revision: "gpu-v4.0.0"}}, newest.Targets, "it says which version was looked at")
	require.Equal(t, "alone", newest.Changes[0].Name)
	require.Equal(t, Waits, newest.Changes[0].What, "the newest reads what it does not share")
	require.Contains(t, newest.Changes[0].Why, "context.shared.net")

	for target, says := range map[v1beta1.ClusterRolloutTarget]string{
		{Name: "gpu", Revision: "gpu-v9.0.0"}: "blueprint gpu has no version gpu-v9.0.0",
		{Name: "none"}:                        "there is no published version of a blueprint none in namespace platform",
	} {
		_, err := preview(t, cli, target)
		require.True(t, missing(err, KindVersion))
		require.EqualError(t, err, says)
	}
}

func TestARolloutThatTakesAPlaneAway(t *testing.T) {
	on := func(name string) *v1beta1.SpokeCluster {
		sc := cluster(name, "gpu", "gpu-v1.0.0")
		sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "net", Phase: v1beta1.SpokePlaneHealthy}, {Name: "serve", Phase: v1beta1.SpokePlaneHealthy}}
		return sc
	}
	pinned := on("g3")
	pinned.Spec.BlueprintRef.Revision = "gpu-v1.0.0"
	objs := []client.Object{on("g2"), on("g1"), pinned, planeVersion("net", "1.0.0"), planeVersion("serve", "1.0.0"),
		version("gpu", "1.0.0", nil, planeAt("net", "1.0.0"), planeAt("serve", "1.0.0")),
		version("gpu", "2.0.0", nil, planeAt("net", "1.0.0")),
		version("gpu", "3.0.0", nil, planeAt("net", "1.0.0"), planeAt("serve", "1.0.0"))}
	for _, a := range [][]client.Object{placedOn("shop", "cart", "serve", "g1", "g2", "g3"), placedOn("shop", "web", "net", "g1"), placedOn("bank", "ledger", "serve", "g1")} {
		objs = append(objs, a...)
	}
	less, more := v1beta1.ClusterRolloutTarget{Name: "gpu", Revision: "gpu-v2.0.0"}, v1beta1.ClusterRolloutTarget{Name: "gpu", Revision: "gpu-v3.0.0"}
	got, err := preview(t, hub(nil, objs...), less)
	require.NoError(t, err)
	require.Equal(t, []Loss{{Namespace: "bank", Name: "ledger", Planes: []string{"serve"}, Clusters: []string{"g1"}},
		{Namespace: "shop", Name: "cart", Planes: []string{"serve"}, Clusters: []string{"g1", "g2"}}}, got.Losses)
	require.False(t, got.LossesUnknown)
	got, err = preview(t, hub(nil, objs...), more)
	require.NoError(t, err)
	require.Empty(t, got.Losses)

	blind := hub(func(verb, kind string) error {
		if kind == "ResourceTrackerList" {
			return refuse("list")(verb, kind)
		}
		return nil
	}, objs...)
	got, err = preview(t, blind, less)
	require.NoError(t, err)
	require.Empty(t, got.Losses)
	require.True(t, got.LossesUnknown, "none that can be seen is not none")
}

func TestARolloutThatBreaksWhatAnotherRequires(t *testing.T) {
	db := []v1beta1.ClusterBlueprintRequirement{{Name: "db", Blueprint: "data", Version: "<2.0.0", Use: v1beta1.RequireOne}}
	web := cluster("web-eu", "web", "web-v1.0.0")
	web.Status.Requirements = []v1beta1.SpokeClusterRequirement{{Name: "db", Revision: "web-v1.0.0", Blueprint: "data", Version: "<2.0.0", Use: v1beta1.RequireOne, Met: true,
		Clusters: []v1beta1.SpokeRequiredCluster{{Name: "data-eu", Revision: "data-v1.0.0"}}}}
	cli := hub(nil, web, cluster("data-eu", "data", "data-v1.0.0"), version("web", "1.0.0", db), version("data", "1.0.0", nil), version("data", "1.1.0", nil), version("data", "2.0.0", nil))
	got, err := preview(t, cli, v1beta1.ClusterRolloutTarget{Name: "data"})
	require.NoError(t, err)
	require.Equal(t, []Break{{Cluster: "web-eu", Blueprint: "web", Requires: "data", Version: "<2.0.0"}}, got.Breaks)
	got, err = preview(t, cli, v1beta1.ClusterRolloutTarget{Name: "data", Revision: "data-v1.1.0"})
	require.NoError(t, err)
	require.Empty(t, got.Breaks)
}

func TestARolloutOfWhatRequiresAnotherCluster(t *testing.T) {
	needs := []v1beta1.ClusterBlueprintRequirement{{Name: "db", Blueprint: "data", Version: ">=2.0.0", Use: v1beta1.RequireOne}}
	for name, tc := range map[string]struct {
		change func(data *v1beta1.SpokeCluster, ro *v1beta1.ClusterRollout)
		what   Outcome
		why    string
	}{
		"one that does":           {what: Updates},
		"one that isn't healthy":  {change: func(sc *v1beta1.SpokeCluster, _ *v1beta1.ClusterRollout) { sc.Status.Health = nil }, what: Waits, why: "data-eu is not healthy"},
		"one that is being moved": {change: inRollout, what: Waits, why: "data-eu is in rollout data-2"},
		"one that was moved": {change: func(sc *v1beta1.SpokeCluster, ro *v1beta1.ClusterRollout) {
			inRollout(sc, ro)
			ro.Status.Phase = v1beta1.RolloutSucceeded
		}, what: Updates},
		"one whose rollout is being deleted": {change: func(sc *v1beta1.SpokeCluster, ro *v1beta1.ClusterRollout) {
			inRollout(sc, ro)
			ro.DeletionTimestamp, ro.Finalizers = ptr.To(metav1.Now()), []string{"test/stays"}
		}, what: Updates},
		"one whose rollout is gone, with another of its name": {change: func(sc *v1beta1.SpokeCluster, ro *v1beta1.ClusterRollout) {
			inRollout(sc, ro)
			ro.UID = "another"
		}, what: Updates},
	} {
		t.Run(name, func(t *testing.T) {
			data := cluster("data-eu", "data", "data-v2.0.0")
			data.Status.Connection = v1beta1.ConnectionStateConnected
			data.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
			ro := rollout("data-2", nil)
			if tc.change != nil {
				tc.change(data, ro)
			}
			cli := hub(nil, data, ro, cluster("web-eu", "web", "web-v1.0.0"), version("data", "2.0.0", nil), version("web", "1.0.0", nil), version("web", "2.0.0", needs))
			got, err := preview(t, cli, v1beta1.ClusterRolloutTarget{Name: "web"})
			require.NoError(t, err)
			require.Len(t, got.Changes, 1)
			require.Equal(t, tc.what, got.Changes[0].What, got.Changes[0].Why)
			require.Contains(t, got.Changes[0].Why, tc.why)
		})
	}
}

func inRollout(sc *v1beta1.SpokeCluster, ro *v1beta1.ClusterRollout) {
	sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: ro.Name, UID: ro.UID}
}

func TestWhichRolloutsOneWouldWaitFor(t *testing.T) {
	rollout := func(name string, phase v1beta1.ClusterRolloutPhase, blueprint string, change ...func(*v1beta1.ClusterRollout)) *v1beta1.ClusterRollout {
		ro := &v1beta1.ClusterRollout{ObjectMeta: named(name)}
		ro.UID = types.UID(name)
		if blueprint != "" {
			ro.Spec.TargetBlueprint = &v1beta1.ClusterRolloutTarget{Name: blueprint}
		}
		ro.Status.Phase = phase
		if phase != v1beta1.RolloutPending {
			ro.Status.StartTime = &metav1.Time{Time: time.Unix(1, 0)}
		}
		for _, c := range change {
			c(ro)
		}
		return ro
	}
	in := func(name, blueprint, rollout string) *v1beta1.SpokeCluster {
		sc := cluster(name, blueprint, blueprint+"-v1.0.0")
		if rollout != "" {
			sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: rollout, UID: types.UID(rollout)}
		}
		return sc
	}
	queued := func(ro *v1beta1.ClusterRollout) { ro.Status.WaitsFor = []string{"canary"} }
	cli := hub(nil, version("gpu", "1.0.0", nil), version("gpu", "2.0.0", nil), version("edge", "1.0.0", nil), version("edge", "2.0.0", nil), version("free", "1.0.0", nil),
		in("g1", "gpu", "canary"), in("g2", "gpu", "canary"), in("g3", "gpu", "all-gpu"), in("g4", "gpu", "done"), in("e1", "edge", ""), in("f1", "free", ""),
		rollout("canary", v1beta1.RolloutPaused, "gpu"), rollout("done", v1beta1.RolloutSucceeded, "gpu"),
		rollout("all", v1beta1.RolloutProgressing, ""),
		rollout("all-gpu", v1beta1.RolloutSucceeded, "gpu", func(ro *v1beta1.ClusterRollout) {
			ro.Status.Parent = &v1beta1.ClusterRolloutParent{Name: "all", UID: "all"}
		}),
		rollout("next", v1beta1.RolloutPending, "gpu", queued), rollout("stopped", v1beta1.RolloutPending, "gpu"),
		rollout("both", v1beta1.RolloutProgressing, "", func(ro *v1beta1.ClusterRollout) {
			ro.Spec.TargetBlueprints = []v1beta1.ClusterRolloutTarget{{Name: "edge"}}
			ro.Status.TargetBlueprints = ro.Spec.TargetBlueprints
		}))
	gpu, edge, free := v1beta1.ClusterRolloutTarget{Name: "gpu"}, v1beta1.ClusterRolloutTarget{Name: "edge"}, v1beta1.ClusterRolloutTarget{Name: "free"}
	got, err := preview(t, cli, gpu)
	require.NoError(t, err)
	ahead := []Ahead{{"canary", v1beta1.RolloutPaused, []string{"g1", "g2"}}, {"all", v1beta1.RolloutProgressing, []string{"g3"}}, {"next", v1beta1.RolloutPending, nil}}
	require.Equal(t, ahead, got.WaitsFor)
	got, err = preview(t, cli, free)
	require.NoError(t, err)
	require.Empty(t, got.WaitsFor)
	got, err = preview(t, cli, edge)
	require.NoError(t, err)
	require.Empty(t, got.WaitsFor, "a rollout of several has no cluster until its steps start others")
	got, err = preview(t, cli, gpu, edge)
	require.NoError(t, err)
	require.Equal(t, append(slices.Clone(ahead[:2]), Ahead{"both", v1beta1.RolloutProgressing, nil}, ahead[2]), got.WaitsFor)
}
