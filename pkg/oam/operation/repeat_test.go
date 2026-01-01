/*
 Copyright 2026. The KubeVela Authors.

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

func TestOnlyWhatSaysItIsIdempotentIsRepeatable(t *testing.T) {
	taken := &v2alpha1.OperationTemplateSnapshot{StepDefinitions: []v2alpha1.OperationStepDefinition{{Type: "yes", Idempotent: true}, {Type: "silent"}}}
	taken.Spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Type: "step-group"},
		SubSteps: []oamv1alpha1.WorkflowStepBase{{Type: "suspend"}, {Type: "yes"}, {Type: "silent"}}}}
	require.Equal(t, map[string]bool{"step-group": true, "suspend": true, "yes": true, "silent": false}, Repeatable(taken))
	require.Empty(t, Repeatable(nil))
}

func TestAGroupIsAsRepeatableAsWhatItHolds(t *testing.T) {
	step := func(name, typ string, subs ...string) oamv1alpha1.WorkflowStep {
		s := oamv1alpha1.WorkflowStep{WorkflowStepBase: oamv1alpha1.WorkflowStepBase{Name: name, Type: typ}}
		for _, sub := range subs {
			s.SubSteps = append(s.SubSteps, oamv1alpha1.WorkflowStepBase{Name: name + "-" + sub, Type: sub})
		}
		return s
	}
	spec := &v2alpha1.OperationTemplateSpec{}
	spec.Workflow.Steps = []oamv1alpha1.WorkflowStep{step("a", "note"), step("b", "risky"), step("c", "step-group", "note", "note"), step("d", "step-group", "note", "risky")}
	var names []string
	for _, s := range Unrepeatable(spec, map[string]bool{"note": true, "step-group": true}) {
		names = append(names, s.Name)
	}
	require.Equal(t, []string{"b", "d"}, names)
}
