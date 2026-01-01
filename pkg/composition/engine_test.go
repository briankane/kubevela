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
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kubevela/pkg/cue/cuex"
	cuexhttp "github.com/kubevela/pkg/cue/cuex/providers/http"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	compprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
)

// things is an API of named things: PUT makes or changes one, GET reads it,
// DELETE removes it. failDelete answers every DELETE with 500; down drops
// every connection unanswered; status, when set, answers every request with
// it and retryAfter.
type things struct {
	mu         sync.Mutex
	items      map[string]string
	calls      []string
	failDelete bool
	failPut    bool
	down       bool
	status     int
	retryAfter string
}

func (a *things) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	name := strings.TrimPrefix(r.URL.Path, "/things/")
	a.calls = append(a.calls, r.Method+" "+name)
	if a.down {
		panic(http.ErrAbortHandler)
	}
	if a.status != 0 {
		if a.retryAfter != "" {
			w.Header().Set("Retry-After", a.retryAfter)
		}
		w.WriteHeader(a.status)
		return
	}
	switch r.Method {
	case http.MethodPut:
		if a.failPut {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		b, _ := io.ReadAll(r.Body)
		a.items[name] = string(b)
	case http.MethodGet:
		if _, ok := a.items[name]; !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = io.WriteString(w, a.items[name])
	case http.MethodDelete:
		if a.failDelete {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		delete(a.items, name)
	}
}

func (a *things) drop(down bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.down = down
}

func (a *things) take() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	c := a.calls
	a.calls = nil
	return c
}

// thing records itself after the PUT, so a failing PUT leaves no record; a
// recorded thing that then fails its check still keeps the record.
const thing = `import (
	"vela/composition"
	"vela/http"
)

parameter: {
	base: string
	size: *"s" | string
	check: *true | bool
	perCluster: *false | bool
}

_name: [if parameter.perCluster {"\(context.name)-\(context.cluster)"}, context.name][0]

#apply: {
	put: http.#Put & {$params: {url: "\(parameter.base)/things/\(_name)", request: body: parameter.size}}
	_ok: put.$returns.statusCode < 300
	rec: {if _ok {composition.#Record & {$params: {kind: "thing", id: {name: _name}, fields: {}}}}}
	outputs: {name: context.name, size: parameter.size}
	errs: [
		if !_ok {"PUT returned \(put.$returns.statusCode)"},
		if _ok if !parameter.check {"the check failed"},
	]
}

#read: {
	get: http.#Get & {$params: url: "\(parameter.base)/things/\(_name)"}
	exists: get.$returns.statusCode == 200
	drift: []
	keep: {}
	outputs: {}
	%s
}

#delete: {
	_recorded: len([for r in context.records if r.kind == "thing" {r}]) > 0
	del: {if _recorded {http.#Delete & {$params: url: "\(parameter.base)/things/\(_name)"}}}
	errs: [if _recorded if del.$returns.statusCode >= 300 {"DELETE returned \(del.$returns.statusCode)"}]
	%s
}
`

// pair makes two things, b after a.
const pair = `import "vela/composition"

parameter: {base: string, withB: *true | bool}
#apply: {
	a: composition.#Component & {$params: {name: "a", type: "thing", properties: {base: parameter.base}}}
	b: {if parameter.withB {composition.#Component & {$params: {name: "b", type: "thing", properties: {base: parameter.base, size: a.outputs.size}}}}}
	outputs: {}
	errs: []
}
`

type defs map[string]*Definition

func (d defs) Get(_ context.Context, typ string) (*Definition, error) {
	if def, ok := d[typ]; ok {
		return def, nil
	}
	return nil, fmt.Errorf("ComponentDefinition %q not found", typ)
}

type fixture struct {
	api   *things
	base  string
	now   time.Time
	store *MemoryStore
	defs  defs
	e     *Engine
	plain *fakePlain
}

func newFixture(t *testing.T, readExtra, deleteExtra string) *fixture {
	api := &things{items: map[string]string{}}
	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)
	f := &fixture{api: api, base: srv.URL, now: time.Date(2026, 12, 19, 9, 0, 0, 0, time.UTC), store: NewMemoryStore(), plain: &fakePlain{}}
	f.defs = defs{
		"thing": {Name: "thing", Namespace: "vela-system", Revision: "1", Composition: true,
			Template: fmt.Sprintf(thing, readExtra, deleteExtra), HealthPolicy: "isHealth: context.observed.exists"},
		"pair":    {Name: "pair", Namespace: "vela-system", Revision: "1", Composition: true, Template: pair},
		"worker":  {Name: "worker", Namespace: "vela-system", Revision: "1"},
		"workers": {Name: "workers", Namespace: "vela-system", Revision: "1", Composition: true, Template: workers},
	}
	f.e = &Engine{
		Compiler:    cuex.NewCompilerWithInternalPackages(compprovider.Package, cuexhttp.Package),
		Definitions: f.defs, Store: f.store, Plain: f.plain,
		App: App{Name: "app", Namespace: "team-a"},
		Now: func() time.Time { return f.now },
	}
	return f
}

var local = Placement{Cluster: "local", Namespace: "team-a"}

func (f *fixture) reconcile(t *testing.T, name, typ string, props map[string]any, p Placement) *Result {
	t.Helper()
	r, err := f.e.Reconcile(context.Background(), name, typ, props, p)
	require.NoError(t, err)
	return r
}

func TestApplyRunsAgainOnlyWhenItsInputsChange(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	r := f.reconcile(t, "x", "thing", props, local)
	require.True(t, r.Healthy)
	require.Equal(t, []string{"PUT x", "GET x"}, f.api.take())
	require.Equal(t, map[string]any{"name": "x", "size": "s"}, r.Outputs)

	// Same inputs, read not due: nothing is called.
	f.reconcile(t, "x", "thing", props, local)
	require.Empty(t, f.api.take())

	// A property changes: #apply again.
	props["size"] = "m"
	f.reconcile(t, "x", "thing", props, local)
	require.Equal(t, []string{"PUT x"}, f.api.take())

	// A new definition revision: #apply again.
	f.defs["thing"].Revision = "2"
	f.reconcile(t, "x", "thing", props, local)
	require.Equal(t, []string{"PUT x"}, f.api.take())

	// Another placement is its own run, with its own state.
	f.reconcile(t, "x", "thing", props, Placement{Cluster: "east", Namespace: "team-a"})
	require.Equal(t, []string{"PUT x", "GET x"}, f.api.take())
	require.NotNil(t, f.store.Get("x", "east"))
	require.NotNil(t, f.store.Get("x", "local"))
}

func TestRecordsAreKeptWhenApplyFailsAfterThem(t *testing.T) {
	f := newFixture(t, "", "")
	r := f.reconcile(t, "x", "thing", map[string]any{"base": f.base, "check": false}, local)
	require.Equal(t, []string{"the check failed"}, r.Errs)
	require.False(t, r.Settled)
	require.Nil(t, r.Outputs, "outputs only once settled")
	require.Len(t, f.store.Get("x", "local").Records, 1, "recorded the moment #Record was called")

	// Unsettled, so #apply runs on the next reconcile whatever the inputs.
	f.api.take()
	f.reconcile(t, "x", "thing", map[string]any{"base": f.base, "check": false}, local)
	require.Contains(t, f.api.take(), "PUT x")
	require.Len(t, f.store.Get("x", "local").Records, 1, "the same record replaced, not added")
}

func TestReadCadence(t *testing.T) {
	cases := map[string]struct {
		readExtra string
		engine    time.Duration
		due       time.Duration
	}{
		"the default":               {due: DefaultReadInterval},
		"the controller's":          {engine: 2 * time.Minute, due: 2 * time.Minute},
		"the controller's, floored": {engine: 10 * time.Second, due: MinReadInterval},
		"the definition's":          {readExtra: `interval: "20m"`, engine: 2 * time.Minute, due: 20 * time.Minute},
		"the definition's, floored": {readExtra: `interval: "5s"`, due: MinReadInterval},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, tc.readExtra, "")
			f.e.ReadInterval = tc.engine
			props := map[string]any{"base": f.base}
			r := f.reconcile(t, "x", "thing", props, local)
			require.True(t, r.Healthy)
			require.Equal(t, tc.due, r.Next)
			f.api.take()

			f.now = f.now.Add(tc.due - time.Second)
			f.reconcile(t, "x", "thing", props, local)
			require.Empty(t, f.api.take())
			f.now = f.now.Add(time.Second)
			f.reconcile(t, "x", "thing", props, local)
			require.Equal(t, []string{"GET x"}, f.api.take())
		})
	}
}

func TestUnhealthyIsReadEveryReconcile(t *testing.T) {
	f := newFixture(t, `keep: ready: false`, "")
	f.defs["thing"].HealthPolicy = "isHealth: context.observed.keep.ready"
	props := map[string]any{"base": f.base}
	f.reconcile(t, "x", "thing", props, local)
	f.now = f.now.Add(DefaultReadInterval)
	f.api.take()
	r := f.reconcile(t, "x", "thing", props, local)
	require.Equal(t, []string{"GET x"}, f.api.take())
	require.False(t, r.Healthy)
	require.Equal(t, DefaultRecheck, r.Next)
	f.api.take()
	f.reconcile(t, "x", "thing", props, local)
	require.Equal(t, []string{"GET x"}, f.api.take())
}

func TestPartsAreReportedAndRemovedInReverse(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	r := f.reconcile(t, "p", "pair", props, local)
	require.True(t, r.Healthy)
	require.Equal(t, []string{"PUT a", "GET a", "PUT b", "GET b"}, f.api.take())
	require.Equal(t, []string{"p/a", "p/b"}, []string{r.Parts[0].Path, r.Parts[1].Path})
	require.True(t, r.Parts[1].Healthy)

	// b is no longer asked for: removed, a untouched.
	props["withB"] = false
	r = f.reconcile(t, "p", "pair", props, local)
	require.Equal(t, []string{"DELETE b"}, f.api.take())
	require.Len(t, r.Parts, 1)

	props["withB"] = true
	f.reconcile(t, "p", "pair", props, local)
	f.api.take()
	res, err := f.e.Delete(context.Background(), "p", "local")
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Equal(t, []string{"DELETE b", "DELETE a"}, f.api.take())
	require.Empty(t, f.store.List())
}

func TestFailingDeleteHoldsThenSucceeds(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	f.reconcile(t, "p", "pair", props, local)
	f.api.take()
	f.api.failDelete = true

	res, err := f.e.Delete(context.Background(), "p", "local")
	require.NoError(t, err)
	require.Len(t, res.Held, 1)
	require.Equal(t, "p/b", res.Held[0].Path)
	require.Equal(t, "deleting p/b: DELETE returned 500", res.Held[0].Message())
	require.Equal(t, []string{"DELETE b"}, f.api.take(), "a waits behind b")
	require.NotNil(t, f.store.Get("p/a", "local"))

	// Held however long it fails, with no policy.
	f.now = f.now.Add(24 * time.Hour)
	res, err = f.e.Delete(context.Background(), "p", "local")
	require.NoError(t, err)
	require.Len(t, res.Held, 1)
	require.Equal(t, f.now.Add(-24*time.Hour), res.Held[0].Since)

	f.api.failDelete = false
	f.api.take()
	res, err = f.e.Delete(context.Background(), "p", "local")
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Equal(t, []string{"DELETE b", "DELETE a"}, f.api.take())
	require.Empty(t, f.store.List())
}

func TestOrphanAfterTheTimeoutWhenAskedFor(t *testing.T) {
	f := newFixture(t, "", `timeout: "10m"
	onTimeout: "orphan"`)
	props := map[string]any{"base": f.base}
	f.reconcile(t, "x", "thing", props, local)
	f.api.failDelete = true

	res, err := f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Len(t, res.Held, 1)
	f.now = f.now.Add(9 * time.Minute)
	res, err = f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Len(t, res.Held, 1, "inside its timeout it still holds")

	f.now = f.now.Add(time.Minute)
	res, err = f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Len(t, res.Orphaned, 1)
	require.Equal(t, `x left thing {"name":"x"} after its delete kept failing: DELETE returned 500`, res.Orphaned[0].Message())
	require.Empty(t, f.store.List())
}

func TestPruneDeletesComponentsNoLongerWanted(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	f.reconcile(t, "x", "thing", props, local)
	f.reconcile(t, "y", "thing", props, local)
	f.api.take()
	res, err := f.e.Prune(context.Background(), func(e v1beta1.CompositionEntry) bool { return e.Path == "x" })
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Equal(t, []string{"DELETE y"}, f.api.take())
	require.NotNil(t, f.store.Get("x", "local"))
}

func TestPruneDeletesAPlacementNoLongerWanted(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base, "perCluster": true}
	east := Placement{Cluster: "east", Namespace: "team-a"}
	f.reconcile(t, "x", "thing", props, local)
	f.reconcile(t, "x", "thing", props, east)
	f.api.take()
	res, err := f.e.Prune(context.Background(), func(e v1beta1.CompositionEntry) bool { return e.Cluster == "local" })
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Equal(t, []string{"DELETE x-east"}, f.api.take())
	require.NotNil(t, f.store.Get("x", "local"))
	require.Nil(t, f.store.Get("x", "east"))
}

// Placements that record the same object share it: dropping one leaves it for
// the others, and the last to go deletes it.
func TestASharedObjectIsDeletedByTheLastPlacement(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	east := Placement{Cluster: "east", Namespace: "team-a"}
	f.reconcile(t, "x", "thing", props, local)
	f.reconcile(t, "x", "thing", props, east)
	f.api.take()

	res, err := f.e.Prune(context.Background(), func(e v1beta1.CompositionEntry) bool { return e.Cluster == "local" })
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Empty(t, f.api.take(), "local still holds x")
	require.Nil(t, f.store.Get("x", "east"))
	require.NotNil(t, f.store.Get("x", "local"))
	require.Contains(t, f.api.items, "x")

	res, err = f.e.Prune(context.Background(), nil)
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Equal(t, []string{"DELETE x"}, f.api.take())
	require.Empty(t, f.store.List())
}

// Deleting the Application deletes a shared object once, whichever placement
// goes last.
func TestASharedObjectIsDeletedOnceWithTheApplication(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	f.reconcile(t, "x", "thing", props, local)
	f.reconcile(t, "x", "thing", props, Placement{Cluster: "east", Namespace: "team-a"})
	f.api.take()
	res, err := f.e.Prune(context.Background(), nil)
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Equal(t, []string{"DELETE x"}, f.api.take())
	require.Empty(t, f.store.List())
}

// A read that finds the object gone has #apply make it again.
func TestAMissingObjectIsMadeAgain(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	require.True(t, f.reconcile(t, "x", "thing", props, local).Healthy)
	f.api.mu.Lock()
	delete(f.api.items, "x")
	f.api.mu.Unlock()
	f.now = f.now.Add(10 * time.Minute)
	f.api.take()

	r := f.reconcile(t, "x", "thing", props, local)
	require.False(t, r.Healthy)
	r = f.reconcile(t, "x", "thing", props, local)
	require.Contains(t, f.api.take(), "PUT x")
	require.True(t, r.Healthy)
	require.Contains(t, f.api.items, "x")
}

const nested = `import "vela/composition"

parameter: {}
#apply: {
	inner: composition.#Component & {$params: {name: "n", type: "nested", properties: {}}}
	outputs: {}
	errs: []
}
`

func TestNestingIsBounded(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["nested"] = &Definition{Name: "nested", Revision: "1", Composition: true, Template: nested}
	r := f.reconcile(t, "top", "nested", nil, local)
	require.False(t, r.Settled)
	require.Len(t, r.Errs, 1)
	require.Contains(t, r.Errs[0], "compositions nest at most 8 deep")
}

// fakePlain dispatches nothing; it hands back one object per part and says
// healthy once checked.
type fakePlain struct {
	applied, checked []string
	deleted          []common.ClusterObjectReference
	healthy          bool
	// outputs answers the outputs a part asks for; one missing is not there yet.
	outputs map[string]any
	asked   []string
}

func (p *fakePlain) answer(c PlainComponent, res *PlainResult) *PlainResult {
	for _, o := range c.Outputs {
		p.asked = append(p.asked, o.Name)
		v, ok := p.outputs[o.Name]
		if !ok {
			res.Waiting = fmt.Sprintf("output %s is not there yet", o.Name)
			continue
		}
		if res.Outputs == nil {
			res.Outputs = map[string]any{}
		}
		res.Outputs[o.Name] = v
	}
	return res
}

func (p *fakePlain) Apply(_ context.Context, c PlainComponent) (*PlainResult, error) {
	p.applied = append(p.applied, c.Path)
	obj := common.ClusterObjectReference{Cluster: c.Placement.Cluster}
	obj.APIVersion, obj.Kind, obj.Namespace, obj.Name = "apps/v1", "Deployment", c.Placement.Namespace, fmt.Sprintf("%s-%v", c.Name, c.Properties["image"])
	return p.answer(c, &PlainResult{Healthy: p.healthy, Message: "rolling out", Objects: []common.ClusterObjectReference{obj}}), nil
}

func (p *fakePlain) Check(_ context.Context, c PlainComponent, _ []common.ClusterObjectReference) (*PlainResult, error) {
	p.checked = append(p.checked, c.Path)
	return p.answer(c, &PlainResult{Healthy: p.healthy, Message: "ready"}), nil
}

func TestLetGoRunsNoDelete(t *testing.T) {
	f := &fixture{store: NewMemoryStore(), plain: &fakePlain{}}
	ctx := context.Background()
	object := common.ClusterObjectReference{Cluster: "east"}
	object.Name = "db-cm"
	for _, e := range []v1beta1.CompositionEntry{
		{Path: "db", Cluster: "east", Children: []v1beta1.CompositionChild{{Name: "bucket"}, {Name: "cm"}}},
		{Path: "db/bucket", Cluster: "east", Records: []v1beta1.CompositionRecord{{Kind: "bucket"}}},
		{Path: "db/cm", Cluster: "east", Objects: []common.ClusterObjectReference{object}},
		{Path: "db", Cluster: "west"},
	} {
		require.NoError(t, f.store.Save(ctx, &e))
	}
	e := &Engine{Store: f.store, Plain: f.plain}
	var letGo []common.ClusterObjectReference
	require.NoError(t, e.LetGo(ctx, "db", "east", func(_ context.Context, objects []common.ClusterObjectReference) error {
		letGo = append(letGo, objects...)
		return nil
	}))
	require.Equal(t, []common.ClusterObjectReference{object}, letGo)
	require.Empty(t, f.plain.deleted)
	require.Len(t, f.store.List(), 1)
	require.NotNil(t, f.store.Get("db", "west"))
}

func (p *fakePlain) Delete(_ context.Context, objects []common.ClusterObjectReference) error {
	p.deleted = append(p.deleted, objects...)
	return nil
}

const workers = `import "vela/composition"

parameter: {image: string}
#apply: {
	w: composition.#Component & {$params: {name: "w", type: "worker", properties: {image: parameter.image}}}
	outputs: {}
	errs: []
}
`

const exposed = `import "vela/composition"

parameter: {}
#apply: {
	w: composition.#Component & {$params: {name: "w", type: "worker", properties: {image: "v1"},
		outputs: [{name: "ip", valueFrom: "output.status.ip"}]}}
	outputs: {if w.$returns.settled {ip: w.outputs.ip}}
	errs: []
}
`

func TestPlainOutputsArePassedOnOnceThere(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["exposed"] = &Definition{Name: "exposed", Namespace: "vela-system", Revision: "1", Composition: true, Template: exposed}
	f.plain.healthy = true
	r := f.reconcile(t, "e", "exposed", nil, local)
	require.False(t, r.Settled, "the part's output is not there yet")
	require.Equal(t, []string{"ip"}, f.plain.asked, "the part is asked for its outputs by name")
	require.Equal(t, "waiting for w", r.Message)
	require.Len(t, r.Parts, 1)
	require.Equal(t, "output ip is not there yet", r.Parts[0].Message)

	f.plain.outputs = map[string]any{"ip": "10.0.0.7"}
	r = f.reconcile(t, "e", "exposed", nil, local)
	require.True(t, r.Settled)
	require.Equal(t, map[string]any{"ip": "10.0.0.7"}, r.Outputs)
}

func TestPlainPartsAreDispatchedCheckedAndDeleted(t *testing.T) {
	f := newFixture(t, "", "")
	r := f.reconcile(t, "ws", "workers", map[string]any{"image": "v1"}, local)
	require.False(t, r.Healthy)
	require.Equal(t, "w: rolling out", r.Message)
	require.Equal(t, []string{"ws/w"}, f.plain.applied)
	require.Len(t, f.store.Get("ws/w", "local").Objects, 1)

	f.plain.healthy = true
	r = f.reconcile(t, "ws", "workers", map[string]any{"image": "v1"}, local)
	require.True(t, r.Healthy)
	require.Equal(t, []string{"ws/w"}, f.plain.checked, "settled and unchanged: checked, not dispatched again")

	// A new image dispatches a new object; the one it replaced is deleted.
	f.reconcile(t, "ws", "workers", map[string]any{"image": "v2"}, local)
	require.Len(t, f.plain.deleted, 1)
	require.Equal(t, "w-v1", f.plain.deleted[0].Name)

	_, err := f.e.Delete(context.Background(), "ws", "local")
	require.NoError(t, err)
	require.Equal(t, "w-v2", f.plain.deleted[1].Name)
	require.Empty(t, f.store.List())
}

// A component's parts are read back as recorded, without running anything.
func TestRecordedParts(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: res}
	f.defs["wrap"] = &Definition{Name: "wrap", Namespace: "vela-system", Revision: "1", Composition: true, Template: wrap}
	require.True(t, f.reconcile(t, "x", "wrap", map[string]any{"base": f.base, "size": "s"}, local).Settled)
	f.api.take()
	parts := f.e.RecordedParts("x", "local")
	require.Len(t, parts, 1)
	require.Equal(t, "x/inner", parts[0].Path)
	require.Equal(t, "res", parts[0].Type)
	require.Empty(t, f.api.take())
	require.Nil(t, f.e.RecordedParts("nothing", "local"))
}

// The hub is one place whether it is named or not: a part reconciled with no
// cluster and again as local keeps one entry and one object.
func TestTheHubIsOnePlaceNamedOrNot(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	f.reconcile(t, "x", "thing", props, Placement{Namespace: "team-a"})
	require.Equal(t, []string{"PUT x", "GET x"}, f.api.take())

	f.reconcile(t, "x", "thing", props, local)
	require.Empty(t, f.api.take(), "the same part on the same cluster is not made again")
	require.Len(t, f.store.List(), 1)
	require.Equal(t, "local", f.store.List()[0].Cluster)

	res, err := f.e.Prune(context.Background(), func(e v1beta1.CompositionEntry) bool { return e.Cluster == "local" })
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Empty(t, f.api.take(), "keeping local keeps the part")
}

// An entry an earlier build recorded with no cluster is the hub's.
func TestAnUnnamedHubEntryIsTheHubs(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	f.reconcile(t, "x", "thing", props, local)
	f.api.take()
	for _, e := range f.store.List() {
		require.NoError(t, f.store.Remove(context.Background(), e.Path, e.Cluster))
		e.Cluster = ""
		require.NoError(t, f.store.Save(context.Background(), &e))
	}
	f.reconcile(t, "x", "thing", props, local)
	require.Empty(t, f.api.take())
	require.NotNil(t, f.store.Get("x", "local"))
	require.NotNil(t, f.store.Get("x", ""))
	require.Len(t, f.store.List(), 1)
}
