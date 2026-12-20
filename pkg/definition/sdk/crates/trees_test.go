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
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/crate"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// portedCrates holds every crate tree in this repo decompiled to code.
const portedCrates = "ported"

// treeCase is a crate tree and the crate document it converts to.
type treeCase struct {
	key, dir string
	doc      []byte
	// program is the stem of the program's file in each language: crate, or
	// addon for an addon's.
	program string
}

func (c treeCase) stem() string {
	if c.program == "" {
		return "crate"
	}
	return c.program
}

// treeCases are the crate trees in this repo that parse, each once however
// many copies of it there are, keyed by where they sit.
func treeCases(t *testing.T) []treeCase {
	var dirs []string
	for _, root := range []string{"../../../../test", "../../../../docs/examples", "testdata"} {
		require.NoError(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.Name() == "_crate.cue" {
				dirs = append(dirs, filepath.Dir(p))
			}
			return err
		}))
	}
	sort.Strings(dirs)
	seen := map[string]bool{}
	var out []treeCase
	for _, dir := range dirs {
		doc, _, err := crate.TreeDocument(os.DirFS(dir))
		if err != nil {
			continue
		}
		sum := sha256.Sum256(doc)
		if seen[string(sum[:])] {
			continue
		}
		seen[string(sum[:])] = true
		out = append(out, treeCase{key: treeKey(dir), dir: dir, doc: doc})
	}
	require.NotEmpty(t, out)
	return out
}

// treeKey names a tree by its directory, and an addon's inline crate by its
// addon too.
func treeKey(dir string) string {
	key := filepath.Base(dir)
	if up := filepath.Dir(dir); filepath.Base(up) == "crates" && filepath.Base(filepath.Dir(up)) != "testdata" {
		key = filepath.Base(filepath.Dir(up)) + "-" + key
	}
	return strings.ReplaceAll(key, ".", "-")
}

// ktPackage is a tree's Kotlin package.
func ktPackage(key string) string {
	return "crate" + regexp.MustCompile(`[^a-z0-9]`).ReplaceAllString(key, "")
}

func treeBindings(t *testing.T) structured.Bindings {
	sets := map[string]map[string]string{}
	for set, pkgs := range map[string][]cuexruntime.Package{
		"workflow": providers.WorkflowPackages(), "workload": velacuex.WorkloadPackages(), "source": velacuex.SourcePackages(),
	} {
		sets[set] = map[string]string{}
		for _, p := range pkgs {
			sets[set][p.GetPath()] = strings.Join(p.GetTemplates(), "\n")
		}
	}
	b, err := structured.NewBindings(sets)
	require.NoError(t, err)
	return b
}

// decompiledTree is a crate document's code, by path under portedCrates.
func decompiledTree(t *testing.T, key string, doc []byte, bindings structured.Bindings) map[string]string {
	return decompiledUnder(t, portedCrates, key, doc, bindings)
}

// decompiledUnder is a crate document's code, by path under root.
func decompiledUnder(t *testing.T, root, key string, doc []byte, bindings structured.Bindings) map[string]string {
	code, err := structured.DecompileCrate(doc, bindings, structured.CrateLayout{Package: ktPackage(key), TSRoot: "../../../../ts"})
	require.NoError(t, err, key)
	require.Empty(t, code.Raw, "%s decompiles through the raw escape", key)
	license := licenseHeader(t)
	out := map[string]string{}
	for path, src := range code.Files {
		if strings.HasSuffix(path, ".go") {
			bs, err := format.Source([]byte(license + "\n" + src))
			require.NoError(t, err, "%s/%s:\n%s", key, path, src)
			src = string(bs)
		}
		out[filepath.Join(root, key, path)] = src
	}
	return out
}

func licenseHeader(t *testing.T) string {
	header, err := os.ReadFile("crates_test.go")
	require.NoError(t, err)
	return string(header[:bytes.Index(header, []byte("*/"))+3])
}

// portedTrees is every tree's code, and the Cargo manifest building their
// Rust, by path.
func portedTrees(t *testing.T) map[string]string {
	bindings := treeBindings(t)
	files := map[string]string{}
	var bins strings.Builder
	for _, c := range treeCases(t) {
		for p, src := range decompiledTree(t, c.key, c.doc, bindings) {
			files[p] = src
		}
		fmt.Fprintf(&bins, "\n[[bin]]\nname = %q\npath = %q\n", c.key, c.key+"/rs/main.rs")
	}
	files[filepath.Join(portedCrates, "Cargo.toml")] = `# Every crate tree in the repo written with the Rust SDK, decompiled by
# structured.DecompileCrate; each bin prints its crate.
[package]
name = "ported-crates"
version = "0.1.0"
edition = "2024"
publish = false
` + bins.String() + `
[dependencies]
vela-definitions = { path = "../../rust" }
`
	return files
}

// Every crate tree decompiles to code in every SDK; UPDATE=1 writes it, and
// otherwise what is committed must be current.
func TestGeneratedCrateCode(t *testing.T) {
	want := portedTrees(t)
	if os.Getenv("UPDATE") != "" {
		require.NoError(t, os.RemoveAll(portedCrates))
		for p, src := range want {
			require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
			require.NoError(t, os.WriteFile(p, []byte(src), 0o600))
		}
		return
	}
	var have []string
	require.NoError(t, filepath.WalkDir(portedCrates, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() != "Cargo.lock" {
			have = append(have, p)
		}
		return err
	}))
	for _, p := range have {
		_, ok := want[p]
		require.True(t, ok, "%s is not generated: run with UPDATE=1", p)
	}
	for p, src := range want {
		got, err := os.ReadFile(p)
		require.NoError(t, err, "run with UPDATE=1")
		require.Equal(t, src, string(got), "%s is stale: run with UPDATE=1", p)
	}
}

// Each crate tree's code, run in each language, publishes the same crate,
// which installs as the tree does, and decompiles back to the same code,
// comments aside. Whether each definition renders as the tree's does is the
// definition corpus's to say: the tree's definitions are part of it.
func TestPortedCratesPublish(t *testing.T) {
	cases := treeCases(t)
	bindings := treeBindings(t)
	docs := map[string]map[string][]byte{
		"go": goCrates(t, cases), "typescript": tsCrates(t, cases), "python": pyCrates(t, cases),
		"kotlin": ktCrates(t, cases), "rust": rsCrates(t, cases),
	}
	for lang, got := range docs {
		if len(got) == 0 && os.Getenv("VELA_REQUIRE_ALL_SDKS") != "" {
			t.Fatalf("%s did not run", lang)
		}
		t.Logf("%s: %d crates", lang, len(got))
	}
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			goDoc := docs["go"][c.key]
			require.Equal(t, installShape(t, c.doc), installShape(t, goDoc), "go installs as the tree does")
			want := rendered(t, goDoc)
			code := decompiledTree(t, c.key, c.doc, bindings)
			for _, lang := range []string{"go", "typescript", "python", "kotlin", "rust"} {
				doc, ok := docs[lang][c.key]
				if !ok {
					continue
				}
				require.Equal(t, want, rendered(t, doc), "%s publishes what go does", lang)
				again := decompiledTree(t, c.key, doc, bindings)
				for p, src := range code {
					require.Equal(t, uncommentedCode(src), uncommentedCode(again[p]), "%s: %s decompiles from its publish as it was", lang, p)
				}
			}
		})
	}
}

// installShape is a crate document as it installs, each definition by its
// identity and header rather than its logic.
func installShape(t *testing.T, doc []byte) string {
	var v any
	dec := json.NewDecoder(strings.NewReader(rendered(t, doc)))
	dec.UseNumber()
	require.NoError(t, dec.Decode(&v))
	var walk func(any)
	walk = func(x any) {
		switch o := x.(type) {
		case map[string]any:
			if o["kind"] == "Definition" {
				if spec, ok := o["spec"].(map[string]any); ok {
					for k := range spec {
						if k != "role" && k != "name" && k != "crate" && k != "apiVersion" && k != "header" {
							delete(spec, k)
						}
					}
				}
			}
			for _, e := range o {
				walk(e)
			}
		case []any:
			for _, e := range o {
				walk(e)
			}
		}
	}
	walk(v)
	bs, err := json.MarshalIndent(v, "", "  ")
	require.NoError(t, err)
	return string(bs)
}

// uncommentedCode is src without its whole-line comments: a document carries
// none.
func uncommentedCode(src string) string {
	var out []string
	for _, line := range strings.Split(src, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "//") || strings.HasPrefix(trim, "#") && !strings.HasPrefix(trim, "#[") || strings.HasPrefix(trim, `"""`) {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// output is a command's standard output.
func output(t *testing.T, cmd *exec.Cmd) []byte {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	require.NoError(t, err, "%v: %s", cmd.Args, stderr.String())
	return out
}

func goCrates(t *testing.T, cases []treeCase) map[string][]byte {
	return goCratesIn(t, portedCrates, cases)
}

func goCratesIn(t *testing.T, root string, cases []treeCase) map[string][]byte {
	bin := t.TempDir()
	out := map[string][]byte{}
	for _, c := range cases {
		exe := filepath.Join(bin, c.key)
		output(t, exec.Command("go", "build", "-o", exe, "./"+filepath.Join(root, c.key, "go")))
		out[c.key] = output(t, exec.Command(exe))
	}
	return out
}

func tsCrates(t *testing.T, cases []treeCase) map[string][]byte {
	return tsCratesIn(t, portedCrates, cases)
}

func tsCratesIn(t *testing.T, root string, cases []treeCase) map[string][]byte {
	node, err := exec.LookPath("node")
	tsc := os.Getenv("TSC")
	if tsc == "" {
		tsc = "../../../../../../vela-vscode/node_modules/typescript/bin/tsc"
	}
	if _, statErr := os.Stat(tsc); err != nil || statErr != nil {
		t.Log("no node or TypeScript compiler (set TSC): TypeScript not checked")
		return nil
	}
	var srcs []string
	for _, c := range cases {
		srcs = append(srcs, filepath.Join(root, c.key, "ts", c.stem()+".ts"))
	}
	dir := t.TempDir()
	output(t, exec.Command(node, append([]string{tsc, "--strict", "--target", "es2020", "--module", "commonjs", "--rootDir", "..", "--outDir", dir}, srcs...)...))
	out := map[string][]byte{}
	for _, c := range cases {
		out[c.key] = output(t, exec.Command(node, filepath.Join(dir, "crates", root, c.key, "ts", c.stem()+".js")))
	}
	return out
}

func pyCrates(t *testing.T, cases []treeCase) map[string][]byte {
	return pyCratesIn(t, portedCrates, cases)
}

func pyCratesIn(t *testing.T, root string, cases []treeCase) map[string][]byte {
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Log("no python3: Python not checked")
		return nil
	}
	sdk, err := filepath.Abs("../python")
	require.NoError(t, err)
	out := map[string][]byte{}
	for _, c := range cases {
		cmd := exec.Command(python, filepath.Join(root, c.key, "py", c.stem()+".py"))
		cmd.Env = append(os.Environ(), "PYTHONPATH="+sdk, "PYTHONDONTWRITEBYTECODE=1")
		out[c.key] = output(t, cmd)
	}
	return out
}

func ktCrates(t *testing.T, cases []treeCase) map[string][]byte {
	return ktCratesIn(t, portedCrates, cases)
}

func ktCratesIn(t *testing.T, root string, cases []treeCase) map[string][]byte {
	kotlinc, err := exec.LookPath("kotlinc")
	if err != nil {
		t.Log("no kotlinc: Kotlin not checked")
		return nil
	}
	ktFiles := func(dir string) []string {
		var out []string
		require.NoError(t, filepath.WalkDir(dir, func(p string, _ fs.DirEntry, err error) error {
			if strings.HasSuffix(p, ".kt") {
				out = append(out, p)
			}
			return err
		}))
		return out
	}
	sdk := ktFiles("../kotlin/src")
	java := "java"
	if home := os.Getenv("JAVA_HOME"); home != "" {
		java = filepath.Join(home, "bin", "java")
	}
	// Compiled a hundred crates at a time: kotlinc's memory grows with its
	// sources, and a few hundred crates at once is more than it is given.
	out := map[string][]byte{}
	for start := 0; start < len(cases); start += 100 {
		batch := cases[start:min(start+100, len(cases))]
		srcs := append([]string(nil), sdk...)
		for _, c := range batch {
			srcs = append(srcs, ktFiles(filepath.Join(root, c.key, "kt"))...)
		}
		jar := filepath.Join(t.TempDir(), "crates.jar")
		output(t, exec.Command(kotlinc, append(srcs, "-nowarn", "-include-runtime", "-d", jar)...))
		for _, c := range batch {
			out[c.key] = output(t, exec.Command(java, "-cp", jar, ktPackage(c.key)+"."+strings.ToUpper(c.stem()[:1])+c.stem()[1:]+"Kt"))
		}
	}
	return out
}

func rsCrates(t *testing.T, cases []treeCase) map[string][]byte {
	return rsCratesIn(t, portedCrates, cases)
}

func rsCratesIn(t *testing.T, root string, cases []treeCase) map[string][]byte {
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		t.Log("no cargo: Rust not checked")
		return nil
	}
	target := t.TempDir()
	build := exec.Command(cargo, "build", "-q", "--manifest-path", filepath.Join(root, "Cargo.toml"))
	build.Env = append(os.Environ(), "CARGO_TARGET_DIR="+target)
	output(t, build)
	out := map[string][]byte{}
	for _, c := range cases {
		out[c.key] = output(t, exec.Command(filepath.Join(target, "debug", c.key)))
	}
	return out
}
