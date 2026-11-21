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
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
)

// Document is what an SDK publishes: a definition of a role, by kind, as
// JSON. Values are literals; {"$cue": "..."} is CUE written as is, and a key
// "$if <condition>" holds fields present when the condition holds.
type Document struct {
	Kind    string          `json:"kind"`
	Name    string          `json:"name"`
	Imports []string        `json:"imports,omitempty"`
	Prelude string          `json:"prelude,omitempty"`
	Spec    json.RawMessage `json:"spec"`
}

// FromJSON turns an SDK's document into a vela/definition source, which Read
// then checks against the schema like any other.
func FromJSON(doc []byte) (string, error) {
	var d Document
	if err := json.Unmarshal(doc, &d); err != nil {
		return "", err
	}
	role, err := roleOfKind(d.Kind)
	if err != nil {
		return "", err
	}
	body, err := jsonToCUE(json.NewDecoder(bytes.NewReader(d.Spec)))
	if err != nil {
		return "", fmt.Errorf("%s: %w", d.Name, err)
	}
	var b strings.Builder
	b.WriteString("import (\n\t\"" + importPath + "\"\n")
	for _, i := range d.Imports {
		fmt.Fprintf(&b, "\t%q\n", i)
	}
	b.WriteString(")\n\n" + d.Prelude + "\n")
	fmt.Fprintf(&b, "%s: %s.%s & %s\n", literal.String.Quote(d.Name), PackageName, role, body)
	return b.String(), nil
}

func roleOfKind(kind string) (string, error) {
	defs, err := schemaDefs()
	if err != nil {
		return "", err
	}
	for name, f := range defs {
		ms, err := markersOf(f)
		if err != nil {
			return "", err
		}
		for _, m := range ms {
			if m.key == "kind" && m.value == kind {
				return name, nil
			}
		}
	}
	return "", fmt.Errorf("no role of kind %q", kind)
}

// jsonToCUE writes the next JSON value as CUE, keeping the order of keys.
func jsonToCUE(dec *json.Decoder) (string, error) {
	dec.UseNumber()
	tok, err := dec.Token()
	if err != nil {
		return "", err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '[':
			var items []string
			for dec.More() {
				s, err := jsonToCUE(dec)
				if err != nil {
					return "", err
				}
				items = append(items, s)
			}
			if _, err := dec.Token(); err != nil {
				return "", err
			}
			return "[" + strings.Join(items, ", ") + "]", nil
		case '{':
			var fields []string
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return "", err
				}
				key := kt.(string)
				val, err := jsonToCUE(dec)
				if err != nil {
					return "", err
				}
				switch {
				case key == "$cue":
					// An object whose only key is $cue is the expression.
					if !dec.More() {
						if _, err := dec.Token(); err != nil {
							return "", err
						}
						return unquoteCUE(val), nil
					}
					return "", fmt.Errorf("$cue must be the only key of its object")
				case key == "$and":
					// The values unified: an action and its $params.
					if !dec.More() {
						if _, err := dec.Token(); err != nil {
							return "", err
						}
						return strings.Join(splitList(val), " & "), nil
					}
					return "", fmt.Errorf("$and must be the only key of its object")
				case strings.HasPrefix(key, "$if "):
					fields = append(fields, "if "+strings.TrimPrefix(key, "$if ")+" "+val)
				default:
					fields = append(fields, label(key)+": "+val)
				}
			}
			if _, err := dec.Token(); err != nil {
				return "", err
			}
			return "{\n" + strings.Join(fields, "\n") + "\n}", nil
		}
	case string:
		return literal.String.Quote(t), nil
	case json.Number:
		return t.String(), nil
	case bool:
		if t {
			return "true", nil
		}
		return "false", nil
	case nil:
		return "null", nil
	}
	return "", fmt.Errorf("unexpected JSON token %v", tok)
}

// splitList is the items of a list jsonToCUE wrote.
func splitList(list string) []string {
	l, err := parser.ParseExpr("$and", list)
	if err != nil {
		return []string{list}
	}
	ll, ok := l.(*ast.ListLit)
	if !ok {
		return []string{list}
	}
	var out []string
	for _, e := range ll.Elts {
		t, err := nodeText(e)
		if err != nil {
			return []string{list}
		}
		out = append(out, t)
	}
	return out
}

// unquoteCUE is the CUE source a $cue string holds: jsonToCUE quoted it.
func unquoteCUE(quoted string) string {
	s, err := literal.Unquote(quoted)
	if err != nil {
		return quoted
	}
	return s
}
