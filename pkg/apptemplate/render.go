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

// Package apptemplate reads, checks and renders ApplicationTemplates (KEP-2.9).
package apptemplate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/build"
	"cuelang.org/go/cue/cuecontext"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	utiljson "k8s.io/apimachinery/pkg/util/json"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/apptrigger"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
	"github.com/oam-dev/kubevela/pkg/workflow/step"
)

const (
	parameterField = "parameter"
	outputField    = "output"
	// parameterSchema holds what the template writes as its parameter. A definition is closed, so a value the template
	// does not declare is refused.
	parameterSchema = "#VelaTemplateParameter"
)

// ErrParameters is values that do not fit a template's parameter, one that is needed and not set included.
var ErrParameters = errors.New("the parameters do not fit the template")

// Install is what a template is rendered for.
type Install struct {
	Name       string
	Parameters []byte
	Info       tenancyctx.Info
}

// Output is what a template makes: the parts of an Application.
type Output struct {
	Components []common.ApplicationComponent `json:"components"`
	Policies   []v1beta1.AppPolicy           `json:"policies,omitempty"`
	Workflow   *v1beta1.Workflow             `json:"workflow,omitempty"`
	Sources    []v1beta1.ApplicationSource   `json:"sources,omitempty"`
	Triggers   []v1beta1.ApplicationTrigger  `json:"triggers,omitempty"`
}

// Render renders a template for an install, with the types it writes. A type that requires does not list is refused.
func Render(spec v1alpha1.ApplicationTemplateSpec, in Install) (*Output, error) {
	v, err := compile(spec.Files, in)
	if err != nil {
		return nil, err
	}
	if err := v.LookupPath(cue.ParsePath(parameterField)).Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("%w: %s", ErrParameters, details(err))
	}
	out := v.LookupPath(cue.ParsePath(outputField))
	if !out.Exists() {
		return nil, errors.New("the template has no output")
	}
	if err := out.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("output: %s", details(err))
	}
	raw, err := out.MarshalJSON()
	if err != nil {
		return nil, fmt.Errorf("output: %s", details(err))
	}
	if raw, err = asStored(raw); err != nil {
		return nil, fmt.Errorf("output: %w", err)
	}
	o := &Output{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(o); err != nil {
		return nil, fmt.Errorf("output: %w", err)
	}
	return o, o.check(spec.Requires.Definitions)
}

// asStored writes JSON as the API server does, with its keys sorted and its numbers in one form. An Application whose
// properties differ by a byte from its last revision's gets a new one.
func asStored(raw []byte) ([]byte, error) {
	var v any
	if err := utiljson.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	return utiljson.Marshal(v)
}

// compile builds the template's CUE with the install's parameters and context.
func compile(files map[string]string, in Install) (cue.Value, error) {
	context, err := json.Marshal(map[string]any{
		"install": map[string]any{"name": in.Name},
		"tenant":  in.Info.Filled().Tenant,
		"project": in.Info.Filled().Project,
	})
	if err != nil {
		return cue.Value{}, err
	}
	inst := build.NewContext().NewInstance("", nil)
	declared := false
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if !isTemplateCUE(name) {
			continue
		}
		f, err := parser.ParseFile(name, files[name], parser.ParseComments)
		if err != nil {
			return cue.Value{}, errors.New(details(err))
		}
		if err := standardImports(f); err != nil {
			return cue.Value{}, err
		}
		found, err := asSchema(f)
		if err != nil {
			return cue.Value{}, err
		}
		declared = declared || found
		// Files are one package whatever each calls it.
		f.Decls = slices.DeleteFunc(f.Decls, func(d ast.Decl) bool { _, ok := d.(*ast.Package); return ok })
		// Printed and read again, since references were bound to the parameter before it was renamed.
		src, err := format.Node(f)
		if err != nil {
			return cue.Value{}, errors.New(details(err))
		}
		if err := add(inst, name, string(src)); err != nil {
			return cue.Value{}, err
		}
	}
	given := "context: " + string(context) + "\n"
	if !declared {
		given += parameterSchema + ": {}\n"
	}
	given += parameterField + ": " + parameterSchema + "\n"
	if err := add(inst, "-", given); err != nil {
		return cue.Value{}, err
	}
	v := cuecontext.New().BuildInstance(inst)
	if v.Err() != nil {
		return cue.Value{}, errors.New(details(v.Err()))
	}
	if len(bytes.TrimSpace(in.Parameters)) == 0 {
		return v, nil
	}
	var values map[string]any
	if err := json.Unmarshal(in.Parameters, &values); err != nil {
		return cue.Value{}, fmt.Errorf("%w: %w", ErrParameters, err)
	}
	given = string(in.Parameters)
	filled := v.FillPath(cue.ParsePath(parameterField), v.Context().CompileString(given, cue.Filename("parameters")))
	if err := filled.LookupPath(cue.ParsePath(parameterField)).Validate(); err != nil {
		return cue.Value{}, fmt.Errorf("%w: %s", ErrParameters, details(err))
	}
	return filled, nil
}

// Source is a template's CUE as one file, for what reads a definition's template.
func Source(files map[string]string) (string, error) {
	merged, imported := &ast.File{}, map[string]bool{}
	var body []ast.Decl
	for _, name := range slices.Sorted(maps.Keys(files)) {
		if !isTemplateCUE(name) {
			continue
		}
		f, err := parser.ParseFile(name, files[name], parser.ParseComments)
		if err != nil {
			return "", errors.New(details(err))
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.Package:
			case *ast.ImportDecl:
				for _, spec := range d.Specs {
					src, err := format.Node(&ast.ImportDecl{Specs: []*ast.ImportSpec{spec}})
					if err != nil {
						return "", err
					}
					if !imported[string(src)] {
						imported[string(src)] = true
						merged.Decls = append(merged.Decls, &ast.ImportDecl{Specs: []*ast.ImportSpec{spec}})
					}
				}
			default:
				body = append(body, d)
			}
		}
	}
	merged.Decls = append(merged.Decls, body...)
	src, err := format.Node(merged)
	return string(src), err
}

// add puts src in inst, in the one package its files share a scope through.
func add(inst *build.Instance, name, src string) error {
	f, err := parser.ParseFile(name, "package template\n"+src, parser.ParseComments)
	if err != nil {
		return errors.New(details(err))
	}
	if err := inst.AddSyntax(f); err != nil {
		return errors.New(details(err))
	}
	return nil
}

// asSchema renames the file's parameter to the schema's name, and reports whether it has one.
func asSchema(f *ast.File) (bool, error) {
	found := false
	for _, d := range f.Decls {
		field, ok := d.(*ast.Field)
		if !ok {
			continue
		}
		name, _, err := ast.LabelName(field.Label)
		switch {
		case err != nil:
			continue
		case name == "context" || name == parameterSchema:
			return false, fmt.Errorf("%s: %s is KubeVela's to set", f.Filename, name)
		case name == parameterField:
			field.Label, found = ast.NewIdent(parameterSchema), true
		}
	}
	return found, nil
}

// standardImports refuses anything but CUE's own packages, which compute and reach nothing.
func standardImports(f *ast.File) error {
	for _, spec := range f.Imports {
		p, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return err
		}
		first, _, _ := strings.Cut(p, "/")
		if strings.Contains(first, ".") || first == "vela" {
			return fmt.Errorf("%s imports %s: a template may import CUE's standard packages only", f.Filename, p)
		}
	}
	return nil
}

// isTemplateCUE is whether a file is part of what is rendered.
func isTemplateCUE(name string) bool {
	return path.Ext(name) == ".cue" && !strings.HasSuffix(name, "_test.cue")
}

func details(err error) string { return strings.TrimSpace(cueerrors.Details(err, nil)) }

// typeUse is a place a template names a definition.
type typeUse struct {
	kind v1alpha1.DefinitionKind
	at   string
	typ  *string
}

func (o *Output) uses() []typeUse {
	var out []typeUse
	for i := range o.Components {
		c := &o.Components[i]
		out = append(out, typeUse{v1alpha1.DefinitionKindComponent, "component " + c.Name, &c.Type})
		for j := range c.Traits {
			out = append(out, typeUse{v1alpha1.DefinitionKindTrait, "a trait of component " + c.Name, &c.Traits[j].Type})
		}
	}
	for i := range o.Policies {
		out = append(out, typeUse{v1alpha1.DefinitionKindPolicy, "policy " + o.Policies[i].Name, &o.Policies[i].Type})
	}
	if o.Workflow != nil {
		for i := range o.Workflow.Steps {
			s := &o.Workflow.Steps[i]
			out = append(out, typeUse{v1alpha1.DefinitionKindWorkflowStep, "step " + s.Name, &s.Type})
			for j := range s.SubSteps {
				out = append(out, typeUse{v1alpha1.DefinitionKindWorkflowStep, "step " + s.SubSteps[j].Name, &s.SubSteps[j].Type})
			}
		}
	}
	for i := range o.Sources {
		out = append(out, typeUse{v1alpha1.DefinitionKindSource, "source " + o.Sources[i].Name, &o.Sources[i].Type})
	}
	for i := range o.Triggers {
		t := &o.Triggers[i]
		out = append(out, typeUse{v1alpha1.DefinitionKindTrigger, "the source of trigger " + t.Name, &t.Source.Type},
			typeUse{v1alpha1.DefinitionKindAction, "the action of trigger " + t.Name, &t.Action.Type})
	}
	return out
}

func builtin(kind v1alpha1.DefinitionKind, typ string) bool {
	switch kind {
	case v1alpha1.DefinitionKindPolicy:
		return appfile.IsBuiltinPolicyType(typ)
	case v1alpha1.DefinitionKindWorkflowStep:
		return step.IsBuiltinWorkflowStepType(typ)
	case v1alpha1.DefinitionKindTrigger:
		return apptrigger.IsBuiltinSource(typ)
	}
	return false
}

// check refuses what a template may not make, whatever it was given.
func (o *Output) check(listed []v1alpha1.RequiredDefinition) error {
	if len(o.Components) == 0 {
		return errors.New("output has no components")
	}
	for _, c := range o.Components {
		if c.Type == "addon" || c.Type == "crate" {
			return fmt.Errorf("component %s is of type %s, which extends the Platform: a template lists what it needs in requires", c.Name, c.Type)
		}
	}
	for _, p := range o.Policies {
		switch p.Type {
		case v1alpha1.TopologyPolicyType, v1alpha1.EnvBindingPolicyType:
			return fmt.Errorf("policy %s is of type %s: where an install goes is for whoever installs it", p.Name, p.Type)
		case v1alpha1.OverridePolicyType:
			if err := overrideSetsNoType(p); err != nil {
				return err
			}
		}
	}
	if o.Workflow != nil && o.Workflow.Ref != "" {
		return errors.New("workflow.ref names an object outside the template: write the steps in it")
	}
	known := map[string]bool{}
	for _, d := range listed {
		known[string(d.Kind)+"/"+d.Name] = true
	}
	for _, u := range o.uses() {
		if !known[string(u.kind)+"/"+*u.typ] && !builtin(u.kind, *u.typ) {
			return fmt.Errorf("%s is of type %s, which requires.definitions does not list with kind %s", u.at, *u.typ, u.kind)
		}
	}
	return nil
}

// overrideSetsNoType refuses an override policy that names a type, which would be one requires.definitions does not see.
func overrideSetsNoType(p v1beta1.AppPolicy) error {
	if p.Properties == nil {
		return nil
	}
	spec := v1alpha1.OverridePolicySpec{}
	if err := json.Unmarshal(p.Properties.Raw, &spec); err != nil {
		return fmt.Errorf("policy %s: %w", p.Name, err)
	}
	for _, c := range spec.Components {
		if c.Type != "" || len(c.Traits) > 0 {
			return fmt.Errorf("policy %s overrides a type or trait: write it in the template's components", p.Name)
		}
	}
	return nil
}

// Pin sets each type to the one this hub resolved it to when the template was published.
func (o *Output) Pin(pinned []v1alpha1.PinnedDefinition) {
	at := map[string]string{}
	for _, d := range pinned {
		at[string(d.Kind)+"/"+d.Name] = d.Type
	}
	for _, u := range o.uses() {
		if typ := at[string(u.kind)+"/"+*u.typ]; typ != "" {
			*u.typ = typ
		}
	}
}

// Spec is what the template makes as an Application's own.
func (o *Output) Spec() v1beta1.ApplicationSpec {
	return v1beta1.ApplicationSpec{Components: o.Components, Policies: o.Policies, Workflow: o.Workflow, Sources: o.Sources, Triggers: o.Triggers}
}
