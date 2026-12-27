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

package appfile_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

const shippedDefs = "../../vela-templates/definitions/internal/"

// legacyDefinition applies a shipped CUE definition the way vela def apply does.
func legacyDefinition(t *testing.T, file string, into client.Object) client.Object {
	src, err := os.ReadFile(shippedDefs + file)
	require.NoError(t, err)
	def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.NoError(t, def.FromCUEString(string(src), nil))
	require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(def.Object, into))
	into.SetNamespace(oam.SystemDefinitionNamespace)
	return into
}

// v2DefinitionFile reads one port file as a Definition.
func v2DefinitionFile(t *testing.T, file, name string) *v2alpha1.Definition {
	src, err := os.ReadFile(file)
	require.NoError(t, err)
	defs, ok, err := structured.Split(string(src))
	require.NoError(t, err)
	require.True(t, ok)
	return readDefinition(t, defs[name], name)
}

func readDefinition(t *testing.T, src, name string) *v2alpha1.Definition {
	spec, ok, err := structured.Read(src, func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	return &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: oam.SystemDefinitionNamespace}, Spec: *spec}
}

// v2Definition reads a port directory and stores one definition as data.
func v2Definition(t *testing.T, dir, name string) *v2alpha1.Definition {
	defs, err := structured.LoadDir(dir)
	require.NoError(t, err)
	spec, ok, err := structured.Read(defs[name], func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	return &v2alpha1.Definition{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: oam.SystemDefinitionNamespace},
		Spec:       *spec,
	}
}

func render(t *testing.T, objs ...client.Object) (*appfile.Appfile, []map[string]any) {
	return renderApp(t, `{
		"apiVersion": "core.oam.dev/v1beta1", "kind": "Application",
		"metadata": {"name": "shop", "namespace": "default"},
		"spec": {"components": [{
			"name": "web", "type": "webservice",
			"properties": {
				"image": "nginx:1.27", "cpu": "500m", "memory": "256Mi",
				"ports": [{"port": 80, "expose": true}, {"port": 9090}],
				"env": [{"name": "MODE", "value": "prod"}],
				"readinessProbe": {"httpGet": {"path": "/ready", "port": 80}}
			},
			"traits": [{"type": "scaler", "properties": {"replicas": 3}}]
		}]}}`, objs...)
}

func renderApp(t *testing.T, appJSON string, objs ...client.Object) (*appfile.Appfile, []map[string]any) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build()

	app := &v1beta1.Application{}
	require.NoError(t, json.Unmarshal([]byte(appJSON), app))
	af, err := appfile.NewApplicationParser(cli).GenerateAppFile(context.Background(), app)
	require.NoError(t, err)
	manifests, err := af.GenerateComponentManifests()
	require.NoError(t, err)
	var out []map[string]any
	for _, m := range manifests {
		out = append(out, m.ComponentOutput.Object)
		for _, o := range m.ComponentOutputsAndTraits {
			out = append(out, o.Object)
		}
	}
	return af, out
}

// A Definitions 2.0 component renders exactly as its legacy twin through the
// Application pipeline, with a legacy trait patching it, and reports the same
// health.
func TestDefinitionsV2RenderLikeLegacy(t *testing.T) {
	scaler := legacyDefinition(t, "trait/scaler.cue", &v1beta1.TraitDefinition{})
	legacyAF, legacy := render(t, legacyDefinition(t, "component/webservice.cue", &v1beta1.ComponentDefinition{}), scaler)
	v2AF, v2 := render(t, v2Definition(t, "../definition/structured/testdata/shipped/workloads", "webservice"), scaler)

	require.Equal(t, legacy, v2, "rendered resources")
	for _, o := range v2 {
		t.Logf("rendered %s %s", o["kind"], o["metadata"].(map[string]any)["name"])
	}
	require.EqualValues(t, 3, v2[0]["spec"].(map[string]any)["replicas"], "the legacy scaler trait patched the 2.0 workload")
	require.NotNil(t, v2AF.ParsedComponents[0].FullTemplate.Definition, "rendered by the 2.0 engine")

	for name, ready := range map[string]int{"healthy": 3, "rolling": 1} {
		t.Run("status when "+name, func(t *testing.T) {
			live := func() map[string]any {
				return map[string]any{
					"name": "web", "namespace": "default", "appName": "shop",
					"output": map[string]any{
						"apiVersion": "apps/v1", "kind": "Deployment",
						"metadata": map[string]any{"generation": 2, "annotations": map[string]any{}},
						"spec":     map[string]any{"replicas": 3},
						"status": map[string]any{"observedGeneration": 2, "replicas": 3,
							"readyReplicas": ready, "updatedReplicas": ready},
					},
					"outputs": map[string]any{},
				}
			}
			want, err := legacyAF.ParsedComponents[0].EvalStatus(live())
			require.NoError(t, err)
			got, err := v2AF.ParsedComponents[0].EvalStatus(live())
			require.NoError(t, err)
			require.Equal(t, want.Healthy, got.Healthy)
			require.Equal(t, want.Message, got.Message)
			t.Logf("healthy=%v message=%q", got.Healthy, got.Message)
		})
	}
}

// A component with no outputs renders, and a legacy trait can read it.
func TestDefinitionsV2WithoutOutputs(t *testing.T) {
	src := `import "vela/definition"
plain: definition.#Component & {
	description: "No outputs."
	params: image: {type: string, required: true}
	workload: resource: {apiVersion: "apps/v1", kind: "Deployment", spec: template: spec: containers: [{name: context.name, image: params.image.value}]}
}`
	spec, ok, err := structured.Read(src, func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	d := &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Name: "webservice", Namespace: oam.SystemDefinitionNamespace}, Spec: *spec}
	_, out := render(t, d, legacyDefinition(t, "trait/scaler.cue", &v1beta1.TraitDefinition{}))
	require.EqualValues(t, 3, out[0]["spec"].(map[string]any)["replicas"])
}

// A Definitions 2.0 trait patches a 2.0 component exactly as the legacy pair.
func TestDefinitionsV2Trait(t *testing.T) {
	ports := "../definition/structured/testdata/shipped/"
	_, legacy := render(t,
		legacyDefinition(t, "component/webservice.cue", &v1beta1.ComponentDefinition{}),
		legacyDefinition(t, "trait/scaler.cue", &v1beta1.TraitDefinition{}))
	af, v2 := render(t,
		v2Definition(t, ports+"workloads", "webservice"),
		v2DefinitionFile(t, ports+"scaler.cue", "scaler"))
	require.Equal(t, legacy, v2)
	require.EqualValues(t, 3, v2[0]["spec"].(map[string]any)["replicas"])
	require.NotNil(t, af.ParsedComponents[0].Traits[0].FullTemplate.Definition, "the trait rendered by the 2.0 engine")
}

// A pod-disruptive Definitions 2.0 trait with an output stamps the pod
// template with the restart hash, and is handed the workload's reference
// where it asks, as its legacy twin is.
func TestDefinitionsV2PodDisruptiveTrait(t *testing.T) {
	src := `"settings": {
	type: "trait"
	attributes: {
		podDisruptive:   true
		workloadRefPath: "spec.workloadRef"
	}
}
template: {
	outputs: settings: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: name: context.name + "-settings"
		data: mode:     parameter.mode
	}
	parameter: mode: string
}
`
	legacyTrait := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.NoError(t, legacyTrait.FromCUEString(src, nil))
	td := &v1beta1.TraitDefinition{}
	require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(legacyTrait.Object, td))
	td.SetNamespace(oam.SystemDefinitionNamespace)
	v2src, err := structured.FromLegacy(src)
	require.NoError(t, err)
	app := `{
		"apiVersion": "core.oam.dev/v1beta1", "kind": "Application",
		"metadata": {"name": "shop", "namespace": "default"},
		"spec": {"components": [{
			"name": "web", "type": "webservice",
			"properties": {"image": "nginx:1.27"},
			"traits": [{"type": "settings", "properties": {"mode": "prod"}}]
		}]}}`
	web := legacyDefinition(t, "component/webservice.cue", &v1beta1.ComponentDefinition{})
	_, legacy := renderApp(t, app, web, td)
	af, v2 := renderApp(t, app, web, readDefinition(t, v2src, "settings"))
	require.NotNil(t, af.ParsedComponents[0].Traits[0].FullTemplate.Definition, "the trait rendered by the 2.0 engine")
	hash, _, _ := unstructured.NestedString(legacy[0], "spec", "template", "metadata", "annotations", "app.oam.dev/trait-restart-hash-settings")
	require.NotEmpty(t, hash, "the legacy trait stamps the pod template")
	ref, _, _ := unstructured.NestedString(legacy[1], "spec", "workloadRef", "name")
	require.Equal(t, "web", ref, "the legacy trait is handed the workload")
	require.Equal(t, legacy, v2)
}

// webParams are web-service's parameters, typed.
type webParams struct {
	Image    sdk.Param[string]
	Port     sdk.Param[int]
	Probe    sdk.Param[sdk.HTTPGet]
	Replicas sdk.Param[int]
}

// goWebService is web-service written in typed Go: no CUE. The workload is a
// generated Deployment mirror and status reads it through DeploymentRef.
func goWebService(t *testing.T) []byte {
	return goWebServiceNamed(t, "web-service")
}

func goWebServiceNamed(t *testing.T, name string) []byte {
	p := &webParams{
		Image:    sdk.String().Describe("Image to run"),
		Port:     sdk.Int().Min(1).Max(65535).Default(8080).Describe("Port to serve on"),
		Probe:    sdk.Of(sdk.HTTPGetType).Optional().Describe("Readiness probe"),
		Replicas: sdk.Int().Default(1).Optional().Describe("Pods to run"),
	}
	doc, err := sdk.PublishComponent(sdk.ComponentDef[webParams, sdk.Deployment, sdk.DeploymentRef]{
		Name:        name,
		Description: "A web app.",
		Params:      p,
		Workload: func(p *webParams, ctx sdk.ComponentContextRef) sdk.Deployment {
			labels := sdk.Map[string]{"app.oam.dev/component": ctx.Name()}
			return sdk.Deployment{
				ApiVersion: sdk.V("apps/v1"),
				Kind:       sdk.V("Deployment"),
				Spec: sdk.DeploymentSpec{
					Replicas: p.Replicas.Ref(),
					Selector: sdk.LabelSelector{MatchLabels: labels},
					Template: sdk.PodTemplateSpec{
						Metadata: sdk.ObjectMeta{Labels: labels},
						Spec: sdk.PodSpec{Containers: sdk.List[sdk.Container]{sdk.Container{
							Name:  ctx.Name(),
							Image: p.Image.Ref(),
							Ports: sdk.List[sdk.ContainerPort]{sdk.ContainerPort{ContainerPort: p.Port.Ref()}},
							// The built-in HTTPGet placed where Kubernetes takes its own.
							ReadinessProbe: sdk.When[sdk.Probe](p.Probe.Ref().IsSet(),
								sdk.Probe{HttpGet: sdk.Cast[sdk.HTTPGetAction](p.Probe.Ref())}),
						}}},
					},
				},
			}
		},
		At: sdk.DeploymentAt,
		Status: func(out sdk.DeploymentRef, _ sdk.ComponentContextRef) sdk.Status {
			ready := out.Status().ReadyReplicas().Default(sdk.V(0))
			return sdk.Status{Healthy: sdk.Gt(ready, sdk.V(0)), Message: sdk.Fmt("Ready: %v", ready)}
		},
	})
	require.NoError(t, err)
	return doc
}

// tsc and node are the TypeScript compiler and Node, or empty when absent
// (TSC names a compiler).
func tsToolchain() (tsc, node string) {
	tsc = os.Getenv("TSC")
	if tsc == "" {
		tsc = "../../../../vela-vscode/node_modules/typescript/bin/tsc"
	}
	node, err := exec.LookPath("node")
	if _, statErr := os.Stat(tsc); err != nil || statErr != nil {
		return "", ""
	}
	return tsc, node
}

// tsDocument compiles a TypeScript definition with the SDK and runs it for
// the document it publishes; nil without a toolchain.
func tsDocument(t *testing.T, file string) []byte {
	tsc, node := tsToolchain()
	if tsc == "" {
		t.Log("no node or TypeScript compiler (set TSC): TypeScript not checked")
		return nil
	}
	out := t.TempDir()
	bs, err := exec.Command(node, tsc, "--strict", "--target", "es2020", "--module", "commonjs", "--outDir", out, file).CombinedOutput()
	require.NoError(t, err, string(bs))
	js := ""
	base := strings.TrimSuffix(filepath.Base(file), ".ts") + ".js"
	require.NoError(t, filepath.WalkDir(out, func(p string, _ fs.DirEntry, _ error) error {
		if filepath.Base(p) == base {
			js = p
		}
		return nil
	}))
	doc, err := exec.Command(node, js).Output()
	require.NoError(t, err)
	return doc
}

// pyDocument runs a Python definition with the Python SDK for the document it
// publishes; nil without python3.
func pyDocument(t *testing.T, script string, args ...string) []byte {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Log("no python3: Python not checked")
		return nil
	}
	cmd := exec.Command(python, append([]string{script}, args...)...)
	cmd.Dir = "../definition/sdk/python"
	cmd.Env = append(os.Environ(), "PYTHONPATH=.")
	out, err := cmd.Output()
	require.NoError(t, err)
	return out
}

// ktDocument compiles the Kotlin SDK with a Kotlin definition and runs its
// main class for the document it publishes; nil without kotlinc.
func ktDocument(t *testing.T, file, main string) []byte {
	kotlinc, err := exec.LookPath("kotlinc")
	if err != nil {
		t.Log("no kotlinc: Kotlin not checked")
		return nil
	}
	java := "java"
	if home := os.Getenv("JAVA_HOME"); home != "" {
		java = filepath.Join(home, "bin", "java")
	}
	sdk := "../definition/sdk/kotlin"
	var srcs []string
	require.NoError(t, filepath.WalkDir(filepath.Join(sdk, "src"), func(p string, _ fs.DirEntry, err error) error {
		if strings.HasSuffix(p, ".kt") {
			srcs = append(srcs, p)
		}
		return err
	}))
	jar := filepath.Join(t.TempDir(), "def.jar")
	bs, err := exec.Command(kotlinc, append(srcs, filepath.Join(sdk, file), "-nowarn", "-include-runtime", "-d", jar)...).CombinedOutput()
	require.NoError(t, err, string(bs))
	out, err := exec.Command(java, "-cp", jar, main).Output()
	require.NoError(t, err)
	return out
}

// rsDocument runs an example of the Rust SDK for the document it publishes;
// nil without cargo.
func rsDocument(t *testing.T, example string) []byte {
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		t.Log("no cargo: Rust not checked")
		return nil
	}
	cmd := exec.Command(cargo, "run", "-q", "--manifest-path", "../definition/sdk/rust/Cargo.toml", "--example", example)
	cmd.Env = append(os.Environ(), "CARGO_TARGET_DIR="+t.TempDir())
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	require.NoError(t, err, stderr.String())
	return out
}

func tsWebService(t *testing.T) []byte { return tsDocument(t, "testdata/v2/web/web.ts") }

func fromDocument(t *testing.T, doc []byte) *v2alpha1.Definition {
	src, err := structured.FromJSON(doc)
	require.NoError(t, err)
	return readDefinition(t, src, "web-service")
}

// The same definition written in CUE, Go, TypeScript, Python, Kotlin and Rust renders identically,
// with a legacy trait, and reports the same health.
func TestDefinitionsV2InEveryLanguage(t *testing.T) {
	app := `{"apiVersion": "core.oam.dev/v1beta1", "kind": "Application",
		"metadata": {"name": "shop", "namespace": "default"},
		"spec": {"components": [{"name": "web", "type": "web-service",
			"properties": {"image": "nginx:1.27", "probe": {"path": "/healthz", "port": 8080}},
			"traits": [{"type": "scaler", "properties": {"replicas": 3}}]}]}}`
	scaler := legacyDefinition(t, "trait/scaler.cue", &v1beta1.TraitDefinition{})
	written := map[string]*v2alpha1.Definition{
		"cue": v2Definition(t, "testdata/v2/web", "web-service"),
		"go":  fromDocument(t, goWebService(t)),
	}
	if d := os.Getenv("DUMP"); d != "" {
		require.NoError(t, os.WriteFile(filepath.Join(d, "web-service-go.json"), goWebServiceNamed(t, "web-service-go"), 0o600))
	}
	if doc := tsWebService(t); doc != nil {
		written["typescript"] = fromDocument(t, doc)
	}
	if doc := pyDocument(t, "examples/web_service.py"); doc != nil {
		written["python"] = fromDocument(t, doc)
	}
	if doc := ktDocument(t, "examples/WebService.kt", "examples.WebServiceKt"); doc != nil {
		written["kotlin"] = fromDocument(t, doc)
	}
	if doc := rsDocument(t, "web_service"); doc != nil {
		written["rust"] = fromDocument(t, doc)
	}
	cueAF, want := renderApp(t, app, written["cue"], scaler)
	live := map[string]any{"name": "web", "output": map[string]any{"status": map[string]any{"readyReplicas": 2}}, "outputs": map[string]any{}}
	wantStatus, err := cueAF.ParsedComponents[0].EvalStatus(live)
	require.NoError(t, err)
	require.Equal(t, "Ready: 2", wantStatus.Message)
	for lang, d := range written {
		t.Run(lang, func(t *testing.T) {
			af, got := renderApp(t, app, d, scaler)
			require.Equal(t, want, got)
			st, err := af.ParsedComponents[0].EvalStatus(live)
			require.NoError(t, err)
			require.Equal(t, wantStatus, st)
			hj, _ := json.Marshal(d.Spec.Params)
			t.Logf("%s params: %s", lang, hj)
		})
	}
}

// A fully typed TypeScript definition, with no CUE in it, renders as its CUE
// twin; and the mistakes the types are there to catch do not compile.
func TestDefinitionsV2Typed(t *testing.T) {
	tsc, node := tsToolchain()
	if tsc == "" {
		t.Skip("no node or TypeScript compiler (set TSC)")
	}
	// Every line marked @ts-expect-error must be an error, or tsc fails.
	bs, err := exec.Command(node, tsc, "--noEmit", "--strict", "--target", "es2020", "--module", "commonjs", "testdata/v2/web/mistakes.ts").CombinedOutput()
	require.NoError(t, err, "a mistake compiled:\n%s", bs)

	doc := tsDocument(t, "testdata/v2/web/web-typed.ts")
	t.Logf("published: %s", doc)
	app := `{"apiVersion": "core.oam.dev/v1beta1", "kind": "Application",
		"metadata": {"name": "shop", "namespace": "default"},
		"spec": {"components": [{"name": "web", "type": "web-service",
			"properties": {"image": "nginx:1.27", "probe": {"path": "/healthz", "port": 8080}},
			"traits": [{"type": "scaler", "properties": {"replicas": 3}}]}]}}`
	scaler := legacyDefinition(t, "trait/scaler.cue", &v1beta1.TraitDefinition{})
	cueAF, want := renderApp(t, app, v2Definition(t, "testdata/v2/web", "web-service"), scaler)
	af, got := renderApp(t, app, fromDocument(t, doc), scaler)
	require.Equal(t, want, got)
	for _, ready := range []int{0, 2} {
		live := map[string]any{"name": "web", "output": map[string]any{"status": map[string]any{"readyReplicas": ready}}, "outputs": map[string]any{}}
		wantStatus, err := cueAF.ParsedComponents[0].EvalStatus(live)
		require.NoError(t, err)
		gotStatus, err := af.ParsedComponents[0].EvalStatus(live)
		require.NoError(t, err)
		require.Equal(t, wantStatus, gotStatus)
	}
}
