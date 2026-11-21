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
	"sort"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"

	"github.com/oam-dev/kubevela/pkg/definition/kubeschema"
)

// Synthesize writes d in the header-and-template form a legacy definition
// stores: its header, with the status programs its status slots need, and
// its program as the template.
func Synthesize(d *Definition) (string, error) {
	program, err := Program(d)
	if err != nil {
		return "", err
	}
	header := map[string]any{}
	if d.Header != nil {
		if err := json.Unmarshal(d.Header.Raw, &header); err != nil {
			return "", fmt.Errorf("%s: header: %w", d.Name, err)
		}
	}
	if st := statusAttributes(d.Slots, importsText(RuntimeImports(d))+program); len(st) > 0 {
		setPath(header, "attributes.status", st)
	}
	hj, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	return importsText(RuntimeImports(d)) + label(d.Name) + ": " + string(hj) + "\ntemplate: {\n" + program + "}\n", nil
}

// Program is the CUE the runtime evaluates for d, imports aside: the author's
// pieces and body, parameter as literal fields, and each runtime slot read
// from the field the schema maps onto it. The schema it carries is the
// runtime one, every type open: d was checked against the real schema when it
// was read.
func Program(d *Definition) (string, error) { return program(d, false) }

// program is d's program. Checking, it imports the types-only packages, which
// are closed; otherwise it carries an open copy of each instead.
func program(d *Definition, checking bool) (string, error) {
	if !synthesized[d.Role] {
		return "", fmt.Errorf("%s: %w", d.Name, ErrNotSynthesized)
	}
	prelude, body, err := readsOfParameter(d.Prelude, d.Body)
	if err != nil {
		return "", fmt.Errorf("%s: %w", d.Name, err)
	}
	var b strings.Builder
	if !checking {
		for _, imp := range d.Imports {
			if names, ok := typeOnlyPackages[imp]; ok {
				b.WriteString(openPackageText(imp, names()))
			}
		}
	}
	b.WriteString(prelude + "\n" + parameterBlock(d.Params) + runtimeSchemaText() +
		"_def: " + schemaLet + "." + d.Role + " & " + body + " & " + valueWiring(d.Params) + "\n")
	if d.Run != "" {
		// Lifted, not referenced: the workflow engine runs tasks by their path
		// at the top level, and they read each other's results there.
		_, run, err := readsOfParameter("", "{\n"+d.Run+"\n}")
		if err != nil {
			return "", fmt.Errorf("%s: run: %w", d.Name, err)
		}
		// A program may still pass params whole, to a piece taking them as an
		// argument: at the top level it reads them through a let.
		rf, err := parser.ParseExpr("run", run, parser.ParseComments)
		if err != nil {
			return "", fmt.Errorf("%s: run: %w", d.Name, err)
		}
		if renameFree(rf, "params", paramsLet) {
			b.WriteString("let " + paramsLet + " = _def.params\n")
			if run, err = nodeText(rf); err != nil {
				return "", err
			}
		}
		run = strings.TrimSpace(run)
		b.WriteString(strings.TrimSuffix(strings.TrimPrefix(run, "{"), "}") + "\n")
	}
	for _, slot := range []string{"output", "outputs", "patch", "patchOutputs", "errs"} {
		path, ok := d.Slots[slot]
		if !ok {
			continue
		}
		switch slot {
		case "outputs":
			fmt.Fprintf(&b, "outputs: {\n\tfor k, o in _def.%s {\n\t\tif o.when == _|_ {(k): o.resource}\n\t\tif o.when != _|_ if o.when {(k): o.resource}\n\t}\n}\n", path)
		default:
			fmt.Fprintf(&b, "%s: _def.%s\n", slot, path)
		}
	}
	return b.String(), nil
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

// statusReads is the field each status slot is read as by a legacy status
// program.
var statusReads = map[string]struct{ attr, read string }{
	"health":  {"healthPolicy", "isHealth: "},
	"message": {"customStatus", "message: "},
	"details": {"details", ""},
}

func statusAttributes(slots map[string]string, program string) map[string]any {
	out := map[string]any{}
	for slot, r := range statusReads {
		if path, ok := slots[slot]; ok {
			out[r.attr] = program + r.read + "_def." + path + "\n"
		}
	}
	return out
}

func label(name string) string {
	if ast.IsValidIdent(name) && !strings.HasPrefix(name, "#") && !strings.HasPrefix(name, "_") {
		return name
	}
	return literal.String.Quote(name)
}

// runtimeSchemaText is the schema with every type open, a map of them kept a
// map: enough for the definition's references to resolve, and no more. A
// built-in type is kept whole: a parameter of it checks users' values.
func runtimeSchemaText() string {
	defs, err := schemaDefs()
	if err != nil {
		panic(err)
	}
	names := make([]string, 0, len(defs))
	for n := range defs {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("let " + schemaLet + " = {\n")
	for _, n := range names {
		if ms, _ := markersOf(defs[n]); hasMarker(ms, "builtin") {
			text, err := nodeText(defs[n].Value)
			if err != nil {
				panic(err)
			}
			fmt.Fprintf(&b, "\t%s: %s\n", n, text)
			continue
		}
		open := "{...}"
		if s, ok := defs[n].Value.(*ast.StructLit); ok && len(s.Elts) == 1 {
			if pf, ok := s.Elts[0].(*ast.Field); ok {
				if _, pattern := pf.Label.(*ast.ListLit); pattern {
					open = "[string]: {...}"
				}
			}
		}
		fmt.Fprintf(&b, "\t%s: %s\n", n, open)
	}
	b.WriteString("}\n")
	return b.String()
}

// typeOnlyPackages are imported for their types alone. A definition is
// checked against them, closed, when it is read; the program that runs carries
// an open copy of each instead of importing it, so a render or a status check
// needs no package to evaluate it.
var typeOnlyPackages = map[string]func() []string{
	"vela/k8s": func() []string { return definitionNames(kubeschema.Source) },
}

// RuntimeImports are the imports of the program that runs: the definition's,
// less its types-only packages.
func RuntimeImports(d *Definition) []string {
	var out []string
	for _, imp := range d.Imports {
		if _, ok := typeOnlyPackages[imp]; !ok {
			out = append(out, imp)
		}
	}
	return out
}

// openPackageText binds a package's name to an open copy of its definitions.
func openPackageText(path string, names []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "let %s = {\n", path[strings.LastIndex(path, "/")+1:])
	for _, n := range names {
		fmt.Fprintf(&b, "\t%s: {...}\n", n)
	}
	b.WriteString("}\n")
	return b.String()
}

// definitionNames are the #definitions a CUE source declares.
func definitionNames(src string) []string {
	f, err := parser.ParseFile("-", src)
	if err != nil {
		panic(err)
	}
	var out []string
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.Field); ok && isDefinition(fd.Label) {
			out = append(out, labelName(fd.Label))
		}
	}
	return out
}
