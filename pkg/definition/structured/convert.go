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
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sort"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/token"
)

// schemas stands in for DefinitionSchema objects: per role, what the
// conversion to a legacy X-Definition computes beyond the schema's markers.
//
//go:embed schemas
var schemas embed.FS

// Compile evaluates a CUE program with the packages definitions may import.
type Compile func(src string) (cue.Value, error)

// programRoles run a program: their run field's members are lifted to the
// template's top level, where the workflow engine finds tasks by path.
var programRoles = map[string]bool{"workflowstep": true, "source": true, "action": true}

// schemaPreamble is the package clause and file attributes, which cannot
// appear inside the template.
var schemaPreamble = regexp.MustCompile(`(?m)^(package \w+|@go\(.*\))\s*$`)

// Convert returns src in the header-and-template form, computed by the
// schema's conversions, and ok false when src is not written against
// vela/definition.
func Convert(src string, compile Compile) (out string, ok bool, err error) {
	defer cuePanicOf(&ok, &err)
	return convert(src, compile)
}

func convert(src string, compile Compile) (string, bool, error) {
	pf, ok, err := parse(src)
	if !ok || err != nil {
		return "", ok, err
	}
	imports, name, body, top, role, kind := pf.imports, pf.name, pf.body, pf.top, pf.role, pf.kind
	m, err := mappingOf(kind)
	if err != nil {
		return "", true, err
	}
	var run []ast.Decl
	usesParams := false
	// A field the template carries as written is read as source text, on its
	// own, as the source controller reads schema.
	for _, name := range slices.Sorted(maps.Keys(m.asWritten)) {
		if f := findField(body, name, false); f != nil {
			run = append(run, &ast.Field{Label: ast.NewIdent(name), Value: f.Value})
		}
	}
	if programRoles[kind] {
		if f := findField(body, "run", true); f != nil {
			s, ok := f.Value.(*ast.StructLit)
			if !ok {
				return "", true, fmt.Errorf("%s: run must be a struct literal", labelName(name))
			}
			run = append(run, s.Elts...)
		}
		// Lifted, run reads a whole parameter as the template's own.
		for i, d := range run {
			usesParams = renameFree(d, "params", paramsLet) || usesParams
			run[i] = wholeReads(d).(ast.Decl)
		}
	}

	part := func(p string) string {
		bs, err := schemas.ReadFile("schemas/" + p)
		if err != nil {
			panic(err)
		}
		return string(bs) + "\n"
	}
	// computed is the role's CUE beyond its markers, if it has any.
	computed := func(p string) string {
		bs, err := schemas.ReadFile("schemas/" + p)
		if err != nil {
			return ""
		}
		return string(bs) + "\n"
	}
	importText, err := nodeText(&ast.File{Decls: []ast.Decl{&ast.ImportDecl{Lparen: token.Blank.Pos(), Specs: imports, Rparen: token.Newline.Pos()}}})
	if err != nil || len(imports) == 0 {
		importText = ""
	}
	topText, err := nodeText(&ast.File{Decls: top})
	if err != nil {
		return "", true, err
	}
	bodyText, err := nodeText(body)
	if err != nil {
		return "", true, err
	}
	// The schema is bound to a let, so none of its names share the file's scope.
	program := "let " + schemaLet + " = {\n" + schemaPreamble.ReplaceAllString(Schema, "") + "}\n" + topText + "\n" +
		"_spec: " + schemaLet + "." + role + " & " + bodyText + "\n" + part("wire.cue")
	if run != nil {
		runText, err := nodeText(&ast.File{Decls: run})
		if err != nil {
			return "", true, err
		}
		if usesParams {
			program += "let " + paramsLet + " = _def.params\n"
		}
		program += runText + "\n"
	}

	hv, err := compile(importText + "\n" + program + m.forwardHeader() + computed(kind+"/header.cue") + "context: {...}\n")
	if err != nil {
		return "", true, fmt.Errorf("%s: %w", labelName(name), err)
	}
	def := Hidden(hv, "_def")
	if err := def.Validate(); err != nil {
		return "", true, fmt.Errorf("%s: %w", labelName(name), err)
	}
	if def.LookupPath(cue.ParsePath("parameter")).Exists() {
		if it, err := def.LookupPath(cue.ParsePath("params")).Fields(); err == nil && it.Next() {
			return "", true, fmt.Errorf("%s: params and parameter are both set: a definition's parameter is named fields or one type", labelName(name))
		}
	}
	if programRoles[kind] && def.LookupPath(cue.ParsePath("run")).Exists() {
		return "", true, fmt.Errorf("%s: run must be written in the definition itself, not taken from a let or #definition", labelName(name))
	}
	docs, err := parameterDocs(hv)
	if err != nil {
		return "", true, fmt.Errorf("%s: %w", labelName(name), err)
	}
	program += docs
	var header map[string]any
	if err := hv.LookupPath(cue.ParsePath("header")).Decode(&header); err != nil {
		return "", true, fmt.Errorf("%s: evaluating the header: %w", labelName(name), err)
	}
	if st := statusPrograms(hv, importText+"\n"+program); len(st) > 0 {
		attrs, _ := header["attributes"].(map[string]any)
		if attrs == nil {
			attrs = map[string]any{}
		}
		attrs["status"] = st
		header["attributes"] = attrs
	}
	hj, err := json.Marshal(header)
	if err != nil {
		return "", true, err
	}
	nameText, err := nodeText(&ast.File{Decls: []ast.Decl{&ast.Field{Label: name, Value: ast.NewNull()}}})
	if err != nil {
		return "", true, err
	}
	nameText = strings.TrimSuffix(strings.TrimSpace(nameText), "null")
	out := importText + "\n" + nameText + string(hj) + "\ntemplate: {\n" + program + m.forwardRender() + computed(kind+"/render.cue") + "}\n"
	return out, true, nil
}

// parameterDocs writes each parameter's markers as the comments the schema
// generator, the CLI, VelaUX and inheritance read (+usage=, +short=, +ignore,
// +immutable, +final, +ui:), on a field adding no constraint: a field made by a
// comprehension cannot carry a comment.
func parameterDocs(v cue.Value) (string, error) {
	it, err := Hidden(v, "_spec").LookupPath(cue.ParsePath("params")).Fields()
	if err != nil {
		return "", err
	}
	var fields []ast.Decl
	for it.Next() {
		p := it.Value()
		str := func(f string) string {
			s, _ := p.LookupPath(cue.ParsePath(f)).String()
			return s
		}
		flag := func(f string) bool {
			b, _ := p.LookupPath(cue.ParsePath(f)).Bool()
			return b
		}
		// A description's lines continue its +usage= line, as the generator
		// reads them, so hints go first.
		var lines, markers []string
		var hints []string
		_ = p.LookupPath(cue.ParsePath("ui")).Decode(&hints)
		for _, h := range hints {
			lines = append(lines, "// +ui:"+h)
		}
		if d := str("description"); d != "" {
			for i, l := range strings.Split(d, "\n") {
				if i == 0 {
					l = "+usage=" + l
				}
				lines = append(lines, "// "+strings.TrimSpace(l))
			}
		}
		if sh := str("short"); sh != "" {
			markers = append(markers, "// +short="+sh)
		}
		for marker, on := range map[string]bool{"// +ignore": flag("hidden"), "// +immutable": flag("immutable"), "// +final": flag("final")} {
			if on {
				markers = append(markers, marker)
			}
		}
		sort.Strings(markers)
		lines = append(lines, markers...)
		if len(lines) == 0 {
			continue
		}
		f := &ast.Field{Label: ast.NewString(it.Selector().Unquoted()), Constraint: token.OPTION, Value: ast.NewIdent("_")}
		cg := &ast.CommentGroup{Doc: true}
		for _, l := range lines {
			cg.List = append(cg.List, &ast.Comment{Text: l})
		}
		ast.AddComment(f, cg)
		fields = append(fields, f)
	}
	if len(fields) == 0 {
		return "", nil
	}
	text, err := nodeText(&ast.File{Decls: []ast.Decl{&ast.Field{Label: ast.NewIdent("parameter"), Value: &ast.StructLit{Elts: fields}}}})
	return text + "\n", err
}

// findField finds the field called name in the definition's own struct
// literals, removing it when remove is set.
func findField(v ast.Expr, name string, remove bool) *ast.Field {
	switch v := v.(type) {
	case *ast.BinaryExpr:
		if f := findField(v.X, name, remove); f != nil {
			return f
		}
		return findField(v.Y, name, remove)
	case *ast.ParenExpr:
		return findField(v.X, name, remove)
	case *ast.StructLit:
		for i, e := range v.Elts {
			if f, ok := e.(*ast.Field); ok && labelName(f.Label) == name {
				if remove {
					v.Elts = append(v.Elts[:i:i], v.Elts[i+1:]...)
				}
				return f
			}
		}
	}
	return nil
}

// statusPrograms are the status snippets the controller evaluates on their
// own: the whole definition plus the one field it reads.
func statusPrograms(v cue.Value, program string) map[string]any {
	reads := map[string]string{"healthy": "isHealth: _def.status.healthy", "message": "message: _def.status.message"}
	attrs := map[string]string{"healthy": "healthPolicy", "message": "customStatus"}
	status := Hidden(v, "_def").LookupPath(cue.ParsePath("status"))
	out := map[string]any{}
	for field, read := range reads {
		if status.LookupPath(cue.ParsePath(field)).Exists() {
			out[attrs[field]] = program + read + "\n"
		}
	}
	if status.LookupPath(cue.ParsePath("details")).Exists() {
		out["details"] = detailsProgram(program, "status.details")
	}
	if status.LookupPath(cue.ParsePath("kstatus")).Exists() {
		if _, ok := out["healthPolicy"]; !ok {
			out["healthPolicy"] = program + "isHealth: true\n"
		}
		out["healthPolicy"] = out["healthPolicy"].(string) + kstatusRead("_def.status.kstatus")
	}
	return out
}

// kindOf is the schema type of the role v declares, such as #Component, either
// side of an &, directly or through a let or #definition of the file.
func kindOf(v ast.Expr, alias string, defs map[string]ast.Expr, seen map[string]bool) (string, bool) {
	switch v := v.(type) {
	case *ast.BinaryExpr:
		if v.Op != token.AND {
			return "", false
		}
		if k, ok := kindOf(v.X, alias, defs, seen); ok {
			return k, true
		}
		return kindOf(v.Y, alias, defs, seen)
	case *ast.ParenExpr:
		return kindOf(v.X, alias, defs, seen)
	case *ast.SelectorExpr:
		if x, ok := v.X.(*ast.Ident); ok && x.Name == alias {
			_, ok := kinds[labelName(v.Sel)]
			return labelName(v.Sel), ok
		}
	case *ast.Ident:
		if d, ok := defs[v.Name]; ok && !seen[v.Name] {
			if seen == nil {
				seen = map[string]bool{}
			}
			seen[v.Name] = true
			return kindOf(d, alias, defs, seen)
		}
	}
	return "", false
}

func topDefinitions(decls []ast.Decl) map[string]ast.Expr {
	out := map[string]ast.Expr{}
	for _, d := range decls {
		switch d := d.(type) {
		case *ast.Field:
			if isShared(d.Label) {
				out[labelName(d.Label)] = d.Value
			}
		case *ast.LetClause:
			out[d.Ident.Name] = d.Expr
		}
	}
	return out
}

// schemaLet names the schema in the stored template, which cannot import
// vela/definition and whose let cannot share a name with any schema field.
const schemaLet = "velaDefinition"

// paramsLet is what a lifted program reads params through: CUE refuses a let
// sharing its name with any field of the template, and params is one.
const paramsLet = "velaParams"

// renameFree renames the identifier from, where it is read rather than
// declared, to to, and reports whether there was one.
func renameFree(n ast.Node, from, to string) bool {
	renamed := false
	astutil.Apply(n, func(c astutil.Cursor) bool {
		id, ok := c.Node().(*ast.Ident)
		if !ok || id.Name != from {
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
		c.Replace(ast.NewIdent(to))
		renamed = true
		return true
	}, nil)
	return renamed
}

// requalify turns <alias>.X into the schema's let.
func requalify(n ast.Node, alias string) {
	astutil.Apply(n, func(c astutil.Cursor) bool {
		if sel, ok := c.Node().(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == alias {
				sel.X = ast.NewIdent(schemaLet)
			}
		}
		return true
	}, nil)
}

func nodeText(n ast.Node) (string, error) {
	bs, err := format.Node(n)
	return string(bs), err
}

func unquote(s string) (string, error) {
	return strings.Trim(s, `"`), nil
}

// cuePanic turns a panic inside CUE's evaluator, which some programs reach
// (v0.14 validating an unused let over context.artifacts, for one), into an
// error rather than a crash of whatever is converting the definition.
func cuePanic(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("CUE failed evaluating the definition: %v", r)
	}
}

// cuePanicOf is cuePanic for a reader that reports whether src is a
// vela/definition file: CUE evaluates one only once it is known to be.
func cuePanicOf(ok *bool, err *error) {
	if r := recover(); r != nil {
		*ok = true
		*err = fmt.Errorf("CUE failed evaluating the definition: %v", r)
	}
}
