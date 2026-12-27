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
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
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
		kind  fieldKind
		key   string   // a field's name, a let's name, or an if's CUE
		cond  gNode    // fIf; fKey's name
		doc   []string // markers, which the document carries
		note  []string // the rest of the doc comment, as the code's comment
		attrs []gAttr  // the field's attributes, in order
		val   gNode
	}
	// gLoop is a comprehension: its clauses and the element, or fields,
	// each round gives. Its variables are its callbacks' parameters.
	gLoop struct {
		obj     bool
		clauses []gClause
		body    gNode
	}
	// gClause is a clause of a gLoop: a for over src binding vars (the
	// element, or the key and the element), an if on src, or a let binding
	// vars[0] to src.
	gClause struct {
		kind string // for, if, let
		vars []string
		src  gNode
	}
	// gRef reads params.<name>.value, context, or the let or for variable
	// name, then path.
	gRef struct {
		root string
		name string
		path []string
	}
	gOp struct {
		op   string // isSet, eq, ne, not, and, or
		args []gNode
	}
	// gType is a CUE type builder reads as the SDK's own, and the default
	// it takes when none is given.
	gType struct {
		typ string
		def gNode // nil when there is none
	}
	// gSchema is one of the definition package's schemas, such as #Component.
	gSchema struct{ name string }
	// gFmt is a string with values interpolated: parts has one more element
	// than args.
	gFmt struct {
		parts []string
		args  []gNode
	}
	// gStd is a function of CUE's standard library: strings.Join.
	gStd struct {
		pkg, fn string
		args    []gNode
	}
	// gTypeOp is a type built from others: any, object (an open struct),
	// list, map, oneOf and closed take args; matches, notMatches, min, max,
	// above and below constrain args[0] by lit. def is the default, if any.
	gTypeOp struct {
		op   string
		args []gNode
		lit  gNode
		def  gNode
	}
	// gMapOf is a map whose value reads its own name, alias, with the names
	// of type keys (nil for any string).
	gMapOf struct {
		alias       string
		keys, value gNode
	}
	gParams struct{ params []gParam }
	gParam  struct {
		// node is the parameter declared whole, and typNode its type, where
		// they are the SDK's own and builder has no name for them.
		node, typNode                        gNode
		name, raw, typ, desc, short, removed string
		defSrc                               string
		def                                  gNode
		optional, hidden, immutable, final   bool
		ui                                   []string
	}
)

type fieldKind int

const (
	fPlain fieldKind = iota
	fIf
	fLet
	fKey   // a field named by a value, cond
	fEmbed // a value embedded in the object
)

// sdkDef is a definition as the SDKs build it.
type sdkDef struct {
	// cue is what the SDK code would write as CUE, which none may.
	cue        []string
	kind, name string
	// set is the package set the definition renders with.
	set     string
	imports []string
	// local are the imports of the crate's own packages, which code reads
	// from the program's own SDK of them.
	local   map[string]bool
	helpers gNode // nil when there is none
	spec    gNode
}

// readSDKDef reads one definition's source, as Split or LoadDir writes it.
func readSDKDef(src string, bindings Bindings, exact bool) (*sdkDef, error) {
	f, err := parser.ParseFile("-", src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	unalias(f)
	alias := definitionImport(f)
	if alias == "" {
		return nil, fmt.Errorf("not written against %s", importPath)
	}
	var shared, rest []ast.Decl
	var def *ast.Field
	d := &sdkDef{local: map[string]bool{}}
	for path := range bindings[localSet] {
		d.local[path] = true
	}
	aliases := map[string]string{}
	for _, decl := range f.Decls {
		switch x := decl.(type) {
		case *ast.Package, *ast.CommentGroup, *ast.Attribute:
		case *ast.ImportDecl:
			for _, s := range x.Specs {
				if p, err := literal.Unquote(s.Path.Value); err == nil && p != importPath {
					// The document imports the standard packages it reads.
					if !isStdlib(p) {
						d.imports = append(d.imports, p)
					}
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
	if d.name == "" {
		return nil, fmt.Errorf("the definition has no name")
	}
	role, ok := kindOf(def.Value, alias, topDefinitions(shared), nil)
	if !ok {
		return nil, fmt.Errorf("%s: no role", d.name)
	}
	if d.kind, _, err = roleMarkers(role); err != nil {
		return nil, err
	}
	d.set = roleSet(d.kind)
	if d.kind == "component" && declaresComposition(def.Value) {
		d.set = "composition"
	}
	c := &converter{scope: map[string]int{}, loops: map[string][]string{}, locals: localNames(f), alias: alias, imports: aliases, bind: bindings[d.set], exact: exact}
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
	scope map[string]int // the let and for variables in scope
	// loops are the names comprehension variables are written as, by their
	// CUE names, innermost last; locals are the names the code may give
	// anything else the definition reads, which a loop's name must not take.
	loops  map[string][]string
	locals map[string]bool
	// describing is whether a field's comment is published, as a parameter's is.
	describing bool
	alias      string
	imports    map[string]string              // import path by the name the file uses
	bind       map[string]map[string]*genType // what each package function takes
	// exact writes what publishes the document as it is, where idiom would
	// publish one meaning the same.
	exact bool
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
	case gRef, gRaw, gOp, gStd:
		return true
	}
	return false
}

func (c *converter) value(e ast.Expr) gNode {
	switch x := e.(type) {
	case *ast.BasicLit:
		switch x.Kind {
		case token.STRING:
			if s, err := literal.Unquote(x.Value); err == nil && !strings.HasPrefix(strings.TrimLeft(x.Value, "#"), "'") {
				return gLit{s}
			} else if err == nil && quoteBytes(s) == x.Value {
				return gOp{"bytes", []gNode{gLit{s}}}
			}
		case token.INT, token.FLOAT:
			if n, ok := number(x.Value); ok {
				return gLit{n}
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
		case "string", "int", "bool", "number":
			return gType{typ: x.Name}
		case "_":
			return gTypeOp{op: "any"}
		}
		if slices.Contains(sizedTypes, x.Name) && c.scope[x.Name] == 0 {
			return gType{typ: x.Name}
		}
	case *ast.BottomLit:
		return gOp{"bottom", nil}
	case *ast.SliceExpr:
		switch {
		case x.Low != nil && x.High != nil:
			return gOp{"slice", []gNode{c.operand(x.X), c.operand(x.Low), c.operand(x.High)}}
		case x.Low != nil:
			return gOp{"sliceFrom", []gNode{c.operand(x.X), c.operand(x.Low)}}
		case x.High != nil:
			return gOp{"sliceTo", []gNode{c.operand(x.X), c.operand(x.High)}}
		}
	case *ast.SelectorExpr:
		if isIdentNamed(x.X, c.alias) && schemaNames[labelName(x.Sel)] {
			return gSchema{strings.TrimPrefix(labelName(x.Sel), "#")}
		}
		if a, ok := c.action(x); ok {
			return a
		}
		if f, ok := c.field(x); ok {
			return f
		}
	case *ast.CallExpr:
		if chain, ok := c.listed(x); ok {
			return c.value(chain)
		}
		if isIdentNamed(x.Fun, "close") && len(x.Args) == 1 {
			if v := c.value(x.Args[0]); !isRaw(v) {
				return gTypeOp{op: "closed", args: []gNode{v}}
			}
		}
		if isIdentNamed(x.Fun, "len") && len(x.Args) == 1 && c.scope["len"] == 0 {
			return gOp{"len", []gNode{c.operand(x.Args[0])}}
		}
		for name, op := range intCalls {
			if isIdentNamed(x.Fun, name) && len(x.Args) == 2 && c.scope[name] == 0 {
				return gOp{op, []gNode{c.operand(x.Args[0]), c.operand(x.Args[1])}}
			}
		}
		if isIdentNamed(x.Fun, "error") && len(x.Args) == 1 && c.scope["error"] == 0 {
			return gOp{"fail", []gNode{c.operand(x.Args[0])}}
		}
		if s, ok := c.std(x); ok {
			return s
		}
	case *ast.Interpolation:
		if f, ok := c.interpolation(x); ok {
			return f
		}
	case *ast.IndexExpr:
		if v, d, ok := orElse(x); ok {
			if a := c.value(v); !isRaw(a) {
				return gOp{"orElse", []gNode{a, c.value(d)}}
			}
		}
		if l, isList := x.X.(*ast.ListLit); !isList {
			return gOp{"at", []gNode{c.operand(x.X), c.operand(x.Index)}}
		} else if b, ok := x.Index.(*ast.BasicLit); ok && b.Value == "0" {
			// [if a {x}, y][0]: the first element present.
			if items, ok := c.list(l); ok {
				return gOp{"firstOf", items.items}
			}
		}
	case *ast.StructLit:
		if t, ok := c.structType(x); ok {
			return t
		}
		if rest, ok := openStruct(x); ok {
			if o, ok := c.object(rest, false); ok {
				return gTypeOp{op: "open", args: []gNode{o}}
			}
			break
		}
		if o, ok := c.object(x, false); ok {
			return kubeObject(o)
		}
	case *ast.ListLit:
		if t, ok := typeText(x); ok {
			return gType{typ: t}
		}
		if len(x.Elts) == 1 {
			if e, ok := x.Elts[0].(*ast.Ellipsis); ok {
				elem := gNode(gTypeOp{op: "any"})
				if e.Type != nil {
					elem = c.value(e.Type)
				}
				if !isRaw(elem) {
					return gTypeOp{op: "list", args: []gNode{elem}}
				}
			}
		}
		if l, ok := c.list(x); ok {
			// A loop is a list, so a list of only a loop is the loop; one
			// starting with an if is a conditional element, so stays one.
			if len(l.items) == 1 {
				if lp, isLoop := l.items[0].(gLoop); isLoop && !lp.obj && lp.clauses[0].kind == "for" {
					return lp
				}
			}
			return l
		}
	case *ast.ParenExpr:
		if v := c.value(x.X); !isRaw(v) {
			return v
		}
	case *ast.UnaryExpr:
		if x.Op == token.NOT {
			return gOp{"not", []gNode{c.operand(x.X)}}
		}
		// A bound alone, as =~"re" or >0: any value within it, which is the
		// bound exactly (_ & >0 is >0).
		if op, ok := constraintOps[x.Op]; ok {
			// The SDKs bound only numbers by order.
			if lit, ok := c.value(x.X).(gLit); ok && (!orderOps[op] || isNumber(lit)) {
				return gTypeOp{op: op, args: []gNode{gTypeOp{op: "any"}}, lit: lit}
			}
		}
		if x.Op == token.SUB {
			if b, isLit := x.X.(*ast.BasicLit); isLit && (b.Kind == token.INT || b.Kind == token.FLOAT) {
				if n, ok := number("-" + b.Value); ok {
					return gLit{n}
				}
			}
			if _, isLit := x.X.(*ast.BasicLit); !isLit {
				return gOp{"neg", []gNode{c.operand(x.X)}}
			}
		}
	case *ast.BinaryExpr:
		_, bottomY := x.Y.(*ast.BottomLit)
		switch {
		case x.Op == token.OR:
			if t, ok := c.disjunction(x); ok {
				return t
			}
		case x.Op == token.AND:
			if call, ok := c.call(x); ok {
				return call
			}
			if t, ok := c.constrained(x); ok {
				return t
			}
			var items []gNode
			native := false
			for _, p := range conjuncts(x) {
				v := c.value(p)
				native = native || !isRaw(v)
				// One conjunction, however grouped: a document spells
				// a & (b & c) as a & b & c.
				if all, ok := v.(gAll); ok {
					items = append(items, all.items...)
					continue
				}
				items = append(items, v)
			}
			if native {
				return gAll{items}
			}
		case (x.Op == token.NEQ || x.Op == token.EQL) && bottomY:
			s, ok := c.satisfies(x.X)
			if !ok {
				s, ok = c.unifies(x.X)
			}
			if ok {
				if x.Op == token.EQL {
					return gOp{"not", []gNode{s}}
				}
				return s
			}
			if v := c.operand(x.X); boolish(v) {
				if x.Op == token.EQL {
					return gOp{"isUnset", []gNode{v}}
				}
				return gOp{"isSet", []gNode{v}}
			}
		case x.Op == token.EQL || x.Op == token.NEQ:
			op := "eq"
			if x.Op == token.NEQ {
				op = "ne"
			}
			return gOp{op, []gNode{c.operand(x.X), c.operand(x.Y)}}
		case binaryOps[x.Op] != "":
			return gOp{binaryOps[x.Op], []gNode{c.operand(x.X), c.operand(x.Y)}}
		case x.Op == token.LAND || x.Op == token.LOR:
			op := "and"
			if x.Op == token.LOR {
				op = "or"
			}
			return gOp{op, []gNode{c.operand(x.X), c.operand(x.Y)}}
		}
	}
	if r, ok := c.refOf(e); ok {
		return r
	}
	return c.raw(e)
}

// binaryOps are the SDK's functions for CUE's arithmetic, comparison and
// matching operators.
var binaryOps = map[token.Token]string{token.ADD: "add", token.SUB: "sub", token.MUL: "mul", token.QUO: "div",
	token.IDIV: "intDiv", token.IMOD: "intMod", token.IQUO: "intQuo", token.IREM: "intRem",
	token.GTR: "gt", token.GEQ: "ge", token.LSS: "lt", token.LEQ: "le", token.MAT: "matches", token.NMAT: "notMatches"}

// std is x as a call of a standard library function the SDKs have.
func (c *converter) std(x *ast.CallExpr) (gNode, bool) {
	sel, ok := x.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok || c.scope[id.Name] > 0 {
		return nil, false
	}
	path := c.imports[id.Name]
	pkg, fn := stdlibFunc(path, labelName(sel.Sel))
	if pkg == nil || fn.arity != len(x.Args) {
		return nil, false
	}
	args := make([]gNode, len(x.Args))
	for i, a := range x.Args {
		args[i] = c.operand(a)
	}
	return gStd{pkg: pkg.name, fn: fn.name, args: args}, true
}

// interpolation is a single-line string interpolation, its text the parts
// between the values. A part may not hold any SDK's placeholder.
func (c *converter) interpolation(x *ast.Interpolation) (gNode, bool) {
	// The literal with a placeholder where each value sits, unquoted whole,
	// so a multi-line string's indentation comes off as CUE takes it.
	const hole = "\uE000"
	var b strings.Builder
	var f gFmt
	// A raw string (#"..."#) opens each value with as many #s as it is quoted with.
	open := `\(`
	if l, ok := x.Elts[0].(*ast.BasicLit); ok {
		open = `\` + l.Value[:len(l.Value)-len(strings.TrimLeft(l.Value, "#"))] + `(`
	}
	for i, e := range x.Elts {
		if i%2 == 1 {
			f.args = append(f.args, c.operand(e))
			continue
		}
		l, ok := e.(*ast.BasicLit)
		if !ok || strings.Contains(l.Value, hole) {
			return nil, false
		}
		t := l.Value
		if i > 0 {
			t = strings.TrimPrefix(t, ")")
			b.WriteString(hole)
		}
		if i < len(x.Elts)-1 {
			t = strings.TrimSuffix(t, open)
		}
		b.WriteString(t)
	}
	s, err := literal.Unquote(b.String())
	if err != nil {
		return nil, false
	}
	f.parts = strings.Split(s, hole)
	return f, len(f.parts) == len(f.args)+1
}

// schemaNames are the definition package's schemas the SDKs name.
var schemaNames = map[string]bool{"#Component": true, "#Trait": true, "#Policy": true, "#WorkflowStep": true,
	"#Source": true, "#Parameter": true, "#Params": true, "#Status": true}

// number is a CUE number literal (1Ki, 0x1f, 1_000, 1.5M) as the JSON
// number CUE evaluates it to.
func number(lit string) (json.Number, bool) {
	if strings.ContainsAny(lit, "eE") && !strings.HasPrefix(lit, "0x") {
		// An exponent is spelt as a document writes the number: 1e3 is
		// 1000.
		if f, err := strconv.ParseFloat(lit, 64); err == nil {
			if a := math.Abs(f); a == 0 || (a >= 1e-6 && a < 1e21) {
				return json.Number(strconv.FormatFloat(f, 'f', -1, 64)), true
			}
			return json.Number(strconv.FormatFloat(f, 'e', -1, 64)), true
		}
	}
	if json.Valid([]byte(lit)) {
		return json.Number(lit), true
	}
	var n literal.NumInfo
	if literal.ParseNum(lit, &n) != nil {
		return "", false
	}
	bs, err := cuecontext.New().CompileString(lit).MarshalJSON()
	if err != nil || !json.Valid(bs) {
		return "", false
	}
	return json.Number(bs), true
}

// listed is and([a, b]) as a & b, and or([a, b]) as a | b, where the
// argument is a list literal and the builtin is not shadowed.
func (c *converter) listed(x *ast.CallExpr) (ast.Expr, bool) {
	op := map[string]token.Token{"and": token.AND, "or": token.OR}
	id, ok := x.Fun.(*ast.Ident)
	if !ok || op[id.Name] == 0 || c.scope[id.Name] != 0 || len(x.Args) != 1 {
		return nil, false
	}
	l, ok := x.Args[0].(*ast.ListLit)
	if !ok || len(l.Elts) == 0 {
		return nil, false
	}
	var chain ast.Expr
	for _, e := range l.Elts {
		if _, isEllipsis := e.(*ast.Ellipsis); isEllipsis {
			return nil, false
		}
		if _, isFor := e.(*ast.Comprehension); isFor {
			return nil, false
		}
		if chain == nil {
			chain = e
		} else {
			chain = &ast.BinaryExpr{X: chain, Op: op[id.Name], Y: e}
		}
	}
	return &ast.ParenExpr{X: chain}, true
}

// sizedTypes are CUE's predeclared numbers of a size or kind, each an SDK
// type of its own beside int and number.
var sizedTypes = []string{"int8", "int16", "int32", "int64", "int128", "uint", "uint8", "uint16", "uint32",
	"uint64", "uint128", "float", "float32", "float64", "rune"}

// intCalls are CUE's integer builtins called as functions, div(a, b), by
// the op their infix form is.
var intCalls = map[string]string{"div": "intDiv", "mod": "intMod", "quo": "intQuo", "rem": "intRem"}

// constraintOps are the methods constraining a type, by CUE's unary operator.
var constraintOps = map[token.Token]string{token.MAT: "matches", token.NMAT: "notMatches", token.GEQ: "min",
	token.LEQ: "max", token.GTR: "above", token.LSS: "below", token.NEQ: "notEqual"}

// satisfies is (v & T), tested against bottom: whether v is a T, where T
// is a type the SDKs name.
func (c *converter) satisfies(e ast.Expr) (gNode, bool) {
	p, ok := e.(*ast.ParenExpr)
	if !ok {
		return nil, false
	}
	b, ok := p.X.(*ast.BinaryExpr)
	if !ok || b.Op != token.AND {
		return nil, false
	}
	cs := conjuncts(b)
	typ := cs[1]
	for _, more := range cs[2:] {
		typ = &ast.BinaryExpr{Op: token.AND, X: typ, Y: more}
	}
	t := c.value(typ)
	switch t.(type) {
	case gType, gTypeOp:
	default:
		return nil, false
	}
	return gOp{"satisfies", []gNode{c.operand(cs[0]), t}}, true
}

// unifies is (a & b), two values tested for agreeing: what satisfies is
// when b is not a type.
func (c *converter) unifies(e ast.Expr) (gNode, bool) {
	p, ok := e.(*ast.ParenExpr)
	if !ok {
		return nil, false
	}
	b, ok := p.X.(*ast.BinaryExpr)
	if !ok || b.Op != token.AND {
		return nil, false
	}
	if cs := conjuncts(b); len(cs) == 2 {
		x, y := c.operand(cs[0]), c.operand(cs[1])
		if !isRaw(x) && !isRaw(y) {
			return gOp{"unifies", []gNode{x, y}}, true
		}
	}
	return nil, false
}

// attrsOf are a field's attributes, each its entry's helper or as written.
func attrsOf(f *ast.Field) []gAttr {
	var out []gAttr
	for _, a := range f.Attrs {
		key, body := a.Split()
		out = append(out, attrOf(key, body))
	}
	return out
}

// orderOps are the bounds that order values, which the SDKs take numbers
// for.
var orderOps = map[string]bool{"min": true, "max": true, "above": true, "below": true}

func isNumber(l gLit) bool { _, ok := l.v.(json.Number); return ok }

// constrained is T & =~"re", T & >=1 & <=9 and the like: a type the SDK
// names, constrained by literals.
func (c *converter) constrained(x *ast.BinaryExpr) (gNode, bool) {
	// The type is the one conjunct that is not a bound, wherever it is:
	// >=1 & int is int & >=1.
	var t gNode
	var bounds []*ast.UnaryExpr
	for _, e := range conjuncts(x) {
		if u, ok := e.(*ast.UnaryExpr); ok && constraintOps[u.Op] != "" {
			bounds = append(bounds, u)
			continue
		}
		if t != nil {
			return nil, false
		}
		t = c.value(e)
	}
	switch t.(type) {
	case gType, gTypeOp:
	default:
		return nil, false
	}
	for _, u := range bounds {
		op, ok := constraintOps[u.Op]
		lit, isLit := c.value(u.X).(gLit)
		if !ok || !isLit {
			return nil, false
		}
		t = gTypeOp{op: op, args: []gNode{t}, lit: lit}
	}
	return t, true
}

// structType is {...}, any struct, or {[string]: T}, a struct of T by name.
func (c *converter) structType(s *ast.StructLit) (gNode, bool) {
	var elts []ast.Decl
	for _, e := range s.Elts {
		if _, ok := e.(*ast.CommentGroup); !ok {
			elts = append(elts, e)
		}
	}
	if len(elts) != 1 {
		return nil, false
	}
	switch x := elts[0].(type) {
	case *ast.Ellipsis:
		if x.Type == nil {
			return gTypeOp{op: "object"}, true
		}
	case *ast.Field:
		l, ok := x.Label.(*ast.ListLit)
		if !ok || len(l.Elts) != 1 || x.Constraint != token.ILLEGAL {
			return nil, false
		}
		// [string]: T, [K]: T or [name=K]: T, where T may read name.
		key, alias := l.Elts[0], ""
		if a, ok := key.(*ast.Alias); ok {
			key, alias = a.Expr, a.Ident.Name
		}
		var keys gNode
		if !isIdentNamed(key, "string") {
			if keys = c.value(key); isRaw(keys) {
				return nil, false
			}
		}
		if alias != "" {
			unbind := c.enter([]string{alias})
			named := c.nameLoop(alias, "name")
			v := c.value(x.Value)
			c.loops[alias] = c.loops[alias][:len(c.loops[alias])-1]
			unbind()
			if isRaw(v) {
				return nil, false
			}
			return gMapOf{alias: named, keys: keys, value: v}, true
		}
		if v := c.value(x.Value); !isRaw(v) {
			m := gTypeOp{op: "map", args: []gNode{v}}
			if keys != nil {
				return gTypeOp{op: "keys", args: []gNode{m}, lit: keys}, true
			}
			return m, true
		}
	}
	return nil, false
}

// typeText is the type a list of one element type is, as builder reads it.
func typeText(l *ast.ListLit) (string, bool) {
	if len(l.Elts) != 1 {
		return "", false
	}
	e, ok := l.Elts[0].(*ast.Ellipsis)
	if !ok {
		return "", false
	}
	id, ok := e.Type.(*ast.Ident)
	if !ok {
		return "", false
	}
	switch id.Name {
	case "string", "int", "bool", "number":
		return "[..." + id.Name + "]", true
	}
	return "", false
}

// disjunction is a type of the SDK's own with its default, *d | T, or an
// enum of strings.
func (c *converter) disjunction(x *ast.BinaryExpr) (gNode, bool) {
	var ds []ast.Expr
	var flat func(e ast.Expr)
	flat = func(e ast.Expr) {
		if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.OR {
			flat(b.X)
			flat(b.Y)
			return
		}
		ds = append(ds, e)
	}
	flat(x)
	if len(ds) == 2 {
		for i := range ds {
			if u, ok := ds[i].(*ast.UnaryExpr); ok && u.Op == token.MUL {
				if t, ok := c.value(ds[1-i]).(gType); ok && t.def == nil {
					if d := c.value(u.X); !isRaw(d) && !isType(d) {
						return gType{typ: t.typ, def: d}, true
					}
				}
			}
		}
	}
	texts := make([]string, len(ds))
	enum := true
	for i, d := range ds {
		b, ok := d.(*ast.BasicLit)
		if !ok || b.Kind != token.STRING {
			enum = false
			break
		}
		texts[i] = b.Value
	}
	if t := strings.Join(texts, " | "); enum {
		if k, _ := builder(t); k == "enum" {
			return gType{typ: t}, true
		}
	}
	// Any other: one of the alternatives, and the default if it has one.
	var def gNode
	var alts []gNode
	for _, d := range ds {
		if u, ok := d.(*ast.UnaryExpr); ok && u.Op == token.MUL {
			if def != nil {
				return nil, false
			}
			d = u.X
			def = c.value(d)
			if isRaw(def) {
				return nil, false
			}
			continue
		}
		v := c.value(d)
		if isRaw(v) {
			return nil, false
		}
		alts = append(alts, v)
	}
	return gTypeOp{op: "oneOf", args: alts, def: def}, true
}

func isType(n gNode) bool {
	switch n.(type) {
	case gType, gTypeOp:
		return true
	}
	return false
}

// orElse reads [if v != _|_ {v}, d][0]: v when it is set, otherwise d.
func orElse(x *ast.IndexExpr) (v, d ast.Expr, ok bool) {
	i, isLit := x.Index.(*ast.BasicLit)
	l, isList := x.X.(*ast.ListLit)
	if !isLit || i.Value != "0" || !isList || len(l.Elts) != 2 {
		return nil, nil, false
	}
	cm, isComp := l.Elts[0].(*ast.Comprehension)
	if !isComp || len(cm.Clauses) != 1 {
		return nil, nil, false
	}
	ifc, isIf := cm.Clauses[0].(*ast.IfClause)
	s, isStruct := cm.Value.(*ast.StructLit)
	if !isIf || !isStruct || len(s.Elts) != 1 {
		return nil, nil, false
	}
	cond, isBin := ifc.Condition.(*ast.BinaryExpr)
	emb, isEmb := s.Elts[0].(*ast.EmbedDecl)
	if !isBin || cond.Op != token.NEQ || !isEmb {
		return nil, nil, false
	}
	if _, bottom := cond.Y.(*ast.BottomLit); !bottom {
		return nil, nil, false
	}
	a, errA := nodeText(cond.X)
	b, errB := nodeText(emb.Expr)
	if errA != nil || errB != nil || a != b {
		return nil, nil, false
	}
	return emb.Expr, l.Elts[1], true
}

func isRaw(n gNode) bool { _, ok := n.(gRaw); return ok }

// opNames are the methods a TypeScript reference answers itself, so a field
// of one of these names is not read through one.
var opNames = map[string]bool{"default": true, "eq": true, "ne": true, "isSet": true, "isUnset": true, "map": true, "gt": true,
	"ge": true, "lt": true, "le": true, "and": true, "or": true, "not": true, "toJSON": true, "$cue": true}

// field reads a field of a value that is not itself a reference, such as an
// element: lbs[0].ip, or (#A & {...}).out.
func (c *converter) field(e ast.Expr) (gNode, bool) {
	if _, ok := c.refOf(e); ok {
		return nil, false
	}
	var path []gNode
	for {
		switch x := e.(type) {
		case *ast.SelectorExpr:
			path = append([]gNode{gLit{labelName(x.Sel)}}, path...)
			e = x.X
			continue
		case *ast.IndexExpr:
			if b, ok := x.Index.(*ast.BasicLit); ok && b.Kind == token.STRING {
				if s, err := literal.Unquote(b.Value); err == nil {
					path = append([]gNode{gLit{s}}, path...)
					e = x.X
					continue
				}
			}
		}
		break
	}
	if len(path) == 0 {
		return nil, false
	}
	v := c.value(e)
	if isRaw(v) {
		return nil, false
	}
	return gOp{"field", append([]gNode{v}, path...)}, true
}

// refOf reads params.<name>.value..., context... or a variable in scope.
func (c *converter) refOf(e ast.Expr) (gRef, bool) {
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
			case c.scope[x.Name] > 0 || c.isName(x.Name):
				return gRef{root: "local", name: c.loopName(x.Name), path: path}, true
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
			if x.Type != nil {
				return gList{}, false
			}
			out.items = append(out.items, gTypeOp{op: "rest"})
		case *ast.Comprehension:
			s, ok := x.Value.(*ast.StructLit)
			if !ok {
				return gList{}, false
			}
			unbind := c.enter(clauseVars(x.Clauses))
			cls, unname := c.clauses(x.Clauses)
			var body gNode
			// An element that is a value, not an object: {v.name}.
			if e, isEmbed := embedOnly(s); isEmbed {
				body = c.value(e)
			} else if o, ok := c.object(s, false); ok {
				body = o
			}
			unname()
			unbind()
			if body == nil {
				return gList{}, false
			}
			out.items = append(out.items, gLoop{clauses: cls, body: body})
		default:
			v := c.value(x)
			// A loop in a list is spliced into it, so a nested list keeps its brackets.
			if lp, isLoop := v.(gLoop); isLoop && !lp.obj {
				v = gList{items: []gNode{lp}}
			}
			out.items = append(out.items, v)
		}
	}
	return out, true
}

// comprehensionsInline are elts with each embedded struct that holds only
// comprehensions replaced by them, which is the same value: a document
// embedding a loop reads back as one.
func comprehensionsInline(elts []ast.Decl) []ast.Decl {
	var out []ast.Decl
	for _, e := range elts {
		if emb, ok := e.(*ast.EmbedDecl); ok {
			if s, ok := emb.Expr.(*ast.StructLit); ok && len(s.Elts) > 0 {
				only := true
				for _, x := range s.Elts {
					if _, ok := x.(*ast.Comprehension); !ok {
						only = false
					}
				}
				if only {
					out = append(out, comprehensionsInline(s.Elts)...)
					continue
				}
			}
		}
		out = append(out, e)
	}
	return out
}

// embedOnly is the expression s embeds, when that is all s holds.
func embedOnly(s *ast.StructLit) (ast.Expr, bool) {
	var e ast.Expr
	for _, el := range s.Elts {
		switch x := el.(type) {
		case *ast.CommentGroup:
		case *ast.EmbedDecl:
			if e != nil {
				return nil, false
			}
			e = x.Expr
		default:
			return nil, false
		}
	}
	return e, e != nil
}

// clauses are a comprehension's clauses, in order, and the func that takes
// their loop variables' names out of scope once the body is read.
func (c *converter) clauses(clauses []ast.Clause) ([]gClause, func()) {
	out := make([]gClause, len(clauses))
	var named []string
	for i, cl := range clauses {
		switch x := cl.(type) {
		case *ast.IfClause:
			out[i] = gClause{kind: "if", src: c.value(x.Condition)}
		case *ast.ForClause:
			src := c.value(x.Source)
			value := c.nameLoop(x.Value.Name, loopNoun(src))
			vars := []string{value}
			if x.Key != nil {
				vars = []string{c.nameLoop(x.Key.Name, "key"), value}
				named = append(named, x.Key.Name)
			}
			named = append(named, x.Value.Name)
			out[i] = gClause{kind: "for", vars: vars, src: src}
		case *ast.LetClause:
			// A let in a comprehension is its callback's parameter, which
			// the document numbers as it does a loop's.
			src := c.value(x.Expr)
			noun := "value"
			if r, ok := src.(gRef); ok && r.name != "" {
				noun = lowerCamel(r.name)
			}
			out[i] = gClause{kind: "let", vars: []string{c.nameLoop(x.Ident.Name, noun)}, src: src}
			named = append(named, x.Ident.Name)
		}
	}
	return out, func() {
		for _, n := range named {
			c.loops[n] = c.loops[n][:len(c.loops[n])-1]
		}
	}
}

// nameLoop puts the loop variable called name in CUE in scope as noun, or
// noun with a number where an enclosing loop or a local has it: a document
// keeps no loop variable's name, so the code reading one names each after
// what it loops over, the same from either.
func (c *converter) nameLoop(name, noun string) string {
	taken := map[string]bool{}
	for _, ns := range c.loops {
		for _, n := range ns {
			taken[n] = true
		}
	}
	id := noun
	for i := 2; taken[id] || c.locals[id]; i++ {
		id = noun + strconv.Itoa(i)
	}
	c.loops[name] = append(c.loops[name], id)
	return id
}

// loopName is how the code writes the variable called name in CUE.
func (c *converter) loopName(name string) string {
	if ns := c.loops[name]; len(ns) > 0 {
		return ns[len(ns)-1]
	}
	return name
}

// loopNoun is what a loop over src calls each element: the singular of the
// field it reads, buildArg for p.buildArgs, or item.
func loopNoun(src gNode) string {
	r, ok := src.(gRef)
	if !ok {
		return "item"
	}
	last := r.name
	if len(r.path) > 0 {
		last = r.path[len(r.path)-1]
	}
	if last == "" {
		return "item"
	}
	var words []string
	for _, w := range nounWords.FindAllString(last, -1) {
		if len(words) > 0 {
			w = strings.ToUpper(w[:1]) + w[1:]
		}
		words = append(words, w)
	}
	noun := lowerCamel(strings.Join(words, ""))
	switch {
	case noun == "":
		return "item"
	case strings.HasSuffix(noun, "ies") && len(noun) > 3:
		return noun[:len(noun)-3] + "y"
	case strings.HasSuffix(noun, "sses"), strings.HasSuffix(noun, "xes"):
		return noun[:len(noun)-2]
	case strings.HasSuffix(noun, "s") && !strings.HasSuffix(noun, "ss") && len(noun) > 1:
		return noun[:len(noun)-1]
	case genericNouns[noun]:
		return "item"
	}
	return noun
}

var nounWords = regexp.MustCompile(`[A-Za-z0-9]+`)

// genericNouns are fields whose elements are better called item.
var genericNouns = map[string]bool{"list": true, "value": true, "data": true, "result": true, "output": true, "array": true, "spec": true, "status": true}

// localNames are the names the code may give anything f reads other than a
// comprehension's variables: its lets, hidden fields and definitions, and
// every name it reads, a field among them, but not a field it selects.
func localNames(f *ast.File) map[string]bool {
	out := map[string]bool{}
	add := func(n string) {
		out[lowerCamel(strings.ReplaceAll(strings.TrimLeft(n, "_#"), "$", "_"))] = true
	}
	labels, bound := map[*ast.Ident]bool{}, map[string]bool{}
	var lets []string
	ast.Walk(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Field:
			if id, ok := x.Label.(*ast.Ident); ok {
				labels[id] = true
				if declared(id.Name) {
					add(id.Name)
				}
			}
		case *ast.Alias:
			bound[x.Ident.Name] = true
		case *ast.Comprehension:
			for _, cl := range x.Clauses {
				switch v := cl.(type) {
				case *ast.ForClause:
					bound[v.Value.Name] = true
					if v.Key != nil {
						bound[v.Key.Name] = true
					}
				case *ast.LetClause:
					bound[v.Ident.Name] = true
				}
			}
		case *ast.LetClause:
			lets = append(lets, x.Ident.Name)
		case *ast.SelectorExpr:
			// A selected field names no variable.
			if id, ok := x.Sel.(*ast.Ident); ok {
				labels[id] = true
			}
		}
		return true
	}, nil)
	for _, n := range lets {
		if !bound[n] {
			add(n)
		}
	}
	ast.Walk(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && !labels[id] && !bound[id.Name] {
			add(id.Name)
		}
		return true
	}, nil)
	return out
}

// loopIn is the object loop o holds alone, however deeply embedded.
func loopIn(o gObj) (gLoop, bool) {
	for len(o.fields) == 1 && o.fields[0].kind == fEmbed {
		switch v := o.fields[0].val.(type) {
		case gLoop:
			return v, v.obj
		case gObj:
			o = v
			continue
		}
		break
	}
	return gLoop{}, false
}

func onlyIfs(cls []gClause) bool {
	for _, cl := range cls {
		if cl.kind != "if" {
			return false
		}
	}
	return true
}

// clauseText is clauses as CUE, by which merge tells one if field from
// another.
func clauseText(clauses []ast.Clause) string {
	// format prints a clause only inside a comprehension.
	t, err := nodeText(&ast.ListLit{Elts: []ast.Expr{&ast.Comprehension{Clauses: clauses, Value: &ast.StructLit{}}}})
	if err != nil {
		return fmt.Sprint(clauses)
	}
	text, _ := strings.CutSuffix(strings.TrimSpace(t), "{}]")
	return strings.TrimSpace(strings.TrimPrefix(text, "["))
}

func (c *converter) object(s *ast.StructLit, top bool) (gObj, bool) {
	var lets []string
	for _, e := range s.Elts {
		if l, ok := e.(*ast.LetClause); ok {
			lets = append(lets, l.Ident.Name)
		}
	}
	defer c.enter(lets)()
	var fields []gField
	for _, e := range comprehensionsInline(s.Elts) {
		switch x := e.(type) {
		case *ast.CommentGroup:
		case *ast.Field:
			attrs := attrsOf(x)
			name, ok := plainLabel(x.Label)
			if !ok {
				k, isKey := keyLabel(x.Label)
				if !isKey || x.Constraint != token.ILLEGAL {
					return gObj{}, false
				}
				t, err := nodeText(x.Label)
				if err != nil || len(attrs) != 0 {
					return gObj{}, false
				}
				_, note := docOf(x)
				fields = append(fields, gField{kind: fKey, key: t, cond: c.value(k), note: note, val: c.value(x.Value)})
				continue
			}
			switch x.Constraint {
			case token.OPTION:
				name += "?"
			case token.NOT:
				name += "!"
			}
			doc, note := docOf(x)
			if c.describing {
				doc, note = docLines(x)
			}
			f := gField{kind: fPlain, key: name, doc: doc, note: note, attrs: attrs}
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
		case *ast.EmbedDecl:
			_, note := docOf(x)
			fields = append(fields, gField{kind: fEmbed, key: fmt.Sprint(len(fields)), note: note, val: c.value(x.Expr)})
		case *ast.Comprehension:
			s, ok := x.Value.(*ast.StructLit)
			if !ok {
				return gObj{}, false
			}
			unbind := c.enter(clauseVars(x.Clauses))
			cls, unname := c.clauses(x.Clauses)
			o, ok := c.object(s, false)
			unname()
			unbind()
			if !ok {
				return gObj{}, false
			}
			if !onlyIfs(cls) {
				fields = append(fields, gField{kind: fEmbed, key: fmt.Sprint(len(fields)), val: gLoop{obj: true, clauses: cls, body: o}})
				continue
			}
			// Ifs around nothing but a loop guard the loop, spelt either
			// way: the SDKs publish both as one document. A loop guarded
			// already keeps its own, as no SDK guards a guard.
			if lp, ok := loopIn(o); ok && lp.clauses[0].kind != "if" {
				fields = append(fields, gField{kind: fEmbed, key: fmt.Sprint(len(fields)), val: gLoop{obj: true, clauses: append(cls, lp.clauses...), body: lp.body}})
				continue
			}
			// Ifs alone are fields under each condition in turn.
			var val gNode = o
			for i := len(cls) - 1; i > 0; i-- {
				val = gObj{[]gField{{kind: fIf, key: clauseText(x.Clauses[i : i+1]), cond: cls[i].src, val: val}}}
			}
			fields = append(fields, gField{kind: fIf, key: clauseText(x.Clauses[:1]), cond: cls[0].src, val: val})
		default:
			return gObj{}, false
		}
	}
	return gObj{merge(fields)}, true
}

// describe has the fields converted until the returned func runs publish
// their comments, as a parameter's fields do.
func (c *converter) describe() func() {
	was := c.describing
	c.describing = true
	return func() { c.describing = was }
}

func isStdlib(path string) bool {
	for _, p := range stdlibPackages {
		if p == path {
			return true
		}
	}
	return false
}

// cuePredeclared are the identifiers CUE declares itself.
var cuePredeclared = words(`_ len close and or div mod quo rem bool string bytes int float number null true false
int8 int16 int32 int64 int128 uint uint8 uint16 uint32 uint64 uint128 float32 float64 rune`)

// isName is whether the identifier n names a field, definition or variable
// of the definition's own, rather than something CUE or an import declares.
func (c *converter) isName(n string) bool {
	return !cuePredeclared[n] && !strings.HasPrefix(n, "__") && n != c.alias && c.imports[n] == ""
}

// enter puts names in scope until the returned func is called.
func (c *converter) enter(names []string) func() {
	for _, n := range names {
		c.scope[n]++
	}
	return func() {
		for _, n := range names {
			c.scope[n]--
		}
	}
}

// clauseVars are the variables a comprehension's clauses bind.
func clauseVars(clauses []ast.Clause) []string {
	var out []string
	for _, cl := range clauses {
		switch x := cl.(type) {
		case *ast.ForClause:
			if x.Key != nil {
				out = append(out, x.Key.Name)
			}
			out = append(out, x.Value.Name)
		case *ast.LetClause:
			out = append(out, x.Ident.Name)
		}
	}
	return out
}

// openStruct is s without its ..., when s has one and nothing after it.
func openStruct(s *ast.StructLit) (*ast.StructLit, bool) {
	if len(s.Elts) == 0 {
		return nil, false
	}
	last := len(s.Elts) - 1
	for last > 0 {
		if _, isComment := s.Elts[last].(*ast.CommentGroup); !isComment {
			break
		}
		last--
	}
	e, ok := s.Elts[last].(*ast.Ellipsis)
	if !ok || e.Type != nil || last == 0 {
		return nil, false
	}
	return &ast.StructLit{Elts: s.Elts[:last]}, true
}

// keyLabel is the value a computed label names its field by: (k) or an
// interpolated string.
func keyLabel(l ast.Label) (ast.Expr, bool) {
	switch x := l.(type) {
	case *ast.ParenExpr:
		return x.X, true
	case *ast.Interpolation:
		return x, true
	}
	return nil, false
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

// docLines is n's doc comment, every line, as a parameter's field publishes
// it: the schema reads its text as the field's description, which has two
// empty lines between one comment and the next. A comment after the field,
// which CUE attaches to the last field of a struct, is kept as the code's
// comment, since nothing but its place makes it the field's.
func docLines(n ast.Node) (doc, note []string) {
	for _, cg := range ast.Comments(n) {
		if !cg.Doc {
			continue
		}
		for _, cm := range cg.List {
			line := strings.TrimPrefix(strings.TrimPrefix(cm.Text, "//"), " ")
			if cg.Position > 0 {
				note = append(note, line)
				continue
			}
			if len(doc) > 0 && cm == cg.List[0] {
				doc = append(doc, "", "")
			}
			doc = append(doc, line)
		}
	}
	return doc, note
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
	"short": true, "hidden": true, "immutable": true, "final": true, "removed": true, "ui": true}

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
		p := gParam{name: name, raw: strings.Join(texts, " & ")}
		undescribe := c.describe()
		var items []gNode
		for _, v := range vs {
			if n := c.value(v); !isRaw(n) {
				items = append(items, n)
			}
		}
		undescribe()
		if len(items) == len(vs) {
			p.node = gAll{items}
		}
		out.params = append(out.params, p)
	}
	return out, true
}

func (c *converter) param(name string, v ast.Expr) gParam {
	defer c.describe()()
	p := gParam{name: name}
	rawParam := func() gParam {
		t, err := nodeText(v)
		if err != nil {
			panic(err)
		}
		out := gParam{name: name, raw: strings.TrimSpace(t)}
		if n := c.value(v); !isRaw(n) {
			out.node = n
		}
		return out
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
			if n := c.value(f.Value); !isRaw(n) {
				p.typNode = n
			}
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
		case "ui":
			l, ok := f.Value.(*ast.ListLit)
			if !ok {
				return rawParam()
			}
			for _, e := range l.Elts {
				b, ok := e.(*ast.BasicLit)
				if !ok || b.Kind != token.STRING {
					return rawParam()
				}
				h, err := strconv.Unquote(b.Value)
				if err != nil {
					return rawParam()
				}
				p.ui = append(p.ui, h)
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
	// SDKs call that optional, and require the rest unless defaulted. Exact,
	// one that does not say it is optional is declared whole, as it is.
	if !required && !hasDefault {
		if c.exact && !p.optional {
			return rawParam()
		}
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
