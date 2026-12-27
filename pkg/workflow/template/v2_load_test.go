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

package template_test

import (
	"context"
	"os"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
	"github.com/oam-dev/kubevela/pkg/workflow/template"
)

// A workflow step with no WorkflowStepDefinition but a Definitions 2.0
// Definition is served to the workflow engine as its prepared program: run
// lifted to the top level, parameters read as parameter.
func TestLoadDefinitionsV2Step(t *testing.T) {
	src, err := os.ReadFile("../../definition/structured/testdata/shipped/apply-deployment.cue")
	require.NoError(t, err)
	spec, ok, err := structured.Read(string(src), func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)

	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(&v2alpha1.Definition{
		ObjectMeta: metav1.ObjectMeta{Name: "apply-deployment", Namespace: oam.SystemDefinitionNamespace},
		Spec:       *spec,
	}).Build()

	got, err := template.NewWorkflowStepTemplateLoader(cli, nil).LoadTemplate(context.Background(), "apply-deployment")
	require.NoError(t, err)
	require.Contains(t, got, "import (")
	require.Contains(t, got, "\"vela/kube\"")
	require.Contains(t, got, "output: kube.#Apply & {")
	require.Contains(t, got, "wait: builtin.#ConditionalWait & {")
	require.Contains(t, got, `parameter["replicas"]`)
	require.NotContains(t, got, "params.replicas.value")
}
