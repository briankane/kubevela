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
func Synthesize(d *Definition) (out string, err error) {
	defer cuePanic(&err)
	return synthesize(d)
}

func synthesize(d *Definition) (string, error) {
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
	if st := statusAttributes(d.Slots, statusProgram(d, program)); len(st) > 0 {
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
func Program(d *Definition) (string, error) {
	if !synthesized[d.Role] {
		return "", fmt.Errorf("%s: %w", d.Name, ErrNotSynthesized)
	}
	return program(d, false)
}

// program is d's program. Checking, it imports the types-only packages, which
// are closed; otherwise it carries an open copy of each instead. A converted
// role's program is only checked: it runs as the X-Definition Convert writes.
func program(d *Definition, checking bool) (string, error) {
	if !synthesized[d.Role] && !(checking && converted[d.Role]) {
		return "", fmt.Errorf("%s: %w", d.Name, ErrNotSynthesized)
	}
	helpers, body, err := readsOfParameter(d.Helpers, d.Body)
	if err != nil {
		return "", fmt.Errorf("%s: %w", d.Name, err)
	}
	if d.Parameter != nil {
		if body, err = wholeParameterReads(body, true); err != nil {
			return "", fmt.Errorf("%s: %w", d.Name, err)
		}
	}
	var b strings.Builder
	if !checking {
		for _, imp := range d.Imports {
			if name, path := importParts(imp); typeOnlyPackages[path] != nil {
				if name == "" {
					name = path[strings.LastIndex(path, "/")+1:]
				}
				b.WriteString(openPackageText(name, typeOnlyPackages[path]()))
			}
		}
	}
	// A parameter's type may read another parameter, as users set it.
	params, _, err := readsOfParameter(parameterBlock(d.Params), "{}")
	if err != nil {
		return "", fmt.Errorf("%s: parameter: %w", d.Name, err)
	}
	if d.Parameter != nil {
		params = wholeParameterBlock(d.Parameter)
	}
	b.WriteString(helpers + "\n" + params + runtimeSchemaText() +
		"_def: " + schemaLet + "." + d.Role + " & " + body + " & " + valueWiring(d.Params) + "\n")
	if d.Run != "" {
		// Lifted, not referenced: the workflow engine runs tasks by their path
		// at the top level, and they read each other's results there.
		_, run, err := readsOfParameter("", "{\n"+d.Run+"\n}")
		if err != nil {
			return "", fmt.Errorf("%s: run: %w", d.Name, err)
		}
		if d.Parameter != nil {
			if run, err = wholeParameterReads(run, false); err != nil {
				return "", fmt.Errorf("%s: run: %w", d.Name, err)
			}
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
	b.WriteString(removedParams(d.Params))
	for _, slot := range []string{"output", "outputs", "patch", "patchOutputs", "errs", "legacyErrs", "#apply", "#read", "#delete", "watch", "poll", "schedule", "schema", "fire"} {
		path, ok := d.Slots[slot]
		if !ok {
			continue
		}
		switch slot {
		case "outputs":
			fmt.Fprintf(&b, "outputs: {\n\tfor k, o in _def.%s {\n\t\tif o.when == _|_ {(k): o.resource}\n\t\tif o.when != _|_ if o.when {(k): o.resource}\n\t}\n}\n", path)
		default:
			for _, c := range patchMarkers(d, path) {
				b.WriteString("// " + c + "\n")
			}
			fmt.Fprintf(&b, "%s: _def.%s\n", slot, path)
		}
	}
	return b.String(), nil
}

// patchMarkers are the +patch markers on the field at path, in the definition
// or one of its helpers: the controller reads a patch's strategy from the
// doc comment of the template's own patch field, which the program writes as
// a reference to the definition's.
func patchMarkers(d *Definition, path string) []string {
	var roots []ast.Expr
	if e, err := parser.ParseExpr("body", d.Body, parser.ParseComments); err == nil {
		roots = append(roots, e)
	}
	if f, err := parser.ParseFile("helpers", d.Helpers, parser.ParseComments); err == nil {
		for _, decl := range f.Decls {
			if fd, ok := decl.(*ast.Field); ok {
				roots = append(roots, fd.Value)
			}
		}
	}
	for _, root := range roots {
		var f *ast.Field
		v := root
		for _, name := range strings.Split(path, ".") {
			if f = findField(v, name, false); f == nil {
				break
			}
			v = f.Value
		}
		if f == nil {
			continue
		}
		var out []string
		for _, cg := range ast.Comments(f) {
			for _, c := range cg.List {
				if t := strings.TrimSpace(strings.TrimPrefix(c.Text, "//")); strings.HasPrefix(t, "+patch") {
					out = append(out, t)
				}
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}

// readsOfParameter writes each params.<name>.value as parameter.<name>, or
// parameter["<name>"] where the name is not an identifier: a
// plain reference keeps the type's field order (CUE orders a field with other
// conjuncts by its input) and errors name the parameter, as they always have.
// Reads through anything else, such as a piece given params as an argument,
// keep going through params.
func readsOfParameter(helpers, body string) (string, string, error) {
	f, err := parser.ParseFile("-", helpers, parser.ParseComments)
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
			if name == nil {
				return true
			}
			var read ast.Expr = &ast.IndexExpr{X: ast.NewIdent("parameter"), Index: name}
			if lit, ok := name.(*ast.BasicLit); ok {
				if n, err := literal.Unquote(lit.Value); err == nil && ast.IsValidIdent(n) && !strings.HasPrefix(n, "#") && !strings.HasPrefix(n, "_") {
					read = &ast.SelectorExpr{X: ast.NewIdent("parameter"), Sel: ast.NewIdent(n)}
				}
			}
			c.Replace(read)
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

// wholeParameterBlock writes a whole parameter as the field users set, with
// its description as the doc comment the schema generator reads. The type's
// reads of parameter.value are of that field.
func wholeParameterBlock(p *WholeParameter) string {
	var b strings.Builder
	for _, l := range strings.Split(p.Description, "\n") {
		if p.Description != "" {
			b.WriteString("// " + strings.TrimSpace(l) + "\n")
		}
	}
	typ := p.Type
	if e, err := parser.ParseExpr("-", typ, parser.ParseComments); err == nil {
		if text, err := nodeText(wholeReads(e).(ast.Expr)); err == nil {
			typ = text
		}
	}
	b.WriteString("parameter: " + typ + "\n")
	return b.String()
}

// wholeParameterReads writes each parameter.value of src, an expression, as
// parameter: the template's own, which a whole parameter is as written. With
// drop, the definition's parameter field goes, so that parameter is the
// template's wherever it is read.
func wholeParameterReads(src string, drop bool) (string, error) {
	e, err := parser.ParseExpr("-", src, parser.ParseComments)
	if err != nil {
		return "", err
	}
	if drop {
		findField(e, "parameter", true)
	}
	return nodeText(wholeReads(e).(ast.Expr))
}

// wholeReads writes each parameter.value under n as parameter.
func wholeReads(n ast.Node) ast.Node {
	return astutil.Apply(n, func(c astutil.Cursor) bool {
		if sel, ok := c.Node().(*ast.SelectorExpr); ok && labelName(sel.Sel) == "value" && isIdentNamed(sel.X, "parameter") {
			c.Replace(ast.NewIdent("parameter"))
		}
		return true
	}, nil)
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
		if p.Removed != "" {
			continue
		}
		for _, m := range []struct {
			on   bool
			text string
		}{{p.Hidden, "+ignore"}, {p.Immutable, "+immutable"}, {p.Final, "+final"}} {
			if m.on {
				b.WriteString("\t// " + m.text + "\n")
			}
		}
		// Hints go before +usage=, which would otherwise run on over them.
		for _, h := range p.UI {
			b.WriteString("\t// +ui:" + h + "\n")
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

// removedParams fails a render that sets a removed parameter, with the
// reason it was removed. The parameter is not in parameter's schema, which is
// open, so a user setting it is seen here rather than refused by admission.
func removedParams(params []Param) string {
	var b strings.Builder
	for _, p := range params {
		if p.Removed != "" {
			ref := "parameter[" + literal.String.Quote(p.Name) + "]"
			fmt.Fprintf(&b, "if %s != _|_ {_removed: %s: error(%s)}\n", ref, label(p.Name), literal.String.Quote(p.Removed))
		}
	}
	return b.String()
}

// valueWiring gives each parameter its value: what the user set, or for an
// absent optional parameter nothing.
func valueWiring(params []Param) string {
	var b strings.Builder
	b.WriteString("{params: {\n")
	for _, p := range params {
		if p.Removed != "" {
			continue
		}
		ref := "parameter[" + literal.String.Quote(p.Name) + "]"
		switch {
		case present(p):
			fmt.Fprintf(&b, "\t%s: value: %s\n", label(p.Name), ref)
		default:
			fmt.Fprintf(&b, "\tif %s != _|_ {%s: value: %s}\n", ref, label(p.Name), ref)
		}
	}
	b.WriteString("}}")
	return b.String()
}

// kstatusRead is a health policy's kstatus block, read from path while set.
func kstatusRead(path string) string {
	return "if " + path + " != _|_ {kstatus: " + path + "}\n"
}

// statusReads is the field each status slot is read as by a legacy status
// program; details are read whole, by detailsProgram.
var statusReads = map[string]struct{ attr, read string }{
	"health":  {"healthPolicy", "isHealth: "},
	"message": {"customStatus", "message: "},
}

func statusAttributes(slots map[string]string, program string) map[string]any {
	out := map[string]any{}
	for slot, r := range statusReads {
		if path, ok := slots[slot]; ok {
			out[r.attr] = program + r.read + "_def." + path + "\n"
		}
	}
	if path, ok := slots["kstatus"]; ok {
		if _, ok := out["healthPolicy"]; !ok {
			out["healthPolicy"] = program + "isHealth: true\n"
		}
		out["healthPolicy"] = out["healthPolicy"].(string) + kstatusRead("_def."+path)
	}
	if path, ok := slots["details"]; ok {
		out["details"] = detailsProgram(program, path)
	}
	return out
}

// detailsProgram is program as a details program, its result the fields of
// _def.path. The controller takes each top-level field of a details program
// for a detail and refuses any that is not a scalar, so the program sits in a
// $ field, which it keeps local, with the parameter it supplies bound in.
func detailsProgram(program, path string) string {
	f, err := parser.ParseFile("-", program, parser.ParseComments)
	if err != nil {
		return program + "_def." + path + "\n"
	}
	var imports, rest []ast.Decl
	for _, d := range f.Decls {
		if _, ok := d.(*ast.ImportDecl); ok {
			imports = append(imports, d)
			continue
		}
		rest = append(rest, d)
	}
	head, _ := nodeText(&ast.File{Decls: imports})
	body, _ := nodeText(&ast.File{Decls: rest})
	return head + "\n$vela_parameter: parameter\n$vela_program: {\nparameter: $vela_parameter\n" + body + "\n}\n" +
		"$vela_details: $vela_program._def." + path + "\n$vela_details\n"
}

// label is name as a field label: quoted unless it is an identifier, and
// quoted when it is true, false or null, which CUE reads bare as a literal.
func label(name string) string {
	if ast.IsValidIdent(name) && !strings.HasPrefix(name, "#") && !strings.HasPrefix(name, "_") && name != "true" && name != "false" && name != "null" {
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
		if _, path := importParts(imp); typeOnlyPackages[path] == nil {
			out = append(out, imp)
		}
	}
	return out
}

// statusProgram is program as a status program: the CUE standard library's
// imports as they are, and each vela/ package as an open copy of the
// definitions the program reads from it, bound to a name no field can take.
// The controller compiles a status program with no provider packages
// registered, and a status reads the rendered objects, never what a provider
// returns.
func statusProgram(d *Definition, program string) string {
	var std, vela []string
	for _, imp := range RuntimeImports(d) {
		if _, path := importParts(imp); strings.HasPrefix(path, "vela/") {
			vela = append(vela, imp)
		} else {
			std = append(std, imp)
		}
	}
	if len(vela) == 0 {
		return importsText(std) + program
	}
	f, err := parser.ParseFile("-", program, parser.ParseComments)
	if err != nil {
		return importsText(RuntimeImports(d)) + program
	}
	var b strings.Builder
	for _, imp := range vela {
		name, path := importParts(imp)
		if name == "" {
			name = path[strings.LastIndex(path, "/")+1:]
		}
		bound := "_vela_" + name
		seen := map[string]bool{}
		var used []string
		ast.Walk(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && isIdentNamed(sel.X, name) && isDefinition(sel.Sel) {
				sel.X = ast.NewIdent(bound)
				if l := labelName(sel.Sel); !seen[l] {
					seen[l] = true
					used = append(used, l)
				}
			}
			return true
		}, nil)
		b.WriteString("let " + bound + " = {\n")
		for _, n := range used {
			fmt.Fprintf(&b, "\t%s: {...}\n", n)
		}
		b.WriteString("}\n")
	}
	text, err := nodeText(f)
	if err != nil {
		return importsText(RuntimeImports(d)) + program
	}
	return importsText(std) + b.String() + text
}

// openPackageText binds the name a package is imported by to an open copy
// of its definitions.
func openPackageText(name string, names []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "let %s = {\n", name)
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

// ParameterSchema is d's parameter as users set it, a CUE struct with no
// reads of other parameters' values left in it.
func ParameterSchema(d *Definition) (string, error) {
	if d.Parameter != nil {
		return wholeParameterBlock(d.Parameter), nil
	}
	params, _, err := readsOfParameter(parameterBlock(d.Params), "{}")
	if err != nil {
		return "", fmt.Errorf("%s: parameter: %w", d.Name, err)
	}
	return params, nil
}

// StatusSnippets are d's status slots as the health, customStatus and details
// CUE a legacy definition carries, each reading its slot from d's program.
func StatusSnippets(d *Definition) (healthPolicy, customStatus, details string, err error) {
	defer cuePanic(&err)
	program, err := Program(d)
	if err != nil {
		return "", "", "", err
	}
	st := statusAttributes(d.Slots, statusProgram(d, program))
	healthPolicy, _ = st["healthPolicy"].(string)
	customStatus, _ = st["customStatus"].(string)
	details, _ = st["details"].(string)
	return healthPolicy, customStatus, details, nil
}
