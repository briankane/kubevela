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
	"context"
	"os"
	"path/filepath"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	pkgdef "github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"github.com/oam-dev/kubevela/pkg/definition/sdk/ported"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

func TestDefinitionDecompile(t *testing.T) {
	doc, err := ported.Scaler()
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "scaler.json")
	require.NoError(t, os.WriteFile(path, doc, 0o600))
	for lang, want := range map[string]string{
		"go":         `func Scaler() ([]byte, error)`,
		"typescript": `defineTrait({`,
		"python":     `print(define_trait(`,
		"kotlin":     `fun scaler(): String = defineTrait(`,
		"rust":       `pub fn scaler() -> String`,
	} {
		t.Run(lang, func(t *testing.T) {
			cmd := NewDefinitionDecompileCommand(common.Args{})
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetArgs([]string{path, "--lang", lang})
			require.NoError(t, cmd.Execute())
			require.Contains(t, out.String(), want)
		})
	}
	t.Run("CUE no SDK types is named", func(t *testing.T) {
		doc, err := sdk.TraitDefinition{
			Name:   "seeded",
			Params: sdk.Decl(sdk.Obj{{"replicas", sdk.Int().Default(4)}}),
			More:   sdk.Obj{{"patch", sdk.Obj{{"seed", sdk.Raw(`'\x00'`)}}}},
		}.Publish()
		require.NoError(t, err)
		raw := filepath.Join(t.TempDir(), "seeded.json")
		require.NoError(t, os.WriteFile(raw, doc, 0o600))
		cmd := NewDefinitionDecompileCommand(common.Args{})
		var out, stderr bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&stderr)
		cmd.SetArgs([]string{raw, "--lang", "rust"})
		require.NoError(t, cmd.Execute())
		require.Contains(t, out.String(), `'\\x00'`)
		require.Equal(t, "seeded: 1 part(s) written as raw CUE, which no SDK says in its own terms:\n  '\\x00'\n", stderr.String())
	})
	t.Run("a typed definition names none", func(t *testing.T) {
		cmd := NewDefinitionDecompileCommand(common.Args{})
		var stderr bytes.Buffer
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&stderr)
		cmd.SetArgs([]string{path})
		require.NoError(t, cmd.Execute())
		require.Empty(t, stderr.String())
	})
	t.Run("an unknown language", func(t *testing.T) {
		cmd := NewDefinitionDecompileCommand(common.Args{})
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs([]string{path, "--lang", "cobol"})
		require.ErrorContains(t, cmd.Execute(), "one of go, typescript")
	})
}

func TestDefinitionDecompileADefinition(t *testing.T) {
	doc, err := ported.Scaler()
	require.NoError(t, err)
	src, err := structured.FromJSON(doc)
	require.NoError(t, err)
	spec, _, err := structured.Read(src, func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	def := &v2alpha1.Definition{
		TypeMeta:   metav1.TypeMeta{APIVersion: v2alpha1.SchemeGroupVersion.String(), Kind: v2alpha1.DefinitionKind},
		ObjectMeta: metav1.ObjectMeta{Name: "scaler", Namespace: "vela-system"},
		Spec:       *spec,
	}
	run := func(t *testing.T, c common.Args, args ...string) string {
		cmd := NewDefinitionDecompileCommand(c)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs(args)
		require.NoError(t, cmd.Execute())
		return out.String()
	}
	t.Run("from a file", func(t *testing.T) {
		bs, err := yaml.Marshal(def)
		require.NoError(t, err)
		path := filepath.Join(t.TempDir(), "scaler-definition.yaml")
		require.NoError(t, os.WriteFile(path, bs, 0o600))
		require.Contains(t, run(t, common.Args{}, path, "--lang", "python"), `print(define_trait(`)
	})
	t.Run("from the cluster", func(t *testing.T) {
		c := common.Args{}
		c.SetClient(fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(def).Build())
		require.Contains(t, run(t, c, "scaler", "--lang", "go"), `func Scaler() ([]byte, error)`)
	})
	t.Run("a name the cluster does not have", func(t *testing.T) {
		c := common.Args{}
		c.SetClient(fake.NewClientBuilder().WithScheme(common.Scheme).Build())
		cmd := NewDefinitionDecompileCommand(c)
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs([]string{"scaler"})
		require.ErrorContains(t, cmd.Execute(), "no Definition or X-Definition named scaler")
	})
}

// An X-Definition of the earlier kinds decompiles by way of the Definition
// form, from CUE, from YAML and from the cluster.
func TestDefinitionDecompileALegacyDefinition(t *testing.T) {
	shipped := "../../vela-templates/definitions/internal"
	src, err := os.ReadFile(filepath.Join(shipped, "trait", "scaler.cue"))
	require.NoError(t, err)
	legacy := &pkgdef.Definition{}
	require.NoError(t, legacy.FromCUEString(string(src), nil))
	legacy.SetNamespace("vela-system")
	run := func(t *testing.T, c common.Args, args ...string) (string, error) {
		cmd := NewDefinitionDecompileCommand(c)
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs(args)
		err := cmd.Execute()
		return out.String(), err
	}
	t.Run("from CUE", func(t *testing.T) {
		out, err := run(t, common.Args{}, filepath.Join(shipped, "trait", "scaler.cue"), "--lang", "kotlin")
		require.NoError(t, err)
		require.Contains(t, out, "defineTrait(")
	})
	t.Run("from YAML", func(t *testing.T) {
		bs, err := yaml.Marshal(legacy.Object)
		require.NoError(t, err)
		path := filepath.Join(t.TempDir(), "scaler.yaml")
		require.NoError(t, os.WriteFile(path, bs, 0o600))
		out, err := run(t, common.Args{}, path, "--lang", "python")
		require.NoError(t, err)
		require.Contains(t, out, "print(define_trait(")
	})
	t.Run("from the cluster", func(t *testing.T) {
		c := common.Args{}
		c.SetClient(fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(&legacy.Unstructured).Build())
		out, err := run(t, c, "scaler", "--lang", "go")
		require.NoError(t, err)
		require.Contains(t, out, "func Scaler() ([]byte, error)")
	})
	t.Run("a parameter that is not named parameters", func(t *testing.T) {
		out, err := run(t, common.Args{}, filepath.Join(shipped, "trait", "labels.cue"), "--lang", "go")
		require.NoError(t, err)
		require.Contains(t, out, "Parameter: sdk.Obj{")
	})
}
