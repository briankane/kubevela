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
	"fmt"
	"go/format"
	"reflect"
	"sort"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/parser"
)

// A Go mirror of a type is what a typed definition builds and reads: a struct
// whose fields take a Val (a literal or a reference), a Val of itself so a
// literal of it fits anywhere one does, and an XRef type that reads its
// fields as typed references.

type mirrorField struct {
	name   string // the JSON name
	doc    string
	val    string // the field's Go type
	plain  string // the value type, inside Val or Ref
	mirror string // the mirror type a reference to the field reads through, if any
}

// refMethods are what a reference already has; a field of the same name is
// read through a method with a trailing underscore.
var refMethods = map[string]bool{"Ref": true, "Cue": true, "Default": true, "Eq": true, "Ne": true, "IsSet": true}

func writeMirror(b *strings.Builder, name, doc string, fields []mirrorField) {
	if doc != "" {
		fmt.Fprintf(b, "\n// %s %s\n", name, doc)
	} else {
		fmt.Fprintf(b, "\n// %s is generated.\n", name)
	}
	fmt.Fprintf(b, "type %s struct {\n\tValOf[%s] `json:\"-\"`\n", name, name)
	for _, f := range fields {
		if f.doc != "" {
			fmt.Fprintf(b, "\t// %s\n", f.doc)
		}
		fmt.Fprintf(b, "\t%s %s `json:\"%s,omitzero\"`\n", exported(goIdent(f.name)), f.val, f.name)
	}
	b.WriteString("}\n\n")
	fmt.Fprintf(b, "// %sRef reads a %s through its fields.\ntype %sRef struct{ Ref[%s] }\n\n", name, name, name, name)
	fmt.Fprintf(b, "// %sAt reads r through its fields.\nfunc %sAt(r Ref[%s]) %sRef { return %sRef{r} }\n", name, name, name, name, name)
	for _, f := range fields {
		m := exported(goIdent(f.name))
		if refMethods[m] {
			m += "_"
		}
		if f.mirror != "" {
			fmt.Fprintf(b, "\nfunc (r %sRef) %s() %sRef { return %sAt(Child[%s](r.Ref, %q)) }\n", name, m, f.mirror, f.mirror, f.mirror, f.name)
		} else {
			fmt.Fprintf(b, "\nfunc (r %sRef) %s() Ref[%s] { return Child[%s](r.Ref, %q) }\n", name, m, f.plain, f.plain, f.name)
		}
	}
}

// goIdent makes a JSON name a Go identifier: a character no identifier
// has starts a word, except at the start, so #apply is apply.
func goIdent(name string) string {
	var b strings.Builder
	up := false
	for _, r := range name {
		switch {
		case r == '$':
		case r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_':
			if up {
				b.WriteString(strings.ToUpper(string(r)))
				up = false
			} else {
				b.WriteRune(r)
			}
		default:
			up = b.Len() > 0
		}
	}
	return b.String()
}

// mirrorer turns the schema's model into mirrors.
type mirrorer struct {
	model   map[string]*genType
	out     *strings.Builder
	written map[string]bool
	// emit writes a mirror; Go's by default.
	emit func(name, doc string, fields []mirrorField)
	// extern are types the SDK already mirrors, referred to and not written.
	extern map[string]bool
}

// plain is t's Go type as a value; a struct gets a mirror, named owner+field
// when it is inline.
func (m *mirrorer) plain(owner, field string, t *genType) (plain, mirror string) {
	switch t.kind {
	case "expr":
		return m.plain(owner, field, t.elem)
	case "string", "enum", "cue":
		return "string", ""
	case "bool":
		return "bool", ""
	case "int":
		return "int", ""
	case "intOrString":
		return "IntOrString", ""
	case "number":
		return "float64", ""
	case "ref":
		if m.extern[t.ref] {
			return t.ref, t.ref
		}
		if r, ok := m.model[t.ref]; ok && r.kind == "struct" && !r.open {
			m.write(t.ref, "", r)
			return t.ref, t.ref
		}
		if r, ok := m.model[t.ref]; ok {
			p, _ := m.plain(owner, field, r)
			return p, ""
		}
		return "any", ""
	case "map":
		p, _ := m.plain(owner, field, t.elem)
		return "map[string]" + p, ""
	case "list":
		p, _ := m.plain(owner, field, t.elem)
		return "[]" + p, ""
	case "struct":
		if t.open && len(t.fields) == 0 {
			return "map[string]any", ""
		}
		name := owner + exported(goIdent(field))
		m.write(name, "", t)
		return name, name
	}
	return "any", ""
}

// fields are t's fields, the types it embeds flattened.
func (m *mirrorer) fields(name string, t *genType) []mirrorField {
	var out []mirrorField
	for _, e := range t.embeds {
		if et, ok := m.model[e]; ok {
			out = append(out, m.fields(name, et)...)
		}
	}
	for _, f := range t.fields {
		plain, mirror := m.plain(name, f.name, f.typ)
		out = append(out, mirrorField{name: f.name, doc: f.doc, val: "Val[" + plain + "]", plain: plain, mirror: mirror})
	}
	return out
}

func (m *mirrorer) write(name, doc string, t *genType) {
	if m.written[name] {
		return
	}
	m.written[name] = true
	if m.emit != nil {
		m.emit(name, doc, m.fields(name, t))
		return
	}
	writeMirror(m.out, name, doc, m.fields(name, t))
}

// mirrorTypes are the types written as mirrors rather than authoring types:
// the built-ins and the context registry's.
func mirrorTypes(model map[string]*genType) (map[string]bool, error) {
	out := map[string]bool{}
	defs, err := schemaDefs()
	if err != nil {
		return nil, err
	}
	for name, f := range defs {
		if ms, _ := markersOf(f); hasMarker(ms, "builtin") {
			out[strings.TrimPrefix(name, "#")] = true
		}
	}
	ctx := map[string]*genType{}
	if err := addContextTypes(ctx); err != nil {
		return nil, err
	}
	for n := range ctx {
		out[n] = true
	}
	return out, nil
}

// GenerateGo writes the schema's types as Go, for package pkg: the authoring
// types, with Val where a field takes an expression, and the built-in and
// context types as mirrors.
func GenerateGo(pkg string) (string, error) {
	model, names, err := genModel()
	if err != nil {
		return "", err
	}
	mirrors, err := mirrorTypes(model)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated from the vela/definition schema and the context registry; DO NOT EDIT.\n\npackage %s\n", pkg)
	var extra []string
	var goType func(owner string, f genField, t *genType) string
	goType = func(owner string, f genField, t *genType) string {
		switch t.kind {
		case "string", "enum":
			return "string"
		case "bool":
			return "bool"
		case "int":
			return "int64"
		case "number":
			return "float64"
		case "ref":
			return t.ref
		case "map":
			return "map[string]" + goType(owner, f, t.elem)
		case "list":
			return "[]" + goType(owner, f, t.elem)
		case "expr":
			inner := goType(owner, f, t.elem)
			if inner == "int64" {
				inner = "int"
			}
			return "Val[" + inner + "]"
		case "cue":
			return "Cue"
		case "struct":
			name := owner + exported(f.name)
			extra = append(extra, goStruct(name, t, goType))
			return name
		}
		return "any"
	}
	mb := &mirrorer{model: model, out: &strings.Builder{}, written: map[string]bool{}}
	for _, n := range names {
		t := model[n]
		if mirrors[n] {
			if t.kind == "struct" {
				mb.write(n, "", t)
			}
			continue
		}
		b.WriteString("\n")
		switch {
		case t.kind == "struct" && t.open:
			fmt.Fprintf(&b, "// %s is open: any fields beside its own.\ntype %s map[string]any\n", n, n)
		case t.kind == "struct":
			b.WriteString(goStruct(n, t, goType))
		default:
			fmt.Fprintf(&b, "type %s %s\n", n, goType(n, genField{}, t))
		}
	}
	for _, e := range extra {
		b.WriteString("\n" + e)
	}
	b.WriteString(mb.out.String())
	defs, err := schemaDefs()
	if err != nil {
		return "", err
	}
	var builtins []string
	for name, f := range defs {
		if ms, _ := markersOf(f); hasMarker(ms, "builtin") {
			builtins = append(builtins, strings.TrimPrefix(name, "#"))
		}
	}
	sort.Strings(builtins)
	for _, n := range builtins {
		fmt.Fprintf(&b, "\n// %sType is the built-in type %s, for a parameter.\nvar %sType = TypeOf[%s]{cue: %q}\n", n, n, n, n, PackageName+".#"+n)
	}
	out, err := format.Source([]byte(b.String()))
	if err != nil {
		return b.String(), err
	}
	return string(out), nil
}

// GenerateGoProviders writes the actions of provider packages, keyed by
// import path, as Go: each action's $params and $returns as mirrors, and the
// action a step passes to Task.
func GenerateGoProviders(pkg string, pkgs map[string]string) (string, error) {
	paths := make([]string, 0, len(pkgs))
	for p := range pkgs {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated from the provider packages; DO NOT EDIT.\n\npackage %s\n", pkg)
	mb := &mirrorer{model: map[string]*genType{}, out: &b, written: map[string]bool{}}
	for _, path := range paths {
		f, err := parser.ParseFile(path, pkgs[path], parser.ParseComments)
		if err != nil {
			return "", err
		}
		ns := exported(path[strings.LastIndex(path, "/")+1:])
		// CUE unifies a definition declared twice; it is bound once.
		seen := map[string]bool{}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.Field)
			if !ok || !isDefinition(fd.Label) {
				continue
			}
			s, ok := fd.Value.(*ast.StructLit)
			if !ok || !isFunction(s) {
				continue
			}
			name := ns + strings.TrimPrefix(labelName(fd.Label), "#")
			if seen[name] {
				continue
			}
			seen[name] = true
			pt, rt := &genType{kind: "struct"}, &genType{kind: "struct"}
			for _, el := range s.Elts {
				ef, ok := el.(*ast.Field)
				if !ok {
					continue
				}
				t, err := genOf(ef.Value)
				if err != nil {
					return "", err
				}
				if t.kind != "struct" {
					t = &genType{kind: "struct"}
				}
				switch labelName(ef.Label) {
				case "$params":
					pt = t
				case "$returns":
					rt = t
				}
			}
			mb.write(name+"Params", "is what "+name+" takes.", pt)
			mb.write(name+"Returns", "is what "+name+" returns.", rt)
			action := path[strings.LastIndex(path, "/")+1:] + "." + labelName(fd.Label)
			fmt.Fprintf(&b, "\n// %s is the action %s of %s.\nvar %s = NewAction[%sParams, %sReturns, %sReturnsRef](%q, %q, %sReturnsAt)\n", name, action, path, name, name, name, name, path, action, name)
			if resourceAction(pt, rt) {
				writeOfGo(&b, name, path, action, mb.fields(name+"Params", pt), mb.fields(name+"Returns", rt))
			}
		}
	}
	if err := packageSchemas(pkgs, func(path, name, def string) {
		fmt.Fprintf(&b, "\n// %s is the definition %s of %s.\nvar %s = NewPackageSchema(%q, %q)\n", name, def, path, name, path, def)
	}); err != nil {
		return "", err
	}
	if pkg != "sdk" {
		return qualifySDK(b.String())
	}
	out, err := format.Source([]byte(b.String()))
	if err != nil {
		return b.String(), err
	}
	return string(out), nil
}

// GenerateGoKube writes Kubernetes API types as Go mirrors, for package pkg,
// from their Go types.
func GenerateGoKube(pkg string, roots ...any) (string, error) {
	types, order, err := kubeMirrors(roots...)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated from the Kubernetes API types; DO NOT EDIT.\n\npackage %s\n", pkg)
	for _, n := range order {
		writeMirror(&b, n, "is the Kubernetes API type, with every field taking a Val.", types[n])
	}
	out, err := format.Source([]byte(b.String()))
	if err != nil {
		return b.String(), err
	}
	return string(out), nil
}

// kubeMirrors are the fields of each Kubernetes API type reachable from
// roots, by name, and the names in order.
func kubeMirrors(roots ...any) (map[string][]mirrorField, []string, error) {
	seen := map[string]reflect.Type{}
	var order []string
	var visit func(t reflect.Type) error
	visit = func(t reflect.Type) error {
		for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Map {
			t = t.Elem()
		}
		if t.Kind() != reflect.Struct || kubeSpecial[t.Name()] != "" {
			return nil
		}
		if prev, ok := seen[t.Name()]; ok {
			if prev != t {
				return fmt.Errorf("two API types named %s", t.Name())
			}
			return nil
		}
		seen[t.Name()] = t
		order = append(order, t.Name())
		for i := 0; i < t.NumField(); i++ {
			if err := visit(t.Field(i).Type); err != nil {
				return err
			}
		}
		return nil
	}
	for _, r := range roots {
		if err := visit(reflect.TypeOf(r)); err != nil {
			return nil, nil, err
		}
	}
	sort.Strings(order)
	var plain func(t reflect.Type) (string, string)
	plain = func(t reflect.Type) (string, string) {
		switch t.Name() {
		case "Quantity", "Time", "MicroTime", "Duration":
			return "string", ""
		case "IntOrString":
			return "IntOrString", ""
		case "RawExtension":
			return "map[string]any", ""
		}
		switch t.Kind() {
		case reflect.Pointer:
			return plain(t.Elem())
		case reflect.String:
			return "string", ""
		case reflect.Bool:
			return "bool", ""
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return "int", ""
		case reflect.Float32, reflect.Float64:
			return "float64", ""
		case reflect.Slice:
			if t.Elem().Kind() == reflect.Uint8 {
				return "string", ""
			}
			p, _ := plain(t.Elem())
			return "[]" + p, ""
		case reflect.Map:
			p, _ := plain(t.Elem())
			return "map[string]" + p, ""
		case reflect.Struct:
			return t.Name(), t.Name()
		}
		return "any", ""
	}
	var fieldsOf func(t reflect.Type) []mirrorField
	fieldsOf = func(t reflect.Type) []mirrorField {
		var out []mirrorField
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "-" {
				continue
			}
			if strings.Contains(opts, "inline") || (f.Anonymous && name == "") {
				ft := f.Type
				if ft.Kind() == reflect.Pointer {
					ft = ft.Elem()
				}
				if ft.Name() == "TypeMeta" {
					out = append(out,
						mirrorField{name: "apiVersion", val: "Val[string]", plain: "string"},
						mirrorField{name: "kind", val: "Val[string]", plain: "string"})
				} else if ft.Kind() == reflect.Struct {
					out = append(out, fieldsOf(ft)...)
				}
				continue
			}
			if name == "" {
				name = f.Name
			}
			p, m := plain(f.Type)
			out = append(out, mirrorField{name: name, val: "Val[" + p + "]", plain: p, mirror: m})
		}
		return out
	}
	types := map[string][]mirrorField{}
	for _, n := range order {
		types[n] = fieldsOf(seen[n])
	}
	return types, order, nil
}
