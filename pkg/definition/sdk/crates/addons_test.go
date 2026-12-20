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
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	cueformat "cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	pkgcuex "github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v2"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	oamcommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/addon"
	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// addonRender is what an addon directory installs, rendered offline with no
// args: the parts an enable reads.
func addonRender(t *testing.T, name, dir string) (string, error) {
	pkg, err := addon.LoadLocalInstallPackage(name, dir)
	if err != nil {
		return "", err
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	app, aux, err := addon.RenderApp(context.Background(), pkg, cli, map[string]interface{}{})
	if err != nil {
		return "", err
	}
	comps, err := crateComponents(pkg, app)
	if err != nil {
		return "", err
	}
	crates, err := definitionsByShape(t, comps)
	if err != nil {
		return "", err
	}
	defs, err := addon.RenderDefinitions(pkg, nil)
	if err != nil {
		return "", err
	}
	schemas, err := addon.RenderDefinitionSchema(pkg)
	if err != nil {
		return "", err
	}
	views, err := addon.RenderViews(context.Background(), pkg)
	if err != nil {
		return "", err
	}
	configs, err := addon.RenderConfigTemplates(context.Background(), pkg, cli)
	if err != nil {
		return "", err
	}
	shapes := make([]any, 0, len(defs))
	for _, d := range defs {
		shapes = append(shapes, definitionShape(t, d.Object))
	}
	// The loader installs YAML definitions before CUE ones; the order means
	// nothing.
	sort.Slice(shapes, func(i, j int) bool { return fmt.Sprint(shapes[i]) < fmt.Sprint(shapes[j]) })
	bs, err := json.Marshal(map[string]any{
		"meta": pkg.Meta, "app": app.Spec, "aux": aux, "crates": crates, "definitions": shapes,
		"schemas": schemas, "views": views, "configs": configs,
	})
	return string(bs), err
}

// crateComponents are the components an addon's crates add to its
// Application, imported and inline, as an enable adds them.
func crateComponents(pkg *addon.InstallPackage, app *v1beta1.Application) ([]oamcommon.ApplicationComponent, error) {
	imported, err := addon.RenderCrateComponents(pkg, app.Spec.Components, nil, app.Spec.Policies, nil)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	plan, err := addon.PlanAddon(ctx, pkg, map[string]any{})
	if err != nil {
		return nil, err
	}
	hub := func() (crate.Cluster, crate.Facts, error) { return crate.Cluster{}, crate.Facts{}, nil }
	inline, err := addon.RenderInlineCrateComponents(pkg, append(append([]oamcommon.ApplicationComponent{}, app.Spec.Components...), imported...), nil, "vela-system", app.Spec.Policies,
		addon.NewCrateDecider(ctx, "vela-system", plan, hub, nil), nil, addon.NewCrateResolver(ctx, nil, nil))
	if err != nil {
		return nil, err
	}
	return append(imported, inline...), nil
}

// definitionKinds are the kinds a definition installs as, legacy and v2.
var definitionKinds = map[string]bool{
	"ComponentDefinition": true, "TraitDefinition": true, "PolicyDefinition": true,
	"WorkflowStepDefinition": true, "SourceDefinition": true, "Definition": true,
}

// definitionsByShape is v as JSON data with every definition object in it,
// such as those a crate's components carry, by what it installs as: its
// role, name, namespace, labels and annotations. A legacy definition and the
// Definition written for it are one definition; their logic is the
// definition corpus's to compare.
func definitionsByShape(t *testing.T, v any) (any, error) {
	bs, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var data any
	if err := json.Unmarshal(bs, &data); err != nil {
		return nil, err
	}
	var walk func(any) any
	walk = func(x any) any {
		switch o := x.(type) {
		case map[string]any:
			if kind, _ := o["kind"].(string); definitionKinds[kind] && o["spec"] != nil {
				return installedMember(o)
			}
			for k, e := range o {
				// The version's hash covers the logic the shape leaves out.
				if s, ok := e.(string); ok && k == oam.AnnotationPublishVersion {
					if i := strings.LastIndex(s, "-"); i > 0 {
						o[k] = s[:i]
						continue
					}
				}
				o[k] = walk(e)
			}
		case []any:
			for i, e := range o {
				o[i] = walk(e)
			}
		}
		return x
	}
	return walk(data), nil
}

// roleKinds are the legacy kinds by a v2 Definition's role.
var roleKinds = map[string]string{
	"#Component": "ComponentDefinition", "#Trait": "TraitDefinition",
	"#Policy": "PolicyDefinition", "#WorkflowStep": "WorkflowStepDefinition",
	"#Source": "SourceDefinition",
}

// installedMember is a definition object by what identifies it installed.
func installedMember(o map[string]any) map[string]any {
	kind, _ := o["kind"].(string)
	if spec, ok := o["spec"].(map[string]any); ok && kind == "Definition" {
		role, _ := spec["role"].(string)
		kind = roleKinds[role]
	}
	meta, _ := o["metadata"].(map[string]any)
	return map[string]any{"kind": kind, "name": meta["name"], "namespace": meta["namespace"], "labels": meta["labels"], "annotations": meta["annotations"]}
}

// maxAddonSamples bounds the parameter samples rendered per addon.
const maxAddonSamples = 24

// appRender is the Application and auxiliary objects an addon directory
// renders with args, or the error it renders with.
func appRender(name, dir string, args map[string]interface{}) (string, error) {
	pkg, err := addon.LoadLocalInstallPackage(name, dir)
	if err != nil {
		return "", err
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	app, aux, err := addon.RenderApp(context.Background(), pkg, cli, args)
	if err != nil {
		return "", err
	}
	bs, err := json.Marshal(map[string]any{"app": app.Spec, "aux": aux})
	return string(bs), err
}

// addonSamples are args a user might enable an addon in dir with, sampled
// from its parameter.cue: the smallest, the fullest, and each variant.
func addonSamples(dir string) []map[string]interface{} {
	src, err := os.ReadFile(filepath.Join(dir, addon.GlobalParameterFileName))
	if err != nil {
		return nil
	}
	v := cuecontext.New().CompileBytes(src)
	param := v.LookupPath(cue.ParsePath("parameter"))
	if !param.Exists() {
		return nil
	}
	var out []map[string]interface{}
	for _, in := range structured.SampleInputs(param) {
		var args map[string]interface{}
		if json.Unmarshal([]byte(in), &args) != nil || len(args) == 0 {
			continue
		}
		if out = append(out, args); len(out) == maxAddonSamples {
			break
		}
	}
	return out
}

// addonDirs are the catalog addons VELA_CATALOG holds, or those of them
// VELA_ADDONS names, comma separated.
func addonDirs(t *testing.T) []string {
	root := os.Getenv("VELA_CATALOG")
	if root == "" {
		t.Skip("set VELA_CATALOG to a kubevela/catalog checkout")
	}
	only := map[string]bool{}
	for _, n := range strings.Split(os.Getenv("VELA_ADDONS"), ",") {
		if n != "" {
			only[n] = true
		}
	}
	var dirs []string
	for _, b := range []string{"addons", "experimental/addons"} {
		ents, err := os.ReadDir(filepath.Join(root, b))
		require.NoError(t, err)
		for _, e := range ents {
			if _, err := os.Stat(filepath.Join(root, b, e.Name(), "metadata.yaml")); err != nil {
				continue
			}
			if len(only) == 0 || only[e.Name()] {
				dirs = append(dirs, filepath.Join(root, b, e.Name()))
			}
		}
	}
	sort.Strings(dirs)
	return dirs
}

// decompiledAddon is an addon document's code, by path under root/key.
func decompiledAddon(t *testing.T, root, key string, doc []byte, bindings structured.Bindings) (map[string]string, []string) {
	code, err := structured.DecompileAddon(doc, bindings, structured.CrateLayout{Package: ktPackage(key), TSRoot: "../../../../ts"})
	require.NoError(t, err, key)
	license := licenseHeader(t)
	out := map[string]string{}
	for path, src := range code.Files {
		if strings.HasSuffix(path, ".go") {
			bs, err := format.Source([]byte(license + "\n" + src))
			require.NoError(t, err, "%s/%s", key, path)
			src = string(bs)
		}
		out[filepath.Join(root, key, path)] = src
	}
	return out, code.Raw
}

// Catalog addons are code in every SDK: each addon that renders offline
// reads as a document, decompiles to a program in all five languages, and
// each program publishes a document that writes back an addon rendering as
// the original does, with no args and with each parameter sample, and
// decompiles back to the same code. VELA_DUMP names a
// directory to write each mismatch's two sides to.
func TestCatalogAddonsInEveryLanguage(t *testing.T) {
	addonsInEveryLanguage(t, addonDirs(t), "zz-addons")
}

// Addons carrying crates are code in every SDK as catalog addons are: the
// crate-backed addons of the addon crate e2e suite, inline crates in each
// form and crates imported from a registry.
func TestCrateAddonsInEveryLanguage(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableCrateComponent, true)
	root := "../../../../test/e2e-addon-crate-test/testdata/addons"
	ents, err := os.ReadDir(root)
	require.NoError(t, err)
	var dirs []string
	for _, e := range ents {
		dirs = append(dirs, filepath.Join(root, e.Name()))
	}
	addonsInEveryLanguage(t, dirs, "zz-crate-addons")
}

// addonsInEveryLanguage checks each addon in dirs that renders offline round
// trips through code in every SDK, writing the code under a directory
// named for prefix.
func addonsInEveryLanguage(t *testing.T, dirs []string, prefix string) {
	pkgcuex.EnableExternalPackageForDefaultCompiler = false
	bindings := treeBindings(t)
	root := fmt.Sprintf("%s-%d", prefix, os.Getpid())
	require.NoError(t, os.MkdirAll(root, 0o750))
	t.Cleanup(func() {
		if os.Getenv("VELA_KEEP_ADDONS") == "" {
			_ = os.RemoveAll(root)
		}
	})
	var cases []treeCase
	want := map[string]string{}
	code := map[string]map[string]string{}
	raw := 0
	var bins strings.Builder
	for _, d := range dirs {
		name := filepath.Base(d)
		rendered, err := addonRender(t, name, d)
		if err != nil {
			t.Logf("%s does not render offline: %v", name, firstLine(err.Error()))
			continue
		}
		doc, _, err := addon.ReadDocumentDir(os.DirFS(d))
		require.NoError(t, err, name)
		key := "a-" + strings.ReplaceAll(name, ".", "-")
		files, r := decompiledAddon(t, root, key, doc, bindings)
		raw += len(r)
		for p, src := range files {
			require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
			require.NoError(t, os.WriteFile(p, []byte(src), 0o600))
		}
		code[key] = files
		want[key] = rendered
		cases = append(cases, treeCase{key: key, dir: d, doc: doc, program: "addon"})
		fmt.Fprintf(&bins, "\n[[bin]]\nname = %q\npath = %q\n", key, key+"/rs/main.rs")
	}
	require.NoError(t, os.WriteFile(filepath.Join(root, "Cargo.toml"), []byte("[package]\nname = \"catalog-addons\"\nversion = \"0.1.0\"\nedition = \"2024\"\npublish = false\n"+bins.String()+"\n[dependencies]\nvela-definitions = { path = \"../../rust\" }\n"), 0o600))
	t.Logf("%d addons, %d parts written through the raw escape", len(cases), raw)
	docs := map[string]map[string][]byte{
		"go": goCratesIn(t, root, cases), "typescript": tsCratesIn(t, root, cases), "python": pyCratesIn(t, root, cases),
		"kotlin": ktCratesIn(t, root, cases), "rust": rsCratesIn(t, root, cases),
	}
	for lang, got := range docs {
		if len(got) == 0 && os.Getenv("VELA_REQUIRE_ALL_SDKS") != "" {
			t.Fatalf("%s did not run", lang)
		}
	}
	var samples, refused atomic.Int64
	t.Cleanup(func() { t.Logf("%d parameter samples, %d refused by the original", samples.Load(), refused.Load()) })
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			goDoc := docs["go"][c.key]
			require.JSONEq(t, addonDoc(t, c.doc), addonDoc(t, goDoc), "go publishes the document it was decompiled from")
			out := filepath.Join(t.TempDir(), filepath.Base(c.dir))
			require.NoError(t, addon.WriteDocumentDir(goDoc, out))
			got, err := addonRender(t, filepath.Base(c.dir), out)
			require.NoError(t, err)
			if dump := os.Getenv("VELA_DUMP"); dump != "" && want[c.key] != got {
				_ = os.WriteFile(filepath.Join(dump, c.key+".want.json"), []byte(want[c.key]), 0o600)
				_ = os.WriteFile(filepath.Join(dump, c.key+".got.json"), []byte(got), 0o600)
			}
			require.JSONEq(t, want[c.key], got, "the written addon renders as the original")
			for _, args := range addonSamples(c.dir) {
				want, wantErr := appRender(filepath.Base(c.dir), c.dir, args)
				got, gotErr := appRender(filepath.Base(c.dir), out, args)
				samples.Add(1)
				if wantErr != nil {
					refused.Add(1)
					require.Error(t, gotErr, "with %v the original refuses (%v), the written addon renders", args, firstLine(wantErr.Error()))
					continue
				}
				require.NoError(t, gotErr, "with %v", args)
				require.JSONEq(t, want, got, "with %v the written addon renders as the original", args)
			}
			for _, lang := range []string{"typescript", "python", "kotlin", "rust"} {
				doc, ok := docs[lang][c.key]
				if !ok {
					continue
				}
				require.JSONEq(t, addonDoc(t, goDoc), addonDoc(t, doc), "%s publishes what go does", lang)
				if dump := os.Getenv("VELA_DUMP"); dump != "" {
					_ = os.WriteFile(filepath.Join(dump, c.key+"."+lang+".json"), doc, 0o600)
					_ = os.WriteFile(filepath.Join(dump, c.key+".go.json"), goDoc, 0o600)
				}
				again, _ := decompiledAddon(t, root, c.key, doc, bindings)
				for p, src := range code[c.key] {
					if dump := os.Getenv("VELA_DUMP"); dump != "" && uncommentedCode(src) != uncommentedCode(again[p]) {
						_ = os.WriteFile(filepath.Join(dump, lang+"-"+filepath.Base(p)+".want"), []byte(src), 0o600)
						_ = os.WriteFile(filepath.Join(dump, lang+"-"+filepath.Base(p)+".got"), []byte(again[p]), 0o600)
					}
					require.Equal(t, uncommentedCode(src), uncommentedCode(again[p]), "%s: %s decompiles from its publish as it was", lang, p)
				}
			}
		})
	}
}

// addonDoc is an addon document as WriteDocumentDir reads it, each
// definition by its shape and each crate as it installs.
func addonDoc(t *testing.T, doc []byte) string {
	var d addon.Document
	require.NoError(t, json.Unmarshal(doc, &d), string(doc))
	for i, raw := range d.Definitions {
		obj, err := crate.DefinitionObject(raw)
		require.NoError(t, err)
		d.Definitions[i], err = json.Marshal(definitionShape(t, obj))
		require.NoError(t, err)
	}
	for i, raw := range d.Crates {
		var err error
		d.Crates[i], err = json.Marshal(installShape(t, raw))
		require.NoError(t, err)
	}
	bs, err := json.Marshal(d)
	require.NoError(t, err)
	return string(bs)
}

// definitionShape is a definition as the v2 Definition it installs as, a
// legacy one converted, without its CUE source: an SDK and a tree may spell
// one definition two ways, and whether two spellings render alike is the
// definition corpus's to say, as installShape leaves it for a crate. A
// legacy definition that does not convert is itself.
func definitionShape(t *testing.T, obj map[string]interface{}) any {
	if obj["kind"] != "Definition" {
		bs, err := yaml.Marshal(obj)
		require.NoError(t, err)
		member, err := crate.LegacyMember("definition.yaml", bs)
		if err != nil {
			return canonical(t, obj)
		}
		if obj, err = crate.DefinitionObject(member); err != nil {
			return canonical(t, obj)
		}
	}
	// Every definition installs in vela-system, named or not.
	meta, _ := obj["metadata"].(map[string]interface{})
	delete(meta, "namespace")
	spec, _ := obj["spec"].(map[string]interface{})
	for k := range cueKeys {
		delete(spec, k)
	}
	// An empty alias is no alias, written as an annotation or not.
	head, _ := spec["header"].(map[string]interface{})
	if head["alias"] == "" {
		delete(head, "alias")
	}
	for k, v := range spec {
		if k != "header" {
			spec[k] = paramTypes(v)
		}
	}
	for _, m := range []map[string]interface{}{meta, head} {
		if a, ok := m["annotations"].(map[string]interface{}); ok && a["definition.oam.dev/alias"] == "" {
			delete(a, "definition.oam.dev/alias")
			if len(a) == 0 {
				delete(m, "annotations")
			}
		}
	}
	return canonical(t, obj)
}

// paramTypes is v with each type and default CUE in it as what it means.
func paramTypes(v interface{}) interface{} {
	switch x := v.(type) {
	case []interface{}:
		for i := range x {
			x[i] = paramTypes(x[i])
		}
	case map[string]interface{}:
		for k, e := range x {
			if s, ok := e.(string); ok && (k == "type" || k == "default") {
				x[k] = paramCUE(s)
			} else {
				x[k] = paramTypes(e)
			}
		}
	}
	return v
}

// paramCUE is a param's CUE as what it means: its value, and its marker
// comments (// +usage=...) in order. Layout, parens and plain comments are
// spelling. CUE reading another param is compared as written, comments
// dropped.
func paramCUE(src string) string {
	var markers []string
	for _, line := range strings.Split(src, "\n") {
		if _, c, ok := strings.Cut(line, "//"); ok {
			if c = strings.TrimSpace(c); strings.HasPrefix(c, "+") {
				markers = append(markers, c)
			}
		}
	}
	text := src
	if v := cuecontext.New().CompileString("x: " + src); v.Err() == nil {
		if bs, err := cueformat.Node(v.LookupPath(cue.ParsePath("x")).Syntax(cue.Raw(), cue.Optional(true), cue.Definitions(true))); err == nil {
			text = string(bs)
		}
	} else if e, err := parser.ParseExpr("param", src, parser.ParseComments); err == nil {
		ast.Walk(e, func(n ast.Node) bool { ast.SetComments(n, nil); return true }, nil)
		if bs, err := cueformat.Node(e); err == nil {
			text = string(bs)
		}
	}
	return text + "\n" + strings.Join(markers, "\n")
}

func firstLine(s string) string {
	first, _, _ := strings.Cut(s, "\n")
	return first
}
