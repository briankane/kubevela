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
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/crate/crategen"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// generatedPool is the shipped definitions that decompile to SDK terms
// alone, each tried as a crate of its own; the definition corpus answers for
// the rest.
func generatedPool(t *testing.T, bindings structured.Bindings) []crategen.Member {
	files, err := filepath.Glob("../../../../vela-templates/definitions/internal/*/*.cue")
	require.NoError(t, err)
	var out []crategen.Member
	left := map[string]int{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.cue") {
			continue
		}
		bs, err := os.ReadFile(f)
		require.NoError(t, err)
		m := crategen.Member{Name: strings.TrimSuffix(filepath.Base(f), ".cue"), CUE: string(bs)}
		dir := t.TempDir()
		for p, s := range map[string]string{"_crate.cue": "crate: \"one\"\nversion: \"1.0.0\"\n", "v1/_version.cue": "apiVersion: \"v1\"\n", "v1/definitions/" + m.Name + ".cue": m.CUE} {
			require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o750))
			require.NoError(t, os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600))
		}
		doc, _, err := crate.TreeDocument(os.DirFS(dir))
		if err != nil {
			left["does not read as a crate member"]++
			continue
		}
		code, err := structured.DecompileCrate(doc, bindings, structured.CrateLayout{Package: "one"})
		if err != nil || len(code.Raw) > 0 {
			left["does not decompile to SDK terms alone"]++
			continue
		}
		out = append(out, m)
	}
	for why, n := range left {
		t.Logf("%d shipped definitions left out of the pool: %s", n, why)
	}
	t.Logf("%d shipped definitions in the pool", len(out))
	return out
}

// Generated crates are code in every SDK as written ones are:
// VELA_CRATE_GENERATED=<n> writes n random trees from shipped definitions,
// and each one's code, in all five languages, publishes the crate the tree
// is, with every line on as well as as written, and decompiles back to
// itself.
func TestGeneratedCratesPublish(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("VELA_CRATE_GENERATED"))
	if n == 0 {
		t.Skip("set VELA_CRATE_GENERATED=<count>")
	}
	bindings := treeBindings(t)
	pool := generatedPool(t, bindings)
	root := fmt.Sprintf("zz-generated-%d", os.Getpid())
	require.NoError(t, os.MkdirAll(root, 0o750))
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	var cases []treeCase
	code := map[string]map[string]string{}
	var bins strings.Builder
	for i := 0; i < n; i++ {
		key := fmt.Sprintf("g%d", i)
		dir := t.TempDir()
		_, err := crategen.Write(rand.New(rand.NewSource(int64(i))), dir, "gen"+strconv.Itoa(i), pool, crategen.Options{MaxLines: 3, MaxDefinitions: 3, MaxObjects: 2})
		require.NoError(t, err)
		doc, _, err := crate.TreeDocument(os.DirFS(dir))
		if err != nil {
			continue
		}
		files := decompiledUnder(t, root, key, doc, bindings)
		for p, src := range files {
			require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
			require.NoError(t, os.WriteFile(p, []byte(src), 0o600))
		}
		code[key] = files
		cases = append(cases, treeCase{key: key, dir: dir, doc: doc})
		fmt.Fprintf(&bins, "\n[[bin]]\nname = %q\npath = %q\n", key, key+"/rs/main.rs")
	}
	require.NoError(t, os.WriteFile(filepath.Join(root, "Cargo.toml"), []byte("[package]\nname = \"generated-crates\"\nversion = \"0.1.0\"\nedition = \"2024\"\npublish = false\n"+bins.String()+"\n[dependencies]\nvela-definitions = { path = \"../../rust\" }\n"), 0o600))
	t.Logf("%d crates", len(cases))
	docs := map[string]map[string][]byte{
		"go": goCratesIn(t, root, cases), "typescript": tsCratesIn(t, root, cases), "python": pyCratesIn(t, root, cases),
		"kotlin": ktCratesIn(t, root, cases), "rust": rsCratesIn(t, root, cases),
	}
	for lang, got := range docs {
		if len(got) == 0 && os.Getenv("VELA_REQUIRE_ALL_SDKS") != "" {
			t.Fatalf("%s did not run", lang)
		}
	}
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			goDoc := docs["go"][c.key]
			require.Equal(t, installShape(t, c.doc), installShape(t, goDoc), "go installs as the tree does")
			require.Equal(t, installShape(t, allLinesOn(t, c.doc)), installShape(t, allLinesOn(t, goDoc)), "go installs as the tree does, every line on")
			want, wantOn := rendered(t, goDoc), rendered(t, allLinesOn(t, goDoc))
			for lang, got := range docs {
				doc, ok := got[c.key]
				if !ok {
					continue
				}
				require.Equal(t, want, rendered(t, doc), "%s publishes what go does", lang)
				require.Equal(t, wantOn, rendered(t, allLinesOn(t, doc)), "%s publishes what go does, every line on", lang)
				again := decompiledUnder(t, root, c.key, doc, bindings)
				for p, src := range code[c.key] {
					require.Equal(t, uncommentedCode(src), uncommentedCode(again[p]), "%s: %s decompiles from its publish as it was", lang, p)
				}
			}
		})
	}
}
