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

package definition

import (
	"strings"
	"sync"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
)

// letField prefixes the hidden field that holds a let's value.
const letField = "_vela_let_"

// heldLets caches callableLets by template.
var heldLets sync.Map

// callableLets is a template with the value of each let a struct declares
// that reads an imported package held in a hidden field the let reads, so a
// provider call held in a let is resolved: CueX resolves the calls it finds
// in fields, hidden ones too, and never looks inside a let. Other lets stay
// as written, since a patch is applied as syntax, where a let's hidden field
// is not carried. A template with no such let, or one that does not parse,
// is returned as it is.
func callableLets(src string) string {
	if !strings.Contains(src, "let ") {
		return src
	}
	if out, ok := heldLets.Load(src); ok {
		return out.(string)
	}
	out := src
	if f, err := parser.ParseFile("template", src, parser.ParseComments); err == nil {
		pkgs := importNames(f)
		changed := false
		hold := func(decls []ast.Decl) []ast.Decl {
			var elts []ast.Decl
			for _, d := range decls {
				l, ok := d.(*ast.LetClause)
				if !ok || !readsPackage(l.Expr, pkgs) {
					elts = append(elts, d)
					continue
				}
				changed = true
				field := ast.NewIdent(letField + l.Ident.Name)
				elts = append(elts,
					&ast.LetClause{Ident: l.Ident, Expr: ast.NewIdent(field.Name)},
					&ast.Field{Label: field, Value: l.Expr})
			}
			return elts
		}
		f.Decls = hold(f.Decls)
		astutil.Apply(f, func(c astutil.Cursor) bool {
			if s, ok := c.Node().(*ast.StructLit); ok {
				s.Elts = hold(s.Elts)
			}
			return true
		}, nil)
		if bs, err := format.Node(f); changed && err == nil {
			out = string(bs)
		}
	}
	heldLets.Store(src, out)
	return out
}

// importNames are the names a file's imports are read by.
func importNames(f *ast.File) map[string]bool {
	out := map[string]bool{}
	for _, spec := range f.Imports {
		if spec.Name != nil {
			out[spec.Name.Name] = true
			continue
		}
		p := strings.Trim(spec.Path.Value, `"`)
		p, _, _ = strings.Cut(p, ":")
		out[p[strings.LastIndex(p, "/")+1:]] = true
	}
	return out
}

// readsPackage reports whether x selects from one of pkgs.
func readsPackage(x ast.Expr, pkgs map[string]bool) bool {
	found := false
	ast.Walk(x, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := s.X.(*ast.Ident); ok && pkgs[id.Name] {
				found = true
			}
		}
		return !found
	}, nil)
	return found
}
