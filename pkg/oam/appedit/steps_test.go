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

package appedit

import (
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func workflow(t *testing.T, steps string) *v1beta1.ApplicationSpec {
	t.Helper()
	spec := &v1beta1.ApplicationSpec{}
	require.NoError(t, yaml.Unmarshal([]byte(steps), spec))
	return spec
}

const delivery = `
workflow:
  steps:
  - {name: test, type: request, outputs: [{name: result, valueFrom: response.body}]}
  - name: staging
    type: step-group
    subSteps:
    - {name: eu, type: deploy}
    - {name: us, type: deploy, dependsOn: [eu]}
  - {name: prod, type: deploy, dependsOn: [staging]}
  - {name: tell, type: notification, if: 'status["prod-2"].failed || status.us.failed', inputs: [{from: result, parameterKey: text}]}
`

func aStep(name string, on ...string) oamv1alpha1.WorkflowStepBase {
	return oamv1alpha1.WorkflowStepBase{Name: name, Type: "suspend", DependsOn: on}
}

func TestStepsAreAdded(t *testing.T) {
	for name, tc := range map[string]struct {
		group string
		step  oamv1alpha1.WorkflowStepBase
		at    Place
		want  []string
		err   string
	}{
		"at the end":                  {step: aStep("new"), want: []string{"test", "staging", "eu", "us", "prod", "tell", "new"}},
		"first":                       {step: aStep("new"), at: Place{First: true}, want: []string{"new", "test", "staging", "eu", "us", "prod", "tell"}},
		"ahead of one":                {step: aStep("new"), at: Place{Before: "prod"}, want: []string{"test", "staging", "eu", "us", "new", "prod", "tell"}},
		"in a group":                  {group: "staging", step: aStep("new"), at: Place{After: "eu"}, want: []string{"test", "staging", "eu", "new", "us", "prod", "tell"}},
		"in a new group":              {group: "last", step: aStep("new"), want: []string{"test", "staging", "eu", "us", "prod", "tell", "last", "new"}},
		"a name that a group has":     {step: aStep("us"), err: "there is a step us already"},
		"a name like its group's":     {group: "x", step: aStep("x"), err: "there is a step x already"},
		"in what is no group":         {group: "prod", step: aStep("new"), err: "step prod is not a group of steps"},
		"in one of a group":           {group: "eu", step: aStep("new"), err: "step eu is in a group itself"},
		"next to one in a group":      {step: aStep("new"), at: Place{After: "eu"}, err: "there is no step eu to go next to"},
		"waiting for one in a group":  {step: aStep("new", "eu"), err: "is not a step beside it"},
		"waiting for a later one":     {step: aStep("new", "prod"), at: Place{First: true}, err: "prod, which would come after it"},
		"in a group, for a later one": {group: "staging", step: aStep("new", "us"), at: Place{First: true}, want: []string{"test", "staging", "new", "eu", "us", "prod", "tell"}},
	} {
		t.Run(name, func(t *testing.T) {
			spec := workflow(t, delivery)
			err := AddStep(spec, tc.group, tc.step, tc.at)
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, StepNames(spec))
		})
	}
}

func TestStepsAreMoved(t *testing.T) {
	spec := workflow(t, delivery)
	require.ErrorContains(t, MoveStep(spec.DeepCopy(), "prod", Place{First: true}), "step prod depends on staging, which would come after it")
	require.ErrorContains(t, MoveStep(spec.DeepCopy(), "staging", Place{After: "prod"}), "step prod depends on staging, which would come after it")
	require.ErrorContains(t, MoveStep(spec.DeepCopy(), "eu", Place{After: "prod"}), "there is no step prod to go next to: it has us")
	require.ErrorContains(t, MoveStep(spec.DeepCopy(), "eu", Place{After: "eu"}), "itself")
	require.NoError(t, MoveStep(spec, "tell", Place{First: true}))
	require.NoError(t, MoveStep(spec, "us", Place{Before: "eu"}), "the steps of a group run at the same time")
	require.Equal(t, []string{"tell", "test", "staging", "us", "eu", "prod"}, StepNames(spec))
	require.Equal(t, []string{"eu"}, spec.Workflow.Steps[2].SubSteps[0].DependsOn)
}

func TestStepsWait(t *testing.T) {
	spec := workflow(t, delivery)
	require.NoError(t, StepDependsOn(spec, "prod", nil))
	require.Nil(t, spec.Workflow.Steps[2].DependsOn)
	require.ErrorContains(t, StepDependsOn(spec.DeepCopy(), "eu", []string{"us"}), "which waits for it")
	require.ErrorContains(t, StepDependsOn(spec.DeepCopy(), "tell", []string{"prod", "prod"}), "twice")
	require.ErrorContains(t, StepDependsOn(spec.DeepCopy(), "test", []string{"prod"}), "which would come after it")
	spec.Workflow.Mode = &oamv1alpha1.WorkflowExecuteMode{Steps: "DAG", SubSteps: "StepByStep"}
	require.NoError(t, StepDependsOn(spec, "test", []string{"prod"}))
	require.False(t, InOrder(spec, ""))
	require.True(t, InOrder(spec, "staging"))
}

func TestStepsAreRemoved(t *testing.T) {
	for name, by := range map[string]string{
		"test":    "step test is used by step tell",
		"us":      "step us is used by step tell",
		"eu":      "step eu is used by step us",
		"staging": "step staging is used by step prod, step tell",
	} {
		require.ErrorContains(t, RemoveStep(workflow(t, delivery), name), by)
	}
	spec := workflow(t, delivery)
	require.NoError(t, RemoveStep(spec, "prod"), "prod-2 is another step")
	require.NoError(t, RemoveStep(spec, "tell"))
	require.NoError(t, RemoveStep(spec, "us"))
	require.ErrorContains(t, RemoveStep(spec, "eu"), "the only step of the group staging")
	require.NoError(t, RemoveStep(spec, "staging"))
	require.NoError(t, RemoveStep(spec, "test"))
	require.Nil(t, spec.Workflow)
}

func TestWhatKubeVelaDoesByItselfIsWritten(t *testing.T) {
	write := func(spec *v1beta1.ApplicationSpec) *v1beta1.ApplicationSpec {
		require.NoError(t, WriteSteps(&v1beta1.Application{Spec: *spec.DeepCopy()}, spec))
		return spec
	}
	plain := write(workflow(t, `components: [{name: a, type: worker}, {name: b, type: worker}]`))
	require.Equal(t, []string{"deploy"}, StepNames(plain))
	require.JSONEq(t, `{"policies":[]}`, string(plain.Workflow.Steps[0].Properties.Raw))
	require.True(t, Deploys(plain))

	places := `policies: [{name: eu, type: topology}, {name: us, type: topology}, {name: small, type: override}]`
	several := write(workflow(t, places))
	require.Equal(t, []string{"deploy", "deploy-eu", "deploy-us"}, StepNames(several))
	require.False(t, InOrder(several, "deploy"), "they ran at the same time, and still do")
	require.JSONEq(t, `{"policies":["small","us"]}`, string(several.Workflow.Steps[0].SubSteps[1].Properties.Raw))

	// With a mode of its own it says how they run.
	require.Equal(t, []string{"deploy-eu", "deploy-us"}, StepNames(write(workflow(t, places+"\nworkflow: {mode: {steps: DAG}}"))))
	require.Equal(t, StepNames(workflow(t, delivery)), StepNames(write(workflow(t, delivery))))
}
