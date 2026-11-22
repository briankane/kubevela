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
	names: map[string]string{"cue": "cue", "isSet": "is_set()", "eq": "eq", "ne": "ne", "not": "not", "and": "and", "or": "or",
		"all": "all!", "each": "each", "doc": "Doc", "let": "Let", "if": "If", "for": "For", "clause": "Clause",
		"rawParam": "raw_param", "decl": "decl", "orElse": "or_else"},
	computed: func(k string) string { return k },
	types: map[string]string{"string": "string_type()", "int": "int_type()", "bool": "bool_type()", "number": "number_type()",
		"list": "list_type", "enum": "enum_type!"},
	schema:  func(n string) string { return pySnake(n) + "_schema()" },
	withDef: func(t, d string) string { return t + ".default(" + d + ")" },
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
	rsLang.ref = func(r gRef) string {
		out := "ctx()"
		if r.root == "params" {
			out = "p(" + rsString(r.name) + ")"
		}
		for _, p := range r.path {
			out += ".get(" + rsString(p) + ")"
		}
		return out
	}
	rsLang.builder = func(p gParam) string {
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
		default:
			t = "t::" + kind + "()"
		}
		if l, ok := p.def.(gLit); ok && l.v == nil {
			def = ""
		}
		return t + modifiers(p, rsLang, "describe", def, "default_cue", "optional", "short", "hidden", "immutable", "final_", "removed")
	}
}

func emitRs(d *sdkDef, fn string) (string, error) {
	l := rsLang
	usesSet := false
	l.bound = func(c gCall, ind string) string {
		usesSet = true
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
	head := "// " + d.name + ", generated from its CUE by structured.GenerateSDK.\nuse " + RustCrate + "::*;\n"
	if usesSet {
		head += "use " + RustCrate + "::" + sdkModule[roleSet(d.kind)] + "::*;\n"
	}
	return head + "\n" + b.String(), nil
}

// rsBound is c in Rust: its params a struct, so a wrong field fails to
// compile.
func rsBound(l lang, c gCall, ind string) string {
	name := bindName(c.path, c.fn)
	out := "call(" + rsConst(name) + ", " + rsLiteral(l, name+"Params", c.t, c.params, ind) + ")"
	if len(c.rest) > 0 {
		out = "all!(" + out + ", " + l.node(gObj{c.rest}, ind) + ")"
	}
	return out
}

func rsLiteral(l lang, name string, t *genType, o gObj, ind string) string {
	in := ind + "\t"
	fields := mirrorFields(name, t)
	var b strings.Builder
	b.WriteString(name + " {\n")
	for _, f := range o.fields {
		for _, line := range f.note {
			b.WriteString(strings.TrimRight(in+"// "+line, " \t") + "\n")
		}
		mf := fields[f.key]
		var v string
		switch x := f.val.(type) {
		case gObj:
			if mf.mirror != "" {
				v = rsLiteral(l, mf.mirror, fieldType(t, f.key), x, in) + ".into()"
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
