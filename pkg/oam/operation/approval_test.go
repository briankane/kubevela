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
	"k8s.io/utils/ptr"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestWhatWaitsForApproval(t *testing.T) {
	step := func(name, typ string, impact oamv1alpha1.StepImpact, subs ...oamv1alpha1.WorkflowStepBase) oamv1alpha1.WorkflowStep {
		s := oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: typ}, SubSteps: subs}
		if impact != "" {
			s.Meta = &oamv1alpha1.WorkflowStepMeta{Impact: impact}
		}
		return s
	}
	safe := map[string]bool{"safe": true, "step-group": true}
	mixed := []oamv1alpha1.WorkflowStep{step("look", "safe", "Disruptive"), step("say", "notify", ""), step("wipe", "safe", "Irreversible"),
		step("both", "step-group", "", oamv1alpha1.WorkflowStepBase{Name: "a", Type: "safe"}, oamv1alpha1.WorkflowStepBase{Name: "b", Type: "notify"}),
		step("fine", "step-group", "", oamv1alpha1.WorkflowStepBase{Name: "c", Type: "safe"})}
	risky := []string{"say", "wipe", "both"}
	for name, tc := range map[string]struct {
		hub      int32
		approval *v2alpha1.OperationApproval
		steps    []oamv1alpha1.WorkflowStep
		held     []string
		needed   int32
	}{
		"what is irreversible or not declared idempotent": {hub: 1, steps: mixed, held: risky, needed: 1},
		"nothing where every step is safe":                {hub: 1, steps: mixed[:1]},
		"a template asks for more people":                 {hub: 1, approval: &v2alpha1.OperationApproval{Count: ptr.To(int32(2))}, steps: mixed, held: risky, needed: 2},
		"never for fewer":                                 {hub: 3, approval: &v2alpha1.OperationApproval{Count: ptr.To(int32(2))}, steps: mixed, held: risky, needed: 3},
		"required holds safe steps too":                   {hub: 1, approval: &v2alpha1.OperationApproval{Required: true}, steps: mixed[:1], held: []string{"look"}, needed: 1},
		"a hub that asks for none":                        {hub: 0, steps: mixed},
		"where a template still may":                      {hub: 0, approval: &v2alpha1.OperationApproval{Count: ptr.To(int32(1))}, steps: mixed, held: risky, needed: 1},
		"or requires it":                                  {hub: 0, approval: &v2alpha1.OperationApproval{Required: true}, steps: mixed[:1], held: []string{"look"}, needed: 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Cleanup(func() { Approvals = DefaultApprovals })
			Approvals = tc.hub
			spec := &v2alpha1.OperationTemplateSpec{Approval: tc.approval}
			spec.Workflow.Steps = tc.steps
			held, needed := (&Assessment{Repeatable: safe}).Held(spec, nil)
			require.Equal(t, tc.held, held)
			require.Equal(t, tc.needed, needed)
		})
	}
}

func TestApprovalRulesOnlyEverAskForMore(t *testing.T) {
	rules := []v2alpha1.OperationApprovalRule{{When: "a", Count: ptr.To(int32(2))}, {When: "b", Required: true}, {When: "c", Count: ptr.To(int32(3))}}
	step := func(typ string) oamv1alpha1.WorkflowStep {
		return oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: typ, Type: typ}}
	}
	matched := func(rules ...int32) *v2alpha1.OperationResolvedApproval {
		out := &v2alpha1.OperationResolvedApproval{}
		for _, r := range rules {
			out.Rules = append(out.Rules, v2alpha1.OperationMatchedRule{Rule: r})
		}
		return out
	}
	for name, tc := range map[string]struct {
		count  int32
		rules  *v2alpha1.OperationResolvedApproval
		held   []string
		needed int32
	}{
		"none applies":                        {rules: matched(), held: []string{"risky"}, needed: 1},
		"one asks for more people":            {rules: matched(0), held: []string{"risky"}, needed: 2},
		"one holds safe steps too":            {rules: matched(1), held: []string{"safe", "risky"}, needed: 1},
		"the strictest of several":            {rules: matched(0, 1, 2), held: []string{"safe", "risky"}, needed: 3},
		"never fewer than the template":       {count: 4, rules: matched(0), held: []string{"risky"}, needed: 4},
		"all apply until they are worked out": {held: []string{"safe", "risky"}, needed: 3},
	} {
		t.Run(name, func(t *testing.T) {
			spec := &v2alpha1.OperationTemplateSpec{Approval: &v2alpha1.OperationApproval{Rules: rules}}
			if tc.count > 0 {
				spec.Approval.Count = &tc.count
			}
			spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{step("safe"), step("risky")}
			held, needed := (&Assessment{Repeatable: map[string]bool{"safe": true}}).Held(spec, tc.rules)
			require.Equal(t, tc.held, held)
			require.Equal(t, tc.needed, needed)
		})
	}
}
