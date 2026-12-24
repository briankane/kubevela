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

package rolloutsteps

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/yaml"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
)

func steps(t *testing.T, s string) []wfv1alpha1.WorkflowStep {
	t.Helper()
	var out []wfv1alpha1.WorkflowStep
	require.NoError(t, yaml.UnmarshalStrict([]byte(s), &out))
	return out
}

func TestSteps(t *testing.T) {
	for name, tc := range map[string]struct {
		steps    string
		parent   bool
		problem  string
		children []string
	}{
		"rolls":        {steps: `[{name: a, type: roll-clusters}, {name: b, type: undo-rollout}]`},
		"starts too":   {steps: `[{name: a, type: roll-clusters}, {name: g, type: step-group, subSteps: [{name: b, type: start-cluster-rollout@v2}]}]`, problem: "step b starts another rollout"},
		"starts":       {steps: `[{name: a, type: start-cluster-rollout, properties: {blueprint: x}}, {name: ok, type: suspend}, {name: g, type: step-group, subSteps: [{name: b, type: start-cluster-rollout, properties: {blueprint: z, revision: z-v1.0.0}}]}]`, parent: true, children: []string{"a", "b"}},
		"moves":        {steps: `[{name: a, type: start-cluster-rollout, properties: {blueprint: x}}, {name: b, type: roll-clusters}]`, parent: true, problem: "step b moves clusters"},
		"nothing":      {steps: `[{name: ok, type: suspend}]`, parent: true, problem: "none of its steps starts another rollout"},
		"no blueprint": {steps: `[{name: a, type: start-cluster-rollout}]`, parent: true, problem: "step a has no blueprint"},
		"expression":   {steps: `[{name: a, type: start-cluster-rollout, properties: {blueprint: x, revision: $(steps.b.x)}}]`, parent: true, problem: "step a: revision has to be written out"},
		"input":        {steps: `[{name: a, type: start-cluster-rollout, inputs: [{from: b, parameterKey: strategy}], properties: {blueprint: x}}]`, parent: true, problem: "step a: strategy has to be written out"},
	} {
		t.Run(name, func(t *testing.T) {
			s := steps(t, tc.steps)
			if tc.problem != "" {
				require.Contains(t, Problem(s, tc.parent), tc.problem)
				return
			}
			require.Empty(t, Problem(s, tc.parent))
			if tc.parent {
				starts, _ := Starts(s)
				var got []string
				for _, c := range starts {
					got = append(got, c.Step)
				}
				require.Equal(t, tc.children, got)
			}
		})
	}
}

func TestOverlap(t *testing.T) {
	eu, us := map[string]string{"region": "eu"}, map[string]string{"region": "us", "tier": "x"}
	require.False(t, Overlap(Start{Blueprint: "a"}, Start{Blueprint: "b"}))
	require.True(t, Overlap(Start{Blueprint: "a"}, Start{Blueprint: "a", MatchLabels: eu}))
	require.False(t, Overlap(Start{Blueprint: "a", MatchLabels: us}, Start{Blueprint: "a", MatchLabels: eu}))
	require.True(t, Overlap(Start{Blueprint: "a", MatchLabels: map[string]string{"region": "$(x)"}}, Start{Blueprint: "a", MatchLabels: eu}))
}

func TestChildName(t *testing.T) {
	for _, step := range []string{"Data_Layer", "a", strings.Repeat("x", 300), "--"} {
		name := ChildName("all.of-it"+strings.Repeat("y", 240), "uid", step)
		require.Empty(t, validation.IsDNS1123Subdomain(name), name)
		require.Less(t, len(name), 200)
	}
	require.NotEqual(t, ChildName("p", "1", "a"), ChildName("p", "2", "a"))
	require.Regexp(t, "^p-data-layer-[0-9a-f]{8}$", ChildName("p", "1", "Data_Layer"))
}
