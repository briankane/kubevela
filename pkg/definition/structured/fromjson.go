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
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// Document is what an SDK publishes: a definition of a role, by kind, as
// JSON. Values are literals; {"$cue": "..."} is CUE written as is, and
// {"$and": [...]} the values unified. Keys of an object are fields, a key
// starting _ or # a hidden field or a definition, a key ending ? or ! an
// optional or a required field, and:
//
//	"$if <condition>"   fields present when the condition holds
//	"$for <clause>"     fields for each value: "$for k, v in <list>"; a
//	                    clause may follow another: "$for v in <list> if <c>"
//	"$let <name>"       a let the object's fields read
//	"$doc <field>"      the field's doc comment, such as +patchKey=name
//	"$attr <field>"     the field's attribute, such as @step(1)
//	"$key <value>"      the field named by the value
//	"$embed..."         the value embedded: the object is it, with the
//	                    other fields added
//
// Types are values too: {"$listOf": T} is a list of T, {"$mapOf": T} a
// struct of T by name, {"$keys": [K, T]} one whose names are K, and
// {"$keys k": [K, T]} one whose T reads its name as k. {"$oneOf": [...]} is any of the values, {"$default":
// [d, T]} T taking d when nothing else is given, {"$closed": T} T with
// no fields but its own, and {"$open": T} T allowing any other field. A
// list's last element {"$rest": true} allows any more elements.
//
// In a list, an object whose one key is "$list <clauses>" is a comprehension:
// {"$list for v in <list>": {...}} is the element for each value.
//
// Helpers are the types and values the spec uses that are not part of it,
// such as #definitions: an object like the spec, or CUE as a string.
type Document struct {
	Kind    string          `json:"kind"`
	Name    string          `json:"name"`
	Imports []string        `json:"imports,omitempty"`
	Helpers json.RawMessage `json:"helpers,omitempty"`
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
	spec, _, err := stripOrigins(d.Spec)
	if err != nil {
		return "", fmt.Errorf("%s: %w", d.Name, err)
	}
	if d.Helpers, _, err = stripOrigins(d.Helpers); err != nil {
		return "", fmt.Errorf("%s: helpers: %w", d.Name, err)
	}
	body, err := jsonToCUE(json.NewDecoder(bytes.NewReader(spec)))
	if err != nil {
		return "", fmt.Errorf("%s: %w", d.Name, err)
	}
	helpers, err := helpersCUE(d.Helpers)
	if err != nil {
		return "", fmt.Errorf("%s: helpers: %w", d.Name, err)
	}
	rest := helpers + "\n" + fmt.Sprintf("%s: %s.%s & %s\n", literal.String.Quote(d.Name), PackageName, role, body)
	imports := append([]string{importPath}, d.Imports...)
	std, rest, err := stdlibRead(imports, rest)
	if err != nil {
		return "", fmt.Errorf("%s: %w", d.Name, err)
	}
	var b strings.Builder
	b.WriteString("import (\n")
	for _, i := range append(imports, std...) {
		b.WriteString("\t" + importLine(i) + "\n")
	}
	b.WriteString(")\n\n" + rest)
	return b.String(), nil
}

// stdlibPackages are CUE's standard packages by the name a file reads them
// by, which a document need not import.
var stdlibPackages = map[string]string{"strings": "strings", "list": "list", "strconv": "strconv", "math": "math",
	"regexp": "regexp", "path": "path", "net": "net", "time": "time", "struct": "struct", "bits": "math/bits",
	"json": "encoding/json", "yaml": "encoding/yaml", "base64": "encoding/base64", "hex": "encoding/hex",
	"csv": "encoding/csv", "sha256": "crypto/sha256", "uuid": "uuid"}

// stdlibRead is the standard packages src reads and imports does not have,
// as import entries, and src reading them: a name read as a package that
// nothing in src declares, or a call of a standard function through a name a
// field shadows, which a field cannot be. A shadowed package is imported
// under a name nothing in src uses.
func stdlibRead(imports []string, src string) ([]string, string, error) {
	var b strings.Builder
	b.WriteString("import (\n")
	declared := map[string]bool{}
	for _, i := range imports {
		b.WriteString("\t" + importLine(i) + "\n")
		_, path := importParts(i)
		declared[path] = true
	}
	b.WriteString(")\n\n")
	head := b.Len()
	f, err := parser.ParseFile("document", b.String()+src, parser.ParseComments)
	if err != nil {
		return nil, "", err
	}
	astutil.Resolve(f, func(token.Pos, string, ...interface{}) {})
	names := map[string]bool{}
	ast.Walk(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			names[id.Name] = true
		}
		return true
	}, nil)
	need := map[string]bool{}
	renamed := map[string]string{}
	var shadowed []*ast.Ident
	ast.Walk(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			sel, ok := x.Fun.(*ast.SelectorExpr)
			if !ok {
				break
			}
			id, ok := sel.X.(*ast.Ident)
			if !ok || id.Node == nil && id.Scope == nil {
				break
			}
			if _, isImport := id.Node.(*ast.ImportSpec); isImport {
				break
			}
			p, ok := stdlibPackages[id.Name]
			if pkg, fn := stdlibFunc(p, labelName(sel.Sel)); !ok || pkg == nil || fn.name == "" {
				break
			}
			if renamed[p] == "" {
				alias := "cue" + id.Name
				for i := 2; names[alias]; i++ {
					alias = fmt.Sprintf("cue%s%d", id.Name, i)
				}
				names[alias] = true
				renamed[p] = alias
			}
			shadowed = append(shadowed, id)
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && id.Node == nil && id.Scope == nil {
				if p, ok := stdlibPackages[id.Name]; ok && !declared[p] {
					need[p] = true
				}
			}
		}
		return true
	}, nil)
	out := slices.Sorted(maps.Keys(need))
	for _, p := range slices.Sorted(maps.Keys(renamed)) {
		out = append(out, renamed[p]+" "+strconv.Quote(p))
	}
	// Each shadowed name is replaced in place, from the last, so the earlier
	// offsets stay true.
	sort.Slice(shadowed, func(i, j int) bool { return shadowed[i].Pos().Offset() > shadowed[j].Pos().Offset() })
	for _, id := range shadowed {
		at := id.Pos().Offset() - head
		src = src[:at] + renamed[stdlibPackages[id.Name]] + src[at+len(id.Name):]
	}
	return out, src, nil
}

// helpersCUE is a document's helpers as file-level CUE.
// FieldsCUE is a CUE file's fields, written as a document writes a spec, as
// CUE: an object of fields, or CUE as a string.
func FieldsCUE(raw json.RawMessage) (string, error) {
	fields, _, err := stripOrigins(raw)
	if err != nil {
		return "", err
	}
	return helpersCUE(fields)
}

func helpersCUE(raw json.RawMessage) (string, error) {
	var text string
	if len(raw) == 0 || string(raw) == "null" {
		return "", nil
	}
	if json.Unmarshal(raw, &text) == nil {
		return text, nil
	}
	obj, err := jsonToCUE(json.NewDecoder(bytes.NewReader(raw)))
	if err != nil {
		return "", err
	}
	e, err := parser.ParseExpr("helpers", obj, parser.ParseComments)
	if err != nil {
		return "", err
	}
	s, ok := e.(*ast.StructLit)
	if !ok {
		return "", fmt.Errorf("not an object")
	}
	return nodeText(&ast.File{Decls: s.Elts})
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
	return jsonValue(dec, false, nil)
}

// jsonValue writes the next JSON value; inList is whether it is a list's
// element, where an object of one "$list" key is a comprehension, and lets
// the names of the lets in scope.
func jsonValue(dec *json.Decoder, inList bool, lets []string) (string, error) {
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
				s, err := jsonValue(dec, true, lets)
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
			return jsonObject(dec, inList, lets)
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

// jsonObject writes the rest of an object whose { has been read.
func jsonObject(dec *json.Decoder, inList bool, lets []string) (string, error) {
	type entry struct{ key, text string }
	var entries []entry
	docs, attrs := map[string]string{}, map[string]string{}
	only := func(key, val string) (string, error) {
		if dec.More() {
			return "", fmt.Errorf("%s must be the only key of its object", key)
		}
		_, err := dec.Token()
		return val, err
	}
	for dec.More() {
		kt, err := dec.Token()
		if err != nil {
			return "", err
		}
		key, err := expandDocs(kt.(string))
		if err != nil {
			return "", err
		}
		if name, ok := strings.CutPrefix(key, "$doc "); ok {
			var text string
			if err := dec.Decode(&text); err != nil {
				return "", fmt.Errorf("%s: %w", key, err)
			}
			docs[name] = text
			continue
		}
		if name, ok := strings.CutPrefix(key, "$attr "); ok {
			var text string
			if err := dec.Decode(&text); err != nil {
				return "", fmt.Errorf("%s: %w", key, err)
			}
			attrs[name] = text
			continue
		}
		if name, ok := strings.CutPrefix(key, "$let "); ok {
			lets = append(lets[:len(lets):len(lets)], name)
		}
		if name, ok := strings.CutPrefix(key, "$keys "); ok {
			lets = append(lets[:len(lets):len(lets)], name)
		}
		val, err := jsonValue(dec, false, lets)
		if err != nil {
			return "", err
		}
		switch {
		case key == "$cue":
			// An object whose only key is $cue is the expression.
			text, err := expandDocs(unquoteCUE(val))
			if err != nil {
				return "", err
			}
			return only(key, text)
		case key == "$and":
			// The values unified: an action and its $params. Top (_) adds
			// nothing to a unification, so it is left out unless it is all there is.
			var items []string
			for _, it := range splitList(val) {
				if strings.TrimSpace(it) != "_" {
					items = append(items, parenDisjunction(it))
				}
			}
			if len(items) == 0 {
				items = []string{"_"}
			}
			return only(key, strings.Join(items, " & "))
		case key == "$listOf":
			return only(key, "[..."+val+"]")
		case key == "$mapOf":
			return only(key, "{[string]: "+val+"}")
		case key == "$keys" || strings.HasPrefix(key, "$keys "):
			// A map whose names are of the first type, the alias naming each.
			items := splitList(val)
			if len(items) != 2 {
				return "", fmt.Errorf("%s is [names, value]: %q", key, val)
			}
			names := items[0]
			if alias, ok := strings.CutPrefix(key, "$keys "); ok {
				names = alias + "=" + names
			}
			return only(key, "{["+names+"]: "+items[1]+"}")
		case key == "$oneOf":
			return only(key, strings.Join(splitList(val), " | "))
		case key == "$default":
			items := splitList(val)
			if len(items) != 2 {
				return "", fmt.Errorf("$default is [default, type]: %q", val)
			}
			return only(key, "*"+items[0]+" | "+items[1])
		case key == "$closed":
			return only(key, "close("+val+")")
		case key == "$rest" && inList:
			// A list's last element: any more after the others.
			return only(key, "...")
		case key == "$open":
			// The object with any other field allowed.
			if !strings.HasPrefix(val, "{") || !strings.HasSuffix(val, "}") {
				return "", fmt.Errorf("$open takes an object")
			}
			if inner := strings.TrimSpace(val[1 : len(val)-1]); inner != "" {
				return only(key, "{\n"+inner+"\n...\n}")
			}
			return only(key, "{...}")
		case strings.HasPrefix(key, "$list ") && inList && len(entries) == 0:
			// An element that is not an object is embedded in one.
			if !strings.HasPrefix(val, "{") {
				val = "{" + val + "}"
			}
			return only(key, strings.TrimPrefix(key, "$list ")+" "+val)
		case strings.HasPrefix(key, "$if "), strings.HasPrefix(key, "$for "):
			entries = append(entries, entry{"", strings.TrimPrefix(key, "$") + " " + val})
		case strings.HasPrefix(key, "$let "):
			entries = append(entries, entry{"", "let " + strings.TrimPrefix(key, "$let ") + " = " + val})
		case strings.HasPrefix(key, "$embed"):
			entries = append(entries, entry{"", val})
		case strings.HasPrefix(key, "$key "):
			entries = append(entries, entry{key, "(" + strings.TrimPrefix(key, "$key ") + "): " + shorthand(val)})
		default:
			// A +usage= describes the field it is on, so its struct keeps its
			// braces; shorthand would hand it to the innermost field.
			if !strings.Contains(docs[key], "+usage=") {
				val = shorthand(val)
			}
			entries = append(entries, entry{key, fieldLabel(key, lets) + ": " + val})
		}
	}
	if _, err := dec.Token(); err != nil {
		return "", err
	}
	// One field is written as CUE's shorthand, a: b: c, which is where CUE
	// attaches a comment written before the chain, such as a patch strategy.
	if len(entries) == 1 && entries[0].key != "" && len(docs) == 0 && len(attrs) == 0 {
		return "{" + entries[0].text + "}", nil
	}
	fields := make([]string, 0, len(entries))
	for _, e := range entries {
		if d, ok := docs[e.key]; ok && e.key != "" {
			for _, line := range strings.Split(d, "\n") {
				fields = append(fields, "// "+line)
			}
		}
		if a, ok := attrs[e.key]; ok && e.key != "" {
			e.text += " " + a
		}
		fields = append(fields, e.text)
	}
	return "{\n" + strings.Join(fields, "\n") + "\n}", nil
}

// fieldLabel is a key's label: quoted where it is the name of a let in
// scope, as an identifier label there clashes with the let.
func fieldLabel(key string, lets []string) string {
	if slices.Contains(lets, key) {
		return literal.Label.Quote(key)
	}
	return docLabel(key)
}

// shorthand is a value as a field's: a one-field struct {b: c} as b: c.
func shorthand(val string) string {
	if strings.HasPrefix(val, "{") && strings.HasSuffix(val, "}") && !strings.HasPrefix(val, "{\n") {
		inner := val[1 : len(val)-1]
		if e, err := parser.ParseExpr("-", val); err == nil {
			if s, ok := e.(*ast.StructLit); ok && len(s.Elts) == 1 {
				if f, ok := s.Elts[0].(*ast.Field); ok && f.Constraint == token.ILLEGAL {
					return inner
				}
			}
		}
	}
	return val
}

// docLabel is a document's key as a CUE label: a hidden field or a
// definition by its name, anything else as label writes it.
func docLabel(key string) string {
	if stem, ok := strings.CutSuffix(key, "?"); ok && stem != "" {
		return docLabel(stem) + "?"
	}
	if stem, ok := strings.CutSuffix(key, "!"); ok && stem != "" {
		return docLabel(stem) + "!"
	}
	if (strings.HasPrefix(key, "_") || strings.HasPrefix(key, "#")) && ast.IsValidIdent(key) {
		return key
	}
	return label(key)
}

// splitList is the items of a list jsonToCUE wrote.
func splitList(list string) []string {
	l, err := parser.ParseExpr("$and", list, parser.ParseComments)
	if err != nil {
		return []string{list}
	}
	ll, ok := l.(*ast.ListLit)
	if !ok {
		return []string{list}
	}
	var out []string
	for _, e := range ll.Elts {
		// A comprehension is no item of its own: the list is one value.
		if _, ok := e.(*ast.Comprehension); ok {
			return []string{list}
		}
		t, err := nodeText(e)
		if err != nil {
			return []string{list}
		}
		out = append(out, t)
	}
	return out
}

// docMark brackets a document inside an expression's CUE: an SDK writes a
// value that only a document can carry, such as an object or a
// comprehension, as \x00<its JSON>\x00 where an operator or call reads it.
const docMark = "\x00"

// expandDocs is s with each document in it written as CUE.
func expandDocs(s string) (string, error) {
	var b strings.Builder
	for {
		i := strings.Index(s, docMark)
		if i < 0 {
			return b.String() + s, nil
		}
		j := strings.Index(s[i+1:], docMark)
		if j < 0 {
			return "", fmt.Errorf("a document in %q is not closed", s)
		}
		text, err := jsonToCUE(json.NewDecoder(strings.NewReader(s[i+1 : i+1+j])))
		if err != nil {
			return "", err
		}
		// An expression around it may bind tighter than its own operators.
		if !strings.HasPrefix(text, "{") && !strings.HasPrefix(text, "[") {
			text = "(" + text + ")"
		}
		b.WriteString(s[:i] + text)
		s = s[i+1+j+1:]
	}
}

// parenDisjunction is x in brackets where it is a disjunction, which & binds
// tighter than.
func parenDisjunction(x string) string {
	if e, err := parser.ParseExpr("", x); err == nil {
		if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.OR {
			return "(" + x + ")"
		}
	}
	return x
}

// unquoteCUE is the CUE source a $cue string holds: jsonToCUE quoted it.
func unquoteCUE(quoted string) string {
	s, err := literal.Unquote(quoted)
	if err != nil {
		return quoted
	}
	return s
}
