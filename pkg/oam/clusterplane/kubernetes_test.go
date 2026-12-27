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

package clusterplane

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestNeedsKubernetes(t *testing.T) {
	needs := func(v string) *v1beta1.ClusterPlaneRequirements {
		return &v1beta1.ClusterPlaneRequirements{Kubernetes: &v1beta1.KubernetesRequirement{MinVersion: v}}
	}
	planes := map[string]v1beta1.ClusterPlaneSpec{
		"eks": {Stage: v1beta1.ClusterPlaneProvision, Requirements: needs("1.35")}, "net": {}, "old": {Requirements: needs("1.9")}, "serving": {Requirements: needs("v1.33.2")}}
	find := func(p v1beta1.ClusterBlueprintPlane) (*v1beta1.ClusterPlaneRevision, error) {
		spec, ok := planes[p.Name]
		if !ok {
			return nil, errors.New("none")
		}
		return &v1beta1.ClusterPlaneRevision{Spec: v1beta1.ClusterPlaneRevisionSpec{Plane: spec}}, nil
	}
	of := func(own string, names ...string) v1beta1.ClusterBlueprintSpec {
		out := v1beta1.ClusterBlueprintSpec{}
		if own != "" {
			out.Requirements = needs(own)
		}
		for _, n := range names {
			out.Planes = append(out.Planes, v1beta1.ClusterBlueprintPlane{Name: n})
		}
		return out
	}
	cluster, hub := NeedsKubernetes(of("1.30", "eks", "net", "serving", "old", "gone"), find)
	require.Equal(t, Kubernetes{Needs: "v1.33.2", By: "plane serving"}, cluster)
	require.Equal(t, Kubernetes{Needs: "1.35", By: "plane eks"}, hub)
	cluster, hub = NeedsKubernetes(of("1.34", "serving"), find)
	require.Equal(t, Kubernetes{Needs: "1.34", By: "the blueprint"}, cluster)
	require.Empty(t, hub.Problem("", "the hub"))
	for has, want := range map[string]string{"v1.36.7+k3s1": "", "1.34": "", "v1.33.9-eks-1": "the blueprint needs Kubernetes 1.34, and the cluster has v1.33.9-eks-1",
		"": "the blueprint needs Kubernetes 1.34, and the version of the cluster isn't known yet"} {
		require.Equal(t, want, cluster.Problem(has, "the cluster"), has)
	}
}
