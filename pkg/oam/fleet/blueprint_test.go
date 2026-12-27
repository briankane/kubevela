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
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// infrastructure is the blueprint gpu at 1.0.0 with the planes ingress and net, and at 2.0.0 without net. The cluster eu follows
// it, on revision.
func infrastructure(revision string) []client.Object {
	p, r := anIngress()
	gpu := &v1beta1.ClusterBlueprint{ObjectMeta: named("gpu"), Spec: v1beta1.ClusterBlueprintSpec{Description: "For GPUs", Planes: []v1beta1.ClusterBlueprintPlane{planeAt("ingress", "1.0.0")}}}
	one, two := version("gpu", "1.0.0", nil, planeAt("ingress", "1.0.0"), planeAt("net", "1.0.0")), version("gpu", "2.0.0", nil, planeAt("ingress", "1.0.0"))
	one.Spec.Blueprint.Planes[0].Properties = given(`{"replicas":3,"domain":"` + neverShown + `"}`)
	two.Spec.Blueprint.Planes[0].DependsOn = []string{"dns"}
	eu := cluster("eu", "gpu", revision)
	eu.Status.DispatchedRevision = revision
	eu.Status.Connection = v1beta1.ConnectionStateConnected
	eu.Status.Health = &v1beta1.SpokeClusterHealth{Status: "Healthy"}
	eu.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "ingress", Revision: "ingress-v1.0.0"}}
	if revision == "gpu-v1.0.0" {
		eu.Status.Planes = append(eu.Status.Planes, v1beta1.SpokeClusterPlane{Name: "net", Revision: "net-v1.0.0"})
	}
	return []client.Object{p, r, gpu, one, two, eu, &v1beta1.ClusterPlane{ObjectMeta: named("net")}, planeVersion("net", "1.0.0"), &v1beta1.ClusterPlane{ObjectMeta: named("spare")}, planeVersion("spare", "1.0.0"), planeVersion("spare", "1.1.0")}
}

func TestABlueprintIsShown(t *testing.T) {
	objs := append(infrastructure("gpu-v1.0.0"), rollout("moving", func(r *v1beta1.ClusterRollout) {
		r.Spec.TargetBlueprint = &v1beta1.ClusterRolloutTarget{Name: "gpu", Revision: "gpu-v2.0.0"}
		r.Status.Phase = v1beta1.RolloutProgressing
	}))
	cli := hub(nil, objs...)
	all, err := ListBlueprints(ctx, cli, ns)
	require.NoError(t, err)
	require.Len(t, all, 1)
	require.Nil(t, all[0].Spec)
	require.Equal(t, "2.0.0", all[0].Version)
	require.Equal(t, "moving", all[0].Rollout)
	require.Equal(t, []Follower{{Name: "eu", Revision: "gpu-v1.0.0", Health: "Healthy"}}, all[0].Clusters)
	require.Equal(t, 1, all[0].Versions[1].Clusters)
	require.Zero(t, all[0].Versions[0].Clusters)

	got, err := GetBlueprint(ctx, cli, ns, "gpu", "")
	require.NoError(t, err)
	require.Equal(t, "2.0.0", got.Spec.Version)
	got, err = GetBlueprint(ctx, cli, ns, "gpu", "v1.0.0")
	require.NoError(t, err)
	require.Equal(t, []BlueprintPlane{{Name: "ingress", Plane: "ingress", Version: "1.0.0", Stage: "deploy", Sets: []string{"domain", "replicas"}}, {Name: "net", Plane: "net", Version: "1.0.0", Stage: "deploy"}}, got.Spec.Planes)
	require.NotContains(t, shown(t, got), neverShown)

	_, err = GetBlueprint(ctx, cli, ns, "gpu", "9.0.0")
	require.EqualError(t, err, "blueprint gpu has no version 9.0.0: it has 2.0.0, 1.0.0")
	_, err = GetBlueprint(ctx, cli, ns, "none", "")
	require.True(t, missing(err, KindBlueprint))
}

func TestAPlaneIsShown(t *testing.T) {
	cli := hub(nil, infrastructure("gpu-v1.0.0")...)
	all, err := ListPlanes(ctx, cli, ns)
	require.NoError(t, err)
	require.Len(t, all, 3)
	require.Nil(t, all[0].Spec)
	got, err := GetPlane(ctx, cli, ns, "ingress", "")
	require.NoError(t, err)
	require.Equal(t, []PlaneComponent{{Name: "gw", Type: "helmchart@v1.2.0", Traits: []string{"scaler@v1.0.0"}}}, got.Spec.Components)
	require.Equal(t, []PlaneParameter{{Name: "replicas", Type: "int", Description: "How many"}, {Name: "domain", Type: "string", Required: true}}, got.Spec.Parameters, "a default can be a password")
	require.Equal(t, []PlaneTrigger{{Name: "nightly", Type: "cronjob", Source: map[string]any{"schedule": "0 1 * * *"}, Template: "backup", Sets: []string{"token"}, ServiceAccount: "ops"}}, got.Spec.Triggers)
	require.Equal(t, []PlaneUse{{Blueprint: "gpu", Revision: "gpu-v2.0.0", Newest: true, Plane: "ingress-v1.0.0"}, {Blueprint: "gpu", Revision: "gpu-v1.0.0", Plane: "ingress-v1.0.0"}}, got.UsedBy)
	require.Equal(t, []PlaneCluster{{Name: "eu", Revision: "ingress-v1.0.0"}}, got.Clusters)
	require.Equal(t, 1, got.Versions[0].Clusters)
	require.False(t, got.Unpublished.Changed)
	require.NotContains(t, shown(t, got), neverShown)
	for _, version := range []string{"", "1.0.0"} {
		triggers, err := PlaneTriggers(ctx, cli, ns, "ingress", version)
		require.NoError(t, err)
		require.Equal(t, got.Spec.Triggers, triggers)
	}
	objs := infrastructure("gpu-v1.0.0")
	now := objs[0].(*v1beta1.ClusterPlane)
	now.Spec.Components[0].Properties = given(`{"chart":"envoy","password":"` + neverShown + `!","version":"1.5.0"}`)
	got, err = GetPlane(ctx, hub(nil, objs...), ns, "ingress", "")
	require.NoError(t, err)
	require.Equal(t, []FieldChange{{Path: "properties.password", Kind: "changed"}}, got.Unpublished.Changes[0].Fields)
	require.NotContains(t, shown(t, got), neverShown)
	_, err = GetPlane(ctx, cli, ns, "none", "")
	require.True(t, missing(err, KindPlane))
}

func TestWhatIsInUseIsNotDeleted(t *testing.T) {
	inUse := func(objs []client.Object, of Kind, name string, by ...string) {
		t.Helper()
		_, err := Removing(ctx, hub(nil, objs...), of, ns, name)
		var refused *InUseError
		require.ErrorAs(t, err, &refused)
		require.Equal(t, by, refused.By)
	}
	inUse(infrastructure("gpu-v1.0.0"), KindPlane, "ingress", "blueprint gpu", "blueprint gpu 1.0.0", "blueprint gpu 2.0.0", "cluster eu")
	inUse(infrastructure("gpu-v1.0.0"), KindPlane, "net", "blueprint gpu 1.0.0", "cluster eu")
	pool := &v1beta1.ClusterPool{ObjectMeta: named("batch")}
	pool.Spec.Template.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "gpu", Revision: "gpu-v1.0.0"}
	inUse(append(infrastructure("gpu-v2.0.0"), pool), KindPlane, "net", "blueprint gpu 1.0.0")
	back := rollout("back", func(r *v1beta1.ClusterRollout) {
		r.Spec.TargetBlueprint = &v1beta1.ClusterRolloutTarget{Name: "gpu", Revision: "gpu-v1.0.0"}
		r.Status.Phase = v1beta1.RolloutProgressing
	})
	inUse(append(infrastructure("gpu-v2.0.0"), back), KindPlane, "net", "blueprint gpu 1.0.0")

	needs := []v1beta1.ClusterBlueprintRequirement{{Name: "g", Blueprint: "gpu", Version: "*"}}
	web := &v1beta1.ClusterBlueprint{ObjectMeta: named("web"), Spec: v1beta1.ClusterBlueprintSpec{Requires: needs}}
	inUse(append(infrastructure("gpu-v2.0.0"), pool, web, back), KindBlueprint, "gpu", "blueprint web", "cluster eu", "pool batch", "rollout back")
	leaving := infrastructure("gpu-v2.0.0")
	leaving[5].(*v1beta1.SpokeCluster).Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "llm"}
	inUse(leaving, KindBlueprint, "gpu", "cluster eu")
}

func TestAPlaneIsDeletedWithItsVersions(t *testing.T) {
	cli := hub(nil, infrastructure("gpu-v2.0.0")...)
	gone, err := Removing(ctx, cli, KindPlane, ns, "net")
	require.NoError(t, err)
	require.Equal(t, []string{"gpu 1.0.0"}, gone.Breaks, "no cluster is on it, and none can be again")
	gone, err = Removing(ctx, cli, KindPlane, ns, "spare")
	require.NoError(t, err)
	require.Equal(t, []string{"1.1.0", "1.0.0"}, gone.Versions)
	require.Empty(t, gone.Breaks)
	require.NoError(t, gone.Remove(ctx, cli))
	require.True(t, apierrors.IsNotFound(cli.Get(ctx, client.ObjectKey{Namespace: ns, Name: "spare"}, &v1beta1.ClusterPlane{})))
	var left v1beta1.ClusterPlaneRevisionList
	require.NoError(t, cli.List(ctx, &left))
	require.Len(t, left.Items, 2)
	_, err = Removing(ctx, cli, KindPlane, ns, "spare")
	require.True(t, missing(err, KindPlane))
}
