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
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// row makes shop of a thing for each of names, in their order.
func (f *fixture) row(names ...string) {
	rev := "1"
	if was := f.defs["shop"]; was != nil {
		rev = was.Revision + "1"
	}
	tmpl := "parameter: {base: string}\n#apply: {\n"
	if len(names) > 0 {
		tmpl = "import \"vela/composition\"\n\n" + tmpl
	}
	for _, n := range names {
		tmpl += "\t" + n + `: composition.#Component & {$params: {name: "` + n + `", type: "thing", properties: {base: parameter.base}}}` + "\n"
	}
	f.defs["shop"] = &Definition{Name: "shop", Namespace: "vela-system", Revision: rev, Composition: true, Template: tmpl + "\toutputs: {}\n\terrs: []\n}\n"}
}

func TestPartsBehindAFailingDeleteAreDeletedOnceItSucceeds(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	f.row("a", "b", "c")
	f.reconcile(t, "x", "shop", props, local)
	f.api.take()

	f.row("a")
	f.api.failDelete = true
	r := f.reconcile(t, "x", "shop", props, local)
	require.False(t, r.Healthy)
	require.Equal(t, 1, count(f.api.take(), "DELETE c"))
	f.api.failDelete = false
	require.True(t, f.reconcile(t, "x", "shop", props, local).Settled)
	calls := f.api.take()
	require.Equal(t, 1, count(calls, "DELETE c"))
	require.Equal(t, 1, count(calls, "DELETE b"))
	require.Nil(t, f.store.Get("x/b", "local"))
}

func TestAComponentPutBackHalfWayThroughItsDeleteIsMadeAgain(t *testing.T) {
	f := newFixture(t, "", "")
	props := map[string]any{"base": f.base}
	f.row("a", "b")
	f.reconcile(t, "x", "shop", props, local)
	f.api.take()
	delete(f.api.items, "b")
	require.NoError(t, f.store.Remove(context.Background(), "x/b", "local"))

	f.api.failDelete = true
	res, err := f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Len(t, res.Held, 1)
	f.api.take()

	r := f.reconcile(t, "x", "shop", props, local)
	require.True(t, r.Settled, r.Message)
	require.Equal(t, 1, count(f.api.take(), "PUT b"))
}

// fakeRemovals has something run before parts of types, which holds them while
// waits says so.
type fakeRemovals struct {
	types map[string]bool
	waits map[string]string
	end   string

	asked, ended []string
}

func (r *fakeRemovals) Plan(_ context.Context, l *Leave) (bool, error) {
	l.Operation, l.Revision = "op-"+l.Since.UTC().Format("150405"), "app-v1"
	return r.types[l.Type], nil
}

func (r *fakeRemovals) Stand(_ context.Context, l Leave) (string, error) {
	r.asked = append(r.asked, l.Path+"@"+l.Cluster+" "+l.Operation)
	return r.waits[l.Path], nil
}

func (r *fakeRemovals) End(_ context.Context, l Leave) (string, error) {
	r.ended = append(r.ended, l.Path+" "+l.Operation)
	return r.end, nil
}

const backup = "waits for its backup"

// leaving is a fixture whose shop was made of names, each of which has a hook
// that holds it.
func leaving(t *testing.T, names ...string) (*fixture, *fakeRemovals, map[string]any) {
	f := newFixture(t, "", "")
	h := &fakeRemovals{types: map[string]bool{"thing": true}, waits: map[string]string{}}
	for _, n := range names {
		h.waits["x/"+n] = backup
	}
	f.e.Removals = h
	props := map[string]any{"base": f.base}
	f.row(names...)
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
	f.api.take()
	return f, h, props
}

func (f *fixture) pruneDropped(t *testing.T) *DeleteResult {
	t.Helper()
	res, err := f.e.PruneDropped(context.Background())
	require.NoError(t, err)
	return res
}

func TestADroppedPartWaitsForWhatRunsFirst(t *testing.T) {
	f, h, props := leaving(t, "api", "store")
	f.row("api")
	for range 2 {
		r := f.reconcile(t, "x", "shop", props, local)
		require.True(t, r.Settled, r.Message)
		require.True(t, r.Healthy, "the rest of it is out")
		require.Len(t, r.Parts, 1)
	}
	require.Empty(t, h.asked, "nothing runs before the rollout is over")
	for range 2 {
		res := f.pruneDropped(t)
		require.Len(t, res.Held, 1)
		require.True(t, res.Held[0].Waits)
		require.Equal(t, "x/store is still there: "+backup, res.Held[0].Message())
		f.now = f.now.Add(time.Minute)
	}
	require.Equal(t, []string{"x/store@local op-090000", "x/store@local op-090000"}, h.asked)
	require.Equal(t, "app-v1", f.store.Get("x/store", "local").Leaving.Revision)
	require.Zero(t, count(f.api.take(), "DELETE store"))

	delete(h.waits, "x/store")
	require.Empty(t, f.pruneDropped(t).Held)
	require.Equal(t, 1, count(f.api.take(), "DELETE store"))
	require.Nil(t, f.store.Get("x/store", "local"))
	require.NotNil(t, f.store.Get("x/api", "local"))
}

func TestAPartWithNothingToRunFirstIsDeletedAtOnce(t *testing.T) {
	f, h, props := leaving(t, "api", "store")
	h.types = nil
	f.row("api")
	require.True(t, f.reconcile(t, "x", "shop", props, local).Settled)
	require.Equal(t, 1, count(f.api.take(), "DELETE store"))
	require.Empty(t, h.asked)
}

func TestDroppedPartsGoOneAfterTheOther(t *testing.T) {
	f, h, props := leaving(t, "a", "b", "c")
	f.row()
	require.True(t, f.reconcile(t, "x", "shop", props, local).Settled)
	require.Len(t, f.pruneDropped(t).Held, 1)
	require.Equal(t, []string{"x/c@local op-090000"}, h.asked)
	h.waits = map[string]string{"x/a": backup}
	res := f.pruneDropped(t)
	require.Equal(t, "x/a", res.Held[0].Path)
	require.Equal(t, []string{"DELETE c", "DELETE b"}, f.api.take())
}

func TestWhatWasMadeBeforeAPartThatWaitsGoesAfterIt(t *testing.T) {
	f, h, props := leaving(t, "a", "b")
	f.defs["plainer"] = f.defs["thing"]
	h.types = map[string]bool{"thing": true}
	f.store.entries[[3]string{"x/a", "local", ""}].Type = "plainer"
	f.row()
	require.True(t, f.reconcile(t, "x", "shop", props, local).Settled)
	require.Len(t, f.pruneDropped(t).Held, 1)
	require.Empty(t, f.api.take(), "a waits behind b")
	delete(h.waits, "x/b")
	require.Empty(t, f.pruneDropped(t).Held)
	require.Equal(t, []string{"DELETE b", "DELETE a"}, f.api.take())
	require.Equal(t, 2, len(h.asked), "a has nothing to ask")
}

func TestADroppedPartPutBackIsAsItWas(t *testing.T) {
	f, h, props := leaving(t, "api", "store")
	f.row("api")
	f.reconcile(t, "x", "shop", props, local)
	f.pruneDropped(t)
	f.api.take()

	f.row("api", "store")
	h.end = "waits for its Operation to end"
	r := f.reconcile(t, "x", "shop", props, local)
	require.False(t, r.Settled)
	require.Empty(t, r.Errs)
	require.Equal(t, "store: "+h.end, r.Message)
	h.end = ""
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
	require.Equal(t, "x/store op-090000", h.ended[0])
	require.Nil(t, f.store.Get("x/store", "local").Leaving)
	require.Empty(t, f.pruneDropped(t).Held)
	require.Zero(t, count(f.api.take(), "DELETE store"))

	// It has another Operation when it is dropped again.
	f.now = f.now.Add(time.Hour)
	f.row("api")
	f.reconcile(t, "x", "shop", props, local)
	f.pruneDropped(t)
	require.Equal(t, "x/store@local op-100000", h.asked[len(h.asked)-1])
}

func TestAPartIsAskedAboutWhenItsWholeComponentGoes(t *testing.T) {
	f, h, props := leaving(t, "a", "b")
	for range 2 {
		res, err := f.e.Delete(context.Background(), "x", "local")
		require.NoError(t, err)
		require.Len(t, res.Held, 1)
		require.Equal(t, "x/b", res.Held[0].Path)
		require.True(t, res.Held[0].Waits)
	}
	require.Empty(t, f.pruneDropped(t).Held, "it is its component's to delete")
	require.Empty(t, f.api.take())
	delete(h.waits, "x/b")
	_, err := f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Equal(t, []string{"DELETE b"}, f.api.take())

	// Put back, what is gone is made again and what waits stays.
	require.True(t, f.reconcile(t, "x", "shop", props, local).Settled)
	calls := f.api.take()
	require.Equal(t, 1, count(calls, "PUT b"))
	require.Len(t, h.ended, 1)

	h.waits = nil
	res, err := f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Empty(t, f.store.List())
}

func TestADroppedPartGoesBeforeTheRestOfItsComponent(t *testing.T) {
	f, h, props := leaving(t, "a", "b")
	delete(h.waits, "x/a")
	f.row("a")
	f.reconcile(t, "x", "shop", props, local)
	f.api.take()
	res, err := f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Len(t, res.Held, 1)
	require.Empty(t, f.api.take())
	h.waits = nil
	_, err = f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Equal(t, []string{"DELETE b", "DELETE a"}, f.api.take())
	require.Empty(t, f.store.List())
}

func TestAPartsOwnHookIsBeforeThoseInIt(t *testing.T) {
	f, h, props := leaving(t, "a")
	f.defs["outer"] = &Definition{Name: "outer", Namespace: "vela-system", Revision: "1", Composition: true, Template: `import "vela/composition"

parameter: {base: string, without: *false | bool}
#apply: {
	db: {if !parameter.without {composition.#Component & {$params: {name: "db", type: "shop", properties: {base: parameter.base}}}}}
	outputs: {}
	errs: []
}
`}
	h.types["shop"] = true
	h.waits = map[string]string{"y/db": backup, "y/db/a": backup}
	f.reconcile(t, "y", "outer", props, local)
	props["without"] = true
	require.True(t, f.reconcile(t, "y", "outer", props, local).Settled)
	require.Equal(t, "y/db", f.pruneDropped(t).Held[0].Path)
	delete(h.waits, "y/db")
	require.Equal(t, "y/db/a", f.pruneDropped(t).Held[0].Path)
	h.types["shop"] = false
	require.Equal(t, "y/db/a", f.pruneDropped(t).Held[0].Path)
	require.Equal(t, []string{"y/db@local op-090000", "y/db@local op-090000", "y/db/a@local op-090000", "y/db/a@local op-090000"}, h.asked, "one that let go is not asked about again")
	h.waits = nil
	require.Empty(t, f.pruneDropped(t).Held)
	require.Nil(t, f.store.Get("y/db", "local"))
}

func TestAHubOnlyPartIsAskedAboutOnceTheLastPlacementDropsIt(t *testing.T) {
	f, props := hubFixture(t)
	h := &fakeRemovals{types: map[string]bool{"thing": true}, waits: map[string]string{"x/cat": backup}}
	f.e.Removals = h
	f.reconcile(t, "x", "hubbed", props, east)
	f.reconcile(t, "x", "hubbed", props, west)
	without := map[string]any{"base": f.base, "noCat": true}
	require.True(t, f.reconcile(t, "x", "hubbed", without, east).Settled)
	require.Empty(t, f.pruneDropped(t).Held)
	require.True(t, f.reconcile(t, "x", "hubbed", without, west).Settled)
	for range 2 {
		require.Len(t, f.pruneDropped(t).Held, 1)
	}
	require.Equal(t, []string{"x/cat@local op-090000", "x/cat@local op-090000"}, h.asked)
	require.Zero(t, count(f.api.take(), "DELETE cat"))

	// One placement asks for it again, differently from what the last one did.
	f.reconcile(t, "x", "hubbed", map[string]any{"base": f.base, "byCluster": true}, east)
	require.Nil(t, f.store.Get("x/cat", "local").Leaving)
	require.Equal(t, []string{"east"}, askers(f.store.Get("x/cat", "local")))
	require.True(t, f.reconcile(t, "x", "hubbed", map[string]any{"base": f.base, "byCluster": true}, east).Healthy)

	f.reconcile(t, "x", "hubbed", without, east)
	h.waits = nil
	require.Empty(t, f.pruneDropped(t).Held)
	require.Equal(t, 1, count(f.api.take(), "DELETE cat"))
}

func TestNothingIsAskedAboutWhatIsKeptOrStillUsed(t *testing.T) {
	f, h, props := leaving(t, "a", "b")
	f.reconcile(t, "x", "shop", props, east)
	f.row("a")
	// Both record the one b.
	f.reconcile(t, "x", "shop", props, local)
	require.Nil(t, f.store.Get("x/b", "local"), "east has it still")
	f.reconcile(t, "x", "shop", props, east)
	require.Len(t, f.pruneDropped(t).Held, 1)
	require.Equal(t, []string{"x/b@east op-090000"}, h.asked)

	f, h, props = leaving(t, "a", "b")
	f.e.Drift.Orphan = true
	f.reconcile(t, "x", "shop", props, local)
	f.row("a")
	f.reconcile(t, "x", "shop", props, local)
	require.Nil(t, f.store.Get("x/b", "local"))
	require.Empty(t, h.asked)
	require.Zero(t, count(f.api.take(), "DELETE b"))
}

func TestADroppedPartGoesWithItsCluster(t *testing.T) {
	f, h, props := leaving(t, "a", "b")
	f.row("a")
	f.reconcile(t, "x", "shop", props, local)
	_, err := f.e.Abandon(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Empty(t, f.store.List())
	require.Empty(t, h.asked)

	f, _, props = leaving(t, "a", "b")
	f.row("a")
	f.reconcile(t, "x", "shop", props, local)
	require.NoError(t, f.e.LetGo(context.Background(), "x", "local", releaseNothing))
	require.Empty(t, f.store.List())
}
