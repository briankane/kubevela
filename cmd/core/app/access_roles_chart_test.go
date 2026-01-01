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
	"sigs.k8s.io/yaml"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

// A new hub starts at the stricter defaults; one being upgraded keeps the access it has until its admins say.
func TestChartWritesTheAccessRolesConfigOnInstallOnly(t *testing.T) {
	render := func(tenancy map[string]interface{}, install bool) string {
		chart, err := loader.Load("../../../charts/vela-core")
		require.NoError(t, err)
		vals, err := chartutil.ToRenderValues(chart, map[string]interface{}{"tenancy": tenancy},
			chartutil.ReleaseOptions{Name: "kubevela", Namespace: "vela-system", IsInstall: install, IsUpgrade: !install}, chartutil.DefaultCapabilities)
		require.NoError(t, err)
		out, err := engine.Render(chart, vals)
		require.NoError(t, err)
		return strings.TrimSpace(out["vela-core/templates/access-roles.yaml"])
	}
	on := map[string]interface{}{"enabled": true}
	require.Empty(t, render(on, false), "an upgrade")
	require.Empty(t, render(map[string]interface{}{"enabled": false}, true), "tenancy off")
	require.Empty(t, render(map[string]interface{}{"enabled": true, "installAccessRoles": false}, true), "left to the admins")

	var c configv1alpha1.Config
	require.NoError(t, yaml.Unmarshal([]byte(render(on, true)), &c))
	require.Equal(t, roles.ConfigName, c.Name)
	require.Equal(t, "vela-system", c.Namespace)
	require.Equal(t, "keep", c.Annotations["helm.sh/resource-policy"], "the next upgrade does not render it")
	got, err := roles.ParseConfig(c.Spec.Properties.Raw)
	require.NoError(t, err)
	require.Equal(t, roles.FreshInstall(), got)
}
