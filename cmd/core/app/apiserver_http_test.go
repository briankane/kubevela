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
	"context"
	"regexp"
	"testing"
	"time"

	"github.com/kubevela/workflow/pkg/utils/httpguard"
	"github.com/stretchr/testify/require"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/chartutil"
	"helm.sh/helm/v3/pkg/engine"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
	cuexregistry "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/registry"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	"github.com/oam-dev/kubevela/pkg/registry"
)

// A render makes the calls a reconcile makes, so the API server denies the addresses the controller does, and follows
// the deny list as it changes.
func TestTheAPIServerDeniesTheAddressesTheControllerDoes(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(func() {
		cancel()
		httpguard.SetEnhancer(func(p httpguard.Policy) httpguard.Policy { return p })
		httpguard.SetDenyFragment(httpguard.Policy{})
	})
	c := fake.NewClientBuilder().WithObjects(denyConfigMap("extra", "10.9.9.0/24")).Build()
	require.NoError(t, guardOutboundHTTP(ctx, c, "vela-core-http-deny", "vela-system", 10*time.Millisecond))
	require.True(t, httpguard.Current().BlockLoopback)
	require.True(t, deniesCIDR("10.9.9.0/24"))

	require.NoError(t, c.Create(ctx, denyConfigMap("later", "10.8.8.0/24")))
	require.Eventually(t, func() bool { return deniesCIDR("10.8.8.0/24") }, 5*time.Second, 10*time.Millisecond)

	// One that stops parsing keeps the last good list.
	bad := denyConfigMap("later", "not-a-cidr")
	require.NoError(t, c.Update(ctx, bad))
	require.Never(t, func() bool { return !deniesCIDR("10.8.8.0/24") }, 200*time.Millisecond, 10*time.Millisecond)
}

// A composition or a source that reads a Config, or a file from a registry, does so in a render as on a reconcile.
func TestTheAPIServerHasTheReadersTheControllerHas(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	before := registry.Snapshot()
	t.Cleanup(func() {
		cancel()
		registry.Restore(before)
		httpguard.SetEnhancer(func(p httpguard.Policy) httpguard.Policy { return p })
		httpguard.SetDenyFragment(httpguard.Policy{})
	})
	registry.Restore(registry.RegistrySnapshot{})
	require.NoError(t, prepareRenders(ctx, fake.NewClientBuilder().Build(), "vela-core-http-deny"))
	_, configs := registry.Get[velaconfig.Reader]()
	_, credentials := registry.Get[guardedhttp.CredentialResolver]()
	_, files := registry.Get[cuexregistry.FileReader]()
	require.Equal(t, []bool{true, true, true}, []bool{configs, credentials, files}, "Configs, credentials and registry files")
}

func TestTheChartGivesTheAPIServerTheControllersHTTPSettings(t *testing.T) {
	chart, err := loader.Load("../../../charts/vela-core")
	require.NoError(t, err)
	vals, err := chartutil.ToRenderValues(chart, map[string]interface{}{
		"tenancy":      map[string]interface{}{"enabled": true},
		"featureGates": map[string]interface{}{"blockPrivateHTTPAddresses": true, "enableCompositions": true},
		"workflow": map[string]interface{}{"http": map[string]interface{}{"maxTimeout": "7s", "maxResponseBytes": 2048},
			"httpDeny": map[string]interface{}{"configTemplateName": "ours"}},
	}, chartutil.ReleaseOptions{Name: "kubevela", Namespace: "vela-system", IsInstall: true}, chartutil.DefaultCapabilities)
	require.NoError(t, err)
	out, err := engine.Render(chart, vals)
	require.NoError(t, err)
	controller, server := out["vela-core/templates/kubevela-controller.yaml"], out["vela-core/templates/apiserver.yaml"]
	for _, arg := range []string{`--max-workflow-http-timeout=7s`, `--max-workflow-http-response-bytes=2048`,
		`--workflow-http-deny-config-template-name=ours`, `--feature-gates=BlockPrivateHTTPAddresses=true`,
		`--feature-gates=EnableCompositions=true`, `--enable-external-package-watch-for-default-compiler=true`} {
		require.Contains(t, controller, arg)
		require.Contains(t, server, arg)
	}
	require.Regexp(t, regexp.MustCompile(`name: POD_NAMESPACE`), server)

	cmd := newAPIServerCommand()
	for _, name := range []string{"max-workflow-http-timeout", "max-workflow-http-response-bytes", "workflow-http-deny-config-template-name"} {
		require.NotNil(t, cmd.Flags().Lookup(name), name)
	}
}
