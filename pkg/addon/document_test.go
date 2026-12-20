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

package addon

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// demoDocument is an addon document saying every part of an addon.
func demoDocument() map[string]any {
	return map[string]any{
		"addon": "demo", "version": "1.0.0", "description": "A demo.",
		"metadata": map[string]any{
			"tags":         []any{"demo"},
			"system":       map[string]any{"vela": ">=1.9.0"},
			"dependencies": []any{map[string]any{"name": "fluxcd"}},
			"invisible":    true,
		},
		"application": map[string]any{
			"imports": []any{"strings"},
			"fields": map[string]any{
				"parameter": map[string]any{
					"$doc replicas": "+usage=Number of replicas",
					"replicas":      map[string]any{"$default": []any{1, map[string]any{"$cue": "int"}}},
					"name?":         map[string]any{"$cue": "string"},
				},
				"_ns": "demo-system",
				"output": map[string]any{
					"apiVersion": "core.oam.dev/v1beta1",
					"kind":       "Application",
					"spec": map[string]any{"components": []any{map[string]any{
						"name": "cm", "type": "k8s-objects",
						"properties": map[string]any{"objects": []any{map[string]any{
							"apiVersion": "v1", "kind": "ConfigMap",
							"metadata": map[string]any{
								"name":      map[string]any{"$cue": `strings.ToLower("DEMO")`},
								"namespace": map[string]any{"$cue": "_ns"},
							},
							"data": map[string]any{
								"replicas":                  map[string]any{"$cue": `"\(parameter.replicas)"`},
								"$if parameter.name != _|_": map[string]any{"name": map[string]any{"$cue": "parameter.name"}},
							},
						}}},
					}}},
				},
			},
		},
		"definitions": []any{map[string]any{
			"kind": "component", "name": "demo-cm",
			"spec": map[string]any{
				"description": "A demo ConfigMap.",
				"workload": map[string]any{
					"type":     "autodetects.core.oam.dev",
					"resource": map[string]any{"apiVersion": "v1", "kind": "ConfigMap", "data": map[string]any{"x": map[string]any{"$cue": "params.x.value"}}},
				},
				"params": map[string]any{"x": map[string]any{"type": map[string]any{"$cue": "string"}, "default": "d"}},
			},
		}},
		"resources": map[string]any{
			"extra": map[string]any{"apiVersion": "v1", "kind": "ConfigMap", "metadata": map[string]any{"name": "extra"}},
		},
		"schemas": map[string]any{"component-uischema-demo-cm.yaml": "- jsonKey: x\n  label: X\n"},
		"files": map[string]any{
			"README.md":                 "# Demo\n",
			"views/demo-view.cue":       "import (\n\t\"vela/ql\"\n)\n\nparameter: appName: string\nresources: ql.#ListResourcesInApp & {app: name: parameter.appName}\nstatus: list: resources.list\n",
			"definitions/legacy-tf.cue": "\"legacy-tf\": {\n\ttype: \"component\"\n\tattributes: workload: type: \"autodetects.core.oam.dev\"\n}\ntemplate: {\n\toutput: {apiVersion: \"v1\", kind: \"ConfigMap\"}\n\tparameter: {}\n}\n",
		},
	}
}

func writeDemo(t *testing.T, doc map[string]any) (string, error) {
	t.Helper()
	bs, err := json.Marshal(doc)
	require.NoError(t, err)
	dir := filepath.Join(t.TempDir(), "demo")
	return dir, WriteDocumentDir(bs, dir)
}

// An addon document says a whole addon: the directory it writes loads and
// renders as the addon it describes.
func TestWriteDocumentDirWritesTheWholeAddon(t *testing.T) {
	dir, err := writeDemo(t, demoDocument())
	require.NoError(t, err)

	pkg, err := LoadLocalInstallPackage("demo", dir)
	require.NoError(t, err)
	require.Equal(t, "A demo.", pkg.Description)
	require.Equal(t, []string{"demo"}, pkg.Tags)
	require.Equal(t, ">=1.9.0", pkg.SystemRequirements.VelaVersion)
	require.Len(t, pkg.Dependencies, 1)
	require.True(t, pkg.Invisible)

	cli := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	app, _, err := RenderApp(context.Background(), pkg, cli, map[string]interface{}{"name": "n"})
	require.NoError(t, err)
	var cm map[string]any
	names := []string{}
	for _, c := range app.Spec.Components {
		names = append(names, c.Name)
		if c.Name == "cm" {
			var props struct {
				Objects []map[string]any `json:"objects"`
			}
			require.NoError(t, json.Unmarshal(c.Properties.Raw, &props))
			cm = props.Objects[0]
		}
	}
	require.Contains(t, names, "demo-resources", "resources/ renders as its k8s-objects component")
	require.Equal(t, map[string]any{"replicas": "1", "name": "n"}, cm["data"])
	require.Equal(t, map[string]any{"name": "demo", "namespace": "demo-system"}, cm["metadata"])

	defs, err := RenderDefinitions(pkg, nil)
	require.NoError(t, err)
	kinds := map[string]string{}
	for _, d := range defs {
		kinds[d.GetName()] = d.GetKind()
	}
	require.Equal(t, map[string]string{"demo-cm": "Definition", "legacy-tf": "ComponentDefinition"}, kinds)
	for _, d := range defs {
		if d.GetName() == "demo-cm" {
			require.Equal(t, "A demo ConfigMap.", d.GetAnnotations()["definition.oam.dev/description"])
		}
	}

	schemas, err := RenderDefinitionSchema(pkg)
	require.NoError(t, err)
	require.Len(t, schemas, 1)

	readme, err := os.ReadFile(filepath.Join(dir, "README.md"))
	require.NoError(t, err)
	require.Equal(t, "# Demo\n", string(readme))
	views, err := RenderViews(context.Background(), pkg)
	require.NoError(t, err)
	require.Len(t, views, 1)
}

// A document that would write outside the addon, or write one file twice,
// writes nothing.
func TestWriteDocumentDirRefusesBeforeWriting(t *testing.T) {
	for name, set := range map[string]func(map[string]any){
		"a path out of the addon": func(d map[string]any) { d["files"].(map[string]any)["../escape"] = "x" },
		"an absolute path":        func(d map[string]any) { d["files"].(map[string]any)["/etc/x"] = "x" },
		"a file the document writes itself": func(d map[string]any) {
			d["files"].(map[string]any)["definitions/demo-cm.yaml"] = "x"
		},
		"metadata naming another addon": func(d map[string]any) { d["metadata"].(map[string]any)["name"] = "other" },
		"a definition that does not read": func(d map[string]any) {
			d["definitions"] = []any{map[string]any{"kind": "component", "name": "bad", "spec": map[string]any{"nope": 1}}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			doc := demoDocument()
			set(doc)
			dir, err := writeDemo(t, doc)
			require.Error(t, err)
			_, statErr := os.Stat(dir)
			require.True(t, os.IsNotExist(statErr), "nothing written")
		})
	}
}
