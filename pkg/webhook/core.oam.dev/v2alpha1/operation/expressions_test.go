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
	"k8s.io/apimachinery/pkg/runtime"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestExpressionsInATemplateAreTypedWhenItIsApplied(t *testing.T) {
	copyDef := stepDefinition("vela-system", "copy", nil)
	copyDef.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: `import "vela/kube"
get: kube.#Get & {$params: {}}
parameter: {bucket: string, days?: int, args?: [...string], any?: {...}}`}}
	may := map[string]bool{"get workflowstepdefinitions/copy in vela-system": true}

	for name, c := range map[string]struct {
		scope      v2alpha1.OperationAttachScope
		parameters string
		properties string
		change     func(s *oamv1alpha1.WorkflowStep)
		refused    string
	}{
		"a parameter of the right type": {parameters: `{to: string}`, properties: `{"bucket":"dr-$(context.operationParams.to)"}`},
		"a number that stays one":       {parameters: `{n: int}`, properties: `{"bucket":"b","days":"$(context.operationParams.n)"}`},
		"one with a default":            {parameters: `{to: *"eu" | string}`, properties: `{"bucket":"$(context.operationParams.to)"}`},
		"one the template lacks": {parameters: `{to: string}`, properties: `{"bucket":"$(context.operationParams.region)"}`,
			refused: "region"},
		"any, with none declared": {properties: `{"bucket":"$(context.operationParams.to)"}`, refused: "to"},
		"the wrong kind": {parameters: `{to: string}`, properties: `{"bucket":"b","days":"$(context.operationParams.to)"}`,
			refused: "expects int"},
		"one that may be absent": {parameters: `{to?: string}`, properties: `{"bucket":"$(context.operationParams.to)"}`,
			refused: "may be absent"},
		"the same with a fallback": {parameters: `{to?: string}`,
			properties: `{"bucket":"$(has(context.operationParams.to) ? context.operationParams.to : 'b')"}`},
		"the same, for an optional one": {parameters: `{n?: int}`, properties: `{"bucket":"b","days":"$(context.operationParams.n)"}`},
		"the Application":               {properties: `{"bucket":"$(context.appName)"}`},
		"an Application, under scope None": {scope: v2alpha1.OperationAttachScopeNone, properties: `{"bucket":"$(context.appName)"}`,
			refused: "context.appName is not there in a step of an Operation with no target"},
		"a component, under scope Application": {properties: `{"bucket":"$(context.componentName)"}`, refused: "componentName"},
		"the live object, under scope Component": {scope: v2alpha1.OperationAttachScopeComponent,
			properties: `{"bucket":"b","any":{"image":"$(context.output.spec.template.spec.containers[0].image)"}}`},
		"another component":     {properties: `{"bucket":"$(component.db.output.metadata.name)"}`, refused: "component"},
		"what does not compile": {properties: `{"bucket":"$(context.appName +)"}`, refused: "properties.bucket"},
		"Kubernetes' own":       {properties: `{"bucket":"b","args":["$(POD_NAME)"]}`, refused: "write $$(POD_NAME)"},
		"the same, escaped":     {properties: `{"bucket":"b","args":["$$(POD_NAME)"]}`},
		"a step's output":       {properties: `{"bucket":"$(steps.none.outputs.x)"}`, refused: `no step "none"`},
		"an if": {parameters: `{to: string}`, properties: `{"bucket":"b"}`,
			change: func(s *oamv1alpha1.WorkflowStep) { s.If = "$(context.operationParams.to == 'eu')" }},
		"an if that is no condition": {parameters: `{to: string}`, properties: `{"bucket":"b"}`,
			change: func(s *oamv1alpha1.WorkflowStep) { s.If = "$(context.operationParams.to)" }, refused: "if expects bool"},
	} {
		t.Run(name, func(t *testing.T) {
			s := step("copy", "copy")
			s.Properties = &runtime.RawExtension{Raw: []byte(c.properties)}
			if c.change != nil {
				c.change(&s)
			}
			tmpl := newTemplate("team", s)
			if c.scope != "" {
				tmpl.Spec.Attach.Scope = c.scope
			}
			if c.parameters != "" {
				tmpl.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: "parameter: " + c.parameters}
			}
			v := &TemplateValidator{Client: authorClient(t, may, copyDef.DeepCopy())}
			resp := v.Handle(context.Background(), templateRequest(t, tmpl, nil))
			if c.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed, "it was let through")
			require.Contains(t, resp.Result.Message, "spec.workflow.steps[0]")
			require.Contains(t, resp.Result.Message, c.refused)
			t.Log(resp.Result.Message)
		})
	}
}

func TestTheStepAnApprovalIsBeforeIsThere(t *testing.T) {
	for before, refused := range map[string]string{
		"": "", "both": "",
		"inner": "spec.approval.before: Invalid value: \"inner\": it is inside step both, which waits as a whole: name that",
		"none":  "spec.approval.before: Not found: \"none\"",
	} {
		t.Run(before, func(t *testing.T) {
			group := step("both", "step-group")
			group.SubSteps = []oamv1alpha1.WorkflowStepBase{{Name: "inner", Type: "copy"}}
			tmpl := newTemplate("team", group)
			tmpl.Spec.Approval = &v2alpha1.OperationApproval{Before: before}
			v := &TemplateValidator{Client: authorClient(t, map[string]bool{"get workflowstepdefinitions/copy in vela-system": true}, stepDefinition("vela-system", "copy", nil))}
			resp := v.Handle(context.Background(), templateRequest(t, tmpl, nil))
			if refused == "" {
				require.True(t, resp.Allowed, "%v", resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, refused)
		})
	}
}

func TestApprovalRulesAreCheckedWhenTheTemplateIsApplied(t *testing.T) {
	for name, c := range map[string]struct{ when, refused string }{
		"a parameter":                {`$(context.operationParams.to == 'eu')`, ""},
		"the cluster":                {`$(context.cluster.startsWith('prod'))`, ""},
		"the Application's labels":   {`$(has(context.appLabels.env) && context.appLabels.env == 'prod')`, ""},
		"a label that may be absent": {`$(context.appLabels["env"] == "prod")`, "context.appLabels.env may be absent"},
		"CUE, as a step's if may be": {`context.cluster == "prod"`, "spec.approval.rules[0].when: Invalid value: \"context.cluster == \\\"prod\\\"\": write it as one $( ) condition"},
		"always":                     {`always`, "write it as one $( ) condition"},
		"no condition":               {`$(context.cluster)`, "rules[0].when"},
		"what does not compile":      {`$(context.cluster ==)`, "rules[0].when"},
		"a parameter it lacks":       {`$(context.operationParams.region == 'eu')`, "region"},
		"a component's field":        {`$(context.componentName == 'db')`, "componentName"},
		"a source":                   {`$(source.regions.main == 'eu')`, "it reads source, and an approval rule reads context only"},
		"a step":                     {`$(steps.note.outputs.x == 'eu')`, "it reads steps, and an approval rule reads context only"},
	} {
		t.Run(name, func(t *testing.T) {
			tmpl := newTemplate("team", step("copy", "copy"))
			tmpl.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: "parameter: {to: string}"}
			tmpl.Spec.Approval = &v2alpha1.OperationApproval{Rules: []v2alpha1.OperationApprovalRule{{When: c.when}}}
			v := &TemplateValidator{Client: authorClient(t, map[string]bool{"get workflowstepdefinitions/copy in vela-system": true}, stepDefinition("vela-system", "copy", nil))}
			resp := v.Handle(context.Background(), templateRequest(t, tmpl, nil))
			if c.refused == "" {
				require.True(t, resp.Allowed, "%v", resp.Result)
				return
			}
			require.False(t, resp.Allowed)
			require.Contains(t, resp.Result.Message, c.refused)
			require.NotContains(t, resp.Result.Message, "workflow.steps")
		})
	}
}
