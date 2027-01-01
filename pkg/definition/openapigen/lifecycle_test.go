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
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/cue/cuex/providers"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/pkg/util/httpauth"
	"github.com/kubevela/pkg/util/runtime"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
	di "github.com/oam-dev/kubevela/pkg/registry"
)

// fakeGitHub serves the four repository operations from memory, the way
// GitHub answers them, and logs every call.
type fakeGitHub struct {
	mu     sync.Mutex
	repos  map[string]map[string]any // "owner/name"
	hooks  map[string]map[string]any // "owner/name/id"
	nextID int
	calls  []string
	// failCreate answers every create with this status when set.
	failCreate int
	// failDelete and failRead answer every repository delete or read with
	// refusal when set.
	failDelete, failRead *refusal
}

// refusal is a failed answer: its status and the body as sent.
type refusal struct {
	status int
	body   string
}

func newFakeGitHub() *fakeGitHub {
	return &fakeGitHub{repos: map[string]map[string]any{}, hooks: map[string]map[string]any{}, nextID: 100}
}

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)
	if r.Header.Get("Authorization") != "Bearer t0k" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	reply := func(code int, body any) {
		w.WriteHeader(code)
		if body != nil {
			_ = json.NewEncoder(w).Encode(body)
		}
	}
	switch {
	case r.Method == http.MethodPost && len(parts) == 3 && parts[0] == "orgs" && parts[2] == "repos":
		if f.failCreate != 0 {
			reply(f.failCreate, map[string]any{"message": "Repository creation failed."})
			return
		}
		body := map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		name, _ := body["name"].(string)
		if _, exists := f.repos[parts[1]+"/"+name]; exists {
			reply(http.StatusUnprocessableEntity, map[string]any{"message": "name already exists on this account"})
			return
		}
		f.nextID++
		repo := map[string]any{
			"id": f.nextID, "owner": map[string]any{"login": parts[1]},
			"private": false, "description": nil, "has_issues": true, "allow_forking": true, "default_branch": "main",
		}
		for k, v := range body {
			if k != "auto_init" && k != "gitignore_template" && k != "license_template" {
				repo[k] = v
			}
		}
		f.put(parts[1], repo)
		reply(http.StatusCreated, repo)
	case len(parts) == 3 && parts[0] == "repos":
		key := parts[1] + "/" + parts[2]
		repo, ok := f.repos[key]
		if !ok {
			reply(http.StatusNotFound, map[string]any{"message": "Not Found"})
			return
		}
		refused := map[string]*refusal{http.MethodGet: f.failRead, http.MethodDelete: f.failDelete}[r.Method]
		if refused != nil {
			w.WriteHeader(refused.status)
			_, _ = w.Write([]byte(refused.body))
			return
		}
		switch r.Method {
		case http.MethodGet:
			reply(http.StatusOK, repo)
		case http.MethodPatch:
			body := map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&body)
			delete(f.repos, key)
			for k, v := range body {
				repo[k] = v
			}
			f.put(parts[1], repo)
			reply(http.StatusOK, repo)
		case http.MethodDelete:
			delete(f.repos, key)
			reply(http.StatusNoContent, nil)
		}
	case len(parts) == 4 && parts[0] == "repos" && parts[3] == "hooks" && r.Method == http.MethodPost:
		if _, ok := f.repos[parts[1]+"/"+parts[2]]; !ok {
			reply(http.StatusNotFound, map[string]any{"message": "Not Found"})
			return
		}
		body := map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.nextID++
		hook := map[string]any{"id": f.nextID, "type": "Repository", "name": "web", "active": true, "events": []any{"push"}}
		for k, v := range body {
			hook[k] = v
		}
		if cfg, ok := hook["config"].(map[string]any); ok {
			cfg["insecure_ssl"] = "0"
		}
		hook["url"] = fmt.Sprintf("https://api.github.com/repos/%s/%s/hooks/%d", parts[1], parts[2], f.nextID)
		f.hooks[fmt.Sprintf("%s/%s/%d", parts[1], parts[2], f.nextID)] = hook
		reply(http.StatusCreated, hook)
	case len(parts) == 5 && parts[0] == "repos" && parts[3] == "hooks":
		key := strings.Join([]string{parts[1], parts[2], parts[4]}, "/")
		hook, ok := f.hooks[key]
		if !ok {
			reply(http.StatusNotFound, map[string]any{"message": "Not Found"})
			return
		}
		switch r.Method {
		case http.MethodGet:
			reply(http.StatusOK, hook)
		case http.MethodPatch:
			body := map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&body)
			for k, v := range body {
				hook[k] = v
			}
			reply(http.StatusOK, hook)
		case http.MethodDelete:
			delete(f.hooks, key)
			reply(http.StatusNoContent, nil)
		}
	default:
		reply(http.StatusNotFound, nil)
	}
}

func (f *fakeGitHub) put(owner string, repo map[string]any) {
	name := repo["name"].(string)
	repo["full_name"] = owner + "/" + name
	repo["html_url"] = "https://github.com/" + owner + "/" + name
	repo["clone_url"] = "https://github.com/" + owner + "/" + name + ".git"
	f.repos[owner+"/"+name] = repo
}

func (f *fakeGitHub) takeCalls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := f.calls
	f.calls = nil
	return out
}

// configStub is vela/config, answering #ReadConfig with a token and the fake
// server's address.
func configStub(baseURL string) cuexruntime.Package {
	type readVars struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
	}
	type readResult struct {
		Config map[string]any `json:"config"`
	}
	read := func(_ context.Context, in *providers.Params[readVars]) (*providers.Returns[readResult], error) {
		if (in.Params.Name != "gh" && in.Params.Name != "db") || in.Params.Namespace != "team-a" {
			return nil, fmt.Errorf("config %s/%s not found", in.Params.Namespace, in.Params.Name)
		}
		return &providers.Returns[readResult]{Returns: readResult{Config: map[string]any{"token": "t0k", "baseURL": baseURL}}}, nil
	}
	return runtime.Must(cuexruntime.NewInternalPackage("config", `package config
#ReadConfig: {
	#do:       "read"
	#provider: "config"
	$params: {name: string, namespace: string}
	$returns: {config: {...}}
}
`, map[string]cuexruntime.ProviderFn{
		"read": cuexruntime.GenericProviderFn[providers.Params[readVars], providers.Returns[readResult]](read),
	}))
}

// velaconfigStub is vela/velaconfig, answering #Read with the same values as
// configStub, under properties.
func velaconfigStub(baseURL string) cuexruntime.Package {
	type readVars struct {
		Name      string `json:"name"`
		Namespace string `json:"namespace"`
	}
	type readResult struct {
		Properties map[string]any `json:"properties"`
	}
	read := func(_ context.Context, in *providers.Params[readVars]) (*providers.Returns[readResult], error) {
		if in.Params.Name != "db" || in.Params.Namespace != "team-a" {
			return nil, fmt.Errorf("config %s/%s not found", in.Params.Namespace, in.Params.Name)
		}
		return &providers.Returns[readResult]{Returns: readResult{Properties: map[string]any{"token": "t0k", "baseURL": baseURL}}}, nil
	}
	return runtime.Must(cuexruntime.NewInternalPackage("velaconfig", `package velaconfig
#Read: {
	#do:       "read"
	#provider: "velaconfig"
	$params: {name: string, namespace?: string}
	$returns: {properties: {...}, ...}
}
`, map[string]cuexruntime.ProviderFn{
		"read": cuexruntime.GenericProviderFn[providers.Params[readVars], providers.Returns[readResult]](read),
	}))
}

// lifecycle runs one of a generated definition's lifecycle functions the way
// the engine would: parameter and context joined into the template, the
// function selected, every call resolved.
type lifecycle struct {
	t        *testing.T
	def      string
	compiler *cuex.Compiler
}

func (l *lifecycle) run(fn string, params map[string]any, records []map[string]any) cue.Value {
	l.t.Helper()
	if records == nil {
		records = []map[string]any{}
	}
	return runDefinition(context.Background(), l.t, l.compiler, l.def, fn, "repo", params, map[string]any{"records": records})
}

// runDefinition runs one lifecycle function of a definition the way the
// engine would: parameter and context joined into the template, the function
// selected, every call resolved.
func runDefinition(ctx context.Context, t *testing.T, compiler *cuex.Compiler, def, fn, name string, params map[string]any, extra map[string]any) cue.Value {
	t.Helper()
	p, err := json.Marshal(params)
	require.NoError(t, err)
	cv := map[string]any{"name": name, "path": name, "namespace": "team-a", "appName": "app", "appNamespace": "team-a", "observeOnly": false, "records": []any{}}
	for k, v := range extra {
		cv[k] = v
	}
	c, err := json.Marshal(cv)
	require.NoError(t, err)
	src := strings.Replace(def, "\ntemplate: {\n", fmt.Sprintf("\ntemplate: {\ncontext: %s\nparameter: %s\n", c, p), 1)
	src += "\nrun: template." + fn + "\n"
	v, err := compiler.CompileString(ctx, src)
	require.NoError(t, err)
	run := v.LookupPath(cue.ParsePath("run"))
	if os.Getenv("DEBUG_RUN") != "" {
		t.Logf("%v\n%s", v.Err(), fmt.Sprint(v))
	}
	require.NoError(t, run.Err())
	return run
}

func newLifecycle(t *testing.T, srv *httptest.Server) *lifecycle {
	out, pkg := generateGitHub(t, srv.URL)
	return &lifecycle{
		t:        t,
		def:      string(out["github-repository"]),
		compiler: newCompiler(t, srv.URL, "github/repos", pkg),
	}
}

// newCompiler is a compiler with what a composition's lifecycle may import:
// vela/http, vela/composition, stubs of vela/config and vela/velaconfig, and
// the generated Package.
func newCompiler(t *testing.T, baseURL, path string, pkg []byte) *cuex.Compiler {
	t.Helper()
	return newCompilerWith(t, baseURL, path, pkg, composition.Package)
}

func newCompilerWith(t *testing.T, baseURL, path string, pkg []byte, comp cuexruntime.Package) *cuex.Compiler {
	t.Helper()
	ext, err := cuexruntime.NewExternalPackage(&v1alpha1.Package{
		ObjectMeta: metav1.ObjectMeta{Name: strings.ReplaceAll(path, "/", "-")},
		Spec:       v1alpha1.PackageSpec{Path: path, Templates: map[string]string{"pkg.cue": string(pkg)}},
	})
	require.NoError(t, err)
	snapshot := di.Snapshot()
	t.Cleanup(func() { di.Restore(snapshot) })
	di.RegisterAs[guardedhttp.CredentialResolver](testCredentials{})
	return cuex.NewCompilerWithInternalPackages(guardedhttp.Package, comp, configStub(baseURL), velaconfigStub(baseURL), ext)
}

// testCredentials resolves the Config "gh" to the token the fake GitHub takes.
type testCredentials struct{}

func (testCredentials) Resolve(_ context.Context, name string) (httpauth.Credentials, error) {
	if name != "gh" {
		return httpauth.Credentials{}, fmt.Errorf("no Config %q", name)
	}
	return httpauth.Credentials{Scheme: httpauth.Bearer, Identity: "gh", Values: map[string]any{"token": "t0k"}}, nil
}

func decode[T any](t *testing.T, v cue.Value, path string) T {
	t.Helper()
	var out T
	require.NoError(t, v.LookupPath(cue.ParsePath(path)).Decode(&out), path)
	return out
}

func recordOf(t *testing.T, applied cue.Value) map[string]any {
	t.Helper()
	rec := decode[map[string]any](t, applied, "record.$params")
	return map[string]any{"kind": rec["kind"], "id": rec["id"], "fields": rec["fields"]}
}

func TestGeneratedLifecycle(t *testing.T) {
	gh := newFakeGitHub()
	srv := httptest.NewServer(gh)
	defer srv.Close()
	l := newLifecycle(t, srv)

	params := map[string]any{"credentials": "gh", "org": "acme", "name": "web", "description": "Web front end", "private": true, "auto_init": true}

	// Create: not found by name, so created. Everything asked for came back,
	// so no update follows.
	applied := l.run("#apply", params, nil)
	require.Equal(t, []string{"GET /repos/acme/web", "POST /orgs/acme/repos"}, gh.takeCalls())
	require.Empty(t, decode[[]string](t, applied, "errs"))
	rec := recordOf(t, applied)
	require.Equal(t, map[string]any{"owner": "acme", "repo": "web"}, rec["id"])
	require.Equal(t, "https://github.com/acme/web", decode[string](t, applied, "outputs.url"))
	records := []map[string]any{rec}

	// Steady state: one GET, nothing to change. auto_init is create-only, so
	// its absence from the live repository is not drift.
	l.run("#apply", params, records)
	require.Equal(t, []string{"GET /repos/acme/web"}, gh.takeCalls())

	// Drift made by hand is reported by #read, which changes nothing...
	gh.repos["acme/web"]["description"] = "edited in the UI"
	read := l.run("#read", params, records)
	require.Equal(t, []string{"GET /repos/acme/web"}, gh.takeCalls())
	require.True(t, decode[bool](t, read, "exists"))
	require.Equal(t, []string{"description"}, decode[[]string](t, read, "drift"))

	// ...and corrected by #apply.
	l.run("#apply", params, records)
	require.Equal(t, []string{"GET /repos/acme/web", "PATCH /repos/acme/web"}, gh.takeCalls())
	require.Equal(t, "Web front end", gh.repos["acme/web"]["description"])

	// Rename: found through the record, not the new name, and renamed in place.
	params["name"] = "website"
	applied = l.run("#apply", params, records)
	require.Equal(t, []string{"GET /repos/acme/web", "PATCH /repos/acme/web"}, gh.takeCalls())
	rec = recordOf(t, applied)
	require.Equal(t, map[string]any{"owner": "acme", "repo": "website"}, rec["id"])
	require.Contains(t, gh.repos, "acme/website")
	require.Len(t, gh.repos, 1)
	records = []map[string]any{rec}

	// Delete removes what was recorded.
	deleted := l.run("#delete", params, records)
	require.Equal(t, []string{"DELETE /repos/acme/website"}, gh.takeCalls())
	require.Empty(t, decode[[]string](t, deleted, "errs"))
	require.Empty(t, gh.repos)
}

func TestGeneratedLifecycleUpdateOnlyFieldsFollowCreate(t *testing.T) {
	gh := newFakeGitHub()
	srv := httptest.NewServer(gh)
	defer srv.Close()
	l := newLifecycle(t, srv)

	// allow_forking is not in the create body, so it is set by an update
	// straight after the create.
	applied := l.run("#apply", map[string]any{"credentials": "gh", "org": "acme", "name": "api", "allow_forking": false}, nil)
	require.Equal(t, []string{"GET /repos/acme/api", "POST /orgs/acme/repos", "PATCH /repos/acme/api"}, gh.takeCalls())
	require.Equal(t, []string{"allow_forking"}, decode[[]string](t, applied, "diff.$returns.fields"))
	require.Equal(t, false, gh.repos["acme/api"]["allow_forking"])
}

func TestGeneratedLifecycleAdoptsByName(t *testing.T) {
	gh := newFakeGitHub()
	srv := httptest.NewServer(gh)
	defer srv.Close()
	gh.put("acme", map[string]any{"id": 7, "name": "docs", "owner": map[string]any{"login": "acme"}, "private": false})
	l := newLifecycle(t, srv)

	// Already there with no record: found by name and recorded, never created.
	applied := l.run("#apply", map[string]any{"credentials": "gh", "org": "acme", "name": "docs"}, nil)
	require.Equal(t, []string{"GET /repos/acme/docs"}, gh.takeCalls())
	require.Equal(t, map[string]any{"owner": "acme", "repo": "docs"}, recordOf(t, applied)["id"])
}

func TestGeneratedLifecycleDeleteNeedsARecord(t *testing.T) {
	gh := newFakeGitHub()
	srv := httptest.NewServer(gh)
	defer srv.Close()
	gh.put("acme", map[string]any{"id": 7, "name": "docs", "owner": map[string]any{"login": "acme"}})
	l := newLifecycle(t, srv)

	l.run("#delete", map[string]any{"credentials": "gh", "org": "acme", "name": "docs"}, nil)
	require.Empty(t, gh.takeCalls())
	require.Contains(t, gh.repos, "acme/docs")
}

func TestGeneratedLifecycleCreateFailureIsReported(t *testing.T) {
	gh := newFakeGitHub()
	gh.failCreate = http.StatusForbidden
	srv := httptest.NewServer(gh)
	defer srv.Close()
	l := newLifecycle(t, srv)

	applied := l.run("#apply", map[string]any{"credentials": "gh", "org": "acme", "name": "web"}, nil)
	require.Equal(t, []string{"GET /repos/acme/web", "POST /orgs/acme/repos"}, gh.takeCalls())
	errs := decode[[]string](t, applied, "errs")
	require.Len(t, errs, 1)
	require.Contains(t, errs[0], "returned 403")
	require.False(t, applied.LookupPath(cue.ParsePath("record.$params")).Exists())
}

func TestGeneratedLifecycleFailuresSayWhatTheServerSaid(t *testing.T) {
	gh := newFakeGitHub()
	srv := httptest.NewServer(gh)
	defer srv.Close()
	l := newLifecycle(t, srv)
	params := map[string]any{"credentials": "gh", "org": "acme", "name": "web"}
	records := []map[string]any{recordOf(t, l.run("#apply", params, nil))}
	url := srv.URL + "/repos/acme/web"

	gh.failDelete = &refusal{http.StatusInternalServerError, `{"message":"user still has ownership of packages [uid: 9]"}` + "\n"}
	deleted := l.run("#delete", params, records)
	require.Equal(t, []string{"DELETE " + url + ` returned 500: {"message":"user still has ownership of packages [uid: 9]"}`}, decode[[]string](t, deleted, "errs"))

	gh.failDelete = &refusal{http.StatusBadGateway, "upstream connect error"}
	deleted = l.run("#delete", params, records)
	require.Equal(t, []string{"DELETE " + url + " returned 502: upstream connect error"}, decode[[]string](t, deleted, "errs"))

	gh.failDelete = &refusal{http.StatusServiceUnavailable, ""}
	deleted = l.run("#delete", params, records)
	require.Equal(t, []string{"DELETE " + url + " returned 503"}, decode[[]string](t, deleted, "errs"))

	gh.failDelete = &refusal{http.StatusInternalServerError, strings.Repeat("x", 400)}
	deleted = l.run("#delete", params, records)
	require.Equal(t, []string{"DELETE " + url + " returned 500: " + strings.Repeat("x", 300) + "..."}, decode[[]string](t, deleted, "errs"))

	gh.failRead = &refusal{http.StatusForbidden, `{"message":"Resource not accessible by integration"}`}
	read := l.run("#read", params, records)
	require.Equal(t, []string{"GET " + url + ` returned 403: {"message":"Resource not accessible by integration"}`}, decode[[]string](t, read, "errs"))
	applied := l.run("#apply", params, records)
	require.Equal(t, []string{"GET " + url + ` returned 403: {"message":"Resource not accessible by integration"}`}, decode[[]string](t, applied, "errs"))
}

// A baseURL that misses the API's path often reaches a web page, answered
// 200: that is a failed read, not the object.
func TestGeneratedLifecycleAReplyThatIsNotJSONFails(t *testing.T) {
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		_, _ = w.Write([]byte("<!DOCTYPE html><html>Sign in</html>\n"))
	}))
	defer srv.Close()
	l := newLifecycle(t, srv)

	applied := l.run("#apply", map[string]any{"credentials": "gh", "org": "acme", "name": "web"}, nil)
	require.Equal(t, []string{"GET /repos/acme/web"}, calls, "nothing is created")
	require.Equal(t, []string{"GET " + srv.URL + "/repos/acme/web returned 200, not JSON: <!DOCTYPE html><html>Sign in</html>"}, decode[[]string](t, applied, "errs"))
	require.False(t, applied.LookupPath(cue.ParsePath("record.$params")).Exists())

	// A create answered with a web page made nothing this part can name.
	calls = nil
	pages := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls = append(calls, r.Method+" "+r.URL.Path)
		if r.Method == http.MethodGet {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("<html>Created</html>"))
	}))
	defer pages.Close()
	applied = newLifecycle(t, pages).run("#apply", map[string]any{"credentials": "gh", "org": "acme", "name": "web"}, nil)
	require.Equal(t, []string{"GET /repos/acme/web", "POST /orgs/acme/repos"}, calls)
	require.Equal(t, []string{"POST " + pages.URL + "/orgs/acme/repos returned 201, not JSON: <html>Created</html>"}, decode[[]string](t, applied, "errs"))
	require.False(t, applied.LookupPath(cue.ParsePath("record.$params")).Exists())
}

// compiles checks a generated definition compiles with every call left
// unresolved, as admission would compile it.
func compiles(t *testing.T, def []byte, path string, pkg []byte) error {
	compiler := newCompiler(t, "http://unused", path, pkg)
	src := strings.Replace(string(def), "\ntemplate: {\n", "\ntemplate: {\ncontext: {name: string, path: string, namespace: string, appName: string, appNamespace: string, observeOnly: bool, createKey?: string, records: [...{kind: string, id: {...}, fields: {...}, sent?: string}]}\n", 1)
	v, err := compiler.CompileStringWithOptions(context.Background(), src, cuex.DisableResolveProviderFunctions{})
	if err != nil {
		return err
	}
	return v.Validate(cue.All())
}
