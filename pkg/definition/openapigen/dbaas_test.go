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
	"strings"
	"sync"
	"testing"
	"time"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/parser"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/definition"
)

// fakeDBaaS answers the dbaas test document. A database is "creating" until
// it has been read twice, then "available" with a host; a user can only be
// added to an available database.
type fakeDBaaS struct {
	mu        sync.Mutex
	calls     []string
	databases map[string]map[string]any
	reads     map[string]int
	users     map[string]map[string]any
	failNext  bool
	next      int
	// backups by database/id; operations by id, with how often each was
	// read; keys maps an Idempotency-Key to the operation it started.
	backups    map[string]map[string]any
	operations map[string]int
	opBackup   map[string]map[string]any
	keys       map[string]string
	// cidrs are each database's allowedCIDRs, which its read never returns,
	// like maintenanceWindow, which is not kept at all.
	cidrs map[string]any
}

func newFakeDBaaS() *fakeDBaaS {
	return &fakeDBaaS{databases: map[string]map[string]any{}, reads: map[string]int{}, users: map[string]map[string]any{},
		backups: map[string]map[string]any{}, operations: map[string]int{}, opBackup: map[string]map[string]any{}, keys: map[string]string{}, cidrs: map[string]any{}}
}

func (f *fakeDBaaS) takeCalls() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	c := f.calls
	f.calls = nil
	return c
}

func (f *fakeDBaaS) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)
	reply := func(code int, body any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		if body != nil {
			_ = json.NewEncoder(w).Encode(body)
		}
	}
	if r.Header.Get("Authorization") != "Bearer t0k" {
		reply(http.StatusUnauthorized, nil)
		return
	}
	body := map[string]any{}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	switch {
	case len(parts) == 1 && r.Method == http.MethodPost:
		f.next++
		id := fmt.Sprintf("db-%d", f.next)
		db := map[string]any{"id": id, "name": body["name"], "size": "small", "status": "creating", "host": nil}
		if s, ok := body["size"]; ok {
			db["size"] = s
		}
		if f.failNext {
			db["status"], f.failNext = "failed", false
		}
		f.databases[id] = db
		reply(http.StatusCreated, db)
	case len(parts) == 2 && parts[0] == "databases":
		db, ok := f.databases[parts[1]]
		if !ok {
			reply(http.StatusNotFound, map[string]any{"message": "not found"})
			return
		}
		switch r.Method {
		case http.MethodGet:
			f.reads[parts[1]]++
			if db["status"] == "creating" && f.reads[parts[1]] >= 2 {
				db["status"], db["host"] = "available", parts[1]+".db.example.com"
			}
			reply(http.StatusOK, db)
		case http.MethodPatch:
			for k, v := range body {
				if k == "allowedCIDRs" {
					f.cidrs[parts[1]] = v
					continue
				}
				if k == "maintenanceWindow" {
					continue
				}
				db[k] = v
			}
			reply(http.StatusOK, db)
		case http.MethodDelete:
			delete(f.databases, parts[1])
			reply(http.StatusNoContent, nil)
		}
	case len(parts) == 3 && parts[2] == "backups" && r.Method == http.MethodPost:
		// Started, not made: the backup exists once its operation is done.
		op, seen := f.keys[r.Header.Get("Idempotency-Key")]
		if !seen {
			f.next++
			op = fmt.Sprintf("op-%d", f.next)
			f.keys[r.Header.Get("Idempotency-Key")] = op
			f.opBackup[op] = map[string]any{"id": fmt.Sprintf("bk-%d", f.next), "database": parts[1], "label": body["label"]}
		}
		w.Header().Set("Location", "/operations/"+op)
		reply(http.StatusAccepted, nil)
	case len(parts) == 2 && parts[0] == "operations":
		bk, ok := f.opBackup[parts[1]]
		if !ok {
			reply(http.StatusNotFound, nil)
			return
		}
		f.operations[parts[1]]++
		if f.operations[parts[1]] < 2 {
			reply(http.StatusOK, map[string]any{"status": "running"})
			return
		}
		f.backups[fmt.Sprint(bk["database"])+"/"+fmt.Sprint(bk["id"])] = bk
		reply(http.StatusOK, map[string]any{"status": "done", "backup": bk})
	case len(parts) == 4 && parts[2] == "backups":
		key := parts[1] + "/" + parts[3]
		bk, ok := f.backups[key]
		if !ok {
			reply(http.StatusNotFound, nil)
			return
		}
		if r.Method == http.MethodDelete {
			delete(f.backups, key)
			reply(http.StatusNoContent, nil)
			return
		}
		reply(http.StatusOK, bk)
	case len(parts) == 3 && r.Method == http.MethodPost:
		db, ok := f.databases[parts[1]]
		if !ok || db["status"] != "available" {
			reply(http.StatusConflict, map[string]any{"message": "database not available"})
			return
		}
		u := map[string]any{"name": body["name"], "database": parts[1]}
		f.users[parts[1]+"/"+fmt.Sprint(body["name"])] = u
		// The password is in the create's answer and never again.
		reply(http.StatusCreated, map[string]any{"name": u["name"], "database": u["database"], "password": userPassword})
	case len(parts) == 4:
		key := parts[1] + "/" + parts[3]
		u, ok := f.users[key]
		if !ok {
			reply(http.StatusNotFound, map[string]any{"message": "not found"})
			return
		}
		if r.Method == http.MethodDelete {
			delete(f.users, key)
			reply(http.StatusNoContent, nil)
			return
		}
		reply(http.StatusOK, u)
	default:
		reply(http.StatusNotFound, nil)
	}
}

func generateDBaaS(t *testing.T) (map[string][]byte, []byte) {
	t.Helper()
	doc, err := LoadSpec("testdata/dbaas/spec.yaml")
	require.NoError(t, err)
	cfg, err := LoadConfig("testdata/dbaas/config.yaml")
	require.NoError(t, err)
	out, err := Generate(doc, cfg)
	require.NoError(t, err)
	pkg, err := GeneratePackage(doc, cfg)
	require.NoError(t, err)
	for name, src := range out {
		golden(t, "dbaas/"+name+".cue", src)
	}
	return out, pkg
}

// appDatabase adds its user only once the database is healthy: an output is
// not enough, since the database exists, with an id, long before it is
// ready.
const appDatabase = `import "vela/composition"

"app-database": {
	type: "component"
	attributes: {
		type: "composition"
		workload: type: "autodetects.core.oam.dev"
	}
}

template: {
	parameter: {name: string}

	#apply: {
		db: composition.#Component & {$params: {
			name: "db"
			type: "dbaas-database"
			properties: {credentials: "db", "name": parameter.name}
		}}
		ready: composition.#Wait & {$params: {continue: db.healthy, message: "waiting for the database"}}
		user: {if db.healthy {composition.#Component & {$params: {
			name: "user"
			type: "dbaas-user"
			properties: {credentials: "db", id: db.outputs.id, "name": "app"}
		}}}}
		outputs: {if db.healthy {host: db.outputs.host}}
		errs: []
	}
}
`

func TestHealthGatesDependents(t *testing.T) {
	api := newFakeDBaaS()
	srv := httptest.NewServer(api)
	defer srv.Close()
	out, pkg := generateDBaaS(t)
	h := newEngine(t, srv.URL, "dbaas/v1", map[string]string{
		"app-database":   appDatabase,
		"dbaas-database": string(out["dbaas-database"]),
		"dbaas-user":     string(out["dbaas-user"]),
	}, pkg)
	params := map[string]any{"name": "orders"}

	// Created, and read for its health: still creating, so the composition
	// waits and the user is not attempted.
	r := h.reconcile("app", "app-database", params)
	require.False(t, r.Settled)
	require.False(t, r.Healthy)
	require.Equal(t, []string{"POST /databases", "GET /databases/db-1"}, api.takeCalls())
	require.Equal(t, "creating", h.entry("app/db").Message)

	// Unhealthy, so read again on the next reconcile, not on interval. Now
	// available: the user is created and the host, which the create response
	// did not have, reaches the composition's outputs through the read.
	r = h.reconcile("app", "app-database", params)
	require.True(t, r.Settled)
	require.True(t, r.Healthy)
	require.Equal(t, []string{
		"GET /databases/db-1",
		"GET /databases/db-1/users/app", "POST /databases/db-1/users", "GET /databases/db-1/users/app",
	}, api.takeCalls())
	require.Equal(t, map[string]any{"host": "db-1.db.example.com"}, r.Outputs)
	// The password went to a Secret named for the part, and nowhere the
	// tracker keeps.
	require.Equal(t, map[string]string{"password": userPassword}, h.secrets.data["team-a/app-app-user"])
	stored, err := json.Marshal(h.store.List())
	require.NoError(t, err)
	require.NotContains(t, string(stored), userPassword)
	require.Contains(t, string(h.entry("app/user").Outputs.Raw), `"secretName":"app-app-user"`)

	// Healthy: no calls until a read is due. The user reads on the default
	// five minutes, the database on its configured ten.
	h.reconcile("app", "app-database", params)
	require.Empty(t, api.takeCalls())
	h.now = h.now.Add(6 * time.Minute)
	h.reconcile("app", "app-database", params)
	require.Equal(t, []string{"GET /databases/db-1/users/app"}, api.takeCalls())
	h.now = h.now.Add(5 * time.Minute)
	h.reconcile("app", "app-database", params)
	require.Equal(t, []string{"GET /databases/db-1", "GET /databases/db-1/users/app"}, api.takeCalls())

	require.Empty(t, h.delete("app").Held)
	require.Equal(t, []string{"DELETE /databases/db-1/users/app", "DELETE /databases/db-1"}, api.takeCalls())
	require.Empty(t, h.secrets.data, "the Secret goes with the user")
}

const userPassword = "pw-5Xq9-app"

func TestFailedHealthStopsTheWait(t *testing.T) {
	api := newFakeDBaaS()
	api.failNext = true
	srv := httptest.NewServer(api)
	defer srv.Close()
	out, pkg := generateDBaaS(t)
	h := newEngine(t, srv.URL, "dbaas/v1", map[string]string{
		"app-database":   appDatabase,
		"dbaas-database": string(out["dbaas-database"]),
		"dbaas-user":     string(out["dbaas-user"]),
	}, pkg)

	r := h.reconcile("app", "app-database", map[string]any{"name": "orders"})
	require.False(t, r.Healthy)
	require.True(t, r.Failed, "a failed part fails the composition, so nothing waits on it to the timeout")
	require.Equal(t, "failed", h.entry("app/db").Message)
}

func TestGeneratedSource(t *testing.T) {
	api := newFakeDBaaS()
	srv := httptest.NewServer(api)
	defer srv.Close()
	out, pkg := generateDBaaS(t)
	src := string(out["dbaas-database-info"])

	cuex.EnableExternalPackageForDefaultCompiler = false
	// Applying it stamps the cache key from what the template reads: the
	// credentials' namespace, and the cacheBy fields.
	def := definition.Definition{}
	require.NoError(t, def.FromCUEString(src, nil))
	stamped, _, err := unstructured.NestedString(def.Object, "spec", "schematic", "cue", "template")
	require.NoError(t, err)
	require.Contains(t, stamped, `keyInputs: ["cluster", "appLabels[team]", "appNamespace"]`)

	// Resolved, it reads the database and gives back only the projection,
	// which its schema accepts.
	api.databases["db-7"] = map[string]any{"id": "db-7", "name": "orders", "status": "available", "host": "db-7.db.example.com", "size": "small"}
	compiler := newCompiler(t, srv.URL, "dbaas/v1", pkg)
	v := runDefinition(context.Background(), t, compiler, src, "output & template.schema", "orders",
		map[string]any{"credentials": "db", "id": "db-7"},
		map[string]any{"cluster": "local", "appLabels": map[string]any{"team": "payments"}})
	var got map[string]any
	require.NoError(t, v.Decode(&got))
	require.Equal(t, map[string]any{"host": "db-7.db.example.com", "status": "available"}, got)
	require.Equal(t, []string{"GET /databases/db-7"}, api.takeCalls())
	require.NoError(t, v.Validate(cue.Concrete(true)))

	// A failed read says what the server said.
	errs := runDefinition(context.Background(), t, compiler, src, "errs", "orders",
		map[string]any{"credentials": "db", "id": "db-9"},
		map[string]any{"cluster": "local", "appLabels": map[string]any{"team": "payments"}})
	require.Equal(t, []string{"GET " + srv.URL + `/databases/db-9 returned 404: {"message":"not found"}`}, decode[[]string](t, errs, ""))

	// A web page where the API should be is a failed read too.
	page := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>Sign in</html>")) }))
	defer page.Close()
	errs = runDefinition(context.Background(), t, newCompiler(t, page.URL, "dbaas/v1", pkg), src, "errs", "orders",
		map[string]any{"credentials": "db", "id": "db-7"},
		map[string]any{"cluster": "local", "appLabels": map[string]any{"team": "payments"}})
	require.Equal(t, []string{"GET " + page.URL + "/databases/db-7 returned 200, not JSON: <html>Sign in</html>"}, decode[[]string](t, errs, ""))
}

// A source compiles against the source compiler, so it may import only what
// that compiler carries, plus the Package generated beside it.
func TestGeneratedSourceImportsOnlySourcePackages(t *testing.T) {
	out, _ := generateDBaaS(t)
	allowed := map[string]bool{"dbaas/v1": true}
	for _, p := range velacuex.SourcePackages() {
		allowed[p.GetPath()] = true
	}
	def := definition.Definition{}
	cuex.EnableExternalPackageForDefaultCompiler = false
	require.NoError(t, def.FromCUEString(string(out["dbaas-database-info"]), nil))
	tpl, _, err := unstructured.NestedString(def.Object, "spec", "schematic", "cue", "template")
	require.NoError(t, err)
	f, err := parser.ParseFile("source.cue", tpl, parser.ImportsOnly)
	require.NoError(t, err)
	for _, spec := range f.Imports {
		path := strings.Trim(spec.Path.Value, `"`)
		require.True(t, allowed[path], "a source may not import %q", path)
	}
}

func TestSourceRefusesContextTheRulesDoNot(t *testing.T) {
	doc, err := LoadSpec("testdata/dbaas/spec.yaml")
	require.NoError(t, err)
	cfg, err := LoadConfig("testdata/dbaas/config.yaml")
	require.NoError(t, err)
	src := cfg.Sources["dbaas-database-info"]
	src.CacheBy = []string{"records"}
	cfg.Sources["dbaas-database-info"] = src
	_, err = Generate(doc, cfg)
	require.ErrorContains(t, err, "records")
}

func TestSensitiveFieldsStayOutOfOutputsAndRecords(t *testing.T) {
	doc, err := LoadSpec("testdata/dbaas/spec.yaml")
	require.NoError(t, err)
	cases := map[string]struct {
		change func(r *Resource)
		err    string
	}{
		"an output naming one": {func(r *Resource) { r.Outputs["pw"] = "password" },
			"output pw names password, which is sensitive"},
		"the id naming one": {func(r *Resource) { r.ID["pw"] = "password" },
			"id pw names password, which is sensitive"},
		"one in neither response": {func(r *Resource) { r.Sensitive = []string{"token"} },
			"sensitive token is in neither the create nor the read response"},
		"an output called secretName": {func(r *Resource) { r.Outputs["secretName"] = "name" },
			"output secretName is taken"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cfg, err := LoadConfig("testdata/dbaas/config.yaml")
			require.NoError(t, err)
			r := cfg.Resources["dbaas-user"]
			tc.change(&r)
			cfg.Resources["dbaas-user"] = r
			_, err = Generate(doc, cfg)
			require.ErrorContains(t, err, tc.err)
		})
	}
}

// A backup is made by an operation: the create answers 202, the part waits
// while the operation runs, and the backup it made is recorded once done.
func TestAnAsyncCreateIsFollowedToTheObject(t *testing.T) {
	api := newFakeDBaaS()
	api.databases["db-1"] = map[string]any{"id": "db-1", "name": "orders", "status": "available"}
	srv := httptest.NewServer(api)
	defer srv.Close()
	out, pkg := generateDBaaS(t)
	require.Contains(t, string(out["dbaas-backup"]), `"Idempotency-Key": context.createKey`)
	require.NotContains(t, string(out["dbaas-backup"]), "create-may-repeat")
	h := newEngine(t, srv.URL, "dbaas/v1", map[string]string{"dbaas-backup": string(out["dbaas-backup"])}, pkg)
	params := map[string]any{"credentials": "db", "id": "db-1", "label": "nightly"}

	r := h.reconcile("bk", "dbaas-backup", params)
	require.Empty(t, r.Errs)
	require.Equal(t, "dbaas-backup is being created", r.Message)
	require.Equal(t, []string{"POST /databases/db-1/backups"}, api.takeCalls())

	r = h.reconcile("bk", "dbaas-backup", params)
	require.Empty(t, r.Errs)
	require.False(t, r.Settled, "still running")
	require.Equal(t, []string{"GET /operations/op-1"}, api.takeCalls())

	r = h.reconcile("bk", "dbaas-backup", params)
	require.Empty(t, r.Errs)
	require.True(t, r.Settled)
	require.Equal(t, map[string]any{"id": "bk-1"}, r.Outputs)
	require.Equal(t, map[string]any{"id": "db-1", "backupId": "bk-1"}, h.recordID("bk"))
	require.Len(t, api.keys, 1, "one key, one operation")
	require.NotContains(t, api.keys, "", "the create carried a key")

	require.Empty(t, h.delete("bk").Held)
	require.Contains(t, api.takeCalls(), "DELETE /databases/db-1/backups/bk-1")
}

func TestWarningsNameCreatesThatMayRepeat(t *testing.T) {
	doc, err := LoadSpec("testdata/dbaas/spec.yaml")
	require.NoError(t, err)
	cfg, err := LoadConfig("testdata/dbaas/config.yaml")
	require.NoError(t, err)
	w := Warnings(doc, cfg)
	require.Len(t, w, 1)
	require.Contains(t, w[0], "dbaas-database: the server assigns its identity and its create takes no idempotency key")
}

// A field only the update sets is set straight after the create, at the id
// the server gave the new object, before it has a record.
func TestAnUpdateOnlyFieldFollowsACreateTheServerNames(t *testing.T) {
	api := newFakeDBaaS()
	srv := httptest.NewServer(api)
	defer srv.Close()
	out, pkg := generateDBaaS(t)
	h := newEngine(t, srv.URL, "dbaas/v1", map[string]string{"dbaas-database": string(out["dbaas-database"])}, pkg)

	h.reconcile("orders", "dbaas-database", map[string]any{"credentials": "db", "name": "orders", "allowedCIDRs": []any{"10.0.0.0/8"}})
	require.Equal(t, []string{"POST /databases", "PATCH /databases/db-1", "GET /databases/db-1"}, api.takeCalls())
	e := h.entry("orders")
	require.Equal(t, "creating", e.Message, "waiting on its health, not failed")
	require.Len(t, e.Records, 1)
}

// A field the update takes and the read never returns is not drift: it is
// sent after the create, and again only when the spec changes it.
func TestAFieldTheReadNeverReturnsIsSentOnlyWhenItChanges(t *testing.T) {
	api := newFakeDBaaS()
	srv := httptest.NewServer(api)
	defer srv.Close()
	out, pkg := generateDBaaS(t)
	h := newEngine(t, srv.URL, "dbaas/v1", map[string]string{"dbaas-database": string(out["dbaas-database"])}, pkg)
	params := map[string]any{"credentials": "db", "name": "orders", "allowedCIDRs": []any{"10.0.0.0/8"}}

	h.reconcile("orders", "dbaas-database", params)
	require.Equal(t, []string{"POST /databases", "PATCH /databases/db-1", "GET /databases/db-1"}, api.takeCalls())
	r := h.reconcile("orders", "dbaas-database", params)
	require.True(t, r.Healthy)
	require.Equal(t, []string{"GET /databases/db-1"}, api.takeCalls())
	require.Equal(t, []any{"10.0.0.0/8"}, api.cidrs["db-1"])

	// Read on interval: the networks never come back, and nothing is sent.
	for range 3 {
		h.now = h.now.Add(11 * time.Minute)
		h.reconcile("orders", "dbaas-database", params)
		require.Equal(t, []string{"GET /databases/db-1"}, api.takeCalls())
	}

	// Changed in the spec: sent once.
	params["allowedCIDRs"] = []any{"10.0.0.0/8", "192.168.0.0/16"}
	h.reconcile("orders", "dbaas-database", params)
	require.Equal(t, []string{"GET /databases/db-1", "PATCH /databases/db-1"}, api.takeCalls())
	require.Equal(t, []any{"10.0.0.0/8", "192.168.0.0/16"}, api.cidrs["db-1"])
	h.now = h.now.Add(11 * time.Minute)
	h.reconcile("orders", "dbaas-database", params)
	require.Equal(t, []string{"GET /databases/db-1"}, api.takeCalls())
}
