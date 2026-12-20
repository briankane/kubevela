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
	"strconv"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
)

// Join writes d, a definition as data, as the vela/definition file it was
// read from: its imports, the helpers it reads, and its body under its name.
func Join(d *Definition) (string, error) {
	if d.Body == "" {
		return "", fmt.Errorf("definition %q has no body", d.Name)
	}
	src := joinedImports(d.Imports) + d.Helpers + "\n" + strconv.Quote(d.Name) + ": " + d.Body + "\n"
	f, err := parser.ParseFile(d.Name+".cue", src, parser.ParseComments)
	if err != nil {
		return "", fmt.Errorf("join %s: %w", d.Name, err)
	}
	if d.Run != "" {
		if err := joinRun(f, d); err != nil {
			return "", err
		}
	}
	// The stored definition reads the schema through the let its template
	// binds; the file reads it through the import, named as authors name it
	// where nothing else takes that name.
	alias := PackageName
	if declares(f, alias) {
		alias = schemaLet
	}
	astutil.Apply(f, func(c astutil.Cursor) bool {
		if sel, ok := c.Node().(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == schemaLet {
				sel.X = ast.NewIdent(alias)
			}
		}
		return true
	}, nil)
	spec := &ast.ImportSpec{Path: ast.NewString(importPath)}
	if alias != PackageName {
		spec.Name = ast.NewIdent(alias)
	}
	f.Decls = append([]ast.Decl{&ast.ImportDecl{Specs: []*ast.ImportSpec{spec}}}, f.Decls...)
	bs, err := format.Node(f)
	if err != nil {
		return "", fmt.Errorf("join %s: %w", d.Name, err)
	}
	return string(bs), nil
}

// joinRun puts d's program back as the run field of its body's last struct,
// where a definition writes it.
func joinRun(f *ast.File, d *Definition) error {
	x, err := parser.ParseExpr("run", "{run: {\n"+d.Run+"\n}}", parser.ParseComments)
	if err != nil {
		return fmt.Errorf("join %s: run: %w", d.Name, err)
	}
	run := x.(*ast.StructLit).Elts[0]
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.Field); ok && labelName(fd.Label) == d.Name {
			if s := lastStruct(fd.Value); s != nil {
				s.Elts = append(s.Elts, run)
				return nil
			}
		}
	}
	return fmt.Errorf("join %s: no struct in its body to hold run", d.Name)
}

// lastStruct is the last struct literal of a conjunction such as
// Role & {...}.
func lastStruct(e ast.Expr) *ast.StructLit {
	switch x := e.(type) {
	case *ast.StructLit:
		return x
	case *ast.ParenExpr:
		return lastStruct(x.X)
	case *ast.BinaryExpr:
		if s := lastStruct(x.Y); s != nil {
			return s
		}
		return lastStruct(x.X)
	}
	return nil
}

func joinedImports(entries []string) string {
	if len(entries) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("import (\n")
	for _, e := range entries {
		b.WriteString("\t" + importLine(e) + "\n")
	}
	b.WriteString(")\n\n")
	return b.String()
}

// declares is whether f declares name at its top level, or imports a
// package by it.
func declares(f *ast.File, name string) bool {
	for _, d := range f.Decls {
		switch x := d.(type) {
		case *ast.LetClause:
			if x.Ident.Name == name {
				return true
			}
		case *ast.Field:
			if l, _, _ := ast.LabelName(x.Label); l == name {
				return true
			}
		case *ast.ImportDecl:
			for _, s := range x.Specs {
				p, _ := unquote(s.Path.Value)
				if (s.Name != nil && s.Name.Name == name) || (s.Name == nil && p[strings.LastIndex(p, "/")+1:] == name) {
					return true
				}
			}
		}
	}
	return false
}

// DecompileDefinition writes d, a definition as data such as a Definition's
// spec, as code for every SDK that publishes the same definition. Its body is
// CUE as written, so the code is the SDKs' idiom for it.
func DecompileDefinition(d *Definition, bindings Bindings) (*SDKCode, error) {
	src, err := Join(d)
	if err != nil {
		return nil, err
	}
	return generateSDK(src, bindings, false, true)
}
