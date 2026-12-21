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

func TestMain(m *testing.M) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	os.Exit(m.Run())
}

// k8sObjects is the k8s-objects port, a Definition whose status hands its
// kstatus parameter to kstatus.
func k8sObjects(t *testing.T) *structured.Definition {
	t.Helper()
	src, err := os.ReadFile("../testdata/shipped/object-components.cue")
	require.NoError(t, err)
	defs, ok, err := structured.Split(string(src))
	require.NoError(t, err)
	require.True(t, ok)
	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	d, ok, err := structured.Read(defs["k8s-objects"], compile)
	require.NoError(t, err)
	require.True(t, ok)
	return d
}

// rollingOut is a Deployment whose controller has not caught up with it.
func rollingOut() map[string]interface{} {
	return map[string]interface{}{
		"output": map[string]interface{}{
			"apiVersion": "apps/v1", "kind": "Deployment",
			"metadata": map[string]interface{}{"name": "web", "generation": int64(2)},
			"status":   map[string]interface{}{"observedGeneration": int64(1)},
		},
		"outputs": map[string]interface{}{},
	}
}

// A Definition's kstatus block judges its objects as a legacy definition's
// does: an object kstatus does not read as current makes it unhealthy, saying
// which; without the block it is healthy once applied.
func TestAV2DefinitionsKStatusJudgesItsObjects(t *testing.T) {
	e, err := engine.NewComponent("web", "k8s-objects", k8sObjects(t))
	require.NoError(t, err)

	res, err := e.Status(rollingOut(), &health.StatusRequest{Parameter: map[string]interface{}{"kstatus": map[string]interface{}{"enabled": true}}})
	require.NoError(t, err)
	require.False(t, res.Healthy)
	require.Contains(t, res.Message, "output (Deployment/web)")

	res, err = e.Status(rollingOut(), &health.StatusRequest{Parameter: map[string]interface{}{}})
	require.NoError(t, err)
	require.True(t, res.Healthy)
}
