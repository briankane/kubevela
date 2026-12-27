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
	"encoding/json"
	"regexp"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/require"
)

// Each role's mapped fields, every one set, are written as a legacy
// X-Definition and read back as they were: the markers say the same thing
// in both directions.
func TestMappingRoundTrip(t *testing.T) {
	for role, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			m, err := mappingOf(kind)
			require.NoError(t, err)
			header, template := map[string]any{}, map[string]any{}
			sampleFields(m.header, header)
			sampleFields(m.template, template)
			// _def holds both parts, each copied: setPath merges into a struct
			// already there.
			def := map[string]any{}
			for _, part := range []map[string]any{header, template} {
				for k, v := range copyOf(t, part) {
					setPath(def, k, v)
				}
			}
			if m.outputs != nil {
				def[m.outputs.field] = map[string]any{"web": map[string]any{m.outputs.resource: map[string]any{"kind": "Service"}}}
			}
			bs, err := json.Marshal(def)
			require.NoError(t, err)
			// A #name a role maps, a composition's #apply, is a definition.
			defText := "_def: " + regexp.MustCompile(`"(#\w+)":`).ReplaceAllString(string(bs), "$1:") + "\n"

			legacyHeader := evaluate(t, defText+m.forwardHeader()+computedCUE(kind, "header.cue"), "header")
			got, err := nested(m.headerFields(legacyHeader))
			require.NoError(t, err)
			require.Equal(t, header, asMap(got), "%s: the header read back", role)

			legacyTemplate := evaluate(t, defText+m.forwardRender()+computedCUE(kind, "render.cue"), "")
			var fields []pathValue
			readLegacy(m.template, "", legacyTemplate, &fields)
			got, err = nested(fields)
			require.NoError(t, err)
			require.Equal(t, template, asMap(got), "%s: the template read back", role)
			if m.outputs != nil {
				require.Equal(t, map[string]any{"web": map[string]any{"kind": "Service"}}, legacyTemplate[m.outputs.legacy])
			}
		})
	}
}

// Every field a role declares is mapped, by a marker on it or on a field
// under it: a field with none would be lost converting either way.
func TestEveryRoleFieldIsMapped(t *testing.T) {
	defs, err := schemaDefs()
	require.NoError(t, err)
	for role := range kinds {
		_, fields, err := roleMarkers(role)
		require.NoError(t, err)
		marked := map[string]bool{}
		for _, f := range fields {
			marked[f.path[0]] = true
		}
		for _, name := range declaredFields(defs, defs[role].Value) {
			require.True(t, marked[name], "%s.%s has no marker saying where it sits in a legacy X-Definition", role, name)
		}
	}
}

// declaredFields are the fields a schema type declares, its embedded types'
// included.
func declaredFields(defs map[string]*ast.Field, v ast.Expr) []string {
	var out []string
	switch v := v.(type) {
	case *ast.Ident:
		if d, ok := defs[v.Name]; ok {
			return declaredFields(defs, d.Value)
		}
	case *ast.StructLit:
		for _, e := range v.Elts {
			switch e := e.(type) {
			case *ast.EmbedDecl:
				out = append(out, declaredFields(defs, e.Expr)...)
			case *ast.Field:
				out = append(out, labelName(e.Label))
			}
		}
	}
	return out
}

// sampleFields sets each field entries map to a value naming it, under its path:
// a struct's other members get one of their own.
func sampleFields(entries []mapEntry, out map[string]any) {
	for _, e := range entries {
		if e.to != "" {
			setPath(out, e.to, "value of "+e.to)
		}
		if e.spread != "" {
			setPath(out, e.spread, map[string]any{"other": "member of " + e.spread})
		}
		sampleFields(e.sub, out)
	}
}

func asMap(fields []pathValue) map[string]any {
	out := map[string]any{}
	for _, f := range fields {
		out[f.path] = f.value
	}
	return out
}

func computedCUE(kind, file string) string {
	bs, err := schemas.ReadFile("schemas/" + kind + "/" + file)
	if err != nil {
		return ""
	}
	return string(bs) + "\n"
}

// evaluate is the struct at path of src, or all of src's fields, as data.
func evaluate(t *testing.T, src, path string) map[string]any {
	v := cuecontext.New().CompileString(src)
	require.NoError(t, v.Err(), src)
	var out map[string]any
	if path != "" {
		v = v.LookupPath(cue.ParsePath(path))
	}
	require.NoError(t, v.Decode(&out), src)
	delete(out, "_def")
	// Decode leaves definitions out; a role may map one.
	it, err := v.Fields(cue.Definitions(true))
	require.NoError(t, err)
	for it.Next() {
		if it.Selector().IsDefinition() {
			var d any
			require.NoError(t, it.Value().Decode(&d), src)
			out[it.Selector().String()] = d
		}
	}
	return out
}

func copyOf(t *testing.T, m map[string]any) map[string]any {
	bs, err := json.Marshal(m)
	require.NoError(t, err)
	var out map[string]any
	require.NoError(t, json.Unmarshal(bs, &out))
	return out
}
