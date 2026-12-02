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

package crates_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cuelang.org/go/cue"
	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// greetFunction is the function every server program declares.
const greetFunction = `{"name":"greet","params":{"name":{"required":true,"type":{"$cue":"string"}}},"returns":{"message":{"required":true,"type":{"$cue":"string"}}}}`

// serverPrograms are a crate program per language whose v1 line has a
// package of functions, hello, its greet answered by "hello <name> from
// <language>".
var serverPrograms = map[string]map[string]string{
	"go": {"go/main.go": `package main

import (
	"context"

	"github.com/oam-dev/kubevela/pkg/definition/sdk"
)

type params struct {
	Name string ` + "`json:\"name\"`" + `
}

type reply struct {
	Message string ` + "`json:\"message\"`" + `
}

func main() {
	c := &sdk.Crate{Name: "hello-kit", Version: "1.0.0"}
	c.Line("v1").Functions("hello", sdk.Server{Image: "example.com/hello:1.0.0"},
		sdk.Func("greet", "", func(_ context.Context, p params) (reply, error) {
			return reply{Message: "hello " + p.Name + " from go"}, nil
		}))
	sdk.Main(c)
}
`},
	"typescript": {"ts/main.ts": `import { Crate } from "../../../ts/crate";
import { main } from "../../../ts/functions";

const c = new Crate("hello-kit", "1.0.0");
c.line("v1").functions("hello", '{"image":"example.com/hello:1.0.0"}', '` + greetFunction + `');
main(c, { greet: (p: { name: string }) => ({ message: "hello " + p.name + " from typescript" }) });
`},
	"python": {"py/main.py": `from vela_definitions.crate import Crate
from vela_definitions.functions import main

c = Crate("hello-kit", "1.0.0")
c.line("v1").functions("hello", '{"image":"example.com/hello:1.0.0"}', '` + greetFunction + `')
main(c, {"greet": lambda p: {"message": "hello " + p["name"] + " from python"}})
`},
	"kotlin": {"kt/Main.kt": `package servekt

import io.kubevela.definitions.Crate
import io.kubevela.definitions.crateMain

fun main() {
    val c = Crate("hello-kit", "1.0.0")
    c.line("v1").functions("hello", """{"image":"example.com/hello:1.0.0"}""", """` + strings.ReplaceAll(greetFunction, "$", "${'$'}") + `""")
    crateMain(c, mapOf("greet" to { params: String ->
        val name = Regex("\"name\"\\s*:\\s*\"([^\"]*)\"").find(params)!!.groupValues[1]
        """{"message":"hello $name from kotlin"}"""
    }))
}
`},
	"rust": {"rs/main.rs": `use vela_definitions::Crate;
use vela_definitions::functions::main as serve_main;

fn greet(params: &str) -> Result<String, String> {
    let at = params.find("\"name\"").ok_or("no name")? + 6;
    let rest = &params[at..];
    let start = rest.find('"').ok_or("no name")? + 1;
    let end = start + rest[start..].find('"').ok_or("no name")?;
    Ok(format!("{{\"message\":\"hello {} from rust\"}}", &rest[start..end]))
}

fn main() {
    let mut c = Crate::new("hello-kit", "1.0.0", "");
    c.line("v1").functions("hello", r#"{"image":"example.com/hello:1.0.0"}"#, &[r#"` + greetFunction + `"#.to_string()]);
    serve_main(&c, &[("greet", greet)]);
}
`, "Cargo.toml": "[package]\nname = \"serve-rs\"\nversion = \"0.1.0\"\nedition = \"2024\"\npublish = false\n\n[[bin]]\nname = \"serve\"\npath = \"rs/main.rs\"\n\n[dependencies]\nvela-definitions = { path = \"../../rust\" }\n"},
}

// Each SDK's crate program, started as the crate's Deployment starts it,
// answers its package's functions as CueX's external provider calls them.
func TestFunctionServersInEveryLanguage(t *testing.T) {
	root, err := filepath.Abs(fmt.Sprintf("zz-serve-%d", os.Getpid()))
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	for _, files := range serverPrograms {
		for p, src := range files {
			require.NoError(t, os.MkdirAll(filepath.Join(root, filepath.Dir(p)), 0o750))
			require.NoError(t, os.WriteFile(filepath.Join(root, p), []byte(src), 0o600))
		}
	}
	var fn structured.Function
	require.NoError(t, json.Unmarshal([]byte(greetFunction), &fn))
	name := crate.PackageName("hello-kit", "v1", "hello")
	functionsCUE, err := structured.FunctionsCUE("hello", name, []structured.Function{fn})
	require.NoError(t, err)

	for lang, start := range map[string]func(*testing.T, string) *exec.Cmd{
		"go": goServer, "typescript": tsServer, "python": pyServer, "kotlin": ktServer, "rust": rsServer,
	} {
		t.Run(lang, func(t *testing.T) {
			cmd := start(t, root)
			if cmd == nil {
				require.Empty(t, os.Getenv("VELA_REQUIRE_ALL_SDKS"), "%s did not run", lang)
				t.Skipf("no %s toolchain", lang)
			}
			port := freePort(t)
			cmd.Env = append(cmd.Environ(), "VELA_PACKAGE=v1/hello", fmt.Sprintf("PORT=%d", port))
			var stderr strings.Builder
			cmd.Stderr = &stderr
			require.NoError(t, cmd.Start())
			t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
			require.Eventually(t, func() bool {
				conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
				if err == nil {
					_ = conn.Close()
				}
				return err == nil
			}, time.Minute, 100*time.Millisecond, "%s server never listened: %s", lang, &stderr)

			pkg, err := cuexruntime.NewExternalPackage(&cuev1alpha1.Package{
				ObjectMeta: metav1.ObjectMeta{Name: name},
				Spec: cuev1alpha1.PackageSpec{
					Path:      crate.PackagePath("hello-kit", "v1", "hello"),
					Provider:  &cuev1alpha1.Provider{Protocol: cuev1alpha1.ProtocolHTTP, Endpoint: fmt.Sprintf("http://127.0.0.1:%d", port)},
					Templates: map[string]string{crate.FunctionsFileName: functionsCUE},
				},
			})
			require.NoError(t, err)
			v, err := cuex.NewCompilerWithInternalPackages(pkg).CompileString(context.Background(),
				"import \"hello-kit/v1/hello\"\n\ncall: hello.#Greet & {$params: name: \"web\"}\nout: call.$returns.message\n")
			require.NoError(t, err, stderr.String())
			out, err := v.LookupPath(cue.ParsePath("out")).String()
			require.NoError(t, err)
			require.Equal(t, "hello web from "+lang, out)
		})
	}
}

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port
}

func goServer(t *testing.T, root string) *exec.Cmd {
	bin := filepath.Join(t.TempDir(), "serve")
	output(t, exec.Command("go", "build", "-o", bin, filepath.Join(root, "go", "main.go")))
	return exec.Command(bin)
}

func tsServer(t *testing.T, root string) *exec.Cmd {
	node, err := exec.LookPath("node")
	tsc := os.Getenv("TSC")
	if tsc == "" {
		tsc = "../../../../../../vela-vscode/node_modules/typescript/bin/tsc"
	}
	if _, statErr := os.Stat(tsc); err != nil || statErr != nil {
		return nil
	}
	// The server reads Node's http and process, whose types sit beside tsc.
	dir := t.TempDir()
	output(t, exec.Command(node, tsc, "--strict", "--target", "es2020", "--module", "commonjs", "--typeRoots", filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(tsc))), "@types"), "--types", "node", "--rootDir", "..", "--outDir", dir, filepath.Join(root, "ts", "main.ts")))
	return exec.Command(node, filepath.Join(dir, "crates", filepath.Base(root), "ts", "main.js"))
}

func pyServer(t *testing.T, root string) *exec.Cmd {
	python, err := exec.LookPath("python3")
	if err != nil {
		return nil
	}
	sdk, err := filepath.Abs("../python")
	require.NoError(t, err)
	cmd := exec.Command(python, filepath.Join(root, "py", "main.py"))
	cmd.Env = append(os.Environ(), "PYTHONPATH="+sdk, "PYTHONDONTWRITEBYTECODE=1")
	return cmd
}

func ktServer(t *testing.T, root string) *exec.Cmd {
	kotlinc, err := exec.LookPath("kotlinc")
	if err != nil {
		return nil
	}
	var srcs []string
	require.NoError(t, filepath.WalkDir("../kotlin/src", func(p string, _ os.DirEntry, err error) error {
		if strings.HasSuffix(p, ".kt") {
			srcs = append(srcs, p)
		}
		return err
	}))
	jar := filepath.Join(t.TempDir(), "serve.jar")
	output(t, exec.Command(kotlinc, append(srcs, filepath.Join(root, "kt", "Main.kt"), "-nowarn", "-include-runtime", "-d", jar)...))
	java := "java"
	if home := os.Getenv("JAVA_HOME"); home != "" {
		java = filepath.Join(home, "bin", "java")
	}
	return exec.Command(java, "-cp", jar, "servekt.MainKt")
}

func rsServer(t *testing.T, root string) *exec.Cmd {
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		return nil
	}
	target := t.TempDir()
	build := exec.Command(cargo, "build", "-q", "--manifest-path", filepath.Join(root, "Cargo.toml"))
	build.Env = append(os.Environ(), "CARGO_TARGET_DIR="+target)
	output(t, build)
	return exec.Command(filepath.Join(target, "debug", "serve"))
}
