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

package engine_test

import (
	"context"
	"os"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/cue/definition/health"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/definition/structured/engine"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// thing is the things API composition as a Definition.
func thing(t *testing.T) *structured.Definition {
	t.Helper()
	src, err := os.ReadFile("../../cuetest/testdata/compositions/thing.cue")
	require.NoError(t, err)
	member, err := structured.FromLegacy(string(src))
	require.NoError(t, err)
	d, ok, err := structured.Read(member, func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	return d
}

// Status that cannot be evaluated is an error, not a healthy verdict: the
// composition imports vela/http, which a component's compiler does not have.
func TestStatusThatDoesNotCompileIsAnError(t *testing.T) {
	e, err := engine.NewComponent("t1", "thing", thing(t))
	require.NoError(t, err)
	res, err := e.Status(map[string]interface{}{"observed": map[string]interface{}{"exists": false}}, &health.StatusRequest{Parameter: map[string]interface{}{}})
	require.ErrorContains(t, err, "vela/http")
	require.False(t, res.Healthy)
}

// A composition's status slots judge what its #read kept, with the
// composition engine's packages.
func TestCompositionJudgeReadsWhatReadKept(t *testing.T) {
	judge, err := engine.CompositionJudge(thing(t))
	require.NoError(t, err)
	healthy, failed, message, err := judge(map[string]any{"exists": true, "drift": []any{"size", "region"}}, nil)
	require.NoError(t, err)
	require.True(t, healthy)
	require.False(t, failed)
	require.Equal(t, "2 fields drifted", message)
}
