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
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
	"k8s.io/apimachinery/pkg/runtime"
)

// parsedFile is a vela/definition file taken apart: its other imports, the
// lets and #definitions it shares, and its one definition.
type parsedFile struct {
	alias   string
	imports []*ast.ImportSpec
	top     []ast.Decl
	name    ast.Label
	body    ast.Expr
	role    string // the schema type, such as #Component
	kind    string // its directory under schemas/, such as component
}

// parse takes src apart, with references to the schema requalified to the
// let the stored template binds it to. ok is false when src is not written
// against vela/definition.
func parse(src string) (*parsedFile, bool, error) {
	f, err := parser.ParseFile("-", src, parser.ParseComments)
	if err != nil {
		return nil, false, err
	}
	p := &parsedFile{alias: definitionImport(f)}
	if p.alias == "" {
		return nil, false, nil
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.ImportDecl:
			for _, s := range d.Specs {
				if path, _ := unquote(s.Path.Value); path != importPath {
					p.imports = append(p.imports, s)
				}
			}
		case *ast.LetClause:
			p.top = append(p.top, d)
		case *ast.Field:
			if isShared(d.Label) {
				p.top = append(p.top, d)
				continue
			}
			if p.body != nil {
				return nil, true, fmt.Errorf("%s: one definition per file", labelName(d.Label))
			}
			p.name, p.body = d.Label, d.Value
		}
	}
	if p.body == nil {
		return nil, true, fmt.Errorf("imports %s but declares no definition", importPath)
	}
	role, ok := kindOf(p.body, p.alias, topDefinitions(p.top), nil)
	if !ok {
		return nil, true, fmt.Errorf("%s: not a role of %s, directly or through a let or #definition", labelName(p.name), importPath)
	}
	p.role, p.kind = role, kinds[role]
	for _, d := range append(p.top, p.body) {
		requalify(d, p.alias)
	}
	return p, true, nil
}

// ErrNotSynthesized is returned by Read for a role the synthesizer does not
// write yet; Convert handles it.
var ErrNotSynthesized = fmt.Errorf("role not synthesized")

// Read evaluates a vela/definition file against the schema and returns the
// definition as data, with each parameter's type and default as written.
func Read(src string, compile Compile) (*Definition, bool, error) {
	pf, ok, err := parse(src)
	if !ok || err != nil {
		return nil, ok, err
	}
	if pf.kind != "component" {
		return nil, true, ErrNotSynthesized
	}
	name := labelName(pf.name)
	d := &Definition{Role: pf.kind, Name: name}
	for _, s := range pf.imports {
		path, _ := unquote(s.Path.Value)
		d.Imports = append(d.Imports, path)
	}
	if d.Prelude, err = nodeText(&ast.File{Decls: pf.top}); err != nil {
		return nil, true, err
	}
	if d.Body, err = nodeText(pf.body); err != nil {
		return nil, true, err
	}

	v, err := compile(importsText(d.Imports) + schemaText() + d.Prelude + "\n_def: " + schemaLet + "." + pf.role + " & " + d.Body + "\ncontext: {...}\n")
	if err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}
	def := v.LookupPath(cue.MakePath(cue.Hid("_def", "_")))
	if err := def.Validate(); err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}
	if err := readHeader(def, d); err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}
	if d.Params, err = readParams(def.LookupPath(cue.ParsePath("params"))); err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}
	for _, f := range []string{"healthy", "message", "details"} {
		if def.LookupPath(cue.MakePath(cue.Str("status"), cue.Str(f))).Exists() {
			d.Status = append(d.Status, f)
		}
	}
	return d, true, nil
}

func readHeader(def cue.Value, d *Definition) error {
	str := func(path string) string {
		s, _ := def.LookupPath(cue.ParsePath(path)).String()
		return s
	}
	d.Description, d.Alias = str("description"), str("alias")
	if v := def.LookupPath(cue.ParsePath("attributes")); v.Exists() {
		bs, err := v.MarshalJSON()
		if err != nil {
			return fmt.Errorf("attributes: %w", err)
		}
		d.Attributes = &runtime.RawExtension{Raw: bs}
	}
	for path, into := range map[string]any{"labels": &d.Labels, "annotations": &d.Annotations} {
		if v := def.LookupPath(cue.ParsePath(path)); v.Exists() {
			if err := v.Decode(into); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
	}
	if v := def.LookupPath(cue.ParsePath("podDisruptive")); v.Exists() {
		b, err := v.Bool()
		if err != nil {
			return fmt.Errorf("podDisruptive: %w", err)
		}
		d.PodDisruptive = &b
	}
	w := &Workload{Type: str("workload.type")}
	if v := def.LookupPath(cue.ParsePath("workload.definition")); v.Exists() {
		w.Definition = &GVK{}
		if err := v.Decode(w.Definition); err != nil {
			return fmt.Errorf("workload.definition: %w", err)
		}
	} else if w.Type != autodetect {
		// Derived only from a literal apiVersion and kind.
		api, errA := def.LookupPath(cue.ParsePath("workload.resource.apiVersion")).String()
		kind, errK := def.LookupPath(cue.ParsePath("workload.resource.kind")).String()
		if errA == nil && errK == nil {
			w.Definition = &GVK{APIVersion: api, Kind: kind}
		}
	}
	d.Workload = w
	return nil
}

// autodetect is the workload type whose kind is found at render time, so it
// has no workload definition.
const autodetect = "autodetects.core.oam.dev"

func readParams(params cue.Value) ([]Param, error) {
	it, err := params.Fields()
	if err != nil {
		return nil, err
	}
	var out []Param
	for it.Next() {
		v := it.Value()
		p := Param{Name: it.Selector().Unquoted()}
		p.Type = sourceText(v.LookupPath(cue.ParsePath("type")))
		if p.Type == "" {
			return nil, fmt.Errorf("params.%s: no type", p.Name)
		}
		if dv := v.LookupPath(cue.ParsePath("default")); dv.Exists() {
			p.Default = sourceText(dv)
		}
		str := func(f string) string { s, _ := v.LookupPath(cue.ParsePath(f)).String(); return s }
		flag := func(f string) bool { b, _ := v.LookupPath(cue.ParsePath(f)).Bool(); return b }
		p.Description, p.Short = str("description"), str("short")
		p.Required, p.Optional = flag("required"), flag("optional")
		p.Hidden, p.Immutable, p.Final = flag("hidden"), flag("immutable"), flag("final")
		out = append(out, p)
	}
	return out, nil
}

// sourceText is v as its author wrote it: the source of each of its
// conjuncts, less those the schema contributes (type!: _, default?: type).
func sourceText(v cue.Value) string {
	var parts []string
	var walk func(v cue.Value, depth int)
	walk = func(v cue.Value, depth int) {
		if op, args := v.Expr(); op == cue.AndOp && depth < 8 {
			for _, a := range args {
				walk(a, depth+1)
			}
			return
		}
		n := v.Source()
		if f, ok := n.(*ast.Field); ok {
			n = f.Value
		}
		if n == nil {
			return
		}
		text, err := nodeText(n)
		if err != nil {
			return
		}
		if t := strings.TrimSpace(text); t != "_" && t != "type" {
			parts = append(parts, t)
		}
	}
	walk(v, 0)
	return strings.Join(parts, " & ")
}

func importsText(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	specs := make([]*ast.ImportSpec, 0, len(paths))
	for _, p := range paths {
		specs = append(specs, &ast.ImportSpec{Path: ast.NewString(p)})
	}
	text, _ := nodeText(&ast.File{Decls: []ast.Decl{&ast.ImportDecl{Lparen: token.Blank.Pos(), Specs: specs, Rparen: token.Newline.Pos()}}})
	return text + "\n"
}

// schemaText binds the schema to the let a stored template reads it through.
func schemaText() string {
	return "let " + schemaLet + " = {\n" + schemaPreamble.ReplaceAllString(Schema, "") + "}\n"
}
