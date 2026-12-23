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
package docgen

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// ParameterTemplate is a CUE template holding only the parameter an OpenAPI v3 schema describes, so a definition is
// documented alike whether its template or only its schema can be read. No schema is a definition with no parameters.
func ParameterTemplate(schema []byte) (string, error) {
	if len(schema) == 0 {
		return "", nil
	}
	var s openapi3.Schema
	if err := json.Unmarshal(schema, &s); err != nil {
		return "", fmt.Errorf("reading the parameter schema: %w", err)
	}
	if len(s.Properties) == 0 && s.AdditionalProperties.Schema == nil && len(s.OneOf)+len(s.AnyOf) == 0 {
		return "", nil
	}
	return "parameter: " + cueType(&s) + "\n", nil
}

func cueType(s *openapi3.Schema) string {
	if s == nil {
		return "_"
	}
	if len(s.Enum) > 0 {
		var of []string
		for _, e := range s.Enum {
			of = append(of, cueLiteral(e))
		}
		return strings.Join(of, " | ")
	}
	for _, refs := range []openapi3.SchemaRefs{s.OneOf, s.AnyOf} {
		var of []string
		for _, r := range refs {
			// A branch saying only which fields are required describes no type.
			if r.Value != nil && (r.Value.Type != nil || len(r.Value.Properties) > 0 || len(r.Value.Enum) > 0) {
				of = append(of, cueType(r.Value))
			}
		}
		if len(of) > 0 && len(s.Properties) == 0 {
			return strings.Join(of, " | ")
		}
	}
	switch {
	case s.Type.Is(openapi3.TypeObject) || len(s.Properties) > 0:
		return cueStruct(s)
	case s.Type.Is(openapi3.TypeArray):
		if s.Items == nil {
			return "[...]"
		}
		return "[...(" + cueType(s.Items.Value) + ")]"
	case s.Type.Is(openapi3.TypeString):
		return "string"
	case s.Type.Is(openapi3.TypeInteger):
		return "int"
	case s.Type.Is(openapi3.TypeNumber):
		return "number"
	case s.Type.Is(openapi3.TypeBoolean):
		return "bool"
	}
	return "_"
}

func cueStruct(s *openapi3.Schema) string {
	if len(s.Properties) == 0 {
		if extra := s.AdditionalProperties.Schema; extra != nil {
			return "{[string]: " + cueType(extra.Value) + "}"
		}
		return "{...}"
	}
	required := map[string]bool{}
	for _, r := range s.Required {
		required[r] = true
	}
	var names []string
	for name := range s.Properties {
		names = append(names, name)
	}
	// A schema's properties have no order: what must be set comes first, then by name.
	sort.Slice(names, func(i, j int) bool {
		if required[names[i]] != required[names[j]] {
			return required[names[i]]
		}
		return names[i] < names[j]
	})
	var b strings.Builder
	b.WriteString("{\n")
	for _, name := range names {
		p := s.Properties[name].Value
		if p == nil {
			continue
		}
		if usage := strings.Join(strings.Fields(p.Description), " "); usage != "" {
			b.WriteString("// +usage=" + usage + "\n")
		}
		b.WriteString(strconv.Quote(name))
		of := cueType(p)
		switch {
		case p.Default != nil:
			of = "*" + cueLiteral(p.Default) + " | " + of
		case !required[name]:
			b.WriteString("?")
		}
		b.WriteString(": " + of + "\n")
	}
	b.WriteString("}")
	return b.String()
}

// cueLiteral writes a value out: JSON is CUE.
func cueLiteral(v interface{}) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "_"
	}
	return string(b)
}
