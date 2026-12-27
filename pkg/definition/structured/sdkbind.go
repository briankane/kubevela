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
	"regexp"
	"slices"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/parser"
)

// Bindings are the package functions the SDKs bind, by package set
// (workflow, workload or source), import path and name: what each takes.
type Bindings map[string]map[string]map[string]*genType

// NewBindings reads each set's packages, CUE by import path.
func NewBindings(sets map[string]map[string]string) (Bindings, error) {
	out := Bindings{}
	for set, pkgs := range sets {
		out[set] = map[string]map[string]*genType{}
		for path, src := range pkgs {
			f, err := parser.ParseFile(path, src, parser.ParseComments)
			if err != nil {
				return nil, err
			}
			fns := map[string]*genType{}
			for _, d := range f.Decls {
				fd, ok := d.(*ast.Field)
				if !ok || !isDefinition(fd.Label) {
					continue
				}
				s, ok := fd.Value.(*ast.StructLit)
				name := strings.TrimPrefix(labelName(fd.Label), "#")
				if !ok || !isFunction(s) {
					// A definition that is no action is a value.
					if fns[name] == nil {
						fns[name] = schemaBinding
					}
					continue
				}
				if fns[name] != nil && fns[name] != schemaBinding {
					continue
				}
				pt := &genType{kind: "struct"}
				rt := &genType{kind: "struct"}
				for _, el := range s.Elts {
					ef, ok := el.(*ast.Field)
					if !ok {
						continue
					}
					if t, err := genOf(ef.Value); err == nil && t.kind == "struct" {
						switch labelName(ef.Label) {
						case "$params":
							pt = t
						case "$returns":
							rt = t
						}
					}
				}
				pt.returns = rt
				fns[name] = pt
			}
			out[set][path] = fns
		}
	}
	return out, nil
}

// schemaBinding marks a package definition that is not an action, such as
// k8s.#Service: a value, never called.
var schemaBinding = &genType{kind: "schema"}

// roleSet is the package set a role renders with; a composition, a
// component of its own kind, renders with the composition engine's, and a
// trigger and an action with the trigger engine's and an action's.
func roleSet(kind string) string {
	switch kind {
	case "workflow-step":
		return "workflow"
	case "source":
		return "source"
	case "trigger", "action":
		return kind
	}
	return "workload"
}

// sdkModule is where each SDK keeps a set's bindings.
var sdkModule = map[string]string{"workflow": "providers", "workload": "workload", "source": "source", "composition": "composition", "trigger": "trigger", "action": "action"}

// gCall is a bound package function called with params: pkg.#Fn & {$params: {...}}.
// A bare one is the function as a value, unified with whatever sets its
// params.
type gCall struct {
	path, fn string
	t        *genType // what it takes
	params   gObj
	rest     []gField // the call's fields beside $params
	bare     bool
	of       string // the Kubernetes kind a bare call's resource is, for its typed reads
}

// action is sel as a bound package function, as a value.
func (c *converter) action(sel *ast.SelectorExpr) (gCall, bool) {
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return gCall{}, false
	}
	path := c.imports[id.Name]
	fn := strings.TrimPrefix(labelName(sel.Sel), "#")
	t := c.bind[path][fn]
	return gCall{path: path, fn: fn, t: t, bare: true}, t != nil
}

// call is x as a bound call, when every param it sets is one the binding
// has. The structs it is unified with are read as one, as a document spells
// a call's conditional params in a struct of their own.
func (c *converter) call(x ast.Expr) (gNode, bool) {
	var sel *ast.SelectorExpr
	var lits []*ast.StructLit
	for _, p := range conjuncts(x) {
		switch v := p.(type) {
		case *ast.SelectorExpr:
			if sel != nil {
				return nil, false
			}
			sel = v
		case *ast.StructLit:
			lits = append(lits, v)
		default:
			return nil, false
		}
	}
	if sel == nil || len(lits) == 0 {
		return nil, false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil, false
	}
	path := c.imports[id.Name]
	fn := strings.TrimPrefix(labelName(sel.Sel), "#")
	t := c.bind[path][fn]
	if t == nil || t == schemaBinding {
		return nil, false
	}
	var o gObj
	for _, lit := range lits {
		part, ok := c.object(lit, false)
		if !ok {
			return nil, false
		}
		o.fields = append(o.fields, part.fields...)
	}
	call := gCall{path: path, fn: fn, t: t}
	found := false
	for _, f := range o.fields {
		if f.kind == fPlain && f.key == "$params" {
			p, ok := f.val.(gObj)
			if !ok || found || !bindable(p, t) {
				return nil, false
			}
			call.params, found = typeOrder(p, t), true
			continue
		}
		call.rest = append(call.rest, f)
	}
	return call, found
}

// typeOrder is o with its fields in t's order, nested ones of a type of
// their own too: the order a typed SDK publishes them in.
func typeOrder(o gObj, t *genType) gObj {
	at := map[string]int{}
	for i, f := range t.fields {
		at[f.name] = i
	}
	fields := slices.Clone(o.fields)
	for i, f := range fields {
		if v, ok := f.val.(gObj); ok {
			if ft := fieldType(t, f.key); ft != nil && mirrored(ft) {
				fields[i].val = typeOrder(v, ft)
			}
		}
	}
	slices.SortStableFunc(fields, func(a, b gField) int { return at[a.key] - at[b.key] })
	return gObj{fields}
}

// bindable is whether o sets only fields t has, so each SDK can build it as
// t's type.
func bindable(o gObj, t *genType) bool {
	for _, f := range o.fields {
		if f.kind != fPlain || len(f.doc) > 0 {
			return false
		}
		ft := fieldType(t, f.key)
		if ft == nil {
			return false
		}
		if v, ok := f.val.(gObj); ok && mirrored(ft) {
			if !bindable(v, ft) {
				return false
			}
		}
	}
	return true
}

func fieldType(t *genType, name string) *genType {
	for _, f := range t.fields {
		if f.name == name {
			if f.typ.kind == "expr" {
				return f.typ.elem
			}
			return f.typ
		}
	}
	return nil
}

// mirrored is whether the SDKs give t a type of its own: a struct with fields.
func mirrored(t *genType) bool {
	return t.kind == "struct" && !(t.open && len(t.fields) == 0)
}

// bindName is a function's binding: the package's last segment, exported, and
// the function, as GenerateGoProviders and GeneratePyProviders name it.
func bindName(path, fn string) string {
	return exported(path[strings.LastIndex(path, "/")+1:]) + fn
}

func noMirror(string, string, []mirrorField) {}

// mirrorFields are what the generators write for the mirror named name of t.
func mirrorFields(name string, t *genType) map[string]mirrorField {
	m := &mirrorer{model: map[string]*genType{}, written: map[string]bool{}, emit: noMirror}
	out := map[string]mirrorField{}
	for _, f := range m.fields(name, t) {
		out[f.name] = f
	}
	return out
}

var goTypeName = regexp.MustCompile(`\b[A-Z]\w*`)

// goBound is c in Go: q is the package its bindings are in.
func goBound(l lang, c gCall, q, ind string) string {
	name := bindName(c.path, c.fn)
	action := qualified(q) + name
	of := l.boundOf(c)
	if of != "" {
		action = qualified(q) + name + "Of(sdk." + of + "At)"
	}
	if c.bare {
		return action
	}
	out := "sdk.Call(" + action + ", " + goLiteral(l, q, name+"Params", c.t, c.params, ind, of) + ")"
	if len(c.rest) > 0 {
		out = "sdk.All(" + out + ", " + l.node(gObj{c.rest}, ind) + ")"
	}
	return out
}

// qualified is how Go code names a member of package q: unqualified where q
// is empty, the program's own package.
func qualified(q string) string {
	if q == "" {
		return ""
	}
	return q + "."
}

// goLiteral is o as the mirror name of t; of is the kind its value is, where
// it is an action's params going through the action's Of.
func goLiteral(l lang, q, name string, t *genType, o gObj, ind, of string) string {
	in := ind + "\t"
	fields := mirrorFields(name, t)
	var b strings.Builder
	if of != "" {
		b.WriteString(qualified(q) + name + "Of[sdk." + of + "]{\n")
	} else {
		b.WriteString(qualified(q) + name + "{\n")
	}
	for _, f := range o.fields {
		for _, line := range f.note {
			b.WriteString(strings.TrimRight(in+"// "+line, " \t") + "\n")
		}
		mf := fields[f.key]
		var v string
		if of != "" && f.key == "value" {
			v = "sdk.As[sdk." + of + "](" + l.node(f.val, in) + ")"
		} else if sub, ok := f.val.(gObj); ok && mf.mirror != "" {
			v = goLiteral(l, q, mf.mirror, fieldType(t, f.key), sub, in, "")
		} else if lit, ok := f.val.(gLit); ok && literalFits(lit, mf.plain) {
			v = "sdk.V[" + mf.plain + "](" + l.node(lit, in) + ")"
		} else {
			v = "sdk.As[" + goTypeName.ReplaceAllString(mf.plain, qualified(q)+"$0") + "](" + l.node(f.val, in) + ")"
		}
		b.WriteString(in + exported(goIdent(f.key)) + ": " + v + ",\n")
	}
	b.WriteString(ind + "}")
	return b.String()
}

// literalFits is whether lit is a Go literal of type plain.
func literalFits(lit gLit, plain string) bool {
	switch v := lit.v.(type) {
	case string:
		return plain == "string"
	case bool:
		return plain == "bool"
	case json.Number:
		if plain == "int" {
			return !strings.ContainsAny(string(v), ".eE")
		}
		return plain == "float64"
	}
	return false
}

// tsNamespace is the TypeScript namespace of the package at path: its last
// element, with _ after one CommonJS declares itself (module, exports,
// require), which a namespace of that name would never be exported over.
func tsNamespace(path string) string {
	ns := path[strings.LastIndex(path, "/")+1:]
	switch ns {
	case "module", "exports", "require":
		return ns + "_"
	}
	return ns
}

// gCode is source in the language being written, as it is.
type gCode struct{ code string }

// tsBound is c in TypeScript.
func tsBound(l lang, c gCall, ind string) string {
	ns := tsNamespace(c.path)
	action := ns + "." + c.fn
	of := l.boundOf(c)
	if of != "" {
		action += ".of<" + of + ">()"
	}
	if c.bare {
		return action
	}
	params := c.params
	if of != "" {
		// The resource is built with conditional fields, so goes in cast to its kind.
		params = gObj{fields: slices.Clone(params.fields)}
		for i, f := range params.fields {
			if f.kind == fPlain && f.key == "value" {
				params.fields[i].val = gCode{l.use("cast") + "<" + of + ">(" + l.node(f.val, ind+"\t") + ")"}
			}
		}
	}
	out := "call(" + action + ", " + l.node(params, ind) + ")"
	if len(c.rest) > 0 {
		out = "all(" + out + ", " + l.node(gObj{c.rest}, ind) + ")"
	}
	return out
}

// pyBound is c in Python; use records each name it reads from the bindings.
func pyBound(l lang, c gCall, ind string, use func(string)) string {
	name := bindName(c.path, c.fn)
	use(name)
	action := name
	of := l.boundOf(c)
	if of != "" {
		action = name + ".of(" + of + "Ref)"
	}
	if c.bare {
		return action
	}
	out := "call(" + action + ", " + pyStruct(l, name+"Params", c.t, c.params, ind, use, of) + ")"
	if len(c.rest) > 0 {
		out = "all_of(" + out + ", " + l.node(gObj{c.rest}, ind) + ")"
	}
	return out
}

// pyStruct is o as the mirror name of t; of is the kind its value is, where
// it is an action's params going through the action's of.
func pyStruct(l lang, name string, t *genType, o gObj, ind string, use func(string), of string) string {
	head := name
	if of != "" {
		head += "Of"
	}
	use(head)
	in := ind + "\t"
	fields := mirrorFields(name, t)
	var b strings.Builder
	b.WriteString(head + "(\n")
	for _, f := range o.fields {
		for _, line := range f.note {
			b.WriteString(strings.TrimRight(in+"# "+line, " \t") + "\n")
		}
		v := l.node(f.val, in)
		if sub, ok := f.val.(gObj); ok && fields[f.key].mirror != "" {
			v = pyStruct(l, fields[f.key].mirror, fieldType(t, f.key), sub, in, use, "")
		}
		b.WriteString(in + pyName(f.key) + "=" + v + ",\n")
	}
	b.WriteString(ind + ")")
	return b.String()
}
