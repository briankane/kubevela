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

package structured_test

import (
	"context"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// Files compiled together follow CUE's package rules.
func TestDirectory(t *testing.T) {
	base := `package web
import "vela/definition"
// _Web is the mixin both definitions extend, from another file.
_Web: definition.#Component & {
	params: image: {type: string, required: true}
	workload: resource: {apiVersion: "v1", kind: "ConfigMap", data: {image: params.image.value, tag: suffix}}
}
let suffix = "base"
`
	t.Run("a hidden mixin and #definitions are shared; each file keeps its own lets", func(t *testing.T) {
		defs, err := structured.SplitFiles(map[string]string{
			"base.cue": base,
			"a.cue":    "package web\nlet suffix = \"a\"\na: _Web & {description: \"a\", workload: resource: data: mine: suffix}\n",
			"b.cue":    "package web\nb: _Web & {description: \"b\"}\n",
		})
		require.NoError(t, err)
		require.Len(t, defs, 2)
		for name, want := range map[string]map[string]string{
			"a": {"output.data.tag": "base", "output.data.mine": "a"},
			"b": {"output.data.tag": "base"},
		} {
			def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
			require.NoError(t, def.FromCUEString(defs[name], nil), name)
			tmpl, _, _ := unstructured.NestedString(def.Object, "spec", "schematic", "cue", "template")
			v, err := providers.DefaultCompiler.Get().CompileString(context.Background(), tmpl+"\nparameter: image: \"nginx\"\ncontext: name: \"x\"\n")
			require.NoError(t, err)
			for path, val := range want {
				got, err := v.LookupPath(cue.ParsePath(path)).String()
				require.NoError(t, err, "%s %s", name, path)
				require.Equal(t, val, got, "%s %s", name, path)
			}
		}
	})

	t.Run("another file's let is refused", func(t *testing.T) {
		_, err := structured.SplitFiles(map[string]string{
			"base.cue": base,
			"c.cue":    "package web\nc: _Web & {description: \"c\", workload: resource: data: x: suffix}\n",
		})
		require.ErrorContains(t, err, "suffix is a let in base.cue")
		require.ErrorContains(t, err, "_suffix")
	})

	t.Run("one package", func(t *testing.T) {
		_, err := structured.SplitFiles(map[string]string{"base.cue": base, "d.cue": "package other\n"})
		require.ErrorContains(t, err, "package other")
	})
}
