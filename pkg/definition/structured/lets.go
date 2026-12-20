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

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// unreadLets are the names of the lets of f's structs that nothing reads, in
// source order.
// CUE refuses such a let, and v0.14 panics validating one in a policy.
func unreadLets(f *ast.File) []string {
	var out []string
	for _, l := range unread(f) {
		out = append(out, l.Ident.Name)
	}
	return out
}

func unread(f *ast.File) []*ast.LetClause {
	astutil.Resolve(f, func(token.Pos, string, ...interface{}) {})
	var lets []*ast.LetClause
	read := map[*ast.LetClause]bool{}
	collect := func(decls []ast.Decl) {
		for _, d := range decls {
			if l, ok := d.(*ast.LetClause); ok {
				lets = append(lets, l)
			}
		}
	}
	collect(f.Decls)
	ast.Walk(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.StructLit:
			collect(x.Elts)
		case *ast.Ident:
			if l, ok := x.Node.(*ast.LetClause); ok && l.Ident != x {
				read[l] = true
			}
		}
		return true
	}, nil)
	var out []*ast.LetClause
	for _, l := range lets {
		if !read[l] {
			out = append(out, l)
		}
	}
	return out
}

// dropUnreadLets is src without the lets of its structs that nothing reads,
// once dropping one leaves no other unread. A let is never evaluated
// unread, so the program means the same.
func dropUnreadLets(src string) (string, error) {
	for {
		f, err := parser.ParseFile("-", src, parser.ParseComments)
		if err != nil {
			return "", err
		}
		drop := map[*ast.LetClause]bool{}
		for _, l := range unread(f) {
			drop[l] = true
		}
		dropped := false
		keep := func(decls []ast.Decl) []ast.Decl {
			kept := decls[:0]
			for _, e := range decls {
				if l, ok := e.(*ast.LetClause); ok && drop[l] {
					dropped = true
					continue
				}
				kept = append(kept, e)
			}
			return kept
		}
		f.Decls = keep(f.Decls)
		ast.Walk(f, func(n ast.Node) bool {
			if s, ok := n.(*ast.StructLit); ok {
				s.Elts = keep(s.Elts)
			}
			return true
		}, nil)
		if !dropped {
			return src, nil
		}
		bs, err := format.Node(f)
		if err != nil {
			return "", err
		}
		src = string(bs)
	}
}

// renameClashingLets renames each let of s that shares its name with a field
// under s, which CUE refuses, to a name nothing in s uses, and the reads of
// it with it.
func renameClashingLets(s *ast.StructLit) {
	for _, d := range s.Elts {
		l, ok := d.(*ast.LetClause)
		if !ok || !fieldUnder(s, l.Ident.Name) {
			continue
		}
		from, to := l.Ident.Name, "_"+l.Ident.Name
		for i := 2; namedUnder(s, to); i++ {
			to = fmt.Sprintf("_%s%d", from, i)
		}
		for _, e := range s.Elts {
			renameRead(e, from, to)
		}
		l.Ident = ast.NewIdent(to)
	}
}

// fieldUnder is whether a field anywhere under s is named name.
func fieldUnder(s *ast.StructLit, name string) bool {
	found := false
	ast.Walk(s, func(n ast.Node) bool {
		if f, ok := n.(*ast.Field); ok {
			if l, ok := plainLabel(f.Label); ok && l == name {
				found = true
			}
		}
		return !found
	}, nil)
	return found
}

// namedUnder is whether any identifier under s is name.
func namedUnder(s *ast.StructLit, name string) bool {
	found := false
	ast.Walk(s, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	}, nil)
	return found
}

// renameRead renames each read of from under n to to, but for the reads
// inside a struct declaring from or a comprehension binding it, which are
// of that.
func renameRead(n ast.Node, from, to string) {
	astutil.Apply(n, func(c astutil.Cursor) bool {
		switch x := c.Node().(type) {
		case *ast.StructLit:
			return declarations(x, from) == 0
		case *ast.Comprehension:
			for _, cl := range x.Clauses {
				if f, ok := cl.(*ast.ForClause); ok && (isIdentNamed(f.Key, from) || isIdentNamed(f.Value, from)) {
					renameRead(f.Source, from, to)
					return false
				}
			}
		case *ast.Ident:
			if x.Name != from {
				return true
			}
			switch p := c.Parent().Node().(type) {
			case *ast.Field:
				if p.Label == ast.Label(x) {
					return true
				}
			case *ast.SelectorExpr:
				if p.Sel == ast.Label(x) {
					return true
				}
			case *ast.LetClause:
				if p.Ident == x {
					return true
				}
			}
			c.Replace(ast.NewIdent(to))
		}
		return true
	}, nil)
}
