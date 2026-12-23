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
	"testing"

	"github.com/stretchr/testify/require"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestWhatWaitsForApproval(t *testing.T) {
	step := func(name string, impact oamv1alpha1.StepImpact, subs ...oamv1alpha1.WorkflowStepBase) oamv1alpha1.WorkflowStep {
		return oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: "notify", Meta: &oamv1alpha1.WorkflowStepMeta{Impact: impact}}, SubSteps: subs}
	}
	people := func(n int32) *int32 { return &n }
	rules := []v2alpha1.OperationApprovalRule{{When: "a", Count: people(2)}, {When: "b"}, {When: "c", Count: people(3)}}
	matched := func(rules ...int32) *v2alpha1.OperationResolvedApproval {
		out := &v2alpha1.OperationResolvedApproval{}
		for _, r := range rules {
			out.Rules = append(out.Rules, v2alpha1.OperationMatchedRule{Rule: r})
		}
		return out
	}
	all := []string{"look", "wipe", "both"}
	for name, tc := range map[string]struct {
		approval *v2alpha1.OperationApproval
		rules    *v2alpha1.OperationResolvedApproval
		held     []string
		needed   int32
	}{
		"nothing, whatever the steps do, unless the template asks": {},
		"every step, by one person":                                {approval: &v2alpha1.OperationApproval{}, held: all, needed: 1},
		"by more":                                                  {approval: &v2alpha1.OperationApproval{Count: people(2)}, held: all, needed: 2},
		"only the step it names":                                   {approval: &v2alpha1.OperationApproval{Before: "wipe"}, held: []string{"wipe"}, needed: 1},
		"nothing where no rule applies":                            {approval: &v2alpha1.OperationApproval{Rules: rules}, rules: matched()},
		"but as many as it asks for anyway":                        {approval: &v2alpha1.OperationApproval{Count: people(1), Rules: rules}, rules: matched(), held: all, needed: 1},
		"one person, where a rule says no more":                    {approval: &v2alpha1.OperationApproval{Rules: rules}, rules: matched(1), held: all, needed: 1},
		"the strictest of several rules":                           {approval: &v2alpha1.OperationApproval{Before: "wipe", Rules: rules}, rules: matched(0, 1, 2), held: []string{"wipe"}, needed: 3},
		"never fewer than the template asks for":                   {approval: &v2alpha1.OperationApproval{Count: people(4), Rules: rules}, rules: matched(0), held: all, needed: 4},
		"every rule, until they are worked out":                    {approval: &v2alpha1.OperationApproval{Rules: rules}, held: all, needed: 3},
	} {
		t.Run(name, func(t *testing.T) {
			spec := &v2alpha1.OperationTemplateSpec{Approval: tc.approval}
			spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{step("look", "Safe"), step("wipe", "Irreversible"), step("both", "", oamv1alpha1.WorkflowStepBase{Name: "a", Type: "notify"})}
			held, needed := (&Assessment{}).Held(spec, tc.rules)
			require.Equal(t, tc.held, held)
			require.Equal(t, tc.needed, needed)
		})
	}
}
