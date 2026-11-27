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
	"strconv"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"

	"github.com/oam-dev/kubevela/pkg/cue/upgrade"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
)

const descriptionAnnotation = "definition.oam.dev/description"

// legacyRoles are the roles of a legacy definition's types.
var legacyRoles = map[string]string{
	"component": "#Component", "trait": "#Trait", "policy": "#Policy",
	"workflow-step": "#WorkflowStep", "source": "#Source",
}

// legacyAttributes are the attributes each role names as fields, by the
// attribute; the rest pass through attributes.
var legacyAttributes = map[string]map[string]string{
	"#Component": {"podDisruptive": "podDisruptive"},
	"#Trait": {"podDisruptive": "podDisruptive", "stage": "stage", "appliesToWorkloads": "appliesTo",
		"conflictsWith": "conflictsWith", "workloadRefPath": "workloadRefPath"},
	"#Policy": {"manageHealthCheck": "manageHealthCheck", "scope": "scope", "global": "global", "priority": "priority"},
}

// legacyPrograms are the roles whose template, parameters and the fields
// named here aside, is a program: their run.
var legacyPrograms = map[string]map[string]bool{
	"#WorkflowStep": {},
	"#Source":       {"schema": true, "storage": true},
}

// FromLegacy writes a legacy X-Definition, its header and template as CUE,
// as a vela/definition file meaning the same: the same header, parameters
// and render. A definition the vela/definition form cannot say, such as one
// whose parameter is a map rather than named parameters, is an error naming
// what.
func FromLegacy(src string) (string, error) {
	// A legacy definition runs upgraded to the CUE this KubeVela evaluates
	// with; it converts as it runs.
	upgraded, err := upgrade.Upgrade(src)
	if err != nil {
		return "", fmt.Errorf("upgrade: %w", err)
	}
	f, err := parser.ParseFile("legacy.cue", upgraded, parser.ParseComments)
	if err != nil {
		return "", err
	}
	c := &legacyConverter{imports: map[string]*ast.ImportSpec{}}
	var name string
	var header *ast.Field
	var tmpl *ast.StructLit
	for _, d := range f.Decls {
		switch x := d.(type) {
		case *ast.Package, *ast.CommentGroup:
		case *ast.ImportDecl:
			for _, s := range x.Specs {
				c.addImport(s)
			}
		case *ast.Field:
			l, _, err := ast.LabelName(x.Label)
			if err != nil {
				return "", fmt.Errorf("a top-level field whose name is not a literal")
			}
			if l == "template" {
				s, ok := x.Value.(*ast.StructLit)
				if !ok {
					return "", fmt.Errorf("template is not a struct")
				}
				tmpl = s
				continue
			}
			if header != nil {
				return "", fmt.Errorf("%s and %s: one definition per file", name, l)
			}
			name, header = l, x
		default:
			return "", fmt.Errorf("%s at the top level: only imports, the header and template", nodeKind(d))
		}
	}
	if header == nil || tmpl == nil {
		return "", fmt.Errorf("not a legacy definition: wants a header and a template")
	}
	c.name = name
	body, err := c.convert(header.Value, tmpl)
	if err != nil {
		return "", fmt.Errorf("%s: %w", name, err)
	}
	return c.file(body)
}

type legacyConverter struct {
	name    string
	role    string
	whole   string // what the template reads as parameter
	imports map[string]*ast.ImportSpec
	top     []ast.Decl // #definitions lifted from the template
	lets    []ast.Decl // helper fields, as lets
}

func (c *legacyConverter) addImport(s *ast.ImportSpec) {
	path, _ := unquote(s.Path.Value)
	if _, ok := c.imports[path]; !ok {
		c.imports[path] = s
	}
}

// file is the vela/definition file holding body under the definition's name.
func (c *legacyConverter) file(body *ast.StructLit) (string, error) {
	paths := make([]string, 0, len(c.imports))
	for p := range c.imports {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var imports strings.Builder
	imports.WriteString("import (\n\t" + strconv.Quote(importPath) + "\n")
	for _, p := range paths {
		imports.WriteString("\t")
		if n := c.imports[p].Name; n != nil {
			imports.WriteString(n.Name + " ")
		}
		imports.WriteString(strconv.Quote(p) + "\n")
	}
	imports.WriteString(")\n\n")
	f := &ast.File{Decls: c.top}
	role := &ast.BinaryExpr{Op: token.AND, X: ast.NewSel(ast.NewIdent(PackageName), c.role), Y: body}
	f.Decls = append(f.Decls, &ast.Field{Label: ast.NewString(c.name), Value: role})
	bs, err := format.Node(f)
	if err != nil {
		return "", err
	}
	// A tree assembled from parsed pieces keeps their spacing; formatting
	// the text again lays it out as one file.
	src := imports.String() + string(bs)
	out, err := format.Source([]byte(src))
	if err != nil {
		return "", fmt.Errorf("write %s: %w", c.name, err)
	}
	return string(out), nil
}

func (c *legacyConverter) convert(headerExpr ast.Expr, tmpl *ast.StructLit) (*ast.StructLit, error) {
	var header map[string]any
	hv := cuecontext.New().BuildExpr(headerExpr)
	if err := hv.Decode(&header); err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	typ, _ := header["type"].(string)
	c.role = legacyRoles[typ]
	if c.role == "" {
		return nil, fmt.Errorf("type %q: no role of %s", typ, importPath)
	}
	body := &ast.StructLit{}
	add := func(label string, v ast.Expr) {
		body.Elts = append(body.Elts, &ast.Field{Label: ast.NewIdent(label), Value: v})
	}
	labels, _ := header["labels"].(map[string]any)
	annotations, _ := header["annotations"].(map[string]any)
	// The description is written as its annotation, which a header may set
	// directly instead.
	desc, _ := header["description"].(string)
	if a, ok := annotations[descriptionAnnotation].(string); ok && desc == "" {
		desc = a
		delete(annotations, descriptionAnnotation)
	}
	add("description", ast.NewString(desc))
	if a, ok := header["alias"].(string); ok {
		add("alias", ast.NewString(a))
	}
	if c.role == "#WorkflowStep" {
		if s, ok := labels["scope"].(string); ok {
			add("scope", ast.NewString(s))
			delete(labels, "scope")
		}
		if s, ok := annotations["category"].(string); ok {
			add("category", ast.NewString(s))
			delete(annotations, "category")
		}
	}
	for _, kv := range []struct {
		label string
		m     map[string]any
	}{{"labels", labels}, {"annotations", annotations}} {
		if len(kv.m) > 0 {
			v, err := literalExpr(kv.m)
			if err != nil {
				return nil, err
			}
			add(kv.label, v)
		}
	}

	attrs, _ := header["attributes"].(map[string]any)
	rest := map[string]any{}
	var status map[string]any
	for k, v := range attrs {
		if f, ok := legacyAttributes[c.role][k]; ok {
			e, err := literalExpr(v)
			if err != nil {
				return nil, err
			}
			add(f, e)
			continue
		}
		switch {
		case k == "status" && c.role != "#WorkflowStep" && c.role != "#Source":
			status, _ = v.(map[string]any)
		case k == "workload" && c.role == "#Component":
		default:
			rest[k] = v
		}
	}
	if len(rest) > 0 {
		e, err := literalExpr(rest)
		if err != nil {
			return nil, err
		}
		add("attributes", e)
	}

	for _, d := range tmpl.Elts {
		if f, ok := d.(*ast.Field); ok && labelName(f.Label) == "parameter" {
			p, err := legacyParams(f.Value)
			if err != nil {
				return nil, err
			}
			c.whole = wholeParams(p)
		}
	}
	rewriteParameterReads(tmpl, c.whole)
	if err := dropUnofferedGuards(c.role, tmpl); err != nil {
		return nil, err
	}
	routed, params, err := c.template(tmpl.Elts, true)
	if err != nil {
		return nil, err
	}
	if params == nil {
		params = &ast.StructLit{}
	}
	routed = c.liftTypeHelpers(params, routed)
	declared := map[string]bool{}
	for _, d := range params.Elts {
		if f, ok := d.(*ast.Field); ok {
			declared[labelName(f.Label)] = true
		}
	}
	// A legacy parameter is open, so a user may set a field it reads without
	// declaring: each is a parameter of any type, optional and hidden, which
	// leaves the published schema as it was.
	for _, name := range undeclaredReads(&ast.StructLit{Elts: routed}, declared) {
		params.Elts = append(params.Elts, &ast.Field{Label: ast.NewString(name), Value: &ast.StructLit{Elts: []ast.Decl{
			&ast.Field{Label: ast.NewIdent("type"), Value: ast.NewIdent("_")},
			&ast.Field{Label: ast.NewIdent("optional"), Value: ast.NewBool(true)},
			&ast.Field{Label: ast.NewIdent("hidden"), Value: ast.NewBool(true)},
		}}})
	}
	guardParameterLoops(&ast.StructLit{Elts: routed})
	add("params", params)

	if c.role == "#Component" {
		w, _ := attrs["workload"].(map[string]any)
		workload := &ast.StructLit{}
		for _, k := range []string{"definition", "type"} {
			if v, ok := w[k]; ok {
				e, err := literalExpr(v)
				if err != nil {
					return nil, err
				}
				workload.Elts = append(workload.Elts, &ast.Field{Label: ast.NewIdent(k), Value: e})
			}
		}
		add("workload", workload)
	}
	if status != nil {
		s, err := c.status(status)
		if err != nil {
			return nil, err
		}
		if s != nil {
			add("status", s)
		}
	}

	if fields, ok := legacyPrograms[c.role]; ok {
		run := &ast.StructLit{}
		for _, d := range routed {
			if f, ok := d.(*ast.Field); ok && fields[labelName(f.Label)] {
				body.Elts = append(body.Elts, f)
				continue
			}
			run.Elts = append(run.Elts, d)
		}
		if len(run.Elts) > 0 {
			add("run", run)
		}
		return body, nil
	}
	body.Elts = append(body.Elts, c.lets...)
	body.Elts = append(body.Elts, sinkOutputs(routed)...)
	return body, nil
}

// sinkOutputs moves the conditions and loops around an outputs field into
// it: if c {outputs: {...}} becomes outputs: {if c {...}}. outputs then
// always exists and fills as the conditions resolve, as a legacy template's
// outputs, rendered one by one, behave.
func sinkOutputs(elts []ast.Decl) []ast.Decl {
	var out []ast.Decl
	for _, d := range elts {
		if inner, ok := outputsUnder(d); ok {
			out = append(out, &ast.Field{Label: ast.NewIdent("outputs"), Value: &ast.StructLit{Elts: []ast.Decl{inner}}})
			continue
		}
		out = append(out, d)
	}
	return out
}

// outputsUnder is d, a comprehension whose body, through nested ones, is one
// outputs field, with that field's members in its place.
func outputsUnder(d ast.Decl) (ast.Decl, bool) {
	x, ok := d.(*ast.Comprehension)
	if !ok {
		return nil, false
	}
	s, ok := x.Value.(*ast.StructLit)
	if !ok {
		return nil, false
	}
	var only ast.Decl
	for _, e := range s.Elts {
		if _, isComment := e.(*ast.CommentGroup); isComment {
			continue
		}
		if only != nil {
			return nil, false
		}
		only = e
	}
	if f, ok := only.(*ast.Field); ok && labelName(f.Label) == "outputs" {
		members, ok := f.Value.(*ast.StructLit)
		if !ok {
			return nil, false
		}
		return &ast.Comprehension{Clauses: x.Clauses, Value: &ast.StructLit{Elts: members.Elts}}, true
	}
	inner, ok := outputsUnder(only)
	if !ok {
		return nil, false
	}
	return &ast.Comprehension{Clauses: x.Clauses, Value: &ast.StructLit{Elts: []ast.Decl{inner}}}, true
}

// template routes the template's members to the role's fields: the
// parameters, the #definitions to the file's top level, and the rest by role.
// top is whether elts are the template's own, rather than a comprehension's.
func (c *legacyConverter) template(elts []ast.Decl, top bool) ([]ast.Decl, *ast.StructLit, error) {
	var out []ast.Decl
	var params *ast.StructLit
	_, program := legacyPrograms[c.role]
	for _, d := range elts {
		switch x := d.(type) {
		case *ast.CommentGroup, *ast.LetClause:
			out = append(out, d)
		case *ast.Comprehension:
			s, ok := x.Value.(*ast.StructLit)
			if !ok {
				return nil, nil, fmt.Errorf("a comprehension whose value is not a struct")
			}
			inner, p, err := c.template(s.Elts, false)
			if err != nil {
				return nil, nil, err
			}
			if p != nil {
				return nil, nil, fmt.Errorf("parameter declared under a condition or loop")
			}
			out = append(out, &ast.Comprehension{Clauses: x.Clauses, Value: &ast.StructLit{Elts: inner}})
		case *ast.Field:
			label, isIdent, err := ast.LabelName(x.Label)
			if err != nil {
				return nil, nil, fmt.Errorf("a template field whose name is not a literal")
			}
			switch {
			case label == "parameter" && top:
				p, err := legacyParams(x.Value)
				if err != nil {
					return nil, nil, err
				}
				params = p
			case strings.HasPrefix(label, "#") && top:
				c.top = append(c.top, x)
			case program:
				out = append(out, x)
			default:
				routed, err := c.member(x, label, isIdent, top)
				if err != nil {
					return nil, nil, err
				}
				out = append(out, routed...)
			}
		default:
			return nil, nil, fmt.Errorf("%s in the template", nodeKind(d))
		}
	}
	return out, params, nil
}

// member routes one template field of a role that renders resources.
func (c *legacyConverter) member(x *ast.Field, label string, isIdent, top bool) ([]ast.Decl, error) {
	// A field declared as _ is filled where it is declared again.
	if isIdentNamed(x.Value, "_") {
		return nil, nil
	}
	switch {
	case label == "output" && c.role == "#Component":
		return []ast.Decl{&ast.Field{Label: ast.NewIdent("workload"), Value: &ast.StructLit{Elts: []ast.Decl{
			&ast.Field{Label: ast.NewIdent("resource"), Value: x.Value},
		}}}}, nil
	case label == "outputs" && (c.role == "#Component" || c.role == "#Trait"):
		s, ok := x.Value.(*ast.StructLit)
		if !ok {
			return nil, fmt.Errorf("outputs is not a struct")
		}
		wrapped, err := wrapOutputs(s.Elts)
		if err != nil {
			return nil, err
		}
		return []ast.Decl{&ast.Field{Label: x.Label, Value: &ast.StructLit{Elts: wrapped}}}, nil
	case (label == "patch" || label == "patchOutputs") && c.role == "#Trait",
		label == "output" && c.role == "#Policy":
		return []ast.Decl{x}, nil
	case label == "errs" && c.role == "#Trait":
		f := *x
		f.Label = ast.NewIdent("errors")
		return []ast.Decl{&f}, nil
	case label == "config" && c.role == "#Policy":
		if s, ok := x.Value.(*ast.StructLit); ok && len(s.Elts) == 1 {
			if e, ok := s.Elts[0].(*ast.Field); ok && labelName(e.Label) == "enabled" {
				return []ast.Decl{&ast.Field{Label: ast.NewIdent("enabled"), Value: e.Value}}, nil
			}
		}
		return nil, fmt.Errorf("config holds more than enabled")
	case strings.HasPrefix(label, "_"):
		return []ast.Decl{x}, nil
	case !top:
		return nil, fmt.Errorf("%s, a helper field, under a condition or loop", label)
	case !isIdent || x.Constraint != token.ILLEGAL:
		return nil, fmt.Errorf("helper field %s: a let needs a plain name", label)
	}
	l := &ast.LetClause{Ident: ast.NewIdent(label), Expr: x.Value}
	ast.SetComments(l, ast.Comments(x))
	c.lets = append(c.lets, l)
	return nil, nil
}

// referenced are the names n reads: identifiers other than field labels and
// the selected names of a selector.
func referenced(n ast.Node) map[string]bool {
	read := map[string]bool{}
	astutil.Apply(n, func(c astutil.Cursor) bool {
		id, ok := c.Node().(*ast.Ident)
		if !ok {
			return true
		}
		switch p := c.Parent().Node().(type) {
		case *ast.Field:
			if p.Label == ast.Label(id) {
				return true
			}
		case *ast.SelectorExpr:
			if p.Sel == ast.Label(id) {
				return true
			}
		}
		read[id.Name] = true
		return true
	}, nil)
	return read
}

// undeclaredReads are the parameters n reads that declared does not have, in
// the order first read.
func undeclaredReads(n ast.Node, declared map[string]bool) []string {
	var names []string
	seen := map[string]bool{}
	ast.Walk(n, func(n ast.Node) bool {
		s, ok := n.(*ast.SelectorExpr)
		if !ok || labelName(s.Sel) != "value" {
			return true
		}
		var name string
		switch p := s.X.(type) {
		case *ast.SelectorExpr:
			if isIdentNamed(p.X, "params") {
				name = labelName(p.Sel)
			}
		case *ast.IndexExpr:
			if lit, ok := p.Index.(*ast.BasicLit); ok && isIdentNamed(p.X, "params") {
				name, _ = unquote(lit.Value)
			}
		}
		if name != "" && !declared[name] && !seen[name] {
			seen[name] = true
			names = append(names, name)
		}
		return true
	}, nil)
	return names
}

// guardParameterLoops guards each loop over a parameter read with the read's
// presence: a legacy definition renders each output on its own, so a loop
// over an unset parameter renders nothing rather than failing the rest.
func guardParameterLoops(n ast.Node) {
	ast.Walk(n, func(n ast.Node) bool {
		var clauses *[]ast.Clause
		switch x := n.(type) {
		case *ast.Comprehension:
			clauses = &x.Clauses
		default:
			return true
		}
		var out []ast.Clause
		for i, cl := range *clauses {
			if f, ok := cl.(*ast.ForClause); ok && readsParams(f.Source) && !guardedBy(*clauses, i, f.Source) {
				out = append(out, &ast.IfClause{Condition: &ast.BinaryExpr{Op: token.NEQ, X: f.Source, Y: &ast.BottomLit{}}})
			}
			out = append(out, cl)
		}
		*clauses = out
		return true
	}, nil)
}

// readsParams is whether e reads through params.
func readsParams(e ast.Expr) bool {
	for {
		switch x := e.(type) {
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.Ident:
			return x.Name == "params"
		default:
			return false
		}
	}
}

// guardedBy is whether the clause before clauses[i] tests src's presence.
func guardedBy(clauses []ast.Clause, i int, src ast.Expr) bool {
	if i == 0 {
		return false
	}
	ifc, ok := clauses[i-1].(*ast.IfClause)
	if !ok {
		return false
	}
	b, ok := ifc.Condition.(*ast.BinaryExpr)
	if !ok || b.Op != token.NEQ {
		return false
	}
	x, err1 := nodeText(b.X)
	y, err2 := nodeText(src)
	return err1 == nil && err2 == nil && x == y
}

// liftTypeHelpers moves the helpers a parameter's type reads to the file's
// top level, where a type, compiled on its own, can read them: a helper let,
// or a program's plain field. It returns routed without those fields.
func (c *legacyConverter) liftTypeHelpers(params *ast.StructLit, routed []ast.Decl) []ast.Decl {
	_, program := legacyPrograms[c.role]
	// The helpers a type reads, and those they read in turn.
	values := map[string]ast.Expr{}
	for _, d := range c.lets {
		if l, ok := d.(*ast.LetClause); ok {
			values[l.Ident.Name] = l.Expr
		}
	}
	if program {
		for _, d := range routed {
			if f, ok := d.(*ast.Field); ok {
				if name, isIdent, err := ast.LabelName(f.Label); err == nil && isIdent && f.Constraint == token.ILLEGAL {
					values[name] = f.Value
				}
			}
		}
	}
	lift := map[string]bool{}
	pending := referenced(params)
	for len(pending) > 0 {
		next := map[string]bool{}
		for n := range pending {
			if v, ok := values[n]; ok && !lift[n] {
				lift[n] = true
				for m := range referenced(v) {
					next[m] = true
				}
			}
		}
		pending = next
	}
	var kept []ast.Decl
	for _, d := range c.lets {
		if l, ok := d.(*ast.LetClause); ok && lift[l.Ident.Name] {
			c.top = append(c.top, l)
			continue
		}
		kept = append(kept, d)
	}
	c.lets = kept
	if !program {
		return routed
	}
	var out []ast.Decl
	for _, d := range routed {
		if f, ok := d.(*ast.Field); ok && lift[labelName(f.Label)] && f.Constraint == token.ILLEGAL {
			l := &ast.LetClause{Ident: ast.NewIdent(labelName(f.Label)), Expr: f.Value}
			ast.SetComments(l, ast.Comments(f))
			c.top = append(c.top, l)
			continue
		}
		out = append(out, d)
	}
	return out
}

// dropUnofferedGuards removes each block guarded by the presence of a
// context field the role is never offered, such as a component's
// context.config: it never renders.
func dropUnofferedGuards(role string, n ast.Node) error {
	// A source reads no context surface.
	if role == "#Source" {
		return nil
	}
	surface, err := roleContext(role)
	if err != nil {
		return err
	}
	offered, err := propexpr.Readable(surface)
	if err != nil {
		return err
	}
	dropDeadGuards(n, func(r ast.Expr) bool {
		var field string
		switch r := r.(type) {
		case *ast.SelectorExpr:
			if isIdentNamed(r.X, "context") {
				field = labelName(r.Sel)
			}
		case *ast.IndexExpr:
			if lit, ok := r.Index.(*ast.BasicLit); ok && isIdentNamed(r.X, "context") {
				field, _ = unquote(lit.Value)
			}
		}
		return field != "" && !templateOnly[field] && !offered.Offers(field)
	})
	return nil
}

// dropDeadGuards removes each block guarded only by r != _|_ where never(r):
// a read that is never set, so the block never renders.
func dropDeadGuards(n ast.Node, never func(r ast.Expr) bool) {
	astutil.Apply(n, func(c astutil.Cursor) bool {
		x, ok := c.Node().(*ast.Comprehension)
		if !ok || len(x.Clauses) != 1 {
			return true
		}
		ifc, ok := x.Clauses[0].(*ast.IfClause)
		if !ok {
			return true
		}
		b, ok := ifc.Condition.(*ast.BinaryExpr)
		if !ok || b.Op != token.NEQ {
			return true
		}
		if _, bottom := b.Y.(*ast.BottomLit); bottom && never(b.X) {
			c.Delete()
			return false
		}
		return true
	}, nil)
}

// wrapOutputs writes each output's resource as {resource: r}, through the
// conditions and loops that produce it.
func wrapOutputs(elts []ast.Decl) ([]ast.Decl, error) {
	var out []ast.Decl
	for _, d := range elts {
		switch x := d.(type) {
		case *ast.CommentGroup, *ast.LetClause:
			out = append(out, d)
		case *ast.Field:
			f := *x
			f.Value = &ast.StructLit{Elts: []ast.Decl{&ast.Field{Label: ast.NewIdent("resource"), Value: x.Value}}}
			out = append(out, &f)
		case *ast.Comprehension:
			s, ok := x.Value.(*ast.StructLit)
			if !ok {
				return nil, fmt.Errorf("an outputs comprehension whose value is not a struct")
			}
			inner, err := wrapOutputs(s.Elts)
			if err != nil {
				return nil, err
			}
			out = append(out, &ast.Comprehension{Clauses: x.Clauses, Value: &ast.StructLit{Elts: inner}})
		default:
			return nil, fmt.Errorf("%s in outputs", nodeKind(d))
		}
	}
	return out, nil
}

// noWholeParameter is why a legacy parameter of another shape than named
// parameters does not convert.
const noWholeParameter = "not named parameters: vela/definition has no whole-parameter shape yet"

// legacyParams writes a parameter struct as named parameters.
func legacyParams(v ast.Expr) (*ast.StructLit, error) {
	s, ok := v.(*ast.StructLit)
	if !ok {
		shape := nodeKind(v)
		if b, isBin := v.(*ast.BinaryExpr); isBin && b.Op == token.OR {
			shape = "one of several shapes"
		}
		return nil, fmt.Errorf("parameter is %s, %s", shape, noWholeParameter)
	}
	out := &ast.StructLit{}
	for _, d := range s.Elts {
		switch x := d.(type) {
		case *ast.CommentGroup:
			out.Elts = append(out.Elts, d)
			continue
		case *ast.Field:
			p, err := legacyParam(x)
			if err != nil {
				return nil, err
			}
			out.Elts = append(out.Elts, p)
		default:
			return nil, fmt.Errorf("parameter holds %s, %s", nodeKind(d), noWholeParameter)
		}
	}
	return out, nil
}

// legacyParam writes one parameter: x?: T optional, x: *d | T defaulted,
// x: T required, with its +usage, +short and +ignore markers.
func legacyParam(x *ast.Field) (*ast.Field, error) {
	name, isIdent, err := ast.LabelName(x.Label)
	if err != nil {
		if _, pattern := x.Label.(*ast.ListLit); pattern {
			return nil, fmt.Errorf("parameter is a map of any names, %s", noWholeParameter)
		}
		return nil, fmt.Errorf("a parameter whose name is not a literal")
	}
	typ, def := splitDefault(x.Value)
	p := &ast.StructLit{}
	add := func(label string, v ast.Expr) {
		p.Elts = append(p.Elts, &ast.Field{Label: ast.NewIdent(label), Value: v})
	}
	add("type", typ)
	if def != nil {
		add("default", def)
	}
	// Each parameter says whether it is present: as the SDKs write it.
	switch optional := x.Constraint == token.OPTION; {
	case optional:
		add("optional", ast.NewBool(true))
	case def == nil:
		add("required", ast.NewBool(true))
	}
	var kept []*ast.CommentGroup
	// A +usage runs on over the comment lines after it, up to the next marker.
	var usage []string
	inUsage := false
	for _, cg := range ast.Comments(x) {
		var other []*ast.Comment
		for _, cm := range cg.List {
			text := strings.TrimSpace(strings.TrimPrefix(cm.Text, "//"))
			if inUsage && !strings.HasPrefix(text, "+") {
				usage = append(usage, text)
				continue
			}
			inUsage = false
			switch {
			case strings.HasPrefix(text, "+usage="):
				usage, inUsage = []string{strings.TrimPrefix(text, "+usage=")}, true
			case strings.HasPrefix(text, "+short="):
				add("short", ast.NewString(strings.TrimPrefix(text, "+short=")))
			case text == "+ignore":
				add("hidden", ast.NewBool(true))
			default:
				other = append(other, cm)
			}
		}
		if len(other) > 0 {
			kept = append(kept, &ast.CommentGroup{Doc: cg.Doc, Line: cg.Line, Position: cg.Position, List: other})
		}
	}
	// Without +usage, a parameter's doc comment is its description.
	if len(usage) == 0 {
		var rest []*ast.CommentGroup
		for _, cg := range kept {
			if !cg.Doc || len(usage) > 0 {
				rest = append(rest, cg)
				continue
			}
			for _, cm := range cg.List {
				usage = append(usage, strings.TrimSpace(strings.TrimPrefix(cm.Text, "//")))
			}
		}
		kept = rest
	}
	if len(usage) > 0 {
		add("description", ast.NewString(strings.Join(usage, "\n")))
	}
	var label ast.Label = ast.NewIdent(name)
	if !isIdent {
		label = ast.NewString(name)
	}
	f := &ast.Field{Label: label, Value: p}
	ast.SetComments(f, kept)
	return f, nil
}

// splitDefault is v's type and its default, where one alternative of its
// disjunction is marked *: the type is every alternative, a literal default
// among them, as *"a" | "b" allows "a" and "b".
func splitDefault(v ast.Expr) (ast.Expr, ast.Expr) {
	var alts []ast.Expr
	var collect func(ast.Expr)
	collect = func(e ast.Expr) {
		if b, ok := e.(*ast.BinaryExpr); ok && b.Op == token.OR {
			collect(b.X)
			collect(b.Y)
			return
		}
		alts = append(alts, e)
	}
	collect(v)
	var def ast.Expr
	var rest []ast.Expr
	for _, a := range alts {
		if u, ok := a.(*ast.UnaryExpr); ok && u.Op == token.MUL && def == nil {
			def = u.X
			// The default is one of the values the type allows.
			if _, isLit := u.X.(*ast.BasicLit); isLit {
				rest = append(rest, u.X)
			}
			continue
		}
		rest = append(rest, a)
	}
	if def == nil || len(rest) == 0 {
		return v, nil
	}
	typ := rest[0]
	for _, r := range rest[1:] {
		typ = &ast.BinaryExpr{Op: token.OR, X: typ, Y: r}
	}
	return typ, def
}

// status writes a legacy status's programs as the role's status: each a
// struct, read for its result.
func (c *legacyConverter) status(status map[string]any) (*ast.StructLit, error) {
	out := &ast.StructLit{}
	for _, s := range []struct{ attr, let, read, field string }{
		{"healthPolicy", "_health", "isHealth", "healthy"},
		{"customStatus", "_status", "message", "message"},
	} {
		src, ok := status[s.attr].(string)
		if !ok || strings.TrimSpace(src) == "" {
			continue
		}
		f, err := parser.ParseFile(s.attr, src, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("status %s: %w", s.attr, err)
		}
		prog := &ast.StructLit{}
		for _, d := range f.Decls {
			if imp, ok := d.(*ast.ImportDecl); ok {
				for _, spec := range imp.Specs {
					c.addImport(spec)
				}
				continue
			}
			prog.Elts = append(prog.Elts, d)
		}
		rewriteParameterReads(prog, c.whole)
		out.Elts = append(out.Elts,
			&ast.LetClause{Ident: ast.NewIdent(s.let), Expr: prog},
			&ast.Field{Label: ast.NewIdent(s.field), Value: ast.NewSel(ast.NewIdent(s.let), s.read)})
	}
	for k := range status {
		if k != "healthPolicy" && k != "customStatus" {
			return nil, fmt.Errorf("status %s: only healthPolicy and customStatus", k)
		}
	}
	if len(out.Elts) == 0 {
		return nil, nil
	}
	return out, nil
}

// rewriteParameterReads rewrites the template's reads of its parameters as
// reads of params: parameter.x as params.x.value, and parameter whole as the
// set parameters' values.
func rewriteParameterReads(n ast.Node, whole string) {
	astutil.Apply(n, func(c astutil.Cursor) bool {
		switch x := c.Node().(type) {
		case *ast.SelectorExpr:
			if isIdentNamed(x.X, "parameter") {
				c.Replace(ast.NewSel(&ast.SelectorExpr{X: ast.NewIdent("params"), Sel: x.Sel}, "value"))
				return false
			}
		case *ast.IndexExpr:
			if isIdentNamed(x.X, "parameter") {
				rewriteParameterReads(x.Index, whole)
				c.Replace(ast.NewSel(&ast.IndexExpr{X: ast.NewIdent("params"), Index: x.Index}, "value"))
				return false
			}
		case *ast.Field:
			// A field named parameter is the declaration, not a read.
			if labelName(x.Label) == "parameter" {
				return false
			}
		case *ast.Ident:
			if x.Name == "parameter" {
				if f, ok := c.Parent().Node().(*ast.Field); ok && f.Label == ast.Label(x) {
					return true
				}
				if s, ok := c.Parent().Node().(*ast.SelectorExpr); ok && s.Sel == ast.Label(x) {
					return true
				}
				e, err := parser.ParseExpr("parameter", whole)
				if err != nil {
					panic(err)
				}
				c.Replace(e)
			}
		}
		return true
	}, nil)
}

// wholeParams is the parameters' values, what a legacy template reads as
// parameter: each required or defaulted one, and each other one when set.
func wholeParams(params *ast.StructLit) string {
	var b strings.Builder
	b.WriteString("{")
	for _, d := range params.Elts {
		f, ok := d.(*ast.Field)
		if !ok {
			continue
		}
		name := labelName(f.Label)
		read := "params[" + strconv.Quote(name) + "].value"
		// Required and defaulted parameters are always present; optional keeps
		// a defaulted one absent until set.
		has := map[string]bool{}
		if s, ok := f.Value.(*ast.StructLit); ok {
			for _, e := range s.Elts {
				if pf, ok := e.(*ast.Field); ok {
					has[labelName(pf.Label)] = true
				}
			}
		}
		present := (has["required"] || has["default"]) && !has["optional"]
		if present {
			fmt.Fprintf(&b, "%s: %s, ", strconv.Quote(name), read)
		} else {
			fmt.Fprintf(&b, "if %s != _|_ {%s: %s}, ", read, strconv.Quote(name), read)
		}
	}
	b.WriteString("}")
	return b.String()
}

// literalExpr is v, a decoded value, as a CUE literal.
func literalExpr(v any) (ast.Expr, error) {
	bs, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return parser.ParseExpr("literal", string(bs))
}

func nodeKind(n ast.Node) string {
	switch n.(type) {
	case *ast.EmbedDecl:
		return "an embedded value"
	case *ast.Comprehension:
		return "a comprehension"
	case *ast.LetClause:
		return "a let"
	case *ast.Ellipsis:
		return "... (open)"
	case *ast.StructLit:
		return "a struct"
	case *ast.ListLit:
		return "a list"
	}
	return strconv.Quote(fmt.Sprintf("%T", n))
}

// DecompileLegacy writes src, a legacy definition in CUE, as code for every
// SDK, by way of its vela/definition form.
func DecompileLegacy(src string, bindings Bindings) (*SDKCode, error) {
	converted, err := FromLegacy(src)
	if err != nil {
		return nil, err
	}
	return generateSDK(converted, bindings, false, true)
}

// DecompileCUE writes src, a definition in CUE, as code for every SDK: one
// written against vela/definition as it is, a legacy one by way of its
// vela/definition form.
func DecompileCUE(src string, bindings Bindings) (*SDKCode, error) {
	if _, ok, err := parse(src); err != nil {
		return nil, err
	} else if ok {
		return generateSDK(src, bindings, false, true)
	}
	return DecompileLegacy(src, bindings)
}
