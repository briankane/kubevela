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

func TestAComponentGoesWhereItsPlanesAre(t *testing.T) {
	multicluster.ClusterGatewaySecretNamespace = types.DefaultKubeVelaNS
	cluster := func(name string) *corev1.Secret {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: types.DefaultKubeVelaNS,
			Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate", "region": "eu", "is": name}},
			Data: map[string][]byte{"endpoint": []byte("https://" + name)}}
	}
	spoke := func(name string, planes ...v1beta1.SpokeClusterPlane) *v1beta1.SpokeCluster {
		return &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name}, Status: v1beta1.SpokeClusterStatus{Planes: planes}}
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(cluster("llm"), cluster("sick"), cluster("web"), cluster("plain"),
		spoke("llm", v1beta1.SpokeClusterPlane{Name: "serving", Phase: v1beta1.SpokePlaneHealthy}),
		spoke("sick", v1beta1.SpokeClusterPlane{Name: "serving", Phase: v1beta1.SpokePlaneDegraded}),
		spoke("web", v1beta1.SpokeClusterPlane{Name: "net", Phase: v1beta1.SpokePlaneHealthy})).Build()
	needs := []planeneeds.Need{{Definition: "llm-service", Plane: "serving"}}
	for name, tc := range map[string]struct {
		topologies []string
		needs      []planeneeds.Need
		want       []string
		err        string
		admitted   string // what admission says, where it says anything
	}{
		"by labels, those without it are left out": {topologies: []string{`{"clusterLabelSelector":{"region":"eu"}}`}, needs: needs, want: []string{"llm", "sick"}},
		"nothing needed":           {topologies: []string{`{"clusterLabelSelector":{"region":"eu"}}`}, want: []string{"llm", "plain", "sick", "web"}},
		"none left":                {topologies: []string{`{"clusterLabelSelector":{"is":"web"}}`}, needs: needs, err: "llm-service needs the plane serving, which no cluster the topology picks for component llm has"},
		"none left, which is fine": {topologies: []string{`{"clusterLabelSelector":{"is":"web"},"allowEmpty":true}`}, needs: needs, want: []string{}},
		"named":                    {topologies: []string{`{"clusters":["llm"]}`}, needs: needs, want: []string{"llm"}},
		"named, without it":        {topologies: []string{`{"clusters":["llm","web"]}`}, needs: needs, err: "llm-service needs the plane serving, which cluster web doesn't have", admitted: "cluster web doesn't have"},
		"named by one topology, picked by another":  {topologies: []string{`{"clusterLabelSelector":{"region":"eu"}}`, `{"clusters":["web"]}`}, needs: needs, err: "which cluster web doesn't have", admitted: "cluster web doesn't have"},
		"narrowed by its own labels":                {topologies: []string{`{"clusterLabelSelector":{"region":"eu"},"components":[{"name":"llm","clusterLabelSelector":{"is":"llm"}}]}`}, needs: needs, want: []string{"llm"}},
		"the hub":                                   {needs: needs, err: "which cluster local doesn't have", admitted: "cluster local doesn't have"},
		"the hub, named by a topology of namespace": {topologies: []string{`{"namespace":"x"}`}, needs: needs, err: "which cluster local doesn't have", admitted: "cluster local doesn't have"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			var policies []v1beta1.AppPolicy
			for _, p := range tc.topologies {
				policies = append(policies, v1beta1.AppPolicy{Name: "t", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(p)}})
			}
			got, err := PlaceComponents(ctx, cli, "shop", true, Step{Policies: policies,
				Components: []apicommon.ApplicationComponent{{Name: "llm"}}, Needs: map[string][]planeneeds.Need{"llm": tc.needs}})
			admitted := NamedWithoutPlanes(ctx, cli, "shop", policies, "llm", tc.needs)
			if tc.admitted == "" {
				require.NoError(t, admitted)
			} else {
				require.ErrorContains(t, admitted, tc.admitted)
			}
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			names := []string{}
			for _, p := range got.At["llm"] {
				names = append(names, p.Cluster)
			}
			require.ElementsMatch(t, tc.want, names)
		})
	}
}
