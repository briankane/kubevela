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
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfexpressions "github.com/kubevela/workflow/pkg/expressions"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cue/nesting"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
)

const (
	always     = "always"
	statusRoot = "status"
	// filled starts what is filled in before an if is read as CUE.
	filled = "$("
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
	return append(expressions(at, steps), each(at, steps, others{})...)
}

// CheckFilled is Check for an Application's workflow that KubeVela fills in the $( ) of before it runs, as that of a
// ClusterPlane. All that is looked at in an if with one is which steps it reads.
func CheckFilled(at *field.Path, w *v1beta1.Workflow) field.ErrorList {
	if w == nil {
		return nil
	}
	app := &v1beta1.Application{Spec: v1beta1.ApplicationSpec{Workflow: w.DeepCopy()}}
	oamutil.NameWorkflowSteps(app)
	return each(at.Child("steps"), app.Spec.Workflow.Steps, others{fills: true, dag: w.Mode != nil && w.Mode.Steps == workflowv1alpha1.WorkflowModeDAG})
}

// each checks the ifs of steps that are CUE, where ran is how they run.
func each(at *field.Path, steps []wfv1alpha1.WorkflowStep, ran others) (errs field.ErrorList) {
	// The engine has a status for what each step names in its properties before any has run.
	for _, step := range steps {
		ran.apply(step.WorkflowStepBase)
	}
	for i, step := range steps {
		before := ran
		if ran.dag {
			for j, other := range steps {
				if j != i {
					before = before.and(other)
				}
			}
			before.last = example(steps, i)
		}
		errs = append(errs, check(at.Index(i).Child("if"), step.If, before)...)
		// Sub-steps run together, so each may wait for another.
		inside := before.and(step)
		for j, sub := range step.SubSteps {
			errs = append(errs, check(at.Index(i).Child("subSteps").Index(j).Child("if"), sub.If, inside)...)
		}
		if !ran.dag {
			ran = inside
			ran.last = step.Name
		}
	}
	return errs
}

// example is a step that can run before the one at i of steps that run as a DAG: one it waits for, or else one that does not
// wait for it.
func example(steps []wfv1alpha1.WorkflowStep, i int) string {
	if on := steps[i].DependsOn; len(on) > 0 {
		return on[len(on)-1]
	}
	waits := map[string]bool{steps[i].Name: true}
	for found := true; found; {
		found = false
		for _, step := range steps {
			if !waits[step.Name] && slices.ContainsFunc(step.DependsOn, func(on string) bool { return waits[on] }) {
				waits[step.Name], found = true, true
			}
		}
	}
	last := ""
	for _, step := range steps {
		if !waits[step.Name] {
			last = step.Name
		}
	}
	return last
}

// others are the steps whose status an if can read.
type others struct {
	names []string
	// more is whether there may be some whose names are known only as the workflow runs.
	more bool
	// last is one that runs before the if, to give as an example.
	last string
	// dag is whether any step may run before another.
	dag bool
	// fills is whether what is in $( ) is filled in before the workflow runs. Otherwise an if with one is not CUE.
	fills bool
}

// and is o with step, and the steps in it.
func (o others) and(step wfv1alpha1.WorkflowStep) others {
	o.names = append(slices.Clone(o.names), step.Name)
	// The items of a loop are steps too.
	o.more = o.more || step.ForEach != nil
	for _, sub := range step.SubSteps {
		o.names = append(o.names, sub.Name)
		o.apply(sub)
	}
	return o
}

// apply adds what step names in its properties.
func (o *others) apply(step wfv1alpha1.WorkflowStepBase) {
	of := struct {
		Name      string `json:"name"`
		Component string `json:"component"`
	}{}
	if step.Properties == nil || json.Unmarshal(step.Properties.Raw, &of) != nil {
		return
	}
	for _, name := range []string{of.Name, of.Component} {
		if name != "" {
			o.names = append(o.names, name)
			o.more = o.more || strings.Contains(name, filled)
		}
	}
}

// missing says that name is none of them.
func (o others) missing(name string) string {
	if o.dag {
		return "no other step is called " + name
	}
	return "no step called " + name + " runs before it"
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

func check(at *field.Path, src string, ran others) field.ErrorList {
	if src == "" || src == always || !ran.fills && (wfexpressions.IsCondition(src) || wfexpressions.MisplacedCondition(src)) {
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

// wrong is why src can never be worked out from the status of the steps in ran, if it can't.
func wrong(src string, ran others) string {
	expr, err := parser.ParseExpr("if", src)
	if ran.fills && strings.Contains(src, filled) {
		if err != nil {
			return ""
		}
		return statuses(expr, ran)
	}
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
func known(ran others) string {
	var of strings.Builder
	for fact, kind := range facts {
		fmt.Fprintf(&of, "%s: %s, ", fact, kind)
	}
	var out strings.Builder
	for _, name := range ran.names {
		fmt.Fprintf(&out, "%s: {%s}, ", literal.String.Quote(name), of.String())
	}
	return out.String()
}

// statuses is what is wrong with the first read of a step's status in expr.
func statuses(expr ast.Expr, ran others) string {
	why := ""
	ast.Walk(expr, func(n ast.Node) bool {
		path := chain(n)
		if why != "" || len(path) < 2 || path[0] != statusRoot {
			return why == ""
		}
		// What has a $ in it is filled in later.
		unsure := func(name string) bool { return ran.fills && strings.Contains(name, "$") }
		if !slices.Contains(ran.names, path[1]) {
			if !ran.more && !unsure(path[1]) {
				why = ran.missing(path[1]) + hint(ran)
			}
		} else if len(path) > 2 && !unsure(path[2]) {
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

func hint(ran others) string {
	if ran.last == "" {
		return ": an if can read the status of steps that ran before it"
	}
	last := "." + ran.last
	if !ast.IsValidIdent(ran.last) {
		last = fmt.Sprintf("[%q]", ran.last)
	}
	return fmt.Sprintf(": write %s%s.failed for whether that step failed, or always", statusRoot, last)
}

func reason(err error) string {
	return strings.TrimPrefix(errors.Errors(err)[0].Error(), "if: ")
}
