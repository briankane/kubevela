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
	"sort"
	"strings"
	"testing"

	"github.com/spf13/pflag"
	"github.com/stretchr/testify/require"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/chartutil"
	"helm.sh/helm/v3/pkg/engine"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/client-go/kubernetes/fake"
	"sigs.k8s.io/yaml"

	cuexregistry "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/registry"
	cuexvelaconfig "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	"github.com/oam-dev/kubevela/pkg/registry"
)

// controllerOnly are the settings of the chart's that change nothing in what the API server serves or renders.
var controllerOnly = map[string]string{
	"metrics-addr": "its own listeners", "health-addr": "its own listeners", "enable-leader-election": "it has no leader",
	"use-webhook": "it serves no webhook", "webhook-port": "it serves no webhook", "webhook-cert-dir": "it serves no webhook",
	"webhook-tls-secret": "it serves no webhook", "webhook-configuration": "it serves no webhook", "webhook-failure-policy": "it serves no webhook",
	"legacy-revision-writes": "it admits no ApplicationRevision", "revision-writers": "it admits no ApplicationRevision",
	"application-revision-limit": "it keeps no revisions", "definition-revision-limit": "it keeps no revisions",
	"cluster-gateway-url": "it reads other clusters through the hub API server", "cluster-gateway-ca-file": "it reads other clusters through the hub API server",
	"cluster-gateway-tls-secret": "the controller's to renew", "cluster-gateway-service": "the controller's to renew",
	"enable-cluster-gateway": "it waits for no gateway to start", "enable-cluster-metrics": "it collects none",
	"concurrent-reconciles": "it reconciles nothing", "kube-api-qps": "its client has its own limits", "kube-api-burst": "its client has its own limits",
	"optimize-disable-component-revision": "it writes no revisions", "optimize-enable-resource-tracker-delete-only-trigger": "it reconciles nothing",
	"optimize-mark-with-prob": "it reconciles nothing", "optimize-cached-gvks": "it reconciles nothing", "dev-logs": "how the controller logs",
	"agent-only": "it runs no agent", "agent-cluster-name": "it runs no agent", "component-producers": "it admits no Component",
}

func deploymentArgs(t *testing.T, values map[string]interface{}) (controller, server []string) {
	chart, err := loader.Load("../../../charts/vela-core")
	require.NoError(t, err)
	vals, err := chartutil.ToRenderValues(chart, values, chartutil.ReleaseOptions{Name: "kubevela", Namespace: "vela-system", IsInstall: true}, chartutil.DefaultCapabilities)
	require.NoError(t, err)
	out, err := engine.Render(chart, vals)
	require.NoError(t, err)
	args := func(file, name string) []string {
		for _, doc := range strings.Split(out["vela-core/templates/"+file], "\n---") {
			var d appsv1.Deployment
			if yaml.Unmarshal([]byte(doc), &d) == nil && d.Kind == "Deployment" && d.Name == name {
				return d.Spec.Template.Spec.Containers[0].Args
			}
		}
		t.Fatalf("no Deployment %s in %s", name, file)
		return nil
	}
	return args("kubevela-controller.yaml", "kubevela-vela-core"), args("apiserver.yaml", "kubevela-vela-core-apiserver")
}

// byFlag is what each flag is given, the last of a feature gate given twice.
func byFlag(args []string) map[string]string {
	out := map[string]string{}
	for _, a := range args {
		name, value, _ := strings.Cut(strings.TrimPrefix(a, "--"), "=")
		if name == "feature-gates" {
			gate, on, _ := strings.Cut(value, "=")
			name, value = "feature-gates "+gate, strings.TrimSpace(on)
		}
		out[name] = value
	}
	return out
}

// changed gives every setting under v another value than the chart's own.
func changed(v interface{}) interface{} {
	switch x := v.(type) {
	case bool:
		return !x
	case float64:
		return x + 1
	case map[string]interface{}:
		out := map[string]interface{}{}
		for k, e := range x {
			out[k] = changed(e)
		}
		return out
	}
	return v
}

// The API server renders and admits what the controller would, so it takes every setting that decides either. A setting new
// to the chart goes to both, or is listed here with why it does not.
func TestTheAPIServerTakesTheControllersSettings(t *testing.T) {
	chart, err := loader.Load("../../../charts/vela-core")
	require.NoError(t, err)
	flipped := map[string]interface{}{}
	for _, section := range []string{"featureGates", "controllerArgs", "helmCache"} {
		flipped[section] = changed(chart.Values[section])
	}
	workflow := changed(chart.Values["workflow"]).(map[string]interface{})
	flipped["workflow"] = workflow
	legacy := map[string]interface{}{}
	for k := range chart.Values["legacy"].(map[string]interface{}) {
		legacy[k] = "audit"
	}
	flipped["legacy"] = legacy
	flipped["systemDefinitionNamespace"] = "ours"
	flipped["compressedSpec"] = map[string]interface{}{"maxDecompressedBytes": "128Mi"}
	flipped["helmChart"], flipped["sourceCache"] = map[string]interface{}{"maxBytes": 1000}, map[string]interface{}{"maxBytes": 2000}
	flipped["admissionWebhooks"] = map[string]interface{}{"evalIsolation": map[string]interface{}{"enabled": false, "memory": "300Mi", "timeout": "9s"}}
	tenancy := map[string]interface{}{"enabled": true}
	for name, values := range map[string]map[string]interface{}{"as it comes": {}, "with everything changed": flipped} {
		t.Run(name, func(t *testing.T) {
			values["tenancy"] = tenancy
			controllerArgs, serverArgs := deploymentArgs(t, values)
			require.Equal(t, "apiserver", serverArgs[0])
			flags := newAPIServerCommand().Flags()
			var missing []string
			got := byFlag(serverArgs[1:])
			for name, want := range byFlag(controllerArgs) {
				flag, _, _ := strings.Cut(name, " ")
				if _, ok := controllerOnly[name]; ok {
					continue
				}
				if flags.Lookup(flag) == nil {
					missing = append(missing, name+": the command has no such flag")
				} else if value, ok := got[name]; !ok || value != want {
					missing = append(missing, name+": the controller has "+want+", the API server "+value)
				}
			}
			sort.Strings(missing)
			require.Empty(t, missing, strings.Join(missing, "\n"))
			for name := range got {
				flag, _, _ := strings.Cut(name, " ")
				require.NotNil(t, flags.Lookup(flag), "the command refuses --%s", flag)
			}
		})
	}
	flags := newAPIServerCommand().Flags()
	flags.VisitAll(func(f *pflag.Flag) { require.NotContains(t, controllerOnly, f.Name) })
}

// Definitions read registries and Configs through readers the process registers.
func TestWhatRendersIsRegistered(t *testing.T) {
	before := registry.Snapshot()
	defer registry.Restore(before)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	registerRendering(ctx, fake.NewSimpleClientset())
	_, files := registry.Get[cuexregistry.FileReader]()
	_, configs := registry.Get[cuexvelaconfig.Reader]()
	require.True(t, files && configs)
}
