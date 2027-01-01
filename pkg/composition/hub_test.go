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
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// hubbed makes a thing per placement and one, cat, at the hub whatever the
// placements. bySize sets cat's size to the placement's cluster, so the
// placements ask for it differently; noCat stops asking for it.
const hubbed = `import "vela/composition"

parameter: {base: string, byCluster: *false | bool, noCat: *false | bool}
#apply: {
	db: composition.#Component & {$params: {name: "db", type: "thing", properties: {base: parameter.base, perCluster: true}}}
	cat: {if !parameter.noCat {composition.#Component & {$params: {name: "cat", type: "thing", hubOnly: true,
		properties: {base: parameter.base, size: [if parameter.byCluster {context.cluster}, "s"][0]}}}}}
	outputs: {}
	errs: []
}
`

var (
	east  = Placement{Cluster: "east", Namespace: "team-a"}
	west  = Placement{Cluster: "west", Namespace: "team-b"}
	south = Placement{Cluster: "south", Namespace: "team-a"}
)

func hubFixture(t *testing.T) (*fixture, map[string]any) {
	f := newFixture(t, "", "")
	f.defs["hubbed"] = &Definition{Name: "hubbed", Namespace: "vela-system", Revision: "1", Composition: true, Template: hubbed}
	return f, map[string]any{"base": f.base}
}

func count(calls []string, call string) int {
	n := 0
	for _, c := range calls {
		if c == call {
			n++
		}
	}
	return n
}

// A hub-only part runs once, at the hub, however many placements ask for it:
// one entry, one create, one read, in the Application's namespace.
func TestAHubOnlyPartRunsOnceAtTheHub(t *testing.T) {
	f, props := hubFixture(t)
	for _, p := range []Placement{east, west, south} {
		r := f.reconcile(t, "x", "hubbed", props, p)
		require.True(t, r.Settled, r.Message)
	}
	calls := f.api.take()
	require.Equal(t, 1, count(calls, "PUT cat"), calls)
	require.Equal(t, 1, count(calls, "GET cat"), calls)
	for _, c := range []string{"east", "west", "south"} {
		require.Equal(t, 1, count(calls, "PUT db-"+c), calls)
		require.Nil(t, f.store.Get("x/cat", c))
		root := f.store.Get("x", c)
		require.Len(t, root.Children, 2)
		require.True(t, root.Children[1].HubOnly)
	}
	cat := f.store.Get("x/cat", "local")
	require.NotNil(t, cat)
	require.Equal(t, "team-a", cat.Namespace)
	require.ElementsMatch(t, []string{"east", "west", "south"}, askers(cat))

	// Each placement reports it among its parts.
	r := f.reconcile(t, "x", "hubbed", props, west)
	var paths []string
	for _, p := range r.Parts {
		paths = append(paths, p.Path)
	}
	require.Equal(t, []string{"x/db", "x/cat"}, paths)
}

func askers(e *v1beta1.CompositionEntry) []string {
	var out []string
	for _, a := range e.Asks {
		out = append(out, a.Cluster)
	}
	return out
}

// A hub-only part asked for by a placement at the hub too is the same part.
func TestAHubOnlyPartAskedForAtTheHubIsTheSamePart(t *testing.T) {
	f, props := hubFixture(t)
	f.reconcile(t, "x", "hubbed", props, local)
	f.reconcile(t, "x", "hubbed", props, east)
	calls := f.api.take()
	require.Equal(t, 1, count(calls, "PUT cat"), calls)
	require.ElementsMatch(t, []string{"local", "east"}, askers(f.store.Get("x/cat", "local")))
}

// A hub-only part is read once per read interval, not once per placement.
func TestAHubOnlyPartIsReadOncePerInterval(t *testing.T) {
	f, props := hubFixture(t)
	f.reconcile(t, "x", "hubbed", props, east)
	f.reconcile(t, "x", "hubbed", props, west)
	f.api.take()
	f.now = f.now.Add(DefaultReadInterval + 1)
	f.reconcile(t, "x", "hubbed", props, east)
	f.reconcile(t, "x", "hubbed", props, west)
	require.Equal(t, 1, count(f.api.take(), "GET cat"))
}

// A placement that goes leaves the hub-only part to those still asking for
// it; the last to go runs its #delete.
func TestAHubOnlyPartGoesWithTheLastPlacement(t *testing.T) {
	f, props := hubFixture(t)
	f.reconcile(t, "x", "hubbed", props, east)
	f.reconcile(t, "x", "hubbed", props, west)
	f.api.take()

	res, err := f.e.Prune(context.Background(), func(e v1beta1.CompositionEntry) bool { return e.Cluster != "east" })
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Equal(t, []string{"DELETE db-east"}, f.api.take())
	require.Equal(t, []string{"west"}, askers(f.store.Get("x/cat", "local")))

	res, err = f.e.Prune(context.Background(), nil)
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.ElementsMatch(t, []string{"DELETE db-west", "DELETE cat"}, f.api.take())
	require.Nil(t, f.store.Get("x/cat", "local"))
}

// A placement that stops asking for a hub-only part leaves it to the others.
func TestAPlacementThatStopsAskingLeavesTheHubOnlyPartToTheOthers(t *testing.T) {
	f, props := hubFixture(t)
	f.reconcile(t, "x", "hubbed", props, east)
	f.reconcile(t, "x", "hubbed", props, west)
	f.api.take()
	without := map[string]any{"base": f.base, "noCat": true}

	f.reconcile(t, "x", "hubbed", without, east)
	require.Zero(t, count(f.api.take(), "DELETE cat"))
	require.Equal(t, []string{"west"}, askers(f.store.Get("x/cat", "local")))

	f.reconcile(t, "x", "hubbed", without, west)
	require.Equal(t, 1, count(f.api.take(), "DELETE cat"))
	require.Nil(t, f.store.Get("x/cat", "local"))
}

// Placements asking for a hub-only part differently don't take turns
// changing it: it keeps what it has until they agree, and says who differs.
func TestAHubOnlyPartWaitsForItsPlacementsToAgree(t *testing.T) {
	f, props := hubFixture(t)
	f.reconcile(t, "x", "hubbed", props, east)
	f.reconcile(t, "x", "hubbed", props, west)
	f.api.take()
	byCluster := map[string]any{"base": f.base, "byCluster": true}

	f.reconcile(t, "x", "hubbed", byCluster, east)
	f.reconcile(t, "x", "hubbed", byCluster, west)
	f.reconcile(t, "x", "hubbed", byCluster, east)
	require.Zero(t, count(f.api.take(), "PUT cat"))
	cat := f.store.Get("x/cat", "local")
	require.Equal(t, "s", f.api.items["cat"])
	require.Contains(t, cat.Message, "waits for its placements to agree")
	require.Contains(t, cat.Message, "east")
	require.Contains(t, cat.Message, "west")

	// Once they agree again it settles, with nothing to change.
	f.reconcile(t, "x", "hubbed", props, east)
	require.Contains(t, f.store.Get("x/cat", "local").Message, "agree", "west still asks for its own")
	f.reconcile(t, "x", "hubbed", props, west)
	require.Zero(t, count(f.api.take(), "PUT cat"))
	require.NotContains(t, f.store.Get("x/cat", "local").Message, "agree")
}

// A change that reaches every placement, one at a time as a rollout does,
// changes the hub-only part once, when the last of them asks for it.
func TestAHubOnlyPartChangesWhenTheLastPlacementAsks(t *testing.T) {
	f, props := hubFixture(t)
	f.reconcile(t, "x", "hubbed", props, east)
	f.reconcile(t, "x", "hubbed", props, west)
	f.api.take()
	f.defs["hubbed"] = &Definition{Name: "hubbed", Namespace: "vela-system", Revision: "2", Composition: true,
		Template: strings.Replace(hubbed, `"s"][0]`, `"m"][0]`, 1)}

	// East is healthy while it waits, so a rollout goes on to west.
	r := f.reconcile(t, "x", "hubbed", props, east)
	require.True(t, r.Settled && r.Healthy, "%+v", r)
	require.Zero(t, count(f.api.take(), "PUT cat"))
	f.reconcile(t, "x", "hubbed", props, west)
	require.Equal(t, 1, count(f.api.take(), "PUT cat"))
	require.Equal(t, "m", f.api.items["cat"])
}

// A part can't turn hub-only, or stop being, while it exists.
func TestHubOnlyCannotChangeOnAPartThatExists(t *testing.T) {
	f, props := hubFixture(t)
	f.reconcile(t, "x", "hubbed", props, east)
	f.defs["hubbed"] = &Definition{Name: "hubbed", Namespace: "vela-system", Revision: "2", Composition: true,
		Template: `import "vela/composition"

parameter: {base: string}
#apply: {
	cat: composition.#Component & {$params: {name: "cat", type: "thing", properties: {base: parameter.base}}}
	outputs: {}
	errs: []
}
`}
	r := f.reconcile(t, "x", "hubbed", props, east)
	require.False(t, r.Settled)
	require.Contains(t, r.Message, `cat: hubOnly can't change on a part that exists`)
}

// listed makes a thing per placement, sized for its cluster, and one at the
// hub listing every placement's size, read from context.placements.
const listed = `import (
	"list"
	"strings"
	"vela/composition"
)

parameter: {base: string}
#apply: {
	db: composition.#Component & {$params: {name: "db", type: "thing", properties: {base: parameter.base, perCluster: true, size: context.cluster}}}
	_sizes: list.SortStrings([for _, p in context.placements if p.db != _|_ {p.db.outputs.size}])
	cat: composition.#Component & {$params: {name: "cat", type: "thing", hubOnly: true,
		properties: {base: parameter.base, size: strings.Join(_sizes, ",")}}}
	outputs: {}
	errs: []
}
`

// rounds reconciles every placement once a round, a recheck apart, until
// done holds; it says how many rounds that took.
func (f *fixture) rounds(t *testing.T, props map[string]any, ps []Placement, done func() bool) int {
	t.Helper()
	for n := 1; n <= 5; n++ {
		for _, p := range ps {
			f.reconcile(t, "x", "listed", props, p)
		}
		if done() {
			return n
		}
		f.now = f.now.Add(DefaultRecheck)
	}
	msg := ""
	if cat := f.store.Get("x/cat", "local"); cat != nil {
		msg = cat.Message
	}
	t.Fatalf("not done after 5 rounds: cat is %q, %s; east says %s", f.api.items["cat"], msg, f.store.Get("x", "east").Message)
	return 0
}

// A hub-only part reads every placement's outputs through context.placements,
// and follows them as placements come and change.
func TestAHubOnlyPartSeesEveryPlacement(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["listed"] = &Definition{Name: "listed", Namespace: "vela-system", Revision: "1", Composition: true, Template: listed}
	props := map[string]any{"base": f.base}

	n := f.rounds(t, props, []Placement{east, west}, func() bool { return f.api.items["cat"] == "east,west" })
	require.LessOrEqual(t, n, 3)
	require.LessOrEqual(t, count(f.api.take(), "PUT cat"), 3)

	f.rounds(t, props, []Placement{east, west, south}, func() bool { return f.api.items["cat"] == "east,south,west" })
	require.NotContains(t, f.store.Get("x/cat", "local").Message, "agree")

	// Settled, nothing runs #apply again.
	f.api.take()
	f.reconcile(t, "x", "listed", props, east)
	f.reconcile(t, "x", "listed", props, west)
	require.Empty(t, f.api.take())
}

// A composition that doesn't read context.placements keeps no hash of it.
func TestOnlyAPartReadingThePlacementsKeepsTheirHash(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["listed"] = &Definition{Name: "listed", Namespace: "vela-system", Revision: "1", Composition: true, Template: listed}
	f.defs["hubbed"] = &Definition{Name: "hubbed", Namespace: "vela-system", Revision: "1", Composition: true, Template: hubbed}
	props := map[string]any{"base": f.base}
	f.reconcile(t, "x", "listed", props, east)
	f.reconcile(t, "y", "hubbed", props, east)
	require.NotEmpty(t, f.store.Get("x", "east").PlacementsHash)
	require.Empty(t, f.store.Get("y", "east").PlacementsHash)
}

// Many placements asking and leaving at once each keep their ask. The hub
// entry holds an ask that never agrees, so nothing compiles: this runs under
// the race detector, which CUE's shared imports keep the compiling test out of.
func TestPlacementsAskingAndLeavingAtOnceKeepEveryAsk(t *testing.T) {
	f, _ := hubFixture(t)
	ctx := context.Background()
	require.NoError(t, f.store.Save(ctx, &v1beta1.CompositionEntry{
		Path: "x/cat", Cluster: hubCluster, Type: "thing",
		Asks: []v1beta1.CompositionAsk{{Cluster: "seed", InputHash: "never"}},
	}))
	clusters := make([]string, 16)
	for i := range clusters {
		clusters[i] = fmt.Sprintf("c%d", i)
	}
	atOnce := func(do func(e *Engine, i int)) {
		var wg sync.WaitGroup
		for i := range clusters {
			wg.Add(1)
			e := *f.e
			go func(i int) {
				defer wg.Done()
				do(&e, i)
			}(i)
		}
		wg.Wait()
	}

	atOnce(func(e *Engine, i int) {
		r, err := e.askHub(ctx, "x/cat", "thing", map[string]any{"size": clusters[i]}, nil, clusters[i])
		require.NoError(t, err)
		require.Contains(t, r.Message, "waits for its placements to agree")
	})
	require.ElementsMatch(t, append([]string{"seed"}, clusters...), askers(f.store.Get("x/cat", hubCluster)))

	atOnce(func(e *Engine, i int) {
		require.NoError(t, e.leaveHub(ctx, "x/cat", clusters[i], func(*Engine) error { return errors.New("seed asks still") }))
	})
	require.Equal(t, []string{"seed"}, askers(f.store.Get("x/cat", hubCluster)))
}
