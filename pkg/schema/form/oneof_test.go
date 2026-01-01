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

package form

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

type oneOfFixture struct {
	Param schema.UIParameter `json:"param"`
	Cases []struct {
		Name     string          `json:"name"`
		Value    Values          `json:"value"`
		SwitchTo string          `json:"switchTo"`
		Expect   json.RawMessage `json:"expect"`
	} `json:"cases"`
}

type oneOfField struct {
	JSONKey  string `json:"jsonKey"`
	Required bool   `json:"required,omitempty"`
}

type oneOfResult struct {
	Chosen string       `json:"chosen"`
	Fields []oneOfField `json:"fields"`
	Kept   Values       `json:"kept,omitempty"`
}

func TestOneOfFixtures(t *testing.T) {
	files, err := filepath.Glob("testdata/fixtures/oneof/*.json")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		data, err := os.ReadFile(file)
		require.NoError(t, err)
		var fx oneOfFixture
		require.NoError(t, json.Unmarshal(data, &fx), file)
		options := fx.Param.SubParameterGroupOption
		for _, c := range fx.Cases {
			t.Run(filepath.Base(file)+"/"+c.Name, func(t *testing.T) {
				chosen, ok := ChosenOption(options, c.Value)
				require.True(t, ok)
				got := oneOfResult{Chosen: chosen.Label}
				for _, p := range OptionParams(fx.Param.SubParameters, chosen, options) {
					got.Fields = append(got.Fields, oneOfField{JSONKey: p.JSONKey, Required: p.Validate != nil && p.Validate.Required})
				}
				if c.SwitchTo != "" {
					i := slices.IndexFunc(options, func(o schema.GroupOption) bool { return o.Label == c.SwitchTo })
					require.GreaterOrEqual(t, i, 0, "no option %q", c.SwitchTo)
					got.Kept = KeepForOption(c.Value, options[i])
				}
				actual, err := json.Marshal(got)
				require.NoError(t, err)
				require.JSONEq(t, string(c.Expect), string(actual))
			})
		}
	}
}

func TestOptionParamsLeavesParamsAlone(t *testing.T) {
	params := schema.UISchema{{JSONKey: "claimName"}}
	options := []schema.GroupOption{{Label: "PVC", Keys: []string{"claimName"}}}
	got := OptionParams(params, options[0], options)
	require.True(t, got[0].Validate.Required)
	require.Nil(t, params[0].Validate)
}

func TestChosenOptionWithNoOptions(t *testing.T) {
	_, ok := ChosenOption(nil, Values{"a": 1})
	require.False(t, ok)
}
