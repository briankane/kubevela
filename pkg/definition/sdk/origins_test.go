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

package sdk_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// tracedLine is the line of file marked, in a comment, "traced: name", as
// an origin names it: as, then the line.
func tracedLine(t *testing.T, file, as, name string) string {
	bs, err := os.ReadFile(file)
	require.NoError(t, err)
	for i, line := range strings.Split(string(bs), "\n") {
		if strings.HasSuffix(line, " traced: "+name) {
			return fmt.Sprintf("%s:%d", as, i+1)
		}
	}
	t.Fatalf("no line of %s marked %q", file, name)
	return ""
}

// tracedTo is where the crate reader traces the refusal of doc.
func tracedTo(t *testing.T, doc []byte) string {
	c := &sdk.Crate{Name: "t", Version: "0.1.0"}
	c.Line("v1").Definition(doc, nil)
	cd, err := c.Publish()
	require.NoError(t, err)
	_, err = crate.ReadDocument(cd)
	require.Error(t, err)
	return structured.AtOf(err)
}

// refusalCases are the mistakes each SDK's origins test makes, by name, and
// the line each is traced to when it is not its own.
var refusalCases = map[string]string{
	"a default outside its bound":   "a default outside its bound",
	"a read of no parameter":        "a read of no parameter",
	"a value a read conflicts with": "a value a read conflicts with",
	"a literal of the wrong type":   "definition",
}

// With origins on, a refusal names the line of the author's code that made
// what it refuses: a parameter, a read, the value a read conflicts with.
func TestRefusalsTraceToTheirLine(t *testing.T) {
	t.Setenv(sdk.OriginsEnv, "1")
	applies := sdk.Arr{"deployments.apps"}
	trait := func(params, patch sdk.Obj) ([]byte, error) {
		return sdk.TraitDefinition{Name: "scaler", Description: "x", AppliesTo: applies,
			Params: sdk.Decl(params), Patch: patch}.Publish() // traced: definition
	}
	cases := map[string]func() ([]byte, error){
		"a default outside its bound": func() ([]byte, error) {
			return trait(sdk.Obj{
				{"replicas", sdk.Int().Min(1).Default(0)}, // traced: a default outside its bound
			}, sdk.Obj{{"spec", sdk.Obj{{"replicas", sdk.P("replicas")}}}})
		},
		"a read of no parameter": func() ([]byte, error) {
			return trait(sdk.Obj{{"replicas", sdk.Int().Default(1)}}, sdk.Obj{{"spec", sdk.Obj{
				{"replicas", sdk.P("replica")}, // traced: a read of no parameter
			}}})
		},
		"a value a read conflicts with": func() ([]byte, error) {
			return trait(sdk.Obj{{"replicas", sdk.Int().Default(1)}}, sdk.Obj{{"spec", sdk.Obj{
				{"replicas", sdk.P("replicas")}, // traced: a value a read conflicts with
				{"replicas", "two"},
			}}})
		},
		// A literal has no origin of its own: its definition's is the nearest.
		"a literal of the wrong type": func() ([]byte, error) {
			applies = sdk.Arr{1}
			defer func() { applies = sdk.Arr{"deployments.apps"} }()
			return trait(sdk.Obj{{"replicas", sdk.Int().Default(1)}}, sdk.Obj{{"spec", sdk.Obj{{"replicas", sdk.P("replicas")}}}})
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			doc, err := build()
			require.NoError(t, err)
			require.Equal(t, tracedLine(t, "origins_test.go", "origins_test.go", refusalCases[name]), tracedTo(t, doc))
		})
	}
}

// The same mistakes written with each other SDK trace to their lines of it.
func TestRefusalsTraceInEveryLanguage(t *testing.T) {
	type lang struct {
		file, as string
		run      func(t *testing.T, dir string) *exec.Cmd
	}
	tool := func(t *testing.T, name string) string {
		p, err := exec.LookPath(name)
		if err != nil {
			t.Skip("no " + name)
		}
		return p
	}
	langs := map[string]lang{
		"rust": {"src/main.rs", "src/main.rs", func(t *testing.T, dir string) *exec.Cmd {
			cmd := exec.Command(tool(t, "cargo"), "run", "-q")
			cmd.Env = append(os.Environ(), "CARGO_TARGET_DIR="+filepath.Join(os.TempDir(), "origins-target"))
			return cmd
		}},
		// Lines are the TypeScript source's through its source map.
		"typescript": {"main.ts", "main.ts", func(t *testing.T, dir string) *exec.Cmd {
			node := tool(t, "node")
			tsc := os.Getenv("TSC")
			if tsc == "" {
				tsc = "../../../../../vela-vscode/node_modules/typescript/bin/tsc"
			}
			tsc, err := filepath.Abs(tsc)
			require.NoError(t, err)
			if _, err := os.Stat(tsc); err != nil {
				t.Skip("no TypeScript compiler (set TSC)")
			}
			root, err := filepath.Abs(".")
			require.NoError(t, err)
			out := t.TempDir()
			bs, err := exec.Command(node, tsc, "--strict", "--target", "es2020", "--module", "commonjs", "--sourceMap",
				"--rootDir", ".", "--sourceRoot", root, "--outDir", out, filepath.Join(dir, "main.ts")).CombinedOutput()
			require.NoError(t, err, string(bs))
			return exec.Command(node, "--enable-source-maps", filepath.Join(out, "testdata", "origins", "ts", "main.js"))
		}},
		"python": {"main.py", "main.py", func(t *testing.T, dir string) *exec.Cmd {
			sdkPy, err := filepath.Abs("python")
			require.NoError(t, err)
			cmd := exec.Command(tool(t, "python3"), "main.py")
			cmd.Env = append(os.Environ(), "PYTHONPATH="+sdkPy)
			return cmd
		}},
		// A Kotlin frame names its file, not its directory.
		"kotlin": {"Main.kt", "Main.kt", func(t *testing.T, dir string) *exec.Cmd {
			var srcs []string
			require.NoError(t, filepath.WalkDir("kotlin/src", func(p string, _ fs.DirEntry, err error) error {
				if strings.HasSuffix(p, ".kt") {
					srcs = append(srcs, p)
				}
				return err
			}))
			jar := filepath.Join(t.TempDir(), "origins.jar")
			bs, err := exec.Command(tool(t, "kotlinc"), append(srcs, filepath.Join(dir, "Main.kt"), "-nowarn", "-include-runtime", "-d", jar)...).CombinedOutput()
			require.NoError(t, err, string(bs))
			return exec.Command("java", "-cp", jar, "MainKt")
		}},
	}
	short := map[string]string{"rust": "rs", "typescript": "ts", "python": "py", "kotlin": "kt"}
	for name, l := range langs {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join("testdata", "origins", short[name])
			cmd := l.run(t, dir)
			cmd.Dir = dir
			if cmd.Env == nil {
				cmd.Env = os.Environ()
			}
			cmd.Env = append(cmd.Env, sdk.OriginsEnv+"=1")
			var stderr bytes.Buffer
			cmd.Stderr = &stderr
			out, err := cmd.Output()
			require.NoError(t, err, stderr.String())
			var docs map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(out, &docs))
			require.Len(t, docs, len(refusalCases))
			for c, doc := range docs {
				t.Run(c, func(t *testing.T) {
					require.Equal(t, tracedLine(t, filepath.Join(dir, l.file), l.as, refusalCases[c]), tracedTo(t, doc))
				})
			}
		})
	}
}

// Off, a document carries no origins: it is the same from every language.
func TestNoOriginsByDefault(t *testing.T) {
	t.Setenv(sdk.OriginsEnv, "")
	doc, err := sdk.TraitDefinition{Name: "scaler", Description: "x",
		Params: sdk.Decl(sdk.Obj{{"replicas", sdk.Int().Default(1)}}),
		Patch:  sdk.Obj{{"spec", sdk.Obj{{"replicas", sdk.P("replicas")}}}}}.Publish()
	require.NoError(t, err)
	require.NotContains(t, string(doc), "$at")
}
