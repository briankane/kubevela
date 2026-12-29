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
// Package poolops runs the Operations that a ClusterPool has at a point in the life of a member, and says when that may
// Package stepif checks the if of workflow steps before they run. The engine skips a step whose if it cannot work out.
package stepif

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
	"k8s.io/apimachinery/pkg/util/validation/field"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	wfexpressions "github.com/kubevela/workflow/pkg/expressions"

	"github.com/oam-dev/kubevela/pkg/cue/nesting"
)

const (
	always     = "always"
	statusRoot = "status"
)

// facts are what the engine has in the status of each step, with their types.
var facts = map[string]string{
	"id": "string", "name": "string", "type": "string", "phase": "string", "message": "string", "reason": "string",
	"firstExecuteTime": "string", "lastExecuteTime": "string",
	"failed": "bool", "succeeded": "bool", "skipped": "bool", "timeout": "bool", "failedAfterRetries": "bool", "terminate": "bool",
}

// Check refuses each if of steps, which run one after another, that would have its step skipped whatever happens before it: one
// that is not an expression, reads what is not there or the status of a step that has not run by then, or is not true or
// false. What an if reads of context, inputs and parameter is known only as it runs.
func Check(at *field.Path, steps []wfv1alpha1.WorkflowStep) field.ErrorList {
	errs := expressions(at, steps)
	var ran []string
	for i, step := range steps {
		errs = append(errs, check(at.Index(i).Child("if"), step.If, ran)...)
		// Sub-steps run together, so each may wait for another.
		names := called(step.WorkflowStepBase)
		for _, sub := range step.SubSteps {
			names = append(names, called(sub)...)
		}
		for j, sub := range step.SubSteps {
			errs = append(errs, check(at.Index(i).Child("subSteps").Index(j).Child("if"), sub.If, slices.Concat(ran, names))...)
		}
		ran = append(ran, names...)
	}
	return errs
}

// expressions refuses what is wrong with each if that is a $( ).
func expressions(at *field.Path, steps []wfv1alpha1.WorkflowStep) field.ErrorList {
	errs := wfexpressions.MisplacedConditions(at, steps)
	for _, err := range wfexpressions.Validate(at, steps, nil) {
		if strings.HasSuffix(err.Field, ".if") {
			errs = append(errs, err)
		}
	}
	return errs
}

// called are the names that the status of step goes by.
func called(step wfv1alpha1.WorkflowStepBase) []string {
	out := []string{step.Name}
	if step.Properties == nil {
		return out
	}
	of := struct {
		Name      string `json:"name"`
		Component string `json:"component"`
	}{}
	if json.Unmarshal(step.Properties.Raw, &of) == nil {
		for _, name := range []string{of.Name, of.Component} {
			if name != "" {
				out = append(out, name)
			}
		}
	}
	return out
}

func check(at *field.Path, src string, ran []string) field.ErrorList {
	if src == "" || src == always || wfexpressions.IsCondition(src) || wfexpressions.MisplacedCondition(src) {
		return nil
	}
	if err := nesting.Check(src, nesting.MaxDepth); err != nil {
		// It may be large, so it is not repeated.
		return field.ErrorList{field.Forbidden(at, err.Error())}
	}
	if why := wrong(src, ran); why != "" {
		return field.ErrorList{field.Invalid(at, src, why)}
	}
	return nil
}

// wrong is why src can never be worked out after the steps in ran, if it can't.
func wrong(src string, ran []string) string {
	expr, err := parser.ParseExpr("if", src)
	if err != nil {
		return "is not a CUE expression: " + reason(err)
	}
	if why := statuses(expr, ran); why != "" {
		return why
	}
	root := cuecontext.New().CompileString(fmt.Sprintf("if: %s\n%s: {%s}\ncontext: _\ninputs: _\nparameter: _\n", src, statusRoot, known(ran)))
	if err := root.Err(); err != nil {
		return reason(err) + hint(ran)
	}
	// Validate passes what depends on values that are known only as the step runs.
	v := root.LookupPath(cue.ParsePath("if"))
	if err := v.Validate(); err != nil {
		return reason(err)
	}
	if v.Err() == nil && v.IncompleteKind()&cue.BoolKind == 0 {
		return fmt.Sprintf("is a %s, not true or false", v.IncompleteKind())
	}
	return ""
}

// known is the status of the steps in ran, as CUE.
func known(ran []string) string {
	var of strings.Builder
	for fact, kind := range facts {
		fmt.Fprintf(&of, "%s: %s, ", fact, kind)
	}
	var out strings.Builder
	for _, name := range ran {
		fmt.Fprintf(&out, "%s: {%s}, ", literal.String.Quote(name), of.String())
	}
	return out.String()
}

// statuses is what is wrong with the first read of a step's status in expr.
func statuses(expr ast.Expr, ran []string) string {
	why := ""
	ast.Walk(expr, func(n ast.Node) bool {
		path := chain(n)
		if why != "" || len(path) < 2 || path[0] != statusRoot {
			return why == ""
		}
		if !slices.Contains(ran, path[1]) {
			why = fmt.Sprintf("no step called %s runs before it%s", path[1], hint(ran))
		} else if len(path) > 2 {
			if _, ok := facts[path[2]]; !ok {
				why = fmt.Sprintf("the status of a step has no %s%s", path[2], hint(ran))
			}
		}
		return false
	}, nil)
	return why
}

// chain is the names that n selects one after another, as status.all.failed or status["all"].failed does. It is nil
// where n is no such thing.
func chain(n ast.Node) []string {
	switch n := n.(type) {
	case *ast.Ident:
		return []string{n.Name}
	case *ast.SelectorExpr:
		name, _, err := ast.LabelName(n.Sel)
		if from := chain(n.X); from != nil && err == nil {
			return append(from, name)
		}
	case *ast.IndexExpr:
		lit, ok := n.Index.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return nil
		}
		name, _, err := ast.LabelName(lit)
		if from := chain(n.X); from != nil && err == nil {
			return append(from, name)
		}
	}
	return nil
}

func hint(ran []string) string {
	if len(ran) == 0 {
		return ": nothing runs before it"
	}
	last := "." + ran[len(ran)-1]
	if !ast.IsValidIdent(last[1:]) {
		last = fmt.Sprintf("[%q]", last[1:])
	}
	return fmt.Sprintf(": write %s%s.failed for whether that step failed, or always", statusRoot, last)
}

func reason(err error) string {
	return strings.TrimPrefix(errors.Errors(err)[0].Error(), "if: ")
}
