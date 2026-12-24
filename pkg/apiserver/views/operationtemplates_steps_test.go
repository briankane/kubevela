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

package views

import (
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
)

func TestATemplateSaysWhatRunsAtTheSameTime(t *testing.T) {
	step := func(mode oamv1alpha1.WorkflowMode, loop *oamv1alpha1.ForEach) oamv1alpha1.WorkflowStep {
		return oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "s", Type: "step-group"}, Mode: mode, ForEach: loop,
			SubSteps: []oamv1alpha1.WorkflowStepBase{{Name: "one", Type: "job"}}}
	}
	for name, tc := range map[string]struct {
		mode                   *oamv1alpha1.WorkflowExecuteMode
		step                   oamv1alpha1.WorkflowStep
		steps, group, inPasses bool
	}{
		"a group does unless told not to": {step: step("", nil), group: true},
		"the workflow":                    {mode: &oamv1alpha1.WorkflowExecuteMode{Steps: "DAG"}, step: step("", nil), steps: true, group: true},
		"no group does":                   {mode: &oamv1alpha1.WorkflowExecuteMode{SubSteps: "StepByStep"}, step: step("", nil)},
		"but for one that says so":        {mode: &oamv1alpha1.WorkflowExecuteMode{SubSteps: "StepByStep"}, step: step("DAG", nil), group: true},
		"a group in order":                {step: step("StepByStep", nil)},
		"a loop goes in order":            {step: step("", &oamv1alpha1.ForEach{}), group: true},
		"a loop that does not":            {step: step("StepByStep", &oamv1alpha1.ForEach{Mode: "DAG"}), inPasses: true},
	} {
		t.Run(name, func(t *testing.T) {
			out := &api.OperationTemplateSpec{}
			describeSteps(out, tc.mode, []oamv1alpha1.WorkflowStep{tc.step})
			require.Equal(t, []bool{tc.steps, tc.group, tc.inPasses}, []bool{out.Parallel, out.Steps[0].Parallel, out.Steps[0].ParallelPasses})
		})
	}
}

func TestAStepSaysAllItWaitsFor(t *testing.T) {
	raw := func(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }
	steps := []oamv1alpha1.WorkflowStep{
		{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "find", Type: "read", Outputs: oamv1alpha1.StepOutputs{{Name: "endpoint", ValueFrom: "x"}}}},
		{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "both", Type: "step-group"}, SubSteps: []oamv1alpha1.WorkflowStepBase{
			{Name: "one", Type: "job", Outputs: oamv1alpha1.StepOutputs{{Name: "sum", ValueFrom: "x"}}, Inputs: oamv1alpha1.StepInputs{{From: "endpoint.host", ParameterKey: "to"}}},
			{Name: "two", Type: "job", Inputs: oamv1alpha1.StepInputs{{From: "sum", ParameterKey: "is"}, {From: "context.name", ParameterKey: "n"}}}}},
		{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: "last", Type: "job", DependsOn: []string{"both"}, Properties: raw(`{"to":"$(steps.find.endpoint + context.name)"}`),
			Inputs: oamv1alpha1.StepInputs{{From: "sum", ParameterKey: "is"}}}},
	}
	waits := func(mode *oamv1alpha1.WorkflowExecuteMode) map[string][]string {
		out := &api.OperationTemplateSpec{}
		describeSteps(out, mode, steps)
		found := map[string][]string{}
		for _, s := range out.Steps {
			for _, s := range append(s.Steps, s) {
				if len(s.DependsOn) > 0 {
					found[s.Name] = s.DependsOn
				}
			}
		}
		return found
	}
	require.Equal(t, map[string][]string{"both": {"find"}, "two": {"one"}, "last": {"both", "find"}}, waits(&oamv1alpha1.WorkflowExecuteMode{Steps: "DAG"}))
	require.Equal(t, map[string][]string{"two": {"one"}, "last": {"both"}}, waits(nil), "in order, what comes before is over anyway")
	require.Equal(t, []string{"both"}, steps[2].DependsOn, "the template is left as it is")
}
