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

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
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
