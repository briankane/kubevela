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
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestPlaceComponents(t *testing.T) {
	multicluster.ClusterGatewaySecretNamespace = types.DefaultKubeVelaNS
	cluster := func(name string, labels ...string) *corev1.Secret {
		s := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: types.DefaultKubeVelaNS,
			Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate"}},
			Data: map[string][]byte{"endpoint": []byte("https://" + name)}}
		for _, l := range labels {
			s.Labels[l] = "yes"
		}
		return s
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		cluster("a", "prod"), cluster("b", "prod", "disk"), cluster("c", "prod", "disk", "fast"), cluster("d", "dev", "disk"),
		&v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "c"}, Status: v1beta1.SpokeClusterStatus{
			Planes: []v1beta1.SpokeClusterPlane{{Name: "persistence", Phase: v1beta1.SpokePlaneHealthy}}}}).Build()

	const prod = `"clusterLabelSelector":{"prod":"yes"}`
	storage := map[string][]planeneeds.Need{"db": {{Definition: "postgres", Plane: "persistence"}}}
	reads := func(who, what string) apicommon.ComponentDependency {
		return apicommon.ComponentDependency{Component: who, DependsOn: what, Source: apicommon.DependencySourceExpression}
	}
	type at = map[string][]string
	for name, tc := range map[string]struct {
		topologies []string
		needs      map[string][]planeneeds.Need
		reads      []apicommon.ComponentDependency
		dependsOn  string // what web depends on
		want       at
		recorded   at
		err        string
	}{
		"nothing said":  {topologies: []string{`{` + prod + `}`}, want: at{"web": {"a", "b", "c"}, "db": {"a", "b", "c"}, "cache": {"a", "b", "c"}}, recorded: at{}},
		"no topology":   {want: at{"web": {"local"}, "db": {"local"}, "cache": {"local"}}, recorded: at{}},
		"its own label": {topologies: []string{`{` + prod + `,"components":[{"name":"db","clusterLabelSelector":{"disk":"yes"}}]}`}, want: at{"web": {"a", "b", "c"}, "db": {"b", "c"}, "cache": {"a", "b", "c"}}, recorded: at{"db": {"b", "c"}}},
		"its own label never widens": {topologies: []string{`{` + prod + `,"components":[{"name":"db","clusterLabelSelector":{"dev":"yes"}}]}`},
			err: "component db: no cluster of topology t0 has the labels dev=yes"},
		"none has its label, which is fine": {topologies: []string{`{` + prod + `,"allowEmpty":true,"components":[{"name":"db","clusterLabelSelector":{"dev":"yes"}}]}`},
			want: at{"web": {"a", "b", "c"}, "db": nil, "cache": {"a", "b", "c"}}, recorded: at{"db": nil}},
		"in one topology only": {topologies: []string{`{` + prod + `,"components":[{"name":"db","clusterLabelSelector":{"fast":"yes"}}]}`, `{"clusterLabelSelector":{"dev":"yes"}}`},
			want: at{"web": {"a", "b", "c", "d"}, "db": {"c", "d"}, "cache": {"a", "b", "c", "d"}}, recorded: at{"db": {"c"}}},
		"a plane keeps only its own component away": {topologies: []string{`{` + prod + `}`}, needs: storage, want: at{"web": {"a", "b", "c"}, "db": {"c"}, "cache": {"a", "b", "c"}}, recorded: at{}},
		"a plane, and a label no cluster has with it": {topologies: []string{`{"clusterLabelSelector":{"disk":"yes"},"components":[{"name":"db","clusterLabelSelector":{"dev":"yes"}}]}`}, needs: storage,
			err: "postgres needs the plane persistence, which no cluster the topology picks for component db has"},
		"with":                          {topologies: []string{`{` + prod + `,"components":[{"name":"cache","with":"db"},{"name":"db","clusterLabelSelector":{"disk":"yes"}}]}`}, want: at{"web": {"a", "b", "c"}, "db": {"b", "c"}, "cache": {"b", "c"}}, recorded: at{"db": {"b", "c"}, "cache": {"b", "c"}}},
		"with, what the follower needs": {topologies: []string{`{` + prod + `,"components":[{"name":"db","with":"cache"}]}`}, needs: storage, want: at{"web": {"a", "b", "c"}, "db": {"c"}, "cache": {"c"}}, recorded: at{"db": {"c"}}},
		"a reader goes where what it reads is": {topologies: []string{`{` + prod + `,"components":[{"name":"db","clusterLabelSelector":{"disk":"yes"}}]}`}, reads: []apicommon.ComponentDependency{reads("web", "db"), reads("cache", "web")},
			want: at{"web": {"b", "c"}, "db": {"b", "c"}, "cache": {"b", "c"}}, recorded: at{"db": {"b", "c"}}},
		"dependsOn too": {topologies: []string{`{` + prod + `}`}, needs: storage, dependsOn: "db", want: at{"web": {"c"}, "db": {"c"}, "cache": {"a", "b", "c"}}, recorded: at{}},
		"reading a named cluster holds nobody": {topologies: []string{`{` + prod + `}`}, needs: storage,
			reads: []apicommon.ComponentDependency{{Component: "web", DependsOn: "db", Cluster: "c", Source: apicommon.DependencySourceExpression}},
			want:  at{"web": {"a", "b", "c"}, "db": {"c"}, "cache": {"a", "b", "c"}}, recorded: at{}},
		"what it reads is in another step": {topologies: []string{`{` + prod + `}`}, dependsOn: "elsewhere", want: at{"web": {"a", "b", "c"}, "db": {"a", "b", "c"}, "cache": {"a", "b", "c"}}, recorded: at{}},
		"a reader whose own label keeps it elsewhere": {topologies: []string{`{"clusterLabelSelector":{"disk":"yes"},"components":[{"name":"web","clusterLabelSelector":{"dev":"yes"}}]}`}, needs: storage, dependsOn: "db",
			err: "component web goes only where db is, and none of those clusters suits it"},
		"a circle through with": {topologies: []string{`{` + prod + `,"components":[{"name":"cache","with":"web"}]}`}, reads: []apicommon.ComponentDependency{reads("web", "db"), reads("db", "cache")},
			err: "component web goes only where it goes itself"},
		"counted": {topologies: []string{`{` + prod + `,"minClusters":4,"components":[{"name":"db","minClusters":0}]}`}, want: at{"web": {"a", "b", "c"}, "db": {"a", "b", "c"}, "cache": {"a", "b", "c"}}, recorded: at{"web": {"a", "b", "c"}, "cache": {"a", "b", "c"}}},
	} {
		t.Run(name, func(t *testing.T) {
			var policies []v1beta1.AppPolicy
			for i, p := range tc.topologies {
				policies = append(policies, v1beta1.AppPolicy{Name: "t" + string(rune('0'+i)), Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(p)}})
			}
			components := []apicommon.ApplicationComponent{{Name: "web"}, {Name: "db"}, {Name: "cache"}}
			if tc.dependsOn != "" {
				components[0].DependsOn = []string{tc.dependsOn}
			}
			got, err := PlaceComponents(context.Background(), cli, "shop", true, Step{Policies: policies, Components: components, Dependencies: tc.reads, Needs: tc.needs})
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			have := at{}
			for _, c := range components {
				have[c.Name] = clustersOf(got.At[c.Name])
			}
			require.Equal(t, tc.want, have)
			recorded := at{}
			for _, r := range got.Recorded {
				require.Equal(t, "t0", r.Topology)
				recorded[r.Component] = r.Clusters
			}
			require.Equal(t, tc.recorded, recorded)
			require.Len(t, got.Topologies, len(tc.topologies))
		})
	}
}
