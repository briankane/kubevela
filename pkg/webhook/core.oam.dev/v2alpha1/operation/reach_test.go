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
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestAClusterThatAStepNamesIsAskedAboutBeforeItRuns(t *testing.T) {
	step := func(typ, properties string) wfv1alpha1.WorkflowStep {
		return wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "mark", Type: typ, Properties: &runtime.RawExtension{Raw: []byte(properties)}}}
	}
	conditional := step("apply-object", `{"cluster":"prod-us"}`)
	conditional.If = `context.cluster != "local"`
	group := func(if_ string) wfv1alpha1.WorkflowStep {
		g := wfv1alpha1.WorkflowStep{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "group", Type: "step-group", If: if_}}
		g.SubSteps = []wfv1alpha1.WorkflowStepBase{step("apply-object", `{"cluster":"prod-us"}`).WorkflowStepBase}
		return g
	}
	const refused = "its step mark goes to cluster prod-us, and alice may not operate on it for payments-prod"
	for name, c := range map[string]struct {
		step wfv1alpha1.WorkflowStep
		says string
		may  bool
		in   []string
	}{
		"written out":                            {step: step("apply-object", `{"cluster":"prod-us"}`), says: refused},
		"a read":                                 {step: step("read-object", `{"cluster":"prod-us"}`), says: refused},
		"of a pinned version":                    {step: step("apply-object@v1", `{"cluster":"prod-us"}`), says: refused},
		"from a parameter":                       {step: step("apply-object", `{"cluster":"$(context.operationParams.to)"}`), says: refused},
		"in a group":                             {step: group(""), says: refused},
		"one they may operate on":                {step: step("apply-object", `{"cluster":"prod-us"}`), may: true},
		"the hub":                                {step: step("apply-object", `{"cluster":"local"}`), in: []string{"prod-eu"}},
		"none":                                   {step: step("apply-object", `{}`)},
		"the one it runs for":                    {step: step("apply-object", `{"cluster":"$(context.cluster)"}`)},
		"in a step that may not run":             {step: conditional},
		"in a group that may not run":            {step: group("context.cluster != 'local'")},
		"of somebody's own step, of any meaning": {step: step("kafka-topic", `{"cluster":"prod-us"}`)},
		"that is no name":                        {step: step("apply-object", `{"cluster":["prod-us"]}`)},
	} {
		t.Run(name, func(t *testing.T) {
			s := runtime.NewScheme()
			require.NoError(t, corev1.AddToScheme(s))
			require.NoError(t, v1beta1.AddToScheme(s))
			require.NoError(t, v2alpha1.AddToScheme(s))
			tmpl := &v2alpha1.OperationTemplate{}
			tmpl.Namespace, tmpl.Name = "vela-system", "fail-over"
			tmpl.Spec.Attach.Scope = v2alpha1.OperationAttachScopeNone
			tmpl.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: `parameter: to: *"prod-us" | string`}
			tmpl.Spec.Workflow.Steps = []wfv1alpha1.WorkflowStep{c.step}
			g := &grants{allow: map[string]bool{"invoke operationtemplates/vela-system.fail-over in payments-prod": true, "operate virtualclusters/local in payments-prod": true, "operate virtualclusters/prod-eu in payments-prod": true}}
			if c.may {
				g.allow["operate virtualclusters/prod-us in payments-prod"] = true
			}
			v := &Validator{Client: fake.NewClientBuilder().WithScheme(s).WithObjects(tmpl).Build(), Decider: g}
			spec := map[string]interface{}{"template": "fail-over"}
			if c.in != nil {
				spec["clusters"] = c.in
			}
			resp := v.Handle(context.Background(), request(spec))
			said := ""
			if resp.Result != nil {
				said = resp.Result.Message
			}
			if c.says != "" {
				require.False(t, resp.Allowed)
				require.Contains(t, said, c.says)
				return
			}
			require.NotContains(t, said, "goes to cluster")
			if c.in != nil {
				require.Contains(t, g.asked, "alice: operate virtualclusters/prod-eu in payments-prod")
				require.NotContains(t, g.asked, "alice: operate virtualclusters/local in payments-prod")
			}
			if !c.may {
				require.NotContains(t, g.asked, "alice: operate virtualclusters/prod-us in payments-prod")
			}
		})
	}
}
