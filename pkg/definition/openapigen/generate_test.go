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
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
)

// generateGitHub generates the GitHub testdata, served at baseURL when one
// is given.
func generateGitHub(t *testing.T, baseURL ...string) (map[string][]byte, []byte) {
	t.Helper()
	doc, err := LoadSpec("testdata/github/spec.json")
	require.NoError(t, err)
	cfg, err := LoadConfig("testdata/github/config.yaml")
	require.NoError(t, err)
	if len(baseURL) > 0 {
		cfg.BaseURL = baseURL[0]
	}
	out, err := Generate(doc, cfg)
	require.NoError(t, err)
	pkg, err := GeneratePackage(doc, cfg)
	require.NoError(t, err)
	return out, pkg
}

func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		require.NoError(t, os.WriteFile(path, got, 0o600))
	}
	want, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, string(want), string(got))
}

// TestGenerateGolden pins the generated definition; UPDATE_GOLDEN=1 rewrites it.
func TestGenerateGolden(t *testing.T) {
	out, pkg := generateGitHub(t)
	golden(t, "github/github-repository.cue", out["github-repository"])
	golden(t, "github/package.cue", pkg)
	require.NoError(t, compiles(t, out["github-repository"], "github/repos", pkg))
}

// A baseURL replaces the document's server whole, so one without the API's
// path reaches the wrong place: its usage says so.
func TestBaseURLSaysItReplacesTheWholeServer(t *testing.T) {
	gh, _ := generateGitHub(t)
	db, _ := generateDBaaS(t)
	for name, src := range map[string][]byte{"github-repository": gh["github-repository"], "dbaas-database": db["dbaas-database"], "dbaas-database-info": db["dbaas-database-info"]} {
		require.Contains(t, string(src), "the whole server address, with the API's path (such as https://git.example.com/api/v1)", name)
	}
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
	pkg, err := GeneratePackage(doc, cfg)
	require.NoError(t, err)
	require.NoError(t, compiles(t, out["petstore-pet"], "petstore", pkg))
	require.Contains(t, string(out["petstore-pet"]), `petstore.#GetPet & {client: _client, path: {storeId: _id.storeId, petId: _id.petId}}`)
}

func TestSuggestFindsGitHubWebhooksButNotRepositories(t *testing.T) {
	doc, err := LoadSpec("testdata/github/spec.json")
	require.NoError(t, err)
	// Webhooks follow the shape and are found, as the config spells them;
	// repositories do not, and are not.
	cfg, err := LoadConfig("testdata/github/config.yaml")
	require.NoError(t, err)
	written := cfg.Resources["github-repository-webhook"]
	written.Description, written.Outputs = "", nil
	require.Equal(t, map[string]Resource{"github-hook": written}, Suggest(doc, "github").Resources)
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
	pkg, err := GeneratePackage(doc, cfg)
	require.NoError(t, err)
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
		if err := compiles(t, out[name], "api", pkg); err != nil {
			t.Logf("%s: compile: %v", name, err)
			failed++
		}
	}
	t.Logf("%d resources, %d failed, package %d bytes", len(cfg.Resources), failed, len(pkg))
	require.Zero(t, failed)
}

// TestPackageFromTags generates the Package for every operation under
// OPENAPIGEN_TAGS (comma-separated) of the document at OPENAPIGEN_SPEC, and
// times a compile that imports it.
func TestPackageFromTags(t *testing.T) {
	path, tags := os.Getenv("OPENAPIGEN_SPEC"), os.Getenv("OPENAPIGEN_TAGS")
	if path == "" || tags == "" {
		t.Skip("OPENAPIGEN_SPEC and OPENAPIGEN_TAGS are not set")
	}
	doc, err := LoadSpec(path)
	require.NoError(t, err)
	cfg := &Config{API: "api", Package: Package{Path: "api/tags", Tags: strings.Split(tags, ",")}, Auth: Auth{Value: "x"},
		Resources: map[string]Resource{}}
	pkg, err := GeneratePackage(doc, cfg)
	require.NoError(t, err)
	compiler := newCompiler(t, "http://unused", "api/tags", pkg)
	start := time.Now()
	v, err := compiler.CompileStringWithOptions(context.Background(), "import \"api/tags\"\nx: tags.#Client\n", cuex.DisableResolveProviderFunctions{})
	require.NoError(t, err)
	require.NoError(t, v.Err())
	t.Logf("%d functions, %d bytes, import compiled in %s", strings.Count(string(pkg), ": #Call & {"), len(pkg), time.Since(start))
}

// A resource's onDeleteFailure reaches #delete; without it, #delete holds.
func TestOnDeleteFailureReachesDelete(t *testing.T) {
	doc, err := LoadSpec("testdata/github/spec.json")
	require.NoError(t, err)
	cfg, err := LoadConfig("testdata/github/config.yaml")
	require.NoError(t, err)
	res := cfg.Resources["github-repository"]
	res.OnDeleteFailure = &DeletePolicy{Timeout: "10m", OnTimeout: "orphan"}
	cfg.Resources["github-repository"] = res
	out, err := Generate(doc, cfg)
	require.NoError(t, err)
	require.Contains(t, string(out["github-repository"]), "timeout:   \"10m\"\n\t\tonTimeout: \"orphan\"")

	res.OnDeleteFailure = &DeletePolicy{Timeout: "10m", OnTimeout: "keep"}
	cfg.Resources["github-repository"] = res
	_, err = Generate(doc, cfg)
	require.ErrorContains(t, err, "onDeleteFailure.onTimeout must be orphan")
}

func TestAuthSchemeConfig(t *testing.T) {
	doc, err := LoadSpec("testdata/dbaas/spec.yaml")
	require.NoError(t, err)
	cfg, err := LoadConfig("testdata/dbaas/config.yaml")
	require.NoError(t, err)

	cfg.Auth = Auth{Scheme: "kerberos"}
	_, err = Generate(doc, cfg)
	require.ErrorContains(t, err, `auth.scheme "kerberos" is not one of`)

	cfg.Auth = Auth{Scheme: "http-bearer", Value: "Bearer {token}"}
	_, err = Generate(doc, cfg)
	require.ErrorContains(t, err, "exclusive")

	cfg.Auth = Auth{}
	_, err = Generate(doc, cfg)
	require.ErrorContains(t, err, "auth.scheme or auth.value is required")

	// A scheme reads no Config into CUE, in resources and sources alike.
	cfg.Auth = Auth{Scheme: "oauth2-client-credentials"}
	out, err := Generate(doc, cfg)
	require.NoError(t, err)
	require.NotEmpty(t, out)
	for name, src := range out {
		require.NotContains(t, string(src), "_cred", name)
		require.NotContains(t, string(src), `"vela/config"`, name)
		require.NotContains(t, string(src), `"vela/velaconfig"`, name)
		require.Contains(t, string(src), "credentials: parameter.credentials", name)
	}
}
