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

package application

import (
	"context"
	"fmt"
	"strings"

	celengine "github.com/kubevela/pkg/cel"
	wfexpressions "github.com/kubevela/workflow/pkg/expressions"
	wfbuiltin "github.com/kubevela/workflow/pkg/tasks/builtin"
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/definition/celexpr"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
)

// ValidateOperationSteps checks the sources of an OperationTemplate and the expressions in its steps, which app holds as
// its own so that errors name them where the author wrote them. offers is what a step of its Operations reads as context.
func (h *ValidatingHandler) ValidateOperationSteps(ctx context.Context, app *v1beta1.Application, offers propexpr.ContextSchema) field.ErrorList {
	path := field.NewPath("spec", "workflow", "steps")
	errs := wfbuiltin.ValidateForEachSteps(path, app.Spec.Workflow.Steps, true)
	errs = append(errs, wfexpressions.MisplacedConditions(path, app.Spec.Workflow.Steps)...)

	if n := len(app.Spec.Sources); n > maxSourcesPerApplication {
		return append(errs, field.TooMany(field.NewPath("spec", "sources"), n, maxSourcesPerApplication))
	}

	blobs := planApplication(app, nil)
	var syntax faultCap
	compiled := true
	for i := range blobs {
		bp := &blobs[i]
		if bp.ctxSchema = offers; bp.sourceIndex < 0 {
			bp.surface = offers.Key()
		}
		if bp.malformed != nil {
			compiled = false
			errs = append(errs, syntax.keep(bp.syntaxAndRoots())...)
			continue
		}
		faults := bp.syntaxAndRootFaults()
		compiled = compiled && len(faults) == 0
		errs = append(errs, bp.fieldErrors(faults, nil, &syntax)...)
	}
	errs = append(errs, syntax.closing()...)
	if !compiled {
		// The checks below read every expression again, and would report the same faults in other words.
		return errs
	}
	errs = append(errs, wfexpressions.Validate(path, app.Spec.Workflow.Steps, app.Spec.Workflow.Mode, celexpr.Roots...)...)

	reported := map[string]bool{}
	var reads faultCap
	for _, bp := range blobs {
		if bp.plan != nil {
			faults := bp.plan.Check(everyRoot, map[string]celengine.Checker{propexpr.ContextIdent: offered(bp, offers)})
			errs = append(errs, bp.fieldErrors(faults, reported, &reads)...)
		}
	}
	errs = append(errs, reads.closing()...)
	return append(errs, h.validateBindings(ctx, app, blobs, &offers, reported, nil)...)
}

// offered refuses a read of a context field, or of a parameter, that an Operation's step does not have.
func offered(bp blobPlan, offers propexpr.ContextSchema) celengine.Checker {
	return celengine.CheckerFunc(func(reads []celengine.Read) []celengine.CheckError {
		var out []celengine.CheckError
		for _, read := range reads {
			if len(read.Path) == 0 || offers.Offers(read.Path[0]) {
				continue
			}
			msg := fmt.Sprintf("context.%s is not there in a %s", read.Path[0], offers.Surface)
			if there := propexpr.SurfacesOffering(read.Path[0]); len(there) > 0 {
				msg += "; it is available in " + strings.Join(there, ", ")
			}
			out = append(out, celengine.CheckError{Property: read.Property, Read: read,
				Err: &refusal{value: bp.leafText(read.Property), msg: msg, settled: true}})
		}
		return out
	})
}
