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

package app

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/chartutil"
	"helm.sh/helm/v3/pkg/engine"
)

// The controls come with operations, by the Job that waits for the webhook. Their account is bound hub-wide only where no
// Tenant controller binds it project by project.
func TestChartShipsTheWorkflowControlsWithOperations(t *testing.T) {
	render := func(operations, tenancy bool) (templates, account string) {
		chart, err := loader.Load("../../../charts/vela-core")
		require.NoError(t, err)
		vals, err := chartutil.ToRenderValues(chart, map[string]interface{}{
			"operations": map[string]interface{}{"enabled": operations}, "tenancy": map[string]interface{}{"enabled": tenancy},
		}, chartutil.ReleaseOptions{Name: "kubevela", Namespace: "vela-system", IsInstall: true}, chartutil.DefaultCapabilities)
		require.NoError(t, err)
		out, err := engine.Render(chart, vals)
		require.NoError(t, err)
		require.Contains(t, out["vela-core/templates/builtin-definitions/configmaps.yaml"], "application-workflow.yaml")
		jobs := out["vela-core/templates/builtin-definitions/jobs.yaml"]
		require.Equal(t, operations, strings.Contains(jobs, "operationtemplates.core.oam.dev/workflow-restart"))
		return out["vela-core/templates/builtin-definitions/configmaps.yaml"], out["vela-core/templates/workflow-controls.yaml"]
	}
	controls := []string{"workflow-suspend", "workflow-resume", "workflow-restart", "workflow-terminate", "workflow-rollback"}

	off, account := render(false, false)
	require.NotContains(t, off, "kind: OperationTemplate")
	require.NotContains(t, account, "kind:")

	on, account := render(true, false)
	require.Equal(t, len(controls), strings.Count(on, "kind: OperationTemplate"))
	for _, name := range controls {
		require.Contains(t, on, name+".yaml: ")
	}
	require.Contains(t, account, "kind: ServiceAccount")
	require.Contains(t, account, "kind: ClusterRoleBinding")

	_, account = render(true, true)
	require.Contains(t, account, "kind: ServiceAccount")
	require.NotContains(t, account, "kind: ClusterRoleBinding")
	_, account = render(false, true)
	require.Contains(t, account, "kind: ServiceAccount")
}
