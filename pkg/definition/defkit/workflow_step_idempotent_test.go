/*
Copyright 2025 The KubeVela Authors.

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

package defkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/defkit"
)

func TestAStepSaysWhetherItIsSafeToRunAgain(t *testing.T) {
	builder := func() *defkit.WorkflowStepDefinition { return defkit.NewWorkflowStep("promote").Description("d") }
	raw := func(attributes string) *defkit.WorkflowStepDefinition {
		return defkit.NewWorkflowStep("promote").RawCUE(`promote: {
	type: "workflow-step"
	description: "d"
	` + attributes + `
}
template: parameter: {}
`)
	}
	for name, tc := range map[string]struct {
		step *defkit.WorkflowStepDefinition
		want *bool
	}{
		"unset":                      {builder(), nil},
		"safe":                       {builder().Idempotent(true), ptr.To(true)},
		"not safe":                   {builder().Idempotent(false), ptr.To(false)},
		"with a version":             {builder().Version("1.2.0").Idempotent(true), ptr.To(true)},
		"raw, unset":                 {raw(""), nil},
		"raw, safe":                  {raw("").Idempotent(true), ptr.To(true)},
		"raw, not safe":              {raw("").Idempotent(false), ptr.To(false)},
		"raw, beside its attributes": {raw(`attributes: version: "1.2.0"`).Idempotent(true), ptr.To(true)},
		"raw, said in both":          {raw("attributes: idempotent: true").Idempotent(true), ptr.To(true)},
	} {
		t.Run(name, func(t *testing.T) {
			def := &definition.Definition{}
			require.NoError(t, def.FromCUEString(tc.step.ToCue(), nil), tc.step.ToCue())
			bs, err := yaml.Marshal(def.Object)
			require.NoError(t, err)
			fromCUE := &v1beta1.WorkflowStepDefinition{}
			require.NoError(t, yaml.Unmarshal(bs, fromCUE))
			require.Equal(t, tc.want, fromCUE.Spec.Idempotent, "applied from CUE")

			bs, err = tc.step.ToYAML()
			require.NoError(t, err)
			fromYAML := &v1beta1.WorkflowStepDefinition{}
			require.NoError(t, yaml.Unmarshal(bs, fromYAML))
			require.Equal(t, tc.want, fromYAML.Spec.Idempotent, "applied from YAML")
		})
	}

	t.Run("raw that says otherwise is refused", func(t *testing.T) {
		require.PanicsWithValue(t, `defkit: definition "promote": the raw CUE sets idempotent to false but the builder declares true; set it in one place only`,
			func() { raw("attributes: idempotent: false").Idempotent(true).ToCue() })
	})
}
