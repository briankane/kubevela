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

package multicluster

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	commontypes "github.com/oam-dev/kubevela/pkg/utils/common"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// placements remembers what is recorded, as a reconcile does.
type placements struct {
	was   []common.ComponentPlacement
	runs  map[string][]string
	names []string
	going map[string][]v1alpha1.PlacementDecision
}

func (p *placements) Was() []common.ComponentPlacement { return p.was }
func (p *placements) Runs(component string) []string   { return p.runs[component] }
func (p *placements) MayLeave(string, string) bool     { return false }
func (p *placements) Record(_, components []string, at []common.ComponentPlacement) {
	p.names, p.was = components, at
}
func (p *placements) Came([]common.TopologyPlaces)                     {}
func (p *placements) Going(at map[string][]v1alpha1.PlacementDecision) { p.going = at }

// stepCall is what a step in the workflow of an Application calls with.
func stepCall(t *testing.T, p *placements) oamprovidertypes.RuntimeParams {
	multicluster.ClusterGatewaySecretNamespace = types.DefaultKubeVelaNS
	b := fake.NewClientBuilder().WithScheme(commontypes.Scheme)
	for _, name := range []string{"eu-1", "eu-2", "eu-3"} {
		b = b.WithObjects(&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: types.DefaultKubeVelaNS,
			Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate", "region": "eu"}},
			Data: map[string][]byte{"endpoint": []byte("https://" + name)}})
	}
	topology := `{"clusterLabelSelector":{"region":"eu"},"namespace":"shop","components":[{"name":"db","maxClusters":1}]}`
	return oamprovidertypes.RuntimeParams{KubeClient: b.Build(), Placements: p,
		WorkloadRender: func(context.Context, common.ApplicationComponent) (*appfile.Component, error) {
			return &appfile.Component{}, nil
		},
		Appfile: &appfile.Appfile{Name: "bookshop", Namespace: "shop",
			Components: []common.ApplicationComponent{{Name: "db", Type: "x"}, {Name: "frontend", Type: "x"}},
			Policies: []v1beta1.AppPolicy{{Name: "eu-clusters", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(topology)}},
				{Name: "no-db", Type: "override", Properties: &runtime.RawExtension{Raw: []byte(`{"selector":["frontend"]}`)}}}}}
}

func TestPlaceComponents(t *testing.T) {
	ctx, p := context.Background(), &placements{}
	params := &oamprovidertypes.Params[PlaceVars]{RuntimeParams: stepCall(t, p), Params: PlaceVars{Policies: []string{"eu-clusters"}}}
	at := func() map[string][]string {
		got, err := PlaceComponents(ctx, params)
		require.NoError(t, err)
		out := map[string][]string{}
		for _, c := range got.Returns.Components {
			for _, d := range c.Placements {
				require.Equal(t, "shop", d.Namespace)
				out[c.Name] = append(out[c.Name], d.Cluster)
			}
		}
		return out
	}
	require.Equal(t, map[string][]string{"db": {"eu-1"}, "frontend": {"eu-1", "eu-2", "eu-3"}}, at())
	require.Equal(t, []string{"db", "frontend"}, p.names)
	require.Equal(t, []string{"eu-1"}, p.was[0].Clusters, "it is recorded")
	require.Len(t, p.going["frontend"], 3)

	params.Params.Components = []string{"db"}
	params.Params.MoveOff = append(params.Params.MoveOff, struct {
		Component string `json:"component"`
		Cluster   string `json:"cluster"`
		WithData  bool   `json:"withData,omitempty"`
	}{Component: "db", Cluster: "eu-1"})
	require.Equal(t, map[string][]string{"db": {"eu-2"}}, at())
	require.Equal(t, []string{"db"}, p.names, "nothing is said of the others")

	params.Params.MoveOff = nil
	params.Params.Policies = []string{"eu-clusters", "no-db"}
	_, err := PlaceComponents(ctx, params)
	require.ErrorContains(t, err, "there is no component db to place")
	params.Placements = nil
	_, err = PlaceComponents(ctx, params)
	require.EqualError(t, err, "vela/multicluster.#PlaceComponents works only in the workflow of an Application")
}

func TestComponentPlacements(t *testing.T) {
	ctx := context.Background()
	p := &placements{runs: map[string][]string{"db": {"eu-2", "eu-1"}}, was: []common.ComponentPlacement{{Component: "db", Topology: "eu-clusters",
		Clusters: []string{"eu-2"}, MinClusters: 1, Suitable: []string{"eu-1", "eu-2"}, Leaving: []string{"eu-1"}, WithoutData: []string{"eu-2"}}}}
	params := &oamprovidertypes.Params[ComponentVars]{RuntimeParams: stepCall(t, p)}
	got, err := ComponentPlacements(ctx, params)
	require.NoError(t, err)
	db := ComponentPlaced{Name: "db", On: []string{"eu-1", "eu-2"}, Topologies: []TopologyPlace{{Name: "eu-clusters", Clusters: []string{"eu-2"}, MinClusters: 1,
		Suitable: []string{"eu-1", "eu-2"}, Staying: []string{}, Leaving: []string{"eu-1"}, WithoutData: []string{"eu-2"}}}}
	require.Equal(t, []ComponentPlaced{db, {Name: "frontend", On: []string{}, Topologies: []TopologyPlace{}}}, got.Returns.Components)
	params.Params.Component = "db"
	got, err = ComponentPlacements(ctx, params)
	require.NoError(t, err)
	require.Equal(t, []ComponentPlaced{db}, got.Returns.Components)
	params.Params.Component = "cache"
	_, err = ComponentPlacements(ctx, params)
	require.ErrorContains(t, err, "the Application has no component cache")
	params.Appfile = nil
	_, err = ComponentPlacements(ctx, params)
	require.ErrorContains(t, err, "works only in the workflow of an Application")
}

// The examples compile and give concrete values, with what applies a component left out.
func TestPlacementExamples(t *testing.T) {
	multi, err := cuexruntime.NewInternalPackage("multicluster", GetTemplate(), GetProviders())
	require.NoError(t, err)
	applied := 0
	oam, err := cuexruntime.NewInternalPackage("oam", `#LoadComponets: {
	#provider: "oam"
	#do:       "load"
	$returns?: value: {...}
}
#ApplyComponent: {
	#provider: "oam"
	#do:       "apply"
	$params: {value: {...}, cluster: string, namespace: string}
	$returns?: {...}
}`, map[string]cuexruntime.ProviderFn{
		"load": cuexruntime.GenericProviderFn[any, map[string]any](func(context.Context, *any) (*map[string]any, error) {
			return &map[string]any{"$returns": map[string]any{"value": map[string]any{"frontend": map[string]any{"name": "frontend"}}}}, nil
		}),
		"apply": cuexruntime.GenericProviderFn[any, map[string]any](func(context.Context, *any) (*map[string]any, error) {
			applied++
			return &map[string]any{"$returns": map[string]any{}}, nil
		}),
	})
	require.NoError(t, err)
	for _, name := range []string{"place-components", "component-placements"} {
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("examples", name+".cue"))
			require.NoError(t, err)
			p := &placements{runs: map[string][]string{"db": {"eu-1"}}, was: []common.ComponentPlacement{{Component: "db", Topology: "eu-clusters", Clusters: []string{"eu-1"}, Suitable: []string{"eu-1", "eu-2"}}}}
			ctx := oamprovidertypes.WithRuntimeParams(context.Background(), stepCall(t, p))
			v, err := cuex.NewCompilerWithInternalPackages(multi, oam).CompileStringWithOptions(ctx, string(src))
			require.NoError(t, err)
			require.NoError(t, v.Validate(cue.Concrete(true)))
			if name == "place-components" {
				require.Equal(t, 2, applied, "on eu-2 and eu-3")
				return
			}
			var others []string
			require.NoError(t, v.LookupPath(cue.ParsePath("others")).Decode(&others))
			require.Equal(t, []string{"eu-2"}, others)
		})
	}
}
