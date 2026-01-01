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

package operation

import (
	"fmt"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	wfexpressions "github.com/kubevela/workflow/pkg/expressions"
	"k8s.io/apimachinery/pkg/util/validation/field"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
)

// conditionReads stands for what the workflow engine puts beside a condition, with values of the right kinds. What only
// a run can tell is left open.
const conditionReads = `
inputs: {[string]: _}
status: {[string]: {
	id: string, name: string, type: string, phase: string, message: string, reason: string
	firstExecuteTime: string, lastExecuteTime: string
	failed: false, succeeded: true, skipped: false, timeout: false, failedAfterRetries: false, terminate: false
}}
context: {cluster: "local", ...}
parameter: {...}
`

// stepStatusFields are the fields of a step in a condition's status.
var stepStatusFields = map[string]bool{
	"id": true, "name": true, "type": true, "phase": true, "message": true, "reason": true, "firstExecuteTime": true, "lastExecuteTime": true,
	"failed": true, "succeeded": true, "skipped": true, "timeout": true, "failedAfterRetries": true, "terminate": true,
}

// CheckConditions checks the conditions of spec's steps that are written in CUE, since the engine skips a step whose
// condition it can't read. Those written as $( ) are checked with the other expressions.
func CheckConditions(spec *v2alpha1.OperationTemplateSpec) field.ErrorList {
	names, loops := map[string]bool{}, []string{}
	for _, s := range spec.Workflow.Steps {
		names[s.Name] = true
		if s.ForEach != nil {
			loops = append(loops, s.Name+"-")
		}
		for _, sub := range s.SubSteps {
			names[sub.Name] = true
		}
	}
	isStep := func(name string) bool {
		if names[name] {
			return true
		}
		// The passes of a loop are named after it, and only a run knows how many there are.
		for _, prefix := range loops {
			if strings.HasPrefix(name, prefix) {
				return true
			}
		}
		return false
	}
	var errs field.ErrorList
	check := func(at *field.Path, s *oamv1alpha1.WorkflowStepBase) {
		if s.If == "" || s.If == "always" || wfexpressions.IsCondition(s.If) || wfexpressions.MisplacedCondition(s.If) {
			return
		}
		if why := conditionFault(spec, s, isStep); why != "" {
			errs = append(errs, field.Invalid(at.Child("if"), s.If, why))
		}
	}
	steps := field.NewPath("spec", "workflow", "steps")
	for i := range spec.Workflow.Steps {
		s := &spec.Workflow.Steps[i]
		check(steps.Index(i), &s.WorkflowStepBase)
		for j := range s.SubSteps {
			check(steps.Index(i).Child("subSteps").Index(j), &s.SubSteps[j])
		}
	}
	return errs
}

// conditionFault is why the engine could never read s's condition, or "".
func conditionFault(spec *v2alpha1.OperationTemplateSpec, s *oamv1alpha1.WorkflowStepBase, isStep func(string) bool) string {
	// The engine puts a condition in a file in just this way.
	src := "if: " + s.If + "\n" + conditionReads
	file, err := parser.ParseFile("", src)
	if err != nil {
		return "it is not CUE: " + err.Error()
	}
	inputs := map[string]bool{}
	for _, in := range s.Inputs {
		inputs[in.From] = true
	}
	var why string
	var reads [][]string
	ast.Walk(file.Decls[0], func(n ast.Node) bool {
		if why != "" {
			return false
		}
		path := readPath(n)
		if len(path) > 1 {
			reads = append(reads, path)
		}
		switch {
		case len(path) > 1 && path[0] == "status" && !isStep(path[1]):
			why = fmt.Sprintf("there is no step %q", path[1])
		case len(path) > 2 && path[0] == "status" && !stepStatusFields[path[2]]:
			why = fmt.Sprintf("a step's status has no %q", path[2])
		case len(path) > 1 && path[0] == "inputs" && !inputs[path[1]]:
			why = fmt.Sprintf("the step has no input from %q", path[1])
		case len(path) > 2 && path[0] == "context" && path[1] == velaprocess.ContextOperationParams && !declares(spec.Parameters, path[2]):
			why = fmt.Sprintf("the template has no parameter %q", path[2])
		}
		return true
	}, nil)
	if why != "" {
		return why
	}
	// Only a field that is named is there to be read.
	for _, path := range reads {
		if path[0] == "status" || path[0] == "inputs" {
			src += fmt.Sprintf("%s: %s: _\n", path[0], literal.String.Quote(path[1]))
		}
	}
	built := cuecontext.New().CompileString(src)
	v := built.LookupPath(cue.ParsePath("if"))
	if !v.Exists() {
		return built.Err().Error()
	}
	if err := v.Validate(); err != nil {
		return err.Error()
	}
	if kind := v.IncompleteKind(); kind != cue.BottomKind && kind&cue.BoolKind == 0 {
		return fmt.Sprintf("it is a %s, and has to be true or false", kind)
	}
	return ""
}

// readPath is what n reads, as a.b["c"], or nil if it is not of that form.
func readPath(n ast.Node) []string {
	switch n := n.(type) {
	case *ast.Ident:
		return []string{n.Name}
	case *ast.SelectorExpr:
		name, _, err := ast.LabelName(n.Sel)
		if on := readPath(n.X); on != nil && err == nil {
			return append(on, name)
		}
	case *ast.IndexExpr:
		lit, ok := n.Index.(*ast.BasicLit)
		if !ok {
			return nil
		}
		name, err := literal.Unquote(lit.Value)
		if on := readPath(n.X); on != nil && err == nil {
			return append(on, name)
		}
	}
	return nil
}
