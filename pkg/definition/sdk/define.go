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

package sdk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
)

// Def is a definition of any role, built as data: its spec is an Obj whose
// values are literals, Objs, Arrs, references and CUE.
type Def struct {
	Kind    string
	Name    string
	Imports []string
	// Helpers are the types and values the spec uses that are not part of
	// it, such as #definitions: an Obj built like the spec, or CUE as a string.
	Helpers any
	Spec    any
}

// Define is the document of d.
func Define(d Def) ([]byte, error) {
	doc, err := json.Marshal(withOrigin(Obj{{"kind", d.Kind}, {"name", d.Name}, {"imports", d.Imports}, {"helpers", d.Helpers}, {"spec", d.Spec}}, callSite()))
	return nameLoopVars(doc), err
}

// publishRole is the document of a definition of kind: its spec is the
// fields set and then more, unified with with.
func publishRole(kind, name string, imports []string, helpers any, with []any, more Obj, fields Obj) ([]byte, error) {
	var spec Obj
	for _, f := range fields {
		if f[1] != nil {
			spec = append(spec, f)
		}
	}
	spec = append(spec, more...)
	var s any = spec
	if len(with) > 0 {
		s = All(append(append([]any{}, with...), spec)...)
	}
	return Define(Def{Kind: kind, Name: name, Imports: imports, Helpers: helpers, Spec: s})
}

// Obj is an object whose fields keep their order. A key is a field's name,
// or a key from If, Key or Let; Spread adds another object's fields, and
// Marked gives a field its doc comment.
type Obj []KV

// KV is one field of an Obj: its key, a string, and its value.
type KV [2]any

// MarshalJSON writes the fields in order.
func (o Obj) MarshalJSON() ([]byte, error) {
	o = unnote(o)
	var b bytes.Buffer
	b.WriteByte('{')
	for i, kv := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		key, ok := kv[0].(string)
		if name, isName := kv[0].(interface{ Cue() string }); isName {
			key, ok = name.Cue(), true
		}
		if !ok {
			return nil, fmt.Errorf("a key is a string, a Def or a Hidden, not %T", kv[0])
		}
		k, err := json.Marshal(key)
		if err != nil {
			return nil, err
		}
		val := kv[1]
		// A value present only when a condition holds is its field under
		// that condition.
		if c := condition(val); c != "" {
			k, err = json.Marshal("$if " + c)
			if err != nil {
				return nil, err
			}
			val = Obj{{kv[0], val.(interface{ inner() any }).inner()}}
		}
		v, err := marshalValue(val)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// Arr is a list of values of any kind.
type Arr []any

// MarshalJSON writes the elements in order.
func (a Arr) MarshalJSON() ([]byte, error) {
	parts := make([][]byte, len(a))
	for i, x := range a {
		v, err := marshalValue(listElement(x))
		if err != nil {
			return nil, err
		}
		parts[i] = v
	}
	return append(append([]byte{'['}, bytes.Join(parts, []byte{','})...), ']'), nil
}

func marshalValue(v any) ([]byte, error) {
	if m, ok := v.(json.Marshaler); ok {
		return m.MarshalJSON()
	}
	return json.Marshal(publish(reflect.ValueOf(v)))
}

// Dyn is a reference to a value of a type the SDK does not know: any field
// of it reads further.
type Dyn struct {
	path string
	// at is where the author's code made it, when origins are on.
	at string
}

// P reads a parameter's value.
func P(name string) Dyn { return Dyn{path: selector("params", name) + ".value", at: callSite()} }

// Ctx reads the context.
func Ctx() Dyn { return Dyn{path: "context"} }

// Get reads the field at keys, one inside the next: Get("spec", "template").
func (d Dyn) Get(keys ...string) Dyn {
	for _, k := range keys {
		d = Dyn{path: selector(d.path, k)}
	}
	d.at = callSite()
	return d
}

// Cue is the CUE the reference reads.
func (d Dyn) Cue() string { return d.path }

// MarshalJSON writes the reference.
func (d Dyn) MarshalJSON() ([]byte, error) {
	if d.at != "" {
		return json.Marshal(Obj{{"$cue", d.path}, {"$at", d.at}})
	}
	return json.Marshal(map[string]string{"$cue": d.path})
}

func (Dyn) val(bool) {}

// IsSet is whether the value is set.
func (d Dyn) IsSet() Ref[bool] { return Ref[bool]{path: "(" + d.path + " != _|_)"} }

// IsUnset is whether the value is not set.
func (d Dyn) IsUnset() Ref[bool] { return Ref[bool]{path: "(" + d.path + " == _|_)"} }

// Eq and Ne compare the value with v.
func (d Dyn) Eq(v any) Ref[bool] { return Ref[bool]{path: "(" + d.path + " == " + cueOf(v) + ")"} }
func (d Dyn) Ne(v any) Ref[bool] { return Ref[bool]{path: "(" + d.path + " != " + cueOf(v) + ")"} }

// Raw is CUE written as is, read further like any reference.
func Raw(src string) Dyn { return Dyn{path: src} }

// Eq and Ne compare any two values.
func Eq(a, b any) Ref[bool] { return Ref[bool]{path: "(" + cueOf(a) + " == " + cueOf(b) + ")"} }
func Ne(a, b any) Ref[bool] { return Ref[bool]{path: "(" + cueOf(a) + " != " + cueOf(b) + ")"} }

// If is the key of fields present when cond holds.
func If(cond any) string { return "$if " + cueOf(cond) }

// Key is the key of the field named by v, such as a variable's value.
func Key(v any) string { return "$key " + cueOf(v) }

var embeds atomic.Int64

// Spread is a field of an Obj that adds v's fields to the object: the object
// is v, with its other fields added. v is any object: another Obj, a
// parameter, a loop over an object, an OnlyIf of one.
func Spread(v any) KV { return KV{"$embed " + strconv.FormatInt(embeds.Add(1), 10), v} }

// Let is the key of a let the object's fields read.
func Let(name string) string { return "$let " + name }

// All is the values unified; a value's With is the same, read from the value.
func All(vs ...any) Obj { return Obj{{"$and", vs}} }

// With is d holding vs too: a schema with values filled in, such as
// ComponentSchema.With(sdk.Obj{...}).
func (d Dyn) With(vs ...any) Obj { return All(append([]any{d}, vs...)...) }

// With is o holding vs too.
func (o Obj) With(vs ...any) Obj { return All(append([]any{o}, vs...)...) }

// Call is a package function called with params: list its package in Imports.
func Call[P, R, RR any](a Action[P, R, RR], params P) Obj {
	return withOrigin(All(Cue(a.action), Obj{{"$params", publish(reflect.ValueOf(params))}}), callSite())
}

// Decl declares parameters: each value a Param, or a RawParam.
func Decl(params Obj) Obj {
	out := make(Obj, 0, len(params))
	for _, kv := range params {
		switch p := kv[1].(type) {
		case interface{ declared() (Parameter, any) }:
			d, typ := p.declared()
			if d.Default == nil && !d.Optional {
				d.Required = true
			}
			doc := publish(reflect.ValueOf(d))
			if typ != nil {
				doc.(map[string]any)["type"] = publish(reflect.ValueOf(typ))
			}
			if at := p.(interface{ origin() string }).origin(); at != "" {
				doc.(map[string]any)["$at"] = at
			}
			out = append(out, KV{kv[0], doc})
		default:
			out = append(out, kv)
		}
	}
	return out
}

func (p Param[T]) declared() (Parameter, any) { return p.decl, p.typ }
func (p Param[T]) origin() string             { return p.at }

// RawParam is a parameter declared in CUE as is.
func RawParam(src string) Cue { return Cue(src) }

// CueType declares a parameter of a CUE type the SDK has no Go type for.
func CueType(src string) Param[any] {
	return Param[any]{decl: Parameter{Type: Cue(src)}, at: callSite()}
}

// ParamOf declares a parameter of the type t: a Type, a Definition or an
// object of types.
func ParamOf(t any) Param[any] { return Param[any]{typ: t, at: callSite()} }

// DefaultFrom makes the parameter present with v, a reference such as the
// context's namespace, unless a user sets it.
func (p Param[T]) DefaultFrom(v any) Param[T] {
	return p.with(func(x *Parameter) { x.Default = V[any](v) })
}

// DefaultCue makes the parameter present with the CUE expression src unless
// a user sets it.
func (p Param[T]) DefaultCue(src string) Param[T] {
	return p.with(func(x *Parameter) { x.Default = CueOf[any](src) })
}

// Short, Hidden, Immutable, Final, UI and Removed set the parameter's flags,
// as the schema documents them. UI's hints are written as after +ui:.
func (p Param[T]) Short(s string) Param[T] { return p.with(func(x *Parameter) { x.Short = s }) }
func (p Param[T]) Hidden() Param[T]        { return p.with(func(x *Parameter) { x.Hidden = true }) }
func (p Param[T]) Immutable() Param[T]     { return p.with(func(x *Parameter) { x.Immutable = true }) }
func (p Param[T]) Final() Param[T]         { return p.with(func(x *Parameter) { x.Final = true }) }
func (p Param[T]) UI(hints ...string) Param[T] {
	return p.with(func(x *Parameter) { x.Ui = append(append([]string(nil), x.Ui...), hints...) })
}
func (p Param[T]) Removed(why string) Param[T] {
	return p.with(func(x *Parameter) { x.Removed = why })
}

// Type is a type where a schema names one, such as a helper's field or a
// parameter's type. A type is built from the types here, schemas the
// definition declares (Definition) and objects of types.
type Type struct{ doc any }

func (t Type) inner() any { return t.doc }

// Default is t, taking v when nothing else is given.
func (t Type) Default(v any) Type { return Type{Obj{{"$default", []any{v, t}}}} }

// Matches and NotMatches constrain a string to match a regular expression,
// or not to.
func (t Type) Matches(re string) Type    { return t.constrain("=~", re) }
func (t Type) NotMatches(re string) Type { return t.constrain("!~", re) }

// Min and Max bound a number inclusively, Above and Below exclusively.
func (t Type) Min(n any) Type   { return t.constrain(">=", n) }
func (t Type) Max(n any) Type   { return t.constrain("<=", n) }
func (t Type) Above(n any) Type { return t.constrain(">", n) }
func (t Type) Below(n any) Type { return t.constrain("<", n) }

// NotEqual excludes the value v.
func (t Type) NotEqual(v any) Type { return t.constrain("!=", v) }

func (t Type) constrain(op string, v any) Type { return Type{All(t, Cue(op+cueOf(v)))} }

// StringType, IntType, BoolType and NumberType are the scalar types;
// AnyType is any value and ObjectType any object.
var (
	StringType = Type{Cue("string")}
	IntType    = Type{Cue("int")}
	BoolType   = Type{Cue("bool")}
	NumberType = Type{Cue("number")}
	AnyType    = Type{Cue("_")}
	ObjectType = Type{Cue("{...}")}
)

// Int8Type to RuneType are CUE's numbers of a size or kind: int64, uint8,
// float32 and the rest.
var (
	Int8Type    = Type{Cue("int8")}
	Int16Type   = Type{Cue("int16")}
	Int32Type   = Type{Cue("int32")}
	Int64Type   = Type{Cue("int64")}
	Int128Type  = Type{Cue("int128")}
	UintType    = Type{Cue("uint")}
	Uint8Type   = Type{Cue("uint8")}
	Uint16Type  = Type{Cue("uint16")}
	Uint32Type  = Type{Cue("uint32")}
	Uint64Type  = Type{Cue("uint64")}
	Uint128Type = Type{Cue("uint128")}
	FloatType   = Type{Cue("float")}
	Float32Type = Type{Cue("float32")}
	Float64Type = Type{Cue("float64")}
	RuneType    = Type{Cue("rune")}
)

// ListType is a list of elem: a Type, a Definition or an object of types.
func ListType(elem any) Type { return Type{Obj{{"$listOf", elem}}} }

// MapType is an object of elem by name.
func MapType(elem any) Type { return Type{Obj{{"$mapOf", elem}}} }

// MapTypeOf is an object of what fn gives for each field, from the field's
// name: the value may read its own key.
func MapTypeOf(fn func(key Dyn) any) Type {
	k := loopVar("k")
	return Type{Obj{{"$keys " + k.path, []any{StringType, fn(k)}}}}
}

// Keys is t, a MapType or MapTypeOf, with its field names of type k.
func (t Type) Keys(k any) Type {
	if o, ok := t.doc.(Obj); ok && len(o) == 1 {
		switch key, _ := o[0][0].(string); {
		case key == "$mapOf":
			return Type{Obj{{"$keys", []any{k, o[0][1]}}}}
		case strings.HasPrefix(key, "$keys"):
			if kv, ok := o[0][1].([]any); ok && len(kv) == 2 {
				return Type{Obj{{key, []any{k, kv[1]}}}}
			}
		}
	}
	panic("sdk: Keys is for a MapType or MapTypeOf")
}

// OneOf is any of types: types, definitions or values.
func OneOf(types ...any) Type { return Type{Obj{{"$oneOf", types}}} }

// Closed is the object type o with no fields but its own.
func Closed(o any) Type { return Type{Obj{{"$closed", o}}} }

// Rest, a list's last element, allows any more elements after the others:
// Arr{first, Rest}.
var Rest = Obj{{"$rest", true}}

// Open is the object o allowing any other field.
func Open(o any) Type { return Type{Obj{{"$open", o}}} }

// EnumType is one of values.
func EnumType(values ...string) Type {
	q := make([]string, len(values))
	for i, v := range values {
		q[i] = strconv.Quote(v)
	}
	return Type{Cue(strings.Join(q, " | "))}
}

// The definition package's schemas: a role, a parameter, a role's
// parameters and a status.
var (
	ComponentSchema    = Dyn{path: "definition.#Component"}
	TraitSchema        = Dyn{path: "definition.#Trait"}
	PolicySchema       = Dyn{path: "definition.#Policy"}
	WorkflowStepSchema = Dyn{path: "definition.#WorkflowStep"}
	SourceSchema       = Dyn{path: "definition.#Source"}
	ParameterSchema    = Dyn{path: "definition.#Parameter"}
	ParamsSchema       = Dyn{path: "definition.#Params"}
	StatusSchema       = Dyn{path: "definition.#Status"}
)

// OrElse is v when it is set, otherwise d.
func OrElse(v, d any) Dyn {
	src := cueOf(v)
	return Dyn{path: "[if " + src + " != _|_ {" + src + "}, " + cueOf(d) + "][0]"}
}

// Local reads the let or for variable, or the field, name.
func Local(name string) Dyn { return Dyn{path: name} }

// Definition is the definition name: a schema a definition declares for its own
// use, which is no part of what it renders. It is a key as well as a value.
func Definition(name string) Dyn { return Dyn{path: "#" + name} }

// Hidden is the hidden field name: a value a definition keeps for its own
// use, which is no part of what it renders. It is a key as well as a value.
func Hidden(name string) Dyn { return Dyn{path: "_" + name} }

// kubeObject is o with apiVersion and kind first.
func kubeObject(apiVersion, kind string, o Obj) Obj {
	return append(Obj{{"apiVersion", apiVersion}, {"kind", kind}}, o...)
}

// The label keys KubeVela sets on what it applies, named as in pkg/oam.
const (
	LabelAppName              = "app.oam.dev/name"
	LabelAppComponent         = "app.oam.dev/component"
	LabelAppComponentRevision = "app.oam.dev/revision"
	LabelAppNamespace         = "app.oam.dev/namespace"
)

// Optional and Required mark the field name optional or required.
func Optional(name string) string { return name + "?" }
func Required(name string) string { return name + "!" }

// Noted is a field's value with the field's doc comment, as Marked builds it.
type Noted struct {
	v     any
	lines []string
}

// Marked is v as a field's value, with the field's markers and comments
// added by Noted's methods: sdk.Marked(env).PatchKey("name").
func Marked(v any) Noted { return Noted{v: v} }

func (n Noted) line(l string) Noted { return Noted{n.v, append(slices.Clone(n.lines), l)} }

// Usage, PatchKey, PatchStrategy and Sensitive add the field's markers.
func (n Noted) Usage(text string) Noted      { return n.line("+usage=" + text) }
func (n Noted) PatchKey(key string) Noted    { return n.line("+patchKey=" + key) }
func (n Noted) PatchStrategy(s string) Noted { return n.line("+patchStrategy=" + s) }
func (n Noted) Sensitive() Noted             { return n.line("+sensitive") }

// Comment adds text to the field's doc comment.
func (n Noted) Comment(text string) Noted { return n.line(text) }

// Attributed is a field's value with a CUE attribute on the field, as
// Attribute and the helpers generated from attributes.cue build it.
type Attributed struct {
	text string
	v    any
}

// Attribute is v with the attribute text, as CUE writes it after the @:
// Attribute("go(Name)", v) is a field `v @go(Name)`.
func Attribute(text string, v any) Attributed { return Attributed{text: "@" + text, v: v} }

// attrText is the attribute name with args, those that are empty left out.
func attrText(name string, args ...string) string {
	var kept []string
	for _, a := range args {
		if a != "" {
			kept = append(kept, a)
		}
	}
	return name + "(" + strings.Join(kept, ", ") + ")"
}

var attrBare = regexp.MustCompile(`^[A-Za-z0-9_.:/-]+$`)

// attrString is s as an attribute's arg: as is where it is one word, quoted
// otherwise.
func attrString(s string) string {
	if s == "" || attrBare.MatchString(s) {
		return s
	}
	return strconv.Quote(s)
}

// attrKey is key=s as an attribute's arg, or nothing where s is empty.
func attrKey(key, s string) string {
	if s == "" {
		return ""
	}
	return key + "=" + attrString(s)
}

// unnote is o with each Noted value as its field and the field's doc
// comment, and each Attributed value as its field and the field's
// attributes, in the order they wrap it.
func unnote(o Obj) Obj {
	out := make(Obj, 0, len(o))
	for _, kv := range o {
		key, _ := kv[0].(string)
		if name, isName := kv[0].(interface{ Cue() string }); isName {
			key = name.Cue()
		}
		v := kv[1]
		var attrs []string
		for {
			if n, ok := v.(Noted); ok {
				out = append(out, KV{"$doc " + key, strings.Join(n.lines, "\n")})
				v = n.v
				continue
			}
			if a, ok := v.(Attributed); ok {
				attrs = append(attrs, a.text)
				v = a.v
				continue
			}
			break
		}
		if len(attrs) > 0 {
			out = append(out, KV{"$attr " + key, strings.Join(attrs, " ")})
		}
		out = append(out, KV{kv[0], v})
	}
	return out
}
