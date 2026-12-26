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

package apptrigger

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// ReadsIn returns the paths of every read of one root in the blobs.
type ReadsIn func(root string, blobs ...*runtime.RawExtension) ([][]string, error)

// ValidateReads checks every triggers.<name>.<field> read in app: in its
// components and traits, sources, policies and workflow steps. Each names a
// trigger of app whose TriggerDefinition gives an output, and a field of its
// schema when it declares one. Nil sources check only the names.
func ValidateReads(ctx context.Context, app *v1beta1.Application, readsIn ReadsIn, sources Sources) field.ErrorList {
	types := map[string]string{}
	for _, t := range app.Spec.Triggers {
		types[t.Name] = t.Source.Type
	}
	var errs field.ErrorList
	check := func(p *field.Path, blobs ...*runtime.RawExtension) {
		reads, err := readsIn("triggers", blobs...)
		if err != nil {
			return // reported by the expression checks
		}
		for _, path := range reads {
			if e := checkRead(ctx, types, path, sources); e != "" {
				errs = append(errs, field.Invalid(p, "triggers."+strings.Join(path, "."), e))
			}
		}
	}
	for i, c := range app.Spec.Components {
		blobs := []*runtime.RawExtension{c.Properties}
		for _, tr := range c.Traits {
			blobs = append(blobs, tr.Properties)
		}
		check(field.NewPath("spec", "components").Index(i), blobs...)
	}
	for i, src := range app.Spec.Sources {
		check(field.NewPath("spec", "sources").Index(i), src.Properties)
	}
	for i, pol := range app.Spec.Policies {
		check(field.NewPath("spec", "policies").Index(i), pol.Properties)
	}
	if app.Spec.Workflow != nil {
		for i, step := range app.Spec.Workflow.Steps {
			blobs := []*runtime.RawExtension{step.Properties}
			for _, sub := range step.SubSteps {
				blobs = append(blobs, sub.Properties)
			}
			check(field.NewPath("spec", "workflow", "steps").Index(i), blobs...)
		}
	}
	return errs
}

func checkRead(ctx context.Context, types map[string]string, path []string, sources Sources) string {
	if len(path) < 2 {
		return "read a field of one trigger, such as triggers.<name>.version"
	}
	typ, ok := types[path[0]]
	if !ok {
		return fmt.Sprintf("the application has no trigger named %q", path[0])
	}
	if IsBuiltinSource(typ) {
		return fmt.Sprintf("trigger %q has a %s source, which records nothing to read; a TriggerDefinition's output does", path[0], typ)
	}
	if sources == nil {
		return ""
	}
	fields, declared, err := sources.Schema(ctx, typ)
	switch {
	case err != nil:
		return fmt.Sprintf("trigger %q: %s", path[0], err)
	case declared && !slices.Contains(fields, path[1]):
		return fmt.Sprintf("a %s trigger records %s", typ, strings.Join(fields, ", "))
	}
	return ""
}
