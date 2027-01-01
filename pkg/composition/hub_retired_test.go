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
	"strings"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	compprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
)

// hubChanged is x at each of ps as hubbed, which may change type. rehubbed is
// hubbed with another part of its own; hubpair asks for a pair at the hub,
// hubworker for a plain part, and catted for a cat of each placement's own.
func hubChanged(t *testing.T, typ string, ps ...Placement) (*fixture, map[string]any) {
	f, props := hubFixture(t)
	f.e.Retires = func(context.Context, string, string) (bool, error) { return true, nil }
	add := func(name, template string) {
		f.defs[name] = &Definition{Name: name, Namespace: "vela-system", Revision: "1", Composition: true, Template: template}
	}
	add("rehubbed", strings.Replace(hubbed, `name: "db"`, `name: "sql"`, 1))
	add("hubpair", strings.Replace(hubbed, `{name: "cat", type: "thing", hubOnly: true,
		properties: {base: parameter.base, size: [if parameter.byCluster {context.cluster}, "s"][0]}}`, `{name: "cat", type: "pair", hubOnly: true,
		properties: {base: parameter.base}}`, 1))
	add("hubworker", strings.Replace(hubbed, `{name: "cat", type: "thing", hubOnly: true,
		properties: {base: parameter.base, size: [if parameter.byCluster {context.cluster}, "s"][0]}}`, `{name: "cat", type: "worker", hubOnly: true,
		properties: {image: "one"}}`, 1))
	add("catted", strings.Replace(hubbed, "hubOnly: true,", "", 1))
	for _, p := range ps {
		f.reconcile(t, "x", typ, props, p)
	}
	f.api.take()
	return f, props
}

func (f *fixture) pruneRetired(t *testing.T) *DeleteResult {
	t.Helper()
	res, err := f.e.PruneRetired(context.Background(), none)
	require.NoError(t, err)
	return res
}

func TestAHubOnlyPartThatTheNewTypeAsksForStays(t *testing.T) {
	f, props := hubChanged(t, "hubbed", east, west)
	for _, p := range []Placement{east, west} {
		f.reconcile(t, "x", "rehubbed", props, p)
	}
	require.Zero(t, count(f.api.take(), "PUT cat"))
	require.Empty(t, f.pruneRetired(t).Held)
	require.ElementsMatch(t, []string{"DELETE db-east", "DELETE db-west"}, f.api.take())
	require.Equal(t, []string{"east", "west"}, askers(f.store.Get("x/cat", "local")))
	require.Empty(t, f.store.Retired())
}

func TestAHubOnlyPartThatTheNewTypeDoesNotAskForGoesWithTheLastOfTheOld(t *testing.T) {
	f, props := hubChanged(t, "hubbed", east, west)
	f.reconcile(t, "x", "thing", props, east)
	f.api.take()
	f.pruneRetired(t)
	require.Equal(t, []string{"DELETE db-east"}, f.api.take())
	require.Equal(t, []string{"west"}, askers(f.store.Get("x/cat", "local")))

	f.reconcile(t, "x", "thing", props, west)
	f.api.take()
	f.api.failDelete = true
	res := f.pruneRetired(t)
	require.Equal(t, "deleting x/cat, as it was as hubbed: DELETE returned 500", res.Held[0].Message())
	f.api.failDelete = false
	f.api.take()
	require.Empty(t, f.pruneRetired(t).Held)
	require.Equal(t, []string{"DELETE cat", "DELETE db-west"}, f.api.take())
	require.Nil(t, f.store.Get("x/cat", "local"))
	require.Empty(t, f.store.Retired())
}

// The current type gives a part up while what it was is still there.
func TestAHubOnlyPartThatOnlyTheOldTypeStillAsksForStays(t *testing.T) {
	f, props := hubChanged(t, "hubbed", east)
	f.reconcile(t, "x", "rehubbed", props, east)
	f.reconcile(t, "x", "rehubbed", map[string]any{"base": f.base, "noCat": true}, east)
	require.Zero(t, count(f.api.take(), "DELETE cat"))
	f.pruneRetired(t)
	require.Equal(t, 1, count(f.api.take(), "DELETE cat"))
}

// The hub's own placement changes type: what runs there for the others is not its to set aside.
func TestAChangeOfTypeAtTheHubLeavesTheHubOnlyPartToTheOthers(t *testing.T) {
	f, props := hubChanged(t, "hubpair", local, east)
	f.reconcile(t, "x", "thing", props, local)
	for _, path := range []string{"x/cat", "x/cat/a", "x/cat/b"} {
		require.NotNil(t, f.store.Get(path, "local"), path)
	}
	f.api.take()
	f.pruneRetired(t)
	require.Equal(t, []string{"DELETE db-local"}, f.api.take())

	f.reconcile(t, "x", "thing", props, east)
	f.api.take()
	f.pruneRetired(t)
	require.Equal(t, []string{"DELETE b", "DELETE a", "DELETE db-east"}, f.api.take())
	require.Empty(t, f.store.Retired())
	require.Len(t, f.store.List(), 2)
}

func TestAHubOnlyPartOfATypeThatComesBackIsStillAskedFor(t *testing.T) {
	f, props := hubChanged(t, "hubbed", east, local)
	for _, typ := range []string{"thing", "hubbed"} {
		for _, p := range []Placement{east, local} {
			f.reconcile(t, "x", typ, props, p)
		}
	}
	f.api.take()
	f.pruneRetired(t)
	require.Equal(t, []string{"DELETE x"}, f.api.take())
	require.Equal(t, []string{"east", "local"}, askers(f.store.Get("x/cat", "local")))
}

// The new type has a part of its own at the hub under the hub-only part's name.
func TestAHubOnlyPartThatIsNowAPlacementsOwnIsNotDeleted(t *testing.T) {
	f, props := hubChanged(t, "hubbed", local, east)
	for _, p := range []Placement{local, east} {
		f.reconcile(t, "x", "catted", props, p)
	}
	f.api.take()
	f.pruneRetired(t)
	require.Zero(t, count(f.api.take(), "DELETE cat"))
	cat := f.store.Get("x/cat", "local")
	require.NotNil(t, cat)
	require.Empty(t, cat.Asks)

	// And back, with what both made in the one entry.
	for _, p := range []Placement{east, local} {
		f.reconcile(t, "x", "hubbed", props, p)
	}
	f.api.take()
	f.reconcile(t, "x", "catted", props, local)
	n := 0
	for _, e := range f.store.List() {
		if e.Path == "x/cat" && e.Cluster == "local" {
			n++
			require.Len(t, e.Records, 1)
		}
	}
	require.Equal(t, 1, n)
}

func TestWhatAnotherPartHasIsNotDeletedWithAHubOnlyPart(t *testing.T) {
	ctx := context.Background()
	f, props := hubChanged(t, "hubbed", east)
	f.reconcile(t, "x", "thing", props, east)
	x := f.store.Get("x", "east")
	x.Records = append(x.Records, f.store.Get("x/cat", "local").Records...)
	require.NoError(t, f.store.Save(ctx, x))
	f.api.take()
	f.pruneRetired(t)
	require.Equal(t, []string{"DELETE db-east"}, f.api.take())
}

func TestAHubOnlyPartIsLetGoOfWithTheLastOfTheOld(t *testing.T) {
	ctx := context.Background()
	f, props := hubChanged(t, "hubworker", east, west)
	for _, p := range []Placement{east, west} {
		f.reconcile(t, "x", "thing", props, p)
	}
	f.api.take()
	var letGo []common.ClusterObjectReference
	release := func(_ context.Context, objects []common.ClusterObjectReference) error {
		letGo = append(letGo, objects...)
		return nil
	}
	was := f.e.OfRetired("hubworker")
	require.NoError(t, was.LetGo(ctx, "x", "east", release))
	require.Empty(t, letGo)
	require.Equal(t, []string{"west"}, askers(f.store.Get("x/cat", "local")))
	require.NoError(t, was.LetGo(ctx, "x", "west", release))
	require.Len(t, letGo, 1)
	require.Equal(t, "local", letGo[0].Cluster)
	require.Nil(t, f.store.Get("x/cat", "local"))
	require.Empty(t, f.plain.deleted)
	require.Empty(t, f.api.take())
}

// The cluster is gone, the hub is not: what ran there for it is deleted.
func TestAHubOnlyPartOfAClusterThatIsGoneIsDeletedAtTheHub(t *testing.T) {
	ctx := context.Background()
	f, _ := hubChanged(t, "hubbed", east, west)
	res, err := f.e.Abandon(ctx, "x", "east")
	require.NoError(t, err)
	require.Len(t, res.Orphaned, 1)
	require.Equal(t, "x/db", res.Orphaned[0].Path)
	require.Empty(t, f.api.take())
	require.Equal(t, []string{"west"}, askers(f.store.Get("x/cat", "local")))

	f.api.failDelete = true
	res, err = f.e.Abandon(ctx, "x", "west")
	require.NoError(t, err)
	require.Len(t, res.Held, 1)
	require.NotNil(t, f.store.Get("x", "west"), "it is tried again")
	f.api.failDelete = false
	f.api.take()
	res, err = f.e.Abandon(ctx, "x", "west")
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Equal(t, []string{"DELETE cat"}, f.api.take())
	require.Empty(t, f.store.List())
}

// A #delete reads the placements of the type it is of.
func TestADeleteOfWhatItWasReadsThePlacementsItHad(t *testing.T) {
	f, props := hubChanged(t, "hubbed")
	f.defs["telling"] = &Definition{Name: "telling", Namespace: "vela-system", Revision: "1", Composition: true, Template: `import (
	"vela/composition"
	"vela/http"
)

parameter: {base: string}
#apply: {
	db: composition.#Component & {$params: {name: "db", type: "thing", properties: {base: parameter.base, perCluster: true}}}
	outputs: {}
	errs: []
}
#delete: {
	del: {for c, _ in context.placements {(c): http.#Delete & {$params: url: "\(parameter.base)/things/was-\(c)"}}}
	errs: []
}
`}
	for _, typ := range []string{"telling", "thing"} {
		for _, p := range []Placement{east, west} {
			f.reconcile(t, "x", typ, props, p)
		}
	}
	f.api.take()
	require.Empty(t, f.pruneRetired(t).Held)
	calls := f.api.take()
	require.Equal(t, 1, count(calls, "DELETE was-east"), calls)
	require.Equal(t, 2, count(calls, "DELETE was-west"), calls)
}

func TestAPlanShowsWhatBecomesOfAHubOnlyPart(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		to     string
		keep   bool
		action string
	}{
		"deleted":         {to: "thing", action: ActionDelete},
		"kept":            {to: "thing", keep: true, action: ActionForget},
		"still asked for": {to: "rehubbed"},
	} {
		t.Run(name, func(t *testing.T) {
			f, props := hubChanged(t, "hubbed", east, west)
			f.e.Compiler = cuex.NewCompilerWithInternalPackages(compprovider.Package, guardedhttp.Package)
			var plans []*PlanResult
			for _, p := range []Placement{east, west} {
				plan, err := f.e.Plan(ctx, "x", tc.to, props, p)
				require.NoError(t, err)
				plans = append(plans, plan)
			}
			was, err := f.e.PlanRetired(ctx, "x", plans, func(v1beta1.CompositionEntry) bool { return tc.keep })
			require.NoError(t, err)
			require.Equal(t, tc.action, actionOf(was, "x/cat"))
			if tc.action == "" {
				return
			}
			// The whole component goes, as when it is of a plain type now.
			keep := func(v1beta1.CompositionEntry) bool { return tc.keep }
			gone, err := f.e.PlanPrune(ctx, nil, keep)
			require.NoError(t, err)
			require.Equal(t, tc.action, actionOf(gone, "x/cat"))
			for _, c := range append(was.Changes, gone.Changes...) {
				if c.Path == "x/cat" && !tc.keep {
					require.Len(t, c.Calls, 1)
				}
				if tc.keep {
					require.Equal(t, migrationKeeps, c.Reason, c.Path)
				}
			}
		})
	}
}

func actionOf(p *PlanResult, path string) string {
	for _, c := range p.Changes {
		if c.Path == path && c.Cluster == "local" {
			return c.Action
		}
	}
	return ""
}
