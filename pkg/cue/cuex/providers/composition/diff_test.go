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

func TestDiffComparesByMeaning(t *testing.T) {
	cases := map[string]struct {
		desired map[string]any
		live    any
		sets    []string
		ignore  []string
		want    []string
	}{
		"numbers whatever their spelling": {desired: map[string]any{"n": 1}, live: map[string]any{"n": 1.0}, want: []string{}},
		"JSON in a string, re-serialised": {
			desired: map[string]any{"p": `{"Statement":[{"Effect":"Allow"}],"Version":"2012-10-17"}`},
			live:    map[string]any{"p": "{\n  \"Version\": \"2012-10-17\",\n  \"Statement\": [ {\"Effect\": \"Allow\"} ]\n}"},
			want:    []string{}},
		"JSON in a string that changed": {
			desired: map[string]any{"p": `{"Effect":"Allow"}`}, live: map[string]any{"p": `{"Effect":"Deny"}`}, want: []string{"p"}},
		"a plain string is compared as it is": {desired: map[string]any{"s": "a"}, live: map[string]any{"s": "A"}, want: []string{"s"}},
		"a list in order":                     {desired: map[string]any{"l": []any{"a", "b"}}, live: map[string]any{"l": []any{"b", "a"}}, want: []string{"l"}},
		"a set in any order": {desired: map[string]any{"l": []any{"a", "b"}}, live: map[string]any{"l": []any{"b", "a"}},
			sets: []string{"l"}, want: []string{}},
		"a set with a member gone": {desired: map[string]any{"l": []any{"a", "b"}}, live: map[string]any{"l": []any{"a", "a"}},
			sets: []string{"l"}, want: []string{"l"}},
		"an ignored object": {desired: map[string]any{"labels": map[string]any{"a": "1"}, "n": 1},
			live: map[string]any{"labels": map[string]any{"a": "2"}, "n": 2}, ignore: []string{"labels"}, want: []string{"n"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ctx := WithIgnore(context.Background(), tc.ignore)
			out, err := Diff(ctx, &DiffParams{Params: DiffVars{Desired: tc.desired, Live: tc.live, Sets: tc.sets}})
			require.NoError(t, err)
			require.Equal(t, tc.want, out.Returns.Fields)
		})
	}
}

func TestDiffSendsUnreadFieldsOnlyWhenTheyChange(t *testing.T) {
	ctx := context.Background()
	unread := map[string]any{"enable_prune": true}
	diff := func(unread map[string]any, sent string) DiffResult {
		out, err := Diff(ctx, &DiffParams{Params: DiffVars{Desired: map[string]any{}, Live: map[string]any{}, Unread: unread, Sent: sent}})
		require.NoError(t, err)
		require.Empty(t, out.Returns.Fields, "unread fields are never compared with live")
		return out.Returns
	}

	first := diff(unread, "")
	require.True(t, first.Unsent, "never sent")
	require.False(t, diff(unread, first.UnreadHash).Unsent, "sent as it is")
	require.True(t, diff(map[string]any{"enable_prune": false}, first.UnreadHash).Unsent, "changed since sent")
	require.False(t, diff(nil, first.UnreadHash).Unsent, "nothing to send")
}
