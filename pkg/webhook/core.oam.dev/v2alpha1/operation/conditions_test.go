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
	"context"
	"strings"
	"testing"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestAConditionIsCheckedWhenTheTemplateIsApplied(t *testing.T) {
	for cond, refused := range map[string]string{
		"":                       "",
		"always":                 "",
		"true":                   "",
		"status.promote.failed":  "",
		"!status.promote.failed": "",
		`status["take-it"].succeeded && context.cluster == "local"`: "",
		`status.promote.phase == "failed"`:                          "",
		`status.promote.message =~ "disk"`:                          "",
		`status.promote.message != _|_`:                             "",
		"status.inner.skipped":                                      "",
		`status["each-0-inner"].failed`:                             "",
		"context.operationParams.verify":                            "",
		"context.cluster == context.operationParams.primary":        "",
		"context.operationParams.days > 3":                          "",
		`context.output.status.phase == "Ready"`:                    "",
		`inputs.size == "big"`:                                      "",
		"[for s in status if s.failed {s}] != []":                   "",
		"len(context.components) > 1":                               "",
		"$(context.cluster == 'local')":                             "",

		"failure()":                          `reference "failure" not found`,
		"Always":                             `reference "Always" not found`,
		"this is ( not cue":                  "it is not CUE",
		"status.nosuch.failed":               `there is no step "nosuch"`,
		`status["nosuch"].failed`:            `there is no step "nosuch"`,
		"status.promote.sucess":              `a step's status has no "sucess"`,
		"status.promote.message":             "it is a string, and has to be true or false",
		`"yes"`:                              "it is a string, and has to be true or false",
		`context.cluster != 'local'`:         "invalid operands",
		"context.operationParams.dayz > 3":   `the template has no parameter "dayz"`,
		`inputs.weight == "big"`:             `the step has no input from "weight"`,
		`strings.HasPrefix(context.x, "eu")`: `reference "strings" not found`,
		strings.Repeat("(", 100000) + "true" + strings.Repeat(")", 100000): "nest",
	} {
		name := cond
		if len(name) > 60 {
			name = "one nested too deeply"
		}
		for _, inGroup := range []bool{false, true} {
			t.Run(map[bool]string{false: "", true: "in a group: "}[inGroup]+name, func(t *testing.T) {
				last := step("tidy", "copy")
				last.Inputs = oamv1alpha1.StepInputs{{From: "size", ParameterKey: "size"}}
				at := "spec.workflow.steps[3].if"
				if inGroup {
					sub := last.WorkflowStepBase
					sub.If = cond
					last = step("group", "step-group")
					last.SubSteps = []oamv1alpha1.WorkflowStepBase{sub}
					at = "spec.workflow.steps[3].subSteps[0].if"
				} else {
					last.If = cond
				}
				each := step("each", "step-group")
				each.SubSteps = []oamv1alpha1.WorkflowStepBase{{Name: "inner", Type: "copy"}}
				each.ForEach = &oamv1alpha1.ForEach{Items: &apiextensionsv1.JSON{Raw: []byte(`["a"]`)}}
				tmpl := newTemplate("team", step("promote", "copy"), step("take-it", "copy"), each, last)
				tmpl.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: "parameter: {verify?: bool, days: *7 | int, primary?: string}"}
				v := &TemplateValidator{Client: authorClient(t, map[string]bool{"get workflowstepdefinitions/copy in vela-system": true}, stepDefinition("vela-system", "copy", nil))}
				resp := v.Handle(context.Background(), templateRequest(t, tmpl, nil))
				if refused == "" {
					require.True(t, resp.Allowed, "%v", resp.Result)
					return
				}
				require.False(t, resp.Allowed, "it was let through")
				require.Contains(t, resp.Result.Message, refused)
				require.Less(t, len(resp.Result.Message), 1000)
				if len(cond) < 60 {
					require.Contains(t, resp.Result.Message, at)
				}
			})
		}
	}
}
