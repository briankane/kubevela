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

package policy

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestCountedPlacements(t *testing.T) {
	cluster := func(name, env string) *corev1.Secret {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: types.DefaultKubeVelaNS,
			Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate", "env": env}},
			Data: map[string][]byte{"endpoint": []byte("https://" + name)}}
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(cluster("b", "prod"), cluster("a", "prod"), cluster("d", "dev")).Build()
	components := []apicommon.ApplicationComponent{{Name: "website"}, {Name: "db"}}
	topology := func(name, properties string) v1beta1.AppPolicy {
		return v1beta1.AppPolicy{Name: name, Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(properties)}}
	}
	run := func(leftOut string, policies ...v1beta1.AppPolicy) ([]string, []apicommon.ComponentPlacement, error) {
		all, err := GetPlacementsFromTopologyPolicies(context.Background(), cli, "shop", policies, true)
		require.NoError(t, err)
		var placements []v1alpha1.PlacementDecision
		for _, p := range all {
			if p.Cluster != leftOut {
				placements = append(placements, p)
			}
		}
		return CountedPlacements(context.Background(), cli, "shop", policies, components, placements)
	}

	topologies, at, err := run("",
		topology("prod", `{"clusterLabelSelector":{"env":"prod"},"minClusters":3,"components":[{"name":"db","minClusters":1}]}`),
		topology("dev", `{"clusterLabelSelector":{"env":"dev"}}`))
	require.NoError(t, err)
	require.Equal(t, []string{"prod", "dev"}, topologies)
	require.Equal(t, []apicommon.ComponentPlacement{
		{Component: "website", Topology: "prod", Clusters: []string{"a", "b"}, MinClusters: 3},
		{Component: "db", Topology: "prod", Clusters: []string{"a", "b"}, MinClusters: 1},
	}, at, "each topology counts its own clusters")
	require.Equal(t, "website: 2 of 3 clusters", BelowMinimum(at))

	_, at, err = run("a", topology("prod", `{"clusterLabelSelector":{"env":"prod"},"minClusters":2,"components":[{"name":"db","minClusters":0}]}`))
	require.NoError(t, err)
	require.Equal(t, []apicommon.ComponentPlacement{{Component: "website", Topology: "prod", Clusters: []string{"b"}, MinClusters: 2}}, at,
		"a cluster left out for its planes doesn't count, and 0 needs none")

	_, _, err = run("", topology("inline-topology-policy-0", `{"clusterLabelSelector":{"env":"prod"},"minClusters":2}`))
	require.ErrorContains(t, err, "put it in the Application's policies")
	_, _, err = run("", topology("prod", `{"clusters":["a"],"minClusters":2}`))
	require.ErrorContains(t, err, "topology policy prod: minClusters and components go with")
}
