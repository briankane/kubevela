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
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// itemsAPI assigns each item's id itself and creates asynchronously: POST
// /items answers 202 with a Location naming an operation, which reports
// running for polls reads, then succeeded with the item. A create sent with
// an Idempotency-Key it has seen answers the first create's operation.
type itemsAPI struct {
	mu    sync.Mutex
	polls int
	fail  bool
	lose  bool
	// sync makes each create at once, answering 201 with the item.
	sync   bool
	ops    map[string]int // operation -> times read
	byKey  map[string]string
	items  map[string]bool
	posts  int
	nextID int
	calls  []string
}

func newItemsAPI() *itemsAPI {
	return &itemsAPI{polls: 2, ops: map[string]int{}, byKey: map[string]string{}, items: map[string]bool{}}
}

func (a *itemsAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.calls = append(a.calls, r.Method+" "+r.URL.Path)
	w.Header().Set("Content-Type", "application/json")
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/items":
		a.posts++
		key := r.Header.Get("Idempotency-Key")
		op, seen := a.byKey[key]
		if !seen || key == "" {
			a.nextID++
			op = fmt.Sprintf("op-%d", a.nextID)
			if key != "" {
				a.byKey[key] = op
			}
		}
		if a.sync {
			id := fmt.Sprintf("i-%d", a.nextID)
			a.items[id] = true
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": id})
			return
		}
		if a.lose {
			// Taken, and the answer lost on the way back.
			a.lose = false
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Header().Set("Location", "/ops/"+op)
		w.WriteHeader(http.StatusAccepted)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/ops/"):
		op := strings.TrimPrefix(r.URL.Path, "/ops/")
		a.ops[op]++
		switch {
		case a.ops[op] <= a.polls:
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "running"})
		case a.fail:
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "failed"})
		default:
			id := "i-" + strings.TrimPrefix(op, "op-")
			a.items[id] = true
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "succeeded", "item": map[string]any{"id": id}})
		}
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/items/"):
		if !a.items[strings.TrimPrefix(r.URL.Path, "/items/")] {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": strings.TrimPrefix(r.URL.Path, "/items/")})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (a *itemsAPI) take() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.calls
	a.calls = nil
	return c
}

// item is found only through its record: the server assigns the id.
const item = `import (
	"encoding/json"
	"vela/composition"
	"vela/http"
)

parameter: {base: string}

_recorded: [for r in context.records if r.kind == "item" {r.id}]
_ops: [for r in context.records if r.kind == "item/operation" {r.id.url}]
_id: [for i in _recorded {i.id}, ""][0]

#apply: composition.#Resource & {
	kind:      "item"
	known:     len(_recorded) > 0
	desired:   {}
	hasUpdate: false
	operation: [for o in _ops {o}, ""][0]
	#get: {
		_r: http.#Get & {$params: url: "\(parameter.base)/items/\(_id)"}
		$params: {method: "GET", url: "\(parameter.base)/items/\(_id)"}
		status: _r.$returns.statusCode
		response: [if status == 200 {json.Unmarshal(_r.$returns.body)}, {}][0]
	}
	#create: {
		_r: http.#Post & {$params: {url: "\(parameter.base)/items", request: {
			body: "{}"
			header: "Idempotency-Key": context.createKey
		}}}
		$params: {method: "POST", url: "\(parameter.base)/items"}
		status: _r.$returns.statusCode
		response: [if status < 300 if _r.$returns.body != "" {json.Unmarshal(_r.$returns.body)}, {}][0]
		$returns: _r.$returns
	}
	#update: {}
	#poll: {
		_r: http.#Get & {$params: url: "\(parameter.base)\(operation)"}
		status: _r.$returns.statusCode
		response: [if status == 200 {json.Unmarshal(_r.$returns.body)}, {}][0]
	}
	polled: _
	pollDone:   polled.status == "succeeded"
	pollFailed: polled.status == "failed"
	pollResult: [if pollDone {polled.item}, {}][0]
	state: _
	id: {id: state.id}
	outputs: {id: state.id}
}
`

func itemFixture(t *testing.T) (*fixture, *itemsAPI, map[string]any) {
	f := newFixture(t, "", "")
	api := newItemsAPI()
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	f.defs["item"] = &Definition{Name: "item", Namespace: "vela-system", Revision: "1", Composition: true, Template: item}
	return f, api, map[string]any{"base": srv.URL}
}

func kinds(f *fixture) []string {
	var out []string
	for _, r := range f.store.Get("x", "local").Records {
		out = append(out, r.Kind)
	}
	return out
}

func TestAnAcceptedCreateIsPolledUntilItIsDone(t *testing.T) {
	f, api, props := itemFixture(t)

	r := f.reconcile(t, "x", "item", props, local)
	require.Empty(t, r.Errs)
	require.False(t, r.Settled)
	require.Equal(t, "item is being created", r.Message)
	require.Equal(t, []string{"POST /items"}, api.take())
	require.Equal(t, []string{"item/operation"}, kinds(f), "the operation is recorded, not the item")

	// Running: polled, never created again.
	r = f.reconcile(t, "x", "item", props, local)
	require.False(t, r.Settled)
	require.Equal(t, []string{"GET /ops/op-1"}, api.take())
	f.reconcile(t, "x", "item", props, local)
	require.Equal(t, []string{"GET /ops/op-1"}, api.take())

	// Done: the item is recorded in the operation's place.
	r = f.reconcile(t, "x", "item", props, local)
	require.Empty(t, r.Errs)
	require.True(t, r.Settled)
	require.Equal(t, map[string]any{"id": "i-1"}, r.Outputs)
	require.Equal(t, []string{"item"}, kinds(f))
	require.Equal(t, 1, api.posts)
	require.Empty(t, f.store.Get("x", "local").CreateKey, "cleared once something is recorded")
}

func TestAFailedOperationIsForgottenAndCreatedAfresh(t *testing.T) {
	f, api, props := itemFixture(t)
	api.polls, api.fail = 0, true
	f.reconcile(t, "x", "item", props, local)
	key := f.store.Get("x", "local").CreateKey
	r := f.reconcile(t, "x", "item", props, local)
	require.Contains(t, strings.Join(r.Errs, "; "), "creating item failed: /ops/op-1 reports it will not complete")
	require.Empty(t, kinds(f), "the operation is forgotten")

	api.fail = false
	api.take()
	f.reconcile(t, "x", "item", props, local)
	require.Equal(t, []string{"POST /items"}, api.take(), "created again")
	require.NotEqual(t, key, f.store.Get("x", "local").CreateKey, "with a new key: the first create ended")
}

// A create the server took whose answer was lost is sent again with the same
// key, so the server answers with the first create rather than making a
// second item.
func TestARepeatedCreateSendsTheSameKey(t *testing.T) {
	f, api, props := itemFixture(t)
	api.lose = true
	r := f.reconcile(t, "x", "item", props, local)
	require.Contains(t, strings.Join(r.Errs, "; "), "returned 502")
	key := f.store.Get("x", "local").CreateKey
	require.NotEmpty(t, key, "kept before the create was sent")

	f.reconcile(t, "x", "item", props, local)
	require.Equal(t, key, f.store.Get("x", "local").CreateKey)
	require.Equal(t, 2, api.posts)
	require.Equal(t, 1, api.nextID, "one operation for both creates")
	for i := 0; i < 3; i++ {
		f.reconcile(t, "x", "item", props, local)
	}
	require.Equal(t, []string{"item"}, kinds(f))
	require.Len(t, api.items, 1)
}

// An item deleted outside KubeVela is made once more, and its new id takes
// the place of the old record: the next read finds it, so it is not made
// again on every pass.
func TestADeletedItemIsMadeAgainOnce(t *testing.T) {
	t.Run("created at once", func(t *testing.T) { deletedItemIsMadeAgainOnce(t, true) })
	t.Run("created by an operation", func(t *testing.T) { deletedItemIsMadeAgainOnce(t, false) })
}

func deletedItemIsMadeAgainOnce(t *testing.T, sync bool) {
	f, api, props := itemFixture(t)
	f.defs["item"].Template = item + itemRead
	f.defs["item"].HealthPolicy = "isHealth: context.observed.exists"
	api.polls, api.sync = 0, sync
	for i := 0; i < 3 && !f.reconcile(t, "x", "item", props, local).Settled; i++ {
	}
	require.Equal(t, []string{"item"}, kinds(f))
	first := f.store.Get("x", "local").Records[0].ID

	api.mu.Lock()
	api.items = map[string]bool{}
	api.mu.Unlock()
	for i := 0; i < 6; i++ {
		f.now = f.now.Add(10 * time.Minute)
		f.reconcile(t, "x", "item", props, local)
	}
	require.Equal(t, 2, api.posts, "made once more, not on every pass")
	require.Equal(t, []string{"item"}, kinds(f), "the new id replaces the old record")
	require.NotEqual(t, string(first.Raw), string(f.store.Get("x", "local").Records[0].ID.Raw))
	require.True(t, f.reconcile(t, "x", "item", props, local).Healthy)
}

// itemRead reads the recorded item, as a generated definition does.
const itemRead = `
#read: composition.#Observe & {
	known:   len(_recorded) > 0
	desired: {}
	#get: {
		_r: http.#Get & {$params: url: "\(parameter.base)/items/\(_id)"}
		status: _r.$returns.statusCode
		response: [if status == 200 {json.Unmarshal(_r.$returns.body)}, {}][0]
	}
	interval: "1m"
	keep: {}
	outputs: {}
}
`

// failingStore refuses to keep an entry once it holds a record of kind, as
// a tracker write that fails just after the object was made.
type failingStore struct {
	*MemoryStore
	kind string
	fail bool
}

func (s *failingStore) Save(ctx context.Context, e *v1beta1.CompositionEntry) error {
	if s.fail && hasKind(e.Records, s.kind) {
		return errors.New("the tracker refused the write")
	}
	return s.MemoryStore.Save(ctx, e)
}

// An object made just before its record failed to save is recorded by the
// next reconcile, not made again.
func TestAnObjectWhoseRecordFailedToSaveIsNotMadeAgain(t *testing.T) {
	f, api, props := itemFixture(t)
	api.sync = true
	store := &failingStore{MemoryStore: f.store, kind: "item", fail: true}
	f.e.Store = store
	f.e.Unsaved = NewUnsavedRecords()

	_, err := f.e.Reconcile(context.Background(), "x", "item", props, local)
	require.Error(t, err)
	require.Equal(t, 1, api.posts)

	store.fail = false
	r := f.reconcile(t, "x", "item", props, local)
	require.Empty(t, r.Errs)
	require.Equal(t, 1, api.posts, "the object made before the failed save is the one recorded")
	require.Equal(t, []string{"item"}, kinds(f))
	require.True(t, r.Settled)
}
