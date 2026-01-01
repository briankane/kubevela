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

package fleet

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// parameterName is one that $(parameter.<name>) can read.
var parameterName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// PlaneParameter is something a blueprint can set on a plane, with its default.
type PlaneParameter struct {
	Name string `json:"name"`
	// Type is string, int, number or bool, or empty for anything else.
	Type        string `json:"type,omitempty"`
	Required    bool   `json:"required,omitempty"`
	Description string `json:"description,omitempty"`
	Default     any    `json:"default,omitempty"`
}

// PlaneParameters is what a plane's CUE parameter lists. It is plain where each is a string, a number or a bool, with no more to
// it than a default and what it is for.
func PlaneParameters(text string) ([]PlaneParameter, bool) {
	out := []PlaneParameter{}
	file, err := parser.ParseFile("parameter", text, parser.ParseComments)
	if err != nil {
		return nil, false
	}
	all := cuecontext.New().CompileString(text)
	// A comment that is on no parameter has no place in a table.
	plain := len(ast.Comments(file)) == 0
	for _, d := range file.Decls {
		f, ok := d.(*ast.Field)
		if !ok {
			plain = false
			continue
		}
		name, _, err := ast.LabelName(f.Label)
		if err != nil || strings.HasPrefix(name, "#") || strings.HasPrefix(name, "_") {
			plain = false
			continue
		}
		p := PlaneParameter{Name: name}
		typ, def, ok := plainType(f.Value)
		if !ok {
			typ, def = evaluatedType(all, name)
		}
		p.Type, p.Default = typ, def
		p.Required = f.Constraint != token.OPTION && def == nil && all.LookupPath(cue.MakePath(cue.Str(name))).Validate(cue.Concrete(true)) != nil
		var usage bool
		p.Description, usage = usageOf(f)
		plain = plain && ok && usage && len(f.Attrs) == 0 && !(f.Constraint == token.OPTION && def != nil)
		out = append(out, p)
	}
	return out, plain
}

// ParameterCUE is the CUE that PlaneParameters reads all back from.
func ParameterCUE(all []PlaneParameter) (string, error) {
	refused := func(name, why string) error {
		return fmt.Errorf("parameter %q %s", name, why)
	}
	seen := map[string]bool{}
	var out strings.Builder
	for _, p := range all {
		if !parameterName.MatchString(p.Name) {
			return "", refused(p.Name, "needs a name of letters, digits and underscores")
		}
		if seen[p.Name] {
			return "", refused(p.Name, "is there twice")
		}
		seen[p.Name] = true
		if p.Description != "" {
			fmt.Fprintf(&out, "// +usage=%s\n", strings.Join(strings.Fields(p.Description), " "))
		}
		if !slices.Contains([]string{"string", "int", "number", "bool"}, p.Type) {
			return "", refused(p.Name, "has no type")
		}
		def := ""
		switch v := p.Default.(type) {
		case nil:
		case string:
			if p.Type != "string" {
				return "", refused(p.Name, "has a default of another type")
			}
			def = literal.String.Quote(v)
		case bool:
			if p.Type != "bool" {
				return "", refused(p.Name, "has a default of another type")
			}
			def = strconv.FormatBool(v)
		case float64:
			if p.Type != "number" && (p.Type != "int" || v != math.Trunc(v)) {
				return "", refused(p.Name, "has a default of another type")
			}
			def = strconv.FormatFloat(v, 'f', -1, 64)
		default:
			return "", refused(p.Name, "has a default of another type")
		}
		switch {
		case def != "":
			fmt.Fprintf(&out, "%s: *%s | %s\n", p.Name, def, p.Type)
		case p.Required:
			fmt.Fprintf(&out, "%s: %s\n", p.Name, p.Type)
		default:
			fmt.Fprintf(&out, "%s?: %s\n", p.Name, p.Type)
		}
	}
	return out.String(), nil
}

// usageOf is what the comment above a field says it is for, and whether its comments say no more than that.
func usageOf(f *ast.Field) (string, bool) {
	var usage string
	var notes []string
	only := true
	for _, g := range ast.Comments(f) {
		only = only && g.Doc
		for _, c := range g.List {
			text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
			if of, ok := strings.CutPrefix(text, "+usage="); ok && usage == "" {
				usage = strings.TrimSpace(of)
				continue
			}
			only = only && !strings.HasPrefix(text, "+")
			if g.Doc && text != "" && !strings.HasPrefix(text, "+") {
				notes = append(notes, text)
			}
		}
	}
	if usage != "" {
		return usage, only && len(notes) == 0
	}
	return strings.Join(notes, " "), only
}

// plainType is the type of v and its default, where v is a type or *default | type.
func plainType(v ast.Expr) (string, any, bool) {
	if id, ok := v.(*ast.Ident); ok {
		switch id.Name {
		case "string", "int", "number", "bool":
			return id.Name, nil, true
		}
		return "", nil, false
	}
	or, ok := v.(*ast.BinaryExpr)
	if !ok || or.Op != token.OR {
		return "", nil, false
	}
	mark, ok := or.X.(*ast.UnaryExpr)
	if !ok || mark.Op != token.MUL {
		return "", nil, false
	}
	typ, def, ok := plainType(or.Y)
	if !ok || def != nil {
		return "", nil, false
	}
	if def = literalOf(mark.X); def == nil {
		return typ, nil, false
	}
	return typ, def, true
}

// evaluatedType is what plainType says, of a parameter that takes evaluating to tell, such as *"dev" | "prod".
func evaluatedType(all cue.Value, name string) (string, any) {
	v := all.LookupPath(cue.MakePath(cue.Str(name).Optional()))
	typ := map[cue.Kind]string{cue.StringKind: "string", cue.IntKind: "int", cue.FloatKind: "number", cue.NumberKind: "number", cue.BoolKind: "bool"}[v.IncompleteKind()]
	if typ == "" {
		return "", nil
	}
	def, ok := v.Default()
	if !ok || !def.IsConcrete() {
		return typ, nil
	}
	if typ == "int" || typ == "number" {
		n, err := def.Float64()
		if err != nil {
			return typ, nil
		}
		return typ, n
	}
	var out any
	if err := def.Decode(&out); err != nil {
		return typ, nil
	}
	return typ, out
}

func literalOf(v ast.Expr) any {
	sign := ""
	if u, ok := v.(*ast.UnaryExpr); ok && u.Op == token.SUB {
		sign, v = "-", u.X
	}
	lit, ok := v.(*ast.BasicLit)
	if !ok {
		return nil
	}
	switch lit.Kind {
	case token.STRING:
		if s, err := literal.Unquote(lit.Value); err == nil && sign == "" {
			return s
		}
	case token.INT, token.FLOAT:
		if n, err := strconv.ParseFloat(sign+lit.Value, 64); err == nil {
			return n
		}
	case token.TRUE:
		return true
	case token.FALSE:
		return false
	default:
	}
	return nil
}
