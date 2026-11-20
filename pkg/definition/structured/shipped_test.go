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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/util/singleton"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/cuetest"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

func TestMain(m *testing.M) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	singleton.KubeClient.Set(fake.NewClientBuilder().Build())
	os.Exit(m.Run())
}

const shipped = "../../../vela-templates/definitions/internal"

// Each port in testdata/shipped passes the shipped definition's own tests and
// lowers to the same definition, template aside.
func TestShippedPorts(t *testing.T) {
	for _, mode := range []struct {
		name string
		mode structured.Strategy
	}{{"lowering", structured.Lowering}, {"conversion", structured.Conversion}} {
		t.Run(mode.name, func(t *testing.T) {
			structured.Mode = mode.mode
			defer func() { structured.Mode = structured.Lowering }()
			shippedPorts(t)
		})
	}
}

func shippedPorts(t *testing.T) {
	ports, err := filepath.Glob("testdata/shipped/*.cue")
	require.NoError(t, err)
	require.NotEmpty(t, ports)
	for _, port := range ports {
		name := strings.TrimSuffix(filepath.Base(port), ".cue")
		t.Run(name, func(t *testing.T) {
			original, err := filepath.Glob(filepath.Join(shipped, "*", name+".cue"))
			require.NoError(t, err)
			require.Len(t, original, 1)

			want, got := load(t, original[0]), load(t, port)
			require.Equal(t, want.GetName(), got.GetName())
			require.Equal(t, want.GetType(), got.GetType())
			require.Equal(t, comparable(t, want), comparable(t, got))

			dir := t.TempDir()
			copyFile(t, port, filepath.Join(dir, name+".cue"))
			copyFile(t, strings.TrimSuffix(original[0], ".cue")+"_test.cue", filepath.Join(dir, name+"_test.cue"))
			suites, err := cuetest.Load(dir)
			require.NoError(t, err)
			ran := 0
			for _, s := range suites {
				require.NoError(t, s.Err)
				var run []*cuetest.Case
				for _, c := range s.Cases {
					if !c.Pending {
						run = append(run, c)
					}
				}
				for i, o := range s.Evaluate(run, cuetest.RunOptions{}) {
					require.Emptyf(t, o.Failures, "%s", run[i].Name)
				}
				ran += len(run)
			}
			t.Logf("%d shipped cases pass", ran)
		})
	}
}

func load(t *testing.T, file string) *definition.Definition {
	src, err := os.ReadFile(file)
	require.NoError(t, err)
	def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.NoError(t, def.FromCUEString(string(src), nil))
	return def
}

// comparable is the definition with the parts written as CUE source removed,
// since the shipped tests prove those behave the same.
func comparable(t *testing.T, def *definition.Definition) map[string]any {
	obj := def.DeepCopy().Object
	unstructured.RemoveNestedField(obj, "spec", "schematic")
	unstructured.RemoveNestedField(obj, "spec", "status")
	return obj
}

func copyFile(t *testing.T, from, to string) {
	bs, err := os.ReadFile(from)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(to, bs, 0o600))
}
