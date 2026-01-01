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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// subsAPI is itemsAPI with subs under each item, refused while the item is
// not there, as a database user is refused on a database that is gone.
type subsAPI struct {
	*itemsAPI
	subs map[string]bool
}

func (a *subsAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.Contains(r.URL.Path, "/subs") {
		a.itemsAPI.ServeHTTP(w, r)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls = append(a.calls, r.Method+" "+r.URL.Path)
	item := strings.Split(strings.TrimPrefix(r.URL.Path, "/items/"), "/")[0]
	switch {
	case !a.items[item]:
		w.WriteHeader(http.StatusConflict)
	case r.Method == http.MethodPost:
		a.subs[item] = true
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"name":"s"}`))
	case a.subs[item]:
		_, _ = w.Write([]byte(`{"name":"s"}`))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// sub is made under the item its properties name.
const sub = `import (
	"encoding/json"
	"vela/composition"
	"vela/http"
)

parameter: {base: string, item: string}

_recorded: [for r in context.records if r.kind == "sub" {r.id}]

#apply: composition.#Resource & {
	kind:      "sub"
	known:     len(_recorded) > 0
	desired:   {}
	hasUpdate: false
	#get: {
		_r: http.#Get & {$params: url: "\(parameter.base)/items/\(parameter.item)/subs/s"}
		$params: {method: "GET", url: "\(parameter.base)/items/\(parameter.item)/subs/s"}
		status: _r.$returns.statusCode
		response: [if status == 200 {json.Unmarshal(_r.$returns.body)}, {}][0]
	}
	#create: {
		_r: http.#Post & {$params: {url: "\(parameter.base)/items/\(parameter.item)/subs", request: body: "{}"}}
		$params: {method: "POST", url: "\(parameter.base)/items/\(parameter.item)/subs"}
		status: _r.$returns.statusCode
		response: [if status < 300 {json.Unmarshal(_r.$returns.body)}, {}][0]
		$returns: _r.$returns
	}
	#update: {}
	#poll: {}
	state: _
	id: {item: parameter.item, name: "s"}
	outputs: {item: parameter.item}
}
`

// itemWithSub makes an item, then a sub under it, and passes the item's id on.
const itemWithSub = `import "vela/composition"

parameter: {base: string}
#apply: {
	db:   composition.#Component & {$params: {name: "db", type: "item", properties: {base: parameter.base}}}
	user: composition.#Component & {$params: {name: "user", type: "sub", properties: {base: parameter.base, item: db.outputs.id}}}
	outputs: {id: db.outputs.id}
	errs: []
}
`

// An item made again after it went from outside reaches the parts that use
// it: the sub is made under the new item and the parent passes its id on.
func TestAPartMadeAgainReachesItsSiblings(t *testing.T) {
	f := newFixture(t, "", "")
	api := &subsAPI{itemsAPI: newItemsAPI(), subs: map[string]bool{}}
	api.sync = true
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	props := map[string]any{"base": srv.URL}
	f.defs["item"] = &Definition{Name: "item", Namespace: "vela-system", Revision: "1", Composition: true,
		Template: item + itemRead, HealthPolicy: "isHealth: context.observed.exists"}
	f.defs["sub"] = &Definition{Name: "sub", Namespace: "vela-system", Revision: "1", Composition: true, Template: sub}
	f.defs["pair"] = &Definition{Name: "pair", Namespace: "vela-system", Revision: "1", Composition: true, Template: itemWithSub}

	for i := 0; i < 4 && !f.reconcile(t, "x", "pair", props, local).Settled; i++ {
	}
	require.Equal(t, map[string]any{"id": "i-1"}, f.reconcile(t, "x", "pair", props, local).Outputs)
	require.True(t, api.subs["i-1"])

	// The server forgets everything, as the fake did when its pod restarted.
	api.mu.Lock()
	api.items, api.subs = map[string]bool{}, map[string]bool{}
	api.mu.Unlock()
	api.take()
	var r *Result
	for i := 0; i < 6; i++ {
		f.now = f.now.Add(10 * time.Minute)
		r = f.reconcile(t, "x", "pair", props, local)
	}
	require.Equal(t, 2, api.posts, "the item is made once more, not on every pass")
	require.NotContains(t, api.take(), "POST /items/i-1/subs", "no sub is asked for under the item that went")
	require.Equal(t, map[string]any{"id": "i-2"}, r.Outputs, "the parent passes the new id on")
	require.True(t, api.subs["i-2"], "the sub is made under the new item")
	require.Empty(t, r.Errs)
	require.True(t, r.Settled)
	require.Equal(t, "i-2", mapOf(f.store.Get("x/user", "local").Properties)["item"])
}

// A part made again while its composition never ran #apply after it, as on
// a controller that stopped between the two or one from before this rule,
// still reaches its siblings: they are compared with what #apply passed on.
func TestAPartMadeAgainAloneStillReachesItsSiblings(t *testing.T) {
	f := newFixture(t, "", "")
	api := &subsAPI{itemsAPI: newItemsAPI(), subs: map[string]bool{}}
	api.sync = true
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	props := map[string]any{"base": srv.URL}
	f.defs["item"] = &Definition{Name: "item", Namespace: "vela-system", Revision: "1", Composition: true,
		Template: item + itemRead, HealthPolicy: "isHealth: context.observed.exists"}
	f.defs["sub"] = &Definition{Name: "sub", Namespace: "vela-system", Revision: "1", Composition: true, Template: sub}
	f.defs["pair"] = &Definition{Name: "pair", Namespace: "vela-system", Revision: "1", Composition: true, Template: itemWithSub}
	for i := 0; i < 4 && !f.reconcile(t, "x", "pair", props, local).Settled; i++ {
	}

	// The item is made again by its own reconcile alone: the composition's
	// entry still holds what it passed on before.
	api.mu.Lock()
	api.items, api.subs = map[string]bool{}, map[string]bool{}
	api.mu.Unlock()
	for i := 0; i < 2; i++ {
		f.now = f.now.Add(10 * time.Minute)
		_, err := f.e.reconcile(context.Background(), "x/db", "item", props, nil, local)
		require.NoError(t, err)
	}
	require.Equal(t, map[string]any{"id": "i-2"}, mapOf(f.store.Get("x/db", "local").Outputs))

	r := f.reconcile(t, "x", "pair", props, local)
	require.Equal(t, map[string]any{"id": "i-2"}, r.Outputs, "the parent passes the new id on")
	require.True(t, api.subs["i-2"], "the sub is made under the new item")
	require.Equal(t, 2, api.posts)
}
