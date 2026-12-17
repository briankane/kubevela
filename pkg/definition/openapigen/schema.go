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
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"cuelang.org/go/cue/literal"
	"github.com/getkin/kin-openapi/openapi3"
)

// maxDepth is how deep a schema is written out; below it a value is open (_).
// Specs nest deeply (GitHub's repository embeds its owner, its template, its
// template's owner), and a parameter form needs none of that.
const maxDepth = 5

var identifier = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// label writes a field name, quoted where CUE needs it.
func label(name string) string {
	if identifier.MatchString(name) {
		return name
	}
	return quote(name)
}

func quote(s string) string { return literal.String.Quote(s) }

// usage is the first paragraph of a description, on one line, for +usage.
func usage(desc string) string {
	desc = strings.TrimSpace(desc)
	if i := strings.Index(desc, "\n\n"); i >= 0 {
		desc = desc[:i]
	}
	desc = strings.Join(strings.Fields(desc), " ")
	if len(desc) > 240 {
		cut := strings.LastIndex(desc[:240], " ")
		if cut < 0 {
			cut = 240
		}
		desc = desc[:cut] + "..."
	}
	return desc
}

// cueType writes the CUE constraint for a schema. Defaults are left to the
// server: a parameter the user did not set is not sent, so it is never
// compared for drift either.
func cueType(ref *openapi3.SchemaRef, depth int) string {
	if ref == nil || ref.Value == nil || depth > maxDepth {
		return "_"
	}
	t := nonNullType(ref, depth)
	if ref.Value.Nullable && t != "_" {
		return "null | " + t
	}
	return t
}

func nonNullType(ref *openapi3.SchemaRef, depth int) string {
	s := ref.Value
	switch {
	case len(s.OneOf) > 0:
		return disjunction(s.OneOf, depth)
	case len(s.AnyOf) > 0:
		return disjunction(s.AnyOf, depth)
	case len(s.AllOf) > 0:
		parts := make([]string, 0, len(s.AllOf))
		for _, r := range s.AllOf {
			parts = append(parts, cueType(r, depth))
		}
		return strings.Join(parts, " & ")
	}
	if len(s.Enum) > 0 {
		vals := make([]string, 0, len(s.Enum))
		for _, v := range s.Enum {
			if v == nil {
				continue
			}
			b, err := json.Marshal(v)
			if err != nil {
				continue
			}
			vals = append(vals, string(b))
		}
		if len(vals) > 0 {
			return strings.Join(vals, " | ")
		}
	}
	t := s.Type
	switch {
	case t == nil:
		if len(s.Properties) > 0 {
			return object(s, depth)
		}
		return "_"
	case t.Is("string"):
		if s.Pattern != "" {
			return "string & =~" + quote(s.Pattern)
		}
		return "string"
	case t.Is("integer"):
		return "int" + bounds(s)
	case t.Is("number"):
		return "number" + bounds(s)
	case t.Is("boolean"):
		return "bool"
	case t.Is("array"):
		return "[..." + cueType(s.Items, depth+1) + "]"
	case t.Is("object"):
		return object(s, depth)
	}
	return "_"
}

func bounds(s *openapi3.Schema) string {
	out := ""
	if s.Min != nil {
		out += " & >=" + strconv.FormatFloat(*s.Min, 'f', -1, 64)
	}
	if s.Max != nil {
		out += " & <=" + strconv.FormatFloat(*s.Max, 'f', -1, 64)
	}
	return out
}

func disjunction(refs openapi3.SchemaRefs, depth int) string {
	seen := map[string]bool{}
	var parts []string
	for _, r := range refs {
		t := cueType(r, depth)
		if !seen[t] {
			seen[t] = true
			parts = append(parts, t)
		}
	}
	if seen["_"] {
		return "_"
	}
	return strings.Join(parts, " | ")
}

func object(s *openapi3.Schema, depth int) string {
	if len(s.Properties) == 0 {
		if ap := s.AdditionalProperties.Schema; ap != nil {
			return "{[string]: " + cueType(ap, depth+1) + "}"
		}
		return "{...}"
	}
	var b strings.Builder
	b.WriteString("{\n")
	writeFields(&b, s, depth+1, nil)
	b.WriteString("}")
	return b.String()
}

// writeFields writes a schema's properties as fields.
func writeFields(b *strings.Builder, s *openapi3.Schema, depth int, skip map[string]bool) {
	for _, f := range fieldsOf(s, depth, skip) {
		f.write(b)
	}
}

// fieldsOf is a schema's properties as fields, in name order, skipping those
// the server owns (readOnly) and those in skip.
func fieldsOf(s *openapi3.Schema, depth int, skip map[string]bool) []field {
	required := map[string]bool{}
	for _, r := range s.Required {
		required[r] = true
	}
	names := make([]string, 0, len(s.Properties))
	for name := range s.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []field
	for _, name := range names {
		prop := s.Properties[name]
		if skip[name] || prop == nil || prop.Value == nil || prop.Value.ReadOnly {
			continue
		}
		f := field{name: name, typ: cueType(prop, depth), optional: !required[name], doc: usage(prop.Value.Description)}
		if prop.Value.Default != nil {
			if d, err := json.Marshal(prop.Value.Default); err == nil {
				f.doc = sentence(f.doc, fmt.Sprintf("Defaults to %s.", d))
			}
		}
		out = append(out, f)
	}
	return out
}

// sentence appends s to doc as a sentence of its own.
func sentence(doc, s string) string {
	doc = strings.TrimSpace(doc)
	if doc == "" {
		return s
	}
	if !strings.HasSuffix(doc, ".") {
		doc += "."
	}
	return doc + " " + s
}

type field struct {
	name     string
	typ      string
	optional bool
	doc      string
}

func (f field) write(b *strings.Builder) {
	if f.doc != "" {
		b.WriteString("// +usage=" + f.doc + "\n")
	}
	b.WriteString(label(f.name))
	if f.optional {
		b.WriteString("?")
	}
	b.WriteString(": " + f.typ + "\n")
}
