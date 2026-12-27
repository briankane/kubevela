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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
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
