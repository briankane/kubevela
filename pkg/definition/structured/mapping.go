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
	"fmt"
	"strings"
	"sync"

	"cuelang.org/go/cue/ast"
)

// roleMapping is where a role's fields sit in a legacy X-Definition, read
// from the schema's markers: +kind, +header, +render, +template and +written.
type roleMapping struct {
	kind       string
	legacyType string
	header     []mapEntry
	template   []mapEntry
	outputs    *outputsMapping
	// asWritten are template fields kept as written, in both directions.
	asWritten map[string]bool
}

// mapEntry is one legacy field: a field of the role, at path to, or a struct
// of entries, whose other members belong to spread.
type mapEntry struct {
	legacy string
	to     string
	spread string
	sub    []mapEntry
}

// outputsMapping is a map of resources: legacy {n: r} is {n: {resource: r}},
// rendered when its when holds.
type outputsMapping struct {
	legacy, field, resource, when string
}

var (
	mappingsOnce sync.Once
	mappings     map[string]*roleMapping // by kind
	mappingsErr  error
)

// mappingOf is the mapping of the role kind, a directory under schemas/.
func mappingOf(kind string) (*roleMapping, error) {
	mappingsOnce.Do(func() { mappings, mappingsErr = loadMappings() })
	if mappingsErr != nil {
		return nil, mappingsErr
	}
	m, ok := mappings[kind]
	if !ok {
		return nil, fmt.Errorf("no mapping for %s", kind)
	}
	return m, nil
}

// mappingOfLegacyType is the mapping whose legacy type is typ.
func mappingOfLegacyType(typ string) (*roleMapping, error) {
	mappingsOnce.Do(func() { mappings, mappingsErr = loadMappings() })
	if mappingsErr != nil {
		return nil, mappingsErr
	}
	for _, m := range mappings {
		if m.legacyType == typ {
			return m, nil
		}
	}
	return nil, fmt.Errorf("type %q: no role of %s", typ, importPath)
}

// templateSlots are the runtime slots that are a legacy template's field of
// the same name.
var templateSlots = map[string]bool{"output": true, "patch": true, "patchOutputs": true, "errs": true, "legacyErrs": true,
	"#apply": true, "#read": true, "#delete": true,
	"watch": true, "poll": true, "schedule": true, "schema": true, "fire": true}

func loadMappings() (map[string]*roleMapping, error) {
	out := map[string]*roleMapping{}
	for role, kind := range kinds {
		legacyType, fields, err := roleMarkers(role)
		if err != nil {
			return nil, err
		}
		m := &roleMapping{kind: kind, legacyType: legacyType, asWritten: map[string]bool{}}
		header, template := &mapNode{}, &mapNode{}
		for _, f := range fields {
			to := strings.Join(f.path, ".")
			written := false
			for _, mk := range f.markers {
				written = written || mk.key == "written"
			}
			for _, mk := range f.markers {
				switch {
				case mk.key == "header":
					header.insert(strings.Split(mk.value, "."), to)
				case mk.key == "render" && mk.value == "outputs":
					m.outputs = &outputsMapping{legacy: "outputs", field: to, resource: "resource", when: "when"}
				case mk.key == "render" && templateSlots[mk.value]:
					template.insert([]string{mk.value}, to)
				case mk.key == "template" && written:
					m.asWritten[mk.value] = true
				case mk.key == "template":
					template.insert(strings.Split(mk.value, "."), to)
				}
			}
		}
		m.header, m.template = header.entries(), template.entries()
		out[kind] = m
	}
	return out, nil
}

// mapNode is a legacy path's mapping as it is built: the field the path is,
// and the paths under it.
type mapNode struct {
	legacy   string
	to       string
	children []*mapNode
}

func (n *mapNode) insert(path []string, to string) {
	for _, c := range n.children {
		if c.legacy == path[0] {
			if len(path) == 1 {
				c.to = to
				return
			}
			c.insert(path[1:], to)
			return
		}
	}
	c := &mapNode{legacy: path[0]}
	n.children = append(n.children, c)
	if len(path) == 1 {
		c.to = to
		return
	}
	c.insert(path[1:], to)
}

// entries are the node's children as entries: a path with paths under it is
// a struct, whose other members belong to the field it is, if any.
func (n *mapNode) entries() []mapEntry {
	var out []mapEntry
	for _, c := range n.children {
		if len(c.children) == 0 {
			out = append(out, mapEntry{legacy: c.legacy, to: c.to})
			continue
		}
		out = append(out, mapEntry{legacy: c.legacy, spread: c.to, sub: c.entries()})
	}
	return out
}

// forwardHeader is the CUE writing _def's header as its legacy one.
func (m *roleMapping) forwardHeader() string {
	var b strings.Builder
	fmt.Fprintf(&b, "header: {\n\ttype: %q\n", m.legacyType)
	writeForward(&b, m.header, 1)
	b.WriteString("}\n")
	return b.String()
}

// forwardRender is the CUE writing _def's render fields as the legacy
// template's.
func (m *roleMapping) forwardRender() string {
	var b strings.Builder
	writePaths(&b, m.template, "")
	if o := m.outputs; o != nil {
		fmt.Fprintf(&b, "%s: {\n", label(o.legacy))
		fmt.Fprintf(&b, "\tif _def.%s != _|_ for k, o in _def.%s {\n", o.field, o.field)
		fmt.Fprintf(&b, "\t\tif o.%s == _|_ {(k): o.%s}\n", o.when, o.resource)
		fmt.Fprintf(&b, "\t\tif o.%s != _|_ if o.%s {(k): o.%s}\n", o.when, o.when, o.resource)
		b.WriteString("\t}\n}\n")
	}
	return b.String()
}

// legacyLabel is a legacy path's label: a definition, such as a
// composition's #apply, stays one.
func legacyLabel(name string) string {
	if strings.HasPrefix(name, "#") && ast.IsValidIdent(name) {
		return name
	}
	return label(name)
}

// writePaths writes each mapped field as its own legacy path, present only
// when the field is: a template's fields exist only where they are set.
func writePaths(b *strings.Builder, entries []mapEntry, prefix string) {
	for _, e := range entries {
		path := prefix + legacyLabel(e.legacy) + ": "
		if e.sub == nil && e.spread == "" {
			fmt.Fprintf(b, "if _def.%s != _|_ {%s_def.%s}\n", e.to, path, e.to)
			continue
		}
		if e.spread != "" {
			fmt.Fprintf(b, "if _def.%s != _|_ {%s_def.%s}\n", e.spread, path, e.spread)
		}
		writePaths(b, e.sub, path)
	}
}

// writeForward writes each mapped field under its legacy struct, which is
// always present: a header's structs exist whether or not they hold fields.
func writeForward(b *strings.Builder, entries []mapEntry, depth int) {
	indent := strings.Repeat("\t", depth)
	for _, e := range entries {
		if e.sub == nil && e.spread == "" {
			fmt.Fprintf(b, "%sif _def.%s != _|_ {%s: _def.%s}\n", indent, e.to, legacyLabel(e.legacy), e.to)
			continue
		}
		fmt.Fprintf(b, "%s%s: {\n", indent, legacyLabel(e.legacy))
		if e.spread != "" {
			fmt.Fprintf(b, "%s\tif _def.%s != _|_ {_def.%s}\n", indent, e.spread, e.spread)
		}
		writeForward(b, e.sub, depth+1)
		fmt.Fprintf(b, "%s}\n", indent)
	}
}

// templateEntry is the mapping of the legacy template field named label.
func (m *roleMapping) templateEntry(label string) (mapEntry, bool) {
	for _, e := range m.template {
		if e.legacy == label {
			return e, true
		}
	}
	return mapEntry{}, false
}

// renderFields are the top-level fields of the role a legacy template's
// mapped fields become: those that are the definition's own, not its run.
func (m *roleMapping) renderFields() map[string]bool {
	out := map[string]bool{}
	var walk func([]mapEntry)
	walk = func(es []mapEntry) {
		for _, e := range es {
			if e.to != "" {
				top, _, _ := strings.Cut(e.to, ".")
				out[top] = true
			}
			walk(e.sub)
		}
	}
	walk(m.template)
	if m.outputs != nil {
		out[m.outputs.field] = true
	}
	for n := range m.asWritten {
		out[n] = true
	}
	return out
}

// headerFields reads a legacy header's fields as the role's, by path in
// order; members no entry maps, under a struct with no spread, are left out.
func (m *roleMapping) headerFields(header map[string]any) []pathValue {
	var out []pathValue
	readLegacy(m.header, "", header, &out)
	return out
}

// pathValue is a field of the role, by its dotted path, and its value.
type pathValue struct {
	path  string
	value any
}

func readLegacy(entries []mapEntry, spread string, legacy map[string]any, out *[]pathValue) {
	seen := map[string]bool{}
	for _, e := range entries {
		seen[e.legacy] = true
		v, ok := legacy[e.legacy]
		if !ok {
			continue
		}
		if e.sub == nil && e.spread == "" {
			*out = append(*out, pathValue{e.to, v})
			continue
		}
		if sub, ok := v.(map[string]any); ok {
			readLegacy(e.sub, e.spread, sub, out)
		}
	}
	if spread == "" {
		return
	}
	rest := map[string]any{}
	for k, v := range legacy {
		if !seen[k] {
			rest[k] = v
		}
	}
	if len(rest) > 0 {
		*out = append(*out, pathValue{spread, rest})
	}
}
