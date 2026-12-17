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

package openapigen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func generateGitHub(t *testing.T) map[string][]byte {
	t.Helper()
	doc, err := LoadSpec("testdata/github/spec.json")
	require.NoError(t, err)
	cfg, err := LoadConfig("testdata/github/config.yaml")
	require.NoError(t, err)
	out, err := Generate(doc, cfg)
	require.NoError(t, err)
	return out
}

// TestGenerateGolden pins the generated definition; UPDATE_GOLDEN=1 rewrites it.
func TestGenerateGolden(t *testing.T) {
	out := generateGitHub(t)
	golden := filepath.Join("testdata", "github", "github-repository.cue")
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		require.NoError(t, os.WriteFile(golden, out["github-repository"], 0o600))
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(want), string(out["github-repository"]))
	require.NoError(t, compiles(out["github-repository"]))
}

func TestSuggestFindsRESTfulResources(t *testing.T) {
	doc, err := LoadSpec("testdata/petstore/spec.yaml")
	require.NoError(t, err)
	cfg := Suggest(doc, "petstore")
	require.Equal(t, map[string]Resource{
		"petstore-pet": {
			Create: "POST /stores/{storeId}/pets",
			Read:   "GET /stores/{storeId}/pets/{petId}",
			Update: "PATCH /stores/{storeId}/pets/{petId}",
			Delete: "DELETE /stores/{storeId}/pets/{petId}",
			ID:     map[string]string{"storeId": "parameter.storeId", "petId": "id"},
		},
	}, cfg.Resources)

	// What it proposes generates.
	out, err := Generate(doc, cfg)
	require.NoError(t, err)
	require.NoError(t, compiles(out["petstore-pet"]))
	require.Contains(t, string(out["petstore-pet"]), `url: "\(_api.base)/stores/\(net.PathEscape(_id.storeId))/pets/\(net.PathEscape(_id.petId))"`)
}

func TestSuggestLeavesGitHubRepositoriesToTheConfig(t *testing.T) {
	doc, err := LoadSpec("testdata/github/spec.json")
	require.NoError(t, err)
	require.Empty(t, Suggest(doc, "github").Resources)
}

// TestGenerateFromSpec generates and compiles everything --suggest proposes
// for the document at OPENAPIGEN_SPEC, such as GitHub's full description.
func TestGenerateFromSpec(t *testing.T) {
	path := os.Getenv("OPENAPIGEN_SPEC")
	if path == "" {
		t.Skip("OPENAPIGEN_SPEC is not set")
	}
	doc, err := LoadSpec(path)
	require.NoError(t, err)
	cfg := Suggest(doc, "api")
	failed := 0
	for _, name := range sortedKeys(cfg.Resources) {
		one := *cfg
		one.Resources = map[string]Resource{name: cfg.Resources[name]}
		out, err := Generate(doc, &one)
		if err != nil {
			t.Logf("%s: generate: %v", name, err)
			failed++
			continue
		}
		if err := compiles(out[name]); err != nil {
			t.Logf("%s: compile: %v", name, err)
			failed++
		}
	}
	t.Logf("%d resources, %d failed", len(cfg.Resources), failed)
	require.Zero(t, failed)
}
