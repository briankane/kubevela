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
package docgen

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/types"
)

func TestAParameterSchemaReadsAsTheTemplateItCameFrom(t *testing.T) {
	schema := `{"type":"object","required":["image","port","mode"],"properties":{
		"image":{"type":"string","title":"image","description":"Which image\nto run"},
		"port":{"type":"integer","default":80,"description":"The port"},
		"cpu":{"type":"string"},
		"ratio":{"type":"number"},
		"mode":{"type":"string","enum":["fast","slow"],"default":"fast"},
		"labels":{"type":"object","additionalProperties":{"type":"string"}},
		"cmd":{"type":"array","items":{"type":"string"}},
		"env":{"type":"array","items":{"type":"object","required":["name"],"properties":{"name":{"type":"string","description":"Its name"},"my-key":{"type":"string"}}}},
		"probe":{"type":"object","properties":{"path":{"type":"string"}}},
		"size":{"oneOf":[{"type":"string"},{"type":"integer"}]},
		"anything":{}
	}}`
	template, err := ParameterTemplate([]byte(schema))
	require.NoError(t, err)

	ref := &MarkdownReference{ParseReference: ParseReference{I18N: &En, Given: []types.Capability{}}}
	doc, err := ref.GenerateMarkdownForCap(t.Context(), types.Capability{Name: "web", Type: types.TypeComponentDefinition, Category: types.CUECategory, CueTemplate: template}, false)
	require.NoError(t, err, template)
	for _, row := range []string{
		` image | Which image to run. | string | true |  |  `,
		` port | The port. | int | false | 80 |  `,
		` cpu |  | string | false |  |  `,
		` ratio |  | number | false |  |  `,
		` mode |  | "fast" or "slow" | false | fast |  `,
		` labels |  | map[string]string | false |  |  `,
		` cmd |  | []string | false |  |  `,
		` env |  | [[]env](#env) | false |  |  `,
		` name | Its name. | string | true |  |  `,
		` "my-key" |  | string | false |  |  `,
		` probe |  | [probe](#probe) | false |  |  `,
	} {
		require.Contains(t, doc, row, template)
	}
	require.Contains(t, doc, " size | ")
	require.Contains(t, doc, " anything | ")
}

func TestADefinitionWithNoParametersIsDocumented(t *testing.T) {
	template, err := ParameterTemplate([]byte(`{"type":"object"}`))
	require.NoError(t, err)
	none, err := ParameterTemplate(nil)
	require.NoError(t, err)
	require.Equal(t, none, template)
	ref := &MarkdownReference{ParseReference: ParseReference{I18N: &En, Given: []types.Capability{}}}
	doc, err := ref.GenerateMarkdownForCap(t.Context(), types.Capability{Name: "web", Type: types.TypePolicy, Category: types.CUECategory, CueTemplate: template}, false)
	require.NoError(t, err)
	require.Contains(t, doc, "This capability has no arguments.")
}
