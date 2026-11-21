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
	"cuelang.org/go/cue/ast/astutil"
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
	var body ast.Expr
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
			if body != nil {
				return "", true, fmt.Errorf("%s: one definition per file", labelName(d.Label))
			}
			name, body = d.Label, d.Value
		}
	}
	if body == nil {
		return "", true, fmt.Errorf("imports %s but declares no definition", importPath)
	}
	kind, ok := kindOf(body, alias, topDefinitions(top), nil)
	if !ok {
		return "", true, fmt.Errorf("%s: not a %s.#Component or %s.#Trait, directly or through a let or #definition", labelName(name), alias, alias)
	}
	l.kind = kind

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
	for _, d := range append(top, body) {
		unqualify(d, alias)
	}
	topText, err := nodeText(&ast.File{Decls: top})
	if err != nil {
		return "", true, err
	}
	bodyText, err := nodeText(body)
	if err != nil {
		return "", true, err
	}
	program := part("common.cue") + part(l.kind+"/schema.cue") + topText + "\n" +
		"_def: #Definition & " + bodyText + "\n" + part("wire.cue")

	hv, err := compile(imports + "\n" + program + part(l.kind+"/header.cue") + "context: {...}\n")
	if err != nil {
		return "", true, fmt.Errorf("%s: %w", labelName(name), err)
	}
	var header map[string]any
	if err := hv.LookupPath(cue.ParsePath("header")).Decode(&header); err != nil {
		return "", true, fmt.Errorf("%s: evaluating the header: %w", labelName(name), err)
	}
	if st := statusPrograms(hv, imports+"\n"+program); len(st) > 0 {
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
func statusPrograms(v cue.Value, program string) map[string]any {
	reads := map[string]string{"healthy": "isHealth: _def.status.healthy", "message": "message: _def.status.message", "details": "_def.status.details"}
	attrs := map[string]string{"healthy": "healthPolicy", "message": "customStatus", "details": "details"}
	out := map[string]any{}
	for field, read := range reads {
		if v.LookupPath(cue.MakePath(cue.Hid("_def", "_"), cue.Str("status"), cue.Str(field))).Exists() {
			out[attrs[field]] = program + read + "\n"
		}
	}
	return out
}

// kindOf is the role v declares: <alias>.#Component or <alias>.#Trait, either
// side of an &, directly or through a let or #definition of the file.
func kindOf(v ast.Expr, alias string, defs map[string]ast.Expr, seen map[string]bool) (string, bool) {
	switch v := v.(type) {
	case *ast.BinaryExpr:
		if v.Op != token.AND {
			return "", false
		}
		if k, ok := kindOf(v.X, alias, defs, seen); ok {
			return k, true
		}
		return kindOf(v.Y, alias, defs, seen)
	case *ast.ParenExpr:
		return kindOf(v.X, alias, defs, seen)
	case *ast.SelectorExpr:
		if x, ok := v.X.(*ast.Ident); ok && x.Name == alias {
			k, ok := kinds[labelName(v.Sel)]
			return k, ok
		}
	case *ast.Ident:
		if d, ok := defs[v.Name]; ok && !seen[v.Name] {
			if seen == nil {
				seen = map[string]bool{}
			}
			seen[v.Name] = true
			return kindOf(d, alias, defs, seen)
		}
	}
	return "", false
}

func topDefinitions(decls []ast.Decl) map[string]ast.Expr {
	out := map[string]ast.Expr{}
	for _, d := range decls {
		switch d := d.(type) {
		case *ast.Field:
			if isDefinition(d.Label) {
				out[labelName(d.Label)] = d.Value
			}
		case *ast.LetClause:
			out[d.Ident.Name] = d.Expr
		}
	}
	return out
}

// unqualify turns <alias>.#X into #X: the conversion declares the schema's
// types itself, since the stored template cannot import vela/definition.
func unqualify(n ast.Node, alias string) {
	astutil.Apply(n, func(c astutil.Cursor) bool {
		sel, ok := c.Node().(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if x, ok := sel.X.(*ast.Ident); ok && x.Name == alias && isDefinition(sel.Sel) {
			c.Replace(ast.NewIdent(labelName(sel.Sel)))
		}
		return true
	}, nil)
}

func nodeText(n ast.Node) (string, error) {
	bs, err := format.Node(n)
	return string(bs), err
}

func unquote(s string) (string, error) {
	return strings.Trim(s, `"`), nil
}
