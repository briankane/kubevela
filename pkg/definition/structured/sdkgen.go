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
	"fmt"
	"regexp"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// A definition is turned into SDK code through a small tree of the shapes
// every SDK can build: objects, lists, literals, reads of params and
// context, conditions, and CUE written as is for anything else.
type (
	gNode  interface{}
	gObj   struct{ fields []gField }
	gList  struct{ items []gNode }
	gLit   struct{ v any } // string, json.Number, bool or nil
	gRaw   struct{ src string }
	gAll   struct{ items []gNode }
	gField struct {
		kind fieldKind
		key  string   // a field's name, a let's name, or a clause as CUE
		cond gNode    // fIf
		vars string   // fFor
		src  gNode    // fFor
		doc  []string // markers, which the document carries
		note []string // the rest of the doc comment, as the code's comment
		val  gNode
	}
	// gEach is a list's element for each value a clause gives.
	gEach struct {
		clause gField
		val    gNode
	}
	// gRef reads params.<name>.value or context, then path.
	gRef struct {
		root string
		name string
		path []string
	}
	gOp struct {
		op   string // isSet, eq, ne, not, and, or
		args []gNode
	}
	gParams struct{ params []gParam }
	gParam  struct {
		name, raw, typ, desc, short, removed string
		defSrc                               string
		def                                  gNode
		optional, hidden, immutable, final   bool
	}
)

type fieldKind int

const (
	fPlain fieldKind = iota
	fIf
	fFor
	fClause
	fLet
	fDoc // a field's markers, kept apart from the field: val is their text
)

// sdkDef is a definition as the SDKs build it.
type sdkDef struct {
	kind, name string
	imports    []string
	helpers    gNode // nil when there is none
	spec       gNode
}

// readSDKDef reads one definition's source, as Split or LoadDir writes it.
func readSDKDef(src string, bindings Bindings) (*sdkDef, error) {
	f, err := parser.ParseFile("-", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	alias := definitionImport(f)
	if alias == "" {
		return nil, fmt.Errorf("not written against %s", importPath)
	}
	var shared, rest []ast.Decl
	var def *ast.Field
	d := &sdkDef{}
	aliases := map[string]string{}
	for _, decl := range f.Decls {
		switch x := decl.(type) {
		case *ast.Package, *ast.CommentGroup, *ast.Attribute:
		case *ast.ImportDecl:
			for _, s := range x.Specs {
				if p, err := literal.Unquote(s.Path.Value); err == nil && p != importPath {
					d.imports = append(d.imports, p)
					name := p[strings.LastIndex(p, "/")+1:]
					if s.Name != nil {
						name = s.Name.Name
					}
					aliases[name] = p
				}
			}
		case *ast.Field:
			if isShared(x.Label) {
				shared = append(shared, x)
				rest = append(rest, x)
				continue
			}
			if def != nil {
				return nil, fmt.Errorf("more than one definition")
			}
			def = x
		default:
			shared = append(shared, decl)
			rest = append(rest, decl)
		}
	}
	if def == nil {
		return nil, fmt.Errorf("no definition")
	}
	d.name = labelName(def.Label)
	role, ok := kindOf(def.Value, alias, topDefinitions(shared), nil)
	if !ok {
		return nil, fmt.Errorf("%s: no role", d.name)
	}
	if d.kind, _, err = roleMarkers(role); err != nil {
		return nil, err
	}
	c := &converter{alias: alias, imports: aliases, bind: bindings[roleSet(d.kind)]}
	if len(rest) > 0 {
		if o, ok := c.object(&ast.StructLit{Elts: rest}, false); ok {
			d.helpers = o
		} else {
			t, err := nodeText(&ast.File{Decls: rest})
			if err != nil {
				return nil, err
			}
			d.helpers = gRaw{strings.TrimSpace(t) + "\n"}
		}
	}
	var parts []gNode
	for _, x := range conjuncts(def.Value) {
		if sel, ok := x.(*ast.SelectorExpr); ok && isIdentNamed(sel.X, alias) {
			continue // the role, which the document adds
		}
		if s, ok := x.(*ast.StructLit); ok {
			if o, ok := c.object(s, true); ok {
				parts = append(parts, o)
				continue
			}
		}
		parts = append(parts, c.value(x))
	}
	switch len(parts) {
	case 0:
		d.spec = gObj{}
	case 1:
		d.spec = parts[0]
	default:
		d.spec = gAll{parts}
	}
	return d, nil
}

func conjuncts(e ast.Expr) []ast.Expr {
	switch x := e.(type) {
	case *ast.BinaryExpr:
		if x.Op == token.AND {
			return append(conjuncts(x.X), conjuncts(x.Y)...)
		}
	case *ast.ParenExpr:
		return conjuncts(x.X)
	}
	return []ast.Expr{e}
}

type converter struct {
	alias   string
	imports map[string]string              // import path by the name the file uses
	bind    map[string]map[string]*genType // what each package function takes
}

func (c *converter) raw(e ast.Node) gNode {
	t, err := nodeText(e)
	if err != nil {
		panic(err)
	}
	return gRaw{strings.TrimSpace(t)}
}

// operand is e for an operator: CUE as is in brackets unless it is a primary.
func (c *converter) operand(e ast.Expr) gNode {
	v := c.value(e)
	if r, ok := v.(gRaw); ok {
		switch e.(type) {
		case *ast.BinaryExpr, *ast.UnaryExpr:
			return gRaw{"(" + r.src + ")"}
		}
	}
	return v
}

func boolish(n gNode) bool {
	switch n.(type) {
	case gRef, gRaw, gOp:
		return true
	}
	return false
}

func (c *converter) value(e ast.Expr) gNode {
	switch x := e.(type) {
	case *ast.BasicLit:
		switch x.Kind {
		case token.STRING:
			if s, err := literal.Unquote(x.Value); err == nil && !strings.HasPrefix(x.Value, "#") && !strings.HasPrefix(x.Value, "'") {
				return gLit{s}
			}
		case token.INT, token.FLOAT:
			if json.Valid([]byte(x.Value)) {
				return gLit{json.Number(x.Value)}
			}
		case token.TRUE:
			return gLit{true}
		case token.FALSE:
			return gLit{false}
		case token.NULL:
			return gLit{nil}
		}
	case *ast.Ident:
		switch x.Name {
		case "true":
			return gLit{true}
		case "false":
			return gLit{false}
		case "null":
			return gLit{nil}
		}
	case *ast.StructLit:
		if o, ok := c.object(x, false); ok {
			return o
		}
	case *ast.ListLit:
		if l, ok := c.list(x); ok {
			return l
		}
	case *ast.ParenExpr:
		if v := c.value(x.X); !isRaw(v) {
			return v
		}
	case *ast.UnaryExpr:
		if x.Op == token.NOT {
			if v := c.operand(x.X); boolish(v) {
				return gOp{"not", []gNode{v}}
			}
		}
	case *ast.BinaryExpr:
		_, bottomY := x.Y.(*ast.BottomLit)
		switch {
		case x.Op == token.AND:
			if call, ok := c.call(x); ok {
				return call
			}
			var items []gNode
			native := false
			for _, p := range conjuncts(x) {
				v := c.value(p)
				native = native || !isRaw(v)
				items = append(items, v)
			}
			if native {
				return gAll{items}
			}
		case (x.Op == token.NEQ || x.Op == token.EQL) && bottomY:
			if v := c.operand(x.X); boolish(v) {
				set := gOp{"isSet", []gNode{v}}
				if x.Op == token.EQL {
					return gOp{"not", []gNode{set}}
				}
				return set
			}
		case x.Op == token.EQL || x.Op == token.NEQ:
			a, b := c.operand(x.X), c.operand(x.Y)
			if (boolish(a) || isLit(a)) && (boolish(b) || isLit(b)) {
				op := "eq"
				if x.Op == token.NEQ {
					op = "ne"
				}
				return gOp{op, []gNode{a, b}}
			}
		case x.Op == token.LAND || x.Op == token.LOR:
			a, b := c.operand(x.X), c.operand(x.Y)
			if boolish(a) && boolish(b) {
				op := "and"
				if x.Op == token.LOR {
					op = "or"
				}
				return gOp{op, []gNode{a, b}}
			}
		}
	}
	if r, ok := refOf(e); ok {
		return r
	}
	return c.raw(e)
}

func isRaw(n gNode) bool { _, ok := n.(gRaw); return ok }
func isLit(n gNode) bool {
	l, ok := n.(gLit)
	if !ok {
		return false
	}
	_, isMap := l.v.(map[string]any)
	return !isMap
}

// opNames are the methods a TypeScript reference answers itself, so a field
// of one of these names is not read through one.
var opNames = map[string]bool{"default": true, "eq": true, "ne": true, "isSet": true, "map": true, "gt": true,
	"ge": true, "lt": true, "le": true, "and": true, "or": true, "not": true, "toJSON": true, "$cue": true}

// refOf reads params.<name>.value... or context... .
func refOf(e ast.Expr) (gRef, bool) {
	var path []string
	for {
		switch x := e.(type) {
		case *ast.SelectorExpr:
			path = append([]string{labelName(x.Sel)}, path...)
			e = x.X
			continue
		case *ast.IndexExpr:
			b, ok := x.Index.(*ast.BasicLit)
			if !ok || b.Kind != token.STRING {
				return gRef{}, false
			}
			s, err := literal.Unquote(b.Value)
			if err != nil {
				return gRef{}, false
			}
			path = append([]string{s}, path...)
			e = x.X
			continue
		case *ast.Ident:
			for _, p := range path {
				if opNames[p] {
					return gRef{}, false
				}
			}
			switch {
			case x.Name == "context":
				return gRef{root: "context", path: path}, true
			case x.Name == "params" && len(path) >= 2 && path[1] == "value":
				return gRef{root: "params", name: path[0], path: path[2:]}, true
			}
		}
		return gRef{}, false
	}
}

func (c *converter) list(l *ast.ListLit) (gList, bool) {
	var out gList
	for _, e := range l.Elts {
		switch x := e.(type) {
		case *ast.Ellipsis:
			return gList{}, false
		case *ast.Comprehension:
			s, ok := x.Value.(*ast.StructLit)
			if !ok {
				return gList{}, false
			}
			cl, ok := c.clause(x.Clauses)
			if !ok {
				return gList{}, false
			}
			o, ok := c.object(s, false)
			if !ok {
				return gList{}, false
			}
			out.items = append(out.items, gEach{clause: cl, val: o})
		default:
			out.items = append(out.items, c.value(x))
		}
	}
	return out, true
}

// clause is a comprehension's clauses as a field's key: one if or one for
// read as SDK code, anything else as CUE.
func (c *converter) clause(clauses []ast.Clause) (gField, bool) {
	// format prints a clause only inside a comprehension.
	t, err := nodeText(&ast.ListLit{Elts: []ast.Expr{&ast.Comprehension{Clauses: clauses, Value: &ast.StructLit{}}}})
	if err != nil {
		return gField{}, false
	}
	text, ok := strings.CutSuffix(strings.TrimSpace(t), "{}]")
	text = strings.TrimSpace(strings.TrimPrefix(text, "["))
	if !ok || strings.Contains(text, "\n") {
		return gField{}, false
	}
	f := gField{kind: fClause, key: strings.TrimSpace(text)}
	if len(clauses) == 1 {
		switch x := clauses[0].(type) {
		case *ast.IfClause:
			f.kind, f.cond = fIf, c.value(x.Condition)
		case *ast.ForClause:
			if x.Key == nil {
				f.kind, f.vars, f.src = fFor, x.Value.Name, c.value(x.Source)
			} else {
				f.kind, f.vars, f.src = fFor, x.Key.Name+", "+x.Value.Name, c.value(x.Source)
			}
		}
	}
	return f, true
}

func (c *converter) object(s *ast.StructLit, top bool) (gObj, bool) {
	var fields []gField
	for _, e := range s.Elts {
		switch x := e.(type) {
		case *ast.CommentGroup:
		case *ast.Field:
			if len(x.Attrs) > 0 {
				return gObj{}, false
			}
			name, ok := plainLabel(x.Label)
			if !ok {
				return gObj{}, false
			}
			switch x.Constraint {
			case token.OPTION:
				name += "?"
			case token.NOT:
				name += "!"
			}
			doc, note := docOf(x)
			f := gField{kind: fPlain, key: name, doc: doc, note: note}
			if ps, ok := x.Value.(*ast.StructLit); ok && top && name == "params" {
				if p, ok := c.params(ps); ok {
					f.val = p
					fields = append(fields, f)
					continue
				}
			}
			f.val = c.value(x.Value)
			fields = append(fields, f)
		case *ast.LetClause:
			_, note := docOf(x)
			fields = append(fields, gField{kind: fLet, key: x.Ident.Name, note: note, val: c.value(x.Expr)})
		case *ast.Comprehension:
			s, ok := x.Value.(*ast.StructLit)
			if !ok {
				return gObj{}, false
			}
			f, ok := c.clause(x.Clauses)
			if !ok {
				return gObj{}, false
			}
			o, ok := c.object(s, false)
			if !ok {
				return gObj{}, false
			}
			f.val = o
			fields = append(fields, f)
		default:
			return gObj{}, false
		}
	}
	return gObj{merge(fields)}, true
}

func plainLabel(l ast.Label) (string, bool) {
	switch x := l.(type) {
	case *ast.Ident:
		return x.Name, true
	case *ast.BasicLit:
		if x.Kind != token.STRING {
			return "", false
		}
		s, err := literal.Unquote(x.Value)
		return s, err == nil
	}
	return "", false
}

// docOf is a doc comment's lines: the markers, such as +patchKey=name, which
// the engine reads, and the rest.
func docOf(n ast.Node) (markers, rest []string) {
	for _, cg := range ast.Comments(n) {
		if !cg.Doc {
			continue
		}
		for _, cm := range cg.List {
			t := strings.TrimPrefix(strings.TrimPrefix(cm.Text, "//"), " ")
			if strings.HasPrefix(strings.TrimSpace(t), "+") {
				markers = append(markers, strings.TrimSpace(t))
			} else {
				rest = append(rest, t)
			}
		}
	}
	return markers, rest
}

// merge joins fields of one name, or one clause, as CUE unifies them: two
// objects into one, anything else as the values unified.
func merge(fields []gField) []gField {
	var out []gField
	at := map[string]int{}
	for _, f := range fields {
		k := fmt.Sprint(f.kind) + ":" + f.key
		i, ok := at[k]
		if !ok || f.kind == fLet {
			at[k] = len(out)
			out = append(out, f)
			continue
		}
		prev := &out[i]
		prev.doc = append(prev.doc, f.doc...)
		prev.note = append(prev.note, f.note...)
		a, aok := prev.val.(gObj)
		b, bok := f.val.(gObj)
		if aok && bok {
			prev.val = gObj{merge(append(append([]gField{}, a.fields...), b.fields...))}
		} else {
			prev.val = gAll{[]gNode{prev.val, f.val}}
		}
	}
	return out
}

var paramKeys = map[string]bool{"type": true, "default": true, "required": true, "optional": true, "description": true,
	"short": true, "hidden": true, "immutable": true, "final": true, "removed": true}

func (c *converter) params(s *ast.StructLit) (gParams, bool) {
	var names []string
	values := map[string][]ast.Expr{}
	for _, e := range s.Elts {
		switch x := e.(type) {
		case *ast.CommentGroup:
			continue
		case *ast.Field:
			name, ok := plainLabel(x.Label)
			if !ok || x.Constraint != token.ILLEGAL {
				return gParams{}, false
			}
			if _, seen := values[name]; !seen {
				names = append(names, name)
			}
			values[name] = append(values[name], x.Value)
		default:
			return gParams{}, false
		}
	}
	var out gParams
	for _, name := range names {
		vs := values[name]
		if len(vs) == 1 {
			out.params = append(out.params, c.param(name, vs[0]))
			continue
		}
		// Declared twice, as CUE unifies them.
		texts := make([]string, len(vs))
		for i, v := range vs {
			t, err := nodeText(v)
			if err != nil {
				return gParams{}, false
			}
			texts[i] = strings.TrimSpace(t)
		}
		out.params = append(out.params, gParam{name: name, raw: strings.Join(texts, " & ")})
	}
	return out, true
}

func (c *converter) param(name string, v ast.Expr) gParam {
	p := gParam{name: name}
	rawParam := func() gParam {
		t, err := nodeText(v)
		if err != nil {
			panic(err)
		}
		return gParam{name: name, raw: strings.TrimSpace(t)}
	}
	s, ok := v.(*ast.StructLit)
	if !ok {
		return rawParam()
	}
	required := false
	hasDefault := false
	for _, e := range s.Elts {
		f, ok := e.(*ast.Field)
		if !ok {
			if _, isComment := e.(*ast.CommentGroup); isComment {
				continue
			}
			return rawParam()
		}
		key, ok := plainLabel(f.Label)
		if !ok || !paramKeys[key] || f.Constraint != token.ILLEGAL {
			return rawParam()
		}
		str := func() (string, bool) {
			b, ok := f.Value.(*ast.BasicLit)
			if !ok || b.Kind != token.STRING {
				return "", false
			}
			s, err := literal.Unquote(b.Value)
			return s, err == nil
		}
		flag := func() (bool, bool) {
			switch x := f.Value.(type) {
			case *ast.BasicLit:
				return x.Kind == token.TRUE, x.Kind == token.TRUE || x.Kind == token.FALSE
			case *ast.Ident:
				return x.Name == "true", x.Name == "true" || x.Name == "false"
			}
			return false, false
		}
		switch key {
		case "type":
			t, err := nodeText(f.Value)
			if err != nil {
				return rawParam()
			}
			p.typ = strings.TrimSpace(t)
		case "default":
			p.def, hasDefault = c.value(f.Value), true
			t, err := nodeText(f.Value)
			if err != nil {
				return rawParam()
			}
			p.defSrc = strings.TrimSpace(t)
		case "description", "short", "removed":
			sv, ok := str()
			if !ok {
				return rawParam()
			}
			switch key {
			case "description":
				p.desc = sv
			case "short":
				p.short = sv
			default:
				p.removed = sv
			}
		default:
			b, ok := flag()
			if !ok {
				return rawParam()
			}
			switch key {
			case "required":
				required = b
			case "optional":
				p.optional = b
			case "hidden":
				p.hidden = b
			case "immutable":
				p.immutable = b
			case "final":
				p.final = b
			}
		}
	}
	if p.typ == "" {
		return rawParam()
	}
	// A parameter neither required nor defaulted is absent until set: the
	// SDKs call that optional, and require the rest unless defaulted.
	if !required && !hasDefault {
		p.optional = true
	}
	return p
}

var enumType = regexp.MustCompile(`^"[^"\\]*"(\s*\|\s*"[^"\\]*")+$`)

// builder is the SDK builder of a parameter of CUE type t: string, int,
// bool, number, an enum of strings, a list of those, or CUE as is.
func builder(t string) (kind string, args []string) {
	switch t {
	case "string", "int", "bool", "number":
		return t, nil
	case "[...string]", "[...int]", "[...bool]", "[...number]":
		return "list", []string{strings.TrimSuffix(strings.TrimPrefix(t, "[..."), "]")}
	}
	if enumType.MatchString(t) {
		for _, v := range strings.Split(t, "|") {
			s, _ := literal.Unquote(strings.TrimSpace(v))
			args = append(args, s)
		}
		return "enum", args
	}
	return "cue", []string{t}
}
