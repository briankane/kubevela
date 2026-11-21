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
	"embed"
	"encoding/json"
	"fmt"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// Strategy is how a vela/definition definition becomes the stored form.
type Strategy int

const (
	// Lowering rewrites the definition's syntax in Go.
	Lowering Strategy = iota
	// Conversion keeps the definition as written and appends the schema's CUE
	// conversions, which compute what the controller reads.
	Conversion
)

// Mode selects the strategy FromCUEString uses.
var Mode = Lowering

// schemas stands in for DefinitionSchema objects: per kind, the authoring
// schema, the header conversion and the render conversion.
//
//go:embed schemas
var schemas embed.FS

// Compile evaluates a CUE program with the packages definitions may import.
type Compile func(src string) (cue.Value, error)

// Convert returns src in the header-and-template form, computed by the
// schema's conversions, and ok false when src is not written against
// vela/definition.
func Convert(src string, compile Compile) (string, bool, error) {
	f, err := parser.ParseFile("-", src, parser.ParseComments)
	if err != nil {
		return "", false, err
	}
	alias := definitionImport(f)
	if alias == "" {
		return "", false, nil
	}
	l := &lowering{alias: alias}
	var name ast.Label
	var body *ast.StructLit
	var top []ast.Decl
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.ImportDecl:
			for _, s := range d.Specs {
				if p, _ := unquote(s.Path.Value); p != importPath {
					l.imports = append(l.imports, s)
				}
			}
		case *ast.LetClause:
			top = append(top, d)
		case *ast.Field:
			if isDefinition(d.Label) {
				top = append(top, d)
				continue
			}
			kind, s, ok := l.declaration(d.Value)
			if !ok || body != nil {
				return "", true, fmt.Errorf("%s: a file written against %s holds one %s.#Component or %s.#Trait", labelName(d.Label), importPath, alias, alias)
			}
			name, body, l.kind = d.Label, s, kind
		}
	}
	if body == nil {
		return "", true, fmt.Errorf("imports %s but declares no definition", importPath)
	}

	part := func(p string) string {
		bs, err := schemas.ReadFile("schemas/" + p)
		if err != nil {
			panic(err)
		}
		return string(bs) + "\n"
	}
	imports, err := nodeText(&ast.File{Decls: []ast.Decl{&ast.ImportDecl{Lparen: token.Blank.Pos(), Specs: l.imports, Rparen: token.Newline.Pos()}}})
	if err != nil || len(l.imports) == 0 {
		imports = ""
	}
	topText, err := nodeText(&ast.File{Decls: top})
	if err != nil {
		return "", true, err
	}
	bodyText, err := nodeText(&ast.File{Decls: body.Elts})
	if err != nil {
		return "", true, err
	}
	program := part("common.cue") + part(l.kind+"/schema.cue") + topText + "\n" +
		"_def: #Definition & {\n" + bodyText + "\n}\n" + part("wire.cue")

	hv, err := compile(imports + "\n" + program + part(l.kind+"/header.cue") + "context: {...}\n")
	if err != nil {
		return "", true, fmt.Errorf("%s: %w", labelName(name), err)
	}
	var header map[string]any
	if err := hv.LookupPath(cue.ParsePath("header")).Decode(&header); err != nil {
		return "", true, fmt.Errorf("%s: evaluating the header: %w", labelName(name), err)
	}
	if st := statusPrograms(body, imports+"\n"+program); len(st) > 0 {
		attrs, _ := header["attributes"].(map[string]any)
		if attrs == nil {
			attrs = map[string]any{}
		}
		attrs["status"] = st
		header["attributes"] = attrs
	}
	hj, err := json.Marshal(header)
	if err != nil {
		return "", true, err
	}
	nameText, err := nodeText(&ast.File{Decls: []ast.Decl{&ast.Field{Label: name, Value: ast.NewNull()}}})
	if err != nil {
		return "", true, err
	}
	nameText = strings.TrimSuffix(strings.TrimSpace(nameText), "null")
	out := imports + "\n" + nameText + string(hj) + "\ntemplate: {\n" + program + part(l.kind+"/render.cue") + "}\n"
	return out, true, nil
}

// statusPrograms are the status snippets the controller evaluates on their
// own: the whole definition plus the one field it reads.
func statusPrograms(body *ast.StructLit, program string) map[string]any {
	reads := map[string]string{"healthy": "isHealth: _def.status.healthy", "message": "message: _def.status.message", "details": "_def.status.details"}
	attrs := map[string]string{"healthy": "healthPolicy", "message": "customStatus", "details": "details"}
	out := map[string]any{}
	for _, e := range body.Elts {
		f, ok := e.(*ast.Field)
		if !ok || labelName(f.Label) != "status" {
			continue
		}
		s, ok := f.Value.(*ast.StructLit)
		if !ok {
			continue
		}
		for _, se := range s.Elts {
			if sf, ok := se.(*ast.Field); ok {
				if r, ok := reads[labelName(sf.Label)]; ok {
					out[attrs[labelName(sf.Label)]] = program + r + "\n"
				}
			}
		}
	}
	return out
}

func nodeText(n ast.Node) (string, error) {
	bs, err := format.Node(n)
	return string(bs), err
}

func unquote(s string) (string, error) {
	return strings.Trim(s, `"`), nil
}
