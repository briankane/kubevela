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

package openapigen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/cuetest"
)

// writeGenerated writes what vela def gen-openapi writes for a document:
// definitions, the Package and the tests.
func writeGenerated(t *testing.T, spec, config string) string {
	t.Helper()
	doc, err := LoadSpec(spec)
	require.NoError(t, err)
	cfg, err := LoadConfig(config)
	require.NoError(t, err)
	defs, err := Generate(doc, cfg)
	require.NoError(t, err)
	pkg, err := GeneratePackage(doc, cfg)
	require.NoError(t, err)
	obj, err := PackageObject(cfg, pkg, "vela-system")
	require.NoError(t, err)
	tests, err := GenerateTests(doc, cfg)
	require.NoError(t, err)
	dir := t.TempDir()
	for name, src := range defs {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name+".cue"), src, 0o600))
	}
	for name, src := range tests {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name+"_test.cue"), src, 0o600))
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, PackageFileName(cfg)), obj, 0o600))
	return dir
}

// The tests generated beside each resource pass against the definitions
// generated beside them.
func TestGeneratedTestsPass(t *testing.T) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	for name, doc := range map[string][2]string{
		"dbaas":  {"testdata/dbaas/spec.yaml", "testdata/dbaas/config.yaml"},
		"github": {"testdata/github/spec.json", "testdata/github/config.yaml"},
	} {
		t.Run(name, func(t *testing.T) {
			suites, err := cuetest.Load(writeGenerated(t, doc[0], doc[1]))
			require.NoError(t, err)
			ran := 0
			for _, s := range suites {
				require.NoError(t, s.Err, s.File)
				var cases []*cuetest.Case
				for _, c := range s.Cases {
					if !c.Pending {
						cases = append(cases, c)
					}
				}
				for i, o := range s.Evaluate(cases, cuetest.RunOptions{}) {
					require.Empty(t, o.Failures, cases[i].Name)
					ran++
				}
			}
			require.NotZero(t, ran)
		})
	}
}

func TestGeneratedTestGolden(t *testing.T) {
	doc, err := LoadSpec("testdata/dbaas/spec.yaml")
	require.NoError(t, err)
	cfg, err := LoadConfig("testdata/dbaas/config.yaml")
	require.NoError(t, err)
	tests, err := GenerateTests(doc, cfg)
	require.NoError(t, err)
	golden(t, "dbaas/dbaas-database_test.cue", tests["dbaas-database"])
	require.Contains(t, string(tests["dbaas-backup"]), "@pending(an asynchronous create is not generated yet)")
}

func TestASampleOfASelfReferringSchemaStops(t *testing.T) {
	// Gitea's Repository holds its parent, a Repository.
	repo := &openapi3.Schema{Type: &openapi3.Types{"object"}, Properties: openapi3.Schemas{
		"name": {Value: &openapi3.Schema{Type: &openapi3.Types{"string"}}},
	}}
	repo.Properties["parent"] = &openapi3.SchemaRef{Value: repo}
	repo.Properties["forks"] = &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"array"}, Items: &openapi3.SchemaRef{Value: repo}}}

	got := sampler{}.object("", repo)

	depth := 0
	for level := any(got); level != nil; depth++ {
		m, _ := level.(map[string]any)
		level = nil
		if p, ok := m["parent"].(map[string]any); ok && len(p) > 0 {
			level = p
		}
	}
	require.Equal(t, 4, depth, "the sample nests to the same depth however deep the schema goes")
}
