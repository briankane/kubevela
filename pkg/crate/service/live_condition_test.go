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

package service_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/util/singleton"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/crate/service"
	"github.com/oam-dev/kubevela/pkg/definition/cuetest"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

// flagsCrate has a line enabled by a ConfigMap on the cluster, and one by a
// parameter alone.
func flagsCrate(t *testing.T) *crate.Crate {
	t.Helper()
	def := func(name string) []byte {
		return []byte("apiVersion: core.oam.dev/v1beta1\nkind: ComponentDefinition\nmetadata:\n  name: " + name + "\n")
	}
	c, err := crate.ParseCrate(fstest.MapFS{
		"_crate.cue": {Data: []byte("crate: \"flags\"\nversion: \"1.0.0\"\nparameter: edition: *\"core\" | \"core\" | \"enterprise\"\n")},
		"v1/_version.cue": {Data: []byte(`apiVersion: "v1"
enabled: parameter.edition == "core"
`)},
		"v1/definitions/widget.yaml": {Data: def("widget")},
		"v2/_version.cue": {Data: []byte(`import "vela/kube"

apiVersion: "v2"
_flags: kube.#Get & {$params: resource: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "flags", namespace: "vela-system"}}}
enabled: parameter.edition == "core" && _flags.$returns.data.v2 == "on"
`)},
		"v2/definitions/gadget.yaml": {Data: def("gadget")},
	})
	require.NoError(t, err)
	return c
}

func flagsCluster(t *testing.T, v2 string) {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	singleton.KubeClient.Set(fake.NewClientBuilder().WithScheme(scheme).WithObjects(&corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Name: "flags", Namespace: "vela-system"},
		Data:       map[string]string{"v2": v2},
	}).Build())
}

// installCtx is the render of a crate component installed from vela-system,
// whose reads stay in vela-system.
func installCtx() context.Context {
	ctx := renderscope.WithAppNamespace(context.Background(), "vela-system")
	return renderscope.WithDefinition(ctx, renderscope.DefinitionRef{Kind: "ComponentDefinition", Name: "crate", Namespace: "vela-system"})
}

func install() crate.Install {
	return crate.Install{Cluster: crate.Cluster{VelaVersion: "v1.12.0", KubernetesVersion: crate.Version{Major: 1, Minor: 31, GitVersion: "v1.31.0"}}}
}

func componentNamed(t *testing.T, app map[string]interface{}, name string) map[string]interface{} {
	t.Helper()
	for _, c := range app["spec"].(map[string]interface{})["components"].([]interface{}) {
		if m := c.(map[string]interface{}); m["name"] == name {
			return m
		}
	}
	t.Fatalf("no component %s", name)
	return nil
}

// A line whose enabled reads the cluster installs through the live tier, and
// its condition installs beside the crate's Application; one reading only
// its parameters was decided once and installs as plain objects.
func TestALineReadingTheClusterIsReReadLive(t *testing.T) {
	flagsCluster(t, "on")
	app, bootstrap, err := service.RenderInstall(installCtx(), flagsCrate(t), nil, install(), nil, func() crate.Facts { return crate.Facts{} })
	require.NoError(t, err)

	assert.Equal(t, "crate-line", componentNamed(t, app, "flags-v2-defs")["type"])
	assert.Equal(t, "k8s-objects", componentNamed(t, app, "flags-v1-defs")["type"])

	var sources []string
	for _, s := range app["spec"].(map[string]interface{})["sources"].([]interface{}) {
		sources = append(sources, s.(map[string]interface{})["type"].(string))
	}
	assert.ElementsMatch(t, []string{"flags-v2-enabled", "crate-line-installed"}, sources)

	require.Len(t, bootstrap, 1)
	assert.Equal(t, "SourceDefinition", bootstrap[0]["kind"])
	assert.Equal(t, "flags-v2-enabled", bootstrap[0]["metadata"].(map[string]interface{})["name"])
}

// A line the cluster rules out at install is decided off, with no source:
// it comes on at the next decision.
func TestALineTheClusterRulesOutHasNoLiveCondition(t *testing.T) {
	flagsCluster(t, "off")
	app, bootstrap, err := service.RenderInstall(installCtx(), flagsCrate(t), nil, install(), nil, func() crate.Facts { return crate.Facts{} })
	require.NoError(t, err)
	assert.Empty(t, bootstrap)
	_, has := app["spec"].(map[string]interface{})["sources"]
	assert.False(t, has)
}

// The generated source reads the cluster as the condition does, with the
// parameters bound as Decide read them.
func TestTheLiveConditionFollowsTheCluster(t *testing.T) {
	flagsCluster(t, "on")
	_, bootstrap, err := service.RenderInstall(installCtx(), flagsCrate(t), nil, install(), nil, func() crate.Facts { return crate.Facts{} })
	require.NoError(t, err)
	require.Len(t, bootstrap, 1)

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "flags-v2-enabled.cue"), []byte(sourceCUE(t, bootstrap[0])), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "flags-v2-enabled_test.cue"), []byte(`import "vela/test"

_flags: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "flags", namespace: "vela-system"}}

"holds while the flag is on": test.#SourceExec & {
	definition: "flags-v2-enabled"
	context: appNamespace: "vela-system"
	resources: [_flags & {data: v2: "on"}]
	expect: output: enabled: true
}

"stops holding once it is off": test.#SourceExec & {
	definition: "flags-v2-enabled"
	context: appNamespace: "vela-system"
	resources: [_flags & {data: v2: "off"}]
	expect: output: enabled: false
}
`), 0o600))
	suites, err := cuetest.Load(dir)
	require.NoError(t, err)
	ran := 0
	for _, s := range suites {
		require.NoError(t, s.Err)
		for i, o := range s.Evaluate(s.Cases, cuetest.RunOptions{}) {
			assert.Emptyf(t, o.Failures, "%s", s.Cases[i].Name)
			ran++
		}
	}
	assert.Equal(t, 2, ran)
}

// sourceCUE is a SourceDefinition object as the CUE file it was compiled
// from: its template's imports, its header, and the rest of its template.
func sourceCUE(t *testing.T, obj map[string]interface{}) string {
	t.Helper()
	tmpl, _, err := unstructured.NestedString(obj, "spec", "schematic", "cue", "template")
	require.NoError(t, err)
	var imports, body []string
	for _, l := range strings.Split(tmpl, "\n") {
		if strings.HasPrefix(l, "import ") && len(body) == 0 {
			imports = append(imports, l)
			continue
		}
		body = append(body, l)
	}
	name := obj["metadata"].(map[string]interface{})["name"].(string)
	return strings.Join(imports, "\n") + "\n\n\"" + name + "\": {type: \"source\", annotations: {}, labels: {}, description: \"\"}\n\ntemplate: {\n" +
		strings.Join(body, "\n") + "\n}\n"
}

func TestMain(m *testing.M) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	code := m.Run()
	_ = cuetest.StopExecCluster()
	os.Exit(code)
}
