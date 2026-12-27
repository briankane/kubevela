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

package composition

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDiff(t *testing.T) {
	cases := map[string]struct {
		desired map[string]any
		live    any
		want    []string
	}{
		"server-filled fields are not drift": {
			desired: map[string]any{"name": "web"},
			live:    map[string]any{"name": "web", "id": 7.0, "created_at": "2026-12-17"},
			want:    []string{},
		},
		"a changed value is": {
			desired: map[string]any{"name": "web", "private": true},
			live:    map[string]any{"name": "web", "private": false},
			want:    []string{"private"},
		},
		"a missing value is": {
			desired: map[string]any{"homepage": "https://example.com"},
			live:    map[string]any{},
			want:    []string{"homepage"},
		},
		"objects compare only what desired sets": {
			desired: map[string]any{"security": map[string]any{"scanning": map[string]any{"status": "enabled"}}},
			live:    map[string]any{"security": map[string]any{"scanning": map[string]any{"status": "disabled"}, "other": map[string]any{"status": "enabled"}}},
			want:    []string{"security.scanning.status"},
		},
		"numbers compare by value": {
			desired: map[string]any{"team_id": 5},
			live:    map[string]any{"team_id": 5.0},
			want:    []string{},
		},
		"lists compare whole": {
			desired: map[string]any{"topics": []any{"a", "b"}},
			live:    map[string]any{"topics": []any{"b", "a"}},
			want:    []string{"topics"},
		},
		"live that is not an object differs everywhere": {
			desired: map[string]any{"name": "web"},
			live:    nil,
			want:    []string{"name"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			out, err := Diff(context.Background(), &DiffParams{Params: DiffVars{Desired: tc.desired, Live: tc.live}})
			require.NoError(t, err)
			require.Equal(t, tc.want, out.Returns.Fields)
		})
	}
}
