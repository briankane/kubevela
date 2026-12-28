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
	"regexp"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
)

// parsedFile is a vela/definition file taken apart: its other imports, the
// lets and #definitions it shares, and its one definition.
type parsedFile struct {
	alias   string
	imports []*ast.ImportSpec
	top     []ast.Decl
	name    ast.Label
	body    ast.Expr
	role    string // the schema type, such as #Component
	kind    string // its directory under schemas/, such as component
}

// parse takes src apart, with references to the schema requalified to the
// let the stored template binds it to. ok is false when src is not written
// against vela/definition.
func parse(src string) (*parsedFile, bool, error) {
	f, err := parser.ParseFile("-", src, parser.ParseComments)
	if err != nil {
		return nil, false, err
	}
	p := &parsedFile{alias: definitionImport(f)}
	if p.alias == "" {
		return nil, false, nil
	}
	// Resolving names marks the tree, so the check reads a copy of it.
	if check, err := parser.ParseFile("-", src); err == nil {
		if names := unreadLets(check); len(names) > 0 {
			return nil, true, fmt.Errorf("let %s is never read", strings.Join(names, ", "))
		}
	}
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.ImportDecl:
			for _, s := range d.Specs {
				if path, _ := unquote(s.Path.Value); path != importPath {
					p.imports = append(p.imports, s)
				}
			}
		case *ast.LetClause:
			p.top = append(p.top, d)
		case *ast.Field:
			if isShared(d.Label) {
				p.top = append(p.top, d)
				continue
			}
			if p.body != nil {
				return nil, true, fmt.Errorf("%s: one definition per file", labelName(d.Label))
			}
			p.name, p.body = d.Label, d.Value
		case *ast.CommentGroup, *ast.Package:
		default:
			return nil, true, fmt.Errorf("line %d: only imports, lets, #definitions and the definition belong at the top of a definition file", d.Pos().Line())
		}
	}
	if p.body == nil {
		return nil, true, fmt.Errorf("imports %s but declares no definition", importPath)
	}
	role, ok := kindOf(p.body, p.alias, topDefinitions(p.top), nil)
	if !ok {
		return nil, true, fmt.Errorf("%s: not a role of %s, directly or through a let or #definition", labelName(p.name), importPath)
	}
	p.role, p.kind = role, kinds[role]
	for _, d := range append(p.top, p.body) {
		requalify(d, p.alias)
	}
	return p, true, nil
}

// ErrNotSynthesized is returned for a role the synthesizer does not write:
// Convert writes it as the legacy X-Definition the runtime reads.
var ErrNotSynthesized = fmt.Errorf("role not synthesized")

// synthesized are the roles the engine renders.
var synthesized = map[string]bool{"#Component": true, "#Trait": true, "#WorkflowStep": true, "#Trigger": true, "#TriggerAction": true}

// converted are the roles Read reads that the runtime runs as the legacy
// X-Definition Convert writes.
var converted = map[string]bool{"#Policy": true, "#Source": true}

// Synthesized reports whether the engine renders role. A definition of any
// other role runs as the legacy X-Definition Convert writes.
func Synthesized(role string) bool { return synthesized[role] }

// Read evaluates a vela/definition file against the schema and returns the
// definition as data. The schema's markers say what each field is: the
// header, the parameters, or the runtime slot it feeds.
func Read(src string, compile Compile) (d *Definition, ok bool, err error) {
	defer cuePanicOf(&ok, &err)
	return read(src, compile)
}

// RoleOf is the role src's definition is written against, such as
// #Component; ok is false for source that is not one.
func RoleOf(src string) (role string, ok bool, err error) {
	pf, ok, err := parse(src)
	if !ok || err != nil {
		return "", ok, err
	}
	return pf.role, true, nil
}

func read(src string, compile Compile) (*Definition, bool, error) {
	pf, ok, err := parse(src)
	if !ok || err != nil {
		return nil, ok, err
	}
	if !synthesized[pf.role] && !converted[pf.role] {
		return nil, true, ErrNotSynthesized
	}
	name := labelName(pf.name)
	kind, fields, err := roleMarkers(pf.role)
	if err != nil {
		return nil, true, err
	}
	d := &Definition{Role: pf.role, Name: name, Slots: map[string]string{}}
	for _, s := range pf.imports {
		d.Imports = append(d.Imports, importEntry(s))
	}
	if d.Helpers, err = nodeText(&ast.File{Decls: pf.top}); err != nil {
		return nil, true, err
	}
	// The definition as written, run and all, is what is checked against the
	// schema; run is then kept apart, to be lifted when the program is written.
	written, err := nodeText(pf.body)
	if err != nil {
		return nil, true, err
	}
	var runDecls []ast.Decl
	for _, f := range fields {
		for _, m := range f.markers {
			if m.key == "render" && m.value == "run" {
				rf := findField(pf.body, f.path[len(f.path)-1], true)
				if rf == nil {
					continue
				}
				rs, ok := rf.Value.(*ast.StructLit)
				if !ok {
					return nil, true, fmt.Errorf("%s: run must be written in the definition, as a struct", name)
				}
				runDecls = rs.Elts
				if d.Run, err = nodeText(&ast.File{Decls: rs.Elts}); err != nil {
					return nil, true, err
				}
			}
		}
	}
	if d.Body, err = nodeText(pf.body); err != nil {
		return nil, true, err
	}

	surface, err := templateSurface(pf.role, pf.body)
	if err != nil {
		return nil, true, err
	}
	ctxText, err := contextText(surface)
	if err != nil {
		return nil, true, err
	}
	if err := checkContextReads(surface, append(append(append([]ast.Decl{}, pf.top...), runDecls...), &ast.EmbedDecl{Expr: pf.body})); err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}
	v, err := compile(importsText(d.Imports) + schemaText() + d.Helpers + "\n_def: " + schemaLet + "." + pf.role + " & " + written + "\n" + ctxText)
	if err == nil {
		err = withoutRefusals(v.Err())
	}
	if err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}
	def := Hidden(v, "_def")
	if err := withoutRefusals(def.Validate()); err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}
	if err := checkLets(compile, importsText(d.Imports)+schemaText()+d.Helpers+"\n_def: "+schemaLet+"."+pf.role+" & ", written, "\n"+ctxText); err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}

	// A required slot the definition leaves as the schema has it renders
	// nothing.
	bare, err := compile(schemaText() + "_def: " + schemaLet + "." + pf.role + "\n" + ctxText)
	if err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}
	bareDef := Hidden(bare, "_def")
	header := map[string]any{"type": kind}
	var gvks []markedField
	for _, f := range fields {
		fv := def.LookupPath(cue.ParsePath(strings.Join(f.path, ".")))
		for _, m := range f.markers {
			switch m.key {
			case "params":
				if d.Params, err = readParams(fv); err != nil {
					return nil, true, fmt.Errorf("%s: %w", name, err)
				}
				// A definition that extends another may read its parameters too.
				if !def.LookupPath(cue.ParsePath("extends")).Exists() {
					if err := paramReads(pf.body, d.Params); err != nil {
						return nil, true, fmt.Errorf("%s: %w", name, err)
					}
				}
			case "parameter":
				if !fv.Exists() {
					continue
				}
				w := &WholeParameter{Type: sourceText(fv.LookupPath(cue.ParsePath("type")))}
				if w.Type == "" {
					return nil, true, fmt.Errorf("%s: parameter: no type", name)
				}
				w.Description, _ = fv.LookupPath(cue.ParsePath("description")).String()
				d.Parameter = w
			case "render":
				// kstatus is read guarded, so a block set only under an if,
				// absent until a user's value sets it, still has its slot.
				if m.value == "kstatus" && !fv.Exists() && writesPath(pf.body, f.path) {
					d.Slots[m.value] = strings.Join(f.path, ".")
				}
				if fv.Exists() && !(requiredIn(bareDef, f.path) && sameValue(fv, bareDef.LookupPath(cue.ParsePath(strings.Join(f.path, "."))))) {
					d.Slots[m.value] = strings.Join(f.path, ".")
				}
			case "header":
				if !fv.Exists() {
					continue
				}
				var x any
				if err := fv.Decode(&x); err != nil {
					return nil, true, fmt.Errorf("%s: %s: %w", name, strings.Join(f.path, "."), err)
				}
				setPath(header, m.value, x)
			case "gvk":
				gvks = append(gvks, markedField{path: f.path, markers: []marker{m}})
			}
		}
	}
	for _, g := range gvks {
		target := g.markers[0].value
		if getPath(header, target) != nil || getPath(header, "attributes.workload.type") == autodetect {
			continue
		}
		res := def.LookupPath(cue.ParsePath(strings.Join(g.path, ".")))
		api, errA := res.LookupPath(cue.ParsePath("apiVersion")).String()
		k, errK := res.LookupPath(cue.ParsePath("kind")).String()
		if errA == nil && errK == nil {
			setPath(header, target, map[string]any{"apiVersion": api, "kind": k})
		}
	}
	bs, err := json.Marshal(header)
	if err != nil {
		return nil, true, err
	}
	d.Header = &runtime.RawExtension{Raw: bs}
	if d.Run != "" {
		d.Slots["run"] = "run"
	}
	if err := checkOutputReads(def, d, pf.top, pf.body); err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}
	if d.Parameter != nil && len(d.Params) > 0 {
		return nil, true, fmt.Errorf("%s: params and parameter are both set: a definition's parameter is named fields or one type", name)
	}
	samples := sampleParams(d.Params, func(p string) cue.Value {
		return def.LookupPath(cue.MakePath(cue.Str("params"), cue.Str(p), cue.Str("type")))
	})
	if d.Parameter != nil {
		samples = sampleParams([]Param{{Name: wholeSample}}, func(string) cue.Value {
			return def.LookupPath(cue.ParsePath("parameter.type"))
		})
	}
	if err := checkProgram(d, compile, ctxText, samples); err != nil {
		return nil, true, fmt.Errorf("%s: %w", name, err)
	}
	// The Definition CRD requires params, so none is an empty list.
	if d.Params == nil {
		d.Params = []Param{}
	}
	return d, true, nil
}

// wholeSample names a whole parameter's samples.
const wholeSample = "parameter"

// checkWholeProgram is checkProgram for a whole parameter: the program
// compiles with the parameter unset, as its sample, and as each variant.
func checkWholeProgram(d *Definition, compile Compile, ctxText, program string, s samples) error {
	pass := func(value string) error {
		src := importsText(d.Imports) + program + ctxText
		if value != "" {
			src += "parameter: " + value + "\n"
		}
		v, err := compile(src)
		if err == nil {
			err = v.Err()
		}
		if err == nil {
			err = v.Validate()
		}
		return mistakes(err)
	}
	if err := pass(""); err != nil {
		return fmt.Errorf("with parameter unset: %w", err)
	}
	for _, v := range []string{s.min[wholeSample], s.full[wholeSample]} {
		if v == "" {
			continue
		}
		if err := pass(v); err != nil {
			return fmt.Errorf("with parameter %s: %w", v, err)
		}
	}
	for _, v := range s.variants[wholeSample] {
		if err := pass(v); err != nil {
			return fmt.Errorf("with parameter %s: %w", v, err)
		}
	}
	return nil
}

// checkProgram compiles the program that runs, run included, in passes
// that set the parameters as a user might, so what a condition on them guards
// is checked against the types it is built on, such as vela/k8s's. A field
// under a condition is checked only when the condition holds, and nothing
// holds while parameters have no values. The passes are:
//
//   - every parameter at its smallest sample, then the optional ones absent,
//     then each optional one absent alone: conditions on presence;
//   - every parameter at its full sample, optional fields set: conditions on
//     a field within a parameter, such as v.nodePort != _|_ in a loop;
//   - from the full samples, each parameter at each of its variants: each
//     other alternative of a disjunction and the other bool, at any depth:
//     conditions on a value, such as exposeType == "NodePort".
//
// A parameter is set to a sample of its type, as a user would set it: a type
// alone is not set to CUE, and a list of one element opens a loop over it.
// A condition on a number or a string's content (replicas > 1) stays closed.
// The passes run when a definition is read, never when it renders.
func checkProgram(d *Definition, compile Compile, ctxText string, s samples) error {
	program, err := program(d, true)
	if err != nil {
		return err
	}
	if d.Parameter != nil {
		return checkWholeProgram(d, compile, ctxText, program, s)
	}
	pass := func(values map[string]string, absent func(Param) bool, override, with string) error {
		var b strings.Builder
		b.WriteString("parameter: {\n")
		for _, p := range d.Params {
			if p.Removed != "" {
				continue
			}
			v, ok := values[p.Name]
			if p.Name == override {
				v, ok = with, true
			}
			switch {
			case absent(p):
			case ok:
				fmt.Fprintf(&b, "\t%s: %s\n", label(p.Name), v)
			default:
				fmt.Fprintf(&b, "\t%s: _\n", label(p.Name))
			}
		}
		b.WriteString("}\n")
		v, err := compile(importsText(d.Imports) + program + b.String() + ctxText)
		if err == nil {
			err = v.Err()
		}
		if err == nil {
			err = v.Validate()
		}
		return mistakes(err)
	}
	none := func(Param) bool { return false }
	if err := pass(s.min, none, "", ""); err != nil {
		return fmt.Errorf("with every parameter set: %w", err)
	}
	if err := pass(s.min, func(p Param) bool { return !present(p) }, "", ""); err != nil {
		return fmt.Errorf("with optional parameters unset: %w", err)
	}
	for _, unset := range d.Params {
		if present(unset) {
			continue
		}
		if err := pass(s.min, func(p Param) bool { return p.Name == unset.Name }, "", ""); err != nil {
			return fmt.Errorf("with %s unset: %w", unset.Name, err)
		}
	}
	if err := pass(s.full, none, "", ""); err != nil {
		return fmt.Errorf("with every parameter and field set: %w", err)
	}
	for _, p := range d.Params {
		for _, v := range s.variants[p.Name] {
			if err := pass(s.full, none, p.Name, v); err != nil {
				return fmt.Errorf("with %s: %s: %w", p.Name, v, err)
			}
		}
	}
	return nil
}

// mistakes are the errors of a check pass that are mistakes in the
// definition: a field its type does not allow, or a value of the wrong type.
// The rest come of evaluating with values that are only types, such as a
// task's result read before the task has run, and are left to render time.
// A refusal is not a mistake: true & [if bad {"why"}, true][0], as a
// trigger refuses parameters that do not go together, conflicts true with
// its reason when a pass sets them so.
func mistakes(err error) error {
	if err == nil {
		return nil
	}
	var kept []string
	for _, e := range cueerrors.Errors(withoutRefusals(err)) {
		msg := e.Error()
		if strings.Contains(msg, "not allowed") || strings.Contains(msg, "conflicting values") ||
			strings.Contains(msg, "mismatched types") || strings.Contains(msg, "invalid value") {
			kept = append(kept, msg)
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(kept, "; "))
}

// refusal is a refusal's conflict: true with a reason.
var refusal = regexp.MustCompile(`conflicting values true and "[^"]*" \(mismatched types bool and string\)`)

// withoutRefusals is err less its refusals, nil when it has nothing else: a
// definition may refuse what nobody has set yet, such as a choice it needs.
func withoutRefusals(err error) error {
	if err == nil {
		return nil
	}
	var kept []string
	for _, e := range cueerrors.Errors(err) {
		if !refusal.MatchString(e.Error()) {
			kept = append(kept, e.Error())
		}
	}
	if len(kept) == 0 {
		return nil
	}
	return fmt.Errorf("%s", strings.Join(kept, "; "))
}

// contextText declares context as surface, closed, so a read of a
// field the surface does not offer is refused when the definition is read.
// output, outputs and status are added: status and traits read the rendered
// objects, which no surface offers since they do not exist when properties
// are substituted.
func contextText(surface string) (string, error) {
	text, err := propexpr.SurfaceCUE(surface)
	if err != nil {
		return "", err
	}
	for _, f := range renderFields[surface] {
		text += "\n" + f + "?: _"
	}
	return "context: {\n" + text + "\noutput?: _\noutputs?: [string]: _\nstatus?: _\n}\n", nil
}

// templateSurface is the context role's template reads: a component's,
// unless it declares itself a composition, whose apply, read and delete the
// composition engine runs in a context of its own.
func templateSurface(role string, body ast.Expr) (string, error) {
	surface, err := roleContext(role)
	if err != nil || surface != "component" {
		return surface, err
	}
	if declaresComposition(body) {
		return "composition-template", nil
	}
	return surface, nil
}

// declaresComposition is whether body, a struct or the structs it unifies,
// sets type: "composition".
func declaresComposition(body ast.Expr) bool {
	switch x := body.(type) {
	case *ast.BinaryExpr:
		return x.Op == token.AND && (declaresComposition(x.X) || declaresComposition(x.Y))
	case *ast.ParenExpr:
		return declaresComposition(x.X)
	case *ast.StructLit:
		for _, e := range x.Elts {
			if f, ok := e.(*ast.Field); ok && labelName(f.Label) == "type" {
				if b, ok := f.Value.(*ast.BasicLit); ok {
					if v, _ := unquote(b.Value); v == "composition" {
						return true
					}
				}
			}
		}
	}
	return false
}

// templateOnly are the context fields a template reads beside its surface:
// the rendered objects and, in status, the status computed so far.
var templateOnly = map[string]bool{"output": true, "outputs": true, "status": true}

// renderFields are the context fields a surface's template reads that its
// property expressions do not: the controller pushes the Application's
// components into every component render, and a trait renders in its
// component's context.
var renderFields = map[string][]string{"component": {"components"}, "trait": {"components"}}

// templateReads is whether a template on surface reads context.field
// beside what the surface offers.
func templateReads(surface, field string) bool {
	return templateOnly[field] || slices.Contains(renderFields[surface], field)
}

// checkContextReads refuses a read of a context field surface does not
// offer, naming where it is offered. A missing field of a closed struct is
// only incomplete to CUE, so the read is checked here rather than left to
// fail at render.
func checkContextReads(surface string, decls []ast.Decl) error {
	offered, err := propexpr.Readable(surface)
	if err != nil {
		return err
	}
	var errs []string
	seen := map[string]bool{}
	for _, d := range decls {
		ast.Walk(d, func(n ast.Node) bool {
			var field string
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if isIdentNamed(n.X, "context") {
					field = labelName(n.Sel)
				}
			case *ast.IndexExpr:
				if isIdentNamed(n.X, "context") {
					if b, ok := n.Index.(*ast.BasicLit); ok {
						field, _ = unquote(b.Value)
					}
				}
			}
			if field == "" || seen[field] || templateReads(surface, field) || offered.Offers(field) {
				return true
			}
			seen[field] = true
			msg := fmt.Sprintf("context.%s is not offered to a %s", field, offered.Surface)
			if elsewhere := propexpr.SurfacesOffering(field); len(elsewhere) > 0 {
				msg += " (offered to: " + strings.Join(elsewhere, ", ") + ")"
			}
			errs = append(errs, msg)
			return true
		}, nil)
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// setPath sets a dotted path of m, merging into the maps on the way and into
// a map already there.
func setPath(m map[string]any, path string, v any) {
	parts := strings.Split(path, ".")
	for _, p := range parts[:len(parts)-1] {
		next, ok := m[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			m[p] = next
		}
		m = next
	}
	last := parts[len(parts)-1]
	if old, ok := m[last].(map[string]any); ok {
		if nv, ok := v.(map[string]any); ok {
			for k, x := range nv {
				old[k] = x
			}
			return
		}
	}
	m[last] = v
}

func getPath(m map[string]any, path string) any {
	var cur any = m
	for _, p := range strings.Split(path, ".") {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = mm[p]
	}
	return cur
}

// autodetect is the workload type whose kind is found at render time, so it
// has no workload definition.
const autodetect = "autodetects.core.oam.dev"

func readParams(params cue.Value) ([]Param, error) {
	it, err := params.Fields()
	if err != nil {
		return nil, err
	}
	var out []Param
	for it.Next() {
		v := it.Value()
		p := Param{Name: it.Selector().Unquoted()}
		p.Type = sourceText(v.LookupPath(cue.ParsePath("type")))
		if removed, _ := v.LookupPath(cue.ParsePath("removed")).String(); removed != "" && p.Type == "" {
			// A removed parameter is never read, so it needs no type.
			p.Type = "_"
		}
		if p.Type == "" {
			return nil, fmt.Errorf("params.%s: no type", p.Name)
		}
		if dv := v.LookupPath(cue.ParsePath("default")); dv.Exists() {
			p.Default = sourceText(dv)
		}
		str := func(f string) string { s, _ := v.LookupPath(cue.ParsePath(f)).String(); return s }
		flag := func(f string) bool { b, _ := v.LookupPath(cue.ParsePath(f)).Bool(); return b }
		p.Description, p.Short, p.Removed = str("description"), str("short"), str("removed")
		p.Required, p.Optional = flag("required"), flag("optional")
		p.Hidden, p.Immutable, p.Final = flag("hidden"), flag("immutable"), flag("final")
		if ui := v.LookupPath(cue.ParsePath("ui")); ui.Exists() {
			if err := ui.Decode(&p.UI); err != nil {
				return nil, fmt.Errorf("params.%s.ui: %w", p.Name, err)
			}
		}
		out = append(out, p)
	}
	return out, nil
}

// sourceText is v as its author wrote it: the source of each of its
// conjuncts, less those the schema contributes (type!: _, default?: type).
func sourceText(v cue.Value) string {
	var parts []string
	var walk func(v cue.Value, depth int)
	walk = func(v cue.Value, depth int) {
		if op, args := v.Expr(); op == cue.AndOp && depth < 8 {
			for _, a := range args {
				walk(a, depth+1)
			}
			return
		}
		n := v.Source()
		// The schema declares the field, type!: _; any other _ is the
		// author's, a value of any type.
		declared := false
		if f, ok := n.(*ast.Field); ok {
			n, declared = f.Value, f.Constraint == token.NOT
		}
		if n == nil {
			return
		}
		text, err := nodeText(n)
		if err != nil {
			return
		}
		if t := strings.TrimSpace(text); (t != "_" || !declared) && t != "type" {
			parts = append(parts, t)
		}
	}
	walk(v, 0)
	return strings.Join(parts, " & ")
}

func importsText(entries []string) string {
	if len(entries) == 0 {
		return ""
	}
	specs := make([]*ast.ImportSpec, 0, len(entries))
	for _, e := range entries {
		name, path := importParts(e)
		s := &ast.ImportSpec{Path: ast.NewString(path)}
		if name != "" {
			s.Name = ast.NewIdent(name)
		}
		specs = append(specs, s)
	}
	text, _ := nodeText(&ast.File{Decls: []ast.Decl{&ast.ImportDecl{Lparen: token.Blank.Pos(), Specs: specs, Rparen: token.Newline.Pos()}}})
	return text + "\n"
}

// schemaText binds the schema to the let a stored template reads it through.
func schemaText() string {
	return "let " + schemaLet + " = {\n" + schemaPreamble.ReplaceAllString(Schema, "") + "}\n"
}

// paramReads refuses a read of params.<name> where no parameter has the name.
// Only references the parser resolves to the definition's own params field
// count, so a nested field or loop variable named params is left alone.
func paramReads(body ast.Expr, params []Param) error {
	declared := map[string]bool{}
	for _, p := range params {
		declared[p.Name] = true
	}
	own := map[ast.Node]bool{}
	var operands func(e ast.Expr)
	operands = func(e ast.Expr) {
		switch x := e.(type) {
		case *ast.BinaryExpr:
			operands(x.X)
			operands(x.Y)
		case *ast.StructLit:
			for _, el := range x.Elts {
				if f, ok := el.(*ast.Field); ok && labelName(f.Label) == "params" {
					own[f.Value] = true
				}
			}
		}
	}
	operands(body)
	var bad error
	ast.Walk(body, func(n ast.Node) bool {
		var x ast.Expr
		var key string
		switch r := n.(type) {
		case *ast.SelectorExpr:
			x, key = r.X, labelName(r.Sel)
		case *ast.IndexExpr:
			lit, ok := r.Index.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			x, key = r.X, unquoteOr(lit.Value)
		default:
			return true
		}
		if id, ok := x.(*ast.Ident); ok && bad == nil && own[id.Node] && !declared[key] {
			bad = fmt.Errorf("params.%s: read, but no parameter is declared by that name", key)
		}
		return bad == nil
	}, nil)
	return bad
}

func unquoteOr(s string) string {
	if u, err := unquote(s); err == nil {
		return u
	}
	return s
}

// requiredIn is whether path is a required field of v: one that exists
// whether or not a definition sets it.
func requiredIn(v cue.Value, path []string) bool {
	parent := v.LookupPath(cue.ParsePath(strings.Join(path[:len(path)-1], ".")))
	iter, err := parent.Fields(cue.Optional(true))
	if err != nil {
		return false
	}
	for iter.Next() {
		if iter.Selector().String() == path[len(path)-1] {
			return !iter.IsOptional()
		}
	}
	return false
}

// sameValue is whether a and b each subsume the other and are written the
// same: a condition left unresolved subsumes as nothing, but still renders.
func sameValue(a, b cue.Value) bool {
	return b.Exists() && a.Subsume(b) == nil && b.Subsume(a) == nil && sourceText(a) == sourceText(b)
}

// checkLets validates the value of every let in body as a field's is: a
// let holds a call, such as a package function's, whose result alone may be
// read, and a value unified into one field does not report the conflicts of
// its others. Each let gets a hidden field beside it holding its value, and
// the definition compiled with them, between before and after, is
// validated.
func checkLets(compile Compile, before, body, after string) error {
	x, err := parser.ParseExpr("body", body, parser.ParseComments)
	if err != nil {
		return err
	}
	n := 0
	ast.Walk(x, func(node ast.Node) bool {
		st, ok := node.(*ast.StructLit)
		if !ok {
			return true
		}
		var elts []ast.Decl
		for _, e := range st.Elts {
			elts = append(elts, e)
			if l, ok := e.(*ast.LetClause); ok {
				n++
				elts = append(elts, &ast.Field{Label: ast.NewIdent(letField + l.Ident.Name), Value: ast.NewIdent(l.Ident.Name)})
			}
		}
		st.Elts = elts
		return true
	}, nil)
	if n == 0 {
		return nil
	}
	text, err := nodeText(x)
	if err != nil {
		return err
	}
	v, err := compile(before + text + after)
	if err == nil {
		err = v.Err()
	}
	if err == nil {
		err = withoutRefusals(Hidden(v, "_def").Validate(cue.Hidden(true)))
	}
	if err != nil {
		return fmt.Errorf("%s", strings.ReplaceAll(err.Error(), "_def."+letField, "let "))
	}
	return nil
}

// letField prefixes the hidden field checkLets gives a let.
const letField = "_vela_let_"

// writesPath reports whether n sets the field at path, through structs and
// comprehensions but not lets.
func writesPath(n ast.Node, path []string) bool {
	if len(path) == 0 {
		return true
	}
	var elts []ast.Decl
	switch n := n.(type) {
	case *ast.StructLit:
		elts = n.Elts
	case *ast.Comprehension:
		return writesPath(n.Value, path)
	case *ast.BinaryExpr:
		return writesPath(n.X, path) || writesPath(n.Y, path)
	default:
		return false
	}
	for _, e := range elts {
		switch e := e.(type) {
		case *ast.Field:
			if l, _, _ := ast.LabelName(e.Label); l == path[0] && writesPath(e.Value, path[1:]) {
				return true
			}
		case *ast.Comprehension:
			if writesPath(e.Value, path) {
				return true
			}
		case *ast.EmbedDecl:
			if writesPath(e.Expr, path) {
				return true
			}
		}
	}
	return false
}
