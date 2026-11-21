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
	"go/format"
	"sort"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"

	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
)

// The SDK generators read the schema's types and markers. A +expr field takes
// a literal or a CUE expression, a +cue field CUE source, and a +internal
// field is left out.

type genType struct {
	kind   string // string, bool, int, number, any, ref, map, list, struct, enum, expr, cue
	ref    string
	elem   *genType
	enums  []string
	fields []genField
	embeds []string
	open   bool
}

type genField struct {
	name     string
	doc      string
	typ      *genType
	optional bool // absent unless set: ? or a default
	nilable  bool // optional with no default, so false or 0 must be told from unset
}

func genModel() (map[string]*genType, []string, error) {
	defs, err := schemaDefs()
	if err != nil {
		return nil, nil, err
	}
	model := map[string]*genType{}
	var names []string
	for name, f := range defs {
		ms, err := markersOf(f)
		if err != nil {
			return nil, nil, err
		}
		if hasMarker(ms, "internal") {
			continue
		}
		t, err := genOf(f.Value)
		if err != nil {
			return nil, nil, fmt.Errorf("%s: %w", name, err)
		}
		n := strings.TrimPrefix(name, "#")
		model[n] = t
		names = append(names, n)
	}
	if err := addContextTypes(model); err != nil {
		return nil, nil, err
	}
	names = names[:0]
	for n := range model {
		names = append(names, n)
	}
	sort.Strings(names)
	return model, names, nil
}

// contextTypeName names a context surface's type: workflowstep-template is
// WorkflowstepTemplateContext.
func contextTypeName(surface string) string {
	var b strings.Builder
	for _, part := range strings.Split(surface, "-") {
		b.WriteString(exported(part))
	}
	return b.String() + "Context"
}

// addContextTypes adds the context registry's groups, and the surface each
// role's template reads with every surface it embeds, so a definition's
// context is typed as the controller builds it.
func addContextTypes(model map[string]*genType) error {
	f, err := parser.ParseFile("context.cue", propexpr.RegistrySource(), parser.ParseComments)
	if err != nil {
		return err
	}
	places := map[string]ast.Expr{}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.Field)
		if !ok {
			continue
		}
		name := labelName(fd.Label)
		switch {
		case isDefinition(fd.Label):
			t, err := genOf(fd.Value)
			if err != nil {
				return fmt.Errorf("context %s: %w", name, err)
			}
			model[strings.TrimPrefix(name, "#")] = t
		case name == "surfaces" || name == "templates":
			s, _ := fd.Value.(*ast.StructLit)
			for _, el := range s.Elts {
				if sf, ok := el.(*ast.Field); ok {
					places[labelName(sf.Label)] = sf.Value
				}
			}
		}
	}
	defs, err := schemaDefs()
	if err != nil {
		return err
	}
	var add func(surface string) error
	add = func(surface string) error {
		name := contextTypeName(surface)
		if _, done := model[name]; done {
			return nil
		}
		v, ok := places[surface]
		if !ok {
			return fmt.Errorf("no context surface %q", surface)
		}
		t, err := genOf(v)
		if err != nil {
			return fmt.Errorf("context %s: %w", surface, err)
		}
		model[name] = t
		if s, ok := v.(*ast.StructLit); ok {
			for _, el := range s.Elts {
				if e, ok := el.(*ast.EmbedDecl); ok {
					if sel, ok := e.Expr.(*ast.SelectorExpr); ok {
						if err := add(labelName(sel.Sel)); err != nil {
							return err
						}
					}
				}
			}
		}
		return nil
	}
	for _, f := range defs {
		ms, err := markersOf(f)
		if err != nil {
			return err
		}
		for _, m := range ms {
			if m.key == "context" {
				if err := add(m.value); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func hasMarker(ms []marker, key string) bool {
	for _, m := range ms {
		if m.key == key {
			return true
		}
	}
	return false
}

func genOf(e ast.Expr) (*genType, error) {
	switch e := e.(type) {
	case *ast.Ident:
		switch e.Name {
		case "string", "bool", "int", "number":
			return &genType{kind: e.Name}, nil
		case "float":
			return &genType{kind: "number"}, nil
		}
		if strings.HasPrefix(e.Name, "#") {
			return &genType{kind: "ref", ref: strings.TrimPrefix(e.Name, "#")}, nil
		}
		return &genType{kind: "any"}, nil
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			s, _ := literal.Unquote(e.Value)
			return &genType{kind: "enum", enums: []string{s}}, nil
		}
		return &genType{kind: "any"}, nil
	case *ast.UnaryExpr:
		return genOf(e.X)
	case *ast.ParenExpr:
		return genOf(e.X)
	case *ast.BinaryExpr:
		if e.Op == token.AND {
			return genOf(e.X)
		}
		var alts []ast.Expr
		var flatten func(x ast.Expr)
		flatten = func(x ast.Expr) {
			if b, ok := x.(*ast.BinaryExpr); ok && b.Op == token.OR {
				flatten(b.X)
				flatten(b.Y)
				return
			}
			if u, ok := x.(*ast.UnaryExpr); ok && u.Op == token.MUL {
				return // the default stands for its type
			}
			alts = append(alts, x)
		}
		flatten(e)
		var enums []string
		for _, a := range alts {
			t, err := genOf(a)
			if err != nil {
				return nil, err
			}
			if t.kind != "enum" {
				if len(alts) == 1 {
					return t, nil
				}
				return &genType{kind: "any"}, nil
			}
			enums = append(enums, t.enums...)
		}
		return &genType{kind: "enum", enums: enums}, nil
	case *ast.ListLit:
		if len(e.Elts) == 1 {
			if el, ok := e.Elts[0].(*ast.Ellipsis); ok {
				t, err := genOf(el.Type)
				if el.Type == nil {
					t, err = &genType{kind: "any"}, nil
				}
				return &genType{kind: "list", elem: t}, err
			}
		}
		return &genType{kind: "list", elem: &genType{kind: "any"}}, nil
	case *ast.StructLit:
		t := &genType{kind: "struct"}
		for _, el := range e.Elts {
			switch el := el.(type) {
			case *ast.Ellipsis:
				t.open = true
			case *ast.EmbedDecl:
				switch x := el.Expr.(type) {
				case *ast.Ident:
					t.embeds = append(t.embeds, strings.TrimPrefix(x.Name, "#"))
				case *ast.SelectorExpr:
					t.embeds = append(t.embeds, contextTypeName(labelName(x.Sel)))
				}
			case *ast.Field:
				if isDefinition(el.Label) {
					continue
				}
				if _, pattern := el.Label.(*ast.ListLit); pattern {
					v, err := genOf(el.Value)
					if err != nil {
						return nil, err
					}
					if len(e.Elts) == 1 {
						return &genType{kind: "map", elem: v}, nil
					}
					t.open = true
					continue
				}
				ms, err := markersOf(el)
				if err != nil {
					return nil, err
				}
				if hasMarker(ms, "internal") {
					continue
				}
				ft, err := genOf(el.Value)
				if err != nil {
					return nil, err
				}
				switch {
				case hasMarker(ms, "cue"):
					ft = &genType{kind: "cue"}
				case hasMarker(ms, "expr"):
					ft = &genType{kind: "expr", elem: ft}
				}
				hasDefault := false
				ast.Walk(el.Value, func(n ast.Node) bool {
					if u, ok := n.(*ast.UnaryExpr); ok && u.Op == token.MUL {
						hasDefault = true
					}
					return true
				}, nil)
				optional := el.Constraint == token.OPTION || hasDefault
				t.fields = append(t.fields, genField{
					name:     labelName(el.Label),
					doc:      docText(el),
					typ:      ft,
					optional: optional,
					nilable:  el.Constraint == token.OPTION && !hasDefault,
				})
			}
		}
		if len(t.fields) == 0 && len(t.embeds) == 0 {
			return &genType{kind: "map", elem: &genType{kind: "any"}}, nil
		}
		return t, nil
	}
	return &genType{kind: "any"}, nil
}

// docText is a field's doc comment, markers aside.
func docText(n ast.Node) string {
	var lines []string
	for _, cg := range ast.Comments(n) {
		if !cg.Doc {
			continue
		}
		for _, c := range cg.List {
			t := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			if u, ok := strings.CutPrefix(t, "+usage="); ok {
				t = u
			} else if strings.HasPrefix(t, "+") {
				continue
			}
			if t != "" {
				lines = append(lines, t)
			}
		}
	}
	return strings.Join(lines, " ")
}

func exported(name string) string {
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// GenerateGo writes the schema's types as Go, for package pkg.
func GenerateGo(pkg string) (string, error) {
	model, names, err := genModel()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated from the vela/definition schema; DO NOT EDIT.\n\npackage %s\n", pkg)
	var extra []string
	var goType func(owner string, f genField, t *genType) string
	goType = func(owner string, f genField, t *genType) string {
		switch t.kind {
		case "string", "enum":
			return "string"
		case "bool":
			return "bool"
		case "int":
			return "int64"
		case "number":
			return "float64"
		case "ref":
			return t.ref
		case "map":
			return "map[string]" + goType(owner, f, t.elem)
		case "list":
			return "[]" + goType(owner, f, t.elem)
		case "expr":
			return "Expr[" + goType(owner, f, t.elem) + "]"
		case "cue":
			return "Cue"
		case "struct":
			name := owner + exported(f.name)
			extra = append(extra, goStruct(name, t, goType))
			return name
		}
		return "any"
	}
	for _, n := range names {
		t := model[n]
		b.WriteString("\n")
		switch {
		case t.kind == "struct" && t.open:
			fmt.Fprintf(&b, "// %s is open: any fields beside its own.\ntype %s map[string]any\n", n, n)
		case t.kind == "struct":
			b.WriteString(goStruct(n, t, goType))
		default:
			fmt.Fprintf(&b, "type %s %s\n", n, goType(n, genField{}, t))
		}
	}
	for _, e := range extra {
		b.WriteString("\n" + e)
	}
	out, err := format.Source([]byte(b.String()))
	return string(out), err
}

func goStruct(name string, t *genType, goType func(string, genField, *genType) string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "type %s struct {\n", name)
	for _, e := range t.embeds {
		fmt.Fprintf(&b, "\t%s\n", e)
	}
	for _, f := range t.fields {
		typ := goType(name, f, f.typ)
		tag := f.name
		switch {
		case f.typ.kind == "expr" || f.typ.kind == "cue" || f.optional:
			tag += ",omitzero"
		}
		if f.nilable && (f.typ.kind == "bool" || f.typ.kind == "int" || f.typ.kind == "number") {
			typ = "*" + typ
		}
		if f.doc != "" {
			fmt.Fprintf(&b, "\t// %s\n", f.doc)
		}
		fmt.Fprintf(&b, "\t%s %s `json:\"%s\"`\n", exported(f.name), typ, tag)
	}
	b.WriteString("}\n")
	return b.String()
}

// GenerateTS writes the schema's types as TypeScript.
func GenerateTS() (string, error) {
	model, names, err := genModel()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("// Code generated from the vela/definition schema; DO NOT EDIT.\n\n")
	b.WriteString("/** Cue is CUE source of type T: an expression, or a type when T is the type it describes. */\n")
	b.WriteString("export interface Cue<T = unknown> { readonly $cue: string; readonly __type?: T }\n\n")
	b.WriteString("/** Expr is a literal T or a CUE expression of type T. */\nexport type Expr<T> = T | Cue<T>;\n")
	var tsType func(t *genType) string
	tsType = func(t *genType) string {
		switch t.kind {
		case "string":
			return "string"
		case "enum":
			var q []string
			for _, e := range t.enums {
				q = append(q, literal.String.Quote(e))
			}
			return strings.Join(q, " | ")
		case "bool":
			return "boolean"
		case "int", "number":
			return "number"
		case "ref":
			return t.ref
		case "map":
			return "Record<string, " + tsType(t.elem) + ">"
		case "list":
			return "Array<" + tsType(t.elem) + ">"
		case "expr":
			return "Expr<" + tsType(t.elem) + ">"
		case "cue":
			return "Cue"
		case "struct":
			var parts []string
			for _, f := range t.fields {
				opt := ""
				if f.optional {
					opt = "?"
				}
				parts = append(parts, fmt.Sprintf("%s%s: %s", f.name, opt, tsType(f.typ)))
			}
			return "{ " + strings.Join(parts, "; ") + " }"
		}
		return "unknown"
	}
	for _, n := range names {
		t := model[n]
		b.WriteString("\n")
		if t.kind != "struct" {
			fmt.Fprintf(&b, "export type %s = %s;\n", n, tsType(t))
			continue
		}
		ext := ""
		if len(t.embeds) > 0 {
			ext = " extends " + strings.Join(t.embeds, ", ")
		}
		fmt.Fprintf(&b, "export interface %s%s {\n", n, ext)
		for _, f := range t.fields {
			if f.doc != "" {
				fmt.Fprintf(&b, "  /** %s */\n", f.doc)
			}
			opt := ""
			if f.optional {
				opt = "?"
			}
			fmt.Fprintf(&b, "  %s%s: %s;\n", f.name, opt, tsType(f.typ))
		}
		if t.open {
			b.WriteString("  [field: string]: unknown;\n")
		}
		b.WriteString("}\n")
	}
	// A built-in type is also a value: the CUE type a parameter declares.
	defs, err := schemaDefs()
	if err != nil {
		return "", err
	}
	var builtins []string
	for name, f := range defs {
		if ms, _ := markersOf(f); hasMarker(ms, "builtin") {
			builtins = append(builtins, strings.TrimPrefix(name, "#"))
		}
	}
	sort.Strings(builtins)
	for _, n := range builtins {
		fmt.Fprintf(&b, "\n/** %sType is the built-in type %s, for a parameter. */\nexport const %sType: Cue<%s> = { $cue: \"%s.#%s\" };\n", n, n, n, n, PackageName, n)
	}
	return b.String(), nil
}

// GenerateTSProviders writes the actions of provider packages, keyed by
// import path, as typed TypeScript: each action's $params and $returns, and
// a value a step passes to task().
func GenerateTSProviders(pkgs map[string]string) (string, error) {
	paths := make([]string, 0, len(pkgs))
	for p := range pkgs {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var b strings.Builder
	b.WriteString("// Code generated from the provider packages; DO NOT EDIT.\n")
	b.WriteString("import { Expr } from \"./types\";\n")
	b.WriteString("import { provider } from \"./typed\";\n")
	for _, path := range paths {
		f, err := parser.ParseFile(path, pkgs[path], parser.ParseComments)
		if err != nil {
			return "", err
		}
		ns := path[strings.LastIndex(path, "/")+1:]
		var actions []string
		for _, d := range f.Decls {
			fd, ok := d.(*ast.Field)
			if !ok || !isDefinition(fd.Label) {
				continue
			}
			s, ok := fd.Value.(*ast.StructLit)
			if !ok || !hasField(s, "#do") {
				continue
			}
			name := strings.TrimPrefix(labelName(fd.Label), "#")
			params, returns := "Record<string, never>", "Record<string, never>"
			for _, el := range s.Elts {
				f, ok := el.(*ast.Field)
				if !ok {
					continue
				}
				t, err := genOf(f.Value)
				if err != nil {
					return "", fmt.Errorf("%s.%s: %w", path, name, err)
				}
				switch labelName(f.Label) {
				case "$params":
					params = tsExprType(t)
				case "$returns":
					returns = tsExprType(t)
				}
			}
			doc := docText(fd)
			if doc != "" {
				doc = "  /** " + doc + " */\n"
			}
			actions = append(actions, fmt.Sprintf("%s  export const %s = provider<%s, %s>(%q, %q);\n", doc, name, params, returns, path, ns+".#"+name))
		}
		if len(actions) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\nexport namespace %s {\n%s}\n", ns, strings.Join(actions, ""))
	}
	return b.String(), nil
}

func hasField(s *ast.StructLit, name string) bool {
	for _, el := range s.Elts {
		if f, ok := el.(*ast.Field); ok && labelName(f.Label) == name {
			return true
		}
	}
	return false
}

// tsExprType is t as TypeScript with every field taking an expression.
func tsExprType(t *genType) string {
	switch t.kind {
	case "struct":
		var parts []string
		for _, f := range t.fields {
			opt := ""
			if f.optional {
				opt = "?"
			}
			parts = append(parts, fmt.Sprintf("%s%s: Expr<%s>", tsKey(f.name), opt, tsExprType(f.typ)))
		}
		if t.open {
			parts = append(parts, "[field: string]: unknown")
		}
		return "{ " + strings.Join(parts, "; ") + " }"
	case "map":
		return "Record<string, Expr<" + tsExprType(t.elem) + ">>"
	case "list":
		return "Array<Expr<" + tsExprType(t.elem) + ">>"
	case "string":
		return "string"
	case "enum":
		var q []string
		for _, e := range t.enums {
			q = append(q, literal.String.Quote(e))
		}
		return strings.Join(q, " | ")
	case "bool":
		return "boolean"
	case "int", "number":
		return "number"
	case "ref":
		return t.ref
	}
	return "unknown"
}
