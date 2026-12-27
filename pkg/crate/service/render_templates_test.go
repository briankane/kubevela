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

package service

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/crate"
)

// A line's templates install in its definitions' tier, after them, named
// and stamped as its definitions are.
func TestTemplatesInstallWithTheLinesDefinitions(t *testing.T) {
	parsed := &crate.Crate{Name: "kit", Version: "1.0.0", Lines: map[string]crate.Line{"v1": {
		APIVersion: "v1", Enabled: true,
		Definitions: []map[string]interface{}{{"apiVersion": "core.oam.dev/v1beta1", "kind": "WorkflowStepDefinition",
			"metadata": map[string]interface{}{"name": "restart"}, "spec": map[string]interface{}{}}},
		Templates: []map[string]interface{}{{"apiVersion": "core.oam.dev/v2alpha1", "kind": "OperationTemplate",
			"metadata": map[string]interface{}{"name": "restart", "labels": map[string]interface{}{"team": "shop"}},
			"spec":     map[string]interface{}{"workflow": map[string]interface{}{}}}},
	}}}
	app, err := RenderApplication(parsed, "vela-system", nil)
	require.NoError(t, err)
	var objects []interface{}
	for _, c := range app["spec"].(map[string]interface{})["components"].([]interface{}) {
		comp := c.(map[string]interface{})
		if comp["name"] == "kit-v1-defs" {
			objects = comp["properties"].(map[string]interface{})["objects"].([]interface{})
		}
	}
	require.Len(t, objects, 2)
	tmpl := objects[1].(map[string]interface{})
	require.Equal(t, "OperationTemplate", tmpl["kind"])
	meta := tmpl["metadata"].(map[string]interface{})
	require.Equal(t, "kit-v1-restart", meta["name"])
	require.Equal(t, "vela-system", meta["namespace"])
	require.Equal(t, "shop", meta["labels"].(map[string]interface{})["team"])
	require.Equal(t, "kit", meta["labels"].(map[string]interface{})["definition.oam.dev/crate"])
	require.Equal(t, "kit-v1-restart", meta["annotations"].(map[string]interface{})["definition.oam.dev/crate-full-name"])
	require.NotContains(t, tmpl["spec"], "crate", "a template's spec has no crate fields")
	require.Equal(t, "restart", parsed.Lines["v1"].Templates[0]["metadata"].(map[string]interface{})["name"], "the parsed crate is left as it was")
}
