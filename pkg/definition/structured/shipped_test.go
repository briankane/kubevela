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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/util/singleton"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/cuetest"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/schema"
)

func TestMain(m *testing.M) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	singleton.KubeClient.Set(fake.NewClientBuilder().Build())
	// Ports run from a temporary directory, so the harness cannot find the
	// chart's CRDs above them; the config.oam.dev ones stay out, as there.
	crds, _ := filepath.Glob("../../../charts/vela-core/crds/*.yaml")
	for _, c := range crds {
		if !strings.HasPrefix(filepath.Base(c), "config.oam.dev_") {
			cuetest.ExecClusterOptions.CRDs = append(cuetest.ExecClusterOptions.CRDs, c)
		}
	}
	code := m.Run()
	_ = cuetest.StopExecCluster()
	os.Exit(code)
}

const shipped = "../../../vela-templates/definitions/internal"

// Each definition in testdata/shipped, alone in its file, beside others
// sharing pieces, or in a directory of files compiled together, converts to the shipped definition of its name, template
// aside, and passes that definition's own tests.
func TestShippedPorts(t *testing.T) {
	entries, err := filepath.Glob("testdata/shipped/*")
	require.NoError(t, err)
	require.NotEmpty(t, entries)
	for _, entry := range entries {
		defs, err := loadPorts(entry)
		if err != nil {
			t.Run(filepath.Base(entry), func(t *testing.T) { require.NoError(t, err) })
			continue
		}
		for name, port := range defs {
			t.Run(name, func(t *testing.T) { shippedPort(t, name, port, portReads[name]...) })
		}
	}
}

// loadPorts reads a port file, or a directory of files compiled together.
func loadPorts(entry string) (map[string]string, error) {
	if info, err := os.Stat(entry); err == nil && info.IsDir() {
		return structured.LoadDir(entry)
	}
	if !strings.HasSuffix(entry, ".cue") {
		return nil, nil
	}
	src, err := os.ReadFile(entry)
	if err != nil {
		return nil, err
	}
	defs, ok, err := structured.Split(string(src))
	if err == nil && !ok {
		err = fmt.Errorf("not written against vela/definition")
	}
	return defs, err
}

// portReads are the parameters a shipped template reads but does not declare,
// which its port declares to pass them on, by definition.
var portReads = map[string][]string{"crate": {"lines"}}

// shippedPort checks one ported definition against the shipped one of the same
// name: same header, same published parameter schema, and the shipped tests.
// undeclared are parameters the shipped template reads but does not declare,
// which the port declares in addition.
func shippedPort(t *testing.T, name, port string, undeclared ...string) {
	original, err := filepath.Glob(filepath.Join(shipped, "*", name+".cue"))
	require.NoError(t, err)
	require.Len(t, original, 1)

	want, got := load(t, original[0]), loadString(t, port)
	require.Equal(t, want.GetName(), got.GetName())
	require.Equal(t, want.GetType(), got.GetType())
	require.Equal(t, comparable(t, want), comparable(t, got))
	sameParameters(t, name, want, got, undeclared...)

	testFile := strings.TrimSuffix(original[0], ".cue") + "_test.cue"
	if _, err := os.Stat(testFile); err != nil {
		t.Log("no shipped tests; header and parameters match")
		return
	}
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, name+".cue"), []byte(port), 0o600))
	copyFile(t, testFile, filepath.Join(dir, name+"_test.cue"))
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
}

// sameParameters checks both templates publish the same parameter schema, the
// one the controller generates for docs, forms and admission. A shipped
// template the generator cannot compile whole publishes none; its parameter
// block, compiled alone, is what the port is compared with.
func sameParameters(t *testing.T, name string, want, got *definition.Definition, undeclared ...string) {
	schemaOf := func(def *definition.Definition, alone bool, extra []string) string {
		tmpl, _, err := unstructured.NestedString(def.Object, "spec", "schematic", "cue", "template")
		require.NoError(t, err)
		s, err := schema.ParsePropertiesToSchema(context.Background(), tmpl)
		if err != nil && alone {
			t.Logf("the shipped template publishes no parameter schema (%v); comparing its parameter block alone", err)
			s, err = schema.ParsePropertiesToSchema(context.Background(), parameterBlockOf(t, tmpl))
		}
		require.NoError(t, err)
		bs, err := json.Marshal(s)
		require.NoError(t, err)
		var m any
		require.NoError(t, json.Unmarshal(bs, &m))
		if fix, ok := shippedDefects[name]; ok {
			fix(m)
		}
		// A +ui: line after +usage= runs into the description here; VelaUX
		// lifts hints out of the comment wherever they sit.
		walkSchema(m, func(_ string, prop map[string]any) {
			if d, ok := prop["description"].(string); ok {
				var kept []string
				for _, l := range strings.Split(d, "\n") {
					if !strings.HasPrefix(strings.TrimSpace(l), "+ui:") {
						kept = append(kept, l)
					}
				}
				prop["description"] = strings.Join(kept, "\n")
			}
		})
		props, _ := m.(map[string]any)["properties"].(map[string]any)
		for _, x := range extra {
			require.Contains(t, props, x, "the undeclared parameter %s is declared", x)
			delete(props, x)
		}
		sortRequired(m)
		bs, err = json.MarshalIndent(m, "", "  ")
		require.NoError(t, err)
		return string(bs)
	}
	require.JSONEq(t, schemaOf(want, true, nil), schemaOf(got, false, undeclared))
}

// shippedDefects correct a shipped definition's parameter schema, and its
// port's, where it has something only its layout gives it, which no SDK
// port can publish, by definition name.
var shippedDefects = map[string]func(schema any){
	// The comment closing chart's struct, commented-out CUE for a future
	// postRender, is also the last field's: cache's description has it.
	"helmchart": func(schema any) {
		walkSchema(schema, func(key string, prop map[string]any) {
			if d, ok := prop["description"].(string); ok && key == "cache" {
				prop["description"], _, _ = strings.Cut(d, "\n")
			}
		})
	},
}

// walkSchema calls f with each property of an OpenAPI schema, at any depth.
func walkSchema(schema any, f func(key string, prop map[string]any)) {
	m, ok := schema.(map[string]any)
	if !ok {
		return
	}
	props, _ := m["properties"].(map[string]any)
	for k, p := range props {
		if pm, ok := p.(map[string]any); ok {
			f(k, pm)
			walkSchema(pm, f)
		}
	}
	walkSchema(m["items"], f)
}

// parameterBlockOf is a template less everything but its lets, #definitions
// and parameter, and the imports those read.
func parameterBlockOf(t *testing.T, tmpl string) string {
	f, err := parser.ParseFile("-", tmpl, parser.ParseComments)
	require.NoError(t, err)
	var keep []ast.Decl
	var specs []*ast.ImportSpec
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.ImportDecl:
			specs = append(specs, d.Specs...)
		case *ast.LetClause:
			keep = append(keep, d)
		case *ast.Field:
			if name, _, _ := ast.LabelName(d.Label); name == "parameter" || strings.HasPrefix(name, "#") {
				keep = append(keep, d)
			}
		}
	}
	bs, err := format.Node(&ast.File{Decls: keep})
	require.NoError(t, err)
	var imports strings.Builder
	for _, sp := range specs {
		path := strings.Trim(sp.Path.Value, `"`)
		name := path[strings.LastIndex(path, "/")+1:]
		if sp.Name != nil {
			name = sp.Name.Name
		}
		if strings.Contains(string(bs), name+".") {
			fmt.Fprintf(&imports, "import %s %s\n", name, sp.Path.Value)
		}
	}
	return imports.String() + string(bs)
}

// sortRequired orders every required list, whose order means nothing.
func sortRequired(v any) {
	switch v := v.(type) {
	case map[string]any:
		for k, e := range v {
			if l, ok := e.([]any); ok && k == "required" {
				sort.Slice(l, func(i, j int) bool { return fmt.Sprint(l[i]) < fmt.Sprint(l[j]) })
				continue
			}
			sortRequired(e)
		}
	case []any:
		for _, e := range v {
			sortRequired(e)
		}
	}
}

func load(t *testing.T, file string) *definition.Definition {
	src, err := os.ReadFile(file)
	require.NoError(t, err)
	return loadString(t, string(src))
}

func loadString(t *testing.T, src string) *definition.Definition {
	def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.NoError(t, def.FromCUEString(src, nil))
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
