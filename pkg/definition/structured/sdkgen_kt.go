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
	"math"
	"strconv"
	"strings"
)

// ktString is a Kotlin string literal: JSON's escapes, and $ escaped so it
// is never a template.
func ktString(s string) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return strings.ReplaceAll(strings.TrimSuffix(b.String(), "\n"), "$", `\$`)
}

// ktFunc is the Kotlin function publishing the definition name.
func ktFunc(name string) string {
	n := goName(name)
	n = strings.ToLower(n[:1]) + n[1:]
	if ktKeywords[n] {
		return "`" + n + "`"
	}
	return n
}

var ktLang = lang{
	comment:  "//",
	str:      ktString,
	null:     "null",
	boolLit:  strconv.FormatBool,
	objOpen:  "obj(",
	objClose: ")",
	listOpen: "arr(", listClose: ")",
	kv:     func(k, v string) string { return k + " to " + v },
	key:    ktString,
	call:   func(fn string, args ...string) string { return fn + "(" + strings.Join(args, ", ") + ")" },
	method: func(recv, m string) string { return recv + "." + m },
	names: map[string]string{"cue": "cue", "satisfies": "satisfies", "unifies": "unifies", "attribute": "attribute", "mapTypeOf": "mapTypeOf", "isSet": "isSet()", "isUnset": "isUnset()", "eq": "eq", "ne": "ne", "not": "not", "and": "and", "or": "or",
		"all": "all", "with": "with", "marked": "marked", "let": "Let", "if": "If", "rawParam": "rawParam", "decl": "decl", "orElse": "orElse", "optional": "optional", "required": "required", "markers": "markers", "usage": "usage", "patchKey": "patchKey",
		"patchStrategy": "patchStrategy", "sensitive": "sensitive", "defaultFrom": "defaultFrom",
		"intDiv": "intDiv", "intMod": "intMod", "intQuo": "intQuo", "intRem": "intRem", "slice": "slice", "sliceFrom": "sliceFrom", "sliceTo": "sliceTo", "bottom": "bottom", "bytes": "bytes", "add": "add", "sub": "sub", "mul": "mul", "div": "div", "neg": "neg", "gt": "gt", "ge": "ge", "lt": "lt", "le": "le", "matches": "matches", "notMatches": "notMatches", "len": "len", "fail": "fail", "at": "at", "listFor": "listFor", "listForKV": "listForKV", "objFor": "objFor", "objForKV": "objForKV", "thenFor": "thenFor", "thenForKV": "thenForKV", "onlyIf": "onlyIf", "letIn": "letIn",
		"firstOf": "firstOf", "rest": "rest", "field": "field", "key": "key", "spread": "spread", "open": "open", "result": "result", "resultHidden": "hidden", "returns": "returns()", "callWith": "callWith"},
	computed: func(k string) string { return k },
	types: withTypeOps(map[string]string{"string": "stringType", "int": "intType", "bool": "boolType", "number": "numberType",
		"enum": "enumType"}, [6]string{"anyType", "objectType", "listType", "mapType", "oneOf", "closed"}, lowerFirst),
	schema:   func(n string) string { return strings.ToLower(n[:1]) + n[1:] + "Schema" },
	withDef:  func(t, d string) string { return t + ".default(" + d + ")" },
	kindFunc: func(k kubeKind) string { return kindFunc(k, false) },
	attrName: lowerCamel,
	label:    func(n string) string { return strings.ToLower(n[:1]) + n[1:] },
	num:      ktNumber,
}

func init() {
	ktLang.rawStr = func(s string) string {
		if strings.Contains(s, "\n") && !strings.ContainsAny(s, "$") && !strings.Contains(s, `"""`) && !strings.HasSuffix(s, `"`) {
			return `"""` + s + `"""`
		}
		return ktString(s)
	}
	ktLang.ref = func(l lang, r gRef) string {
		out := "ctx"
		switch r.root {
		case "params":
			out = "p(" + ktString(r.name) + ")"
		case "local":
			out = l.local(r.name)
			if s, ok := l.readResult(out, l.results[r.name], r.path); ok {
				return s
			}
		}
		if len(r.path) > 0 {
			keys := make([]string, len(r.path))
			for i, p := range r.path {
				keys[i] = ktString(p)
			}
			out += "[" + strings.Join(keys, ", ") + "]"
		}
		return out
	}
	ktLang.builder = func(l lang, p gParam) string {
		kind, args := builder(p.typ)
		var t string
		def := "default"
		switch kind {
		case "enum":
			q := make([]string, len(args))
			for i, a := range args {
				q[i] = ktString(a)
			}
			t = "t.enum(" + strings.Join(q, ", ") + ")"
		case "list":
			t = "t.list(t." + args[0] + "())"
			def = ""
		case "cue":
			t = "t.cue(" + ktLang.rawStr(args[0]) + ")"
			if p.typNode != nil {
				t = "paramOf(" + l.node(p.typNode, "\t\t") + ")"
			}
		default:
			t = "t." + kind + "()"
		}
		// A literal of the parameter's Kotlin type, or the default as CUE.
		if lit, ok := p.def.(gLit); ok && p.typNode == nil {
			n, isNum := lit.v.(json.Number)
			if lit.v == nil || (kind == "number" && isNum && !strings.ContainsAny(string(n), ".eE")) {
				def = ""
			}
		}
		return t + modifiers(p, l, "describe", def, "defaultCue", "optional", "short", "hidden", "immutable", "final", "removed", "ui", false)
	}
}

func emitKt(d *sdkDef, fn string) (string, error) {
	l := ktLang
	l.locs = map[string]bool{}
	l.results = actionResults(d)
	l.loopVars = map[string]int{}
	l.kinds = map[string]bool{}
	l.attrs = map[string]bool{}
	l.typed = map[string]bool{}
	l.stds = map[string]bool{}
	usesSet := false
	l.bound = func(c gCall, ind string) string {
		usesSet = usesSet || !d.local[c.path]
		return ktBound(l, c, ind)
	}
	var b strings.Builder
	b.WriteString("/** " + fn + " publishes " + d.name + ". */\n")
	s, err := splitRole(d)
	if err != nil {
		return "", err
	}
	b.WriteString("fun " + fn + "(): String = define" + strings.TrimSuffix(s.role.name, "Definition") + "(\n")
	b.WriteString(roleLiteral(l, d, s, "\t", func(k, v string) string { return k + " = " + v + "," }, ktName,
		func(xs []string) string { return "listOf(" + strings.Join(xs, ", ") + ")" }, func(xs []string) string { return "listOf(" + strings.Join(xs, ", ") + ")" }))
	b.WriteString(")\n")
	// A port's variables are private to its file, as each is its own.
	code, decls := declareLocals(b.String(), l.locs, l.taken(ktKeywords, l.kinds, l.attrs, setOf(stdNames(l.stds, lowerFirst)), map[string]bool{"obj": true, "arr": true, "v": true, "all": true, "call": true, strings.Trim(fn, "`"): true}),
		func(id, kind, n string) string {
			if action, method, ok := l.resultOf(kind, n); ok {
				return "private val " + id + " = " + l.method(action, method+"("+ktString(n)+")") + "\n"
			}
			return "private val " + id + " = " + kind + "(" + ktString(n) + ")\n"
		})
	if decls != "" {
		code = decls + "\n" + code
	}
	head := "// " + d.name + ", generated from its CUE by structured.GenerateSDK.\npackage ported\n\nimport " + KotlinPackage + ".*\n"
	if usesSet {
		head += "import " + KotlinPackage + "." + sdkModule[d.set] + ".*\n"
	}
	if len(l.typed) > 0 {
		head += "import " + KotlinPackage + ".k8s.*\n"
	}
	return head + "\n" + code, nil
}

// ktBound is c in Kotlin: its params built by name, so a wrong one fails to
// compile.
func ktBound(l lang, c gCall, ind string) string {
	name := bindName(c.path, c.fn)
	action := name
	of := l.boundOf(c)
	if of != "" {
		action = name + ".of(::" + of + "Ref)"
	}
	if c.bare {
		return action
	}
	out := "call(" + action + ", " + ktLiteral(l, name+"Params", c.t, c.params, ind, of) + ")"
	if len(c.rest) > 0 {
		out = "all(" + out + ", " + l.node(gObj{c.rest}, ind) + ")"
	}
	return out
}

// ktLiteral is o as the mirror name of t; of is the kind its value is, where
// it is an action's params going through the action's of.
func ktLiteral(l lang, name string, t *genType, o gObj, ind, of string) string {
	in := ind + "\t"
	fields := mirrorFields(name, t)
	var b strings.Builder
	if of != "" {
		b.WriteString(name + "Of<" + of + ">(\n")
	} else {
		b.WriteString(name + "(\n")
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
				v = ktLiteral(l, mf.mirror, fieldType(t, f.key), x, in, "")
			}
		case gLit:
			if literalFits(x, mf.plain) {
				lit := l.node(x, in)
				if n, ok := x.v.(json.Number); ok && mf.plain == "float64" && !strings.ContainsAny(string(n), ".eE") {
					lit += ".0"
				}
				v = "v<" + ktType(mf.plain) + ">(" + lit + ")"
			}
		case gRef, gRaw:
			// A reference of a type the SDK does not know goes where any value does.
			v = l.node(x, in)
		}
		if v == "" {
			v = "As<" + ktType(mf.plain) + ">(" + l.node(f.val, in) + ")"
		}
		b.WriteString(in + ktName(f.key) + " = " + v + ",\n")
	}
	b.WriteString(ind + ")")
	return b.String()
}

// ktNumber is a number literal Kotlin reads exactly: an integer past Int's
// range is a Long, and the least Long, whose digits alone overflow, is named.
func ktNumber(n string) string {
	i, err := strconv.ParseInt(n, 10, 64)
	switch {
	case err != nil:
		return n
	case i == math.MinInt64:
		return "Long.MIN_VALUE"
	case i > math.MaxInt32 || i < math.MinInt32:
		return n + "L"
	}
	return n
}
