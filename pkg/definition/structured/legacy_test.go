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
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/cuetest"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// refusedLegacy are the shipped definitions vela/definition cannot say yet,
// and why FromLegacy refuses each.
var refusedLegacy = map[string]string{
	"annotations":              "map of any names",
	"labels":                   "map of any names",
	"json-merge-patch":         "... (open)",
	"command":                  "one of several shapes",
	"container-image":          "one of several shapes",
	"container-ports":          "one of several shapes",
	"env":                      "one of several shapes",
	"securitycontext":          "one of several shapes",
	"startup-probe":            "one of several shapes",
	"apply-terraform-provider": "one of several shapes",
}

// Every other shipped legacy definition converts to a vela/definition file
// with its header and parameters, which passes its shipped tests.
func TestLegacyDefinitionsConvert(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(shipped, "*", "*.cue"))
	require.NoError(t, err)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.cue") {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(f), ".cue")
		t.Run(name, func(t *testing.T) {
			src, err := os.ReadFile(f)
			require.NoError(t, err)
			converted, err := structured.FromLegacy(string(src))
			if why, refused := refusedLegacy[name]; refused {
				require.ErrorContains(t, err, why)
				return
			}
			require.NoError(t, err)
			if d := os.Getenv("LEGACY_DUMP"); d != "" {
				_ = os.WriteFile(filepath.Join(d, name+".cue"), []byte(converted), 0o600)
			}
			shippedPort(t, name, converted, undeclaredReads[name]...)
		})
	}
}

// Every converted legacy definition decompiles to code in every SDK: what
// Go publishes passes the definition's shipped tests, and each other
// language publishes what Go does.
func TestLegacyDefinitionsDecompile(t *testing.T) {
	bindings := packageBindings(t)
	files, err := filepath.Glob(filepath.Join(shipped, "*", "*.cue"))
	require.NoError(t, err)
	codes := map[string]*structured.SDKCode{}
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".cue")
		if strings.HasSuffix(f, "_test.cue") || refusedLegacy[name] != "" {
			continue
		}
		src, err := os.ReadFile(f)
		require.NoError(t, err)
		code, err := structured.DecompileLegacy(string(src), bindings)
		require.NoError(t, err, name)
		require.Empty(t, code.Raw, "%s decompiles through the raw escape", name)
		codes[name] = code
	}
	docs := publishedDocs(t, codes)
	require.Len(t, docs["go"], len(codes))
	t.Run("go", func(t *testing.T) {
		// A fresh cluster: a case's own namespaces outlive it, as nothing on
		// the test API server finishes deleting a namespace.
		require.NoError(t, cuetest.StopExecCluster())
		for n, doc := range docs["go"] {
			t.Run(n, func(t *testing.T) {
				src, err := structured.FromJSON(doc)
				require.NoError(t, err)
				shippedPort(t, n, src, undeclaredReads[n]...)
			})
		}
	})
	for _, lang := range sdkLanguages[1:] {
		if len(docs[lang]) == 0 {
			continue
		}
		t.Run(lang, func(t *testing.T) {
			require.Len(t, docs[lang], len(codes))
			var differ []string
			for n, doc := range docs[lang] {
				if !sameDefinition(t, lang, docs["go"][n], doc) {
					differ = append(differ, n)
				}
			}
			sort.Strings(differ)
			require.Empty(t, differ, "published a different definition from Go")
		})
	}
}

// undeclaredReads are the parameters a shipped template reads but does not
// declare, by definition: FromLegacy declares them.
var undeclaredReads = map[string][]string{"crate": {"namespace"}}
