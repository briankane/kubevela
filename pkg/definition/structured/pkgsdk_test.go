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
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"cuelang.org/go/cue/parser"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// A package from outside the codebase gets bindings in each language, which
// a definition calls with typed params; a wrong param name fails the build.
func TestPackageSDK(t *testing.T) {
	path, src, err := structured.ReadPackage("testdata/packages/naming.yaml", "")
	require.NoError(t, err)
	require.Equal(t, "acme.com/naming", path)

	// The call each language's definition publishes, as CUE.
	want := []string{`naming.#Name & {`, `app:  "shop"`, `kind: "database"`, `env:  "prod"`}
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
		code, err := structured.GeneratePackageSDK("go", path, src, structured.PackageSDK{})
		require.NoError(t, err)
		// Inside the module, so the generated package can import the SDK.
		dir, err := os.MkdirTemp(".", "zz-pkgsdk-")
		require.NoError(t, err)
		defer os.RemoveAll(dir)
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "naming"), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "naming", "naming_gen.go"), []byte(code), 0o600))
		mod := "github.com/oam-dev/kubevela/pkg/definition/structured/" + filepath.Base(dir) + "/naming"
		use := func(app string) string {
			return `package main

import (
	"fmt"

	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"` + mod + `"
)

func main() {
	doc, err := sdk.Define(sdk.Def{
		Kind: "workflow-step", Name: "reserve", Imports: []string{"acme.com/naming"},
		Spec: sdk.Obj{{"description", "Reserves a name"}, {"run", sdk.Obj{
			{"reserved", sdk.Call(naming.NamingName, naming.NamingNameParams{` + app + `: sdk.V("shop"), Kind: sdk.V("database"), Env: sdk.V("prod")})},
		}}},
	})
	if err != nil {
		panic(err)
	}
	fmt.Print(string(doc))
}
`
		}
		main := filepath.Join(dir, "use", "main.go")
		require.NoError(t, os.MkdirAll(filepath.Dir(main), 0o750))
		require.NoError(t, os.WriteFile(main, []byte(use("App")), 0o600))
		doc, err := exec.Command("go", "run", "./"+filepath.Join(dir, "use")).Output()
		require.NoError(t, err, stderrOf(err))
		check(t, doc)

		require.NoError(t, os.WriteFile(main, []byte(use("Ap")), 0o600))
		out, err := exec.Command("go", "build", "-o", os.DevNull, "./"+filepath.Join(dir, "use")).CombinedOutput()
		require.Error(t, err)
		require.Contains(t, string(out), "unknown field Ap")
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
		// Beside the SDK, so the compiled files import it by relative path.
		code, err := structured.GeneratePackageSDK("ts", path, src, structured.PackageSDK{TSImport: "../ts"})
		require.NoError(t, err)
		dir, err := os.MkdirTemp("../sdk", "zz-pkgsdk-")
		require.NoError(t, err)
		defer os.RemoveAll(dir)
		outDir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "naming.ts"), []byte(code), 0o600))
		use := func(app string) string {
			return `import { call, define } from "../ts/typed";
import { naming } from "./naming";

console.log(define({
	kind: "workflow-step",
	name: "reserve",
	imports: ["acme.com/naming"],
	spec: {
		description: "Reserves a name",
		run: { reserved: call(naming.Name, { ` + app + `: "shop", kind: "database", env: "prod" }) },
	},
}));
`
		}
		compile := func(app string) ([]byte, error) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "use.ts"), []byte(use(app)), 0o600))
			return exec.Command(node, tsc, "--strict", "--target", "es2020", "--module", "commonjs", "--outDir", outDir,
				filepath.Join(dir, "use.ts")).CombinedOutput()
		}
		out, err := compile("ap")
		require.Error(t, err)
		require.Contains(t, string(out), "'ap' does not exist")
		out, err = compile("app")
		require.NoError(t, err, string(out))
		// tsc writes the tree under the files' common root.
		var js string
		require.NoError(t, filepath.WalkDir(outDir, func(p string, _ fs.DirEntry, _ error) error {
			if filepath.Base(p) == "use.js" {
				js = p
			}
			return nil
		}))
		require.NotEmpty(t, js)
		doc, err := exec.Command(node, js).Output()
		require.NoError(t, err, stderrOf(err))
		check(t, doc)
	})

	t.Run("kotlin", func(t *testing.T) {
		kotlinc, err := exec.LookPath("kotlinc")
		if err != nil {
			t.Skip("no kotlinc")
		}
		code, err := structured.GeneratePackageSDK("kt", path, src, structured.PackageSDK{KtPackage: "com.acme.naming"})
		require.NoError(t, err)
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "Naming.kt"), []byte(code), 0o600))
		use := func(app string) string {
			return `import com.acme.naming.*
import io.kubevela.definitions.*

fun main() {
	println(define(
		kind = "workflow-step",
		name = "reserve",
		imports = listOf("acme.com/naming"),
		spec = obj(
			"description" to "Reserves a name",
			"run" to obj("reserved" to call(NamingName, NamingNameParams(` + app + ` = v("shop"), kind = v("database"), env = v("prod")))),
		),
	))
}
`
		}
		var srcs []string
		require.NoError(t, filepath.WalkDir("../sdk/kotlin/src", func(p string, _ fs.DirEntry, err error) error {
			if strings.HasSuffix(p, "Define.kt") {
				srcs = append(srcs, p)
			}
			return err
		}))
		jar := filepath.Join(dir, "use.jar")
		compile := func(app string) ([]byte, error) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "Use.kt"), []byte(use(app)), 0o600))
			args := append(srcs, filepath.Join(dir, "Naming.kt"), filepath.Join(dir, "Use.kt"), "-nowarn", "-include-runtime", "-d", jar)
			return exec.Command(kotlinc, args...).CombinedOutput()
		}
		out, err := compile("ap")
		require.Error(t, err)
		require.Contains(t, string(out), "no parameter with name 'ap' found")
		out, err = compile("app")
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
		code, err := structured.GeneratePackageSDK("rs", path, src, structured.PackageSDK{})
		require.NoError(t, err)
		sdkRs, err := filepath.Abs("../sdk/rust")
		require.NoError(t, err)
		dir := t.TempDir()
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "src"), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte(`[package]
name = "reserve"
version = "0.1.0"
edition = "2024"

[dependencies]
vela-definitions = { path = `+strconv.Quote(sdkRs)+` }
`), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "naming.rs"), []byte(code), 0o600))
		use := func(app string) string {
			return `mod naming;

use naming::*;
use vela_definitions::*;

fn main() {
	println!("{}", Def {
		kind: "workflow-step",
		name: "reserve",
		imports: vec!["acme.com/naming"],
		spec: obj! {
			"description" => "Reserves a name",
			"run" => obj! {"reserved" => call(NAMING_NAME, NamingNameParams { ` + app + `: "shop".into(), kind: "database".into(), env: "prod".into() })},
		},
		..Default::default()
	}.publish());
}
`
		}
		run := func(app string) ([]byte, []byte, error) {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "src", "main.rs"), []byte(use(app)), 0o600))
			cmd := exec.Command(cargo, "run", "-q", "--manifest-path", filepath.Join(dir, "Cargo.toml"))
			cmd.Env = append(os.Environ(), "CARGO_TARGET_DIR="+filepath.Join(dir, "target"))
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			return out, stderr.Bytes(), err
		}
		_, stderr, err := run("ap")
		require.Error(t, err)
		require.Contains(t, string(stderr), "has no field named `ap`")
		doc, stderr, err := run("app")
		require.NoError(t, err, string(stderr))
		check(t, doc)
	})

	t.Run("python", func(t *testing.T) {
		python, err := exec.LookPath("python3")
		if err != nil {
			t.Skip("no python3")
		}
		code, err := structured.GeneratePackageSDK("py", path, src, structured.PackageSDK{})
		require.NoError(t, err)
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "naming.py"), []byte(code), 0o600))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "use.py"), []byte(`from vela_definitions.define import call, define
from naming import NamingName, NamingNameParams

print(define("workflow-step", "reserve", {
    "description": "Reserves a name",
    "run": {"reserved": call(NamingName, NamingNameParams(app="shop", kind="database", env="prod"))},
}, imports=["acme.com/naming"]))
`), 0o600))
		sdkPy, err := filepath.Abs("../sdk/python")
		require.NoError(t, err)
		cmd := exec.Command(python, filepath.Join(dir, "use.py"))
		cmd.Env = append(os.Environ(), "PYTHONPATH="+sdkPy+string(os.PathListSeparator)+dir)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		doc, err := cmd.Output()
		require.NoError(t, err, stderr.String())
		check(t, doc)
	})
}

func stderrOf(err error) string {
	if e, ok := err.(*exec.ExitError); ok {
		return strings.TrimSpace(string(e.Stderr))
	}
	return ""
}
