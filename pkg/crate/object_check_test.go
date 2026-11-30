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

func objectTree(t *testing.T, aux string) string {
	dir := t.TempDir()
	for p, s := range map[string]string{
		"_crate.cue":               "crate: \"objects\"\nversion: \"1.0.0\"\n",
		"v1/_version.cue":          "apiVersion: \"v1\"\n",
		"auxiliary/file.yaml":      aux,
		"v1/definitions/thing.cue": "\"thing\": {\n\ttype: \"component\"\n\tattributes: workload: type: \"autodetects.core.oam.dev\"\n}\ntemplate: {\n\toutput: {apiVersion: \"v1\", kind: \"ConfigMap\"}\n\tparameter: {}\n}\n",
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600))
	}
	return dir
}

// An auxiliary file that is not a Kubernetes object, such as a chart's
// Chart.yaml, is skipped with a warning; one that is part of one is refused,
// naming the file and the field.
func TestTreeObjectsAreWhole(t *testing.T) {
	c, err := ParseCrateDir(objectTree(t, "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: ok\n---\napiVersion: v2\nname: chart\nversion: 1.2.3\n"))
	require.NoError(t, err)
	require.Len(t, c.Auxiliary, 1)
	require.Contains(t, c.Warnings, "auxiliary/file.yaml: a document with no kind or metadata is not a Kubernetes object and is skipped")

	for aux, want := range map[string]string{
		"kind: ConfigMap\nmetadata:\n  name: a\n":                    "auxiliary/file.yaml: ConfigMap a has no apiVersion",
		"apiVersion: v1\nmetadata:\n  name: a\n":                     "auxiliary/file.yaml: an object named a has no kind",
		"apiVersion: v1\nkind: ConfigMap\n":                          "auxiliary/file.yaml: ConfigMap has no metadata.name",
		"apiVersion: v1\nkind: ConfigMap\nmetadata:\n  labels: {}\n": "auxiliary/file.yaml: ConfigMap has no metadata.name",
		"apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: no\n":   "auxiliary/file.yaml: ConfigMap's metadata.name is false, not a string: YAML reads an unquoted no as a boolean",
		"apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: 123\n":  "auxiliary/file.yaml: ConfigMap's metadata.name is 123, not a string: quote it",
	} {
		_, err := ParseCrateDir(objectTree(t, aux))
		require.ErrorContains(t, err, want, aux)
	}
}

// crate.json names its objects outright, so each one is whole.
func TestDocumentObjectsAreWhole(t *testing.T) {
	for _, tc := range []struct {
		obj  map[string]any
		want string
	}{
		{map[string]any{"kind": "ConfigMap", "metadata": map[string]any{"name": "a"}}, "crate.json: auxiliary[0]: ConfigMap a has no apiVersion"},
		{map[string]any{"apiVersion": "v1", "kind": "ConfigMap"}, "crate.json: auxiliary[0]: ConfigMap has no metadata.name"},
		{map[string]any{"name": "chart"}, "crate.json: auxiliary[0]: has no apiVersion"},
	} {
		d := refuseBase(t)
		d["auxiliary"] = []any{tc.obj}
		bs, err := json.Marshal(d)
		require.NoError(t, err)
		_, err = ReadDocument(bs)
		require.ErrorContains(t, err, tc.want)
	}
	d := refuseBase(t)
	line := d["lines"].([]any)[0].(map[string]any)
	line["resources"] = []any{map[string]any{"apiVersion": "v1", "metadata": map[string]any{"name": "a"}}}
	bs, err := json.Marshal(d)
	require.NoError(t, err)
	_, err = ReadDocument(bs)
	require.ErrorContains(t, err, "resources[0]: an object named a has no kind")
}
