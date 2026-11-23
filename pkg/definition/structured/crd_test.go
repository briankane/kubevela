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

package structured

import (
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// typeString is t written compactly: a struct's fields in order, ? on an
// optional one, and its doc in quotes.
func typeString(t *genType) string {
	switch t.kind {
	case "struct":
		if t.open && len(t.fields) == 0 {
			return "{...}"
		}
		parts := make([]string, len(t.fields))
		for i, f := range t.fields {
			p := f.name
			if f.optional {
				p += "?"
			}
			p += ": " + typeString(f.typ)
			if f.doc != "" {
				p += " " + `"` + f.doc + `"`
			}
			parts[i] = p
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case "list":
		return "[" + typeString(t.elem) + "]"
	case "map":
		return "map[" + typeString(t.elem) + "]"
	case "enum":
		return strings.Join(t.enums, "|")
	case "ref":
		return "#" + t.ref
	}
	return t.kind
}

func TestReadCRDs(t *testing.T) {
	src, err := os.ReadFile("testdata/crds/widget.yaml")
	require.NoError(t, err)

	kinds, err := readCRDs(src, "")
	require.NoError(t, err)
	require.Len(t, kinds, 1)
	k := kinds[0]
	require.Equal(t, [3]string{"example.com", "v1", "Widget"}, [3]string{k.group, k.version, k.kind})
	require.Equal(t, "{apiVersion: string, kind: string, metadata?: #ObjectMeta, "+
		`spec?: {enabled?: bool, extra?: {...}, labels?: map[string], maxUnavailable?: intOrString, mode?: fast|safe, `+
		`ports?: [{name?: string, port: int}], ratio?: number, size: int "How many parts.", tags?: [string], template?: {...}} "What the widget should be. Set by its owner.", `+
		"status?: {ready?: bool}}", typeString(k.schema))

	old, err := readCRDs(src, "v1alpha1")
	require.NoError(t, err)
	require.Equal(t, "{apiVersion: string, kind: string, metadata?: #ObjectMeta, spec?: {old?: string}}", typeString(old[0].schema))

	_, err = readCRDs(src, "v2")
	require.ErrorContains(t, err, `widgets.example.com has no version "v2": v1alpha1, v1`)

	_, err = readCRDs([]byte("apiVersion: v1\nkind: ConfigMap\nmetadata: {name: x}\n"), "")
	require.ErrorContains(t, err, "no CustomResourceDefinition")
}

func TestReadCRDsStream(t *testing.T) {
	src, err := os.ReadFile("testdata/crds/widget.yaml")
	require.NoError(t, err)
	second := strings.ReplaceAll(strings.ReplaceAll(string(src), "widgets", "gadgets"), "Widget", "Gadget")
	kinds, err := readCRDs([]byte(string(src)+"\n---\n"+second), "")
	require.NoError(t, err)
	names := []string{kinds[0].kind, kinds[1].kind}
	sort.Strings(names)
	require.Equal(t, []string{"Gadget", "Widget"}, names)
}
