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
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// An addon carrying a crate decompiles to a program in every SDK that
// builds the crate itself, and each program publishes an addon installing
// as the original does, whose code is the code it was published from.
func TestAddonWithCratesInEveryLanguage(t *testing.T) {
	addonInEveryLanguage(t, "a-acme-web", goDocument(t, true))
}

// An addon whose crate has a package of functions is code in every SDK too,
// and installs the package's server with the crate.
func TestAddonWithCrateFunctionsInEveryLanguage(t *testing.T) {
	var d map[string]any
	require.NoError(t, json.Unmarshal(goDocument(t, true), &d))
	l := d["crates"].([]any)[0].(map[string]any)["lines"].([]any)[0].(map[string]any)
	l["packages"] = append(asList(l["packages"]), map[string]any{
		"name": "hello", "server": map[string]any{"image": "example.com/hello:1.0.0"},
		"functions": []any{map[string]any{"name": "ping"}},
	})
	doc, err := json.Marshal(d)
	require.NoError(t, err)
	want := renderedAddon(t, doc)
	for _, s := range []string{`"kind": "Deployment"`, `"VELA_PACKAGE"`, `"crate.oam.dev/server"`} {
		require.Contains(t, want, s)
	}
	addonInEveryLanguage(t, "a-acme-web-functions", doc)
}

// addonInEveryLanguage decompiles the addon doc to a program in every SDK
// that publishes an addon installing as doc does, whose code is the code it
// was published from.
func addonInEveryLanguage(t *testing.T, key string, doc []byte) {
	bindings := treeBindings(t)
	root := fmt.Sprintf("zz-addon-crates-%d", os.Getpid())
	require.NoError(t, os.MkdirAll(root, 0o750))
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	files, _ := decompiledAddon(t, root, key, doc, bindings)
	for p, src := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
		require.NoError(t, os.WriteFile(p, []byte(src), 0o600))
	}
	require.NoError(t, os.WriteFile(filepath.Join(root, "Cargo.toml"), []byte("[package]\nname = \"addon-crates\"\nversion = \"0.1.0\"\nedition = \"2024\"\npublish = false\n\n[[bin]]\nname = \""+key+"\"\npath = \""+key+"/rs/main.rs\"\n\n[dependencies]\nvela-definitions = { path = \"../../rust\" }\n"), 0o600))
	cases := []treeCase{{key: key, doc: doc, program: "addon"}}
	want := renderedAddon(t, doc)
	for lang, run := range map[string]func(*testing.T, string, []treeCase) map[string][]byte{
		"go": goCratesIn, "typescript": tsCratesIn, "python": pyCratesIn, "kotlin": ktCratesIn, "rust": rsCratesIn,
	} {
		t.Run(lang, func(t *testing.T) {
			got, ok := run(t, root, cases)[key]
			if !ok {
				t.Skipf("no %s toolchain", lang)
			}
			require.Equal(t, want, renderedAddon(t, got), "the addon %s publishes installs as the original", lang)
			again, _ := decompiledAddon(t, root, key, got, bindings)
			for p, src := range files {
				require.Equal(t, uncommentedCode(src), uncommentedCode(again[p]), "%s decompiles from %s's publish as it was", p, lang)
			}
		})
	}
}
