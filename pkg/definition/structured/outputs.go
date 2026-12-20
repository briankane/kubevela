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
)

// step is one selection on a path read from context: a field, or any element
// of a list or any value of a struct.
type step struct {
	field string
	any   bool
}

// checkOutputReads refuses a read of a field the rendered objects' types do
// not have: context.output against the output slot's type and
// context.outputs.<name> against that output's resource. A read under a guard
// (out.status.readyReplicas != _|_) is false for a field the type has not
// got, as for one not yet set, so it is checked from the source: each path
// read from context, through lets and loops, in the definition and the pieces
// it reads. Untyped resources are open, and allow every read.
func checkOutputReads(def cue.Value, d *Definition, top []ast.Decl, body ast.Expr) error {
	path, ok := d.Slots["output"]
	if !ok {
		return nil
	}
	output := def.LookupPath(cue.ParsePath(path))
	var outputs cue.Value
	if p, ok := d.Slots["outputs"]; ok {
		outputs = def.LookupPath(cue.ParsePath(p))
	}
	typeOf := func(chain []step) (cue.Value, []step, string, bool) {
		if len(chain) == 0 || chain[0].any {
			return cue.Value{}, nil, "", false
		}
		switch chain[0].field {
		case "output":
			return output, chain[1:], "context.output", true
		case "outputs":
			if len(chain) < 2 || chain[1].any || !outputs.Exists() {
				return cue.Value{}, nil, "", false
			}
			res := outputs.LookupPath(cue.MakePath(cue.Str(chain[1].field).Optional(), cue.Str("resource")))
			return res, chain[2:], "context.outputs." + chain[1].field, res.Exists()
		}
		return cue.Value{}, nil, "", false
	}

	var errs []string
	seen := map[string]bool{}
	check := func(chain []step) {
		t, rest, read, ok := typeOf(chain)
		if !ok {
			return
		}
		for _, s := range rest {
			if s.any {
				read += "[_]"
			} else {
				read += "." + s.field
			}
			switch k := t.IncompleteKind(); {
			case s.any && k&cue.ListKind != 0:
				t = t.LookupPath(cue.MakePath(cue.AnyIndex))
			case s.any:
				t = t.LookupPath(cue.MakePath(cue.AnyString))
			case k&cue.StructKind == 0:
				return
			case !t.Allows(cue.Str(s.field)):
				if !seen[read] {
					seen[read] = true
					errs = append(errs, fmt.Sprintf("reads %s: %s is not a field of the resource's type", read, s.field))
				}
				return
			default:
				t = t.LookupPath(cue.MakePath(cue.Str(s.field).Optional()))
			}
			if !t.Exists() {
				return
			}
		}
	}

	// scopes binds the lets and loop values in scope to the path they read
	// from context, or to nil where they read something else.
	var scopes []map[string][]step
	lookup := func(name string) ([]step, bool) {
		for i := len(scopes) - 1; i >= 0; i-- {
			if c, ok := scopes[i][name]; ok {
				return c, c != nil
			}
		}
		return nil, false
	}
	var resolve func(e ast.Expr) ([]step, bool)
	resolve = func(e ast.Expr) ([]step, bool) {
		switch e := e.(type) {
		case *ast.Ident:
			if e.Name == "context" {
				if _, shadowed := lookup("context"); !shadowed {
					return []step{}, true
				}
			}
			return lookup(e.Name)
		case *ast.ParenExpr:
			return resolve(e.X)
		case *ast.SelectorExpr:
			c, ok := resolve(e.X)
			if !ok {
				return nil, false
			}
			return append(append([]step{}, c...), step{field: labelName(e.Sel)}), true
		case *ast.IndexExpr:
			c, ok := resolve(e.X)
			if !ok {
				return nil, false
			}
			s := step{any: true}
			if b, ok := e.Index.(*ast.BasicLit); ok {
				if name, err := unquote(b.Value); err == nil {
					s = step{field: name}
				}
			}
			return append(append([]step{}, c...), s), true
		}
		return nil, false
	}
	bind := func(scope map[string][]step, name string, e ast.Expr, elem bool) {
		c, ok := resolve(e)
		if !ok {
			scope[name] = nil
			return
		}
		if elem {
			c = append(append([]step{}, c...), step{any: true})
		}
		scope[name] = c
	}
	// open scopes a struct's lets, bound before its fields are walked since a
	// let may be read above where it is written.
	open := func(decls []ast.Decl) {
		scope := map[string][]step{}
		scopes = append(scopes, scope)
		for range 2 {
			for _, d := range decls {
				if l, ok := d.(*ast.LetClause); ok {
					bind(scope, l.Ident.Name, l.Expr, false)
				}
			}
		}
	}
	var before func(ast.Node) bool
	after := func(n ast.Node) {
		switch n.(type) {
		case *ast.StructLit, *ast.File:
			scopes = scopes[:len(scopes)-1]
		}
	}
	before = func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.StructLit:
			open(n.Elts)
		case *ast.File:
			open(n.Decls)
		case *ast.Comprehension:
			scope := map[string][]step{}
			scopes = append(scopes, scope)
			for _, c := range n.Clauses {
				switch c := c.(type) {
				case *ast.ForClause:
					ast.Walk(c.Source, before, after)
					if c.Key != nil {
						scope[c.Key.Name] = nil
					}
					if c.Value != nil {
						bind(scope, c.Value.Name, c.Source, true)
					}
				case *ast.LetClause:
					ast.Walk(c.Expr, before, after)
					bind(scope, c.Ident.Name, c.Expr, false)
				case *ast.IfClause:
					ast.Walk(c.Condition, before, after)
				}
			}
			ast.Walk(n.Value, before, after)
			scopes = scopes[:len(scopes)-1]
			return false
		case *ast.SelectorExpr, *ast.IndexExpr:
			c, ok := resolve(n.(ast.Expr))
			if !ok {
				return true
			}
			check(c)
			if ix, isIndex := n.(*ast.IndexExpr); isIndex {
				ast.Walk(ix.Index, before, after)
			}
			return false
		}
		return true
	}
	// The file carries only the pieces the definition reads.
	ast.Walk(&ast.File{Decls: append(append([]ast.Decl{}, top...), &ast.EmbedDecl{Expr: body})}, before, after)
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}
