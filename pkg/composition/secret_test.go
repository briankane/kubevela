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

package composition

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

const password = "s3cr3t-pw"

// users is an API whose create answers with a password it never returns
// again: POST /users makes one, GET /users/<name> reads it.
type users struct {
	mu    sync.Mutex
	items map[string]bool
}

func (a *users) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodPost:
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		name := fmt.Sprint(body["name"])
		a.items[name] = true
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"name": name, "password": password})
	case r.Method == http.MethodGet:
		name := strings.TrimPrefix(r.URL.Path, "/users/")
		if !a.items[name] {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"name": name})
	case r.Method == http.MethodDelete:
		delete(a.items, strings.TrimPrefix(r.URL.Path, "/users/"))
		w.WriteHeader(http.StatusNoContent)
	}
}

// user keeps the password the create returns in a Secret. leak puts an
// expression of state into outputs, to show what is refused.
const user = `import (
	"encoding/json"
	"vela/composition"
	"vela/http"
)

parameter: {base: string, name: string, leak: *"" | string}

_recorded: [for r in context.records if r.kind == "user" {r.id}]
_url: "\(parameter.base)/users/\(parameter.name)"

#apply: {
	res: composition.#Resource & {
		kind:      "user"
		known:     true
		desired:   {}
		hasUpdate: false
		#get: {
			_r: http.#Get & {$params: url: _url}
			$params: {method: "GET", url: _url}
			status: _r.$returns.statusCode
			response: [if status == 200 {json.Unmarshal(_r.$returns.body)}, {}][0]
		}
		#create: {
			_r: http.#Post & {$params: {url: "\(parameter.base)/users", request: body: json.Marshal({name: parameter.name})}}
			$params: {method: "POST", url: "\(parameter.base)/users"}
			status: _r.$returns.statusCode
			response: json.Unmarshal(_r.$returns.body)
			$returns: body: _r.$returns.body
		}
		#update: {}
		state: _
		id: {name: state.name}
		outputs: {
			name: state.name
			if parameter.leak == "outputs" {pw: state.password}
		}
		secret: {name: "\(parameter.name)-conn", data: {
			if state.password != _|_ {password: state.password}
		}}
	}
	outputs: {
		name: parameter.name
		if parameter.leak == "url" {url: "postgres://\(parameter.name):\(res.state.password)@db"}
		if parameter.leak == "outputs" {pw: res.outputs.pw}
	}
	errs: res.errs
}

#delete: composition.#Remove & {
	recorded: len(_recorded) > 0
	#remove: {
		_r: http.#Delete & {$params: url: _url}
		$params: {method: "DELETE", url: _url}
		status: _r.$returns.statusCode
	}
}
`

// fakeSecrets keeps what was written, by namespace/name.
type fakeSecrets struct {
	mu      sync.Mutex
	data    map[string]map[string]string
	deleted []string
}

func (s *fakeSecrets) Write(_ context.Context, p Placement, _ SecretOwner, name string, data map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data == nil {
		s.data = map[string]map[string]string{}
	}
	s.data[p.Namespace+"/"+name] = data
	return nil
}

func (s *fakeSecrets) Delete(_ context.Context, p Placement, _ SecretOwner, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, p.Namespace+"/"+name)
	s.deleted = append(s.deleted, p.Namespace+"/"+name)
	return nil
}

func secretFixture(t *testing.T) (*fixture, *fakeSecrets, string) {
	f := newFixture(t, "", "")
	api := &users{items: map[string]bool{}}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	f.defs["user"] = &Definition{Name: "user", Namespace: "vela-system", Revision: "1", Composition: true, Template: user}
	secrets := &fakeSecrets{}
	f.e.Secrets = secrets
	return f, secrets, srv.URL
}

// entryJSON is everything the store keeps for x, as the tracker would.
func entryJSON(t *testing.T, f *fixture) string {
	b, err := json.Marshal(f.store.Get("x", "local"))
	require.NoError(t, err)
	return string(b)
}

func TestSecretHoldsWhatTheRecordNeverDoes(t *testing.T) {
	f, secrets, base := secretFixture(t)
	r := f.reconcile(t, "x", "user", map[string]any{"base": base, "name": "app"}, local)
	require.Empty(t, r.Errs)
	require.True(t, r.Settled)
	require.Equal(t, map[string]string{"password": password}, secrets.data["team-a/app-conn"])
	require.Equal(t, []string{"app-conn"}, f.store.Get("x", "local").Secrets)
	require.NotContains(t, entryJSON(t, f), password, "nothing the tracker keeps holds it")

	// Settled: nothing runs, and the Secret is left as written.
	f.reconcile(t, "x", "user", map[string]any{"base": base, "name": "app"}, local)
	require.Equal(t, map[string]string{"password": password}, secrets.data["team-a/app-conn"])

	del, err := f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Empty(t, del.Held)
	require.Equal(t, []string{"team-a/app-conn"}, secrets.deleted, "deleted with the part")
	require.Nil(t, f.store.Get("x", "local"))
}

func TestSensitiveValuesAreRefused(t *testing.T) {
	cases := map[string]string{
		"in a record's fields":       "outputs",
		"inside a longer output too": "url",
	}
	for name, leak := range cases {
		t.Run(name, func(t *testing.T) {
			f, _, base := secretFixture(t)
			r := f.reconcile(t, "x", "user", map[string]any{"base": base, "name": "app", "leak": leak}, local)
			require.False(t, r.Settled)
			require.NotEmpty(t, r.Errs)
			require.Contains(t, strings.Join(r.Errs, "; "), "holds a value written to a Secret")
			require.NotContains(t, strings.Join(r.Errs, "; "), password, "the error never names the value")
			require.NotContains(t, entryJSON(t, f), password)
		})
	}
}

// passOn hands the user's password to a plain part, which would dispatch it
// in an object the tracker records in full.
const passOn = `import "vela/composition"

parameter: {base: string}
#apply: {
	u: composition.#Component & {$params: {name: "u", type: "user", properties: {base: parameter.base, name: "app"}}}
	w: composition.#Component & {$params: {name: "w", type: "worker", properties: {image: "x", env: "postgres://app:` + password + `@db"}}}
	outputs: {}
	errs: []
}
`

func TestSensitiveValuesReachNoPlainPart(t *testing.T) {
	f, _, base := secretFixture(t)
	f.defs["pass-on"] = &Definition{Name: "pass-on", Namespace: "vela-system", Revision: "1", Composition: true, Template: passOn}
	f.plain.healthy = true
	r := f.reconcile(t, "x", "pass-on", map[string]any{"base": base}, local)
	require.Contains(t, strings.Join(r.Errs, "; "), "x/w properties: env holds a value written to a Secret")
	require.NotContains(t, f.plain.applied, "x/w", "nothing dispatched")
}

func TestWriteSecretNeedsSomewhereToWrite(t *testing.T) {
	f, _, base := secretFixture(t)
	f.e.Secrets = nil
	r := f.reconcile(t, "x", "user", map[string]any{"base": base, "name": "app"}, local)
	require.Contains(t, strings.Join(r.Errs, "; "), "Secrets cannot be written here")
	require.Empty(t, f.store.Get("x", "local").Records, "nothing recorded without its Secret")
}
