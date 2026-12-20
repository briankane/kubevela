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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// CUEFields is a CUE file's fields written as a document writes a spec, the
// inverse of FieldsCUE, and the packages the file imports. A value the
// encoding has no form for is written as {"$cue": "..."}, so FieldsCUE of
// the result means what the file does. Comments other than a field's doc
// comment are not kept.
func CUEFields(src string) (json.RawMessage, []string, error) {
	f, err := parser.ParseFile("fields.cue", src, parser.ParseComments)
	if err != nil {
		return nil, nil, err
	}
	var imports []string
	var decls []ast.Decl
	for _, d := range f.Decls {
		switch x := d.(type) {
		case *ast.Package, *ast.CommentGroup:
		case *ast.ImportDecl:
			for _, s := range x.Specs {
				if s.Name != nil {
					return nil, nil, fmt.Errorf("import %s is named %s: name the package by its path", s.Path.Value, s.Name.Name)
				}
				path, err := literal.Unquote(s.Path.Value)
				if err != nil {
					return nil, nil, err
				}
				imports = append(imports, path)
			}
		default:
			decls = append(decls, d)
		}
	}
	var w fieldsWriter
	if err := w.object(decls); err != nil {
		return nil, nil, err
	}
	return w.Bytes(), imports, nil
}

// errNoForm is a value the encoding has no form for: its nearest enclosing
// value is written as CUE.
var errNoForm = errors.New("no form")

type fieldsWriter struct {
	bytes.Buffer
}

// object writes decls, a struct's, as an object, or the struct as CUE where
// one of them has no form.
func (w *fieldsWriter) object(decls []ast.Decl) error {
	var inner fieldsWriter
	if err := inner.members(decls); err != nil {
		if !errors.Is(err, errNoForm) {
			return err
		}
		return w.cue(&ast.StructLit{Elts: decls})
	}
	w.Write(inner.Bytes())
	return nil
}

func (w *fieldsWriter) members(decls []ast.Decl) error {
	w.WriteByte('{')
	seen := map[string]bool{}
	embeds := 0
	first := true
	entry := func(key string, write func() error) error {
		if !first {
			w.WriteByte(',')
		}
		first = false
		w.key(key)
		return write()
	}
	embedKey := func() string {
		embeds++
		return "$embed" + strconv.Itoa(embeds)
	}
	for _, d := range decls {
		var key string
		var write func() error
		var doc, attr string
		switch x := d.(type) {
		case *ast.CommentGroup:
			continue
		case *ast.Field:
			k, err := fieldKey(x)
			if err != nil {
				return err
			}
			key, doc = k, fieldDocText(x)
			for _, a := range x.Attrs {
				attr = strings.TrimSpace(attr + " " + a.Text)
			}
			value := x.Value
			write = func() error { return w.value(value) }
		case *ast.Comprehension:
			clauses, err := clausesText(x.Clauses)
			if err != nil {
				return err
			}
			body, ok := x.Value.(*ast.StructLit)
			if !ok {
				return errNoForm
			}
			key = "$" + clauses
			write = func() error { return w.object(body.Elts) }
		case *ast.LetClause:
			key = "$let " + x.Ident.Name
			value := x.Expr
			write = func() error { return w.value(value) }
		case *ast.EmbedDecl:
			key = embedKey()
			value := x.Expr
			write = func() error { return w.value(value) }
		default:
			return errNoForm
		}
		if seen[key] {
			// A key said twice is a second struct embedded beside the first.
			inner := key
			innerWrite := write
			key = embedKey()
			write = func() error {
				w.WriteByte('{')
				w.key(inner)
				if err := innerWrite(); err != nil {
					return err
				}
				w.WriteByte('}')
				return nil
			}
			doc, attr = "", ""
		}
		seen[key] = true
		if doc != "" {
			if err := entry("$doc "+key, func() error { w.str(doc); return nil }); err != nil {
				return err
			}
		}
		if attr != "" {
			if err := entry("$attr "+key, func() error { w.str(attr); return nil }); err != nil {
				return err
			}
		}
		if err := entry(key, write); err != nil {
			return err
		}
	}
	w.WriteByte('}')
	return nil
}

func (w *fieldsWriter) value(e ast.Expr) error {
	switch x := e.(type) {
	case *ast.StructLit:
		return w.object(x.Elts)
	case *ast.ListLit:
		return w.list(x)
	case *ast.BasicLit:
		switch x.Kind {
		case token.STRING:
			// Bytes, raw and multi-line strings keep the form they were
			// written in.
			if strings.HasPrefix(x.Value, "'") || strings.HasPrefix(x.Value, "#") || strings.HasPrefix(x.Value, `"""`) {
				return w.cue(x)
			}
			s, err := literal.Unquote(x.Value)
			if err != nil {
				return w.cue(x)
			}
			w.str(s)
			return nil
		case token.INT, token.FLOAT:
			if json.Valid([]byte(x.Value)) {
				w.WriteString(x.Value)
				return nil
			}
			return w.cue(x)
		case token.TRUE, token.FALSE, token.NULL:
			w.WriteString(x.Value)
			return nil
		}
	case *ast.Ident:
		switch x.Name {
		case "true", "false", "null":
			w.WriteString(x.Name)
			return nil
		}
	}
	return w.cue(e)
}

func (w *fieldsWriter) list(l *ast.ListLit) error {
	var inner fieldsWriter
	inner.WriteByte('[')
	for i, e := range l.Elts {
		if i > 0 {
			inner.WriteByte(',')
		}
		switch x := e.(type) {
		case *ast.Comprehension:
			clauses, err := clausesText(x.Clauses)
			if err != nil {
				return err
			}
			inner.WriteByte('{')
			inner.key("$list " + clauses)
			if err := inner.value(x.Value); err != nil {
				return err
			}
			inner.WriteByte('}')
		case *ast.Ellipsis:
			if x.Type != nil || i != len(l.Elts)-1 {
				return w.cue(l)
			}
			inner.WriteString(`{"$rest":true}`)
		default:
			if err := inner.value(e); err != nil {
				return err
			}
		}
	}
	inner.WriteByte(']')
	w.Write(inner.Bytes())
	return nil
}

func (w *fieldsWriter) cue(n ast.Node) error {
	text, err := nodeSource(n)
	if err != nil {
		return err
	}
	w.WriteString(`{"$cue":`)
	w.str(text)
	w.WriteByte('}')
	return nil
}

func (w *fieldsWriter) key(k string) {
	w.str(k)
	w.WriteByte(':')
}

func (w *fieldsWriter) str(s string) {
	bs, _ := json.Marshal(s)
	w.Write(bs)
}

// fieldKey is a field's key: its name, with ? or ! where it is optional or
// required. A name a key would misread, or a computed one, is a $key.
func fieldKey(f *ast.Field) (string, error) {
	var name string
	switch l := f.Label.(type) {
	case *ast.Ident:
		name = l.Name
	case *ast.BasicLit:
		s, err := literal.Unquote(l.Value)
		if err != nil {
			return "", errNoForm
		}
		if strings.HasPrefix(s, "$") || strings.HasPrefix(s, "_") || strings.HasPrefix(s, "#") ||
			strings.HasSuffix(s, "?") || strings.HasSuffix(s, "!") {
			name = "$key " + l.Value
		} else {
			name = s
		}
	case *ast.ParenExpr:
		text, err := nodeSource(l.X)
		if err != nil {
			return "", err
		}
		name = "$key " + text
	default:
		return "", errNoForm
	}
	switch f.Constraint {
	case token.OPTION:
		name += "?"
	case token.NOT:
		name += "!"
	}
	return name, nil
}

// fieldDocText is a field's doc comment, without its comment marks.
func fieldDocText(f *ast.Field) string {
	var lines []string
	for _, g := range ast.Comments(f) {
		if !g.Doc {
			continue
		}
		for _, c := range g.List {
			text := strings.TrimPrefix(c.Text, "//")
			lines = append(lines, strings.TrimPrefix(text, " "))
		}
	}
	return strings.Join(lines, "\n")
}

// clausesText is a comprehension's clauses as a key writes them.
func clausesText(clauses []ast.Clause) (string, error) {
	parts := make([]string, 0, len(clauses))
	for _, c := range clauses {
		var text string
		var err error
		switch x := c.(type) {
		case *ast.IfClause:
			text, err = nodeSource(x.Condition)
			text = "if " + text
		case *ast.ForClause:
			var src string
			if src, err = nodeSource(x.Source); err == nil {
				text = "for " + x.Value.Name + " in " + src
				if x.Key != nil {
					text = "for " + x.Key.Name + ", " + x.Value.Name + " in " + src
				}
			}
		case *ast.LetClause:
			text, err = nodeSource(x.Expr)
			text = "let " + x.Ident.Name + " = " + text
		default:
			return "", errNoForm
		}
		if err != nil {
			return "", err
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, " "), nil
}

// nodeSource is n as CUE on as few lines as format writes it.
func nodeSource(n ast.Node) (string, error) {
	bs, err := format.Node(n)
	if err != nil {
		return "", err
	}
	return string(bytes.TrimSpace(bs)), nil
}
