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
	"regexp"
	"strconv"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/parser"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/kubeschema"
	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// crdLangs are the SDKs a CRD's types are generated and built in.
var crdLangs = []string{"go", "ts", "kt", "rs", "py"}

// crdGen is the types of the CRDs in file, in lang. Go's are package
// widgets, Kotlin's package com.example.gen; TypeScript imports the SDK
// from beside it.
func crdGen(t *testing.T, lang, file string) string {
	src, err := os.ReadFile(file)
	require.NoError(t, err)
	_, code, err := structured.GenerateCRDSDK(lang, src, "", structured.PackageSDK{GoPackage: "gen", KtPackage: "com.example.gen", TSImport: "../ts"})
	require.NoError(t, err)
	return code
}

var goPackageRE = regexp.MustCompile(`(?m)^package (\w+)$`)

// crdRun builds use, a program in lang that imports the generated code as
// gen (Go: MODULE/gen; Rust: the module types, as gen is a keyword), runs it, and is what it prints; out is the build's
// or the run's errors. A language whose toolchain is missing is skipped.
func crdRun(t *testing.T, lang, code, use string) (doc []byte, out string, err error) {
	t.Helper()
	switch lang {
	case "go":
		dir, err := os.MkdirTemp(".", "zz-crdsdk-")
		require.NoError(t, err)
		t.Cleanup(func() { os.RemoveAll(dir) })
		pkg := goPackageRE.FindStringSubmatch(code)[1]
		require.NoError(t, os.MkdirAll(filepath.Join(dir, pkg), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, pkg, "gen.go"), []byte(code), 0o600))
		mod := "github.com/oam-dev/kubevela/pkg/definition/structured/" + filepath.Base(dir)
		main := filepath.Join(dir, "use", "main.go")
		require.NoError(t, os.MkdirAll(filepath.Dir(main), 0o750))
		require.NoError(t, os.WriteFile(main, []byte(strings.ReplaceAll(use, "MODULE", mod)), 0o600))
		cmd := exec.Command("go", "run", "./"+filepath.Join(dir, "use"))
		return runCmd(cmd)
	case "ts":
		tsc := os.Getenv("TSC")
		if tsc == "" {
			tsc = "../../../../../vela-vscode/node_modules/typescript/bin/tsc"
		}
		node, lookErr := exec.LookPath("node")
		if _, statErr := os.Stat(tsc); lookErr != nil || statErr != nil {
			t.Skip("no node or TypeScript compiler (set TSC)")
		}
		dir, err := os.MkdirTemp("../sdk", "zz-crdsdk-")
		require.NoError(t, err)
		t.Cleanup(func() { os.RemoveAll(dir) })
		outDir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "gen.ts"), []byte(code), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "use.ts"), []byte(use), 0o600))
		b, err := exec.Command(node, tsc, "--strict", "--target", "es2019", "--module", "commonjs", "--outDir", outDir, filepath.Join(dir, "use.ts")).CombinedOutput()
		if err != nil {
			return nil, string(b), err
		}
		var js string
		require.NoError(t, filepath.WalkDir(outDir, func(p string, _ fs.DirEntry, _ error) error {
			if filepath.Base(p) == "use.js" {
				js = p
			}
			return nil
		}))
		return runCmd(exec.Command(node, js))
	case "kt":
		kotlinc, err := exec.LookPath("kotlinc")
		if err != nil {
			t.Skip("no kotlinc")
		}
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "Gen.kt"), []byte(code), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "Use.kt"), []byte(use), 0o600))
		var srcs []string
		require.NoError(t, filepath.WalkDir("../sdk/kotlin/src", func(p string, _ fs.DirEntry, err error) error {
			if strings.HasSuffix(p, ".kt") {
				srcs = append(srcs, p)
			}
			return err
		}))
		jar := filepath.Join(dir, "use.jar")
		b, err := exec.Command(kotlinc, append(srcs, filepath.Join(dir, "Gen.kt"), filepath.Join(dir, "Use.kt"), "-nowarn", "-include-runtime", "-d", jar)...).CombinedOutput()
		if err != nil {
			return nil, string(b), err
		}
		java := "java"
		if home := os.Getenv("JAVA_HOME"); home != "" {
			java = filepath.Join(home, "bin", "java")
		}
		return runCmd(exec.Command(java, "-cp", jar, "UseKt"))
	case "rs":
		cargo, err := exec.LookPath("cargo")
		if err != nil {
			t.Skip("no cargo")
		}
		sdkRs, err := filepath.Abs("../sdk/rust")
		require.NoError(t, err)
		dir := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte(`[package]
name = "use"
version = "0.1.0"
edition = "2024"

[dependencies]
vela-definitions = { path = `+strconv.Quote(sdkRs)+` }
`), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "types.rs"), []byte(code), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "main.rs"), []byte(use), 0o600))
		cmd := exec.Command(cargo, "run", "-q", "--manifest-path", filepath.Join(dir, "Cargo.toml"))
		cmd.Env = append(os.Environ(), "CARGO_TARGET_DIR="+filepath.Join(dir, "target"))
		return runCmd(cmd)
	case "py":
		python, err := exec.LookPath("python3")
		if err != nil {
			t.Skip("no python3")
		}
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "gen.py"), []byte(code), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "use.py"), []byte(use), 0o600))
		sdkPy, err := filepath.Abs("../sdk/python")
		require.NoError(t, err)
		cmd := exec.Command(python, filepath.Join(dir, "use.py"))
		cmd.Env = append(os.Environ(), "PYTHONPATH="+sdkPy+string(os.PathListSeparator)+dir)
		return runCmd(cmd)
	}
	t.Fatalf("no runner for %s", lang)
	return nil, "", nil
}

// runCmd is cmd's output, and its errors.
func runCmd(cmd *exec.Cmd) ([]byte, string, error) {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	return out, stderr.String(), err
}

// cueOf is a published document as CUE.
func cueOf(t *testing.T, doc []byte) string {
	src, err := structured.FromJSON(doc)
	require.NoError(t, err, string(doc))
	_, err = parser.ParseFile("-", src)
	require.NoError(t, err)
	return src
}

// A CRD's kinds get types in each language, which a definition builds,
// applies and reads typed; a misspelt field fails the build.
func TestCRDSDK(t *testing.T) {
	want := []string{`apiVersion: "example.com/v1"`, `kind: "Widget"`, `name: "w"`, `size: 3`, `mode: "fast"`, `maxUnavailable: "25%"`, `port: 80`,
		`out: kube.#Apply & {`, `ready: out.$returns.value.status.ready`}
	// Each language's program, given the spelling of size, and the error
	// a misspelt one gives.
	uses := map[string]struct {
		use      func(size string) string
		misspelt string
	}{
		"go": {func(size string) string {
			return `package main

import (
	"fmt"

	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"MODULE/gen"
)

func main() {
	w := gen.NewWidget(gen.Widget{
		Metadata: sdk.ObjectMeta{Name: sdk.V("w")},
		Spec: gen.WidgetSpec{` + size + `: sdk.V(3), Mode: sdk.V("fast"), MaxUnavailable: sdk.IntOrStr("25%"), Ports: sdk.V([]gen.WidgetSpecPorts{{Port: sdk.V(80)}})},
	})
	apply := sdk.KubeApplyOf(gen.WidgetAt)
	out := apply.Result("out")
	doc, err := sdk.Define(sdk.Def{Kind: "workflow-step", Name: "w", Imports: []string{"vela/kube"}, Spec: sdk.Obj{{"description", "A widget"}, {"run", sdk.Obj{
		{"widget", w},
		{out, sdk.Call(apply, sdk.KubeApplyParamsOf[gen.Widget]{Value: w})},
		{"ready", out.Returns().Value().Status().Ready()},
	}}}})
	if err != nil {
		panic(err)
	}
	fmt.Print(string(doc))
}
`
		}, "unknown field Sise"},
		"ts": {func(size string) string {
			return `import { call, define } from "../ts/typed";
import { kube } from "../ts/providers";
import { newWidget, Widget } from "./gen";

const w = newWidget({ metadata: { name: "w" }, spec: { ` + size + `: 3, mode: "fast", maxUnavailable: "25%", ports: [{ port: 80 }] } });
const apply = kube.Apply.of<Widget>();
const out = apply.result("out");
console.log(define({
	kind: "workflow-step",
	name: "w",
	imports: ["vela/kube"],
	spec: { description: "A widget", run: { widget: w, [out]: call(apply, { value: w }), ready: out.returns().value.status.ready } },
}));
`
		}, "'sise' does not exist"},
		"kt": {func(size string) string {
			return `import com.example.gen.*
import io.kubevela.definitions.*
import io.kubevela.definitions.k8s.*
import io.kubevela.definitions.providers.*

fun main() {
	val w = newWidget(
		metadata = ObjectMeta(name = v("w")),
		spec = WidgetSpec(` + size + ` = v(3L), mode = v("fast"), maxUnavailable = intOrString("25%"), ports = v(listOf(WidgetSpecPorts(port = v(80L))))),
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
		}, "no parameter with name 'sise' found"},
		"rs": {func(size string) string {
			return `mod types;

use types::*;
use vela_definitions::*;
use vela_definitions::k8s::ObjectMeta;
use vela_definitions::providers::*;

fn widget() -> Widget {
	new_widget(Widget {
		metadata: ObjectMeta { name: "w".into(), ..Default::default() }.into(),
		spec: WidgetSpec {
			` + size + `: 3.into(),
			mode: "fast".into(),
			max_unavailable: "25%".into(),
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
		}, "has no field named `sise`"},
		"py": {func(size string) string {
			return `from vela_definitions.define import call, define
from vela_definitions.k8s import ObjectMeta
from vela_definitions.providers import KubeApply, KubeApplyParamsOf
from gen import Widget, WidgetRef, WidgetSpec, WidgetSpecPorts, new_widget

w = new_widget(Widget(metadata=ObjectMeta(name="w"), spec=WidgetSpec(` + size + `=3, mode="fast", maxUnavailable="25%", ports=[WidgetSpecPorts(port=80)])))
apply = KubeApply.of(WidgetRef)
out = apply.result("out")
print(define("workflow-step", "w", {"description": "A widget", "run": {
    "widget": w,
    out: call(apply, KubeApplyParamsOf(value=w)),
    "ready": out.returns().value.status.ready,
}}, imports=["vela/kube"]))
`
		}, "unexpected keyword argument 'sise'"},
	}
	for _, lang := range crdLangs {
		t.Run(lang, func(t *testing.T) {
			code := crdGen(t, lang, "testdata/crds/widget.yaml")
			u := uses[lang]
			doc, out, err := crdRun(t, lang, code, u.use(map[string]string{"go": "Size"}[lang]+map[bool]string{true: "size"}[lang != "go"]))
			require.NoError(t, err, out)
			src := cueOf(t, doc)
			for _, w := range want {
				require.Contains(t, src, w)
			}
			_, out, err = crdRun(t, lang, code, u.use(map[string]string{"go": "Sise"}[lang]+map[bool]string{true: "sise"}[lang != "go"]))
			require.Error(t, err)
			require.Contains(t, out, u.misspelt)
		})
	}
	t.Run("ts enum", func(t *testing.T) {
		code := crdGen(t, "ts", "testdata/crds/widget.yaml")
		_, out, err := crdRun(t, "ts", code, strings.Replace(uses["ts"].use("size"), `mode: "fast"`, `mode: "slow"`, 1))
		require.Error(t, err)
		require.Contains(t, out, `"slow"`)
	})

	t.Run("cue", func(t *testing.T) {
		_, code, err := structured.GenerateCRDSDK("cue", mustRead(t, "testdata/crds/widget.yaml"), "", structured.PackageSDK{})
		require.NoError(t, err)
		require.Contains(t, code, "package example\n")
		// vela/k8s inlined: its definitions and the generated ones in one file.
		body := code[strings.Index(code, `import "vela/k8s"`)+len(`import "vela/k8s"`):]
		src := strings.ReplaceAll(body, "k8s.#", "#") + "\n" + strings.Replace(kubeschema.Source, "package k8s", "", 1)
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

func mustRead(t *testing.T, file string) []byte {
	b, err := os.ReadFile(file)
	require.NoError(t, err)
	return b
}

// A trait adding cert-manager's Certificate, typed in each language from
// the real CRD, publishes the same document as one built untyped.
func TestCRDCertificate(t *testing.T) {
	ctx := sdk.Ctx()
	untyped, err := sdk.Define(sdk.Def{Kind: "trait", Name: "certificate", Spec: sdk.Obj{
		{"description", "A certificate for the component's host"},
		{"outputs", sdk.Obj{{"certificate", sdk.Obj{
			{"apiVersion", "cert-manager.io/v1"},
			{"kind", "Certificate"},
			{"metadata", sdk.Obj{{"name", sdk.Fmt("%v-tls", ctx.Get("name"))}}},
			{"spec", sdk.Obj{
				{"dnsNames", sdk.Arr{sdk.Fmt("%v.example.com", ctx.Get("name"))}},
				{"issuerRef", sdk.Obj{{"kind", "ClusterIssuer"}, {"name", "letsencrypt"}}},
				{"secretName", sdk.Fmt("%v-tls", ctx.Get("name"))},
			}},
		}}}},
	}})
	require.NoError(t, err)
	want := cueOf(t, untyped)

	uses := map[string]string{
		"go": `package main

import (
	"fmt"

	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"MODULE/gen"
)

func main() {
	ctx := sdk.Ctx()
	cert := gen.NewCertificate(gen.Certificate{
		Metadata: sdk.ObjectMeta{Name: sdk.As[string](sdk.Fmt("%v-tls", ctx.Get("name")))},
		Spec: gen.CertificateSpec{
			DnsNames:   sdk.As[[]string](sdk.Arr{sdk.Fmt("%v.example.com", ctx.Get("name"))}),
			IssuerRef:  gen.CertificateSpecIssuerRef{Kind: sdk.V("ClusterIssuer"), Name: sdk.V("letsencrypt")},
			SecretName: sdk.As[string](sdk.Fmt("%v-tls", ctx.Get("name"))),
		},
	})
	doc, err := sdk.Define(sdk.Def{Kind: "trait", Name: "certificate", Spec: sdk.Obj{
		{"description", "A certificate for the component's host"},
		{"outputs", sdk.Obj{{"certificate", cert}}},
	}})
	if err != nil {
		panic(err)
	}
	fmt.Print(string(doc))
}
`,
		"ts": `import { context, define, fmt } from "../ts/typed";
import { newCertificate } from "./gen";

const ctx = context();
const cert = newCertificate({
	metadata: { name: fmt` + "`${ctx.name}-tls`" + ` },
	spec: {
		dnsNames: [fmt` + "`${ctx.name}.example.com`" + `],
		issuerRef: { kind: "ClusterIssuer", name: "letsencrypt" },
		secretName: fmt` + "`${ctx.name}-tls`" + `,
	},
});
console.log(define({ kind: "trait", name: "certificate", spec: { description: "A certificate for the component's host", outputs: { certificate: cert } } }));
`,
		"kt": `import com.example.gen.*
import io.kubevela.definitions.*
import io.kubevela.definitions.k8s.*

fun main() {
	val cert = newCertificate(
		metadata = ObjectMeta(name = fmt("{}-tls", ctx["name"])),
		spec = CertificateSpec(
			dnsNames = v(listOf(fmt("{}.example.com", ctx["name"]))),
			issuerRef = CertificateSpecIssuerRef(kind = v("ClusterIssuer"), name = v("letsencrypt")),
			secretName = fmt("{}-tls", ctx["name"]),
		),
	)
	println(define(kind = "trait", name = "certificate", spec = obj("description" to "A certificate for the component's host", "outputs" to obj("certificate" to cert))))
}
`,
		"rs": `mod types;

use types::*;
use vela_definitions::*;
use vela_definitions::k8s::ObjectMeta;

fn main() {
	let cert = new_certificate(Certificate {
		metadata: ObjectMeta { name: fmt!("{}-tls", ctx().get("name")).into(), ..Default::default() }.into(),
		spec: CertificateSpec {
			dns_names: as_val(arr![fmt!("{}.example.com", ctx().get("name"))]),
			issuer_ref: CertificateSpecIssuerRef { kind: "ClusterIssuer".into(), name: "letsencrypt".into(), ..Default::default() }.into(),
			secret_name: fmt!("{}-tls", ctx().get("name")).into(),
			..Default::default()
		}.into(),
		..Default::default()
	});
	println!("{}", Def {
		kind: "trait",
		name: "certificate",
		spec: obj! {"description" => "A certificate for the component's host", "outputs" => obj! {"certificate" => cert}},
		..Default::default()
	}.publish());
}
`,
		"py": `from vela_definitions.core import fmt
from vela_definitions.define import context, define
from vela_definitions.k8s import ObjectMeta
from gen import Certificate, CertificateSpec, CertificateSpecIssuerRef, new_certificate

ctx = context()
cert = new_certificate(Certificate(
    metadata=ObjectMeta(name=fmt("{}-tls", ctx.name)),
    spec=CertificateSpec(
        dnsNames=[fmt("{}.example.com", ctx.name)],
        issuerRef=CertificateSpecIssuerRef(kind="ClusterIssuer", name="letsencrypt"),
        secretName=fmt("{}-tls", ctx.name),
    ),
))
print(define("trait", "certificate", {"description": "A certificate for the component's host", "outputs": {"certificate": cert}}))
`,
	}
	for _, lang := range crdLangs {
		t.Run(lang, func(t *testing.T) {
			doc, out, err := crdRun(t, lang, crdGen(t, lang, "testdata/crds/cert-manager-certificate.yaml"), uses[lang])
			require.NoError(t, err, out)
			require.Equal(t, want, cueOf(t, doc))
		})
	}
}
