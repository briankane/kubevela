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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "demo")
	for p, s := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600))
	}
	return dir
}

// roundTrip reads dir as a document, writes it back, and renders both with
// args: the original's Application, the written one's, and the document.
func roundTrip(t *testing.T, dir string, args map[string]interface{}) (want, got *v1beta1.Application, doc Document, warnings []string) {
	t.Helper()
	raw, warnings, err := ReadDocumentDir(os.DirFS(dir))
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &doc))
	out := filepath.Join(t.TempDir(), "demo")
	require.NoError(t, WriteDocumentDir(raw, out))
	render := func(d string) *v1beta1.Application {
		pkg, err := LoadLocalInstallPackage("demo", d)
		require.NoError(t, err)
		cli := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
		app, _, err := RenderApp(context.Background(), pkg, cli, args)
		require.NoError(t, err)
		return app
	}
	return render(dir), render(out), doc, warnings
}

const demoMeta = "name: demo\nversion: 1.0.0\ndescription: A demo.\n"

// An addon read as a document and written back renders the same: its
// package, a component template on its own, objects, definitions and every
// other file, binary ones too.
func TestReadDocumentDirRoundTrip(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"metadata.yaml": demoMeta + "tags: [demo]\n",
		"template.cue": `package main

output: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
	spec: components: [shared]
}
`,
		"resources/shared.cue": `package main

import "strings"

shared: {
	name: "shared"
	type: "k8s-objects"
	properties: objects: [{apiVersion: "v1", kind: "ConfigMap", metadata: name: strings.ToLower(parameter.name)}]
}
`,
		"resources/alone.cue": `output: {
	type: "k8s-objects"
	properties: objects: [{apiVersion: "v1", kind: "ConfigMap", metadata: name: "alone-\(parameter.size)"}]
}
`,
		"parameter.cue": `parameter: {
	// +usage=The name
	name: *"Demo" | string
	size: *"small" | #Size
}

#Size: "small" | "large"
`,
		"resources/obj.yaml":    "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: obj\n",
		"definitions/thing.cue": "\"thing\": {\n\ttype: \"component\"\n\tattributes: workload: type: \"autodetects.core.oam.dev\"\n}\ntemplate: {\n\toutput: {apiVersion: \"v1\", kind: \"ConfigMap\"}\n\tparameter: {}\n}\n",
		"schemas/thing-ui.yaml": "- jsonKey: x\n",
		"README.md":             "# Demo\n",
		"image/pixel.jpg":       "\xff\xd8\xff\xe0\x00",
	})
	want, got, doc, warnings := roundTrip(t, dir, map[string]interface{}{"size": "large"})
	require.Empty(t, warnings)
	require.Equal(t, want.Spec, got.Spec)
	require.Contains(t, doc.Components, "alone", "a resources file outside package main is a component template")
	require.Len(t, doc.Definitions, 1)
	require.Equal(t, map[string]string{"thing-ui.yaml": "- jsonKey: x\n"}, doc.Schemas)
	require.Equal(t, []byte("\xff\xd8\xff\xe0\x00"), doc.BinaryFiles["image/pixel.jpg"])
	require.Equal(t, map[string]string{"README.md": "# Demo\n"}, doc.Files)
	require.Equal(t, map[string]interface{}{"tags": []interface{}{"demo"}}, doc.Metadata)
}

// The loader gives a topology for deployTo to an Application from
// template.yaml, or to its own where there is no template, and none to one
// from template.cue; the written addon keeps whichever it had.
func TestReadDocumentDirKeepsTheTemplateForm(t *testing.T) {
	deployTo := demoMeta + "deployTo:\n  runtimeCluster: true\n"
	for name, files := range map[string]map[string]string{
		"template.yaml": {
			"metadata.yaml": deployTo,
			"template.yaml": "apiVersion: core.oam.dev/v1beta1\nkind: Application\nspec:\n  components: []\n",
		},
		"no template": {"metadata.yaml": deployTo},
		"template.cue": {
			"metadata.yaml": deployTo,
			"template.cue":  "package main\n\noutput: {apiVersion: \"core.oam.dev/v1beta1\", kind: \"Application\", spec: components: []}\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			want, got, _, _ := roundTrip(t, writeTree(t, files), nil)
			require.Equal(t, want.Spec, got.Spec)
			require.Equal(t, name != "template.cue", len(want.Spec.Policies) == 1, "the loader's own rule")
		})
	}
}

// Two definitions of one name, which their legacy kinds keep apart, both
// stay as written.
func TestReadDocumentDirKeepsClashingDefinitionsAsWritten(t *testing.T) {
	def := func(name, typ string) string {
		attrs := "attributes: workload: type: \"autodetects.core.oam.dev\""
		if typ == "trait" {
			attrs = "attributes: {}"
		}
		return "\"" + name + "\": {\n\ttype: \"" + typ + "\"\n\t" + attrs + "\n}\ntemplate: {\n\tparameter: {}\n}\n"
	}
	dir := writeTree(t, map[string]string{
		"metadata.yaml":           demoMeta,
		"definitions/dash.cue":    def("dash", "component"),
		"definitions/dash-tr.cue": def("dash", "trait"),
	})
	raw, warnings, err := ReadDocumentDir(os.DirFS(dir))
	require.NoError(t, err)
	require.Len(t, warnings, 2)
	require.Contains(t, warnings[0], "are all named dash")
	var doc Document
	require.NoError(t, json.Unmarshal(raw, &doc))
	require.Empty(t, doc.Definitions)
	require.Contains(t, doc.Files, "definitions/dash.cue")
	require.Contains(t, doc.Files, "definitions/dash-tr.cue")
}

// An addon written from a document reads back as the same document: its
// definitions, written as Definitions, are definitions again, not files.
func TestReadDocumentDirReadsWrittenDefinitionsBack(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"metadata.yaml":         demoMeta,
		"definitions/thing.cue": "\"thing\": {\n\ttype: \"component\"\n\tattributes: workload: type: \"autodetects.core.oam.dev\"\n}\ntemplate: {\n\toutput: {apiVersion: \"v1\", kind: \"ConfigMap\", data: size: parameter.size}\n\tparameter: size: *\"small\" | string\n}\n",
	})
	first, _, err := ReadDocumentDir(os.DirFS(dir))
	require.NoError(t, err)
	written := filepath.Join(t.TempDir(), "demo")
	require.NoError(t, WriteDocumentDir(first, written))
	again, warnings, err := ReadDocumentDir(os.DirFS(written))
	require.NoError(t, err)
	require.Empty(t, warnings)
	var doc Document
	require.NoError(t, json.Unmarshal(again, &doc))
	require.Empty(t, doc.Files)
	require.Len(t, doc.Definitions, 1)
	rewritten := filepath.Join(t.TempDir(), "demo")
	require.NoError(t, WriteDocumentDir(again, rewritten))
	for _, d := range []string{written, rewritten} {
		entries, err := os.ReadDir(filepath.Join(d, DefinitionsDirName))
		require.NoError(t, err)
		require.Len(t, entries, 1)
	}
	a, err := os.ReadFile(filepath.Join(written, DefinitionsDirName, "thing.yaml"))
	require.NoError(t, err)
	b, err := os.ReadFile(filepath.Join(rewritten, DefinitionsDirName, "thing.yaml"))
	require.NoError(t, err)
	require.Equal(t, string(a), string(b))
}

// An addon's inline crates read as crates, whichever form they are written
// in, and an addon written with one reads back as the document it was
// written from: its crate a crate, and its parameter the crate's install
// parameters, not an application's.
func TestReadDocumentDirReadsInlineCrates(t *testing.T) {
	src, err := ReadCUEAddonFS(os.DirFS("../definition/sdk/crates/acme-web"))
	require.NoError(t, err)
	written := filepath.Join(t.TempDir(), "acme-web")
	require.NoError(t, WriteDocumentDir(src, written))
	got, warnings, err := ReadDocumentDir(os.DirFS(written))
	require.NoError(t, err)
	require.Empty(t, warnings)
	var doc Document
	require.NoError(t, json.Unmarshal(got, &doc))
	require.Len(t, doc.Crates, 1)
	require.Nil(t, doc.Application, "the parameter is the crate's install parameters")
	require.Empty(t, doc.Files)
	rewritten := filepath.Join(t.TempDir(), "acme-web")
	require.NoError(t, WriteDocumentDir(got, rewritten))
	for _, f := range []string{"parameter.cue", "template.cue", "crates/acme-web/crate.json"} {
		a, err := os.ReadFile(filepath.Join(written, f))
		require.NoError(t, err)
		b, err := os.ReadFile(filepath.Join(rewritten, f))
		require.NoError(t, err)
		require.Equal(t, string(a), string(b), f)
	}

	tree, warnings, err := ReadDocumentDir(os.DirFS("../../test/e2e-addon-crate-test/testdata/addons/kit-suite-inline-1.0.0"))
	require.NoError(t, err)
	require.Empty(t, warnings)
	doc = Document{}
	require.NoError(t, json.Unmarshal(tree, &doc))
	require.Len(t, doc.Crates, 2, "two crate trees")
	for p := range doc.Files {
		require.NotContains(t, p, "crates/", "a crate's files are its crate")
	}
}

// An addon with a parameter.cue and no template.cue is written back without
// one: the loader renders its own Application for it, and a template.cue
// with no output would fail to render.
func TestWriteDocumentDirParameterOnly(t *testing.T) {
	src := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(src, MetadataFileName), []byte("name: only-params\nversion: 1.0.0\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(src, GlobalParameterFileName), []byte("parameter: {\n\treplicas: *1 | int\n}\n"), 0o600))
	doc, warnings, err := ReadDocumentDir(os.DirFS(src))
	require.NoError(t, err)
	require.Empty(t, warnings)
	written := filepath.Join(t.TempDir(), "only-params")
	require.NoError(t, WriteDocumentDir(doc, written))
	require.NoFileExists(t, filepath.Join(written, AppTemplateCueFileName))
	require.FileExists(t, filepath.Join(written, GlobalParameterFileName))
}
