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
package stepif

import (
	"maps"
	"strings"
	"testing"

	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"sigs.k8s.io/yaml"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/kubevela/workflow/pkg/tasks/custom"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func steps(t *testing.T, src string) (out []wfv1alpha1.WorkflowStep) {
	t.Helper()
	require.NoError(t, yaml.Unmarshal([]byte(src), &out))
	return out
}

// undo is a rollout's steps, the last with this if.
func undo(cond string) []wfv1alpha1.WorkflowStep {
	step := func(name, cond string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "roll-clusters", If: cond}}
	}
	return []wfv1alpha1.WorkflowStep{step("canary", ""), step("the-rest", ""), step("undo", cond), step("after", "")}
}

// fine are ifs of the undo step that the engine can work out, at least where the steps before it went one way.
var fine = []string{"always", "true", "false", "status.canary.failed", "!status.canary.succeeded", `status["the-rest"].timeout`,
	`status.canary.failed || status["the-rest"].failed`, `status.canary.phase == "failed"`, "status.canary.failed // the first\n",
	`status.canary.message =~ "refused"`, "status.canary.failed & true", "[if status.canary.failed {true}][0]",
	`len([for s in status if s.failed {s}]) > 0`, `context.name == "web"`, "parameter.size > 3", "status.canary.failed && context.stage == 1"}

// wrongs are ifs of the undo step that the engine can never work out, with what Check says of each.
var wrongs = map[string]string{
	"failure()":                          `reference "failure" not found: write status["the-rest"].failed for whether that step failed, or always`,
	"Always":                             `reference "Always" not found`,
	"canary.failed":                      `reference "canary" not found`,
	"status.workload.failed":             "no step called workload runs before it",
	`status["work-load"].failed`:         "no step called work-load runs before it",
	"status.after.failed":                "no step called after runs before it",
	"status.undo.failed":                 "no step called undo runs before it",
	"status.canary.fialed":               "the status of a step has no fialed",
	"status.the-rest.failed":             "no step called the runs before it",
	"status.canary.failed ||":            "is not a CUE expression",
	"status.canary":                      "is a struct, not true or false",
	"status.canary.message":              "is a string, not true or false",
	`"yes"`:                              "is a string, not true or false",
	`1 > "a"`:                            "invalid operands",
	"status.gone.failed || context.late": "no step called gone runs before it",
}

func TestAnIfThatWorksIsLetThrough(t *testing.T) {
	for _, cond := range append([]string{"", "inputs.ready", "$(steps.canary.failed)"}, fine...) {
		t.Run(cond, func(t *testing.T) {
			require.Empty(t, Check(field.NewPath("steps"), undo(cond)))
		})
	}
}

func TestAnIfThatWouldSkipItsStepIsRefused(t *testing.T) {
	refused := maps.Clone(wrongs)
	refused["true\nstatus: _"] = "is not a CUE expression"
	refused["$(status.canary.failed)"] = "undeclared reference to 'status'"
	refused["$(steps.gone.failed)"] = "gone"
	refused["$(steps.canary.failed) && true"] = "must be the whole if"
	refused["$(steps.canary.failed &&)"] = ""
	for cond, says := range refused {
		t.Run(cond, func(t *testing.T) {
			errs := Check(field.NewPath("steps"), undo(cond))
			require.Len(t, errs, 1)
			require.Equal(t, "steps[2].if", errs[0].Field)
			require.Contains(t, errs[0].Error(), says)
		})
	}
}

// The engine is the judge of both lists: it is asked with the steps before undo gone each way they can.
func TestTheEngineAgrees(t *testing.T) {
	with := cuecontext.New().CompileString(`context: {name: "web", stage: 1}, parameter: {size: 4}`)
	works := func(cond string) bool {
		for _, one := range []workflowv1alpha1.WorkflowStepPhase{"succeeded", "failed", "skipped"} {
			for _, other := range []workflowv1alpha1.WorkflowStepPhase{"succeeded", "failed", "skipped"} {
				status := map[string]workflowv1alpha1.StepStatus{"canary": {Name: "canary", Phase: one, Message: "refused"}, "the-rest": {Name: "the-rest", Phase: other}}
				if _, err := custom.ValidateIfValue(nil, undo(cond)[2], status, with); err == nil {
					return true
				}
			}
		}
		return false
	}
	for _, cond := range fine[1:] {
		require.True(t, works(cond), cond)
	}
	for cond := range wrongs {
		require.False(t, works(cond), cond)
	}
}

func TestAnIfNestedTooDeeplyIsNotCompiled(t *testing.T) {
	errs := Check(field.NewPath("steps"), undo(strings.Repeat("(", 100000)+"true"+strings.Repeat(")", 100000)))
	require.Len(t, errs, 1)
	require.Less(t, len(errs[0].Error()), 1000, "it is not repeated")
}

func TestSubStepsMayReadEachOther(t *testing.T) {
	require.Empty(t, Check(field.NewPath("steps"), steps(t, `
- name: roll
  type: step-group
  subSteps:
    - {name: a, type: roll-clusters}
    - {name: b, type: roll-clusters, if: status.a.failed}
- {name: undo, type: undo-rollout, if: status.roll.failed || status.b.failed}`)))
	errs := Check(field.NewPath("steps"), steps(t, `
- name: roll
  type: step-group
  subSteps: [{name: a, type: roll-clusters}, {name: b, type: roll-clusters, if: status.c.failed}]`))
	require.Len(t, errs, 1)
	require.Equal(t, "steps[0].subSteps[1].if", errs[0].Field)
}

func TestAStepMayBeReadByTheNameInItsProperties(t *testing.T) {
	require.Empty(t, Check(field.NewPath("steps"), steps(t, `
- {name: first, type: apply-component, properties: {component: web}}
- {name: then, type: notify, if: status.web.succeeded}`)))
}

// The engine has a status for what each step names in its properties before any has run.
func TestWhatALaterStepAppliesMayBeRead(t *testing.T) {
	require.Empty(t, Check(field.NewPath("steps"), steps(t, `
- {name: tell, type: notify, if: status.web.failed}
- {name: then, type: apply-component, properties: {component: web}}`)))
}

func TestANameKnownOnlyAsItRunsIsLetThrough(t *testing.T) {
	for name, first := range map[string]string{
		"from an expression": `{name: first, type: apply-component, properties: {component: $(context.name)}}`,
		"of a loop's item":   `{name: first, type: notify, forEach: {items: [a, b]}}`,
	} {
		t.Run(name, func(t *testing.T) {
			require.Empty(t, Check(field.NewPath("steps"), steps(t, `[`+first+`, {name: then, type: notify, if: 'status["first-a"].failed'}]`)))
			require.Len(t, Check(field.NewPath("steps"), steps(t, `[`+first+`, {name: then, type: notify, if: status.first.fialed}]`)), 1)
		})
	}
}

func TestThePlaneIsFilledInBeforeItRuns(t *testing.T) {
	at := func(mode wfv1alpha1.WorkflowMode, cond string) field.ErrorList {
		w := &v1beta1.Workflow{Steps: undo(cond)}
		if mode != "" {
			w.Mode = &wfv1alpha1.WorkflowExecuteMode{Steps: mode}
		}
		return CheckFilled(field.NewPath("workflow"), w)
	}
	for _, cond := range append([]string{"", `"$(context.cluster.labels.environment)" == "production"`, "$(parameter.enabled)", "$(parameter.replicas) > 3",
		`status.canary.failed && "$(parameter.tier)" == "gold"`, `status["$(parameter.step)"].failed`, "$(steps.canary.failed)", "status.canary.$(parameter.fact)"}, fine...) {
		require.Empty(t, at("", cond), cond)
	}
	for cond := range wrongs {
		require.Len(t, at("", cond), 1, cond)
	}
	errs := at("", `status.gone.failed || "$(parameter.tier)" == "gold"`)
	require.Len(t, errs, 1)
	require.Equal(t, "workflow.steps[2].if", errs[0].Field)
	require.Contains(t, errs[0].Error(), "no step called gone runs before it")

	require.Len(t, at("StepByStep", "status.after.failed"), 1)
	require.Empty(t, at("DAG", "status.after.failed"), "it may run first")
	for _, cond := range []string{"status.undo.failed", "status.gone.failed"} {
		errs := at("DAG", cond)
		require.Len(t, errs, 1, cond)
		require.Contains(t, errs[0].Error(), "no other step is called ")
	}
	require.Empty(t, CheckFilled(field.NewPath("workflow"), nil))

	w := &v1beta1.Workflow{Steps: steps(t, `[{type: notify}, {type: notify, if: 'status["step-0"].failed'}]`)}
	require.Empty(t, CheckFilled(field.NewPath("workflow"), w), "KubeVela names a step that has no name")
	require.Empty(t, w.Steps[0].Name)
}

func TestTheExampleIsAStepThatCanRunFirst(t *testing.T) {
	step := func(name, cond string, after ...string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: name, Type: "x", If: cond, DependsOn: after}}
	}
	for name, c := range map[string]struct {
		steps []wfv1alpha1.WorkflowStep
		says  string
	}{
		"one it waits for":              {[]wfv1alpha1.WorkflowStep{step("check", ""), step("other", ""), step("approve", "status.x.failed", "check"), step("open", "", "approve")}, "write status.check.failed"},
		"one that does not wait for it": {[]wfv1alpha1.WorkflowStep{step("other", ""), step("approve", "status.x.failed"), step("open", "", "approve"), step("after", "", "open")}, "write status.other.failed"},
		"none, where all wait for it":   {[]wfv1alpha1.WorkflowStep{step("approve", "status.x.failed"), step("open", "", "approve")}, "an if can read the status of steps that ran before it"},
	} {
		t.Run(name, func(t *testing.T) {
			errs := CheckFilled(field.NewPath("workflow"), &v1beta1.Workflow{Mode: &wfv1alpha1.WorkflowExecuteMode{Steps: "DAG"}, Steps: c.steps})
			require.Len(t, errs, 1)
			require.Contains(t, errs[0].Detail, c.says)
		})
	}
}
