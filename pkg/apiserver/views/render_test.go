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

package views

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	corecommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// A render says what each place gets: an Application's objects once for each topology its deploy steps name, with that
// step's overrides, and where that topology puts them.
func TestARenderIsOfEachTopology(t *testing.T) {
	note := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "note"}}
	note.Spec.Workload.Definition = corecommon.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}
	note.Spec.Schematic = &corecommon.Schematic{CUE: &corecommon.CUE{Template: `output: {apiVersion: "v1", kind: "ConfigMap", data: size: parameter.size}
parameter: size: string`}}
	deploy := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "deploy"}}
	deploy.Spec.Schematic = &corecommon.Schematic{CUE: &corecommon.CUE{Template: "parameter: {...}"}}
	cluster := func(name string) *corev1.Secret {
		return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: multicluster.ClusterGatewaySecretNamespace, Name: name,
			Labels: map[string]string{"cluster.core.oam.dev/cluster-credential-type": "X509Certificate", "region": "eu"}},
			Data: map[string][]byte{"endpoint": []byte("https://" + name)}}
	}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(note, deploy, cluster("east"), cluster("west"),
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "shop"}}).Build()
	var warnings []string
	render := func(spec string) []views.RenderedObject {
		r := &views.Render{ObjectMeta: metav1.ObjectMeta{Name: "web"}, Spec: runtime.RawExtension{Raw: []byte(spec)}}
		out, err := (&Renderer{Client: c, Config: &rest.Config{}}).Render(context.Background(), "shop", r)
		require.NoError(t, err)
		warnings = out.Status.Warnings
		return out.Status.Objects
	}
	size := func(o views.RenderedObject) string {
		s, _, _ := unstructured.NestedString(o.Object.Object.(*unstructured.Unstructured).Object, "data", "size")
		return s
	}
	const component = `"components":[{"name":"db","type":"note","properties":{"size":"small"}}]`

	plain := render(`{` + component + `}`)
	require.Len(t, plain, 1)
	require.Empty(t, plain[0].Topology)
	require.Empty(t, plain[0].Destinations)

	policies := `"policies":[{"name":"test","type":"topology","properties":{"clusters":["local"],"namespace":"shop-test"}},
		{"name":"prod","type":"topology","properties":{"clusterLabelSelector":{"region":"eu"}}},
		{"name":"big","type":"override","properties":{"components":[{"name":"db","properties":{"size":"big"}}]}}]`
	steps := `"workflow":{"steps":[{"name":"a","type":"deploy","properties":{"policies":["test"]}},{"name":"b","type":"deploy","properties":{"policies":["big","prod"]}}]}`
	placed := render(`{` + component + `,` + policies + `,` + steps + `}`)
	require.Len(t, placed, 2)
	require.Equal(t, "test", placed[0].Topology)
	require.Equal(t, []string{"local/shop-test"}, placed[0].Destinations)
	require.Equal(t, "small", size(placed[0]))
	require.Equal(t, "prod", placed[1].Topology)
	require.ElementsMatch(t, []string{"east/shop", "west/shop"}, placed[1].Destinations)
	require.Equal(t, "big", size(placed[1]))
	b, err := json.Marshal(placed[1])
	require.NoError(t, err)
	require.Contains(t, string(b), `"destinations":["`)

	// A cluster that is not there is told, and what would go to it still shown.
	require.Empty(t, warnings)
	nowhere := render(`{` + component + `,"policies":[{"name":"prod","type":"topology","properties":{"clusters":["north"]}}],"workflow":{"steps":[{"name":"b","type":"deploy","properties":{"policies":["prod"]}}]}}`)
	require.Len(t, nowhere, 1)
	require.Empty(t, nowhere[0].Destinations)
	require.Len(t, warnings, 1)
	require.Contains(t, warnings[0], "north")

	// With no workflow, KubeVela deploys to every topology with every override.
	implied := render(`{` + component + `,` + policies + `}`)
	require.Len(t, implied, 2)
	require.Equal(t, "big", size(implied[0]))

	// A deploy step with no properties places the Application in its own namespace.
	bare := render(`{` + component + `,"workflow":{"steps":[{"name":"a","type":"deploy"}]}}`)
	require.Len(t, bare, 1)
	require.Equal(t, []string{"local/shop"}, bare[0].Destinations)
}
