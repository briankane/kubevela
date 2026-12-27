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

package access

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	defv2alpha1 "github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/crate/naming"
)

// A Definitions 2.0 Definition gets the roles of the legacy kind its role
// is; one whose role has no kind gets none.
func TestV2DefinitionsAreGrantedAsTheirKind(t *testing.T) {
	s := runtime.NewScheme()
	for _, add := range []func(*runtime.Scheme) error{clientgoscheme.AddToScheme, v1beta1.AddToScheme, v1alpha1.AddToScheme, defv2alpha1.AddToScheme, configv1alpha1.AddToScheme} {
		require.NoError(t, add(s))
	}
	def := func(name, role string, labels map[string]string) *defv2alpha1.Definition {
		return &defv2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name, Labels: labels},
			Spec: defv2alpha1.DefinitionSpec{Role: role, Name: name}}
	}
	cli := fake.NewClientBuilder().WithScheme(s).WithObjects(
		def("acme-web-v1-web", "#Component", map[string]string{naming.LabelCrateKey: "acme-web", naming.LabelAPIVersionKey: "v1", naming.LabelNameKey: "web"}),
		def("restart", "#WorkflowStep", nil),
		def("on-push", "#Trigger", nil),
		&v1beta1.TraitDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "scaler"}},
	).Build()
	in, err := (&Generator{Client: cli, SystemNamespace: "vela-system"}).inputs(context.Background())
	require.NoError(t, err)
	got := map[string]roles.Definition{}
	for _, d := range in.Definitions {
		got[d.Name] = d
	}
	require.Len(t, got, 3)
	require.Equal(t, "componentdefinitions", got["acme-web-v1-web"].Kind.Resource)
	require.Equal(t, "acme-web/v1/web", got["acme-web-v1-web"].Type)
	require.Equal(t, "workflowstepdefinitions", got["restart"].Kind.Resource)
	require.Equal(t, "traitdefinitions", got["scaler"].Kind.Resource)
}
