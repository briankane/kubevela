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

	"github.com/oam-dev/kubevela/pkg/crate"
)

// withFunctions is the store example crate with a package of functions,
// hello, on its first line, and with caller a component calling its greet.
func withFunctions(t *testing.T, caller bool) []byte {
	doc, _, err := crate.TreeDocument(os.DirFS("../../../../docs/examples/crate/store"))
	require.NoError(t, err)
	var d map[string]any
	require.NoError(t, json.Unmarshal(doc, &d))
	l := d["lines"].([]any)[0].(map[string]any)
	l["packages"] = append(asList(l["packages"]), map[string]any{"name": "hello", "server": map[string]any{"image": "example.com/hello:1.0.0", "port": 9000}, "functions": []any{
		map[string]any{
			"name": "greet", "description": "Greet says hello.",
			"params": map[string]any{
				"name":  map[string]any{"description": "Who to greet", "required": true, "type": map[string]any{"$cue": "string"}},
				"times": map[string]any{"default": 1, "type": map[string]any{"$cue": "int"}},
			},
			"returns": map[string]any{"message": map[string]any{"required": true, "type": map[string]any{"$cue": "string"}}},
		},
		map[string]any{"name": "ping"},
	}})
	if caller {
		l["definitions"] = append(l["definitions"].([]any), map[string]any{
			"kind": "component", "name": "greeter", "imports": []any{d["crate"].(string) + "/" + l["apiVersion"].(string) + "/hello"},
			"spec": map[string]any{
				"description": "A ConfigMap holding a greeting.",
				"$let call":   map[string]any{"$cue": "hello.#Greet & {$params: {name: context.name}}"},
				"workload": map[string]any{
					"type": "autodetects.core.oam.dev",
					"resource": map[string]any{"apiVersion": "v1", "kind": "ConfigMap", "data": map[string]any{
						"greeting": map[string]any{"$cue": "call.$returns.message"},
					}},
				},
			},
		})
	}
	bs, err := json.Marshal(d)
	require.NoError(t, err)
	_, err = crate.ReadDocument(bs)
	require.NoError(t, err)
	return bs
}

func asList(v any) []any {
	l, _ := v.([]any)
	return l
}

// A crate whose line has a package of functions is code in every SDK: each
// program publishes the crate, which installs as the original does, its
// Package and functions.cue whole, and decompiles back to the same code.
func TestCrateFunctionsInEveryLanguage(t *testing.T) {
	crateFunctionsInEveryLanguage(t, "store-functions", withFunctions(t, false))
}

// A member calling its crate's own package of functions is code in every
// SDK too: the call is typed, through the package's SDK the program holds.
func TestCrateCallsItsOwnPackageInEveryLanguage(t *testing.T) {
	crateFunctionsInEveryLanguage(t, "store-calls", withFunctions(t, true))
}

func crateFunctionsInEveryLanguage(t *testing.T, key string, doc []byte) {
	bindings := treeBindings(t)
	root := fmt.Sprintf("zz-functions-%d", os.Getpid())
	require.NoError(t, os.MkdirAll(root, 0o750))
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	files := decompiledUnder(t, root, key, doc, bindings)
	for p, src := range files {
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o750))
		require.NoError(t, os.WriteFile(p, []byte(src), 0o600))
	}
	require.NoError(t, os.WriteFile(filepath.Join(root, "Cargo.toml"), []byte("[package]\nname = \"functions\"\nversion = \"0.1.0\"\nedition = \"2024\"\npublish = false\n\n[[bin]]\nname = \""+key+"\"\npath = \""+key+"/rs/main.rs\"\n\n[dependencies]\nvela-definitions = { path = \"../../rust\" }\n"), 0o600))
	cases := []treeCase{{key: key, doc: doc}}
	docs := map[string][]byte{}
	for lang, run := range map[string]func(*testing.T, string, []treeCase) map[string][]byte{
		"go": goCratesIn, "typescript": tsCratesIn, "python": pyCratesIn, "kotlin": ktCratesIn, "rust": rsCratesIn,
	} {
		got, ok := run(t, root, cases)[key]
		if !ok {
			require.Empty(t, os.Getenv("VELA_REQUIRE_ALL_SDKS"), "%s did not run", lang)
			continue
		}
		docs[lang] = got
	}
	require.Equal(t, installShape(t, doc), installShape(t, docs["go"]), "go installs as the original does")
	want := rendered(t, docs["go"])
	for lang, got := range docs {
		require.Equal(t, want, rendered(t, got), "%s publishes what go does", lang)
		again := decompiledUnder(t, root, key, got, bindings)
		for p, src := range files {
			require.Equal(t, uncommentedCode(src), uncommentedCode(again[p]), "%s decompiles from %s's publish as it was", p, lang)
		}
	}
}
