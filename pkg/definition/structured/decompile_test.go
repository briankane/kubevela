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
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/ast/astutil"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"cuelang.org/go/cue/token"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"github.com/oam-dev/kubevela/pkg/definition/sdk/ported"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// Every port's document, decompiled, is code in every SDK that publishes the
// same definition again: as the same CUE from Go, whose document it is, and
// from the others with their fields in their own order.
func TestDecompiledPortsRoundTrip(t *testing.T) {
	bindings := packageBindings(t)
	want := map[string][]byte{}
	codes := map[string]*structured.SDKCode{}
	for n, publish := range ported.Definitions {
		doc, err := publish()
		require.NoError(t, err, n)
		want[n] = doc
		code, err := structured.Decompile(doc, bindings)
		require.NoError(t, err, n)
		require.Empty(t, code.Raw, "%s decompiles through the raw escape", n)
		codes[n] = code
	}
	for n, c := range rawCases {
		doc, err := c.publish()
		require.NoError(t, err, n)
		want[n] = doc
		code, err := structured.Decompile(doc, bindings)
		require.NoError(t, err, n)
		require.Equal(t, c.raw, code.Raw, n)
		codes[n] = code
	}
	requirePublishedAgain(t, codes, want)
}

// Every port as a Definition stores it, its spec, joins back into a file
// that reads as the same spec, and decompiles to code in every SDK that
// publishes the port's document again.
func TestDecompiledDefinitionsRoundTrip(t *testing.T) {
	bindings := packageBindings(t)
	compile := func(s string) (cue.Value, error) {
		return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	}
	want := map[string][]byte{}
	codes := map[string]*structured.SDKCode{}
	for n, src := range allPorts(t) {
		spec, _, err := structured.Read(src, compile)
		if errors.Is(err, structured.ErrNotSynthesized) {
			continue
		}
		require.NoError(t, err, n)
		joined, err := structured.Join(spec)
		require.NoError(t, err, n)
		again, _, err := structured.Read(joined, compile)
		require.NoError(t, err, "%s joined:\n%s", n, joined)
		require.Equal(t, spec, again, "%s joined:\n%s", n, joined)
		code, err := structured.DecompileDefinition(spec, bindings)
		require.NoError(t, err, n)
		require.Empty(t, code.Raw, "%s decompiles through the raw escape", n)
		codes[n] = code
		doc, err := ported.Definitions[n]()
		require.NoError(t, err, n)
		want[n] = doc
	}
	t.Logf("%d of the ports are roles a Definition stores", len(codes))
	require.NotEmpty(t, codes)
	requirePublishedAgain(t, codes, want)
}

// requirePublishedAgain builds and runs codes in every SDK whose toolchain
// is here, and requires each to publish the definition want holds for it.
func requirePublishedAgain(t *testing.T, codes map[string]*structured.SDKCode, want map[string][]byte) {
	docs := publishedDocs(t, codes)
	for _, lang := range sdkLanguages {
		if len(docs[lang]) == 0 {
			continue
		}
		t.Run(lang, func(t *testing.T) {
			require.Len(t, docs[lang], len(want))
			var differ []string
			for n, doc := range docs[lang] {
				if !sameDefinition(t, lang, want[n], doc) {
					differ = append(differ, n)
				}
			}
			sort.Strings(differ)
			require.Empty(t, differ, "published a different definition")
		})
	}
}

var sdkLanguages = []string{"go", "typescript", "python", "kotlin", "rust"}

// publishedDocs builds and runs codes in every SDK whose toolchain is here,
// and returns what each published, by language and definition.
func publishedDocs(t *testing.T, codes map[string]*structured.SDKCode) map[string]map[string][]byte {
	// Beside ported, so each language's code reaches its SDK as ported's does.
	root, err := os.MkdirTemp("../sdk", "zz-decompiled-ported-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	for path, src := range portTree(t, root, codes) {
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
		require.NoError(t, os.WriteFile(path, []byte(src), 0o600))
	}
	for _, f := range []string{"Cargo.toml", "Cargo.lock"} {
		bs, err := os.ReadFile(filepath.Join(portedDir, "rs", f))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(root, "rs", f), bs, 0o600))
	}
	docs := map[string]map[string][]byte{"go": {}, "typescript": {}, "python": {}, "kotlin": {}, "rust": {}}
	goDocs(t, root, docs["go"])
	tsDocs(t, root, docs["typescript"])
	pyDocs(t, root, docs["python"])
	ktDocs(t, root, docs["kotlin"])
	rsDocs(t, root, docs["rust"])
	return docs
}

// rawCases are definitions written through the SDKs' raw escapes, each with
// the parts its decompiled code still writes as raw CUE: none where the SDKs
// have a term for it.
var rawCases = map[string]struct {
	publish func() ([]byte, error)
	raw     []string
}{
	"raw-integer-division": {rawTrait("raw-integer-division", sdk.Obj{
		{"div", sdk.Raw("(parameter.replicas * 2) div 3")},
		{"mod", sdk.Raw("parameter.replicas mod 2")},
		{"quo", sdk.Raw("-parameter.replicas quo 2")},
		{"rem", sdk.Raw("-parameter.replicas rem 2")},
	}), nil},
	"raw-slices": {rawTrait("raw-slices", sdk.Obj{
		{"both", sdk.Raw("parameter.hosts[1:3]")},
		{"from", sdk.Raw("parameter.hosts[1:]")},
		{"to", sdk.Raw("parameter.hosts[:parameter.replicas]")},
	}), nil},
	"raw-bottom": {rawTrait("raw-bottom", sdk.Obj{
		{sdk.If(sdk.Gt(sdk.P("replicas"), 9)), sdk.Obj{{"tooMany", sdk.Raw("_|_")}}},
	}), nil},
	"raw-bytes": {rawTrait("raw-bytes", sdk.Obj{
		{"plain", sdk.Raw(`'hello'`)},
		{"escaped", sdk.Raw(`'it\'s\n\ta \\ path'`)},
		{"unicode", sdk.Raw(`'héllo'`)},
		{"control", sdk.Raw(`'\x00'`)},
	}), []string{`'\x00'`}},
	"raw-param": {func() ([]byte, error) {
		return sdk.TraitDefinition{
			Name: "raw-param",
			Params: sdk.Decl(sdk.Obj{
				{"ports", sdk.RawParam("[...int & >0 & <65536]")},
			}),
			More: sdk.Obj{{"patch", sdk.Obj{{"spec", sdk.Obj{{"ports", sdk.P("ports")}}}}}},
		}.Publish()
	}, nil},
}

// rawTrait publishes a trait patching spec, with the parameters the raw
// cases read.
func rawTrait(name string, spec sdk.Obj) func() ([]byte, error) {
	return func() ([]byte, error) {
		return sdk.TraitDefinition{
			Name: name,
			Params: sdk.Decl(sdk.Obj{
				{"replicas", sdk.Int().Default(3)},
				{"hosts", sdk.ListOf(sdk.String()).Optional()},
			}),
			More: sdk.Obj{{"patch", sdk.Obj{{"spec", spec}}}},
		}.Publish()
	}
}

// sameDefinition is whether got is the definition want is: the same CUE, in
// which the SDKs bracket every operation they write. Go writes an object's
// fields as want does, and the others in any order.
func sameDefinition(t *testing.T, lang string, want, got []byte) bool {
	if bytes.Equal(bytes.TrimSpace(want), bytes.TrimSpace(got)) {
		return true
	}
	sortFields := lang != "go"
	return canonicalDoc(t, want, sortFields) == canonicalDoc(t, got, sortFields)
}

// canonicalDoc is the CUE a document reads as, with every operand that is
// itself an operation bracketed and no other brackets, and, where
// sortFields is set, each run of fields sorted by label.
func canonicalDoc(t *testing.T, doc []byte, sortFields bool) string {
	src, err := structured.FromJSON(doc)
	require.NoError(t, err)
	return canonicalCUE(t, src, sortFields)
}

func canonicalCUE(t *testing.T, src string, sortFields bool) string {
	f, err := parser.ParseFile("doc.cue", src)
	require.NoError(t, err)
	astutil.Apply(f, nil, func(c astutil.Cursor) bool {
		switch x := c.Node().(type) {
		case *ast.ParenExpr:
			// A bracketed label, (k): v, is a dynamic field, not a grouping.
			if f, ok := c.Parent().Node().(*ast.Field); !ok || f.Label != ast.Label(x) {
				c.Replace(x.X)
			}
		case *ast.BinaryExpr:
			x.X, x.Y = bracketed(x.X), bracketed(x.Y)
		case *ast.UnaryExpr:
			x.X = bracketed(x.X)
			ast.SetPos(x, token.NoPos)
		case *ast.StructLit:
			if sortFields {
				sortFieldRuns(x.Elts)
			}
		}
		return true
	})
	if sortFields {
		sortFieldRuns(f.Decls)
	}
	bs, err := format.Node(f)
	require.NoError(t, err)
	return string(bs)
}

// Brackets that group nothing compare equal; ones that change what groups
// with what do not.
func TestCanonicalBrackets(t *testing.T) {
	same := func(a, b string) bool { return canonicalCUE(t, a, false) == canonicalCUE(t, b, false) }
	require.True(t, same("x: (a mod 2)", "x: a mod 2"))
	require.True(t, same("x: ((a * 2)) div 3", "x: (a * 2) div 3"))
	require.True(t, same("x: (-a) quo 2", "x: -a quo 2"))
	require.True(t, same("x: {(k): 1}", "x: {(k): 1}"))
	require.False(t, same("x: (a + 2) * 3", "x: a + 2 * 3"))
	require.False(t, same("x: a - (b - c)", "x: a - b - c"))
}

// bracketed is e in brackets where it is an operation.
func bracketed(e ast.Expr) ast.Expr {
	switch e.(type) {
	case *ast.BinaryExpr, *ast.UnaryExpr:
		return &ast.ParenExpr{X: e}
	}
	return e
}

// sortFieldRuns sorts each run of consecutive fields by label, leaving what
// is between them, whose order can matter, where it is.
func sortFieldRuns(elts []ast.Decl) {
	label := func(d ast.Decl) string {
		f := d.(*ast.Field)
		s, _, _ := ast.LabelName(f.Label)
		return s
	}
	for i := 0; i < len(elts); {
		if _, ok := elts[i].(*ast.Field); !ok {
			i++
			continue
		}
		j := i
		for j < len(elts) {
			if _, ok := elts[j].(*ast.Field); !ok {
				break
			}
			j++
		}
		run := elts[i:j]
		sort.SliceStable(run, func(a, b int) bool { return label(run[a]) < label(run[b]) })
		for _, d := range run {
			ast.SetPos(d, token.NoPos)
		}
		i = j
	}
}

// goDocs runs the Go ports under root, through a main printing each by name.
func goDocs(t *testing.T, root string, out map[string][]byte) {
	pkg, err := filepath.Abs(root)
	require.NoError(t, err)
	mod, err := filepath.Abs("../../..")
	require.NoError(t, err)
	rel, err := filepath.Rel(mod, pkg)
	require.NoError(t, err)
	main := filepath.Join(root, "cmd", "main.go")
	require.NoError(t, os.MkdirAll(filepath.Dir(main), 0o750))
	require.NoError(t, os.WriteFile(main, []byte(`package main

import (
	"fmt"

	ported "github.com/oam-dev/kubevela/`+filepath.ToSlash(rel)+`"
)

func main() {
	for n, publish := range ported.Definitions {
		doc, err := publish()
		if err != nil {
			panic(n + ": " + err.Error())
		}
		fmt.Printf("%s\t%s\n", n, doc)
	}
}
`), 0o600))
	cmd := exec.Command("go", "run", "./"+filepath.ToSlash(filepath.Join(rel, "cmd")))
	cmd.Dir = mod
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	lines, err := cmd.Output()
	require.NoError(t, err, stderr.String())
	for _, line := range strings.Split(strings.TrimSpace(string(lines)), "\n") {
		name, doc, ok := strings.Cut(line, "\t")
		require.True(t, ok, line)
		out[name] = []byte(doc)
	}
}
