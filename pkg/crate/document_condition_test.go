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
	"context"
	"encoding/json"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

// specified is fsys with each line's definition given a spec, which a tree
// document needs.
func specified(fsys fstest.MapFS) fstest.MapFS {
	for _, v := range []string{"v1", "v2"} {
		fsys[v+"/definitions/xrd.yaml"] = &fstest.MapFile{Data: []byte(lineDef + "spec:\n  workload:\n    type: autodetects.core.oam.dev\n  schematic:\n    cue:\n      template: |\n        output: {apiVersion: \"v1\", kind: \"ConfigMap\"}\n")}
	}
	return fsys
}

// A tree's enabled conditions, on the crate and on a line, are carried into
// its document and decide there as in the tree.
func TestTreeDocumentCarriesConditions(t *testing.T) {
	fsys := specified(crossplaneFS("enabled: context.cluster.velaVersion != \"v0.0.0\"\n"))
	doc, _, err := TreeDocument(fsys)
	require.NoError(t, err)
	var d Document
	require.NoError(t, json.Unmarshal(doc, &d))
	require.Contains(t, d.Condition, "enabled: context.cluster.velaVersion")
	for _, l := range d.Lines {
		require.Containsf(t, l.Condition, "enabled: parameter.major", "line %s", l.APIVersion)
	}

	read, err := ReadDocument(doc)
	require.NoError(t, err)
	require.True(t, read.NeedsDecide())
	for _, in := range []Install{{Cluster: cluster(31)}, {Cluster: cluster(29)}, {Cluster: cluster(31), Parameters: map[string]any{"major": 1}}} {
		parsed, err := ParseCrate(fsys)
		require.NoError(t, err)
		fromTree, err := Decide(context.Background(), parsed, in, nil)
		require.NoError(t, err)
		fromDoc, err := Decide(context.Background(), read, in, nil)
		require.NoError(t, err)
		require.Equal(t, enabledLineNames(fromTree), enabledLineNames(fromDoc))
	}
}

// A document's condition is checked as a tree's: a read outside the crate's
// parameters is refused when the document is read.
func TestReadDocumentRefusesAConditionReadingAnUndeclaredParameter(t *testing.T) {
	fsys := specified(crossplaneFS(""))
	doc, _, err := TreeDocument(fsys)
	require.NoError(t, err)
	var d Document
	require.NoError(t, json.Unmarshal(doc, &d))
	d.Lines[0].Condition = "enabled: parameter.edition == \"enterprise\"\n"
	bs, err := json.Marshal(d)
	require.NoError(t, err)
	_, err = ReadDocument(bs)
	require.ErrorContains(t, err, "edition")
}

// A YAML definition with no spec is refused, naming the file.
func TestTreeDocumentRefusesADefinitionWithNoSpec(t *testing.T) {
	_, _, err := TreeDocument(crossplaneFS(""))
	require.ErrorContains(t, err, "xrd.yaml")
	require.ErrorContains(t, err, "has no spec")
}
