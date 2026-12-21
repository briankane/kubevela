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
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/util/singleton"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/pkg/addon"
	"github.com/oam-dev/kubevela/pkg/crate"
	craterender "github.com/oam-dev/kubevela/pkg/crate/service"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

func TestMain(m *testing.M) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	singleton.KubeClient.Set(flagsCluster())
	os.Exit(m.Run())
}

// flagsCluster holds the ConfigMap that switches acme-web's v2 line on, in
// each namespace the tests install into.
func flagsCluster() client.Client {
	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	b := fake.NewClientBuilder().WithScheme(scheme)
	for _, ns := range []string{"vela-system", "crates-test"} {
		b = b.WithObjects(&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{
			Name: "acme-web-flags", Namespace: ns,
			Labels: map[string]string{"acme.com/flags": "acme-web", "acme.com/enable-v2": "true"},
		}})
	}
	return b.Build()
}

// installCtx is the render of a crate component in an Application in
// namespace, whose reads stay there.
func installCtx(namespace string) context.Context {
	ctx := renderscope.WithAppNamespace(context.Background(), namespace)
	return renderscope.WithDefinition(ctx, renderscope.DefinitionRef{Kind: "ComponentDefinition", Name: "crate", Namespace: "vela-system"})
}

const acmeWeb = "acme-web"

// bindings are the crate's naming package as each language binds it, by file.
func bindings(t *testing.T) map[string]string {
	src, err := os.ReadFile(filepath.Join(acmeWeb, "naming.cue"))
	require.NoError(t, err)
	out := map[string]string{}
	for lang, file := range map[string]string{
		"go": "go/naming/naming_gen.go", "ts": "ts/naming.ts", "py": "py/naming.py",
		"kt": "kt/Naming.kt", "rs": "rs/src/naming.rs",
	} {
		code, err := structured.GeneratePackageSDK(lang, crate.PackagePath(acmeWeb, "v1", "naming"), string(src),
			structured.PackageSDK{GoPackage: "naming", KtPackage: "acme.naming", TSImport: "../../../ts"})
		require.NoError(t, err, lang)
		out[filepath.Join(acmeWeb, file)] = code
	}
	return out
}

// The naming package's bindings in every language are generated from its
// CUE; UPDATE=1 writes them, and otherwise what is committed must be current.
func TestCrateBindings(t *testing.T) {
	for path, want := range bindings(t) {
		if os.Getenv("UPDATE") != "" {
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
			require.NoError(t, os.WriteFile(path, []byte(want), 0o600))
			continue
		}
		got, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, want, string(got), "%s is stale: run with UPDATE=1", path)
	}
}

// run is a command's output, run in the crate's directory.
func run(t *testing.T, env []string, name string, args ...string) []byte {
	cmd := exec.Command(name, args...)
	cmd.Dir = acmeWeb
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	require.NoError(t, err, "%s %v: %s", name, args, stderr.String())
	return out
}

// goDocument is the crate written with the Go SDK: its document, and with
// addon its addon's.
func goDocument(t *testing.T, addon bool) []byte {
	args := []string{"run", "./go"}
	if addon {
		args = append(args, "-addon")
	}
	return run(t, nil, "go", args...)
}

// The crate in Go reads as a crate: every member checked, the package its
// definitions import available as it will be on the cluster.
func TestGoCrate(t *testing.T) {
	c, err := crate.ReadDocument(goDocument(t, false))
	require.NoError(t, err)
	require.Equal(t, "acme-web", c.Name)
	require.Equal(t, []string{"v1", "v2"}, sortedLines(c))
	require.NotNil(t, c.InstallMember)
	require.Len(t, c.Bootstrap, 1, "the install component")
	require.NotNil(t, c.Lines["v2"].Condition, "v2's condition, decided at install")
	require.Len(t, c.Lines["v1"].Definitions, 2)
	require.Len(t, c.Lines["v1"].Auxiliary, 2, "the package and the info ConfigMap")

	app, err := renderWith(c, "vela-system", map[string]any{"team": "payments"})
	require.NoError(t, err)
	bs, err := json.MarshalIndent(app, "", "  ")
	require.NoError(t, err)
	if d := os.Getenv("DUMP"); d != "" {
		require.NoError(t, os.WriteFile(filepath.Join(d, "app.json"), bs, 0o600))
	}
	s := string(bs)
	for _, want := range []string{
		`"name": "acme-web-v1-web-service"`, `"name": "acme-web-v1-scaler"`, `"name": "acme-web-v2-web-service"`,
		`"path": "acme-web/v1/naming"`, `"type": "acme-web-install"`, `"team": "payments"`,
		`"type": "crate-line"`, `"type": "acme-web-v2-enabled"`, `"type": "crate-line-installed"`,
		`"enabled": "$(source.v2_enabled.enabled)"`,
	} {
		require.Contains(t, s, want)
	}
}

func sortedLines(c *crate.Crate) []string {
	var out []string
	for _, v := range []string{"v1", "v2", "v3"} {
		if _, ok := c.Lines[v]; ok {
			out = append(out, v)
		}
	}
	return out
}

// rendered is a crate document as it installs: its bootstrap members and its
// Application, with fixed install values.
func rendered(t require.TestingT, doc []byte) string {
	c, err := crate.ReadDocument(doc)
	require.NoError(t, err)
	return renderedCrate(t, c)
}

// renderedCrate is a crate as it installs.
func renderedCrate(t require.TestingT, c *crate.Crate) string {
	// Installed where no object names, so an object's own namespace shows.
	// A crate that declares a team takes one; others refuse the value.
	var params map[string]any
	if c.Parameters != nil && c.Parameters.LookupPath(cue.ParsePath("team")).Exists() {
		params = map[string]any{"team": "payments"}
	}
	app, bootstrap, err := craterender.RenderInstall(installCtx("crates-test"), c, nil,
		crate.Install{Parameters: params, Namespace: "crates-test"}, nil, func() crate.Facts { return crate.Facts{} })
	require.NoError(t, err)
	out := canonical(t, map[string]any{"bootstrap": bootstrap, "application": app})
	bs, err := json.MarshalIndent(out, "", "  ")
	require.NoError(t, err)
	return string(bs)
}

// cueKeys are the fields of a rendered crate holding CUE source.
var cueKeys = map[string]bool{"body": true, "helpers": true, "template": true, "run": true}

// canonical is v with its CUE sources' struct fields in name order, imports
// sorted, structs and lists laid out one way, conditions unbracketed and
// comments dropped. A field's order means nothing to CUE, and an SDK may
// publish a typed value's fields in either its own order or by name.
func canonical(t require.TestingT, v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, e := range x {
			// The version's hash is of the spec as spelled, which canonical
			// evens out.
			if s, ok := e.(string); ok && k == oam.AnnotationPublishVersion {
				if i := strings.LastIndex(s, "-"); i > 0 {
					out[k] = s[:i]
					continue
				}
			}
			if s, ok := e.(string); ok && cueKeys[k] && s != "" {
				f, err := parser.ParseFile(k, s)
				require.NoError(t, err, s)
				oneSpelling(f)
				ast.Walk(f, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.StructLit:
						sortFields(x.Elts)
						// A field's struct is one value written a: b: c or
						// a: {b: c}.
						if !x.Lbrace.IsValid() && len(x.Elts) == 1 {
							x.Lbrace = token.Blank.Pos()
						}
						// A struct written on one line or many is one value.
						if x.Lbrace.IsValid() && len(x.Elts) > 0 {
							for _, e := range x.Elts {
								ast.SetRelPos(e, token.Newline)
							}
							x.Rbrace = token.Newline.Pos()
						}
					case *ast.ListLit:
						// And a list.
						if x.Lbrack.IsValid() && len(x.Elts) > 0 {
							for _, e := range x.Elts {
								ast.SetRelPos(e, token.Newline)
							}
							x.Rbrack = token.Newline.Pos()
						}
					case *ast.Field:
						// So is a field's whole value, bracketed or not.
						if p, ok := x.Value.(*ast.ParenExpr); ok {
							x.Value = p.X
						}
					case *ast.IfClause:
						// And a condition.
						for {
							p, ok := x.Condition.(*ast.ParenExpr)
							if !ok {
								break
							}
							x.Condition = p.X
						}
					case *ast.ImportDecl:
						// Imports are a set.
						sort.SliceStable(x.Specs, func(i, j int) bool { return x.Specs[i].Path.Value < x.Specs[j].Path.Value })
						for _, sp := range x.Specs {
							ast.SetRelPos(sp, token.Newline)
						}
					}
					return true
				}, nil)
				for _, d := range f.Decls {
					if d.Pos().RelPos() == token.NewSection {
						ast.SetRelPos(d, token.Newline)
					}
				}
				src, err := format.Node(f)
				require.NoError(t, err)
				out[k] = string(src)
				continue
			}
			if l, ok := e.([]any); ok && k == "imports" {
				// Imports are a set.
				sorted := append([]any{}, l...)
				sort.Slice(sorted, func(i, j int) bool { return fmt.Sprint(sorted[i]) < fmt.Sprint(sorted[j]) })
				e = sorted
			}
			out[k] = canonical(t, e)
		}
		return out
	case []map[string]any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = canonical(t, e)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = canonical(t, e)
		}
		return out
	}
	return v
}

// oneSpelling rewrites f's spellings of one value to one of them: a
// comprehension's variables named by position, nested clauses chained on one
// line, a binary expression on one line, a struct that only embeds a struct
// written as that struct, and brackets dropped wherever their parent does not
// need them.
func oneSpelling(f *ast.File) {
	names := map[*ast.Ident]string{}
	loops := 0
	ast.Walk(f, func(n ast.Node) bool {
		if fc, ok := n.(*ast.ForClause); ok {
			for i, id := range []*ast.Ident{fc.Key, fc.Value} {
				if id != nil {
					names[id] = fmt.Sprintf("loop%d_%d", loops, i)
				}
			}
			loops++
		}
		return true
	}, nil)
	astutil.Apply(f, nil, func(c astutil.Cursor) bool {
		switch x := c.Node().(type) {
		case *ast.Ident:
			if name, ok := names[x]; ok {
				x.Name = name
			} else if decl, ok := x.Node.(*ast.Ident); ok && names[decl] != "" {
				x.Name = names[decl]
			}
		case *ast.Comprehension:
			if st, ok := x.Value.(*ast.StructLit); ok && len(st.Elts) == 1 {
				if inner, ok := st.Elts[0].(*ast.Comprehension); ok {
					x.Clauses = append(x.Clauses, inner.Clauses...)
					x.Value = inner.Value
				}
			}
			for _, cl := range x.Clauses[1:] {
				ast.SetRelPos(cl, token.Blank)
			}
		case *ast.StructLit:
			if len(x.Elts) == 1 {
				if e, ok := x.Elts[0].(*ast.EmbedDecl); ok {
					if inner, ok := e.Expr.(*ast.StructLit); ok {
						x.Elts = inner.Elts
					}
				}
			}
		case *ast.BinaryExpr:
			ast.SetRelPos(x.Y, token.Blank)
		case *ast.ParenExpr:
			if needsBrackets(c.Parent().Node(), x.X) {
				return true
			}
			if f, ok := c.Parent().Node().(*ast.Field); ok && f.Label == ast.Label(x) {
				if _, ok := x.X.(ast.Label); !ok {
					return true
				}
			}
			c.Replace(x.X)
		}
		return true
	})
}

// needsBrackets is whether inner, bracketed, means something else unbracketed
// under parent: a binary operand of lower or equal precedence, or any binary
// expression under an operator, selector, index or call.
func needsBrackets(parent ast.Node, inner ast.Expr) bool {
	in, ok := inner.(*ast.BinaryExpr)
	if !ok {
		return false
	}
	switch p := parent.(type) {
	case *ast.BinaryExpr:
		return in.Op.Precedence() <= p.Op.Precedence()
	case *ast.UnaryExpr, *ast.SelectorExpr, *ast.IndexExpr, *ast.SliceExpr, *ast.CallExpr:
		return true
	}
	return false
}

// sortFields sorts each run of plain fields by name, leaving anything else
// (an embedding, a comprehension) where it is, since those can depend on order.
func sortFields(elts []ast.Decl) {
	start := 0
	for i := 0; i <= len(elts); i++ {
		if i < len(elts) {
			if f, ok := elts[i].(*ast.Field); ok {
				if _, ok := f.Label.(*ast.Ident); ok {
					continue
				}
				if _, ok := f.Label.(*ast.BasicLit); ok {
					continue
				}
			}
		}
		run := elts[start:i]
		sort.SliceStable(run, func(a, b int) bool { return label(run[a]) < label(run[b]) })
		start = i + 1
	}
}

func label(d ast.Decl) string {
	n, _, _ := ast.LabelName(d.(*ast.Field).Label)
	return n
}

// tsDocument is the crate written with the TypeScript SDK.
func tsDocument(t *testing.T, addon bool) []byte {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	tsc := os.Getenv("TSC")
	if tsc == "" {
		tsc = "../../../../../../vela-vscode/node_modules/typescript/bin/tsc"
	}
	if _, err := os.Stat(tsc); err != nil {
		t.Skip("no TypeScript compiler (set TSC)")
	}
	tsc, err = filepath.Abs(tsc)
	require.NoError(t, err)
	out := t.TempDir()
	bs, err := exec.Command(node, tsc, "--strict", "--target", "es2020", "--module", "commonjs", "--outDir", out,
		filepath.Join(acmeWeb, "ts", "crate.ts")).CombinedOutput()
	require.NoError(t, err, string(bs))
	var js string
	require.NoError(t, filepath.WalkDir(out, func(p string, _ fs.DirEntry, _ error) error {
		if filepath.Base(p) == "crate.js" && filepath.Base(filepath.Dir(p)) == "ts" && strings.Contains(p, acmeWeb) {
			js = p
		}
		return nil
	}))
	require.NotEmpty(t, js)
	args := []string{js}
	if addon {
		args = append(args, "--addon")
	}
	return run(t, nil, node, args...)
}

// pyDocument is the crate written with the Python SDK.
func pyDocument(t *testing.T, addon bool) []byte {
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("no python3")
	}
	sdkPy, err := filepath.Abs("../python")
	require.NoError(t, err)
	args := []string{"py/crate.py"}
	if addon {
		args = append(args, "--addon")
	}
	return run(t, []string{"PYTHONPATH=" + sdkPy + string(os.PathListSeparator) + "py"}, py, args...)
}

// ktDocument is the crate written with the Kotlin SDK, compiled once per run.
func ktDocument(t *testing.T, addon bool) []byte {
	kotlinc, err := exec.LookPath("kotlinc")
	if err != nil {
		t.Skip("no kotlinc")
	}
	var srcs []string
	require.NoError(t, filepath.WalkDir("../kotlin/src", func(p string, _ fs.DirEntry, err error) error {
		if strings.HasSuffix(p, ".kt") {
			srcs = append(srcs, p)
		}
		return err
	}))
	jar := filepath.Join(t.TempDir(), "crate.jar")
	args := append(srcs, filepath.Join(acmeWeb, "kt", "Naming.kt"), filepath.Join(acmeWeb, "kt", "Crate.kt"), "-nowarn", "-include-runtime", "-d", jar)
	out, err := exec.Command(kotlinc, args...).CombinedOutput()
	require.NoError(t, err, string(out))
	java := "java"
	if home := os.Getenv("JAVA_HOME"); home != "" {
		java = filepath.Join(home, "bin", "java")
	}
	runArgs := []string{"-cp", jar, "CrateKt"}
	if addon {
		runArgs = append(runArgs, "--addon")
	}
	return run(t, nil, java, runArgs...)
}

// rsDocument is the crate written with the Rust SDK.
func rsDocument(t *testing.T, addon bool) []byte {
	cargo, err := exec.LookPath("cargo")
	if err != nil {
		t.Skip("no cargo")
	}
	args := []string{"run", "-q", "--manifest-path", "rs/Cargo.toml"}
	if addon {
		args = append(args, "--", "--addon")
	}
	return run(t, []string{"CARGO_TARGET_DIR=" + filepath.Join(os.TempDir(), "acme-web-target")}, cargo, args...)
}

// The crate in every language installs exactly as the crate in Go does:
// the same members, checked, named and wired the same way.
func TestCrateInEveryLanguage(t *testing.T) {
	want := rendered(t, goDocument(t, false))
	wantAddon := renderedAddon(t, goDocument(t, true))
	for lang, doc := range map[string]func(*testing.T, bool) []byte{
		"typescript": tsDocument,
		"python":     pyDocument,
		"kotlin":     ktDocument,
		"rust":       rsDocument,
	} {
		t.Run(lang, func(t *testing.T) {
			got := rendered(t, doc(t, false))
			if d := os.Getenv("DUMP"); d != "" {
				require.NoError(t, os.WriteFile(filepath.Join(d, "go.json"), []byte(want), 0o600))
				require.NoError(t, os.WriteFile(filepath.Join(d, lang+".json"), []byte(got), 0o600))
			}
			require.Equal(t, want, got)
			require.Equal(t, wantAddon, renderedAddon(t, doc(t, true)), "the addon")
		})
	}
	// CUE has no SDK: its crate is crate.cue and the definition files it names.
	t.Run("cue", func(t *testing.T) {
		c, err := crate.ReadCUEFS(os.DirFS(acmeWeb))
		require.NoError(t, err)
		got := renderedCrate(t, c)
		if d := os.Getenv("DUMP"); d != "" {
			require.NoError(t, os.WriteFile(filepath.Join(d, "cue.json"), []byte(got), 0o600))
		}
		require.Equal(t, want, got)
		doc, err := addon.ReadCUEAddonFS(os.DirFS(acmeWeb))
		require.NoError(t, err)
		require.Equal(t, wantAddon, renderedAddon(t, doc), "the addon")
	})
}

// renderedAddon is an addon document with each crate rendered as it installs.
func renderedAddon(t *testing.T, doc []byte) string {
	var a struct {
		Addon, Version, Description string
		Crates                      []json.RawMessage
	}
	require.NoError(t, json.Unmarshal(doc, &a))
	out := []string{a.Addon, a.Version, a.Description}
	for _, c := range a.Crates {
		out = append(out, rendered(t, c))
	}
	return strings.Join(out, "\n---\n")
}

// The addon is an addon however it is written: written out as a directory,
// it loads as the controller loads one, and installs acme-web with its args
// as the install values. Written in CUE it may also ship its crate as the
// CUE tree itself.
func TestAddonFromSDK(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableCrateComponent, true)
	write := func(t *testing.T, doc []byte) string {
		dir := filepath.Join(t.TempDir(), "acme-web")
		require.NoError(t, addon.WriteDocumentDir(doc, dir))
		return dir
	}
	cueDoc, err := addon.ReadCUEAddonFS(os.DirFS(acmeWeb))
	require.NoError(t, err)
	want := renderedCrate(t, installedCrate(t, write(t, goDocument(t, true))))
	for name, dir := range map[string]func(t *testing.T) string{
		"go":  func(t *testing.T) string { return write(t, goDocument(t, true)) },
		"cue": func(t *testing.T) string { return write(t, cueDoc) },
		"cue tree": func(t *testing.T) string {
			dir := write(t, cueDoc)
			crateDir := filepath.Join(dir, addon.CratesDirName, acmeWeb)
			require.NoError(t, os.RemoveAll(crateDir))
			require.NoError(t, os.CopyFS(filepath.Join(crateDir, "cue"), os.DirFS(filepath.Join(acmeWeb, "cue"))))
			for _, f := range []string{crate.CUEFileName, "naming.cue"} {
				bs, err := os.ReadFile(filepath.Join(acmeWeb, f))
				require.NoError(t, err)
				require.NoError(t, os.WriteFile(filepath.Join(crateDir, f), bs, 0o600))
			}
			return dir
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := dir(t)
			param, err := os.ReadFile(filepath.Join(dir, addon.GlobalParameterFileName))
			require.NoError(t, err)
			require.Equal(t, `parameter: {
	// +usage=The team that owns the platform
	team: *"platform" | string
	// +usage=The service tier
	tier: *"standard" | string
}
`, string(param))
			require.Equal(t, want, renderedCrate(t, installedCrate(t, dir)))

			comps, err := inlineCrateComponents(installPackage(t, dir), map[string]any{"team": "payments"})
			require.NoError(t, err)
			objects := func(c common.ApplicationComponent) ([]map[string]interface{}, []string) {
				var props struct {
					Objects []map[string]interface{} `json:"objects"`
				}
				require.NoError(t, json.Unmarshal(c.Properties.Raw, &props))
				var names []string
				for _, o := range props.Objects {
					names = append(names, o["kind"].(string)+"/"+o["metadata"].(map[string]interface{})["name"].(string))
				}
				return props.Objects, names
			}
			// The members the crate's Application renders with install, and are
			// checked by a dry run, ahead of it: a component of their own it waits on.
			require.Len(t, comps, 2)
			_, boot := objects(comps[0])
			require.Equal(t, "crate-acme-web-bootstrap", comps[0].Name)
			require.Equal(t, []string{"Definition/acme-web-install", "SourceDefinition/acme-web-v2-enabled"}, boot)
			app, names := objects(comps[1])
			require.Equal(t, "crate-acme-web", comps[1].Name)
			require.Equal(t, []string{"crate-acme-web-bootstrap"}, comps[1].DependsOn)
			require.Equal(t, []string{"Application/crate-acme-web"}, names)
			bs, err := json.Marshal(app[0])
			require.NoError(t, err)
			require.Contains(t, string(bs), `"name":"acme-web-install","properties":{"team":"payments","tier":"standard"},"type":"acme-web-install"`)
		})
	}
}

// renderWith is the owned Application of c installed into namespace with
// params for its parameters.
func renderWith(c *crate.Crate, namespace string, params map[string]any) (map[string]interface{}, error) {
	decided, err := crate.Decide(installCtx(namespace), c, crate.Install{Parameters: params, Namespace: namespace}, velacuex.ConditionCompiler.Get())
	if err != nil {
		return nil, err
	}
	return craterender.RenderApplication(decided, namespace, nil)
}

// inlineCrateComponents are the components the addon pkg's inline crates
// add to its Application when it is enabled with args, as vela-core renders
// them on a hub that reports nothing.
func inlineCrateComponents(pkg *addon.InstallPackage, args map[string]any) ([]common.ApplicationComponent, error) {
	ctx := installCtx("vela-system")
	plan, err := addon.PlanAddon(ctx, pkg, args)
	if err != nil {
		return nil, err
	}
	hub := func() (crate.Cluster, crate.Facts, error) { return crate.Cluster{}, crate.Facts{}, nil }
	return addon.RenderInlineCrateComponents(pkg, nil, nil, "vela-system", nil,
		addon.NewCrateDecider(ctx, "vela-system", plan, hub, nil), nil, addon.NewCrateResolver(ctx, nil, nil))
}

// installPackage is the addon in dir as the controller loads it.
func installPackage(t *testing.T, dir string) *addon.InstallPackage {
	pkg, err := addon.LoadLocalInstallPackage(acmeWeb, dir)
	require.NoError(t, err)
	return pkg
}

// installedCrate is the one crate the addon in dir installs.
func installedCrate(t *testing.T, dir string) *crate.Crate {
	pkg := installPackage(t, dir)
	require.Len(t, pkg.InlineCrates, 1)
	return pkg.InlineCrates[0]
}

// A crate whose line has a condition reads it through source expressions,
// so its Application opts in to them; without the opt-in, admission refuses
// it once expressions are opt-in.
func TestConditionalCrateOptsInToExpressions(t *testing.T) {
	c, err := crate.ReadDocument(goDocument(t, false))
	require.NoError(t, err)
	app, err := renderWith(c, "vela-system", map[string]any{"team": "payments"})
	require.NoError(t, err)
	annos := app["metadata"].(map[string]interface{})["annotations"].(map[string]interface{})
	require.Equal(t, "true", annos[oam.AnnotationCelExpressions])
}

// A line's live condition is stored under its crate's name for it, and its
// output's cache key is derived from that name, as admission derives it.
func TestConditionKeyIsItsStoredName(t *testing.T) {
	c, err := crate.ReadDocument(goDocument(t, false))
	require.NoError(t, err)
	decided, err := crate.Decide(installCtx("vela-system"), c, crate.Install{Parameters: map[string]any{"team": "payments"}, Namespace: "vela-system"}, velacuex.ConditionCompiler.Get())
	require.NoError(t, err)
	require.Equal(t, crate.ConditionSourceName("acme-web", "v2"), decided.Lines["v2"].ConditionSource)
	var found bool
	for _, o := range decided.Bootstrap {
		if o["kind"] != "SourceDefinition" {
			continue
		}
		found = true
		tmpl := o["spec"].(map[string]interface{})["schematic"].(map[string]interface{})["cue"].(map[string]interface{})["template"].(string)
		require.Contains(t, tmpl, `key: "acme-web-v2-enabled-\(context.namespace)"`)
	}
	require.True(t, found)
}
