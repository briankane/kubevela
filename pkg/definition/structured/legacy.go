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
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"

	"github.com/oam-dev/kubevela/pkg/crate/naming"
	"github.com/oam-dev/kubevela/pkg/cue/upgrade"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
)

const (
	descriptionAnnotation = "definition.oam.dev/description"
	aliasAnnotation       = "definition.oam.dev/alias"
	// userPrefix is what the legacy reader puts before a header key that
	// does not name oam.dev.
	userPrefix = "custom.definition.oam.dev/"
)

// userPrefixed is a header's labels or annotations as the legacy reader
// installs them.
func userPrefixed(v any) map[string]any {
	in, _ := v.(map[string]any)
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, val := range in {
		if !strings.Contains(k, "oam.dev") {
			k = userPrefix + k
		}
		out[k] = val
	}
	return out
}

func anyMap(in map[string]string) map[string]any {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// FromLegacy writes a legacy X-Definition, its header and template as CUE,
// as a vela/definition file meaning the same: the same header, parameters
// and render. A definition the vela/definition form cannot say, such as one
// whose parameter is a map rather than named parameters, is an error naming
// what.
func FromLegacy(src string) (out string, err error) {
	defer cuePanic(&err)
	return fromLegacy(src, nil)
}

// CUESchematic is an error unless a legacy definition's schematic is CUE:
// one rendered outside CUE (terraform, helm, kube) has no vela/definition form.
func CUESchematic(schematic map[string]any) error {
	for k := range schematic {
		if k != "cue" {
			return fmt.Errorf("a %s schematic, which renders outside CUE", k)
		}
	}
	return nil
}

// ObjectMeta is a legacy definition object's own labels and annotations.
type ObjectMeta struct {
	Labels, Annotations map[string]string
}

// FromLegacyObject is FromLegacy for a definition read as an object, such as
// a YAML file: meta is the object's, and the converted header carries it
// verbatim, since a legacy CUE header cannot hold a key without oam.dev in it.
func FromLegacyObject(src string, meta ObjectMeta) (out string, err error) {
	defer cuePanic(&err)
	return fromLegacy(src, &meta)
}

func fromLegacy(src string, meta *ObjectMeta) (string, error) {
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
	c := &legacyConverter{imports: map[string]*ast.ImportSpec{}, meta: meta}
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
	// meta is the object's metadata, verbatim, when it was read as one.
	meta  *ObjectMeta
	name  string
	role  string
	m     *roleMapping // where the role's fields sit in the legacy form
	whole string       // what the template reads as parameter
	// wholeType is the parameter's type, where it is one type rather than
	// named parameters.
	wholeType ast.Expr
	wholeDoc  string // its description, the field's doc comment
	imports   map[string]*ast.ImportSpec
	top       []ast.Decl // #definitions lifted from the template
	lets      []ast.Decl // helper fields, as lets
}

func (c *legacyConverter) addImport(s *ast.ImportSpec) {
	path, _ := unquote(s.Path.Value)
	if _, ok := c.imports[path]; !ok {
		c.imports[path] = s
	}
}

// file is the vela/definition file holding body under the definition's name.
func (c *legacyConverter) file(body *ast.StructLit) (string, error) {
	f := &ast.File{Decls: c.top}
	role := &ast.BinaryExpr{Op: token.AND, X: ast.NewSel(ast.NewIdent(PackageName), c.role), Y: body}
	f.Decls = append(f.Decls, &ast.Field{Label: ast.NewString(c.name), Value: role})
	// A legacy template tolerates an import it never uses; the converted
	// file is compiled whole, which does not.
	used := selectorRoots(f)
	paths := make([]string, 0, len(c.imports))
	for p, s := range c.imports {
		if used[importName(s)] {
			paths = append(paths, p)
		}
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
	// A legacy template may hold a field nothing reads, which as a let CUE
	// refuses.
	return dropUnreadLets(string(out))
}

// readsWholeParameter is whether n reads parameter other than through one
// of its fields.
func readsWholeParameter(n ast.Node) bool {
	found := false
	astutil.Apply(n, func(c astutil.Cursor) bool {
		id, ok := c.Node().(*ast.Ident)
		if !ok || id.Name != "parameter" {
			return !found
		}
		switch p := c.Parent().Node().(type) {
		case *ast.Field:
			if p.Label == ast.Label(id) {
				return true
			}
		case *ast.SelectorExpr:
			if p.X == ast.Expr(id) || p.Sel == ast.Label(id) {
				return true
			}
		case *ast.IndexExpr:
			if p.X == ast.Expr(id) {
				return true
			}
		}
		found = true
		return false
	}, nil)
	return found
}

// selectorRoots are the names n reads a selector from, x of x.y: the
// packages it uses among them.
func selectorRoots(n ast.Node) map[string]bool {
	out := map[string]bool{}
	ast.Walk(n, func(n ast.Node) bool {
		if s, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := s.X.(*ast.Ident); ok {
				out[id.Name] = true
			}
		}
		return true
	}, nil)
	return out
}

func (c *legacyConverter) convert(headerExpr ast.Expr, tmpl *ast.StructLit) (*ast.StructLit, error) {
	var header map[string]any
	if err := statusAsText(headerExpr); err != nil {
		return nil, err
	}
	hv := cuecontext.New().BuildExpr(headerExpr)
	if err := hv.Decode(&header); err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if attrs, ok := header["attributes"].(map[string]any); ok {
		if schematic, ok := attrs["schematic"].(map[string]any); ok {
			if err := CUESchematic(schematic); err != nil {
				return nil, err
			}
		}
	}
	typ, _ := header["type"].(string)
	m, err := mappingOfLegacyType(typ)
	if err != nil {
		return nil, err
	}
	c.m = m
	for role, kind := range kinds {
		if kind == m.kind {
			c.role = role
		}
	}
	if m.kind == "policy" {
		rootEnabled(tmpl)
	}
	body := &ast.StructLit{}
	add := func(label string, v ast.Expr) {
		body.Elts = append(body.Elts, &ast.Field{Label: ast.NewIdent(label), Value: v})
	}
	// A header's labels and annotations are the installed object's as the
	// legacy reader writes them: a key naming oam.dev as it is, any other
	// under the user prefix. An object's own are its own.
	if c.meta != nil {
		// An object's replaces stamp is derived from replaces, which the
		// header carries instead.
		olds, err := naming.ReplacesOf(c.meta.Labels, c.meta.Annotations)
		if err != nil {
			return nil, err
		}
		labels, annotations := map[string]string{}, map[string]string{}
		for k, v := range c.meta.Labels {
			if !naming.IsReplacesKey(k) {
				labels[k] = v
			}
		}
		for k, v := range c.meta.Annotations {
			if !naming.IsReplacesKey(k) {
				annotations[k] = v
			}
		}
		header["labels"], header["annotations"] = anyMap(labels), anyMap(annotations)
		if len(olds) > 0 {
			header["replaces"] = olds
		}
	} else {
		header["labels"], header["annotations"] = userPrefixed(header["labels"]), userPrefixed(header["annotations"])
	}
	// The description and alias are written as their annotations, which a
	// header may set directly instead.
	annotations, _ := header["annotations"].(map[string]any)
	desc, _ := header["description"].(string)
	if a, ok := annotations[descriptionAnnotation].(string); ok && desc == "" {
		desc = a
		delete(annotations, descriptionAnnotation)
	}
	header["description"] = desc
	if a, ok := annotations[aliasAnnotation].(string); ok {
		if alias, _ := header["alias"].(string); alias == "" {
			header["alias"] = a
			delete(annotations, aliasAnnotation)
		}
	}
	// An object carries an alias only as its annotation: the empty one the
	// CUE export of an object writes is not the object's.
	if c.meta != nil {
		if _, ok := c.meta.Annotations[aliasAnnotation]; !ok {
			if alias, _ := header["alias"].(string); alias == "" {
				delete(header, "alias")
			}
		}
	}
	// A role that is not a program has its status as programs in the
	// attributes, which convert on their own.
	var status map[string]any
	if attrs, ok := header["attributes"].(map[string]any); ok && !programRoles[m.kind] {
		status, _ = attrs["status"].(map[string]any)
		delete(attrs, "status")
	}
	fields, err := nested(m.headerFields(header))
	if err != nil {
		return nil, err
	}
	for _, f := range fields {
		if s, ok := f.value.(map[string]any); ok && len(s) == 0 {
			continue
		}
		e, err := literalExpr(f.value)
		if err != nil {
			return nil, err
		}
		add(f.path, e)
	}

	hasParameter := false
	for _, d := range tmpl.Elts {
		if f, ok := d.(*ast.Field); ok && labelName(f.Label) == "parameter" {
			hasParameter = true
			if !namedParameters(f.Value) {
				c.wholeType, c.wholeDoc = f.Value, docText(f)
				continue
			}
			p, _, err := legacyParams(f.Value)
			if err != nil {
				return nil, err
			}
			c.whole = wholeParams(p)
		}
	}
	// Undeclared or declared empty, parameter is whatever users set: read
	// whole, it is a whole parameter open to anything.
	if (!hasParameter || emptyParameter(tmpl)) && readsWholeParameter(tmpl) {
		c.whole = ""
		c.wholeType = &ast.StructLit{Elts: []ast.Decl{&ast.Ellipsis{}}}
	}
	c.rewriteReads(tmpl)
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
	if c.wholeType != nil {
		parameter := &ast.StructLit{Elts: []ast.Decl{&ast.Field{Label: ast.NewIdent("type"), Value: c.wholeType}}}
		if c.wholeDoc != "" {
			parameter.Elts = append(parameter.Elts, &ast.Field{Label: ast.NewIdent("description"), Value: ast.NewString(c.wholeDoc)})
		}
		routed = c.liftTypeHelpers(parameter, routed)
		add("parameter", parameter)
		return c.finish(body, routed, status, add)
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
	c.guardOutputLoops(routed)
	add("params", params)
	return c.finish(body, routed, status, add)
}

// finish adds the status and the template's routed fields to body: a
// program's own fields and its run, or a role's lets and fields.
func (c *legacyConverter) finish(body *ast.StructLit, routed []ast.Decl, status map[string]any, add func(string, ast.Expr)) (*ast.StructLit, error) {
	if status != nil {
		s, err := c.status(status)
		if err != nil {
			return nil, err
		}
		if s != nil {
			add("status", s)
		}
	}

	if programRoles[c.m.kind] {
		own := c.m.renderFields()
		run := &ast.StructLit{}
		for _, d := range routed {
			if f, ok := d.(*ast.Field); ok && own[labelName(f.Label)] {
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
	c.hideProviderCalls(body)
	renameClashingLets(body)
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
// parameters, the #definitions the role does not map to the file's top
// level, and the rest by role.
// top is whether elts are the template's own, rather than a comprehension's.
func (c *legacyConverter) template(elts []ast.Decl, top bool) ([]ast.Decl, *ast.StructLit, error) {
	var out []ast.Decl
	var params *ast.StructLit
	program := programRoles[c.m.kind]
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
			case label == "parameter" && top && c.wholeType != nil:
			case label == "parameter" && top:
				p, defs, err := legacyParams(x.Value)
				if err != nil {
					return nil, nil, err
				}
				params = p
				c.top = append(c.top, defs...)
			case strings.HasPrefix(label, "#") && top && !c.mapsTemplate(label):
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

// mapsTemplate is whether the role maps the template's field label, such as
// a composition's #apply.
func (c *legacyConverter) mapsTemplate(label string) bool {
	_, ok := c.m.templateEntry(label)
	return ok
}

// member routes one template field of a role that renders resources.
func (c *legacyConverter) member(x *ast.Field, label string, isIdent, top bool) ([]ast.Decl, error) {
	// A field declared as _ is filled where it is declared again.
	if isIdentNamed(x.Value, "_") {
		return nil, nil
	}
	if c.m.asWritten[label] {
		return []ast.Decl{x}, nil
	}
	if o := c.m.outputs; o != nil && label == o.legacy {
		s, ok := x.Value.(*ast.StructLit)
		if !ok {
			return nil, fmt.Errorf("%s is not a struct", label)
		}
		wrapped, err := wrapOutputs(s.Elts, o.resource)
		if err != nil {
			return nil, err
		}
		return []ast.Decl{&ast.Field{Label: ast.NewIdent(o.field), Value: &ast.StructLit{Elts: wrapped}}}, nil
	}
	if e, ok := c.m.templateEntry(label); ok {
		return mappedField(x, e)
	}
	switch {
	case strings.HasPrefix(label, "_"):
		return []ast.Decl{x}, nil
	case !top:
		return nil, fmt.Errorf("%s, a helper field, under a condition or loop", label)
	case !isIdent || x.Constraint != token.ILLEGAL:
		return nil, fmt.Errorf("helper field %s: a let needs a plain name", label)
	}
	c.lets = addLet(c.lets, x)
	return nil, nil
}

// addLet adds field f to decls as a let of its name: a field declared again
// unifies with the let it already is, as its declarations would.
func addLet(decls []ast.Decl, f *ast.Field) []ast.Decl {
	name := labelName(f.Label)
	for _, d := range decls {
		if l, ok := d.(*ast.LetClause); ok && l.Ident.Name == name {
			l.Expr = &ast.BinaryExpr{Op: token.AND, X: l.Expr, Y: f.Value}
			return decls
		}
	}
	l := &ast.LetClause{Ident: ast.NewIdent(name), Expr: f.Value}
	ast.SetComments(l, ast.Comments(f))
	return append(decls, l)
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

// guardOutputLoops guards each loop generating outputs over a parameter read
// with the read's presence: the controller reads a legacy definition's
// outputs field by field, which leaves out those of a loop over an unset
// parameter rather than failing the rest. Elsewhere the loop fails the
// render, as it did.
func (c *legacyConverter) guardOutputLoops(routed []ast.Decl) {
	if c.m.outputs == nil {
		return
	}
	for _, d := range routed {
		f, ok := d.(*ast.Field)
		if !ok || labelName(f.Label) != c.m.outputs.field {
			continue
		}
		if s, ok := f.Value.(*ast.StructLit); ok {
			for _, e := range s.Elts {
				if x, ok := e.(*ast.Comprehension); ok {
					guardParameterLoops(x)
				}
			}
		}
	}
}

// guardParameterLoops guards the loops of comprehension x over a parameter
// read with the read's presence.
func guardParameterLoops(x *ast.Comprehension) {
	var out []ast.Clause
	for i, cl := range x.Clauses {
		if f, ok := cl.(*ast.ForClause); ok && readsParams(f.Source) && !guardedBy(x.Clauses, i, f.Source) {
			out = append(out, &ast.IfClause{Condition: &ast.BinaryExpr{Op: token.NEQ, X: f.Source, Y: &ast.BottomLit{}}})
		}
		out = append(out, cl)
	}
	x.Clauses = out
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
	program := programRoles[c.m.kind]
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
			c.top = addLet(c.top, f)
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
	surface, err := roleContext(role)
	if errors.Is(err, errNoContext) {
		return nil
	} else if err != nil {
		return err
	}
	offered, err := propexpr.Readable(surface)
	if err != nil {
		return err
	}
	dropDeadGuards(n, func(r ast.Expr) bool {
		field := contextField(r)
		return field != "" && !templateReads(surface, field) && !offered.Offers(field)
	})
	return nil
}

// contextField is the field of context that r reads, at any depth:
// context.parameter.weight reads parameter.
func contextField(r ast.Expr) string {
	for {
		var x ast.Expr
		var field string
		switch e := r.(type) {
		case *ast.SelectorExpr:
			x, field = e.X, labelName(e.Sel)
		case *ast.IndexExpr:
			x = e.X
			if lit, ok := e.Index.(*ast.BasicLit); ok {
				field, _ = unquote(lit.Value)
			}
		default:
			return ""
		}
		if isIdentNamed(x, "context") {
			return field
		}
		r = x
	}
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

// wrapOutputs writes each output's resource r as {<resource>: r}, through
// the conditions and loops that produce it.
func wrapOutputs(elts []ast.Decl, resource string) ([]ast.Decl, error) {
	var out []ast.Decl
	for _, d := range elts {
		switch x := d.(type) {
		case *ast.CommentGroup, *ast.LetClause:
			out = append(out, d)
		case *ast.Field:
			// A hidden field or #definition is a helper the outputs read,
			// not one of them: the controller renders regular fields only.
			if name, isIdent, _ := ast.LabelName(x.Label); isIdent && (strings.HasPrefix(name, "_") || strings.HasPrefix(name, "#")) {
				out = append(out, d)
				continue
			}
			f := *x
			f.Value = &ast.StructLit{Elts: []ast.Decl{&ast.Field{Label: ast.NewIdent(resource), Value: x.Value}}}
			out = append(out, &f)
		case *ast.Comprehension:
			s, ok := x.Value.(*ast.StructLit)
			if !ok {
				return nil, fmt.Errorf("an outputs comprehension whose value is not a struct")
			}
			inner, err := wrapOutputs(s.Elts, resource)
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

// legacyParams writes a parameter struct, one namedParameters accepts, as
// named parameters, and returns the #definitions it declares apart: types
// the parameters share, which the file declares at its top.
func legacyParams(v ast.Expr) (*ast.StructLit, []ast.Decl, error) {
	out := &ast.StructLit{}
	var defs []ast.Decl
	siblingReads(v.(*ast.StructLit))
	for _, d := range v.(*ast.StructLit).Elts {
		switch x := d.(type) {
		case *ast.CommentGroup:
			out.Elts = append(out.Elts, d)
		case *ast.Field:
			if name, isIdent, _ := ast.LabelName(x.Label); isIdent && strings.HasPrefix(name, "#") {
				defs = append(defs, x)
				continue
			}
			p, err := legacyParam(x)
			if err != nil {
				return nil, nil, err
			}
			out.Elts = append(out.Elts, p)
		}
	}
	return out, defs, nil
}

// siblingReads rewrites each read of a parameter from inside the parameter
// struct, as min in replicas: *min | int, as params.min.value: inside
// params, min is the parameter's declaration. A field, let or comprehension
// name of the same name nearer the read keeps it.
func siblingReads(s *ast.StructLit) {
	names := map[string]bool{}
	for _, d := range s.Elts {
		if f, ok := d.(*ast.Field); ok {
			if name, isIdent, _ := ast.LabelName(f.Label); isIdent && !strings.HasPrefix(name, "#") {
				names[name] = true
			}
		}
	}
	for _, d := range s.Elts {
		if f, ok := d.(*ast.Field); ok {
			f.Value = readsOf(f.Value, names).(ast.Expr)
		}
	}
}

// readsOf rewrites, under n, each name in names that nothing nearer
// declares, as params.<name>.value.
func readsOf(n ast.Node, names map[string]bool) ast.Node {
	shadow := func(declared ...string) map[string]bool {
		inner := map[string]bool{}
		for k := range names {
			inner[k] = true
		}
		for _, d := range declared {
			delete(inner, d)
		}
		return inner
	}
	return astutil.Apply(n, func(c astutil.Cursor) bool {
		switch x := c.Node().(type) {
		case *ast.StructLit:
			var declared []string
			for _, d := range x.Elts {
				switch d := d.(type) {
				case *ast.Field:
					if name, isIdent, _ := ast.LabelName(d.Label); isIdent {
						declared = append(declared, name)
					}
				case *ast.LetClause:
					declared = append(declared, d.Ident.Name)
				}
			}
			for i, d := range x.Elts {
				x.Elts[i] = readsOf(d, shadow(declared...)).(ast.Decl)
			}
			return false
		case *ast.Field:
			// A label is a declaration, not a read.
			x.Value = readsOf(x.Value, names).(ast.Expr)
			return false
		case *ast.Comprehension:
			var declared []string
			for _, cl := range x.Clauses {
				if f, ok := cl.(*ast.ForClause); ok {
					if f.Key != nil {
						declared = append(declared, f.Key.Name)
					}
					declared = append(declared, f.Value.Name)
				}
			}
			inner := shadow(declared...)
			for i, cl := range x.Clauses {
				x.Clauses[i] = readsOf(cl, inner).(ast.Clause)
			}
			x.Value = readsOf(x.Value, inner).(ast.Expr)
			return false
		case *ast.SelectorExpr:
			x.X = readsOf(x.X, names).(ast.Expr)
			return false
		case *ast.Ident:
			if names[x.Name] {
				c.Replace(ast.NewSel(ast.NewSel(ast.NewIdent("params"), x.Name), "value"))
			}
		}
		return true
	}, nil)
}

// legacyParam writes one parameter: x?: T optional, x: *d | T defaulted,
// x: T required, with its +usage, +short, +ignore and +ui: markers.
func legacyParam(x *ast.Field) (*ast.Field, error) {
	name, isIdent, err := ast.LabelName(x.Label)
	if err != nil {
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
	var hints []ast.Expr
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
			case strings.HasPrefix(text, "+ui:"):
				hints = append(hints, ast.NewString(strings.TrimPrefix(text, "+ui:")))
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
	if len(hints) > 0 {
		add("ui", ast.NewList(hints...))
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
			continue
		}
		rest = append(rest, a)
	}
	if def == nil || len(rest) == 0 {
		return v, nil
	}
	// The default is one of the values the type allows: one of its shapes,
	// unless the others already allow it.
	if !allows(rest, def) {
		rest = append([]ast.Expr{def}, rest...)
	}
	typ := rest[0]
	for _, r := range rest[1:] {
		typ = &ast.BinaryExpr{Op: token.OR, X: typ, Y: r}
	}
	return typ, def
}

// allows is whether one of alts, written alone, takes def. A shape CUE
// cannot evaluate alone, such as one reading a #definition, is taken as not
// allowing it, which keeps def in the type.
func allows(alts []ast.Expr, def ast.Expr) bool {
	if _, isLit := def.(*ast.BasicLit); isLit {
		// A literal default stays one of the values the type lists, as
		// "x" in *"x" | "y".
		return false
	}
	ctx := cuecontext.New()
	d := ctx.BuildExpr(def)
	if d.Err() != nil {
		return false
	}
	for _, a := range alts {
		if t := ctx.BuildExpr(a); t.Err() == nil && t.Unify(d).Validate(cue.Concrete(true)) == nil {
			return true
		}
	}
	return false
}

// status writes a legacy status's programs as the role's status: each a
// struct, read for its result.
func (c *legacyConverter) status(status map[string]any) (*ast.StructLit, error) {
	out := &ast.StructLit{}
	for _, s := range []struct{ attr, let, read, field string }{
		{"healthPolicy", "_health", "isHealth", "healthy"},
		{"customStatus", "_status", "message", "message"},
		// Each field of a details program is a detail.
		{"details", "_details", "", "details"},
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
		c.rewriteReads(prog)
		if err := dropUnofferedGuards(c.role, prog); err != nil {
			return nil, err
		}
		var read ast.Expr = ast.NewIdent(s.let)
		if s.read != "" {
			read = ast.NewSel(ast.NewIdent(s.let), s.read)
		}
		out.Elts = append(out.Elts,
			&ast.LetClause{Ident: ast.NewIdent(s.let), Expr: prog},
			&ast.Field{Label: ast.NewIdent(s.field), Value: read})
		if s.attr == "healthPolicy" && setsField(prog, "kstatus") {
			ks := ast.NewSel(ast.NewIdent(s.let), "kstatus")
			out.Elts = append(out.Elts, &ast.Comprehension{
				Clauses: []ast.Clause{&ast.IfClause{Condition: &ast.BinaryExpr{X: ks, Op: token.NEQ, Y: &ast.BottomLit{}}}},
				Value:   ast.NewStruct(&ast.Field{Label: ast.NewIdent("kstatus"), Value: ast.NewSel(ast.NewIdent(s.let), "kstatus")}),
			})
		}
	}
	for k := range status {
		if k != "healthPolicy" && k != "customStatus" && k != "details" {
			return nil, fmt.Errorf("status %s: only healthPolicy, customStatus and details", k)
		}
	}
	if len(out.Elts) == 0 {
		return nil, nil
	}
	return out, nil
}

// setsField reports whether s has a field called name, at its top level or
// inside one of its comprehensions.
func setsField(s *ast.StructLit, name string) bool {
	found := false
	ast.Walk(s, func(n ast.Node) bool {
		if found {
			return false
		}
		switch n := n.(type) {
		case *ast.Field:
			if l, _, _ := ast.LabelName(n.Label); l == name {
				found = true
			}
			return false
		case *ast.LetClause:
			return false
		}
		return true
	}, nil)
	return found
}

// rewriteReads rewrites the template's reads of its parameter: as reads of
// params, or of a whole parameter's value.
func (c *legacyConverter) rewriteReads(n ast.Node) {
	if c.wholeType != nil {
		rewriteWholeParameterReads(n)
		return
	}
	rewriteParameterReads(n, c.whole)
}

// rewriteWholeParameterReads rewrites each read of parameter as
// parameter.value, the declaration's own included: there, as everywhere
// in a legacy template, parameter is what users set.
func rewriteWholeParameterReads(n ast.Node) {
	astutil.Apply(n, func(c astutil.Cursor) bool {
		switch x := c.Node().(type) {
		case *ast.Ident:
			if x.Name != "parameter" {
				return true
			}
			if f, ok := c.Parent().Node().(*ast.Field); ok && f.Label == ast.Label(x) {
				return true
			}
			if s, ok := c.Parent().Node().(*ast.SelectorExpr); ok && s.Sel == ast.Label(x) {
				return true
			}
			c.Replace(ast.NewSel(ast.NewIdent("parameter"), "value"))
		}
		return true
	}, nil)
}

// namedParameters is whether a legacy parameter is named parameters: a
// struct of fields with literal names, and nothing else.
func namedParameters(v ast.Expr) bool {
	s, ok := v.(*ast.StructLit)
	if !ok {
		return false
	}
	for _, d := range s.Elts {
		switch x := d.(type) {
		case *ast.CommentGroup:
		case *ast.Field:
			if _, _, err := ast.LabelName(x.Label); err != nil {
				return false
			}
		default:
			return false
		}
	}
	return true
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

// mappedField is the legacy template field x as the role's fields, by its
// mapping e.
func mappedField(x *ast.Field, e mapEntry) ([]ast.Decl, error) {
	if e.sub == nil && e.spread == "" {
		if e.to == labelName(x.Label) {
			return []ast.Decl{x}, nil
		}
		f := atPath(e.to, x.Value)
		ast.SetComments(f, ast.Comments(x))
		return []ast.Decl{f}, nil
	}
	s, ok := x.Value.(*ast.StructLit)
	if !ok {
		return nil, fmt.Errorf("%s is not a struct", e.legacy)
	}
	var out []ast.Decl
	for _, d := range s.Elts {
		f, ok := d.(*ast.Field)
		if !ok {
			return nil, fmt.Errorf("%s holds %s, which the role does not map", e.legacy, nodeKind(d))
		}
		name := labelName(f.Label)
		var sub *mapEntry
		for i := range e.sub {
			if e.sub[i].legacy == name {
				sub = &e.sub[i]
			}
		}
		if sub == nil {
			return nil, fmt.Errorf("%s.%s: the role has no field for it", e.legacy, name)
		}
		fs, err := mappedField(f, *sub)
		if err != nil {
			return nil, err
		}
		out = append(out, fs...)
	}
	return out, nil
}

// atPath is the field at the dotted path p holding v: a: b: v for "a.b".
func atPath(p string, v ast.Expr) *ast.Field {
	parts := strings.Split(p, ".")
	f := &ast.Field{Label: ast.NewIdent(parts[len(parts)-1]), Value: v}
	for i := len(parts) - 2; i >= 0; i-- {
		f = &ast.Field{Label: ast.NewIdent(parts[i]), Value: &ast.StructLit{Elts: []ast.Decl{f}}}
	}
	return f
}

// nested gathers fields by dotted path into one value per top-level field,
// in the order first set.
func nested(fields []pathValue) ([]pathValue, error) {
	var out []pathValue
	index := map[string]int{}
	for _, f := range fields {
		parts := strings.Split(f.path, ".")
		top := parts[0]
		if len(parts) == 1 {
			if _, ok := index[top]; ok {
				return nil, fmt.Errorf("%s is mapped twice", top)
			}
			index[top] = len(out)
			out = append(out, pathValue{top, f.value})
			continue
		}
		i, ok := index[top]
		if !ok {
			i = len(out)
			index[top] = i
			out = append(out, pathValue{top, map[string]any{}})
		}
		m, ok := out[i].value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s is both a value and a struct", top)
		}
		for _, k := range parts[1 : len(parts)-1] {
			sub, ok := m[k].(map[string]any)
			if !ok {
				sub = map[string]any{}
				m[k] = sub
			}
			m = sub
		}
		m[parts[len(parts)-1]] = f.value
	}
	return out, nil
}

// rootEnabled moves a policy's top-level enabled to config.enabled: the
// controller reads it in either place, and the schema maps the second.
func rootEnabled(tmpl *ast.StructLit) {
	var enabled *ast.Field
	for _, d := range tmpl.Elts {
		if f, ok := d.(*ast.Field); ok && labelName(f.Label) == "enabled" && f.Constraint == 0 {
			if enabled != nil {
				return
			}
			enabled = f
		}
	}
	if enabled == nil {
		return
	}
	for _, d := range tmpl.Elts {
		if f, ok := d.(*ast.Field); ok && labelName(f.Label) == "config" {
			return
		}
	}
	enabled.Label = ast.NewIdent("config")
	enabled.Value = &ast.StructLit{Elts: []ast.Decl{&ast.Field{Label: ast.NewIdent("enabled"), Value: enabled.Value}}}
}

// hideProviderCalls writes each let of body that calls a provider as a hidden
// field, which the provider resolver runs and a let it would not, and
// renames the reads of it.
func (c *legacyConverter) hideProviderCalls(body *ast.StructLit) {
	providers := map[string]bool{}
	for path, s := range c.imports {
		if strings.HasPrefix(path, "vela/") {
			providers[importName(s)] = true
		}
	}
	if len(providers) == 0 {
		return
	}
	for i, d := range body.Elts {
		l, ok := d.(*ast.LetClause)
		if !ok || !callsProvider(l.Expr, providers) {
			continue
		}
		from, to := l.Ident.Name, "_"+l.Ident.Name
		for n := 2; namedUnder(body, to); n++ {
			to = fmt.Sprintf("_%s%d", from, n)
		}
		f := &ast.Field{Label: ast.NewIdent(to), Value: l.Expr}
		ast.SetComments(f, ast.Comments(l))
		body.Elts[i] = f
		for _, e := range body.Elts {
			renameRead(e, from, to)
		}
	}
}

// callsProvider is whether e unifies with a definition of one of the
// provider packages named in providers, such as kube.#Get.
func callsProvider(e ast.Expr, providers map[string]bool) bool {
	switch x := e.(type) {
	case *ast.BinaryExpr:
		return x.Op == token.AND && (callsProvider(x.X, providers) || callsProvider(x.Y, providers))
	case *ast.ParenExpr:
		return callsProvider(x.X, providers)
	case *ast.SelectorExpr:
		id, ok := x.X.(*ast.Ident)
		return ok && providers[id.Name] && isDefinition(x.Sel)
	}
	return false
}

// emptyParameter is whether tmpl declares parameter as an empty struct.
func emptyParameter(tmpl *ast.StructLit) bool {
	for _, d := range tmpl.Elts {
		if f, ok := d.(*ast.Field); ok && labelName(f.Label) == "parameter" {
			s, ok := f.Value.(*ast.StructLit)
			return ok && len(s.Elts) == 0
		}
	}
	return false
}

// statusAsText rewrites each status program the header writes as CUE, as
// vela def get does, as the string of it a legacy header holds: a program
// reads context, so as CUE it does not evaluate on its own.
func statusAsText(header ast.Expr) error {
	field := func(e ast.Expr, name string) *ast.Field {
		s, ok := e.(*ast.StructLit)
		if !ok {
			return nil
		}
		for _, el := range s.Elts {
			if f, ok := el.(*ast.Field); ok && labelName(f.Label) == name {
				return f
			}
		}
		return nil
	}
	attrs := field(header, "attributes")
	if attrs == nil {
		return nil
	}
	status := field(attrs.Value, "status")
	if status == nil {
		return nil
	}
	s, ok := status.Value.(*ast.StructLit)
	if !ok {
		return nil
	}
	for _, el := range s.Elts {
		f, ok := el.(*ast.Field)
		if !ok {
			continue
		}
		prog, ok := f.Value.(*ast.StructLit)
		if !ok {
			continue
		}
		text, err := nodeText(&ast.File{Decls: prog.Elts})
		if err != nil {
			return fmt.Errorf("attributes.status.%s: %w", labelName(f.Label), err)
		}
		f.Value = ast.NewString(text)
	}
	return nil
}

// TemplatesSource is a definition kube-trigger keeps as templates, a
// TriggerDefinition or ActionDefinition, as the legacy CUE FromLegacyObject
// reads: main.cue's imports first, then a header of typ, and the rest of
// main.cue as the template.
func TemplatesSource(typ, name, description string, attributes map[string]any, main string) (string, error) {
	f, err := parser.ParseFile("main.cue", main, parser.ParseComments)
	if err != nil {
		return "", err
	}
	header := map[string]any{"type": typ}
	if description != "" {
		header["description"] = description
	}
	if len(attributes) > 0 {
		header["attributes"] = attributes
	}
	hj, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	var imports, rest []ast.Decl
	for _, d := range f.Decls {
		switch d.(type) {
		case *ast.ImportDecl:
			imports = append(imports, d)
		case *ast.Package:
		default:
			rest = append(rest, d)
		}
	}
	importText, err := nodeText(&ast.File{Decls: imports})
	if err != nil {
		return "", err
	}
	body, err := nodeText(&ast.File{Decls: rest})
	if err != nil {
		return "", err
	}
	return importText + "\n" + label(name) + ": " + string(hj) + "\ntemplate: {\n" + body + "\n}\n", nil
}
