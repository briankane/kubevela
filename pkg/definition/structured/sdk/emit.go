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

// Package sdk writes vela/definition definitions from Go. The types in
// cue_types_gen.go are generated from the schema; this file turns a value of
// them back into CUE.
package sdk

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
)

// Expr is CUE source written as is, for anything that reads a parameter,
// the context or a let.
type Expr string

// Param reads a parameter's value.
func Param(name string) Expr {
	if ast.IsValidIdent(name) {
		return Expr("params." + name + ".value")
	}
	return Expr("params[" + literal.String.Quote(name) + "].value")
}

// Struct is a struct whose fields keep their order and may be conditional.
type Struct []Member

// Member is a field of a Struct.
type Member interface{ member() }

// Field is a field of a Struct.
type Field struct {
	Name  string
	Value any
}

// IfMember is a group of fields present when Cond holds.
type IfMember struct {
	Cond    Expr
	Members Struct
}

func (Field) member()    {}
func (IfMember) member() {}

// If is the fields present when cond holds.
func If(cond Expr, members ...Member) IfMember { return IfMember{Cond: cond, Members: members} }

// And is its values unified: And{Expr("kube.#Apply"), Struct{...}}.
type And []any

// Let is a let binding: in a Struct, at the top of the file, or in a status.
type Let struct {
	Name  string
	Value Expr
}

func (Let) member() {}

// File is what surrounds a definition: its imports, lets and #definitions.
type File struct {
	Imports     []string
	Lets        []Let
	StatusLets  []Let
	Definitions map[string]Expr
}

// roles maps each generated role type to its schema type.
var roles = map[reflect.Type]string{
	reflect.TypeOf(Component{}):    "#Component",
	reflect.TypeOf(Trait{}):        "#Trait",
	reflect.TypeOf(Policy{}):       "#Policy",
	reflect.TypeOf(WorkflowStep{}): "#WorkflowStep",
	reflect.TypeOf(Source{}):       "#Source",
}

// Def is one definition of a file: its name and a value of a role type.
type Def struct {
	Name  string
	Value any
}

// Emit writes def, a value of a role type, as a vela/definition file.
func Emit(name string, def any, f File) (string, error) {
	return EmitFile(f, Def{Name: name, Value: def})
}

// EmitFile writes defs as one vela/definition file sharing f's imports, lets
// and #definitions.
func EmitFile(f File, defs ...Def) (string, error) {
	var b strings.Builder
	b.WriteString("import (\n\t\"vela/definition\"\n")
	for _, i := range f.Imports {
		fmt.Fprintf(&b, "\t%q\n", i)
	}
	b.WriteString(")\n\n")
	names := make([]string, 0, len(f.Definitions))
	for n := range f.Definitions {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(&b, "%s: %s\n", n, f.Definitions[n])
	}
	for _, l := range f.Lets {
		fmt.Fprintf(&b, "let %s = %s\n", l.Name, l.Value)
	}
	for _, d := range defs {
		kind := roles[reflect.TypeOf(d.Value)]
		if kind == "" {
			return "", fmt.Errorf("%s: %T is not a role type", d.Name, d.Value)
		}
		body, err := value(reflect.ValueOf(d.Value), f.StatusLets)
		if err != nil {
			return "", fmt.Errorf("%s: %w", d.Name, err)
		}
		fmt.Fprintf(&b, "%s: definition.%s & %s\n", label(d.Name), kind, body)
	}

	parsed, err := parser.ParseFile("-", b.String(), parser.ParseComments)
	if err != nil {
		return "", fmt.Errorf("emitted CUE does not parse: %w\n%s", err, b.String())
	}
	out, err := format.Node(parsed)
	return string(out), err
}

// value writes v as CUE: Expr as is, structs by their json names, maps with
// sorted keys, zero values left out.
func value(v reflect.Value, statusLets []Let) (string, error) {
	if !v.IsValid() {
		return "", nil
	}
	if e, ok := v.Interface().(Expr); ok {
		return string(e), nil
	}
	if s, ok := v.Interface().(Struct); ok {
		return structText(s)
	}
	if a, ok := v.Interface().(And); ok {
		var parts []string
		for _, e := range a {
			s, err := value(reflect.ValueOf(e), nil)
			if err != nil {
				return "", err
			}
			parts = append(parts, s)
		}
		return strings.Join(parts, " & "), nil
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return "", nil
		}
		return value(v.Elem(), statusLets)
	case reflect.String:
		return literal.String.Quote(v.String()), nil
	case reflect.Bool, reflect.Int, reflect.Int64, reflect.Float64:
		return fmt.Sprint(v.Interface()), nil
	case reflect.Slice:
		var items []string
		for i := 0; i < v.Len(); i++ {
			s, err := value(v.Index(i), nil)
			if err != nil {
				return "", err
			}
			items = append(items, s)
		}
		return "[" + strings.Join(items, ", ") + "]", nil
	case reflect.Map:
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
		var fields []string
		for _, k := range keys {
			s, err := value(v.MapIndex(k), nil)
			if err != nil {
				return "", err
			}
			if s != "" {
				fields = append(fields, label(k.String())+": "+s)
			}
		}
		return "{\n" + strings.Join(fields, "\n") + "\n}", nil
	case reflect.Struct:
		var fields []string
		if v.Type() == reflect.TypeOf(Status{}) {
			for _, l := range statusLets {
				fields = append(fields, "let "+l.Name+" = "+string(l.Value))
			}
		}
		for i := 0; i < v.NumField(); i++ {
			tag := strings.Split(v.Type().Field(i).Tag.Get("json"), ",")[0]
			if tag == "" || tag == "-" || v.Field(i).IsZero() {
				continue
			}
			s, err := value(v.Field(i), statusLets)
			if err != nil {
				return "", err
			}
			if s != "" {
				fields = append(fields, label(tag)+": "+s)
			}
		}
		return "{\n" + strings.Join(fields, "\n") + "\n}", nil
	}
	return "", fmt.Errorf("cannot write a %s as CUE", v.Kind())
}

func structText(s Struct) (string, error) {
	var lines []string
	for _, m := range s {
		switch m := m.(type) {
		case Field:
			v, err := value(reflect.ValueOf(m.Value), nil)
			if err != nil {
				return "", err
			}
			lines = append(lines, label(m.Name)+": "+v)
		case IfMember:
			v, err := structText(m.Members)
			if err != nil {
				return "", err
			}
			lines = append(lines, "if "+string(m.Cond)+" "+v)
		case Let:
			lines = append(lines, "let "+m.Name+" = "+string(m.Value))
		}
	}
	return "{\n" + strings.Join(lines, "\n") + "\n}", nil
}

func label(s string) string {
	if ast.IsValidIdent(s) {
		return s
	}
	return literal.String.Quote(s)
}
