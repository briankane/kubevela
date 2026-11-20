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

// Package structured lowers a definition written against the vela/definition
// schema into the header-and-template form every other part of KubeVela reads.
package structured

import (
	_ "embed"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// Schema is the vela/definition package.
//
//go:embed schema.cue
var Schema string

// PackageName is the name the schema is registered under, imported as vela/definition.
const PackageName = "definition"

const importPath = "vela/" + PackageName

var kinds = map[string]string{"#Component": "component", "#Trait": "trait"}

// Lower returns src in the header-and-template form when it is written against
// vela/definition, and ok false, untouched, when it is not.
func Lower(src string) (lowered string, ok bool, err error) {
	f, err := parser.ParseFile("-", src, parser.ParseComments)
	if err != nil {
		return "", false, err
	}
	alias := definitionImport(f)
	if alias == "" {
		return "", false, nil
	}
	l := &lowering{alias: alias}
	out, err := l.file(f)
	if err != nil {
		return "", true, err
	}
	bs, err := format.Node(out, format.Simplify())
	if err != nil {
		return "", true, fmt.Errorf("formatting the lowered definition: %w", err)
	}
	return string(bs), true, nil
}

// WithContext returns src with the render context declared, so the
// definition can be checked against the schema before it is lowered.
func WithContext(src string) (string, error) {
	f, err := parser.ParseFile("-", src, parser.ParseComments)
	if err != nil {
		return "", err
	}
	alias := definitionImport(f)
	f.Decls = append(f.Decls, &ast.Field{
		Label: ast.NewIdent("context"),
		Value: &ast.SelectorExpr{X: ast.NewIdent(alias), Sel: ast.NewIdent("#Context")},
	})
	bs, err := format.Node(f)
	return string(bs), err
}

func definitionImport(f *ast.File) string {
	for _, spec := range f.Imports {
		if path, err := literal.Unquote(spec.Path.Value); err == nil && path == importPath {
			if spec.Name != nil {
				return spec.Name.Name
			}
			return PackageName
		}
	}
	return ""
}

type lowering struct {
	alias string
	kind  string

	imports []*ast.ImportSpec
	lets    []ast.Decl // definition-level lets and #definitions, in source order
	header  []ast.Decl
	attrs   []ast.Decl
	tmpl    []ast.Decl
	params  []ast.Decl
	status  map[string]ast.Expr // healthPolicy, customStatus, details
	slets   []ast.Decl          // lets local to status
}

func (l *lowering) file(f *ast.File) (*ast.File, error) {
	var name ast.Label
	var body *ast.StructLit
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.Package, *ast.CommentGroup, *ast.Attribute:
		case *ast.ImportDecl:
			for _, s := range d.Specs {
				if p, _ := literal.Unquote(s.Path.Value); p != importPath {
					l.imports = append(l.imports, s)
				}
			}
		case *ast.LetClause:
			l.lets = append(l.lets, d)
		case *ast.Field:
			if isDefinition(d.Label) {
				l.lets = append(l.lets, d)
				continue
			}
			kind, s, ok := l.declaration(d.Value)
			if !ok {
				return nil, fmt.Errorf("%s: a file written against %s holds one %s.#Component or %s.#Trait, and nothing else", labelName(d.Label), importPath, l.alias, l.alias)
			}
			if body != nil {
				return nil, fmt.Errorf("%s: one definition per file", labelName(d.Label))
			}
			name, body, l.kind = d.Label, s, kind
		default:
			return nil, fmt.Errorf("unexpected %T at the top of the file", d)
		}
	}
	if body == nil {
		return nil, fmt.Errorf("imports %s but declares no %s.#Component or %s.#Trait", importPath, l.alias, l.alias)
	}
	if err := l.body(body); err != nil {
		return nil, fmt.Errorf("%s: %w", labelName(name), err)
	}
	return l.assemble(name)
}

// declaration reports whether v is <alias>.#Kind & {...}, in either order.
func (l *lowering) declaration(v ast.Expr) (string, *ast.StructLit, bool) {
	b, ok := v.(*ast.BinaryExpr)
	if !ok || b.Op != token.AND {
		return "", nil, false
	}
	for _, pair := range [][2]ast.Expr{{b.X, b.Y}, {b.Y, b.X}} {
		sel, ok := pair[0].(*ast.SelectorExpr)
		s, ok2 := pair[1].(*ast.StructLit)
		if !ok || !ok2 {
			continue
		}
		if x, ok := sel.X.(*ast.Ident); ok && x.Name == l.alias {
			if kind, ok := kinds[labelName(sel.Sel)]; ok {
				return kind, s, true
			}
		}
	}
	return "", nil, false
}

var headerFields = map[string]bool{"description": true, "alias": true, "labels": true, "annotations": true, "extends": true, "abstract": true}

var traitAttributes = map[string]string{
	"podDisruptive": "podDisruptive", "stage": "stage", "appliesTo": "appliesToWorkloads",
	"conflictsWith": "conflictsWith", "workloadRefPath": "workloadRefPath",
}

func (l *lowering) body(s *ast.StructLit) error {
	if err := rewriteParams(s); err != nil {
		return err
	}
	for _, e := range s.Elts {
		switch e := e.(type) {
		case *ast.CommentGroup:
		case *ast.LetClause:
			l.lets = append(l.lets, e)
		case *ast.Field:
			if err := l.field(e); err != nil {
				return err
			}
		default:
			return fmt.Errorf("%s: only fields and lets may appear at the top of a definition", describe(e))
		}
	}
	return nil
}

func (l *lowering) field(f *ast.Field) error {
	name := labelName(f.Label)
	switch {
	case isDefinition(f.Label):
		l.lets = append(l.lets, f)
	case headerFields[name]:
		l.header = append(l.header, field(name, f.Value))
	case name == "attributes":
		s, ok := f.Value.(*ast.StructLit)
		if !ok {
			return fmt.Errorf("attributes must be a struct")
		}
		l.attrs = append(l.attrs, s.Elts...)
	case name == "params":
		return l.parameters(f.Value)
	case name == "outputs":
		return l.outputs(f.Value)
	case name == "status":
		return l.statusBlock(f.Value)
	case l.kind == "component" && name == "podDisruptive":
		l.attrs = append(l.attrs, field(name, f.Value))
	case l.kind == "component" && name == "workload":
		return l.workload(f.Value)
	case l.kind == "trait" && traitAttributes[name] != "":
		l.attrs = append(l.attrs, field(traitAttributes[name], f.Value))
	case l.kind == "trait" && (name == "patch" || name == "patchOutputs"):
		l.tmpl = append(l.tmpl, keep(f, name))
	case l.kind == "trait" && name == "errors":
		l.tmpl = append(l.tmpl, keep(f, "errs"))
	default:
		return fmt.Errorf("%s is not a field of a %s", name, l.kind)
	}
	return nil
}

func (l *lowering) parameters(v ast.Expr) error {
	s, ok := v.(*ast.StructLit)
	if !ok {
		return fmt.Errorf("params must be a struct of parameters")
	}
	for _, e := range s.Elts {
		f, ok := e.(*ast.Field)
		if !ok {
			if _, c := e.(*ast.CommentGroup); c {
				continue
			}
			return fmt.Errorf("params: %s, only parameters may appear here", describe(e))
		}
		p, err := l.parameter(f)
		if err != nil {
			return fmt.Errorf("params.%s: %w", labelName(f.Label), err)
		}
		l.params = append(l.params, p)
	}
	return nil
}

func (l *lowering) parameter(f *ast.Field) (*ast.Field, error) {
	s, ok := l.structOf(f.Value, "#Parameter")
	if !ok {
		return nil, fmt.Errorf("a parameter is a struct: {type: ..., description: ...}")
	}
	var typ, def ast.Expr
	var markers []string
	var usage, short string
	flags := map[string]bool{}
	for _, e := range s.Elts {
		pf, ok := e.(*ast.Field)
		if !ok {
			continue
		}
		var err error
		switch k := labelName(pf.Label); k {
		case "type":
			typ = pf.Value
		case "default":
			def = pf.Value
		case "description":
			usage, err = stringLit(pf.Value)
		case "short":
			short, err = stringLit(pf.Value)
		case "required", "hidden", "immutable", "final":
			flags[k], err = boolLit(pf.Value)
		default:
			err = fmt.Errorf("%s is not a field of a parameter", k)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", labelName(pf.Label), err)
		}
	}
	if typ == nil {
		return nil, fmt.Errorf("type is required")
	}
	if flags["required"] && def != nil {
		return nil, fmt.Errorf("a parameter with a default is never required; drop one")
	}
	if usage != "" {
		markers = append(markers, "+usage="+usage)
	}
	if short != "" {
		markers = append(markers, "+short="+short)
	}
	for _, m := range []struct{ flag, marker string }{{"hidden", "+ignore"}, {"immutable", "+immutable"}, {"final", "+final"}} {
		if flags[m.flag] {
			markers = append(markers, m.marker)
		}
	}
	value := typ
	if def != nil {
		value = &ast.BinaryExpr{Op: token.OR, X: &ast.UnaryExpr{Op: token.MUL, X: def}, Y: typ}
	}
	out := &ast.Field{Label: f.Label, Value: value}
	if !flags["required"] && def == nil {
		out.Constraint = token.OPTION
	}
	if len(markers) > 0 {
		cg := &ast.CommentGroup{Doc: true}
		for _, m := range markers {
			cg.List = append(cg.List, &ast.Comment{Text: "// " + m})
		}
		ast.AddComment(out, cg)
	}
	return out, nil
}

func (l *lowering) workload(v ast.Expr) error {
	s, ok := v.(*ast.StructLit)
	if !ok {
		return fmt.Errorf("workload must be a struct")
	}
	var resource, definition, typ ast.Expr
	for _, e := range s.Elts {
		f, ok := e.(*ast.Field)
		if !ok {
			continue
		}
		switch labelName(f.Label) {
		case "resource":
			resource = f.Value
		case "definition":
			definition = f.Value
		case "type":
			typ = f.Value
		default:
			return fmt.Errorf("workload.%s is not a field of a workload", labelName(f.Label))
		}
	}
	if resource == nil {
		return fmt.Errorf("workload.resource is required")
	}
	if definition == nil {
		gvk, err := literalGVK(resource)
		if err != nil {
			return fmt.Errorf("workload.definition: %w", err)
		}
		definition = gvk
	}
	w := []any{field("definition", definition)}
	if typ != nil {
		w = append(w, field("type", typ))
	}
	l.attrs = append(l.attrs, field("workload", ast.NewStruct(w...)))
	l.tmpl = append(l.tmpl, field("output", resource))
	return nil
}

func (l *lowering) outputs(v ast.Expr) error {
	s, ok := v.(*ast.StructLit)
	if !ok {
		return fmt.Errorf("outputs must be a struct of outputs")
	}
	for _, e := range s.Elts {
		f, ok := e.(*ast.Field)
		if !ok {
			continue
		}
		o, ok := l.structOf(f.Value, "#Output")
		if !ok {
			return fmt.Errorf("outputs.%s must be a struct", labelName(f.Label))
		}
		var when, resource ast.Expr
		for _, oe := range o.Elts {
			of, ok := oe.(*ast.Field)
			if !ok {
				continue
			}
			switch labelName(of.Label) {
			case "when":
				when = of.Value
			case "resource":
				resource = of.Value
			default:
				return fmt.Errorf("outputs.%s.%s is not a field of an output", labelName(f.Label), labelName(of.Label))
			}
		}
		if resource == nil {
			return fmt.Errorf("outputs.%s.resource is required", labelName(f.Label))
		}
		out := field("outputs", ast.NewStruct(&ast.Field{Label: f.Label, Value: resource}))
		if when == nil {
			l.tmpl = append(l.tmpl, out)
			continue
		}
		l.tmpl = append(l.tmpl, &ast.Comprehension{
			Clauses: []ast.Clause{&ast.IfClause{Condition: when}},
			Value:   ast.NewStruct(out),
		})
	}
	return nil
}

var statusTargets = map[string]struct{ attr, field string }{
	"healthy": {"healthPolicy", "isHealth"},
	"message": {"customStatus", "message"},
	"details": {"details", ""},
}

func (l *lowering) statusBlock(v ast.Expr) error {
	s, ok := v.(*ast.StructLit)
	if !ok {
		return fmt.Errorf("status must be a struct")
	}
	l.status = map[string]ast.Expr{}
	for _, e := range s.Elts {
		switch e := e.(type) {
		case *ast.CommentGroup:
		case *ast.LetClause:
			l.slets = append(l.slets, e)
		case *ast.Field:
			name := labelName(e.Label)
			if _, ok := statusTargets[name]; !ok {
				return fmt.Errorf("status.%s is not a field of a status", name)
			}
			l.status[name] = e.Value
		default:
			return fmt.Errorf("status: %s, only lets and fields may appear here", describe(e))
		}
	}
	return nil
}

func (l *lowering) assemble(name ast.Label) (*ast.File, error) {
	if len(l.status) > 0 {
		st := []any{}
		for _, k := range []string{"healthy", "message", "details"} {
			v, ok := l.status[k]
			if !ok {
				continue
			}
			t := statusTargets[k]
			var decls []ast.Decl
			if t.field != "" {
				decls = []ast.Decl{field(t.field, v)}
			} else if ds, ok := v.(*ast.StructLit); ok {
				decls = ds.Elts
			} else {
				return nil, fmt.Errorf("status.details must be a struct")
			}
			src, err := l.snippet(decls)
			if err != nil {
				return nil, fmt.Errorf("status.%s: %w", k, err)
			}
			st = append(st, field(t.attr, &ast.BasicLit{Kind: token.STRING, Value: literal.String.WithOptionalTabIndent(3).Quote(src)}))
		}
		l.attrs = append(l.attrs, field("status", ast.NewStruct(st...)))
	}

	header := []any{field("type", ast.NewString(l.kind))}
	for _, d := range l.header {
		header = append(header, d)
	}
	if len(l.attrs) > 0 {
		attrs := make([]any, len(l.attrs))
		for i, a := range l.attrs {
			attrs[i] = a
		}
		header = append(header, field("attributes", ast.NewStruct(attrs...)))
	}

	tmpl := append(append([]ast.Decl{}, l.lets...), l.tmpl...)
	if len(l.params) > 0 {
		ps := make([]any, len(l.params))
		for i, p := range l.params {
			ps[i] = p
		}
		tmpl = append(tmpl, field("parameter", ast.NewStruct(ps...)))
	} else {
		tmpl = append(tmpl, field("parameter", ast.NewStruct()))
	}

	out := &ast.File{}
	if imps := usedImports(l.imports, tmpl); len(imps) > 0 {
		out.Decls = append(out.Decls, &ast.ImportDecl{Specs: imps})
	}
	out.Decls = append(out.Decls,
		&ast.Field{Label: name, Value: ast.NewStruct(header...)},
		field("template", &ast.StructLit{Elts: tmpl}),
	)
	return out, nil
}

// snippet is a status program: decls plus the lets, definitions and imports
// they read, since the controller evaluates it on its own.
func (l *lowering) snippet(decls []ast.Decl) (string, error) {
	pool := append(append([]ast.Decl{}, l.lets...), l.slets...)
	body := closure(pool, decls)
	f := &ast.File{}
	if imps := usedImports(l.imports, body); len(imps) > 0 {
		f.Decls = append(f.Decls, &ast.ImportDecl{Specs: imps})
	}
	f.Decls = append(f.Decls, body...)
	bs, err := format.Node(f, format.Simplify())
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(bs)), nil
}

// closure is decls preceded by the members of pool they read, transitively,
// in pool order.
func closure(pool, decls []ast.Decl) []ast.Decl {
	need := map[string]bool{}
	for _, d := range decls {
		for n := range references(d) {
			need[n] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for _, p := range pool {
			if n := declName(p); need[n] {
				for r := range references(p) {
					if !need[r] {
						need[r], changed = true, true
					}
				}
			}
		}
	}
	var out []ast.Decl
	for _, p := range pool {
		if need[declName(p)] {
			out = append(out, p)
		}
	}
	return append(out, decls...)
}

func declName(d ast.Decl) string {
	switch d := d.(type) {
	case *ast.LetClause:
		return d.Ident.Name
	case *ast.Field:
		return labelName(d.Label)
	}
	return ""
}

// references are the identifiers n reads, labels and selectors aside.
func references(n ast.Node) map[string]bool {
	refs := map[string]bool{}
	astutil.Apply(n, func(c astutil.Cursor) bool {
		id, ok := c.Node().(*ast.Ident)
		if !ok {
			return true
		}
		switch p := c.Parent().Node().(type) {
		case *ast.Field:
			if p.Label == id {
				return true
			}
		case *ast.SelectorExpr:
			if p.Sel == id {
				return true
			}
		case *ast.LetClause:
			if p.Ident == id {
				return true
			}
		}
		refs[id.Name] = true
		return true
	}, nil)
	return refs
}

func usedImports(specs []*ast.ImportSpec, decls []ast.Decl) []*ast.ImportSpec {
	used := map[string]bool{}
	for _, d := range decls {
		for n := range references(d) {
			used[n] = true
		}
	}
	var out []*ast.ImportSpec
	for _, s := range specs {
		name := ""
		if s.Name != nil {
			name = s.Name.Name
		} else if p, err := literal.Unquote(s.Path.Value); err == nil {
			name = p[strings.LastIndex(p, "/")+1:]
		}
		if used[name] {
			out = append(out, &ast.ImportSpec{Name: s.Name, Path: s.Path})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path.Value < out[j].Path.Value })
	return out
}

// rewriteParams turns params.<name>.value into parameter.<name> across the
// definition, and refuses any other read of params.
func rewriteParams(s *ast.StructLit) error {
	var bad []string
	astutil.Apply(s, func(c astutil.Cursor) bool {
		if f, ok := c.Node().(*ast.Field); ok && labelName(f.Label) == "params" && c.Parent().Node() == ast.Node(s) {
			return false
		}
		if sel, ok := c.Node().(*ast.SelectorExpr); ok && labelName(sel.Sel) == "value" {
			if inner, ok := sel.X.(*ast.SelectorExpr); ok && isIdent(inner.X, "params") {
				c.Replace(paramRef(labelName(inner.Sel)))
				return false
			}
			if idx, ok := sel.X.(*ast.IndexExpr); ok && isIdent(idx.X, "params") {
				if key, err := stringLit(idx.Index); err == nil {
					c.Replace(paramRef(key))
					return false
				}
			}
		}
		if id, ok := c.Node().(*ast.Ident); ok && id.Name == "params" {
			if f, ok := c.Parent().Node().(*ast.Field); ok && f.Label == id {
				return true
			}
			if sel, ok := c.Parent().Node().(*ast.SelectorExpr); ok && sel.Sel == id {
				return true
			}
			bad = append(bad, fmt.Sprintf("line %d", id.Pos().Line()))
		}
		return true
	}, nil)
	if len(bad) > 0 {
		return fmt.Errorf("read a parameter as params.<name>.value (%s)", strings.Join(bad, ", "))
	}
	return nil
}

func paramRef(name string) ast.Expr {
	if ast.IsValidIdent(name) && !strings.HasPrefix(name, "#") && !strings.HasPrefix(name, "_") {
		return &ast.SelectorExpr{X: ast.NewIdent("parameter"), Sel: ast.NewIdent(name)}
	}
	return &ast.IndexExpr{X: ast.NewIdent("parameter"), Index: ast.NewString(name)}
}

// structOf unwraps <alias>.#Name & {...} to its struct.
func (l *lowering) structOf(v ast.Expr, name string) (*ast.StructLit, bool) {
	if s, ok := v.(*ast.StructLit); ok {
		return s, true
	}
	b, ok := v.(*ast.BinaryExpr)
	if !ok || b.Op != token.AND {
		return nil, false
	}
	for _, pair := range [][2]ast.Expr{{b.X, b.Y}, {b.Y, b.X}} {
		sel, ok := pair[0].(*ast.SelectorExpr)
		s, ok2 := pair[1].(*ast.StructLit)
		if ok && ok2 && isIdent(sel.X, l.alias) && labelName(sel.Sel) == name {
			return s, true
		}
	}
	return nil, false
}

func literalGVK(resource ast.Expr) (ast.Expr, error) {
	s, ok := resource.(*ast.StructLit)
	if !ok {
		return nil, fmt.Errorf("give it explicitly: the resource is not a struct literal")
	}
	gvk := map[string]string{}
	for _, e := range s.Elts {
		if f, ok := e.(*ast.Field); ok {
			if k := labelName(f.Label); k == "apiVersion" || k == "kind" {
				v, err := stringLit(f.Value)
				if err != nil {
					return nil, fmt.Errorf("give it explicitly: the resource's %s is not a string literal", k)
				}
				gvk[k] = v
			}
		}
	}
	if gvk["apiVersion"] == "" || gvk["kind"] == "" {
		return nil, fmt.Errorf("give it explicitly: the resource has no literal apiVersion and kind")
	}
	return ast.NewStruct("apiVersion", ast.NewString(gvk["apiVersion"]), "kind", ast.NewString(gvk["kind"])), nil
}

func field(name string, v ast.Expr) *ast.Field {
	return &ast.Field{Label: ast.NewIdent(name), Value: v}
}

// keep is f under a new name, its comments, and so its patch markers, kept.
func keep(f *ast.Field, name string) *ast.Field {
	out := &ast.Field{Label: ast.NewIdent(name), Value: f.Value}
	ast.SetComments(out, ast.Comments(f))
	return out
}

func isDefinition(l ast.Label) bool { return strings.HasPrefix(labelName(l), "#") }

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

func labelName(l ast.Label) string {
	switch l := l.(type) {
	case *ast.Ident:
		return l.Name
	case *ast.BasicLit:
		if s, err := literal.Unquote(l.Value); err == nil {
			return s
		}
		return l.Value
	}
	return fmt.Sprintf("%T", l)
}

func stringLit(e ast.Expr) (string, error) {
	if b, ok := e.(*ast.BasicLit); ok && b.Kind == token.STRING {
		return literal.Unquote(b.Value)
	}
	return "", fmt.Errorf("must be a string literal")
}

func boolLit(e ast.Expr) (bool, error) {
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind == token.TRUE || e.Kind == token.FALSE {
			return strconv.ParseBool(e.Value)
		}
	case *ast.Ident:
		if e.Name == "true" || e.Name == "false" {
			return e.Name == "true", nil
		}
	}
	return false, fmt.Errorf("must be true or false")
}

func describe(n ast.Node) string {
	return fmt.Sprintf("%T at line %d", n, n.Pos().Line())
}
