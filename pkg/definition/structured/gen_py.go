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
	"sort"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/parser"
)

// The Python mirrors are the Go mirrors' model printed as Python: a dataclass
// whose fields take a Val (a literal, or a Ref), and an XRef class reading
// its fields as typed references through properties.

var pyKeywords = map[string]bool{
	"False": true, "None": true, "True": true, "and": true, "as": true, "assert": true, "async": true,
	"await": true, "break": true, "class": true, "continue": true, "def": true, "del": true, "elif": true,
	"else": true, "except": true, "finally": true, "for": true, "from": true, "global": true, "if": true,
	"import": true, "in": true, "is": true, "lambda": true, "nonlocal": true, "not": true, "or": true,
	"pass": true, "raise": true, "return": true, "try": true, "while": true, "with": true, "yield": true,
}

// pyRefMethods are what a Ref already has; a field of the same name is read
// through a property with a trailing underscore.
var pyRefMethods = map[string]bool{"cue": true, "default": true, "eq": true, "ne": true, "is_set": true, "is_unset": true, "with_": true,
	"gt": true, "ge": true, "lt": true, "le": true, "and_": true, "or_": true, "not_": true, "get": true, "returns": true}

// pyName is a JSON name as a Python identifier: a keyword gets a trailing
// underscore, which publishing strips.
func pyName(name string) string {
	n := goIdent(name)
	if pyKeywords[n] {
		return n + "_"
	}
	return n
}

// pyType is a Go mirror's plain type as Python.
func pyType(plain string) string {
	switch {
	case plain == "string":
		return "str"
	case plain == "int":
		return "int"
	case plain == "float64":
		return "float"
	case plain == "bool":
		return "bool"
	case plain == "any":
		return "Any"
	case strings.HasPrefix(plain, "map[string]"):
		return "Mapping[str, " + pyType(strings.TrimPrefix(plain, "map[string]")) + "]"
	case strings.HasPrefix(plain, "[]"):
		return "Sequence[" + pyType(strings.TrimPrefix(plain, "[]")) + "]"
	}
	return plain
}

// pyFieldType is a field's type: a Val of its type, a sequence or mapping of
// Vals so a literal collection may hold references too.
func pyFieldType(plain string) string {
	switch {
	case strings.HasPrefix(plain, "map[string]"):
		inner := strings.TrimPrefix(plain, "map[string]")
		return "Val[Mapping[str, Val[" + pyType(inner) + "]]]"
	case strings.HasPrefix(plain, "[]"):
		inner := strings.TrimPrefix(plain, "[]")
		return "Val[Sequence[Val[" + pyType(inner) + "]]]"
	}
	return "Val[" + pyType(plain) + "]"
}

func writeMirrorPy(b *strings.Builder, name, doc string, fields []mirrorField) {
	fmt.Fprintf(b, "\n\n@dataclass\nclass %s:\n", name)
	if doc != "" {
		fmt.Fprintf(b, "    \"\"\"%s %s\"\"\"\n\n", name, doc)
	}
	if len(fields) == 0 {
		b.WriteString("    pass\n")
	}
	for _, f := range fields {
		fmt.Fprintf(b, "    %s: Optional[%s] = None\n", pyName(f.name), pyFieldType(f.plain))
	}
	fmt.Fprintf(b, "\n\nclass %sRef(Ref[\"%s\"]):\n    \"\"\"Reads a %s through its fields.\"\"\"\n", name, name, name)
	if len(fields) == 0 {
		b.WriteString("\n    pass\n")
	}
	for _, f := range fields {
		prop := pyName(f.name)
		if pyRefMethods[prop] {
			prop += "_"
		}
		if f.mirror != "" {
			fmt.Fprintf(b, "\n    @property\n    def %s(self) -> %sRef:\n        return %sRef(self._child(%q))\n", prop, f.mirror, f.mirror, f.name)
		} else {
			fmt.Fprintf(b, "\n    @property\n    def %s(self) -> Ref[%s]:\n        return Ref(self._child(%q))\n", prop, pyType(f.plain), f.name)
		}
	}
}

const pyHeader = `# Code generated from %s; DO NOT EDIT.
from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Mapping, Optional, Sequence

from .core import Action, IntOrString, Ref, TypeOf, Val
`

// GeneratePython writes the schema's built-in types, the status, and the
// context registry's types as Python mirrors.
func GeneratePython() (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, pyHeader, "the vela/definition schema and the context registry")
	builtins, err := schemaMirrors(&b, func(name, doc string, fields []mirrorField) {
		writeMirrorPy(&b, name, doc, fields)
	})
	if err != nil {
		return "", err
	}
	for _, n := range builtins {
		fmt.Fprintf(&b, "\n\n%sType: TypeOf[%s] = TypeOf(%q)\n\"\"\"The built-in type %s, for a parameter.\"\"\"\n", n, n, PackageName+".#"+n, n)
	}
	return b.String(), nil
}

// GeneratePyKube writes Kubernetes API types as Python mirrors.
func GeneratePyKube(roots ...any) (string, error) {
	types, order, err := kubeMirrors(roots...)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, pyHeader, "the Kubernetes API types")
	for _, n := range order {
		writeMirrorPy(&b, n, "is the Kubernetes API type, every field taking a Val.", types[n])
	}
	return b.String(), nil
}

// GeneratePyProviders writes provider packages' actions as Python: each
// action's $params and $returns as mirrors, and the action a step's run
// tasks, typed by what it returns.
func GeneratePyProviders(pkgs map[string]string) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, pyHeader, "the provider packages")
	mb := &mirrorer{model: map[string]*genType{}, out: &b, written: map[string]bool{}, emit: func(name, doc string, fields []mirrorField) {
		writeMirrorPy(&b, name, doc, fields)
	}}
	anyOf := false
	err := providerActions(pkgs, func(path, name, action string, pt, rt *genType) {
		mb.write(name+"Params", "is what "+name+" takes.", pt)
		mb.write(name+"Returns", "is what "+name+" returns.", rt)
		if resourceAction(pt, rt) {
			anyOf = true
			writeOfPy(&b, name, mb.fields(name+"Params", pt), mb.fields(name+"Returns", rt))
			fmt.Fprintf(&b, "\n\n%s: %sAction = %sAction(%q, %q, %sReturnsRef)\n\"\"\"The action %s of %s.\"\"\"\n", name, name, name, path, action, name, action, path)
			return
		}
		fmt.Fprintf(&b, "\n\n%s: Action[%sParams, %sReturnsRef] = Action(%q, %q, %sReturnsRef)\n\"\"\"The action %s of %s.\"\"\"\n", name, name, name, path, action, name, action, path)
	})
	if err != nil {
		return "", err
	}
	if anyOf {
		out := strings.Replace(b.String(), "from typing import Any, Mapping, Optional, Sequence\n", "from typing import Any, Callable, Generic, Mapping, Optional, Sequence, TypeVar\n", 1)
		i := strings.Index(out, "\n\n\n")
		out = out[:i] + "\n\n_W = TypeVar(\"_W\")\n_WR = TypeVar(\"_WR\")" + out[i:]
		b.Reset()
		b.WriteString(out)
	}
	var schemas strings.Builder
	err = packageSchemas(pkgs, func(path, name, def string) {
		fmt.Fprintf(&schemas, "\n\n%s: SchemaType = package_schema(%q, %q)\n\"\"\"The definition %s of %s.\"\"\"\n", name, path, def, def, path)
	})
	if schemas.Len() == 0 {
		return b.String(), err
	}
	out := strings.Replace(b.String(), "from .core import", "from .define import SchemaType, package_schema\nfrom .core import", 1)
	return out + schemas.String(), err
}

// schemaMirrors writes the schema's and the context registry's types with
// emit, and is the names of the built-in types a parameter can be of.
func schemaMirrors(b *strings.Builder, emit func(name, doc string, fields []mirrorField)) ([]string, error) {
	model, names, err := genModel()
	if err != nil {
		return nil, err
	}
	mirrors, err := mirrorTypes(model)
	if err != nil {
		return nil, err
	}
	mirrors["Status"] = true
	mb := &mirrorer{model: model, out: b, written: map[string]bool{}, emit: emit}
	for _, n := range names {
		if t := model[n]; mirrors[n] && t.kind == "struct" {
			mb.write(n, "", t)
		}
	}
	defs, err := schemaDefs()
	if err != nil {
		return nil, err
	}
	var builtins []string
	for name, f := range defs {
		if ms, _ := markersOf(f); hasMarker(ms, "builtin") {
			builtins = append(builtins, strings.TrimPrefix(name, "#"))
		}
	}
	sort.Strings(builtins)
	return builtins, nil
}

// packageSchemas calls each with every definition of pkgs that is not an
// action, such as k8s.#Service, keyed by import path, in order: its binding
// name and its CUE name.
func packageSchemas(pkgs map[string]string, each func(path, name, def string)) error {
	paths := make([]string, 0, len(pkgs))
	for p := range pkgs {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, path := range paths {
		f, err := parser.ParseFile(path, pkgs[path], parser.ParseComments)
		if err != nil {
			return err
		}
		last := path[strings.LastIndex(path, "/")+1:]
		seen := map[string]bool{}
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.Field); ok && isAction(fd) {
				seen[labelName(fd.Label)] = true
			}
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.Field)
			if !ok || !isDefinition(fd.Label) || seen[labelName(fd.Label)] {
				continue
			}
			seen[labelName(fd.Label)] = true
			each(path, exported(last)+strings.TrimPrefix(labelName(fd.Label), "#"), last+"."+labelName(fd.Label))
		}
	}
	return nil
}

// isFunction is whether s is a package's function: an action a provider
// runs (#do), or one written in CUE alone, which takes $params all the same.
func isFunction(s *ast.StructLit) bool {
	return hasField(s, "#do") || hasField(s, "$params")
}

// isAction is whether fd declares a function of its package.
func isAction(fd *ast.Field) bool {
	s, ok := fd.Value.(*ast.StructLit)
	return ok && isDefinition(fd.Label) && isFunction(s)
}

// providerActions calls each with every action of pkgs, keyed by import
// path, in order: its binding name, its CUE name, and the types of its
// $params and $returns.
func providerActions(pkgs map[string]string, each func(path, name, action string, params, returns *genType)) error {
	paths := make([]string, 0, len(pkgs))
	for p := range pkgs {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, path := range paths {
		f, err := parser.ParseFile(path, pkgs[path], parser.ParseComments)
		if err != nil {
			return err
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
					return err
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
			each(path, name, path[strings.LastIndex(path, "/")+1:]+"."+labelName(fd.Label), pt, rt)
		}
	}
	return nil
}
