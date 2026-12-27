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
	"maps"
	"math"
	"math/big"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// SDKCode is one definition as code for each SDK.
type SDKCode struct {
	// Name is the definition's name; GoFunc the Go function that publishes it.
	Name, GoFunc                 string
	TS, Go, Python, Kotlin, Rust string
	// KtFunc and RsFunc are the Kotlin and Rust functions that publish it.
	KtFunc, RsFunc string
	// Raw are the parts of a decompiled definition no SDK says in its own
	// terms, which the code writes as CUE through the SDK's raw escape.
	Raw []string
	// Local are the crate's own packages it calls, by import path, whose SDK
	// the program holds beside it.
	Local []string
}

// GenerateSDK writes a definition, as Split or LoadDir writes it, as code
// for the TypeScript, Go, Python, Kotlin and Rust SDKs. Each publishes the
// document the definition reads back as, in the SDK's own terms only: a
// definition holding anything the SDKs cannot say is an error.
func GenerateSDK(src string, bindings Bindings) (*SDKCode, error) {
	return generateSDK(src, bindings, false, false)
}

// Decompile writes a definition document, as any SDK publishes it, as code
// for every SDK that publishes the same document.
func Decompile(doc []byte, bindings Bindings) (*SDKCode, error) {
	src, err := FromJSON(doc)
	if err != nil {
		return nil, err
	}
	return generateSDK(src, bindings, true, true)
}

// generateSDK writes src as SDK code. exact writes what publishes a
// document as it is, where idiom would publish one meaning the same; raw
// writes what no SDK says through its raw escape, rather than refusing it.
func generateSDK(src string, bindings Bindings, exact, raw bool) (*SDKCode, error) {
	d, err := readSDKDef(src, bindings, exact)
	if err != nil {
		return nil, err
	}
	out, err := emitSDK(d, d.name)
	if err != nil {
		return nil, err
	}
	// A port is SDK code only: what the SDKs cannot say is a gap to close in
	// them, not CUE to pass through. A decompiled definition says it anyway.
	if raw {
		out.Raw = d.cue
	} else if len(d.cue) > 0 {
		return nil, fmt.Errorf("%s: no SDK writes %d part(s) of it, starting %q", d.name, len(d.cue), firstLine(d.cue[0]))
	}
	return out, nil
}

// emitSDK is d as code in every SDK, its functions named for fn.
func emitSDK(d *sdkDef, fn string) (*SDKCode, error) {
	out := &SDKCode{Name: d.name, GoFunc: goName(fn), KtFunc: ktFunc(fn), RsFunc: rsIdent(rsSnake(fn))}
	for _, path := range d.imports {
		if d.local[path] {
			out.Local = append(out.Local, path)
		}
	}
	for _, e := range []struct {
		out  *string
		emit func() (string, error)
	}{
		{&out.TS, func() (string, error) { return emitTS(d) }},
		{&out.Go, func() (string, error) { return emitGo(d, out.GoFunc) }},
		{&out.Python, func() (string, error) { return emitPy(d) }},
		{&out.Kotlin, func() (string, error) { return emitKt(d, out.KtFunc) }},
		{&out.Rust, func() (string, error) { return emitRs(d, out.RsFunc) }},
	} {
		var err error
		if *e.out, err = e.emit(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func firstLine(s string) string {
	first, _, _ := strings.Cut(s, "\n")
	return first
}

func goName(name string) string {
	var b strings.Builder
	up := true
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			up = true
			continue
		}
		if up {
			r = unicode.ToUpper(r)
			up = false
		}
		b.WriteRune(r)
	}
	return b.String()
}

// lang is what differs between the SDKs' code.
type lang struct {
	// cue, when set, gathers the CUE the code writes as is, which
	// GenerateSDK refuses.
	cue *[]string
	// loopVars are the loop variables in scope, each its callback's
	// parameter.
	loopVars map[string]int
	// lambda is a callback taking params and giving body.
	lambda func(params []string, body, ind string) string
	// results are the fields and lets holding an action's call, by CUE name,
	// read through the action's typed result where readResults is set.
	results     map[string]gCall
	readResults bool
	// field reads the field name of a returns mirror, and tail reads keys
	// below base, a mirror where mirror is set, of a type the SDK does not know.
	field func(base, name string) string
	tail  func(base string, keys []string, mirror bool) string
	// unwrap is a mirror read as the reference it reads through, where a
	// mirror is not a reference itself.
	unwrap func(base string) string
	// markMethod is a Marked method's name, from its name in TypeScript.
	markMethod func(string) string
	// withChain is whether With takes one value, so several are chained.
	withChain bool
	// spread is an object's entry adding v's fields, fn being the spread function.
	spread              func(fn, v string) string
	str                 func(string) string // a string literal
	rawStr              func(string) string // CUE source, which may span lines
	null                string
	boolLit             func(bool) string
	objOpen             string
	objClose            string
	kv                  func(k, v string) string
	listOpen, listClose string
	key                 func(string) string // a plain field's key
	ref                 func(l lang, r gRef) string
	call                func(fn string, args ...string) string
	method              func(recv, m string) string
	names               map[string]string   // helper names
	computed            func(string) string // a key from a helper, in an object
	builder             func(l lang, p gParam) string
	comment             string              // a line comment's start
	num                 func(string) string // a number literal, when it is not written as JSON writes it
	bound               func(c gCall, ind string) string
	// types names the SDK's CUE types: string, int, bool, number, list and
	// enum, a type with its default, and a definition package schema.
	types   map[string]string
	schema  func(name string) string
	withDef func(t, def string) string
	// use records a name the code uses, for its imports.
	use func(name string) string
	// locs is the let and for variables the code reads, written as
	// localToken until declareLocals names them.
	locs map[string]bool
	// std is a standard library function's name; stds records the
	// packages the code uses.
	std  func(p *stdPkg, fn string) string
	stds map[string]bool
	// fmt is a string with values interpolated, from its parts and args.
	fmt func(parts, args []string) string
	// kindFunc is a kind's constructor; kinds records those the code uses.
	kindFunc func(k kubeKind) string
	// attrName is an attribute helper as spelled, from its Go name; attrs
	// records those the code uses.
	attrName func(helper string) string
	attrs    map[string]bool
	kinds    map[string]bool
	// typed are the Kubernetes kinds whose readers the definition reads through.
	typed map[string]bool
	// label is the SDK's name for an OAM label key, by its name in pkg/oam.
	label func(name string) string
}

var identRE = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

func (l lang) node(n gNode, ind string) string {
	in := ind + "\t"
	switch x := n.(type) {
	case gCode:
		return x.code
	case gLit:
		switch v := x.v.(type) {
		case nil:
			return l.null
		case string:
			return l.str(v)
		case bool:
			return l.boolLit(v)
		case json.Number:
			if whole, ok := wholeFloat(v.String()); ok && l.names["float"] != "" {
				return l.call(l.used(l.names["float"]), whole)
			}
			if l.num != nil {
				return l.num(v.String())
			}
			return v.String()
		}
	case gRaw:
		l.needsCUE(x.src)
		return l.call(l.names["cue"], l.rawStr(x.src))
	case gRef:
		return l.ref(l, x)
	case gOp:
		args := make([]string, len(x.args))
		for i, a := range x.args {
			args[i] = l.node(a, ind)
		}
		if x.op == "isSet" || x.op == "isUnset" {
			return l.method(args[0], l.names[x.op])
		}
		return l.call(l.used(l.names[x.op]), args...)
	case gAll:
		if o, ok := mergeObjects(x.items); ok {
			return l.node(o, ind)
		}
		items := withFirst(x.items)
		if c, ok := x.items[0].(gCall); ok && items == nil && l.readResults && callsAction(c) {
			return l.callAction(c, x.items[1:], ind)
		}
		args := make([]string, len(items))
		for i, a := range items {
			args[i] = l.node(a, ind)
		}
		if items == nil {
			for _, a := range x.items {
				args = append(args, l.node(a, ind))
			}
			return l.call(l.names["all"], args...)
		}
		if l.withChain {
			out := args[0]
			for _, a := range args[1:] {
				out = l.method(out, l.names["with"]+"("+a+")")
			}
			return out
		}
		return l.method(args[0], l.names["with"]+"("+strings.Join(args[1:], ", ")+")")
	case gList:
		if len(x.items) == 0 {
			return l.listOpen + l.listClose
		}
		var b strings.Builder
		b.WriteString(l.listOpen + "\n")
		for _, it := range x.items {
			b.WriteString(in + l.node(it, in) + ",\n")
		}
		b.WriteString(ind + l.listClose)
		return b.String()
	case gCall:
		return l.bound(x, ind)
	case gType:
		t := l.schemaType(x.typ)
		if x.def != nil {
			t = l.withDef(t, l.node(x.def, ind))
		}
		return t
	case gSchema:
		return l.used(l.schema(x.name))
	case gTypeOp:
		return l.typeOp(x, ind)
	case gMapOf:
		// The value is the callback's, given each field's name.
		l.loopVars[x.alias]++
		param := l.local(x.alias)
		body := l.node(x.value, ind+"\t")
		l.loopVars[x.alias]--
		t := l.call(l.used(l.names["mapTypeOf"]), l.lambda([]string{param}, body, ind))
		if x.keys != nil {
			t = l.method(t, l.types["keys"]) + "(" + l.node(x.keys, ind) + ")"
		}
		return t
	case gFmt:
		args := make([]string, len(x.args))
		for i, a := range x.args {
			args[i] = l.node(a, ind)
		}
		if l.stds != nil {
			l.stds["$fmt"] = true
		}
		return l.fmt(x.parts, args)
	case gStd:
		p, _ := stdlibFunc(stdPath(x.pkg), x.fn)
		if l.stds != nil {
			l.stds[x.pkg] = true
		}
		args := make([]string, len(x.args))
		for i, a := range x.args {
			args[i] = l.node(a, ind)
		}
		return l.call(l.std(p, x.fn), args...)
	case gKube:
		fn := l.kindFunc(x.kind)
		if l.kinds != nil {
			l.kinds[fn] = true
		}
		return l.call(fn, l.node(x.rest, ind))
	case gLoop:
		return l.loop(x.clauses, x.body, x.obj, true, ind)
	case gObj:
		if len(x.fields) == 0 {
			return l.objOpen + l.objClose
		}
		var b strings.Builder
		b.WriteString(l.objOpen + "\n")
		for _, f := range x.fields {
			for _, line := range f.note {
				b.WriteString(strings.TrimRight(in+l.comment+" "+line, " \t") + "\n")
			}
			var k string
			v := l.node(f.val, in)
			for i := len(f.attrs) - 1; i >= 0; i-- {
				v = l.attr(f.attrs[i], v, in)
			}
			if len(f.doc) > 0 && f.kind == fPlain {
				v = l.marked(v, f.doc)
			}
			switch f.kind {
			case fPlain:
				k = l.fieldKey(f.key)
			case fLet:
				k = l.computed(l.call(l.names["let"], l.str(f.key)))
			case fKey:
				k = l.computed(l.call(l.used(l.names["key"]), l.node(f.cond, in)))
			case fEmbed:
				b.WriteString(in + l.spread(l.used(l.names["spread"]), v) + ",\n")
				continue
			default:
				k = l.computed(l.clauseKey(f, in))
			}
			b.WriteString(in + l.kv(k, v) + ",\n")
		}
		b.WriteString(ind + l.objClose)
		return b.String()
	case gParams:
		var b strings.Builder
		b.WriteString(l.objOpen + "\n")
		for _, p := range x.params {
			var v string
			switch {
			case p.raw == "":
				v = l.builder(l, p)
			case p.node != nil:
				v = l.node(p.node, in)
			default:
				l.needsCUE(p.raw)
				v = l.call(l.names["rawParam"], l.rawStr(p.raw))
			}
			b.WriteString(in + l.kv(l.str(p.name), v) + ",\n")
		}
		b.WriteString(ind + l.objClose)
		return l.call(l.names["decl"], b.String())
	}
	panic(fmt.Sprintf("unexpected %T", n))
}

// fieldName is a field's name as a value: a string, or the SDK's call
// marking it optional (name?) or required (name!).
func (l lang) fieldName(key string) string {
	if base, ok := strings.CutSuffix(key, "?"); ok && base != "" {
		return l.call(l.used(l.names["optional"]), l.str(base))
	}
	if base, ok := strings.CutSuffix(key, "!"); ok && base != "" {
		return l.call(l.used(l.names["required"]), l.str(base))
	}
	return l.str(key)
}

// fieldKey is a plain field's key: its name, an OAM label's SDK name, or
// its name marked optional or required.
func (l lang) fieldKey(key string) string {
	if n, ok := oamLabels[key]; ok {
		return l.computed(l.used(l.label(n)))
	}
	if declared(key) {
		return l.computed(l.local(key))
	}
	if name := l.fieldName(key); name != l.str(key) {
		return l.computed(name)
	}
	return l.key(key)
}

// markerFuncs are the SDK's names for the markers a field's doc carries,
// by the marker's name; a marker with no value takes no argument.
var markerFuncs = map[string]string{"usage": "usage", "patchKey": "patchKey", "patchStrategy": "patchStrategy",
	"sensitive": "sensitive"}

// marked is v with a field's markers and comments, as the SDK's methods:
// +usage=text is marked(v).usage(text); lines of text are one comment.
func (l lang) marked(v string, ms []string) string {
	out := l.call(l.used(l.names["marked"]), v)
	var text []string
	flush := func() {
		if len(text) > 0 {
			out = l.method(out, l.markMethod("comment")+"("+l.str(strings.Join(text, "\n"))+")")
			text = nil
		}
	}
	for _, m := range ms {
		name, val, hasVal := strings.Cut(strings.TrimPrefix(strings.TrimSpace(m), "+"), "=")
		fn, ok := markerFuncs[name]
		if !strings.HasPrefix(strings.TrimSpace(m), "+") || !ok {
			text = append(text, m)
			continue
		}
		flush()
		arg := ""
		if hasVal {
			arg = l.str(val)
		}
		out = l.method(out, l.markMethod(fn)+"("+arg+")")
	}
	flush()
	return out
}

// oamLabels are the label keys KubeVela sets, by their names in pkg/oam.
var oamLabels = map[string]string{"app.oam.dev/name": "LabelAppName", "app.oam.dev/component": "LabelAppComponent",
	"app.oam.dev/revision": "LabelAppComponentRevision", "app.oam.dev/namespace": "LabelAppNamespace"}

// screaming is name in SCREAMING_SNAKE_CASE.
func screaming(name string) string { return strings.ToUpper(pySnake(name)) }

// schemaType is the SDK's spelling of a type builder reads as its own, or
// of a sized number.
func (l lang) schemaType(t string) string {
	if slices.Contains(sizedTypes, t) {
		return l.used(l.types[t])
	}
	kind, args := builder(t)
	switch kind {
	case "list":
		return l.call(l.used(l.types["list"]), l.used(l.types[args[0]]))
	case "enum":
		q := make([]string, len(args))
		for i, a := range args {
			q[i] = l.str(a)
		}
		return l.call(l.used(l.types["enum"]), q...)
	}
	return l.used(l.types[kind])
}

// attr is v with the attribute a on its field: a's helper, or the generic
// attribute with a's text.
func (l lang) attr(a gAttr, v, ind string) string {
	if a.helper == "" {
		return l.call(l.used(l.names["attribute"]), l.str(a.text), v)
	}
	name := l.attrName(a.helper)
	if l.attrs != nil {
		l.attrs[name] = true
	}
	args := make([]string, 0, len(a.args)+1)
	for _, x := range a.args {
		args = append(args, l.node(x, ind))
	}
	return l.call(name, append(args, v)...)
}

// typeOp is a type built from others, in l's spelling.
func (l lang) typeOp(x gTypeOp, ind string) string {
	args := make([]string, len(x.args))
	for i, a := range x.args {
		args[i] = l.node(a, ind)
	}
	var t string
	switch x.op {
	case "any", "object":
		t = l.used(l.types[x.op])
	case "list", "map", "oneOf", "closed":
		t = l.call(l.used(l.types[x.op]), args...)
	case "open":
		t = l.call(l.used(l.names["open"]), args...)
	case "rest":
		t = l.used(l.names["rest"])
	default:
		t = l.method(args[0], l.types[x.op]) + "(" + l.node(x.lit, ind) + ")"
	}
	if x.def != nil {
		t = l.withDef(t, l.node(x.def, ind))
	}
	return t
}

// typeMethods are the methods on a type taking one value, as Go spells them:
// the constraints, and Keys on a map.
var typeMethods = []string{"Matches", "NotMatches", "Min", "Max", "Above", "Below", "NotEqual", "Keys"}

// withTypeOps is types with the names typeOp reads: each of ops (any,
// object, list, map, oneOf, closed) as spelled, and the constraint methods
// by case.
func withTypeOps(types map[string]string, ops [6]string, method func(string) string) map[string]string {
	for i, op := range []string{"any", "object", "list", "map", "oneOf", "closed"} {
		types[op] = ops[i]
	}
	// Each sized number is spelled as int is, with its own name: IntType,
	// Int64Type; int_type, int64_type.
	for _, s := range sizedTypes {
		if base := types["int"]; strings.Contains(base, "Int") {
			types[s] = strings.Replace(base, "Int", strings.ToUpper(s[:1])+s[1:], 1)
		} else {
			types[s] = strings.Replace(base, "int", s, 1)
		}
	}
	for _, m := range typeMethods {
		types[strings.ToLower(m[:1])+m[1:]] = method(m)
	}
	return types
}

// local is the variable name, as a token declareLocals replaces.
func (l lang) local(name string) string {
	if l.loopVars[name] > 0 {
		// A loop's variable is its callback's parameter, never declared.
		name = "@" + name
	}
	l.locs[name] = true
	return "\x00" + name + "\x00"
}

var localToken = regexp.MustCompile("\x00([^\x00]+)\x00")

// lowerCamel is name with its leading capitals lower case, an acronym's as
// one word: HTTPGet is httpGet, PodParams podParams.
func lowerCamel(name string) string {
	r := []rune(name)
	n := 0
	for n < len(r) && unicode.IsUpper(r[n]) {
		n++
	}
	if n > 1 && n < len(r) {
		n-- // the last capital starts the next word
	}
	for i := 0; i < n; i++ {
		r[i] = unicode.ToLower(r[i])
	}
	return string(r)
}

// declared is whether key is a definition (#name) or a hidden field
// (_name), which the code declares and keys by its variable.
func declared(key string) bool {
	return len(key) > 1 && (key[0] == '#' || key[0] == '_') && identRE.MatchString(key[1:])
}

// localKind is how the code declares the name n, and the name it declares:
// def for a definition, hidden for a hidden field, local for anything else.
func localKind(n string) (kind, name string) {
	switch {
	case !declared(n):
		return "local", n
	case n[0] == '#':
		return "def", n[1:]
	}
	return "hidden", n[1:]
}

// declareLocals names each variable code reads, after its CUE name: its
// first letter lower case, a definition's # and a hidden field's _ dropped, and _
// added where the name is taken, by a keyword, a name the code uses or
// another variable. decl is one variable's declaration, by its kind.
func declareLocals(code string, locs, taken map[string]bool, decl func(ident, kind, name string) string) (string, string) {
	idents := map[string]string{}
	used := map[string]bool{}
	var b strings.Builder
	for _, n := range sortedSet(locs) {
		param, isParam := strings.CutPrefix(n, "@")
		kind, name := localKind(n)
		if isParam {
			name = param
		}
		id := strings.ReplaceAll(name, "$", "_")
		id = lowerCamel(id)
		for taken[id] || used[id] {
			id += "_"
		}
		idents[n], used[id] = id, true
		if !isParam {
			b.WriteString(decl(id, kind, name))
		}
	}
	return localToken.ReplaceAllStringFunc(code, func(m string) string { return idents[strings.Trim(m, "\x00")] }), b.String()
}

// taken is the names a variable cannot have in l's code: keywords, and the
// SDK's own names the code may use.
func (l lang) taken(more ...map[string]bool) map[string]bool {
	out := map[string]bool{"p": true, "ctx": true, "local": true, "t": true}
	for _, m := range []map[string]string{l.names, l.types} {
		for _, n := range m {
			out[strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(n, "sdk."), "()"), "!")] = true
		}
	}
	for _, m := range more {
		for n := range m {
			out[n] = true
		}
	}
	return out
}

// needsCUE notes src, CUE the code would write as is.
func (l lang) needsCUE(src string) {
	if l.cue != nil {
		*l.cue = append(*l.cue, strings.TrimSpace(src))
	}
}

func (l lang) used(name string) string {
	if l.use != nil {
		return l.use(name)
	}
	return name
}

func (l lang) clauseKey(f gField, ind string) string {
	return l.call(l.names["if"], l.node(f.cond, ind))
}

// loop writes the clauses from cls on, then body: the first for a ListFor
// or ObjFor, each for after it a ThenFor, an if OnlyIf and a let LetIn, each
// taking the clauses after it in a callback.
func (l lang) loop(cls []gClause, body gNode, obj, first bool, ind string) string {
	if len(cls) == 0 {
		return l.node(body, ind)
	}
	cl := cls[0]
	if cl.kind == "if" {
		return l.call(l.used(l.names["onlyIf"]), l.node(cl.src, ind), l.loop(cls[1:], body, obj, first, ind))
	}
	src := l.node(cl.src, ind)
	params := make([]string, len(cl.vars))
	for i, v := range cl.vars {
		l.loopVars[v]++
		params[i] = l.local(v)
	}
	inner := l.loop(cls[1:], body, obj, first && cl.kind == "let", ind+"\t")
	for _, v := range cl.vars {
		l.loopVars[v]--
	}
	fn := "letIn"
	if cl.kind == "for" {
		switch {
		case !first:
			fn = "thenFor"
		case obj:
			fn = "objFor"
		default:
			fn = "listFor"
		}
		if len(cl.vars) == 2 {
			fn += "KV"
		}
	}
	return l.call(l.used(l.names[fn]), src, l.lambda(params, inner, ind))
}

// helpers writes a definition's helpers as code: built like the spec, or CUE as is.
func (l lang) helpers(n gNode, ind string) string {
	if r, ok := n.(gRaw); ok {
		l.needsCUE(r.src)
		return l.rawStr(r.src)
	}
	return l.node(n, ind)
}

// modifiers are a parameter's builder calls after its type, in each SDK's
// spelling of them. uiSlice passes ui's hints as one slice, as Rust takes
// them, rather than one argument each.
func modifiers(p gParam, l lang, describe, def, defCue, optional, short, hidden, immutable, final, removed, ui string, uiSlice bool) string {
	var b strings.Builder
	if p.desc != "" {
		b.WriteString(l.method("", describe) + "(" + l.str(p.desc) + ")")
	}
	if p.def != nil {
		if lit, ok := p.def.(gLit); ok && def != "" {
			b.WriteString(l.method("", def) + "(" + l.node(lit, "") + ")")
		} else if _, isLit := p.def.(gLit); !isLit && !isRaw(p.def) {
			b.WriteString(l.method("", l.names["defaultFrom"]) + "(" + l.node(p.def, "") + ")")
		} else if defCue != "" {
			l.needsCUE(p.defSrc)
			b.WriteString(l.method("", defCue) + "(" + l.str(p.defSrc) + ")")
		} else {
			l.needsCUE(p.defSrc)
			b.WriteString(l.method("", def) + "(" + l.call(l.names["cue"], l.str(p.defSrc)) + ")")
		}
	}
	if p.optional {
		b.WriteString(l.method("", optional) + "()")
	}
	if p.short != "" {
		b.WriteString(l.method("", short) + "(" + l.str(p.short) + ")")
	}
	for _, f := range []struct {
		on   bool
		name string
	}{{p.hidden, hidden}, {p.immutable, immutable}, {p.final, final}} {
		if f.on {
			b.WriteString(l.method("", f.name) + "()")
		}
	}
	if len(p.ui) > 0 {
		hints := make([]string, len(p.ui))
		for i, h := range p.ui {
			hints[i] = l.str(h)
		}
		args := strings.Join(hints, ", ")
		if uiSlice {
			args = "&[" + args + "]"
		}
		b.WriteString(l.method("", ui) + "(" + args + ")")
	}
	if p.removed != "" {
		b.WriteString(l.method("", removed) + "(" + l.str(p.removed) + ")")
	}
	return b.String()
}

func jsString(s string) string {
	bs, _ := json.Marshal(s)
	return string(bs)
}

// ---- TypeScript

var tsLang = lang{
	num:      jsNumber,
	comment:  "//",
	str:      jsString,
	null:     "null",
	boolLit:  strconv.FormatBool,
	objOpen:  "{",
	objClose: "}",
	listOpen: "[", listClose: "]",
	kv: func(k, v string) string { return k + ": " + v },
	key: func(k string) string {
		if identRE.MatchString(k) {
			return k
		}
		return jsString(k)
	},
	call:   func(fn string, args ...string) string { return fn + "(" + strings.Join(args, ", ") + ")" },
	method: func(recv, m string) string { return recv + "." + m },
	names: map[string]string{"cue": "cue", "float": "float", "satisfies": "satisfies", "unifies": "unifies", "attribute": "attribute", "mapTypeOf": "mapTypeOf", "isSet": "isSet()", "isUnset": "isUnset()", "eq": "eq", "ne": "ne", "not": "not", "and": "and", "or": "or",
		"all": "all", "with": "with", "marked": "marked", "let": "Let", "if": "If", "rawParam": "rawParam", "decl": "decl", "orElse": "orElse", "optional": "optional", "required": "required",
		"markers": "markers", "usage": "usage", "patchKey": "patchKey", "patchStrategy": "patchStrategy", "sensitive": "sensitive", "defaultFrom": "default",
		"intDiv": "intDiv", "intMod": "intMod", "intQuo": "intQuo", "intRem": "intRem", "slice": "slice", "sliceFrom": "sliceFrom", "sliceTo": "sliceTo", "bottom": "bottom", "bytes": "bytes", "add": "add", "sub": "sub", "mul": "mul", "div": "div", "neg": "neg", "gt": "gt", "ge": "ge", "lt": "lt", "le": "le", "matches": "matches", "notMatches": "notMatches", "len": "len", "fail": "fail", "at": "at", "listFor": "listFor", "listForKV": "listForKV", "objFor": "objFor", "objForKV": "objForKV", "thenFor": "thenFor", "thenForKV": "thenForKV", "onlyIf": "onlyIf", "letIn": "letIn",
		"firstOf": "firstOf", "rest": "rest", "field": "field", "key": "key", "spread": "spread", "open": "open", "result": "result", "resultHidden": "hidden", "returns": "returns()", "callWith": "callWith"},
	computed: func(k string) string { return "[" + k + "]" },
	types: withTypeOps(map[string]string{"string": "stringType", "int": "intType", "bool": "boolType", "number": "numberType",
		"enum": "enumType"}, [6]string{"anyType", "objectType", "listType", "mapType", "oneOf", "closed"}, lowerFirst),
	schema:   func(n string) string { return strings.ToLower(n[:1]) + n[1:] + "Schema" },
	withDef:  func(t, d string) string { return t + ".default(" + d + ")" },
	kindFunc: func(k kubeKind) string { return kindFunc(k, false) },
	attrName: lowerCamel,
	label:    func(n string) string { return strings.ToLower(n[:1]) + n[1:] },
}

func init() {
	tsLang.ref = func(l lang, r gRef) string { return refPath(l, r, "p", "ctx", tsLang.key, false) }
	tsLang.readResults = true
	tsLang.field = func(base, name string) string { return tsSel(base, name) }
	tsLang.tail = func(base string, keys []string, _ bool) string {
		q := make([]string, len(keys))
		for i, k := range keys {
			q[i] = jsString(k)
		}
		return base + ".get(" + strings.Join(q, ", ") + ")"
	}
	tsLang.rawStr = func(s string) string {
		if strings.Contains(s, "\n") && !strings.ContainsAny(s, "`") && !strings.Contains(s, "${") {
			return "String.raw`" + s + "`"
		}
		return jsString(s)
	}

	tsLang.method = func(recv, m string) string {
		return recv + "." + m
	}
	tsLang.builder = func(l lang, p gParam) string {
		kind, args := builder(p.typ)
		var t string
		switch kind {
		case "enum":
			q := make([]string, len(args))
			for i, a := range args {
				q[i] = jsString(a)
			}
			t = "t.enum(" + strings.Join(q, ", ") + ")"
		case "list":
			t = "t.list(t." + args[0] + "())"
		case "cue":
			t = "t.cue(" + tsLang.rawStr(args[0]) + ")"
			if p.typNode != nil {
				t = l.call(l.used("paramOf"), l.node(p.typNode, ""))
			}
		default:
			t = "t." + kind + "()"
		}
		return t + modifiers(p, l, "describe", "default", "", "optional", "short", "hidden", "immutable", "final", "removed", "ui", false)
	}
}

// refPath writes a read of params or context: p.name.field, or by index for
// a name that is not an identifier.
// tsRefMethods are what a TypeScript reference has; a field of the same name
// is read by index.
var tsRefMethods = map[string]bool{"default": true, "eq": true, "ne": true, "gt": true, "ge": true, "lt": true,
	"le": true, "and": true, "or": true, "not": true, "isSet": true, "isUnset": true, "with": true, "map": true, "returns": true, "get": true}

func refPath(l lang, r gRef, params, ctx string, key func(string) string, pyItems bool) string {
	sel := func(base, k string) string {
		if key(k) == k && !pyItems && !tsRefMethods[k] {
			return base + "." + k
		}
		if pyItems && identRE.MatchString(k) && !strings.Contains(k, "$") && !pyReserved[k] && !pyRefMethods[k] && !strings.HasPrefix(k, "_") {
			return base + "." + k
		}
		return base + "[" + jsString(k) + "]"
	}
	var out string
	switch r.root {
	case "params":
		out = sel(params, r.name)
	case "local":
		out = l.local(r.name)
		if s, ok := l.readResult(out, l.results[r.name], r.path); ok {
			return s
		}
	default:
		out = ctx
	}
	for _, p := range r.path {
		out = sel(out, p)
	}
	return out
}

// tsSel reads the field k of base in TypeScript.
func tsSel(base, k string) string {
	if tsLang.key(k) == k && !tsRefMethods[k] {
		return base + "." + k
	}
	return base + "[" + jsString(k) + "]"
}

func emitTS(d *sdkDef) (string, error) {
	l := tsLang
	l.locs = map[string]bool{}
	l.results = actionResults(d)
	l.loopVars = map[string]int{}
	l.kinds = map[string]bool{}
	l.attrs = map[string]bool{}
	l.typed = map[string]bool{}
	l.stds = map[string]bool{}
	used := map[string]bool{}
	names := map[string]bool{}
	l.use = func(n string) string { names[n] = true; return n }
	local := map[string]bool{}
	l.bound = func(c gCall, ind string) string {
		if d.local[c.path] {
			local[c.path] = true
		} else {
			used[tsNamespace(c.path)] = true
		}
		return tsBound(l, c, ind)
	}
	s, err := splitRole(d)
	if err != nil {
		return "", err
	}
	fn := "define" + strings.TrimSuffix(s.role.name, "Definition")
	var b strings.Builder
	b.WriteString("console.log(" + fn + "({\n")
	b.WriteString(roleLiteral(l, d, s, "\t", func(k, v string) string { return k + ": " + v + "," }, tsKey,
		func(xs []string) string { return "[" + strings.Join(xs, ", ") + "]" }, func(xs []string) string { return "[" + strings.Join(xs, ", ") + "]" }))
	b.WriteString("}));\n")
	for n := range l.locs {
		if !strings.HasPrefix(n, "@") {
			kind, _ := localKind(n)
			names[kind] = true
		}
	}
	std := stdNames(l.stds, func(n string) string { return n })
	if l.stds["$fmt"] {
		names["fmt"] = true
	}
	imports := tsImports(names, b.String())
	importSet := map[string]bool{}
	for _, n := range imports {
		importSet[n] = true
	}
	body, decls := declareLocals(b.String(), l.locs, l.taken(words(tsKeywords), importSet, used, localNamespaces(local), l.kinds, l.attrs, setOf(std), map[string]bool{fn: true}),
		func(id, kind, n string) string {
			if action, method, ok := l.resultOf(kind, n); ok {
				return "const " + id + " = " + l.method(action, method+"("+jsString(n)+")") + ";\n"
			}
			return "const " + id + " = " + kind + "(" + jsString(n) + ");\n"
		})
	// Indented with tabs: a tab inside CUE as is may be part of a description.
	head := "// " + d.name + ", generated from its CUE by structured.GenerateSDK.\n" +
		"import { " + strings.Join(imports, ", ") + " } from \"../../ts/typed\";\n" +
		"import { " + fn + " } from \"../../ts/roles\";\n"
	if len(l.kinds) > 0 {
		head += "import { " + strings.Join(sortedSet(l.kinds), ", ") + " } from \"../../ts/kinds\";\n"
	}
	if len(l.attrs) > 0 {
		head += "import { " + strings.Join(sortedSet(l.attrs), ", ") + " } from \"../../ts/attributes\";\n"
	}
	if len(std) > 0 {
		head += "import { " + strings.Join(std, ", ") + " } from \"../../ts/stdlib\";\n"
	}
	if len(l.typed) > 0 {
		head += "import type { " + strings.Join(sortedSet(l.typed), ", ") + " } from \"../../ts/k8s\";\n"
	}
	if len(used) > 0 {
		head += "import { " + strings.Join(sortedSet(used), ", ") + " } from \"../../ts/" + sdkModule[d.set] + "\";\n"
	}
	for _, path := range sortedSet(local) {
		head += "import { " + tsNamespace(path) + " } from \"./" + localModule(path) + "\";\n"
	}
	return head + "\nconst p = paramRefs();\nconst ctx = context();\n" + decls + "\n" + body, nil
}

// tsImports are the typed module's names a port uses: paramRefs and
// context, which every port declares, those of the common ones code calls,
// and the types, schemas and operators it uses.
func tsImports(used map[string]bool, code string) []string {
	names := map[string]bool{"context": true, "paramRefs": true}
	code = tsCodeOnly(code)
	for _, n := range []string{"all", "and", "call", "cue", "decl", "eq", "If", "Let",
		"ne", "not", "or", "rawParam", "t"} {
		if regexp.MustCompile(`(^|[^.\w$])` + n + `[(.]`).MatchString(code) {
			names[n] = true
		}
	}
	for n := range used {
		names[n] = true
	}
	out := sortedSet(names)
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i]) < strings.ToLower(out[j]) })
	return out
}

// tsCodeOnly is TypeScript source with its comments and string literals
// blanked, so a name is found only where the code uses it.
func tsCodeOnly(src string) string {
	var b strings.Builder
	for i := 0; i < len(src); i++ {
		c := src[i]
		switch {
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			for i < len(src) && src[i] != '\n' {
				i++
			}
			b.WriteByte('\n')
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return b.String()
			}
			i += end + 3
			b.WriteByte(' ')
		case c == '"' || c == '\'' || c == '`':
			for i++; i < len(src) && src[i] != c; i++ {
				if src[i] == '\\' {
					i++
				}
			}
			b.WriteString(`""`)
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

const tsKeywords = `break case catch class const continue debugger default delete do else enum export extends false finally
for function if import in instanceof new null return super switch this throw true try typeof var void while with yield let
static implements interface package private protected public await arguments eval undefined NaN Infinity`

func words(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(s) {
		out[w] = true
	}
	return out
}

func sortedSet(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---- Python

var pyReserved = map[string]bool{"False": true, "None": true, "True": true, "and": true, "as": true, "assert": true,
	"async": true, "await": true, "break": true, "class": true, "continue": true, "def": true, "del": true, "elif": true,
	"else": true, "except": true, "finally": true, "for": true, "from": true, "global": true, "if": true, "import": true,
	"in": true, "is": true, "lambda": true, "nonlocal": true, "not": true, "or": true, "pass": true, "raise": true,
	"return": true, "try": true, "while": true, "with": true, "yield": true,
	// a reference's own methods
	"default": true, "eq": true, "ne": true, "is_set": true, "gt": true, "ge": true, "lt": true, "le": true,
	"and_": true, "or_": true, "not_": true, "cue": true}

var pyLang = lang{
	comment: "#",
	str:     jsString,
	null:    "NULL",
	boolLit: func(b bool) string {
		if b {
			return "True"
		}
		return "False"
	},
	objOpen:  "{",
	objClose: "}",
	listOpen: "[", listClose: "]",
	kv:     func(k, v string) string { return k + ": " + v },
	key:    jsString,
	call:   func(fn string, args ...string) string { return fn + "(" + strings.Join(args, ", ") + ")" },
	method: func(recv, m string) string { return recv + "." + m },
	names: map[string]string{"cue": "cue", "satisfies": "satisfies", "unifies": "unifies", "attribute": "attribute", "mapTypeOf": "map_type_of", "isSet": "is_set()", "isUnset": "is_unset()", "eq": "eq", "ne": "ne", "not": "not_", "and": "and_", "or": "or_",
		"all": "all_of", "with": "with_", "marked": "marked", "let": "Let", "if": "If", "rawParam": "raw_param", "decl": "decl", "orElse": "or_else", "optional": "optional", "required": "required",
		"markers": "markers", "usage": "usage", "patchKey": "patch_key", "patchStrategy": "patch_strategy", "sensitive": "sensitive", "defaultFrom": "default",
		"intDiv": "int_div", "intMod": "int_mod", "intQuo": "int_quo", "intRem": "int_rem", "slice": "slice_", "sliceFrom": "slice_from", "sliceTo": "slice_to", "bottom": "bottom", "bytes": "bytes_", "add": "add", "sub": "sub", "mul": "mul", "div": "div", "neg": "neg", "gt": "gt", "ge": "ge", "lt": "lt", "le": "le", "matches": "matches", "notMatches": "not_matches", "len": "len_", "fail": "fail", "at": "at", "listFor": "list_for", "listForKV": "list_for_kv", "objFor": "obj_for", "objForKV": "obj_for_kv", "thenFor": "then_for", "thenForKV": "then_for_kv", "onlyIf": "only_if", "letIn": "let_in",
		"firstOf": "first_of", "rest": "rest", "field": "field", "key": "key", "spread": "spread", "open": "open_", "result": "result", "resultHidden": "hidden", "returns": "returns()", "callWith": "call_with"},
	computed: func(k string) string { return k },
	types: withTypeOps(map[string]string{"string": "string_type", "int": "int_type", "bool": "bool_type", "number": "number_type",
		"enum": "enum_type"}, [6]string{"any_type", "object_type", "list_type", "map_type", "one_of", "closed"}, pySnake),
	schema:   func(n string) string { return pySnake(n) + "_schema" },
	withDef:  func(t, d string) string { return t + ".default(" + d + ")" },
	kindFunc: func(k kubeKind) string { return kindFunc(k, true) },
	attrName: func(h string) string { return pySnake(lowerCamel(h)) },
	label:    screaming,
}

func init() {
	pyLang.ref = func(l lang, r gRef) string { return refPath(l, r, "p", "ctx", jsString, true) }
	pyLang.readResults = true
	pyLang.field = func(base, name string) string {
		prop := pyName(name)
		if pyRefMethods[prop] {
			prop += "_"
		}
		return base + "." + prop
	}
	pyLang.tail = func(base string, keys []string, _ bool) string {
		q := make([]string, len(keys))
		for i, k := range keys {
			q[i] = jsString(k)
		}
		return base + ".get(" + strings.Join(q, ", ") + ")"
	}
	pyLang.rawStr = func(s string) string {
		if strings.Contains(s, "\n") && !strings.Contains(s, "'''") && !strings.HasSuffix(s, "\\") && !strings.HasSuffix(s, "'") {
			return "r'''" + s + "'''"
		}
		return jsString(s)
	}

	pyLang.builder = func(l lang, p gParam) string {
		kind, args := builder(p.typ)
		names := map[string]string{"string": "string", "int": "integer", "bool": "boolean", "number": "number"}
		var t string
		switch kind {
		case "enum":
			q := make([]string, len(args))
			for i, a := range args {
				q[i] = jsString(a)
			}
			t = "enum(" + strings.Join(q, ", ") + ")"
		case "list":
			t = "list_of(" + names[args[0]] + "())"
		case "cue":
			t = "cue_type(" + pyLang.rawStr(args[0]) + ")"
			if p.typNode != nil {
				t = l.call(l.used("param_of"), l.node(p.typNode, ""))
			}
		default:
			t = names[kind] + "()"
		}
		return t + modifiers(p, l, "describe", "default", "", "optional", "short", "hidden", "immutable", "final", "removed", "ui", false)
	}
}

// pyImports are the define module's names a port uses: context and
// param_refs, which every port declares, those of the common ones code
// calls, and the types, schemas and operators it uses.
func pyImports(used map[string]bool, code string) []string {
	code = uncommented(code, "#")
	names := map[string]bool{"context": true, "param_refs": true}
	for _, n := range []string{"NULL", "If", "Let", "all_of", "and_", "call", "cue", "decl", "eq", "ne", "not_", "or_",
		"raw_param"} {
		if regexp.MustCompile(`\b` + n + `\b`).MatchString(code) {
			names[n] = true
		}
	}
	for n := range used {
		names[n] = true
	}
	return sortedSet(names)
}

// uncommented is code without its comments, each a whole line starting
// with mark.
func uncommented(code, mark string) string {
	lines := strings.Split(code, "\n")
	out := lines[:0]
	for _, line := range lines {
		if !strings.HasPrefix(strings.TrimSpace(line), mark) {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

// pyImport is from mod import names, wrapped as isort wraps it.
func pyImport(mod string, names []string) string {
	head := "from " + mod + " import ("
	pad := strings.Repeat(" ", len(head))
	var b strings.Builder
	line := head
	for i, n := range names {
		item := n
		if i < len(names)-1 {
			item += ","
		} else {
			item += ")"
		}
		if line != head && line != pad && len(line)+1+len(item) > 120 {
			b.WriteString(strings.TrimRight(line, " ") + "\n")
			line = pad
		}
		if line != head && line != pad {
			line += " "
		}
		line += item
	}
	return b.String() + line + "\n"
}

func emitPy(d *sdkDef) (string, error) {
	l := pyLang
	l.locs = map[string]bool{}
	l.results = actionResults(d)
	l.loopVars = map[string]int{}
	l.kinds = map[string]bool{}
	l.attrs = map[string]bool{}
	l.typed = map[string]bool{}
	l.stds = map[string]bool{}
	used := map[string]bool{}
	names := map[string]bool{}
	l.use = func(n string) string { names[n] = true; return n }
	local := map[string]map[string]bool{}
	l.bound = func(c gCall, ind string) string {
		return pyBound(l, c, ind, func(name string) {
			if !d.local[c.path] {
				used[name] = true
				return
			}
			if local[c.path] == nil {
				local[c.path] = map[string]bool{}
			}
			local[c.path][name] = true
		})
	}
	s, err := splitRole(d)
	if err != nil {
		return "", err
	}
	fn := "define_" + pySnake(strings.TrimSuffix(s.role.name, "Definition"))
	var b strings.Builder
	b.WriteString("print(" + fn + "(\n")
	lit := roleLiteral(l, d, s, "\t", func(k, v string) string { return k + "=" + v + "," }, pyName,
		func(xs []string) string { return "[" + strings.Join(xs, ", ") + "]" }, func(xs []string) string { return "[" + strings.Join(xs, ", ") + "]" })
	// The name is positional; with is with_, as with is a keyword.
	lit = strings.Replace(lit, "\tname=", "\t", 1)
	lit = strings.Replace(lit, "\twith=", "\twith_=", 1)
	b.WriteString(lit + "))\n")
	for n := range l.locs {
		if !strings.HasPrefix(n, "@") {
			kind, _ := localKind(n)
			names[strings.Replace(kind, "def", "def_", 1)] = true
		}
	}
	imports := pyImports(names, b.String())
	var core []string
	for _, n := range []string{"boolean", "cue_type", "enum", "integer", "list_of", "number", "string"} {
		if regexp.MustCompile(`\b` + n + `\(`).MatchString(uncommented(b.String(), "#")) {
			core = append(core, n)
		}
	}
	if l.stds["$fmt"] {
		core = append(core, "fmt")
		sort.Strings(core)
	}
	std := stdNames(l.stds, stdlibPyName)
	taken := l.taken(pyReserved, words(strings.Join(core, " ")), used, localPyNames(local), l.kinds, l.attrs, setOf(std), map[string]bool{fn: true})
	for _, n := range imports {
		taken[n] = true
	}
	body, decls := declareLocals(b.String(), l.locs, taken, func(id, kind, n string) string {
		if action, method, ok := l.resultOf(kind, n); ok {
			return id + " = " + l.method(action, method+"("+jsString(n)+")") + "\n"
		}
		if kind == "def" {
			kind = "def_"
		}
		return id + " = " + kind + "(" + jsString(n) + ")\n"
	})
	head := `"""` + d.name + `, generated from its CUE by structured.GenerateSDK."""` + "\n"
	if len(core) > 0 {
		head += "from vela_definitions.core import " + strings.Join(core, ", ") + "\n"
	}
	head += pyImport("vela_definitions.define", imports) +
		"from vela_definitions.roles import " + fn + "\n"
	if len(l.kinds) > 0 {
		head += "from vela_definitions.kinds import " + strings.Join(sortedSet(l.kinds), ", ") + "\n"
	}
	if len(l.attrs) > 0 {
		head += "from vela_definitions.attributes import " + strings.Join(sortedSet(l.attrs), ", ") + "\n"
	}
	if len(std) > 0 {
		head += "from vela_definitions.stdlib import " + strings.Join(std, ", ") + "\n"
	}
	if len(l.typed) > 0 {
		var refs []string
		for _, k := range sortedSet(l.typed) {
			refs = append(refs, k+"Ref")
		}
		head += "from vela_definitions.k8s import " + strings.Join(refs, ", ") + "\n"
	}
	if len(used) > 0 {
		head += "from vela_definitions." + sdkModule[d.set] + " import " + strings.Join(sortedSet(used), ", ") + "\n"
	}
	for _, path := range slices.Sorted(maps.Keys(local)) {
		head += "from " + localModule(path) + " import " + strings.Join(sortedSet(local[path]), ", ") + "\n"
	}
	return head + "\np = param_refs()\nctx = context()\n" + decls + "\n" + body, nil
}

// ---- Go

var goLang = lang{
	comment:  "//",
	str:      strconv.Quote,
	null:     "nil",
	boolLit:  strconv.FormatBool,
	objOpen:  "sdk.Obj{",
	objClose: "}",
	listOpen: "sdk.Arr{", listClose: "}",
	kv:     func(k, v string) string { return "{" + k + ", " + v + "}" },
	key:    strconv.Quote,
	call:   func(fn string, args ...string) string { return fn + "(" + strings.Join(args, ", ") + ")" },
	method: func(recv, m string) string { return recv + "." + m },
	names: map[string]string{"cue": "sdk.Raw", "satisfies": "sdk.Satisfies", "unifies": "sdk.Unifies", "attribute": "sdk.Attribute", "mapTypeOf": "sdk.MapTypeOf", "isSet": "IsSet()", "isUnset": "IsUnset()", "eq": "sdk.Eq", "ne": "sdk.Ne", "not": "sdk.Not", "and": "sdk.And",
		"or": "sdk.Or", "all": "sdk.All", "with": "With", "marked": "sdk.Marked", "let": "sdk.Let", "if": "sdk.If", "rawParam": "sdk.RawParam", "decl": "sdk.Decl", "orElse": "sdk.OrElse", "optional": "sdk.Optional",
		"required": "sdk.Required", "markers": "sdk.Markers", "usage": "sdk.Usage", "patchKey": "sdk.PatchKey",
		"patchStrategy": "sdk.PatchStrategy", "sensitive": "sdk.Sensitive", "defaultFrom": "DefaultFrom", "intDiv": "sdk.IntDiv", "intMod": "sdk.IntMod", "intQuo": "sdk.IntQuo", "intRem": "sdk.IntRem", "slice": "sdk.Slice", "sliceFrom": "sdk.SliceFrom", "sliceTo": "sdk.SliceTo", "bottom": "sdk.Bottom", "bytes": "sdk.Bytes", "add": "sdk.Add", "sub": "sdk.Sub", "mul": "sdk.Mul", "div": "sdk.Div", "neg": "sdk.Neg", "gt": "sdk.Gt", "ge": "sdk.Ge", "lt": "sdk.Lt", "le": "sdk.Le", "matches": "sdk.Matches", "notMatches": "sdk.NotMatches", "len": "sdk.Len", "fail": "sdk.Fail", "at": "sdk.At", "listFor": "sdk.ListFor", "listForKV": "sdk.ListForKV", "objFor": "sdk.ObjFor", "objForKV": "sdk.ObjForKV", "thenFor": "sdk.ThenFor", "thenForKV": "sdk.ThenForKV", "onlyIf": "sdk.OnlyIf", "letIn": "sdk.LetIn",
		"firstOf": "sdk.FirstOf", "rest": "sdk.Rest", "field": "sdk.Field", "key": "sdk.Key", "spread": "sdk.Spread", "result": "Result", "resultHidden": "Hidden", "returns": "Returns()", "callWith": "CallWith", "open": "sdk.Open"},
	computed: func(k string) string { return k },
	types: withTypeOps(map[string]string{"string": "sdk.StringType", "int": "sdk.IntType", "bool": "sdk.BoolType", "number": "sdk.NumberType",
		"enum": "sdk.EnumType"}, [6]string{"sdk.AnyType", "sdk.ObjectType", "sdk.ListType", "sdk.MapType", "sdk.OneOf", "sdk.Closed"},
		func(m string) string { return m }),
	schema:   func(n string) string { return "sdk." + n + "Schema" },
	withDef:  func(t, d string) string { return t + ".Default(" + d + ")" },
	kindFunc: func(k kubeKind) string { return "sdk.New" + k.kind },
	attrName: func(h string) string { return "sdk." + h },
	label:    func(n string) string { return "sdk." + n },
}

func init() {
	goLang.rawStr = func(s string) string {
		if strings.Contains(s, "\n") && !strings.Contains(s, "`") {
			return "`" + s + "`"
		}
		return strconv.Quote(s)
	}
	goLang.ref = func(l lang, r gRef) string {
		var out string
		switch r.root {
		case "params":
			out = "sdk.P(" + strconv.Quote(r.name) + ")"
		case "local":
			out = l.local(r.name)
			if s, ok := l.readResult(out, l.results[r.name], r.path); ok {
				return s
			}
		default:
			out = "ctx"
		}
		if len(r.path) > 0 {
			keys := make([]string, len(r.path))
			for i, p := range r.path {
				keys[i] = strconv.Quote(p)
			}
			out += ".Get(" + strings.Join(keys, ", ") + ")"
		}
		return out
	}
	goLang.builder = func(l lang, p gParam) string {
		kind, args := builder(p.typ)
		names := map[string]string{"string": "String", "int": "Int", "bool": "Bool", "number": "Number"}
		var t string
		def := "Default"
		switch kind {
		case "enum":
			q := make([]string, len(args))
			for i, a := range args {
				q[i] = strconv.Quote(a)
			}
			t = "sdk.Enum(" + strings.Join(q, ", ") + ")"
		case "list":
			t = "sdk.ListOf(sdk." + names[args[0]] + "())"
			def = ""
		case "cue":
			if p.typNode != nil {
				t = "sdk.ParamOf(" + l.node(p.typNode, "\t\t") + ")"
			} else {
				l.needsCUE(args[0])
				t = "sdk.CueType(" + goLang.rawStr(args[0]) + ")"
			}
		default:
			t = "sdk." + names[kind] + "()"
		}
		// A literal of the parameter's Go type, or the default as CUE; a
		// ParamOf takes any value.
		lit, ok := p.def.(gLit)
		if ok && p.typNode == nil && (lit.v == nil || (kind == "cue" && func() bool { _, isStr := lit.v.(string); return !isStr }())) {
			def = ""
		}
		return t + modifiers(p, l, "Describe", def, "DefaultCue", "Optional", "Short", "Hidden", "Immutable", "Final", "Removed", "UI", false)
	}
}

const goKeywords = `break default func interface select case defer go map struct chan else goto package switch const
fallthrough if range type continue for import return var any bool byte comparable complex64 complex128 error float32 float64
int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr true false iota nil append cap clear close
complex copy delete imag len make max min new panic print println real recover sdk`

func emitGo(d *sdkDef, fn string) (string, error) {
	l := goLang
	l.cue = &d.cue
	l.locs = map[string]bool{}
	l.results = actionResults(d)
	l.loopVars = map[string]int{}
	set := d.set
	q := "sdk"
	if set != "workflow" {
		q = set
	}
	usesSet := false
	l.bound = func(c gCall, ind string) string {
		if d.local[c.path] {
			return goBound(l, c, "", ind)
		}
		usesSet = true
		return goBound(l, c, q, ind)
	}
	var b strings.Builder
	b.WriteString("// " + fn + " publishes " + d.name + ".\n")
	b.WriteString("func " + fn + "() ([]byte, error) {\n\tctx := sdk.Ctx()\n\t_ = ctx\n")
	s, err := splitRole(d)
	if err != nil {
		return "", err
	}
	b.WriteString("\treturn sdk." + s.role.name + "{\n")
	b.WriteString(roleLiteral(l, d, s, "\t\t", func(k, v string) string { return exported(k) + ": " + v + "," }, goIdent,
		func(xs []string) string { return "[]any{" + strings.Join(xs, ", ") + "}" }, func(xs []string) string { return "[]string{" + strings.Join(xs, ", ") + "}" }))
	b.WriteString("\t}.Publish()\n}\n")
	code, decls := declareLocals(b.String(), l.locs, l.taken(words(goKeywords), map[string]bool{q: true}),
		func(id, kind, n string) string {
			if action, method, ok := l.resultOf(kind, n); ok {
				return "\t" + id + " := " + l.method(action, method+"("+strconv.Quote(n)+")") + "\n"
			}
			ctor := map[string]string{"local": "Local", "def": "Definition", "hidden": "Hidden"}[kind]
			return "\t" + id + " := sdk." + ctor + "(" + strconv.Quote(n) + ")\n"
		})
	code = strings.Replace(code, "\t_ = ctx\n", "\t_ = ctx\n"+decls, 1)
	imports := "import \"" + sdkImport + "\"\n\n"
	if usesSet && q != "sdk" {
		imports = "import (\n\t\"" + sdkImport + "\"\n\t\"" + sdkImport + "/" + q + "\"\n)\n\n"
	}
	return "// Code generated by structured.GenerateSDK from the CUE port. DO NOT EDIT.\n\npackage ported\n\n" + imports + code, nil
}

// withFirst is the values nested unifies, with one that has a With method
// first, as unifying depends on neither order nor grouping: a reference, a
// schema, or a package's definition. It is nil where none has, such as an action, which
// is called rather than unified with its params.
func withFirst(nested []gNode) []gNode {
	// Values unified with others are those values, one list of them.
	var items []gNode
	for _, n := range nested {
		if a, ok := n.(gAll); ok && withFirst(a.items) != nil {
			items = append(items, a.items...)
		} else {
			items = append(items, n)
		}
	}
	can := func(n gNode) bool {
		switch x := n.(type) {
		case gRef, gSchema:
			return true
		case gCall:
			return x.bare && x.t != nil && x.t.kind == "schema"
		}
		return false
	}
	if len(items) > 0 {
		if c, ok := items[0].(gCall); ok && c.bare && (c.t == nil || c.t.kind != "schema") {
			return nil
		}
	}
	for i, n := range items {
		if can(n) {
			out := append([]gNode{n}, items[:i]...)
			return append(out, items[i+1:]...)
		}
	}
	return nil
}

// mergeObjects is objects as one, where every item is an object and no plain
// field is in two of them: what unifying them gives.
func mergeObjects(items []gNode) (gObj, bool) {
	var out gObj
	seen := map[string]bool{}
	for _, n := range items {
		o, ok := n.(gObj)
		if !ok {
			return gObj{}, false
		}
		for _, f := range o.fields {
			if f.kind == fPlain {
				if seen[f.key] {
					return gObj{}, false
				}
				seen[f.key] = true
			}
		}
		out.fields = append(out.fields, o.fields...)
	}
	return out, len(items) > 0
}

// callsAction is whether c is a package's action, rather than a definition.
func callsAction(c gCall) bool { return c.t != nil && c.t != schemaBinding }

// actionResults are the fields and lets of d holding an action's call, by
// their CUE name; a name bound to two actions is left out.
func actionResults(d *sdkDef) map[string]gCall {
	out := map[string]gCall{}
	clash := map[string]bool{}
	var walk func(n gNode)
	walk = func(n gNode) {
		switch x := n.(type) {
		case gObj:
			for _, f := range x.fields {
				if f.kind == fPlain || f.kind == fLet {
					if c, ok := actionCall(f.val); ok {
						if prev, seen := out[f.key]; seen && (prev.path != c.path || prev.fn != c.fn || prev.of != c.of) {
							clash[f.key] = true
						}
						out[f.key] = c
					}
				}
				walk(f.val)
				if f.cond != nil {
					walk(f.cond)
				}
			}
		case gList:
			for _, it := range x.items {
				walk(it)
			}
		case gAll:
			for _, it := range x.items {
				walk(it)
			}
		case gLoop:
			walk(x.body)
		}
	}
	walk(d.spec)
	if d.helpers != nil {
		walk(d.helpers)
	}
	for n := range clash {
		delete(out, n)
	}
	return out
}

// actionCall is the action n calls, bare: a typed call, or the action
// unified with what sets its params.
func actionCall(n gNode) (gCall, bool) {
	switch x := n.(type) {
	case gCall:
		if callsAction(x) {
			return gCall{path: x.path, fn: x.fn, t: x.t, bare: true, of: callOf(x)}, true
		}
	case gAll:
		if len(x.items) > 0 {
			if c, ok := x.items[0].(gCall); ok && c.bare && callsAction(c) {
				return c, true
			}
		}
	}
	return gCall{}, false
}

// resultOf is the action whose call the variable of kind and name holds, and
// the method naming its field, where reads go through the action's result.
func (l lang) resultOf(kind, name string) (action, method string, ok bool) {
	if !l.readResults {
		return "", "", false
	}
	cueName := name
	if kind == "hidden" {
		cueName = "_" + name
	} else if kind != "local" {
		return "", "", false
	}
	c, found := l.results[cueName]
	if !found {
		return "", "", false
	}
	method = l.names["result"]
	if kind == "hidden" {
		method = l.names["resultHidden"]
	}
	return l.bound(c, ""), method, true
}

// callAction is the action c called with rest: with its params where rest is
// one object of $params alone, otherwise holding rest as its own fields.
func (l lang) callAction(c gCall, rest []gNode, ind string) string {
	action := l.bound(c, ind)
	if len(rest) == 1 {
		if o, ok := rest[0].(gObj); ok && len(o.fields) == 1 && o.fields[0].kind == fPlain && o.fields[0].key == "$params" {
			return l.method(action, l.names["callWith"]+"("+l.node(o.fields[0].val, ind)+")")
		}
	}
	args := make([]string, len(rest))
	for i, a := range rest {
		args[i] = l.node(a, ind)
	}
	if l.withChain {
		out := action
		for _, a := range args {
			out = l.method(out, l.names["with"]+"("+a+")")
		}
		return out
	}
	return l.method(action, l.names["with"]+"("+strings.Join(args, ", ")+")")
}

// readResult is a read of path inside the call c's field, from the variable
// v: through the action's typed result where path starts at $returns.
func (l lang) readResult(v string, c gCall, path []string) (string, bool) {
	if !l.readResults || len(path) == 0 || path[0] != "$returns" || c.t == nil || c.t.returns == nil {
		return "", false
	}
	out, t := l.method(v, l.names["returns"]), c.t.returns
	mirror := func(s string) string {
		if l.unwrap != nil {
			return l.unwrap(s)
		}
		return s
	}
	if len(path) == 1 {
		return mirror(out), true
	}
	for i, p := range path[1:] {
		f := returnsField(t, p)
		if f == nil {
			return l.tail(out, path[1+i:], true), true
		}
		out = l.field(out, p)
		rest := path[2+i:]
		if i == 0 && p == "value" && c.of != "" {
			return l.readKind(out, c.of, rest), true
		}
		ft := returnsMirror(f.typ)
		if ft == nil {
			if len(rest) > 0 {
				return l.tail(out, rest, false), true
			}
			return out, true
		}
		if len(rest) == 0 {
			return mirror(out), true
		}
		t = ft
	}
	return out, true
}

// returnsMirror is t where a provider's returns read it through a mirror of its
// own, as the mirrorer writes them: a struct with fields, or a closed one.
func returnsMirror(t *genType) *genType {
	for t != nil && t.kind == "expr" {
		t = t.elem
	}
	if t == nil || t.kind != "struct" || t.open && len(t.fields) == 0 {
		return nil
	}
	return t
}

// returnsField is the field of t named name.
func returnsField(t *genType, name string) *genField {
	for i := range t.fields {
		if t.fields[i].name == name {
			return &t.fields[i]
		}
	}
	return nil
}

// jsNumber is a number literal JavaScript reads exactly: an integer past
// 2^53 as a BigInt.
// wholeFloat is n without its fraction when n is a float literal of a whole
// number, such as 2.0: what a language with one number type writes as 2.
func wholeFloat(n string) (string, bool) {
	if !strings.ContainsAny(n, ".eE") {
		return "", false
	}
	f, err := strconv.ParseFloat(n, 64)
	if err != nil || f != math.Trunc(f) || math.Abs(f) >= 1e15 {
		return "", false
	}
	return strconv.FormatFloat(f, 'f', 0, 64), true
}

func jsNumber(n string) string {
	if strings.ContainsAny(n, ".eE") {
		return n
	}
	if i, ok := new(big.Int).SetString(n, 10); ok && new(big.Int).Abs(i).Cmp(big.NewInt(1<<53-1)) > 0 {
		return n + "n"
	}
	return n
}
