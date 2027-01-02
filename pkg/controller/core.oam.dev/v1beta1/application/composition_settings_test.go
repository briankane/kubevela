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

package application

import (
	"context"
	"testing"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	"github.com/stretchr/testify/require"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestCompositionDefinitionsHonourTheSettingsConfig(t *testing.T) {
	ctx := context.Background()
	def := func(ns string) *v1beta1.ComponentDefinition {
		return &v1beta1.ComponentDefinition{
			ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: ns},
			Spec: v1beta1.ComponentDefinitionSpec{Type: v1beta1.ComponentTypeComposition,
				Schematic: &common.Schematic{CUE: &common.CUE{Template: "parameter: {}\n#apply: {errs: []}"}}},
		}
	}
	settings := &configv1alpha1.Config{
		ObjectMeta: metav1.ObjectMeta{Name: CompositionSettingsName, Namespace: "vela-system"},
		Spec:       configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(`{"allowedNamespaces":["platform"]}`)}},
	}
	get := func(appNS string, objs ...runtime.Object) error {
		cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithRuntimeObjects(objs...).Build()
		h := &AppHandler{Client: cli, app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: appNS}}}
		_, err := (&compositionDefinitions{h: h, cache: map[string]*composition.Definition{}}).Get(ctx, "db")
		return err
	}

	require.NoError(t, get("team-a", def("vela-system")))
	err := get("team-a", def("team-a"))
	require.ErrorContains(t, err, "ComponentDefinition team-a/db: composition definitions are honoured only from vela-system, "+
		"or a namespace the Config vela-system/composition-settings lists in allowedNamespaces")
	require.Error(t, get("team-a", def("team-a"), settings), "the Config lists platform, not team-a")
	require.NoError(t, get("platform", def("platform"), settings))
}

// A composition runs with the context of the cluster it is deployed to, which has no definitions.
func TestWhetherACompositionRetiresIsAskedAtTheHub(t *testing.T) {
	cli := interceptor.NewClient(fake.NewClientBuilder().WithScheme(utilcommon.Scheme).Build(), interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if cluster, _ := pkgmulticluster.ClusterFrom(ctx); cluster != pkgmulticluster.Local {
				return &meta.NoKindMatchError{GroupKind: schema.GroupKind{Group: "core.oam.dev", Kind: "ComponentDefinition"}, SearchedVersions: []string{"v1beta1"}}
			}
			return c.Get(ctx, key, obj, opts...)
		},
	})
	h := &AppHandler{Client: cli, app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "team-a"}}}
	retires, err := h.retires(pkgmulticluster.WithCluster(context.Background(), "east"), "bucket", "blob")
	require.NoError(t, err)
	require.True(t, retires)
}

// hubOnlyClient answers reads only for a context at the hub, as vela-core's
// client does, which follows the cluster a context names.
type hubOnlyClient struct{ client.Client }

func (c hubOnlyClient) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	if cluster, ok := pkgmulticluster.ClusterFrom(ctx); ok && !pkgmulticluster.IsLocal(cluster) {
		return kerrors.NewNotFound(schema.GroupResource{Resource: "configs"}, key.Name)
	}
	return c.Client.Get(ctx, key, obj, opts...)
}

// A composition running for a joined cluster reads the settings Config at
// the hub, where it is kept.
func TestTheSettingsAreReadAtTheHubForAnyPlacement(t *testing.T) {
	settings := &configv1alpha1.Config{
		ObjectMeta: metav1.ObjectMeta{Name: CompositionSettingsName, Namespace: "vela-system"},
		Spec:       configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(`{"allowedNamespaces":["platform"]}`)}},
	}
	cli := hubOnlyClient{fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithRuntimeObjects(settings).Build()}
	ctx := multicluster.ContextWithClusterName(context.Background(), "east")
	props, err := compositionSettings(ctx, cli)
	require.NoError(t, err)
	require.Equal(t, []string{"platform"}, props.AllowedNamespaces)
}
