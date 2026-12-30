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
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// fixture is one file of testdata/fixtures, the cases VelaUX's copy of these
// rules runs as well.
type fixture struct {
	Description string          `json:"description"`
	Schema      schema.UISchema `json:"schema"`
	Cases       []struct {
		Name   string `json:"name"`
		Parent *struct {
			Schema schema.UISchema `json:"schema"`
			Values Values          `json:"values"`
		} `json:"parent"`
		Input  Input           `json:"input"`
		Expect json.RawMessage `json:"expect"`
	} `json:"cases"`
}

func TestFixtures(t *testing.T) {
	files, err := filepath.Glob("testdata/fixtures/*.json")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		data, err := os.ReadFile(file)
		require.NoError(t, err)
		var fx fixture
		require.NoError(t, json.Unmarshal(data, &fx), file)
		for _, c := range fx.Cases {
			t.Run(filepath.Base(file)+"/"+c.Name, func(t *testing.T) {
				in := c.Input
				if c.Parent != nil {
					in.Parent = &Scope{Schema: c.Parent.Schema, Values: c.Parent.Values}
				}
				got, err := json.Marshal(Evaluate(fx.Schema, in))
				require.NoError(t, err)
				var want, have any
				require.NoError(t, json.Unmarshal(c.Expect, &want))
				require.NoError(t, json.Unmarshal(got, &have))
				if d := cmp.Diff(want, have); d != "" {
					t.Errorf("-want +got:\n%s", d)
				}
			})
		}
	}
}
