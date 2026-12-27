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

// Package structured turns a definition written against the vela/definition
// schema into the header-and-template form every other part of KubeVela reads.
package structured

import (
	_ "embed"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/token"
)

// Schema is the vela/definition package.
//
//go:embed schema.cue
var Schema string

// PackageName is the name the schema is registered under, imported as vela/definition.
const PackageName = "definition"

const importPath = "vela/" + PackageName

// kinds maps each role's schema type to its directory under schemas/.
var kinds = map[string]string{
	"#Component":     "component",
	"#Trait":         "trait",
	"#Policy":        "policy",
	"#WorkflowStep":  "workflowstep",
	"#Source":        "source",
	"#Trigger":       "trigger",
	"#TriggerAction": "action",
}

func definitionImport(f *ast.File) string {
	for _, spec := range f.Imports {
		if path, err := literal.Unquote(spec.Path.Value); err == nil && path == importPath {
			if spec.Name != nil {
				return spec.Name.Name
			}
			return PackageName
		}
	}
	return ""
}

// closure is decls preceded by the members of pool they read, transitively,
// in pool order.
func closure(pool, decls []ast.Decl) []ast.Decl {
	need := map[string]bool{}
	for _, d := range decls {
		for n := range references(d) {
			need[n] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for _, p := range pool {
			if n := declName(p); need[n] {
				for r := range references(p) {
					if !need[r] {
						need[r], changed = true, true
					}
				}
			}
		}
	}
	var out []ast.Decl
	for _, p := range pool {
		if need[declName(p)] {
			out = append(out, p)
		}
	}
	return append(out, decls...)
}

func declName(d ast.Decl) string {
	switch d := d.(type) {
	case *ast.LetClause:
		return d.Ident.Name
	case *ast.Field:
		return labelName(d.Label)
	}
	return ""
}

// references are the identifiers n reads, labels and selectors aside.
func references(n ast.Node) map[string]bool {
	refs := map[string]bool{}
	astutil.Apply(n, func(c astutil.Cursor) bool {
		id, ok := c.Node().(*ast.Ident)
		if !ok {
			return true
		}
		switch p := c.Parent().Node().(type) {
		case *ast.Field:
			if p.Label == id {
				return true
			}
		case *ast.SelectorExpr:
			if p.Sel == id {
				return true
			}
		case *ast.LetClause:
			if p.Ident == id {
				return true
			}
		}
		refs[id.Name] = true
		return true
	}, nil)
	return refs
}

func usedImports(specs []*ast.ImportSpec, decls []ast.Decl) []*ast.ImportSpec {
	used := map[string]bool{}
	for _, d := range decls {
		for n := range references(d) {
			used[n] = true
		}
	}
	var out []*ast.ImportSpec
	for _, s := range specs {
		name := ""
		if s.Name != nil {
			name = s.Name.Name
		} else if p, err := literal.Unquote(s.Path.Value); err == nil {
			name = p[strings.LastIndex(p, "/")+1:]
		}
		if used[name] {
			// Fresh, so imports gathered from several files print one a line.
			spec := &ast.ImportSpec{Name: s.Name, Path: ast.NewString(strings.Trim(s.Path.Value, `"`))}
			ast.SetRelPos(spec, token.Newline)
			out = append(out, spec)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path.Value < out[j].Path.Value })
	return out
}

// rewriteParams turns params.<name>.value into parameter.<name> across the
// definition, and refuses any other read of params.

func isDefinition(l ast.Label) bool { return strings.HasPrefix(labelName(l), "#") }

// isShared is whether a top-level field is a piece the file's definitions
// share rather than a definition: a #definition or a hidden field. A hidden
// field is how a mixin is shared across the files of a directory, since a
// let is visible only in its own file.
func isShared(l ast.Label) bool {
	n := labelName(l)
	return strings.HasPrefix(n, "#") || strings.HasPrefix(n, "_")
}

func labelName(l ast.Label) string {
	switch l := l.(type) {
	case *ast.Ident:
		return l.Name
	case *ast.BasicLit:
		if s, err := literal.Unquote(l.Value); err == nil {
			return s
		}
		return l.Value
	}
	return fmt.Sprintf("%T", l)
}

// Hidden is the hidden field name of v. A hidden field is scoped to its
// package, and a program importing a provider package is compiled as a named
// one, so the field is found by its name rather than looked up under a
// package path.
func Hidden(v cue.Value, name string) cue.Value {
	it, err := v.Fields(cue.Hidden(true), cue.Optional(true))
	if err != nil {
		return cue.Value{}
	}
	for it.Next() {
		if it.Selector().String() == name {
			return it.Value()
		}
	}
	return cue.Value{}
}

// importEntry is s as Definition.Imports holds it: the path, or, for a
// package imported under another name, the name and path as CUE writes them.
func importEntry(s *ast.ImportSpec) string {
	path, _ := literal.Unquote(s.Path.Value)
	if s.Name != nil {
		return s.Name.Name + " " + strconv.Quote(path)
	}
	return path
}

// importParts are an import entry's name, empty where it has none, and path.
func importParts(entry string) (name, path string) {
	if n, p, ok := strings.Cut(entry, " "); ok {
		if path, err := literal.Unquote(p); err == nil {
			return n, path
		}
	}
	return "", entry
}

// importLine is an import entry as a line of an import block.
func importLine(entry string) string {
	name, path := importParts(entry)
	if name != "" {
		return name + " " + strconv.Quote(path)
	}
	return strconv.Quote(path)
}
