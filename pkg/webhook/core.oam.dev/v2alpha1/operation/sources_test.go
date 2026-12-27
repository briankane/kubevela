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
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func sourceDefinition(name, cue string) *v1beta1.SourceDefinition {
	def := &v1beta1.SourceDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}}
	def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: cue}}
	return def
}

func reading(name, typ, properties string) v2alpha1.OperationSource {
	s := v2alpha1.OperationSource{Name: name, Type: typ}
	if properties != "" {
		s.Properties = &runtime.RawExtension{Raw: []byte(properties)}
	}
	return s
}

func TestTheSourcesOfATemplateAreCheckedWhenItIsApplied(t *testing.T) {
	const region = `
parameter: {tier: string}
schema: {name: string, zones: int}
output: {name: parameter.tier, zones: 3}
`
	perApp := `
schema: {name: string}
output: {name: context.appName}
`
	only := func(surface string) string {
		return fmt.Sprintf("consumableFrom: [%q]\nschema: {name: string}\noutput: {name: \"a\"}\n", surface)
	}
	copyDef := stepDefinition("vela-system", "copy", nil)
	copyDef.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: `parameter: {bucket: string, days?: int}`}}
	may := map[string]bool{"get workflowstepdefinitions/copy in vela-system": true}
	for _, name := range []string{"region", "per-app", "steps-only", "components-only"} {
		may["get sourcedefinitions/"+name+" in vela-system"] = true
	}

	var tooMany []v2alpha1.OperationSource
	for i := 0; i < 1000; i++ {
		tooMany = append(tooMany, reading(fmt.Sprintf("s%d", i), "steps-only", ""))
	}

	for name, c := range map[string]struct {
		scope      v2alpha1.OperationAttachScope
		parameters string
		sources    []v2alpha1.OperationSource
		properties string
		at         string
		refused    string
	}{
		"a read of the right type": {sources: []v2alpha1.OperationSource{reading("dr", "region", `{"tier":"gold"}`)},
			properties: `{"bucket":"b-$(source.dr.name)","days":"$(source.dr.zones)"}`},
		"the wrong type": {sources: []v2alpha1.OperationSource{reading("dr", "region", `{"tier":"gold"}`)},
			properties: `{"bucket":"b","days":"$(source.dr.name)"}`, at: "spec.workflow.steps[0].properties.days", refused: "expects int"},
		"a field it does not have": {sources: []v2alpha1.OperationSource{reading("dr", "region", `{"tier":"gold"}`)},
			properties: `{"bucket":"$(source.dr.city)"}`, at: "spec.workflow.steps[0].properties.bucket", refused: "city"},
		"one the template lacks": {properties: `{"bucket":"$(source.dr.name)"}`, at: "spec.workflow.steps[0].properties.bucket", refused: "not declared"},
		"a property that reads a parameter": {parameters: `{to: string}`,
			sources: []v2alpha1.OperationSource{reading("dr", "region", `{"tier":"$(context.operationParams.to)"}`)}, properties: `{"bucket":"$(source.dr.name)"}`},
		"one that reads a parameter of the wrong type": {parameters: `{to: int}`,
			sources:    []v2alpha1.OperationSource{reading("dr", "region", `{"tier":"$(context.operationParams.to)"}`)},
			properties: `{"bucket":"$(source.dr.name)"}`, at: "spec.sources[0].properties.tier", refused: "expected string"},
		"one that reads a parameter the template lacks": {parameters: `{to: string}`,
			sources:    []v2alpha1.OperationSource{reading("dr", "region", `{"tier":"$(context.operationParams.from)"}`)},
			properties: `{"bucket":"$(source.dr.name)"}`, at: "spec.sources[0].properties.tier", refused: "from"},
		"a property it does not take": {sources: []v2alpha1.OperationSource{reading("dr", "region", `{"tier":"gold","size":1}`)},
			properties: `{"bucket":"$(source.dr.name)"}`, at: "spec.sources[0].properties.size", refused: "size"},
		"one that reads the source before it": {sources: []v2alpha1.OperationSource{reading("a", "steps-only", ""), reading("dr", "region", `{"tier":"$(source.a.name)"}`)},
			properties: `{"bucket":"$(source.dr.name)"}`},
		"one that reads the source after it": {sources: []v2alpha1.OperationSource{reading("dr", "region", `{"tier":"$(source.a.name)"}`), reading("a", "steps-only", "")},
			properties: `{"bucket":"$(source.dr.name)"}`, at: "spec.sources[0].properties.tier", refused: "prior sources"},
		"one that reads a step": {sources: []v2alpha1.OperationSource{reading("dr", "region", `{"tier":"$(steps.copy.outputs.x)"}`)},
			properties: `{"bucket":"$(source.dr.name)"}`, at: "spec.sources[0].properties.tier", refused: "steps"},
		"too many":                        {sources: tooMany, properties: `{"bucket":"b"}`, at: "spec.sources", refused: "Too many"},
		"a definition for workflow steps": {sources: []v2alpha1.OperationSource{reading("dr", "steps-only", "")}, properties: `{"bucket":"$(source.dr.name)"}`},
		"one for components only": {sources: []v2alpha1.OperationSource{reading("dr", "components-only", "")},
			properties: `{"bucket":"$(source.dr.name)"}`, at: "spec.workflow.steps[0].properties.bucket", refused: "consumableFrom [component] and cannot be consumed from a step of an Operation on an Application"},
		"a definition that reads the Application": {sources: []v2alpha1.OperationSource{reading("dr", "per-app", "")}, properties: `{"bucket":"$(source.dr.name)"}`},
		"the same, with no target": {scope: v2alpha1.OperationAttachScopeNone, sources: []v2alpha1.OperationSource{reading("dr", "per-app", "")},
			properties: `{"bucket":"$(source.dr.name)"}`, at: "spec.workflow.steps[0].properties.bucket", refused: "context.appName"},
		"a definition that is not there": {sources: []v2alpha1.OperationSource{reading("dr", "gone", "")}, properties: `{"bucket":"b"}`,
			at: "spec.sources[0].type", refused: "gone"},
		"one the author may not use": {sources: []v2alpha1.OperationSource{reading("dr", "secret", "")}, properties: `{"bucket":"b"}`,
			at: "spec.sources[0].type", refused: "ann may not use SourceDefinition secret"},
		"two of one name": {sources: []v2alpha1.OperationSource{reading("dr", "steps-only", ""), reading("dr", "per-app", "")}, properties: `{"bucket":"b"}`,
			at: "spec.sources[1].name", refused: "duplicated"},
	} {
		t.Run(name, func(t *testing.T) {
			s := step("copy", "copy")
			s.Properties = &runtime.RawExtension{Raw: []byte(c.properties)}
			tmpl := newTemplate("team", s)
			tmpl.Spec.Sources = c.sources
			if c.scope != "" {
				tmpl.Spec.Attach.Scope = c.scope
			}
			if c.parameters != "" {
				tmpl.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: "parameter: " + c.parameters}
			}
			v := &TemplateValidator{Client: authorClient(t, may, copyDef.DeepCopy(), sourceDefinition("region", region), sourceDefinition("per-app", perApp),
				sourceDefinition("steps-only", only("workflowstep")), sourceDefinition("components-only", only("component")), sourceDefinition("secret", only("workflowstep")))}
			resp := v.Handle(context.Background(), templateRequest(t, tmpl, nil))
			if c.refused == "" {
				require.True(t, resp.Allowed, resp.Result)
				return
			}
			require.False(t, resp.Allowed, "it was let through")
			require.Contains(t, resp.Result.Message, c.at)
			require.Contains(t, resp.Result.Message, c.refused)
			t.Log(resp.Result.Message)
		})
	}
}
