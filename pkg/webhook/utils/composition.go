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

package utils

import (
	"context"
	"errors"
	"fmt"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/parser"
	utilfeature "k8s.io/apiserver/pkg/util/feature"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/features"
)

// lifecycleFields are the template fields that make a component a
// composition, in the order a refusal names them.
var lifecycleFields = []string{"#apply", "#read", "#delete"}

// ValidateComposition checks a ComponentDefinition against its type. A
// composition needs EnableCompositions, a CUE template with #apply, no output
// or outputs, #read and #delete as structs, and a healthPolicy whose failed,
// if set, is a bool; the template compiles against the CompositionCompiler
// with calls disabled, so admission never reaches an API. A definition of no
// type with #apply, #read or #delete is refused, so nothing becomes a
// composition by accident.
func ValidateComposition(ctx context.Context, cd *v1beta1.ComponentDefinition) error {
	tmpl := ""
	if cd.Spec.Schematic != nil && cd.Spec.Schematic.CUE != nil {
		tmpl = cd.Spec.Schematic.CUE.Template
	}
	if cd.Spec.Type != v1beta1.ComponentTypeComposition {
		if tmpl == "" {
			return nil
		}
		fields, err := topLevelFields(tmpl)
		if err != nil {
			// The template's own validation reports a syntax error.
			return nil
		}
		for _, f := range lifecycleFields {
			if fields[f] {
				return fmt.Errorf(`%s makes this a composition; set attributes: type: "composition" (spec.type: composition)`, f)
			}
		}
		return nil
	}
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableCompositions) {
		return errors.New("compositions need the EnableCompositions feature gate")
	}
	if tmpl == "" {
		return errors.New("a composition needs a CUE template")
	}
	fields, err := topLevelFields(tmpl)
	if err != nil {
		return err
	}
	if !fields["#apply"] {
		return errors.New("a composition needs #apply")
	}
	for _, f := range []string{"output", "outputs"} {
		if fields[f] {
			return fmt.Errorf("a composition has #apply instead of %s; remove %s", f, f)
		}
	}
	val, err := compileForValidation(ctx, velacuex.CompositionCompiler.Get(), openTemplate(tmpl))
	if err != nil {
		return err
	}
	if err := checkError(val.Err()); err != nil {
		return err
	}
	for _, f := range lifecycleFields {
		v := val.LookupPath(cue.MakePath(cue.Def(f[1:])))
		if v.Exists() && v.IncompleteKind()&cue.StructKind == 0 {
			return fmt.Errorf("%s must be a struct", f)
		}
	}
	if cd.Spec.Status != nil && cd.Spec.Status.HealthPolicy != "" {
		policy := cuecontext.New().CompileString("context: _\n" + cd.Spec.Status.HealthPolicy)
		if failed := policy.LookupPath(cue.ParsePath("failed")); failed.Exists() && failed.IncompleteKind()&cue.BoolKind == 0 {
			return errors.New("healthPolicy's failed must be a bool")
		}
	}
	return nil
}

// topLevelFields names the template's top-level fields, from its syntax
// alone.
func topLevelFields(tmpl string) (map[string]bool, error) {
	f, err := parser.ParseFile("template", tmpl)
	if err != nil {
		return nil, err
	}
	fields := map[string]bool{}
	for _, d := range f.Decls {
		field, ok := d.(*ast.Field)
		if !ok {
			continue
		}
		if name, _, err := ast.LabelName(field.Label); err == nil {
			fields[name] = true
		}
	}
	return fields, nil
}
