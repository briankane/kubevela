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

// Package sdk writes Definitions 2.0 in Go. The types in *_gen.go are
// generated from the vela/definition schema, the context registry, the
// provider packages and the Kubernetes API; this file is what they share.
//
// A definition's logic runs per render, not here: the functions a definition
// passes are called once, at publish, with typed references that record what
// they read, and what they build is published for the engine to evaluate.
package sdk

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Val is a value of type T in a definition: a literal (V), a reference the
// engine resolves when it renders (Ref), or a generated struct literal.
type Val[T any] interface{ val(T) }

type lit[T any] struct{ v T }

func (lit[T]) val(T) {}

func (l lit[T]) inner() any { return l.v }

// V is the literal v.
func V[T any](v T) Val[T] { return lit[T]{v} }

// Cue is CUE source, an expression or a type, published as {"$cue": source}.
type Cue string

// MarshalJSON publishes c as {"$cue": source}.
func (c Cue) MarshalJSON() ([]byte, error) { return json.Marshal(map[string]string{"$cue": string(c)}) }

// IsZero is whether c is unset.
func (c Cue) IsZero() bool { return c == "" }

// Ref is a reference to a value of type T that the engine has at render time.
type Ref[T any] struct {
	path     string
	optional bool
}

func (Ref[T]) val(T) {}

// CueOf is CUE source asserted to be of type T, unchecked: the escape hatch
// from typed references.
func CueOf[T any](source string) Ref[T] { return Ref[T]{path: source} }

// Cue is the CUE the reference reads.
func (r Ref[T]) Cue() string { return r.path }

// Default is the value, or d when it is unset.
func (r Ref[T]) Default(d Val[T]) Ref[T] { return Ref[T]{path: "(*" + r.path + " | " + cueOf(d) + ")"} }

// Eq is whether the value is o.
func (r Ref[T]) Eq(o Val[T]) Ref[bool] {
	return Ref[bool]{path: "(" + r.path + " == " + cueOf(o) + ")"}
}

// Ne is whether the value is not o.
func (r Ref[T]) Ne(o Val[T]) Ref[bool] {
	return Ref[bool]{path: "(" + r.path + " != " + cueOf(o) + ")"}
}

// IsSet is whether the value is set.
func (r Ref[T]) IsSet() Ref[bool] { return Ref[bool]{path: "(" + r.path + " != _|_)"} }

// IsUnset is whether the value is not set.
func (r Ref[T]) IsUnset() Ref[bool] { return Ref[bool]{path: "(" + r.path + " == _|_)"} }

// Child is the field name of r, for generated accessors.
func Child[F, T any](r Ref[T], name string) Ref[F] { return Ref[F]{path: selector(r.path, name)} }

// Get reads the field at keys inside r's value, of a type the SDK does not
// know: Get("status", "readyReplicas").
func (r Ref[T]) Get(keys ...string) Dyn { return Dyn{path: r.path}.Get(keys...) }

// Cast is r read as a value of type F, unchecked.
func Cast[F, T any](r Ref[T]) Ref[F] { return Ref[F]{path: r.path, optional: r.optional} }

// As is v placed where a value of type F goes, unchecked.
func As[F any](v any) Val[F] { return cast[F]{v} }

type cast[F any] struct{ v any }

// IntOrString is a value Kubernetes takes as a number or a string, such as a
// port or a percentage. It is only ever a type: IntOrStr, FromInt and FromStr
// make one.
type IntOrString struct{ _ struct{} }

// IntOrStr is v as an IntOrString: an int, a string, or a reference to either.
func IntOrStr[T int | string | Ref[int] | Ref[string]](v T) Val[IntOrString] {
	return cast[IntOrString]{v}
}

// FromInt is n as an IntOrString.
func FromInt(n int) Val[IntOrString] { return cast[IntOrString]{n} }

// FromStr is s as an IntOrString.
func FromStr(s string) Val[IntOrString] { return cast[IntOrString]{s} }

func (cast[F]) val(F) {}

func (c cast[F]) inner() any { return c.v }

func binary(op string, a, b any) Ref[bool] {
	return Ref[bool]{path: "(" + cueOf(a) + " " + op + " " + cueOf(b) + ")"}
}

// Gt, Ge, Lt and Le compare numbers.
func Gt(a, b any) Ref[bool] { return binary(">", a, b) }
func Ge(a, b any) Ref[bool] { return binary(">=", a, b) }
func Lt(a, b any) Ref[bool] { return binary("<", a, b) }
func Le(a, b any) Ref[bool] { return binary("<=", a, b) }

// Matches and NotMatches are whether a string matches a regular expression,
// or does not.
func Matches(s, re any) Ref[bool]    { return binary("=~", s, re) }
func NotMatches(s, re any) Ref[bool] { return binary("!~", s, re) }

// Satisfies is whether v is a value of the type t; Is is the same.
func Satisfies(v any, t Type) Ref[bool] {
	return Ref[bool]{path: "((" + cueOf(v) + " & " + cueOf(t) + ") != _|_)"}
}
func Is(v any, t Type) Ref[bool] { return Satisfies(v, t) }

// Unifies is whether a and b are values that agree: CUE's (a & b) != _|_.
func Unifies(a, b any) Ref[bool] {
	return Ref[bool]{path: "((" + cueOf(a) + " & " + cueOf(b) + ") != _|_)"}
}

// Add, Sub, Mul and Div are arithmetic; Add also joins two strings or two
// lists.
func Add(a, b any) Dyn { return arith("+", a, b) }
func Sub(a, b any) Dyn { return arith("-", a, b) }
func Mul(a, b any) Dyn { return arith("*", a, b) }
func Div(a, b any) Dyn { return arith("/", a, b) }

// IntDiv, IntMod, IntQuo and IntRem are integer division: div and mod
// round towards negative infinity, quo and rem towards zero.
func IntDiv(a, b any) Dyn { return arith("div", a, b) }
func IntMod(a, b any) Dyn { return arith("mod", a, b) }
func IntQuo(a, b any) Dyn { return arith("quo", a, b) }
func IntRem(a, b any) Dyn { return arith("rem", a, b) }

// Slice is the elements of a list from index from up to to; SliceFrom runs
// to its end, and SliceTo starts at its beginning.
func Slice(x, from, to any) Dyn {
	return Dyn{path: cueOf(x) + "[" + cueOf(from) + ":" + cueOf(to) + "]"}
}
func SliceFrom(x, from any) Dyn { return Dyn{path: cueOf(x) + "[" + cueOf(from) + ":]"} }
func SliceTo(x, to any) Dyn     { return Dyn{path: cueOf(x) + "[:" + cueOf(to) + "]"} }

// Bottom is CUE's error value: a field holding it fails the definition.
func Bottom() Dyn { return Dyn{path: "_|_"} }

// Bytes is s as bytes, rather than a string.
func Bytes(s string) Dyn {
	return Dyn{path: "'" + bytesEscaper.Replace(s) + "'"}
}

var bytesEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`, "\n", `\n`, "\t", `\t`, "\r", `\r`)

// Neg is -a.
func Neg(a any) Dyn { return Dyn{path: "-" + cueOf(a)} }

// Len is the length of a string, list or object.
func Len(x any) Dyn { return Dyn{path: "len(" + cueOf(x) + ")"} }

// Fail is a value that fails with message, CUE's error(message): an
// element of a list read where no other applies, to refuse with a reason.
func Fail(message any) Dyn { return Dyn{path: "error(" + cueOf(message) + ")"} }

// At is the element i of a list, or the field i of an object.
func At(x, i any) Dyn { return Dyn{path: cueOf(x) + "[" + cueOf(i) + "]"} }

// Field is the field at path of v, a value that is not a reference, such as
// an element: Field(At(lbs, 0), "ip").
func Field(v any, path ...string) Dyn {
	out := cueOf(v)
	for _, p := range path {
		out = selector(out, p)
	}
	return Dyn{path: out}
}

// FirstOf is the first of vs present: OnlyIf(c, v) is present only when c
// holds.
func FirstOf(vs ...any) Dyn { return Dyn{path: cueOf(Arr(vs)) + "[0]"} }

func arith(op string, a, b any) Dyn {
	return Dyn{path: "(" + cueOf(a) + " " + op + " " + cueOf(b) + ")"}
}

// stdCall is the standard library function fn called with args.
func stdCall(fn string, args ...any) Dyn {
	q := make([]string, len(args))
	for i, a := range args {
		q[i] = cueOf(a)
	}
	return Dyn{path: fn + "(" + strings.Join(q, ", ") + ")"}
}

// And, Or and Not combine conditions.
func And(a, b Val[bool]) Ref[bool] { return binary("&&", a, b) }
func Or(a, b Val[bool]) Ref[bool]  { return binary("||", a, b) }
func Not(a Val[bool]) Ref[bool]    { return Ref[bool]{path: "!(" + cueOf(a) + ")"} }

// Fmt interpolates values into a string at each %v.
func Fmt(format string, args ...any) Ref[string] {
	esc := func(s string) string { q := cueOf(s); return q[1 : len(q)-1] }
	// %v is a value, %% a percent sign.
	var parts []string
	var part strings.Builder
	for i := 0; i < len(format); i++ {
		if format[i] == '%' && i+1 < len(format) && (format[i+1] == 'v' || format[i+1] == '%') {
			if i++; format[i] == '%' {
				part.WriteByte('%')
				continue
			}
			parts = append(parts, part.String())
			part.Reset()
			continue
		}
		part.WriteByte(format[i])
	}
	parts = append(parts, part.String())
	out := esc(parts[0])
	for i, p := range parts[1:] {
		if i < len(args) {
			out += `\(` + cueOf(args[i]) + `)`
		}
		out += esc(p)
	}
	return Ref[string]{path: `"` + out + `"`}
}

// When is v, present only when cond holds.
func When[T any](cond Val[bool], v Val[T]) Val[T] { return when[T]{cond: cueOf(cond), v: v} }

type when[T any] struct {
	cond string
	v    any
}

func (when[T]) val(T) {}

func (w when[T]) inner() any { return w.v }

// List is a list of values.
type List[T any] []Val[T]

func (List[T]) val([]T) {}

// Map is a map of values by key.
type Map[T any] map[string]Val[T]

func (Map[T]) val(map[string]T) {}

var identRE = regexp.MustCompile(`^#?[A-Za-z_$][A-Za-z0-9_$]*$`)

// selector is path then its field key: .key, or ["key"] where key is no
// identifier.

func selector(path, key string) string {
	if identRE.MatchString(key) {
		return path + "." + key
	}
	return path + "[" + strconv.Quote(key) + "]"
}

// cueOf is a value's CUE: a reference's expression, a list of values', a
// literal's JSON, or any other value as its document between NULs, which
// FromJSON writes as CUE.
func cueOf(v any) string {
	if r, ok := v.(interface{ Cue() string }); ok {
		return r.Cue()
	}
	if l, ok := v.(Arr); ok && !slices.ContainsFunc(l, loopElement) {
		q := make([]string, len(l))
		for i, x := range l {
			q[i] = cueOf(x)
		}
		// A list holding a document, such as a comprehension, is one.
		if out := "[" + strings.Join(q, ", ") + "]"; !strings.Contains(out, "\x00") {
			return out
		}
	}
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	doc := publish(reflect.ValueOf(v))
	if err := enc.Encode(doc); err != nil {
		panic(err)
	}
	out := strings.TrimSuffix(b.String(), "\n")
	switch doc.(type) {
	case map[string]any, []any, Obj, json.Marshaler:
		// A document in an expression, which FromJSON writes as CUE.
		return "\x00" + out + "\x00"
	}
	return out
}

// condition is when a value is present: an optional reference only when set,
// a When value only when its condition holds.
func condition(v any) string {
	switch c := v.(type) {
	case interface{ condition() string }:
		return c.condition()
	}
	return ""
}

func (r Ref[T]) condition() string {
	if r.optional {
		return r.path + " != _|_"
	}
	return ""
}

func (w when[T]) condition() string { return w.cond }

// publish is v as JSON values: references as {"$cue": ...}, and a field
// present only conditionally under a "$if <condition>" key.
func publish(v reflect.Value) any {
	if !v.IsValid() {
		return nil
	}
	if v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		if v.Kind() == reflect.Pointer {
			return publish(v.Elem())
		}
		v = v.Elem()
	}
	if v.CanInterface() {
		x := v.Interface()
		switch x := x.(type) {
		case interface{ Cue() string }:
			return map[string]string{"$cue": x.Cue()}
		case Cue:
			return map[string]string{"$cue": string(x)}
		case json.Marshaler:
			return x
		}
		if w, ok := x.(interface{ inner() any }); ok {
			return publish(reflect.ValueOf(w.inner()))
		}
	}
	switch v.Kind() {
	case reflect.Struct:
		out := map[string]any{}
		addFields(out, v)
		return out
	case reflect.Map:
		out := map[string]any{}
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
		for _, k := range keys {
			put(out, k.String(), v.MapIndex(k))
		}
		return out
	case reflect.Slice:
		if v.IsNil() {
			return nil
		}
		out := make([]any, v.Len())
		for i := range out {
			out[i] = publish(v.Index(i))
		}
		return out
	case reflect.Float32, reflect.Float64:
		return floatNumber(v.Float())
	}
	if v.CanInterface() {
		return v.Interface()
	}
	return nil
}

// floatNumber is f as CUE reads a float: a whole one keeps its .0, which
// CUE would otherwise read as an int.
func floatNumber(f float64) any {
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return f
	}
	n := strconv.FormatFloat(f, 'g', -1, 64)
	if !strings.ContainsAny(n, ".eE") {
		n += ".0"
	}
	return json.Number(n)
}

// addFields adds a struct's fields by their json names, embedded structs'
// fields flattened, zero values left out.
func addFields(out map[string]any, v reflect.Value) {
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if !f.IsExported() {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			continue
		}
		if f.Anonymous && name == "" {
			addFields(out, v.Field(i))
			continue
		}
		if name == "" {
			name = f.Name
		}
		fv := v.Field(i)
		if fv.IsZero() {
			continue
		}
		put(out, name, fv)
	}
}

func put(out map[string]any, name string, fv reflect.Value) {
	var x any
	if fv.CanInterface() {
		x = fv.Interface()
	}
	if c := condition(x); c != "" {
		key := "$if " + c
		group, _ := out[key].(map[string]any)
		if group == nil {
			group = map[string]any{}
			out[key] = group
		}
		group[name] = publish(fv)
		return
	}
	out[name] = publish(fv)
}

// Param is a parameter of type T as declared: bound to its name by Bind.
type Param[T any] struct {
	name string
	decl Parameter
	// typ is the parameter's type as a value, where Of declared it.
	typ any
	// at is where the author's code declared it, when origins are on.
	at string
}

func (p Param[T]) with(f func(*Parameter)) Param[T] {
	d := p.decl
	f(&d)
	return Param[T]{name: p.name, decl: d, typ: p.typ, at: p.at}
}

// Describe documents the parameter.
func (p Param[T]) Describe(d string) Param[T] {
	return p.with(func(x *Parameter) { x.Description = d })
}

// Min and Max bound a number.
func (p Param[T]) Min(n int) Param[T] {
	return p.with(func(x *Parameter) { x.Type += Cue(fmt.Sprintf(" & >=%d", n)) })
}
func (p Param[T]) Max(n int) Param[T] {
	return p.with(func(x *Parameter) { x.Type += Cue(fmt.Sprintf(" & <=%d", n)) })
}

// Default makes the parameter present with v unless a user sets it.
func (p Param[T]) Default(v T) Param[T] { return p.with(func(x *Parameter) { x.Default = V[any](v) }) }

// Optional leaves it absent until a user sets it.
func (p Param[T]) Optional() Param[T] { return p.with(func(x *Parameter) { x.Optional = true }) }

// Ref reads the parameter's value.
func (p Param[T]) Ref() Ref[T] {
	absent := p.decl.Optional || (p.decl.Default == nil && !p.decl.Required)
	return Ref[T]{path: selector("params", p.name) + ".value", optional: absent}
}

func (p *Param[T]) bind(name string) Parameter {
	p.name = name
	if p.decl.Default == nil && !p.decl.Optional {
		p.decl.Required = true
	}
	return p.decl
}

// String, Int, Bool and Number declare parameters of those types.
func String() Param[string] { return Param[string]{decl: Parameter{Type: "string"}, at: callSite()} }
func Int() Param[int]       { return Param[int]{decl: Parameter{Type: "int"}, at: callSite()} }
func Bool() Param[bool]     { return Param[bool]{decl: Parameter{Type: "bool"}, at: callSite()} }
func Number() Param[float64] {
	return Param[float64]{decl: Parameter{Type: "number"}, at: callSite()}
}

// Enum declares a string parameter of one of values.
func Enum(values ...string) Param[string] {
	q := make([]string, len(values))
	for i, v := range values {
		q[i] = strconv.Quote(v)
	}
	return Param[string]{decl: Parameter{Type: Cue(strings.Join(q, " | "))}, at: callSite()}
}

// ListOf declares a list of elem's type.
func ListOf[T any](elem Param[T]) Param[[]T] {
	return Param[[]T]{decl: Parameter{Type: "[..." + elem.decl.Type + "]"}, at: callSite()}
}

// Of declares a parameter of a type KubeVela supplies, such as HTTPGetType.
func Of[T any](t TypeOf[T]) Param[T] { return Param[T]{decl: Parameter{Type: t.cue}, at: callSite()} }

// TypeOf is a built-in type: its CUE, for a parameter of Go type T.
type TypeOf[T any] struct{ cue Cue }

// Bind names each Param field of params, a pointer to a struct, by its json
// name or its field name, and returns their declarations.
func Bind(params any) Params {
	v := reflect.ValueOf(params).Elem()
	out := Params{}
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		b, ok := v.Field(i).Addr().Interface().(interface{ bind(string) Parameter })
		if !ok {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" {
			r := []rune(f.Name)
			r[0] = unicode.ToLower(r[0])
			name = string(r)
		}
		out[name] = b.bind(name)
	}
	return out
}

// document is what the engine reads a definition of a kind from.
func document(kind, name string, imports []string, spec map[string]any) ([]byte, error) {
	return json.Marshal(map[string]any{"kind": kind, "name": name, "imports": imports, "spec": spec})
}

// ComponentDef is a component of params P, whose workload is a W, read by
// status through R (generated: DeploymentAt for a Deployment).
type ComponentDef[P, W, R any] struct {
	Name, Description string
	Params            *P
	Workload          func(p *P, ctx ComponentContextRef) W
	At                func(Ref[W]) R
	Status            func(out R, ctx ComponentContextRef) Status
}

// PublishComponent is the document of a component.
func PublishComponent[P, W, R any](d ComponentDef[P, W, R]) ([]byte, error) {
	ctx := ComponentContextAt(Ref[ComponentContext]{path: "context"})
	spec := map[string]any{
		"description": d.Description,
		"params":      publish(reflect.ValueOf(Bind(d.Params))),
		"workload":    map[string]any{"resource": publish(reflect.ValueOf(d.Workload(d.Params, ctx)))},
	}
	if d.Status != nil {
		spec["status"] = publish(reflect.ValueOf(d.Status(d.At(Ref[W]{path: "context.output"}), ctx)))
	}
	return document("component", d.Name, nil, spec)
}

// Action is an action of a provider package, taking P and returning R, which
// RR reads through its fields.
type Action[P, R, RR any] struct {
	pkg, action string
	at          func(Ref[R]) RR
}

// NewAction is the action of the package at pkg, written as CUE refers to
// it (kube.#Delete), with at reading what it returns: what a package's
// generated code declares.
func NewAction[P, R, RR any](pkg, action string, at func(Ref[R]) RR) Action[P, R, RR] {
	return Action[P, R, RR]{pkg, action, at}
}

// Cue is the action as a value.
func (a Action[P, R, RR]) Cue() string { return a.action }

// CallWith is the action called with params given as a value, where they
// hold what P cannot, such as a field present only when a condition holds,
// or a whole parameter.
func (a Action[P, R, RR]) CallWith(params any) Obj { return All(a, Obj{{"$params", params}}) }

// With is the action holding vs too, for an action that takes its params as
// its own fields rather than under $params.
func (a Action[P, R, RR]) With(vs ...any) Obj { return All(append([]any{a}, vs...)...) }

// Result is the field name holding a call of the action: the field's key,
// and what the call returns, read through Returns.
func (a Action[P, R, RR]) Result(name string) Result[RR] {
	return Result[RR]{name, func(path string) RR { return a.at(Ref[R]{path: path}) }}
}

// Hidden is Result for a hidden field, one the definition's output leaves out.
func (a Action[P, R, RR]) Hidden(name string) Result[RR] { return a.Result("_" + name) }

// Result is a field holding a call of an action, as Action.Result names it.
type Result[RR any] struct {
	name string
	at   func(string) RR
}

// Cue is the field's name, for its key.
func (r Result[RR]) Cue() string { return r.name }

// Returns is what the call returns.
func (r Result[RR]) Returns() RR { return r.at(selector(r.name, "$returns")) }

// Get reads the field at keys of the call, for an action that returns its
// results as its own fields rather than under $returns.
func (r Result[RR]) Get(keys ...string) Dyn { return Dyn{path: r.name}.Get(keys...) }

// IsSet and IsUnset are whether the field holding the call is set.
func (r Result[RR]) IsSet() Ref[bool]   { return Dyn{path: r.name}.IsSet() }
func (r Result[RR]) IsUnset() Ref[bool] { return Dyn{path: r.name}.IsUnset() }

// PackageSchema is a definition of a package that is not an action, such as
// k8s.#Service: a type, or a value unified with others.
type PackageSchema struct{ pkg, def string }

// With is the package's definition holding vs too: k8s.#Service with a
// Service's values.
func (s PackageSchema) With(vs ...any) Obj { return All(append([]any{s}, vs...)...) }

// NewPackageSchema is the definition of the package at pkg, written as CUE
// refers to it (k8s.#Service): what a package's generated code declares.
func NewPackageSchema(pkg, def string) PackageSchema { return PackageSchema{pkg, def} }

// Cue is the definition as a value.
func (s PackageSchema) Cue() string { return s.def }

// ValOf, embedded, makes a generated struct a Val of itself. Val is sealed,
// and this is how a struct generated outside this package joins it.
type ValOf[T any] struct{}

func (ValOf[T]) val(T) {}

// Run is a step's program: the tasks it runs, by name.
type Run struct {
	tasks   map[string]any
	imports map[string]bool
}

// Task runs action as the step's task name, and is its result.
func Task[P, R, RR any](run *Run, name string, action Action[P, R, RR], params P) Ref[R] {
	run.imports[action.pkg] = true
	run.tasks[name] = map[string]any{"$and": []any{
		map[string]string{"$cue": action.action},
		map[string]any{"$params": publish(reflect.ValueOf(params))},
	}}
	return Ref[R]{path: name + ".$returns"}
}

// StepDef is a workflow step of params P. Idempotent says it is safe to
// run again, which an Operation reads.
type StepDef[P any] struct {
	Name, Description, Category, Scope string
	Idempotent                         bool
	Params                             *P
	Run                                func(p *P, ctx WorkflowstepTemplateContextRef, run *Run)
}

// PublishStep is the document of a workflow step.
func PublishStep[P any](d StepDef[P]) ([]byte, error) {
	run := &Run{tasks: map[string]any{}, imports: map[string]bool{}}
	params := Bind(d.Params)
	d.Run(d.Params, WorkflowstepTemplateContextAt(Ref[WorkflowstepTemplateContext]{path: "context"}), run)
	var imports []string
	for i := range run.imports {
		imports = append(imports, i)
	}
	sort.Strings(imports)
	spec := map[string]any{"description": d.Description, "params": publish(reflect.ValueOf(params)), "run": run.tasks}
	if d.Category != "" {
		spec["category"] = d.Category
	}
	if d.Scope != "" {
		spec["scope"] = d.Scope
	}
	if d.Idempotent {
		spec["idempotent"] = true
	}
	return document("workflow-step", d.Name, imports, spec)
}

// File is what a definition shares with others: imports and CUE pieces.
type File struct {
	Imports []string
	Helpers string
}

// Publish is the document of a definition built from the generated types
// directly, untyped references and all.
func Publish(kind, name string, spec any, f File) ([]byte, error) {
	s, ok := publish(reflect.ValueOf(spec)).(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s: the spec is not a struct or map", name)
	}
	return json.Marshal(map[string]any{"kind": kind, "name": name, "imports": f.Imports, "helpers": f.Helpers, "spec": s})
}

// Param reads a parameter's value, untyped.
func ParamCue(name string) Cue { return Cue(selector("params", name) + ".value") }
