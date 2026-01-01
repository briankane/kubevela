/*
Copyright 2027 The KubeVela Authors.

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
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/rest"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	corecommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

const quotesAndReports = `"components":[{"name":"quotes","type":"note","properties":{"size":"s"}},{"name":"reports","type":"note","properties":{"size":"s"}}]`

// rendersTo renders spec as the Application shop/web on a hub with three clusters labelled pool=shared and what else is
// there, and returns where each component's objects go by each topology, as <component>@<topology>, and the warnings.
func rendersTo(t *testing.T, spec string, there ...client.Object) (map[string][]string, []string) {
	t.Helper()
	was := multicluster.ClusterGatewaySecretNamespace
	multicluster.ClusterGatewaySecretNamespace = types.DefaultKubeVelaNS
	t.Cleanup(func() { multicluster.ClusterGatewaySecretNamespace = was })
	note := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: types.DefaultKubeVelaNS, Name: "note"}}
	note.Spec.Workload.Definition = corecommon.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}
	note.Spec.Schematic = &corecommon.Schematic{CUE: &corecommon.CUE{Template: `output: {apiVersion: "v1", kind: "ConfigMap", data: size: parameter.size}
parameter: size: string`}}
	deploy := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: types.DefaultKubeVelaNS, Name: "deploy"}}
	deploy.Spec.Schematic = &corecommon.Schematic{CUE: &corecommon.CUE{Template: "parameter: {...}"}}
	marker := &v1beta1.PolicyDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: types.DefaultKubeVelaNS, Name: "marker"}}
	marker.Spec.Schematic = &corecommon.Schematic{CUE: &corecommon.CUE{Template: `output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "marker"}
parameter: {}`}}
	b := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(note, deploy, marker, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "shop"}}).WithObjects(there...)
	for _, name := range []string{"a", "b", "c"} {
		b = b.WithObjects(&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: types.DefaultKubeVelaNS, Name: name,
			Labels: map[string]string{"cluster.core.oam.dev/cluster-credential-type": "X509Certificate", "pool": "shared"}},
			Data: map[string][]byte{"endpoint": []byte("https://" + name)}})
	}
	r := &views.Render{ObjectMeta: metav1.ObjectMeta{Name: "web"}, Spec: runtime.RawExtension{Raw: []byte(spec)}}
	out, err := (&Renderer{Client: b.Build(), Config: &rest.Config{}}).Render(context.Background(), "shop", r)
	require.NoError(t, err)
	to := map[string][]string{}
	for _, o := range out.Status.Objects {
		name := o.Component
		if o.From == "policy" {
			name = "policy"
		}
		to[name+"@"+o.Topology] = o.Destinations
	}
	return to, out.Status.Warnings
}

// shared is a topology policy that finds the clusters labelled pool=shared, with what more it says.
func shared(name, more string) string {
	return `{"name":"` + name + `","type":"topology","properties":{"clusterLabelSelector":{"pool":"shared"}` + more + `}}`
}

// running is shop/web as the hub has it, with its tracker recording what each component has where.
func running(placements []corecommon.ComponentPlacement, on map[string]string) []client.Object {
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "web", UID: "web", Generation: 1}}
	app.Status.Placements = placements
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "web-v1-shop", Labels: map[string]string{
		oam.LabelAppName: "web", oam.LabelAppNamespace: "shop", oam.LabelAppUID: "web"}}}
	rt.Spec.Type, rt.Spec.ApplicationGeneration = v1beta1.ResourceTrackerTypeVersioned, 1
	for component, cluster := range on {
		rt.Spec.ManagedResources = append(rt.Spec.ManagedResources, v1beta1.ManagedResource{
			ClusterObjectReference: corecommon.ClusterObjectReference{Cluster: cluster, ObjectReference: corev1.ObjectReference{APIVersion: "v1", Kind: "ConfigMap", Namespace: "shop", Name: component}},
			OAMObjectReference:     corecommon.OAMObjectReference{Component: component}})
	}
	return []client.Object{app, rt}
}

// A render says which clusters a deploy step would choose for each component, and not every one it could.
func TestARenderChoosesClustersAsADeployStepDoes(t *testing.T) {
	counts := shared("prod", `,"components":[{"name":"quotes","minClusters":2,"maxClusters":2},{"name":"reports","maxClusters":1}]`)

	to, warnings := rendersTo(t, `{`+quotesAndReports+`,"policies":[`+counts+`]}`)
	require.Empty(t, warnings)
	require.ElementsMatch(t, []string{"a/shop", "b/shop"}, to["quotes@prod"])
	require.Equal(t, []string{"c/shop"}, to["reports@prod"], "the one with the fewest components")

	to, _ = rendersTo(t, `{`+quotesAndReports+`,"policies":[`+shared("prod", "")+`]}`)
	require.ElementsMatch(t, []string{"a/shop", "b/shop", "c/shop"}, to["quotes@prod"])

	t.Run("one goes where another does", func(t *testing.T) {
		to, _ := rendersTo(t, `{`+quotesAndReports+`,"policies":[`+shared("prod", `,"components":[{"name":"quotes","maxClusters":1},{"name":"reports","with":"quotes"}]`)+`]}`)
		require.Equal(t, []string{"a/shop"}, to["quotes@prod"])
		require.Equal(t, []string{"a/shop"}, to["reports@prod"])
	})

	t.Run("it stays where it was placed", func(t *testing.T) {
		to, _ := rendersTo(t, `{`+quotesAndReports+`,"policies":[`+counts+`]}`, running([]corecommon.ComponentPlacement{
			{Component: "quotes", Topology: "prod", Clusters: []string{"b", "c"}}, {Component: "reports", Topology: "prod", Clusters: []string{"b"}}}, nil)...)
		require.ElementsMatch(t, []string{"b/shop", "c/shop"}, to["quotes@prod"])
		require.Equal(t, []string{"b/shop"}, to["reports@prod"])
	})

	t.Run("it stays where it runs when maxClusters is new", func(t *testing.T) {
		to, _ := rendersTo(t, `{`+quotesAndReports+`,"policies":[`+shared("prod", `,"maxClusters":1`)+`]}`, running(nil, map[string]string{"quotes": "c", "reports": "b"})...)
		require.Equal(t, []string{"c/shop"}, to["quotes@prod"])
		require.Equal(t, []string{"b/shop"}, to["reports@prod"])
	})

	t.Run("the topologies of a step are told apart", func(t *testing.T) {
		to, _ := rendersTo(t, `{`+quotesAndReports+`,"policies":[`+shared("one", `,"namespace":"one","maxClusters":1`)+`,`+shared("all", `,"namespace":"all"`)+`],
			"workflow":{"steps":[{"name":"d","type":"deploy","properties":{"policies":["one","all"]}}]}}`)
		require.Len(t, to["quotes@one"], 1)
		require.ElementsMatch(t, []string{"a/all", "b/all", "c/all"}, to["quotes@all"])
	})

	t.Run("a later step keeps to what an earlier one chose", func(t *testing.T) {
		// Without the first step, load would have quotes on a.
		to, _ := rendersTo(t, `{`+quotesAndReports+`,"policies":[`+shared("prod", `,"maxClusters":1`)+`,
			{"name":"only-reports","type":"override","properties":{"selector":["reports"]}}],
			"workflow":{"steps":[{"name":"first","type":"deploy","properties":{"policies":["only-reports","prod"]}},{"name":"all","type":"deploy","properties":{"policies":["prod"]}}]}}`)
		require.Equal(t, []string{"a/shop"}, to["reports@prod"])
		require.Equal(t, []string{"b/shop"}, to["quotes@prod"])
	})
}

// A cluster without a plane that a component needs is not chosen for it.
func TestARenderLeavesOutClustersWithoutAPlane(t *testing.T) {
	needy := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: types.DefaultKubeVelaNS, Name: "needy"}}
	needy.Spec.Workload.Definition = corecommon.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}
	needy.Spec.Schematic = &corecommon.Schematic{CUE: &corecommon.CUE{Template: `output: {apiVersion: "v1", kind: "ConfigMap"}
parameter: {}`}}
	needy.Spec.Requirements = &v1beta1.DefinitionRequirements{Planes: []string{"storage"}}
	spoke := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Name: "b"}}
	spoke.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "storage", Phase: v1beta1.SpokePlaneHealthy}}
	spec := `{"components":[{"name":"db","type":"needy","properties":{}}],"policies":[` + shared("prod", "") + `]}`

	to, _ := rendersTo(t, spec, needy.DeepCopy(), spoke.DeepCopy())
	require.Len(t, to["db@prod"], 3, "planes count only with EnableClusterInfrastructure")

	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableClusterInfrastructure, true)
	to, warnings := rendersTo(t, spec, needy, spoke)
	require.Empty(t, warnings)
	require.Equal(t, []string{"b/shop"}, to["db@prod"])
}

// What a deploy step would refuse is told once, with what would be deployed still shown.
func TestARenderSaysWhyADeployStepPlacesNothing(t *testing.T) {
	to, warnings := rendersTo(t, `{`+quotesAndReports+`,"policies":[`+shared("prod", `,"components":[{"name":"quotes","clusterLabelSelector":{"disk":"fast"}}]`)+`,`+shared("other", "")+`],
		"workflow":{"steps":[{"name":"d","type":"deploy","properties":{"policies":["prod","other"]}}]}}`)
	require.Contains(t, to, "quotes@prod")
	require.Empty(t, to["quotes@prod"])
	require.Len(t, warnings, 1)
	require.Contains(t, warnings[0], "where topologies prod, other deploy to is not known")
	require.Contains(t, warnings[0], "component quotes: no cluster of topology prod has the labels disk=fast")
}

// KubeVela applies what a policy renders on the hub, wherever the components go.
func TestARenderPutsPoliciesOnTheHub(t *testing.T) {
	to, _ := rendersTo(t, `{`+quotesAndReports+`,"policies":[`+shared("prod", "")+`,{"name":"m","type":"marker","properties":{}}]}`)
	require.Equal(t, []string{"local/shop"}, to["policy@prod"])
}
