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
	"strconv"
	"strings"
)

// rsString is a Rust string literal.
func rsString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				fmt.Fprintf(&b, `\u{%x}`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}

var rsLang = lang{
	comment:  "//",
	str:      rsString,
	null:     "Value::Null",
	boolLit:  strconv.FormatBool,
	objOpen:  "obj! {",
	objClose: "}",
	listOpen: "arr![", listClose: "]",
	kv:     func(k, v string) string { return k + " => " + v },
	key:    rsString,
	call:   func(fn string, args ...string) string { return fn + "(" + strings.Join(args, ", ") + ")" },
	method: func(recv, m string) string { return recv + "." + m },
	names: map[string]string{"cue": "cue", "satisfies": "satisfies", "unifies": "unifies", "attribute": "attribute", "mapTypeOf": "map_type_of", "isSet": "is_set()", "isUnset": "is_unset()", "eq": "eq", "ne": "ne", "not": "not", "and": "and", "or": "or",
		"all": "all!", "with": "with", "marked": "marked", "let": "Let", "if": "If", "rawParam": "raw_param", "decl": "decl", "orElse": "or_else", "optional": "optional", "required": "required", "markers": "markers!", "usage": "usage", "patchKey": "patch_key",
		"patchStrategy": "patch_strategy", "sensitive": "sensitive", "defaultFrom": "default_from",
		"intDiv": "int_div", "intMod": "int_mod", "intQuo": "int_quo", "intRem": "int_rem", "slice": "slice", "sliceFrom": "slice_from", "sliceTo": "slice_to", "bottom": "bottom", "bytes": "bytes", "add": "add", "sub": "sub", "mul": "mul", "div": "div", "neg": "neg", "gt": "gt", "ge": "ge", "lt": "lt", "le": "le", "matches": "matches", "notMatches": "not_matches", "len": "len", "fail": "fail", "at": "at", "listFor": "list_for", "listForKV": "list_for_kv", "objFor": "obj_for", "objForKV": "obj_for_kv", "thenFor": "then_for", "thenForKV": "then_for_kv", "onlyIf": "only_if", "letIn": "let_in",
		"firstOf": "first_of!", "rest": "rest()", "field": "field!", "key": "key", "spread": "spread", "open": "open", "result": "result", "resultHidden": "hidden", "returns": "returns()", "callWith": "call_with"},
	computed: func(k string) string { return k },
	types: withTypeOps(map[string]string{"string": "string_type()", "int": "int_type()", "bool": "bool_type()", "number": "number_type()",
		"enum": "enum_type!"}, [6]string{"any_type()", "object_type()", "list_type", "map_type", "one_of!", "closed"}, pySnake),
	schema:   func(n string) string { return pySnake(n) + "_schema()" },
	withDef:  func(t, d string) string { return t + ".default(" + d + ")" },
	kindFunc: func(k kubeKind) string { return kindFunc(k, true) },
	attrName: func(h string) string { return rsFnName(pySnake(lowerCamel(h))) },
	label:    screaming,
	// An integer past i32's range, which a bare literal is, is an i64.
	num: func(n string) string {
		if i, err := strconv.ParseInt(n, 10, 64); err == nil && (i > math.MaxInt32 || i < math.MinInt32) {
			return n + "_i64"
		}
		return n
	},
}

func init() {
	rsLang.rawStr = func(s string) string {
		if !strings.Contains(s, "\n") {
			return rsString(s)
		}
		hashes := "#"
		for strings.Contains(s, `"`+hashes) {
			hashes += "#"
		}
		return "r" + hashes + `"` + s + `"` + hashes
	}
	rsLang.ref = func(l lang, r gRef) string {
		out := "ctx()"
		switch r.root {
		case "params":
			out = "p(" + rsString(r.name) + ")"
		case "local":
			// A variable is read as a copy, so it can be read again.
			if len(r.path) == 0 {
				return l.local(r.name) + ".clone()"
			}
			out = l.local(r.name)
			if s, ok := l.readResult(out, l.results[r.name], r.path); ok {
				return s
			}
		}
		switch len(r.path) {
		case 0:
		case 1:
			out += ".get(" + rsString(r.path[0]) + ")"
		default:
			keys := make([]string, len(r.path))
			for i, p := range r.path {
				keys[i] = rsString(p)
			}
			out += ".get([" + strings.Join(keys, ", ") + "])"
		}
		return out
	}
	rsLang.builder = func(l lang, p gParam) string {
		kind, args := builder(p.typ)
		var t string
		def := "default"
		switch kind {
		case "enum":
			q := make([]string, len(args))
			for i, a := range args {
				q[i] = rsString(a)
			}
			t = "t::one_of(&[" + strings.Join(q, ", ") + "])"
		case "list":
			t = "t::list(t::" + args[0] + "())"
			def = ""
		case "cue":
			t = "t::cue(" + rsLang.rawStr(args[0]) + ")"
			if p.typNode != nil {
				t = "param_of(" + l.node(p.typNode, "\t\t") + ")"
			}
		default:
			t = "t::" + kind + "()"
		}
		if lit, ok := p.def.(gLit); ok && lit.v == nil {
			def = ""
		}
		return t + modifiers(p, l, "describe", def, "default_cue", "optional", "short", "hidden", "immutable", "final_", "removed", "ui", true)
	}
}

func emitRs(d *sdkDef, fn string) (string, error) {
	l := rsLang
	l.locs = map[string]bool{}
	l.results = actionResults(d)
	l.loopVars = map[string]int{}
	l.kinds = map[string]bool{}
	l.attrs = map[string]bool{}
	l.typed = map[string]bool{}
	l.stds = map[string]bool{}
	// A port named after a kind calls the kind's constructor by its path.
	l.kindFunc = func(k kubeKind) string {
		if f := kindFunc(k, true); f != fn {
			return f
		}
		return RustCrate + "::" + fn
	}
	usesSet := false
	local := map[string]bool{}
	l.bound = func(c gCall, ind string) string {
		if d.local[c.path] {
			local[c.path] = true
		} else {
			usesSet = true
		}
		return rsBound(l, c, ind)
	}
	var b strings.Builder
	b.WriteString("/// " + fn + " publishes " + d.name + ".\n")
	s, err := splitRole(d)
	if err != nil {
		return "", err
	}
	b.WriteString("pub fn " + fn + "() -> String {\n\t" + s.role.name + " {\n")
	b.WriteString(roleLiteral(l, d, s, "\t\t", func(k, v string) string {
		switch k {
		case "name", "imports":
			return k + ": " + v + ","
		case "helpers":
			return k + ": Some(" + v + ".into_value()),"
		case "with", "more":
			return k + ": " + v + ","
		}
		return k + ": " + v + ".into(),"
	}, rsName, func(xs []string) string {
		for i := range xs {
			xs[i] += ".into_value()"
		}
		return "vec![" + strings.Join(xs, ", ") + "]"
	}, func(xs []string) string { return "vec![" + strings.Join(xs, ", ") + "]" }))
	b.WriteString("\t\t..Default::default()\n\t}\n\t.publish()\n}\n")
	code, decls := declareLocals(b.String(), l.locs, l.taken(rsKeywords, l.kinds, l.attrs, setOf(stdNames(l.stds, lowerFirst)), map[string]bool{"obj": true, "arr": true, "all": true, "call": true, fn: true}),
		func(id, kind, n string) string {
			if action, method, ok := l.resultOf(kind, n); ok {
				return "\tlet " + id + " = " + l.method(action, method+"("+rsString(n)+")") + ";\n"
			}
			return "\tlet " + id + " = " + kind + "(" + rsString(n) + ");\n"
		})
	code = strings.Replace(code, "() -> String {\n", "() -> String {\n"+decls, 1)
	head := "// " + d.name + ", generated from its CUE by structured.GenerateSDK.\nuse " + RustCrate + "::*;\n"
	if usesSet {
		head += "use " + RustCrate + "::" + sdkModule[d.set] + "::*;\n"
	}
	for _, path := range sortedSet(local) {
		head += "use crate::" + localModule(path) + "::*;\n"
	}
	if len(l.typed) > 0 {
		var names []string
		for _, k := range sortedSet(l.typed) {
			names = append(names, k, k+"Ref")
		}
		head += "use " + RustCrate + "::k8s::{" + strings.Join(names, ", ") + "};\n"
	}
	return head + "\n" + code, nil
}

// rsBound is c in Rust: its params a struct, so a wrong field fails to
// compile.
func rsBound(l lang, c gCall, ind string) string {
	name := bindName(c.path, c.fn)
	action := rsConst(name)
	of := l.boundOf(c)
	if of != "" {
		action += ".of(" + of + "Ref)"
	}
	if c.bare {
		return action
	}
	out := "call(" + action + ", " + rsLiteral(l, name+"Params", c.t, c.params, ind, of) + ")"
	if len(c.rest) > 0 {
		out = "all!(" + out + ", " + l.node(gObj{c.rest}, ind) + ")"
	}
	return out
}

// rsLiteral is o as the mirror name of t; of is the kind its value is, where
// it is an action's params going through the action's of.
func rsLiteral(l lang, name string, t *genType, o gObj, ind, of string) string {
	in := ind + "\t"
	fields := mirrorFields(name, t)
	var b strings.Builder
	if of != "" {
		b.WriteString(name + "Of::<" + of + "> {\n")
	} else {
		b.WriteString(name + " {\n")
	}
	for _, f := range o.fields {
		for _, line := range f.note {
			b.WriteString(strings.TrimRight(in+"// "+line, " \t") + "\n")
		}
		mf := fields[f.key]
		if of != "" && f.key == "value" {
			mf = mirrorField{name: f.key, plain: of}
		}
		var v string
		switch x := f.val.(type) {
		case gObj:
			if mf.mirror != "" {
				v = rsLiteral(l, mf.mirror, fieldType(t, f.key), x, in, "") + ".into()"
			}
		case gLit:
			if literalFits(x, mf.plain) {
				lit := l.node(x, in)
				if n, ok := x.v.(json.Number); ok && mf.plain == "float64" && !strings.ContainsAny(string(n), ".eE") {
					lit += ".0"
				}
				v = lit + ".into()"
			}
		case gRef, gRaw:
			// A reference of a type the SDK does not know goes where any value does.
			v = l.node(x, in) + ".into()"
		}
		if v == "" {
			v = "as_val(" + l.node(f.val, in) + ")"
		}
		b.WriteString(in + rsName(f.key) + ": " + v + ",\n")
	}
	b.WriteString(in + "..Default::default()\n" + ind + "}")
	return b.String()
}
