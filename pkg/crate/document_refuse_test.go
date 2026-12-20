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

package crate

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// refuseBase is a crate document that reads: one line with a component as
// CUE and one as a document, and an object at each level.
func refuseBase(t *testing.T) map[string]any {
	dir := t.TempDir()
	for p, s := range map[string]string{
		"_crate.cue":      "crate: \"refuse\"\nversion: \"1.0.0\"\n",
		"v1/_version.cue": "apiVersion: \"v1\"\n",
		"v1/definitions/thing.cue": `"thing": {
	type: "component"
	attributes: workload: type: "autodetects.core.oam.dev"
}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: x: parameter.x}
	parameter: x: *"d" | string
}
`,
		"auxiliary/crate-wide.yaml": "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: crate-wide\n  namespace: vela-system\n",
		"v1/auxiliary/line.yaml":    "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: line\n  namespace: vela-system\n",
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600))
	}
	doc, _, err := TreeDocument(os.DirFS(dir))
	require.NoError(t, err)
	_, err = ReadDocument(doc)
	require.NoError(t, err)
	var v map[string]any
	require.NoError(t, json.Unmarshal(doc, &v))
	// The SDKs publish a definition as a document; trees, as CUE.
	l := v["lines"].([]any)[0].(map[string]any)
	l["definitions"] = append(l["definitions"].([]any), map[string]any{
		"kind": "component", "name": "other",
		"spec": map[string]any{
			"description": "",
			"workload": map[string]any{
				"type":     "autodetects.core.oam.dev",
				"resource": map[string]any{"apiVersion": "v1", "kind": "ConfigMap", "data": map[string]any{"x": map[string]any{"$cue": "params.x.value"}}},
			},
			"params": map[string]any{"x": map[string]any{"type": map[string]any{"$cue": "string"}, "default": "d"}},
		},
	})
	bs, err := json.Marshal(v)
	require.NoError(t, err)
	_, err = ReadDocument(bs)
	require.NoError(t, err)
	return v
}

// A crate document that is not a crate is refused with the reason, as the
// tree it could have been written as would be.
func TestReadDocumentRefuses(t *testing.T) {
	line := func(d map[string]any) map[string]any { return d["lines"].([]any)[0].(map[string]any) }
	def := func(d map[string]any) map[string]any { return line(d)["definitions"].([]any)[1].(map[string]any) }
	obj := func(d map[string]any) map[string]any { return d["auxiliary"].([]any)[0].(map[string]any) }
	lineObj := func(d map[string]any) map[string]any { return line(d)["resources"].([]any)[0].(map[string]any) }
	for _, c := range []struct {
		name, want string
		edit       func(map[string]any)
	}{
		{"a crate name that is not a DNS label", "crate", func(d map[string]any) { d["crate"] = "Not_A_Name" }},
		{"a version that is not semver", "version", func(d map[string]any) { d["version"] = "1.0" }},
		{"no lines", "no API lines", func(d map[string]any) { d["lines"] = []any{} }},
		{"a crate placement that is neither hub nor runtime", "placement", func(d map[string]any) { d["placement"] = "moon" }},
		{"a line version that is not an API version", "V1", func(d map[string]any) { line(d)["apiVersion"] = "V1" }},
		{"one line twice", "declared twice", func(d map[string]any) { d["lines"] = append(d["lines"].([]any), line(d)) }},
		{"a line placement that is neither hub nor runtime", "placement", func(d map[string]any) { line(d)["placement"] = "moon" }},
		{"a line with no definitions", "has no definitions", func(d map[string]any) { line(d)["definitions"] = []any{} }},
		{"a definition of no kind", "definition 1", func(d map[string]any) { delete(def(d), "kind") }},
		{"a definition of an unknown kind", "definition 1", func(d map[string]any) { def(d)["kind"] = "gizmo" }},
		{"a definition with no name", "definition 1", func(d map[string]any) { delete(def(d), "name") }},
		{"a definition whose spec does not compile", "definition 1", func(d map[string]any) {
			def(d)["spec"].(map[string]any)["workload"] = map[string]any{"$cue": "{"}
		}},
		{"two definitions of one name", "names two members", func(d map[string]any) {
			line(d)["definitions"] = append(line(d)["definitions"].([]any), def(d))
		}},
		{"a package and a definition of one name", "names two members", func(d map[string]any) {
			line(d)["packages"] = []any{map[string]any{"name": "other", "templates": map[string]any{"main.cue": "package other\nx: 1\n"}}}
		}},
		{"a definition as CUE that does not parse", "definition 0", func(d map[string]any) {
			line(d)["definitions"].([]any)[0] = "\"thing\": {"
		}},
		{"a definition as CUE that is not a definition", "definition 0", func(d map[string]any) {
			line(d)["definitions"].([]any)[0] = "x: 1\n"
		}},
		{"an install that is not a component", "not a component", func(d map[string]any) {
			src := map[string]any{}
			for k, v := range def(d) {
				src[k] = v
			}
			src["kind"] = "trait"
			src["spec"] = map[string]any{"patch": map[string]any{}}
			d["install"] = src
		}},
		{"a crate object placed nowhere", "placement", func(d map[string]any) {
			obj(d)["metadata"].(map[string]any)["annotations"] = map[string]any{"resource.oam.dev/placement": "moon"}
		}},
		{"a line object placed nowhere", "placement", func(d map[string]any) {
			lineObj(d)["metadata"].(map[string]any)["annotations"] = map[string]any{"resource.oam.dev/placement": "moon"}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			d := refuseBase(t)
			c.edit(d)
			bs, err := json.Marshal(d)
			require.NoError(t, err)
			_, err = ReadDocument(bs)
			require.Error(t, err)
			require.Contains(t, err.Error(), c.want)
		})
	}
	t.Run("not JSON", func(t *testing.T) {
		_, err := ReadDocument([]byte("crate: refuse"))
		require.ErrorContains(t, err, DocumentFileName)
	})
}

// A definition member's labels and annotations are on the object it installs
// as, whether it was written as CUE or published as a document.
func TestDocumentDefinitionsKeepTheirMetadata(t *testing.T) {
	d := refuseBase(t)
	line := d["lines"].([]any)[0].(map[string]any)
	doc := line["definitions"].([]any)[1].(map[string]any)
	doc["spec"].(map[string]any)["annotations"] = map[string]any{"resource.oam.dev/placement": "runtime", "definition.oam.dev/redispatch-on-workflow-run": "true"}
	doc["spec"].(map[string]any)["labels"] = map[string]any{"custom.definition.oam.dev/team": "store"}
	bs, err := json.Marshal(d)
	require.NoError(t, err)
	c, err := ReadDocument(bs)
	require.NoError(t, err)
	var got map[string]interface{}
	for _, obj := range c.Lines["v1"].Definitions {
		if nameOf(obj) == "other" {
			got = obj
		}
	}
	require.NotNil(t, got)
	meta := got["metadata"].(map[string]interface{})
	require.Equal(t, map[string]interface{}{"resource.oam.dev/placement": "runtime", "definition.oam.dev/redispatch-on-workflow-run": "true"}, meta["annotations"])
	require.Equal(t, map[string]interface{}{"custom.definition.oam.dev/team": "store"}, meta["labels"])
}

// A Definition from a document carries its description as the annotation the
// CLI and VelaUX read, as a legacy definition does; one set by hand stays.
func TestDocumentDefinitionsCarryTheirDescription(t *testing.T) {
	annotations := func(set func(spec map[string]any)) map[string]interface{} {
		d := refuseBase(t)
		spec := d["lines"].([]any)[0].(map[string]any)["definitions"].([]any)[1].(map[string]any)["spec"].(map[string]any)
		set(spec)
		bs, err := json.Marshal(d)
		require.NoError(t, err)
		c, err := ReadDocument(bs)
		require.NoError(t, err)
		for _, obj := range c.Lines["v1"].Definitions {
			if nameOf(obj) == "other" {
				a, _ := obj["metadata"].(map[string]interface{})["annotations"].(map[string]interface{})
				return a
			}
		}
		t.Fatal("other not installed")
		return nil
	}
	require.Equal(t, map[string]interface{}{"definition.oam.dev/description": "A note."},
		annotations(func(spec map[string]any) { spec["description"] = "A note." }))
	require.Empty(t, annotations(func(map[string]any) {}), "no description, no annotation")
	require.Equal(t, map[string]interface{}{"definition.oam.dev/alias": "nt"},
		annotations(func(spec map[string]any) { spec["alias"] = "nt" }), "an alias too")
	require.Equal(t, map[string]interface{}{"definition.oam.dev/description": "By hand."},
		annotations(func(spec map[string]any) {
			spec["description"] = "A note."
			spec["annotations"] = map[string]any{"definition.oam.dev/description": "By hand."}
		}))
}
