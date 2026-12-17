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

func clusterProxyValues(clusterProxy map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{"multicluster": map[string]interface{}{
		"clusterGateway": map[string]interface{}{"clusterProxy": clusterProxy},
	}}
}

func clusterGatewayPodSpec(t *testing.T, out map[string]string) map[string]interface{} {
	t.Helper()
	deployment := clusterGatewayDocument(t, out, "Deployment")
	template := deployment["spec"].(map[string]interface{})["template"].(map[string]interface{})
	return template["spec"].(map[string]interface{})
}

func clusterGatewayContainer(t *testing.T, out map[string]string) map[string]interface{} {
	t.Helper()
	containers := clusterGatewayPodSpec(t, out)["containers"].([]interface{})
	require.Len(t, containers, 1)
	return containers[0].(map[string]interface{})
}

func clusterGatewayArgs(t *testing.T, out map[string]string) []string {
	t.Helper()
	var args []string
	for _, a := range clusterGatewayContainer(t, out)["args"].([]interface{}) {
		args = append(args, a.(string))
	}
	return args
}

func proxyArgs(args []string) []string {
	var out []string
	for _, a := range args {
		if strings.HasPrefix(a, "--proxy-") {
			out = append(out, a)
		}
	}
	return out
}

func namedEntry(t *testing.T, list interface{}, name string) map[string]interface{} {
	t.Helper()
	if list == nil {
		return nil
	}
	for _, item := range list.([]interface{}) {
		m := item.(map[string]interface{})
		if m["name"] == name {
			return m
		}
	}
	return nil
}

// By default cluster-gateway dials every cluster directly: no tunnel flags, nothing mounted for it.
func TestChartClusterGatewayDialsDirectlyByDefault(t *testing.T) {
	out := renderClusterGatewayChart(t, nil, nil)
	require.Empty(t, proxyArgs(clusterGatewayArgs(t, out)))
	require.Nil(t, namedEntry(t, clusterGatewayPodSpec(t, out)["volumes"], "cluster-proxy"))
	require.Nil(t, namedEntry(t, clusterGatewayContainer(t, out)["volumeMounts"], "cluster-proxy"))
}

// With clusterProxy on, the gateway reaches ClusterProxy clusters through the proxy-server's frontend,
// with the client certificate and CA from one Secret in the release namespace.
func TestChartClusterGatewayDialsThroughClusterProxy(t *testing.T) {
	out := renderClusterGatewayChart(t, clusterProxyValues(map[string]interface{}{
		"enabled": true,
		"host":    "proxy-entrypoint.open-cluster-management-addon.svc",
	}), nil)
	require.Equal(t, []string{
		"--proxy-host=proxy-entrypoint.open-cluster-management-addon.svc",
		"--proxy-port=8090",
		"--proxy-ca-cert=/etc/cluster-proxy/ca.crt",
		"--proxy-cert=/etc/cluster-proxy/tls.crt",
		"--proxy-key=/etc/cluster-proxy/tls.key",
	}, proxyArgs(clusterGatewayArgs(t, out)))

	mount := namedEntry(t, clusterGatewayContainer(t, out)["volumeMounts"], "cluster-proxy")
	require.NotNil(t, mount)
	require.Equal(t, "/etc/cluster-proxy", mount["mountPath"])
	require.Equal(t, true, mount["readOnly"])

	volume := namedEntry(t, clusterGatewayPodSpec(t, out)["volumes"], "cluster-proxy")
	require.NotNil(t, volume)
	secret := volume["secret"].(map[string]interface{})
	require.Equal(t, "kubevela-cluster-proxy-client", secret["secretName"])
	// The gateway starts before the Secret exists (the addon that fills it is enabled after KubeVela).
	require.Equal(t, true, secret["optional"])
	// Only the three keys the flags name are mounted.
	var keys []string
	for _, item := range secret["items"].([]interface{}) {
		m := item.(map[string]interface{})
		require.Equal(t, m["key"], m["path"])
		keys = append(keys, m["key"].(string))
	}
	require.Equal(t, []string{"ca.crt", "tls.crt", "tls.key"}, keys)
}

func TestChartClusterGatewayClusterProxyPortAndSecret(t *testing.T) {
	out := renderClusterGatewayChart(t, clusterProxyValues(map[string]interface{}{
		"enabled":    true,
		"host":       "proxy.example",
		"port":       18090,
		"secretName": "my-proxy-client",
	}), nil)
	args := proxyArgs(clusterGatewayArgs(t, out))
	require.Contains(t, args, "--proxy-host=proxy.example")
	require.Contains(t, args, "--proxy-port=18090")
	volume := namedEntry(t, clusterGatewayPodSpec(t, out)["volumes"], "cluster-proxy")
	require.Equal(t, "my-proxy-client", volume["secret"].(map[string]interface{})["secretName"])
}

// Turned on without a host, the chart refuses rather than starting a gateway whose tunnel dials nowhere.
func TestChartClusterGatewayClusterProxyNeedsAHost(t *testing.T) {
	c, err := loader.Load("../../../charts/vela-core")
	require.NoError(t, err)
	vals, err := chartutil.ToRenderValues(c, clusterProxyValues(map[string]interface{}{"enabled": true}),
		chartutil.ReleaseOptions{Name: "kubevela", Namespace: "vela-system", IsInstall: true}, chartutil.DefaultCapabilities)
	require.NoError(t, err)
	_, err = engine.Render(c, vals)
	require.ErrorContains(t, err, "multicluster.clusterGateway.clusterProxy.host is required")
}

// Turning the tunnel on changes the gateway Deployment alone.
func TestChartClusterGatewayClusterProxyChangesOnlyTheDeployment(t *testing.T) {
	off := renderClusterGatewayChart(t, nil, nil)
	on := renderClusterGatewayChart(t, clusterProxyValues(map[string]interface{}{"enabled": true, "host": "proxy.example"}), nil)
	for name := range on {
		if name == clusterGatewayTemplate {
			continue
		}
		require.Equal(t, off[name], on[name], name)
	}
	for _, kind := range []string{"ConfigMap", "Service"} {
		require.Equal(t, clusterGatewayDocument(t, off, kind), clusterGatewayDocument(t, on, kind), kind)
	}
}
