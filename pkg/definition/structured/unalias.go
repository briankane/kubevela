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
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
)

// unalias writes the field and value aliases in n as lets, which the SDKs
// have a term for, where the let means the same: the aliased field is
// declared once, in a struct that embeds nothing and has no comprehension
// that could declare it again, and its value does not read the alias.
//
//	S=src: "s", copy: S            let S = "s", src: S, copy: S
//	v: V={x: 1, y: V.x + 1}        v: {let V_x = 1, x: V_x, y: V_x + 1}
//
// An alias that does not fit stays as it is.
func unalias(n ast.Node) {
	ast.Walk(n, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.StructLit:
			fieldAliases(x)
		case *ast.Field:
			if a, ok := x.Value.(*ast.Alias); ok {
				if st, ok := a.Expr.(*ast.StructLit); ok && valueAlias(a.Ident.Name, st) {
					x.Value = st
				}
			}
		}
		return true
	}, nil)
}

// fieldAliases writes s's field aliases (S=src: v) as lets.
func fieldAliases(s *ast.StructLit) {
	if !plainStruct(s) {
		return
	}
	var out []ast.Decl
	for _, e := range s.Elts {
		f, ok := e.(*ast.Field)
		a, isAlias := labelAlias(f, ok)
		if !isAlias {
			out = append(out, e)
			continue
		}
		name, _ := plainLabel(a.Expr.(ast.Label))
		if declarations(s, name) != 1 || reads(f.Value, a.Ident.Name) {
			out = append(out, e)
			continue
		}
		out = append(out, &ast.LetClause{Ident: ast.NewIdent(a.Ident.Name), Expr: f.Value})
		f.Label = a.Expr.(ast.Label)
		f.Value = ast.NewIdent(a.Ident.Name)
		out = append(out, f)
	}
	s.Elts = out
}

// labelAlias is f's label alias (S=src), where f is a regular field.
func labelAlias(f *ast.Field, ok bool) (*ast.Alias, bool) {
	if !ok || f.Constraint != 0 {
		return nil, false
	}
	a, ok := f.Label.(*ast.Alias)
	if !ok {
		return nil, false
	}
	l, ok := a.Expr.(ast.Label)
	if !ok {
		return nil, false
	}
	_, ok = plainLabel(l)
	return a, ok
}

// valueAlias writes the reads of alias in st, each alias.field, as lets of
// those fields, and reports whether it did: every read must be of a field
// st declares once and plainly.
func valueAlias(alias string, st *ast.StructLit) bool {
	if !plainStruct(st) {
		return false
	}
	read := map[string]bool{}
	whole := false
	ast.Walk(st, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && isIdentNamed(sel.X, alias) {
			if name, ok := plainLabel(sel.Sel); ok {
				read[name] = true
				return false
			}
		}
		if id, ok := n.(*ast.Ident); ok && id.Name == alias {
			whole = true
		}
		return true
	}, nil)
	if whole || len(read) == 0 {
		return false
	}
	for name := range read {
		if declarations(st, name) != 1 || !ast.IsValidIdent(alias+"_"+name) || declarations(st, alias+"_"+name) != 0 {
			return false
		}
	}
	for _, e := range st.Elts {
		if f, ok := e.(*ast.Field); ok {
			if name, _ := plainLabel(f.Label); read[name] && f.Constraint != 0 {
				return false
			}
		}
	}
	letOf := func(name string) string { return alias + "_" + name }
	astutil.Apply(st, func(c astutil.Cursor) bool {
		if sel, ok := c.Node().(*ast.SelectorExpr); ok && isIdentNamed(sel.X, alias) {
			if name, ok := plainLabel(sel.Sel); ok {
				c.Replace(ast.NewIdent(letOf(name)))
			}
		}
		return true
	}, nil)
	var out []ast.Decl
	for _, e := range st.Elts {
		if f, ok := e.(*ast.Field); ok {
			if name, _ := plainLabel(f.Label); read[name] {
				out = append(out, &ast.LetClause{Ident: ast.NewIdent(letOf(name)), Expr: f.Value})
				f.Value = ast.NewIdent(letOf(name))
			}
		}
		out = append(out, e)
	}
	st.Elts = out
	return true
}

// plainStruct is whether s holds only fields, lets and comments: nothing
// that could declare one of its fields again.
func plainStruct(s *ast.StructLit) bool {
	for _, e := range s.Elts {
		switch e.(type) {
		case *ast.Field, *ast.LetClause, *ast.CommentGroup:
		default:
			return false
		}
	}
	return true
}

// declarations is how often s declares a field or let named name.
func declarations(s *ast.StructLit, name string) int {
	n := 0
	for _, e := range s.Elts {
		switch x := e.(type) {
		case *ast.Field:
			l := x.Label
			if a, ok := l.(*ast.Alias); ok {
				if al, ok := a.Expr.(ast.Label); ok {
					l = al
				}
			}
			if got, ok := plainLabel(l); ok && got == name {
				n++
			}
		case *ast.LetClause:
			if x.Ident.Name == name {
				n++
			}
		}
	}
	return n
}

// reads is whether e refers to name.
func reads(e ast.Node, name string) bool {
	found := false
	ast.Walk(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	}, nil)
	return found
}
