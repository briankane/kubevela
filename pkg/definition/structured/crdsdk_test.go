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

package structured_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/parser"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/kubeschema"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// A CRD's kinds get types in each language, which a definition builds
// typed; a misspelt field fails the build.
func TestCRDSDK(t *testing.T) {
	crd, err := os.ReadFile("testdata/crds/widget.yaml")
	require.NoError(t, err)

	// The widget each language's definition publishes, as CUE.
	want := []string{`apiVersion: "example.com/v1"`, `kind: "Widget"`, `name: "w"`, `size: 3`, `mode: "fast"`, `port: 80`,
		`out: kube.#Apply & {`, `ready: out.$returns.value.status.ready`}
	check := func(t *testing.T, doc []byte) {
		src, err := structured.FromJSON(doc)
		require.NoError(t, err, string(doc))
		for _, w := range want {
			require.Contains(t, src, w)
		}
		_, err = parser.ParseFile("-", src)
		require.NoError(t, err)
	}

	t.Run("go", func(t *testing.T) {
		_, code, err := structured.GenerateCRDSDK("go", crd, "", structured.PackageSDK{GoPackage: "widgets"})
		require.NoError(t, err)
		dir, err := os.MkdirTemp(".", "zz-crdsdk-")
		require.NoError(t, err)
		defer os.RemoveAll(dir)
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "widgets"), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "widgets", "widgets_gen.go"), []byte(code), 0o600))
		mod := "github.com/oam-dev/kubevela/pkg/definition/structured/" + filepath.Base(dir) + "/widgets"
		use := func(size string) string {
			return `package main

import (
	"fmt"

	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"` + mod + `"
)

func main() {
	w := widgets.NewWidget(widgets.Widget{
		Metadata: sdk.ObjectMeta{Name: sdk.V("w")},
		Spec: widgets.WidgetSpec{` + size + `: sdk.V(3), Mode: sdk.V("fast"), Ports: sdk.V([]widgets.WidgetSpecPorts{{Port: sdk.V(80)}})},
	})
	apply := sdk.KubeApplyOf(widgets.WidgetAt)
	out := apply.Result("out")
	doc, err := sdk.Define(sdk.Def{Kind: "workflow-step", Name: "w", Imports: []string{"vela/kube"}, Spec: sdk.Obj{{"description", "A widget"}, {"run", sdk.Obj{
		{"widget", w},
		{out, sdk.Call(apply, sdk.KubeApplyParamsOf[widgets.Widget]{Value: w})},
		{"ready", out.Returns().Value().Status().Ready()},
	}}}})
	if err != nil {
		panic(err)
	}
	fmt.Print(string(doc))
}
`
		}
		main := filepath.Join(dir, "use", "main.go")
		require.NoError(t, os.MkdirAll(filepath.Dir(main), 0o750))
		require.NoError(t, os.WriteFile(main, []byte(use("Size")), 0o600))
		doc, err := exec.Command("go", "run", "./"+filepath.Join(dir, "use")).Output()
		require.NoError(t, err, stderrOf(err))
		check(t, doc)

		require.NoError(t, os.WriteFile(main, []byte(use("Sise")), 0o600))
		out, err := exec.Command("go", "build", "-o", os.DevNull, "./"+filepath.Join(dir, "use")).CombinedOutput()
		require.Error(t, err)
		require.Contains(t, string(out), "unknown field Sise")
	})

	t.Run("typescript", func(t *testing.T) {
		tsc := os.Getenv("TSC")
		if tsc == "" {
			tsc = "../../../../../vela-vscode/node_modules/typescript/bin/tsc"
		}
		node, err := exec.LookPath("node")
		if _, statErr := os.Stat(tsc); err != nil || statErr != nil {
			t.Skip("no node or TypeScript compiler (set TSC)")
		}
		_, code, err := structured.GenerateCRDSDK("ts", crd, "", structured.PackageSDK{TSImport: "../ts"})
		require.NoError(t, err)
		dir, err := os.MkdirTemp("../sdk", "zz-crdsdk-")
		require.NoError(t, err)
		defer os.RemoveAll(dir)
		outDir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "widgets.ts"), []byte(code), 0o600))
		use := func(spec string) string {
			return `import { call, define } from "../ts/typed";
import { kube } from "../ts/providers";
import { newWidget, Widget } from "./widgets";

const w = newWidget({ metadata: { name: "w" }, spec: { ` + spec + ` } });
const apply = kube.Apply.of<Widget>();
const out = apply.result("out");
console.log(define({
	kind: "workflow-step",
	name: "w",
	imports: ["vela/kube"],
	spec: { description: "A widget", run: { widget: w, [out]: call(apply, { value: w }), ready: out.returns().value.status.ready } },
}));
`
		}
		compile := func(spec string) ([]byte, error) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "use.ts"), []byte(use(spec)), 0o600))
			return exec.Command(node, tsc, "--strict", "--target", "es2019", "--module", "commonjs", "--outDir", outDir,
				filepath.Join(dir, "use.ts")).CombinedOutput()
		}
		out, err := compile(`sise: 3, mode: "fast"`)
		require.Error(t, err)
		require.Contains(t, string(out), "'sise' does not exist")
		out, err = compile(`size: 3, mode: "slow"`)
		require.Error(t, err)
		require.Contains(t, string(out), `"slow"`)
		out, err = compile(`size: 3, mode: "fast", ports: [{ port: 80 }]`)
		require.NoError(t, err, string(out))
		var js string
		require.NoError(t, filepath.WalkDir(outDir, func(p string, _ fs.DirEntry, _ error) error {
			if filepath.Base(p) == "use.js" {
				js = p
			}
			return nil
		}))
		doc, err := exec.Command(node, js).Output()
		require.NoError(t, err, stderrOf(err))
		check(t, doc)
	})

	t.Run("kotlin", func(t *testing.T) {
		kotlinc, err := exec.LookPath("kotlinc")
		if err != nil {
			t.Skip("no kotlinc")
		}
		_, code, err := structured.GenerateCRDSDK("kt", crd, "", structured.PackageSDK{KtPackage: "com.example.widgets"})
		require.NoError(t, err)
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "Widgets.kt"), []byte(code), 0o600))
		use := func(size string) string {
			return `import com.example.widgets.*
import io.kubevela.definitions.*
import io.kubevela.definitions.k8s.*
import io.kubevela.definitions.providers.*

fun main() {
	val w = newWidget(
		metadata = ObjectMeta(name = v("w")),
		spec = WidgetSpec(` + size + ` = v(3L), mode = v("fast"), ports = v(listOf(WidgetSpecPorts(port = v(80L))))),
	)
	val apply = KubeApply.of(::WidgetRef)
	val out = apply.result("out")
	println(define(kind = "workflow-step", name = "w", imports = listOf("vela/kube"), spec = obj("description" to "A widget", "run" to obj(
		"widget" to w,
		out to call(apply, KubeApplyParamsOf(value = w)),
		"ready" to out.returns().value.status.ready,
	))))
}
`
		}
		var srcs []string
		require.NoError(t, filepath.WalkDir("../sdk/kotlin/src", func(p string, _ fs.DirEntry, err error) error {
			if strings.HasSuffix(p, "Define.kt") || strings.HasSuffix(p, "K8s.kt") || p == "../sdk/kotlin/src/io/kubevela/definitions/providers/Providers.kt" {
				srcs = append(srcs, p)
			}
			return err
		}))
		jar := filepath.Join(dir, "use.jar")
		compile := func(size string) ([]byte, error) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "Use.kt"), []byte(use(size)), 0o600))
			args := append(srcs, filepath.Join(dir, "Widgets.kt"), filepath.Join(dir, "Use.kt"), "-nowarn", "-include-runtime", "-d", jar)
			return exec.Command(kotlinc, args...).CombinedOutput()
		}
		out, err := compile("sise")
		require.Error(t, err)
		require.Contains(t, string(out), "no parameter with name 'sise' found")
		out, err = compile("size")
		require.NoError(t, err, string(out))
		java := "java"
		if home := os.Getenv("JAVA_HOME"); home != "" {
			java = filepath.Join(home, "bin", "java")
		}
		doc, err := exec.Command(java, "-cp", jar, "UseKt").Output()
		require.NoError(t, err, stderrOf(err))
		check(t, doc)
	})

	t.Run("rust", func(t *testing.T) {
		cargo, err := exec.LookPath("cargo")
		if err != nil {
			t.Skip("no cargo")
		}
		_, code, err := structured.GenerateCRDSDK("rs", crd, "", structured.PackageSDK{})
		require.NoError(t, err)
		sdkRs, err := filepath.Abs("../sdk/rust")
		require.NoError(t, err)
		dir := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte(`[package]
name = "widget"
version = "0.1.0"
edition = "2024"

[dependencies]
vela-definitions = { path = `+strconv.Quote(sdkRs)+` }
`), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "widgets.rs"), []byte(code), 0o600))
		use := func(size string) string {
			return `mod widgets;

use widgets::*;
use vela_definitions::*;
use vela_definitions::k8s::ObjectMeta;
use vela_definitions::providers::*;

fn widget() -> Widget {
	new_widget(Widget {
		metadata: ObjectMeta { name: "w".into(), ..Default::default() }.into(),
		spec: WidgetSpec {
			` + size + `: 3.into(),
			mode: "fast".into(),
			ports: as_val(arr![WidgetSpecPorts { port: 80.into(), ..Default::default() }]),
			..Default::default()
		}.into(),
		..Default::default()
	})
}

fn main() {
	let apply = KUBE_APPLY.of(WidgetRef);
	let out = apply.result("out");
	println!("{}", Def {
		kind: "workflow-step",
		name: "w",
		imports: vec!["vela/kube"],
		spec: obj! {"description" => "A widget", "run" => obj! {
			"widget" => widget(),
			out.clone() => call(apply, KubeApplyParamsOf { value: widget().into(), ..Default::default() }),
			"ready" => out.returns().value().status().ready(),
		}},
		..Default::default()
	}.publish());
}
`
		}
		run := func(size string) ([]byte, []byte, error) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "main.rs"), []byte(use(size)), 0o600))
			cmd := exec.Command(cargo, "run", "-q", "--manifest-path", filepath.Join(dir, "Cargo.toml"))
			cmd.Env = append(os.Environ(), "CARGO_TARGET_DIR="+filepath.Join(dir, "target"))
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			return out, stderr.Bytes(), err
		}
		_, stderr, err := run("sise")
		require.Error(t, err)
		require.Contains(t, string(stderr), "has no field named `sise`")
		doc, stderr, err := run("size")
		require.NoError(t, err, string(stderr))
		check(t, doc)
	})

	t.Run("python", func(t *testing.T) {
		python, err := exec.LookPath("python3")
		if err != nil {
			t.Skip("no python3")
		}
		_, code, err := structured.GenerateCRDSDK("py", crd, "", structured.PackageSDK{})
		require.NoError(t, err)
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "widgets.py"), []byte(code), 0o600))
		use := func(size string) string {
			return `from vela_definitions.define import call, define
from vela_definitions.k8s import ObjectMeta
from vela_definitions.providers import KubeApply, KubeApplyParamsOf
from widgets import Widget, WidgetRef, WidgetSpec, WidgetSpecPorts, new_widget

w = new_widget(Widget(metadata=ObjectMeta(name="w"), spec=WidgetSpec(` + size + `=3, mode="fast", ports=[WidgetSpecPorts(port=80)])))
apply = KubeApply.of(WidgetRef)
out = apply.result("out")
print(define("workflow-step", "w", {"description": "A widget", "run": {
    "widget": w,
    out: call(apply, KubeApplyParamsOf(value=w)),
    "ready": out.returns().value.status.ready,
}}, imports=["vela/kube"]))
`
		}
		sdkPy, err := filepath.Abs("../sdk/python")
		require.NoError(t, err)
		env := append(os.Environ(), "PYTHONPATH="+sdkPy+string(os.PathListSeparator)+dir)
		require.NoError(t, os.WriteFile(filepath.Join(dir, "use.py"), []byte(use("size")), 0o600))
		cmd := exec.Command(python, filepath.Join(dir, "use.py"))
		cmd.Env = env
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		doc, err := cmd.Output()
		require.NoError(t, err, stderr.String())
		check(t, doc)

		// A misspelt field is refused when the widget is built.
		require.NoError(t, os.WriteFile(filepath.Join(dir, "use.py"), []byte(use("sise")), 0o600))
		cmd = exec.Command(python, filepath.Join(dir, "use.py"))
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		require.Error(t, err)
		require.Contains(t, string(out), "unexpected keyword argument 'sise'")
	})

	t.Run("cue", func(t *testing.T) {
		_, code, err := structured.GenerateCRDSDK("cue", crd, "", structured.PackageSDK{})
		require.NoError(t, err)
		require.Contains(t, code, "package example\n")
		// vela/k8s inlined: its definitions and the generated ones in one file.
		k8s := strings.SplitN(kubeschema.Source, "\n", 2)
		body := code[strings.Index(code, `import "vela/k8s"`)+len(`import "vela/k8s"`):]
		src := strings.ReplaceAll(body, "k8s.#", "#") + "\n" + strings.Replace(k8s[0]+"\n"+k8s[1], "package k8s", "", 1)
		ctx := cuecontext.New()
		v := ctx.CompileString(src)
		require.NoError(t, v.Err())
		widget := func(spec string) error {
			w := ctx.CompileString(fmt.Sprintf(`{apiVersion: "example.com/v1", kind: "Widget", metadata: name: "w", spec: {%s}}`, spec))
			return v.LookupPath(cue.ParsePath("#Widget")).Unify(w).Validate(cue.Concrete(true))
		}
		require.NoError(t, widget(`size: 3, mode: "fast", ports: [{port: 80}], extra: anything: 1`))
		require.ErrorContains(t, widget(`sise: 3`), "sise")
		require.Error(t, widget(`size: 3, mode: "slow"`))
		require.Error(t, widget(`mode: "fast"`), "size is required")
	})
}
