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

package sources

import (
	"context"
	"testing"

	wfprocess "github.com/kubevela/workflow/pkg/cue/process"
	"github.com/stretchr/testify/require"
)

func withTriggers(t *testing.T, scope map[string]interface{}) wfprocess.Context {
	ctx := componentReadsContext(t)
	ctx.SetCtx(WithTriggerScope(context.Background(), scope))
	return ctx
}

func TestTriggerReadsResolve(t *testing.T) {
	scope := map[string]interface{}{
		"chart":     map[string]interface{}{"version": "18.2.0"},
		"new-image": map[string]interface{}{"tag": "1.4.0", "digest": "sha256:abc"},
	}
	out, err := ResolveSourceExpressions(withTriggers(t, scope), map[string]interface{}{
		"version": "$(triggers.chart.version)",
		"image":   `api:$(triggers["new-image"].tag)`,
	}, SurfaceComponent)
	require.NoError(t, err)
	require.Equal(t, map[string]interface{}{"version": "18.2.0", "image": "api:1.4.0"}, out)
}

func TestATriggerThatHasFoundNothingMakesTheComponentWait(t *testing.T) {
	_, err := ResolveSourceExpressions(withTriggers(t, map[string]interface{}{"chart": nil}), map[string]interface{}{
		"version": "$(triggers.chart.version)",
	}, SurfaceComponent)
	require.True(t, IsComponentReadNotReady(err), "%v", err)
}

func TestATriggerReadMissingAFieldWaits(t *testing.T) {
	_, err := ResolveSourceExpressions(withTriggers(t, map[string]interface{}{"repo": map[string]interface{}{"commit": "abc"}}), map[string]interface{}{
		"version": "$(triggers.repo.version)",
	}, SurfaceComponent)
	require.True(t, IsComponentReadNotReady(err), "%v", err)
}

func TestATriggerTheApplicationDoesNotHaveIsRefused(t *testing.T) {
	_, err := ResolveSourceExpressions(withTriggers(t, map[string]interface{}{}), map[string]interface{}{
		"version": "$(triggers.chart.version)",
	}, SurfaceComponent)
	require.ErrorContains(t, err, `no trigger named "chart"`)
	require.False(t, IsComponentReadNotReady(err))
}

func TestEverySurfaceButATriggerReadsTriggers(t *testing.T) {
	require.Contains(t, RootsFor(SurfaceComponent), "triggers")
	require.Contains(t, RootsFor(SurfaceTrait), "triggers")
	require.Contains(t, RootsFor(SurfaceWorkflowStep), "triggers")
	require.Contains(t, RootsFor(SurfacePolicy), "triggers")
	require.Contains(t, RootsFor(SurfaceSource), "triggers")
	require.NotContains(t, RootsFor(SurfaceTrigger), "triggers",
		"a trigger's properties resolve before it runs, so cannot wait on what triggers find")
}

func TestCarryTriggerScope(t *testing.T) {
	scope := map[string]interface{}{"chart": nil}
	from := WithTriggerScope(context.Background(), scope)
	require.Equal(t, scope, CarryTriggerScope(from, context.Background()).Value(triggerScopeKey{}))
	require.Nil(t, CarryTriggerScope(context.Background(), context.Background()).Value(triggerScopeKey{}))
}
