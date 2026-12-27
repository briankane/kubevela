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

package crate

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const restartStep = `import "vela/definition"

"restart": definition.#WorkflowStep & {
	description: "Restarts the application."
	parameter: {type: {}}
}
`

const webComponent = `import "vela/definition"

"web": definition.#Component & {
	description: "A web service."
	parameter: {type: {}}
	workload: {type: "autodetects.core.oam.dev", resource: {apiVersion: "v1", kind: "ConfigMap"}}
}
`

// templatesDoc is a crate document whose line v1 has a step and a
// component, and the templates given.
func templatesDoc(t *testing.T, operation, application string) []byte {
	t.Helper()
	defs, err := json.Marshal([]string{restartStep, webComponent})
	require.NoError(t, err)
	line := `{"apiVersion": "v1", "definitions": ` + string(defs)
	if operation != "" {
		line += `, "operationTemplates": [` + operation + `]`
	}
	if application != "" {
		line += `, "applicationTemplates": [` + application + `]`
	}
	return []byte(`{"crate": "kit", "version": "1.0.0", "lines": [` + line + `}]}`)
}

const restartTemplate = `{"name": "restart", "labels": {"team": "shop"}, "spec": {
	"attach": {"scope": "Application"},
	"workflow": {"steps": [{"name": "go", "type": "kit/v1/restart"}, {"name": "wait", "type": "suspend"}]}
}}`

const webTemplate = `{"name": "web", "spec": {
	"title": "Web",
	"requires": {"definitions": [{"kind": "component", "name": "kit/v1/web"}, {"kind": "trait", "name": "scaler"}]},
	"files": {"application.yaml": "kind: Application"}
}}`

// A line's templates read as the objects they install as, under their own
// names: the render names them as it names the line's definitions.
func TestTemplatesAreLineMembers(t *testing.T) {
	c, err := ReadDocument(templatesDoc(t, restartTemplate, webTemplate))
	require.NoError(t, err)
	got := map[string]string{}
	for _, obj := range c.Lines["v1"].Templates {
		got[obj["kind"].(string)] = nameOf(obj)
	}
	require.Equal(t, map[string]string{"OperationTemplate": "restart", "ApplicationTemplate": "web"}, got)
	require.Equal(t, "core.oam.dev/v2alpha1", c.Lines["v1"].Templates[0]["apiVersion"])
	require.Equal(t, map[string]interface{}{"team": "shop"}, c.Lines["v1"].Templates[0]["metadata"].(map[string]interface{})["labels"])
}

// A template is refused when it could never work: a field its kind does not
// have, or a name of this crate's that the crate does not install.
func TestTemplatesAreChecked(t *testing.T) {
	for name, tc := range map[string]struct{ operation, application, want string }{
		"a misspelt field":         {operation: strings.Replace(restartTemplate, `"steps"`, `"stepz"`, 1), want: `unknown field "stepz"`},
		"no steps":                 {operation: `{"name": "x", "spec": {"attach": {}, "workflow": {}}}`, want: "has no workflow steps"},
		"a bad name":               {operation: strings.Replace(restartTemplate, `"restart", "labels"`, `"Restart", "labels"`, 1), want: `name "Restart"`},
		"two of one name":          {operation: restartTemplate + ", " + restartTemplate, want: `"restart" names two OperationTemplates`},
		"a missing step":           {operation: strings.Replace(restartTemplate, "kit/v1/restart", "kit/v1/rollback", 1), want: "line v1 has no workflow-step rollback"},
		"a missing line":           {operation: strings.Replace(restartTemplate, "kit/v1/restart", "kit/v2/restart", 1), want: "the crate has no line v2"},
		"a component as a step":    {operation: strings.Replace(restartTemplate, "kit/v1/restart", "kit/v1/web", 1), want: "line v1 has no workflow-step web"},
		"a missing component":      {application: strings.Replace(webTemplate, "kit/v1/web", "kit/v1/api", 1), want: "line v1 has no component api"},
		"no files":                 {application: `{"name": "x", "spec": {"files": {}}}`, want: "has no files"},
		"not a kind of definition": {application: strings.Replace(webTemplate, `"kind": "trait"`, `"kind": "gadget"`, 1), want: `"gadget", which is not a kind of definition`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ReadDocument(templatesDoc(t, tc.operation, tc.application))
			require.ErrorContains(t, err, tc.want)
		})
	}
}

// Another crate's definitions, and definitions by their own names, are the
// cluster's to have: a template names them freely.
func TestTemplatesNameOtherCratesFreely(t *testing.T) {
	op := strings.Replace(restartTemplate, "kit/v1/restart", "ops/v1/restart", 1)
	_, err := ReadDocument(templatesDoc(t, op, webTemplate))
	require.NoError(t, err)
}
