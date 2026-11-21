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
	"encoding/json"
	"fmt"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
)

// Synthesize writes d in the header-and-template form the runtime reads:
// parameter as literal fields in declared order, the definition once, and
// the role's outputs read from it.
func Synthesize(d *Definition) (string, error) {
	if d.Role != "component" {
		return "", fmt.Errorf("%s: %w", d.Name, ErrNotSynthesized)
	}
	program, err := Program(d)
	if err != nil {
		return "", err
	}

	header := map[string]any{"type": d.Role, "description": d.Description}
	if d.Alias != "" {
		header["alias"] = d.Alias
	}
	if len(d.Labels) > 0 {
		header["labels"] = d.Labels
	}
	if len(d.Annotations) > 0 {
		header["annotations"] = d.Annotations
	}
	attrs := map[string]any{}
	if d.Attributes != nil && len(d.Attributes.Raw) > 0 {
		if err := json.Unmarshal(d.Attributes.Raw, &attrs); err != nil {
			return "", fmt.Errorf("%s: attributes: %w", d.Name, err)
		}
	}
	if d.PodDisruptive != nil {
		attrs["podDisruptive"] = *d.PodDisruptive
	}
	if d.Workload != nil {
		w := map[string]any{}
		if d.Workload.Definition != nil {
			w["definition"] = d.Workload.Definition
		}
		if d.Workload.Type != "" {
			w["type"] = d.Workload.Type
		}
		attrs["workload"] = w
	}
	if st := statusAttributes(d.Status, importsText(d.Imports)+program); len(st) > 0 {
		attrs["status"] = st
	}
	header["attributes"] = attrs
	hj, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	return importsText(d.Imports) + label(d.Name) + ": " + string(hj) + "\ntemplate: {\n" + program + "}\n", nil
}

// Program is the CUE the runtime evaluates for d, imports aside: the author's
// pieces and body, parameter as literal fields, and the role's outputs read
// from the definition. The schema it carries is the runtime one, every type
// open: d was checked against the real schema when it was read.
func Program(d *Definition) (string, error) {
	if d.Role != "component" {
		return "", fmt.Errorf("%s: %w", d.Name, ErrNotSynthesized)
	}
	prelude, body, err := readsOfParameter(d.Prelude, d.Body)
	if err != nil {
		return "", fmt.Errorf("%s: %w", d.Name, err)
	}
	return prelude + "\n" + parameterBlock(d.Params) + runtimeSchemaText() +
		"_def: " + schemaLet + ".#Component & " + body + " & " + valueWiring(d.Params) + "\n" +
		"output: _def.workload.resource\n" +
		"outputs: {\n\tif _def.outputs != _|_ for k, o in _def.outputs {\n\t\tif o.when == _|_ {(k): o.resource}\n\t\tif o.when != _|_ if o.when {(k): o.resource}\n\t}\n}\n", nil
}

// runtimeSchemaText is the schema with every type open, a map of them kept a
// map: enough for the definition's references to resolve, and no more.
func runtimeSchemaText() string {
	f, err := parser.ParseFile("schema.cue", Schema)
	if err != nil {
		panic(err)
	}
	var b strings.Builder
	b.WriteString("let " + schemaLet + " = {\n")
	for _, d := range f.Decls {
		fd, ok := d.(*ast.Field)
		if !ok || !isDefinition(fd.Label) {
			continue
		}
		open := "{...}"
		if s, ok := fd.Value.(*ast.StructLit); ok && len(s.Elts) == 1 {
			if pf, ok := s.Elts[0].(*ast.Field); ok {
				if _, pattern := pf.Label.(*ast.ListLit); pattern {
					open = "[string]: {...}"
				}
			}
		}
		fmt.Fprintf(&b, "\t%s: %s\n", labelName(fd.Label), open)
	}
	b.WriteString("}\n")
	return b.String()
}

// readsOfParameter writes each params.<name>.value as parameter.<name>: a
// plain reference keeps the type's field order (CUE orders a field with other
// conjuncts by its input) and errors name the parameter, as they always have.
// Reads through anything else, such as a piece given params as an argument,
// keep going through params.
func readsOfParameter(prelude, body string) (string, string, error) {
	f, err := parser.ParseFile("-", prelude, parser.ParseComments)
	if err != nil {
		return "", "", err
	}
	e, err := parser.ParseExpr("-", body, parser.ParseComments)
	if err != nil {
		return "", "", err
	}
	rewrite := func(n ast.Node) ast.Node {
		return astutil.Apply(n, func(c astutil.Cursor) bool {
			sel, ok := c.Node().(*ast.SelectorExpr)
			if !ok || labelName(sel.Sel) != "value" {
				return true
			}
			var name ast.Expr
			switch x := sel.X.(type) {
			case *ast.SelectorExpr:
				if isIdentNamed(x.X, "params") {
					name = &ast.BasicLit{Kind: token.STRING, Value: literal.String.Quote(labelName(x.Sel))}
				}
			case *ast.IndexExpr:
				if isIdentNamed(x.X, "params") {
					name = x.Index
				}
			}
			if name != nil {
				c.Replace(&ast.IndexExpr{X: ast.NewIdent("parameter"), Index: name})
			}
			return true
		}, nil)
	}
	pt, err := nodeText(rewrite(f))
	if err != nil {
		return "", "", err
	}
	bt, err := nodeText(rewrite(e))
	return pt, bt, err
}

func isIdentNamed(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

// parameterBlock writes each parameter as the field users set, with the
// markers every reader of the template expects as its doc comment.
func parameterBlock(params []Param) string {
	var b strings.Builder
	b.WriteString("parameter: {\n")
	for _, p := range params {
		for _, m := range []struct {
			on   bool
			text string
		}{{p.Hidden, "+ignore"}, {p.Immutable, "+immutable"}, {p.Final, "+final"}} {
			if m.on {
				b.WriteString("\t// " + m.text + "\n")
			}
		}
		if p.Description != "" {
			for i, line := range strings.Split(p.Description, "\n") {
				if i == 0 {
					line = "+usage=" + line
				}
				b.WriteString("\t// " + line + "\n")
			}
		}
		if p.Short != "" {
			b.WriteString("\t// +short=" + p.Short + "\n")
		}
		marker := ":"
		if !present(p) {
			marker = "?:"
		}
		typ := p.Type
		if p.Default != "" {
			typ = "*" + p.Default + " | " + typ
		}
		b.WriteString("\t" + label(p.Name) + marker + " " + typ + "\n")
	}
	b.WriteString("}\n")
	return b.String()
}

// present is whether the field exists whether or not a user sets it.
func present(p Param) bool {
	if p.Optional {
		return false
	}
	return p.Required || p.Default != ""
}

// valueWiring gives each parameter its value: what the user set, or for an
// absent optional parameter nothing.
func valueWiring(params []Param) string {
	var b strings.Builder
	b.WriteString("{params: {\n")
	for _, p := range params {
		ref := "parameter[" + literal.String.Quote(p.Name) + "]"
		if present(p) {
			fmt.Fprintf(&b, "\t%s: value: %s\n", label(p.Name), ref)
		} else {
			fmt.Fprintf(&b, "\tif %s != _|_ {%s: value: %s}\n", ref, label(p.Name), ref)
		}
	}
	b.WriteString("}}")
	return b.String()
}

func statusAttributes(fields []string, program string) map[string]any {
	reads := map[string]struct{ attr, read string }{
		"healthy": {"healthPolicy", "isHealth: _def.status.healthy"},
		"message": {"customStatus", "message: _def.status.message"},
		"details": {"details", "_def.status.details"},
	}
	out := map[string]any{}
	for _, f := range fields {
		r := reads[f]
		out[r.attr] = program + r.read + "\n"
	}
	return out
}

func label(name string) string {
	if ast.IsValidIdent(name) && !strings.HasPrefix(name, "#") && !strings.HasPrefix(name, "_") {
		return name
	}
	return literal.String.Quote(name)
}
