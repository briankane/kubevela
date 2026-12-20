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
	"reflect"
	"sort"
	"strings"
)

// kubeSpecial are the API types whose JSON form is not their Go shape.
var kubeSpecial = map[string]string{
	"Quantity":     "string | number",
	"IntOrString":  "number | string",
	"Time":         "string",
	"MicroTime":    "string",
	"Duration":     "string",
	"RawExtension": "unknown",
}

// GenerateTSKube writes Kubernetes API types as TypeScript, from their Go
// types: every field takes a literal or an expression of its type, so a
// definition can place a typed reference anywhere in a resource.
func GenerateTSKube(roots ...any) (string, error) {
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
				return fmt.Errorf("two API types named %s: %s and %s", t.Name(), prev.PkgPath(), t.PkgPath())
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
			return "", err
		}
	}
	sort.Strings(order)
	var b strings.Builder
	b.WriteString("// Code generated from the Kubernetes API types; DO NOT EDIT.\n")
	b.WriteString("import { Expr } from \"./types\";\n")
	for _, n := range order {
		t := seen[n]
		var embeds []string
		var fields []string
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
				if ft.Kind() == reflect.Struct && ft.Name() != "TypeMeta" {
					embeds = append(embeds, ft.Name())
				} else if ft.Name() == "TypeMeta" {
					fields = append(fields, "  apiVersion?: Expr<string>;", "  kind?: Expr<string>;")
				}
				continue
			}
			if name == "" {
				name = f.Name
			}
			opt := ""
			if strings.Contains(opts, "omitempty") || f.Type.Kind() == reflect.Pointer {
				opt = "?"
			}
			fields = append(fields, fmt.Sprintf("  %s%s: Expr<%s>;", tsKey(name), opt, tsKube(f.Type)))
		}
		ext := ""
		if len(embeds) > 0 {
			ext = " extends " + strings.Join(embeds, ", ")
		}
		fmt.Fprintf(&b, "\nexport interface %s%s {\n%s\n}\n", n, ext, strings.Join(fields, "\n"))
	}
	return b.String(), nil
}

func tsKube(t reflect.Type) string {
	if s, ok := kubeSpecial[t.Name()]; ok {
		return s
	}
	switch t.Kind() {
	case reflect.Pointer:
		return tsKube(t.Elem())
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return "string"
		}
		return "Array<Expr<" + tsKube(t.Elem()) + ">>"
	case reflect.Map:
		return "Record<string, Expr<" + tsKube(t.Elem()) + ">>"
	case reflect.Struct:
		return t.Name()
	}
	return "unknown"
}

func tsKey(name string) string {
	for _, r := range name {
		if !(r == '_' || r == '$' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9') {
			return fmt.Sprintf("%q", name)
		}
	}
	return name
}

// GenerateCUEKube writes Kubernetes API types as a CUE package of closed
// definitions, from their Go types: a definition building a resource against
// one has a misspelt field refused.
func GenerateCUEKube(pkg string, roots ...any) (string, error) {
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
				return fmt.Errorf("two API types named %s: %s and %s", t.Name(), prev.PkgPath(), t.PkgPath())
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
			return "", err
		}
	}
	sort.Strings(order)
	var cueType func(t reflect.Type) string
	cueType = func(t reflect.Type) string {
		switch t.Name() {
		case "Quantity":
			return "number | string"
		case "IntOrString":
			return "int | string"
		case "Time", "MicroTime", "Duration":
			return "string"
		case "RawExtension":
			return "_"
		}
		switch t.Kind() {
		case reflect.Pointer:
			return cueType(t.Elem())
		case reflect.String:
			return "string"
		case reflect.Bool:
			return "bool"
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return "int"
		case reflect.Float32, reflect.Float64:
			return "number"
		case reflect.Slice:
			if t.Elem().Kind() == reflect.Uint8 {
				return "string"
			}
			return "[..." + cueType(t.Elem()) + "]"
		case reflect.Map:
			return "{[string]: " + cueType(t.Elem()) + "}"
		case reflect.Struct:
			return "#" + t.Name()
		}
		return "_"
	}
	var fields func(t reflect.Type, b *strings.Builder)
	fields = func(t reflect.Type, b *strings.Builder) {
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
					b.WriteString("\tapiVersion?: string\n\tkind?:       string\n")
				} else if ft.Kind() == reflect.Struct {
					fields(ft, b)
				}
				continue
			}
			if name == "" {
				name = f.Name
			}
			fmt.Fprintf(b, "\t%s?: %s\n", label(name), cueType(f.Type))
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated from the Kubernetes API types; DO NOT EDIT.\n\n// Package %s is the Kubernetes API as closed definitions.\npackage %s\n", pkg, pkg)
	for _, n := range order {
		fmt.Fprintf(&b, "\n// #%s is the Kubernetes API type %s.%s.\n#%s: {\n", n, seen[n].PkgPath(), n, n)
		fields(seen[n], &b)
		b.WriteString("}\n")
	}
	return b.String(), nil
}
