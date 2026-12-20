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

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestDefGenTypes(t *testing.T) {
	gadget := &apiextv1.CustomResourceDefinition{
		ObjectMeta: metav1.ObjectMeta{Name: "gadgets.example.com"},
		Spec: apiextv1.CustomResourceDefinitionSpec{
			Group: "example.com",
			Names: apiextv1.CustomResourceDefinitionNames{Kind: "Gadget", Plural: "gadgets"},
			Scope: apiextv1.NamespaceScoped,
			Versions: []apiextv1.CustomResourceDefinitionVersion{{
				Name: "v1", Served: true, Storage: true,
				Schema: &apiextv1.CustomResourceValidation{OpenAPIV3Schema: &apiextv1.JSONSchemaProps{
					Type: "object",
					Properties: map[string]apiextv1.JSONSchemaProps{
						"spec": {Type: "object", Properties: map[string]apiextv1.JSONSchemaProps{"color": {Type: "string"}}},
					},
				}},
			}},
		},
	}
	args := common.Args{}
	args.SetClient(fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(gadget).Build())

	run := func(flags ...string) (string, error) {
		cmd := NewDefinitionGenTypesCommand(args)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&out)
		cmd.SetArgs(flags)
		err := cmd.Execute()
		return out.String(), err
	}

	dir := t.TempDir()
	widget, err := filepath.Abs("../../pkg/definition/structured/testdata/crds/widget.yaml")
	require.NoError(t, err)
	out, err := run("-f", widget, "--crd", "gadgets.example.com", "--lang", "cue", "-o", dir)
	require.NoError(t, err, out)
	require.Contains(t, out, filepath.Join(dir, "example.cue"))
	code, err := os.ReadFile(filepath.Join(dir, "example.cue"))
	require.NoError(t, err)
	require.Contains(t, string(code), "#Gadget: {")
	require.Contains(t, string(code), "#Widget: {")

	out, err = run("-f", widget, "--lang", "go", "--go-package", "widgets", "-o", dir)
	require.NoError(t, err, out)
	code, err = os.ReadFile(filepath.Join(dir, "widgets_types_gen.go"))
	require.NoError(t, err)
	require.Contains(t, string(code), "package widgets")
	require.Contains(t, string(code), "func NewWidget(o Widget) Widget")

	_, err = run("--crd", "missing.example.com", "-o", dir)
	require.ErrorContains(t, err, "reading CRD missing.example.com")
	_, err = run("-o", dir)
	require.ErrorContains(t, err, "no CRDs")
	_, err = run("-f", widget, "--lang", "java", "-o", dir)
	require.ErrorContains(t, err, `no SDK for "java"`)
}
