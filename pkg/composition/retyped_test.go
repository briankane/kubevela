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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"

	compprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
)

const cantChange = "can't change from thing to blob, as what it made would be left behind: put the type back in the composition, or give the new part another name"

// shop makes shop a composition of one part, as its author has it now.
func (f *fixture) shop(name, typ, more string) {
	rev := "1"
	if was := f.defs["shop"]; was != nil {
		rev = was.Revision + "1"
	}
	f.defs["shop"] = &Definition{Name: "shop", Namespace: "vela-system", Revision: rev, Composition: true, Template: `import "vela/composition"

parameter: {base: string}
#apply: {
	store: composition.#Component & {$params: {name: "` + name + `", type: "` + typ + `", properties: {base: parameter.base}` + more + `}}
	outputs: {size: store.$returns.outputs.size}
	errs: []
}
`}
}

func retyped(t *testing.T) (*fixture, map[string]any) {
	f := newFixture(t, "", "")
	blob := *f.defs["thing"]
	blob.Name = "blob"
	f.defs["blob"] = &blob
	f.defs["thing@v2"] = f.defs["thing"]
	return f, map[string]any{"base": f.base}
}

func TestAPartOfAnotherTypeIsHeldAsItIs(t *testing.T) {
	f, props := retyped(t)
	f.shop("store", "thing", "")
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
	f.api.take()

	f.shop("store", "blob", "")
	for range 2 {
		r := f.reconcile(t, "x", "shop", props, local)
		require.False(t, r.Healthy)
		require.Empty(t, r.Errs)
		require.Equal(t, "store: "+cantChange, r.Message)
		require.Equal(t, map[string]any{"size": "s"}, r.Outputs, "what reads it goes on reading it")
		require.False(t, r.Parts[0].Healthy)
		require.Equal(t, cantChange, r.Parts[0].Message)
		require.Equal(t, "thing", f.store.Get("x/store", "local").Type)
		require.Positive(t, r.Next)
	}
	require.Zero(t, count(f.api.take(), "PUT store"))

	// It is still managed: what goes missing is made again.
	delete(f.api.items, "store")
	f.reconcile(t, "x", "shop", props, local)
	f.reconcile(t, "x", "shop", props, local)
	require.Equal(t, 1, count(f.api.take(), "PUT store"))

	f.shop("store", "thing", "")
	r := f.reconcile(t, "x", "shop", props, local)
	require.True(t, r.Healthy, r.Message)
	require.True(t, r.Parts[0].Healthy)
	require.Empty(t, f.store.Get("x/store", "local").Message)
}

func TestAHeldPartGoesAsTheTypeItIs(t *testing.T) {
	f, props := retyped(t)
	f.shop("store", "thing", "")
	f.reconcile(t, "x", "shop", props, local)
	f.shop("store", "blob", "")
	f.reconcile(t, "x", "shop", props, local)
	f.api.take()

	f.shop("files", "blob", "")
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
	require.Equal(t, []string{"PUT files", "GET files", "DELETE store"}, f.api.take(), "the new one first")
	require.Nil(t, f.store.Get("x/store", "local"))
}

func TestAPartMayBeOfAnotherVersionOrHaveMadeNothing(t *testing.T) {
	f, props := retyped(t)
	f.shop("store", "thing", "")
	f.reconcile(t, "x", "shop", props, local)
	f.shop("store", "thing@v2", "")
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
	require.Equal(t, "thing@v2", f.store.Get("x/store", "local").Type)

	f.e.SameType = func(_ context.Context, was, typ string) (bool, error) { return was == "thing@v2" && typ == "blob", nil }
	f.shop("store", "blob", "")
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy, "it replaces it")

	f, props = retyped(t)
	f.api.drop(true)
	f.shop("store", "thing", "")
	require.False(t, f.reconcile(t, "x", "shop", props, local).Settled)
	f.api.drop(false)
	f.shop("store", "blob", "")
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
}

func TestAHeldPartWhoseDefinitionIsGoneSaysBoth(t *testing.T) {
	f, props := retyped(t)
	f.shop("store", "thing", "")
	f.reconcile(t, "x", "shop", props, local)
	f.shop("store", "blob", "")
	f.e.Definitions = goneDefinition{Definitions: f.e.Definitions, typ: "thing"}
	r := f.reconcile(t, "x", "shop", props, local)
	require.False(t, r.Healthy)
	require.Contains(t, r.Message, cantChange)
	require.Contains(t, r.Message, "not found")
	require.Equal(t, map[string]any{"size": "s"}, r.Outputs)
}

func TestAHubOnlyPartOfAnotherTypeIsHeldForEveryPlacement(t *testing.T) {
	f, props := retyped(t)
	f.shop("store", "thing", ", hubOnly: true")
	for _, p := range []Placement{east, west} {
		f.reconcile(t, "x", "shop", props, p)
	}
	f.shop("store", "blob", ", hubOnly: true")
	f.api.take()
	for range 2 {
		for _, p := range []Placement{east, west} {
			r := f.reconcile(t, "x", "shop", props, p)
			require.False(t, r.Healthy, p.Cluster)
			require.Equal(t, "store: "+cantChange, r.Message)
		}
	}
	require.Zero(t, count(f.api.take(), "PUT store"))
	require.Equal(t, "thing", f.store.Get("x/store", "local").Type)
	f.shop("store", "thing", ", hubOnly: true")
	for range 2 {
		for _, p := range []Placement{east, west} {
			f.reconcile(t, "x", "shop", props, p)
		}
	}
	require.True(t, f.reconcile(t, "x", "shop", props, east).Healthy)
}

func TestAPlanSaysThatAPartIsHeld(t *testing.T) {
	f, props := retyped(t)
	f.e.Compiler = cuex.NewCompilerWithInternalPackages(compprovider.Package, guardedhttp.Package)
	f.shop("store", "thing", "")
	f.reconcile(t, "x", "shop", props, local)
	f.shop("store", "blob", "")
	plan, err := f.e.Plan(context.Background(), "x", "shop", props, local)
	require.NoError(t, err)
	require.Empty(t, plan.Changes)
	require.Equal(t, []string{"x/store: " + cantChange}, plan.Errors)
}

// The component is migrated to another type, which has a part of another type at the hub under the same name. The one its
// placements had stays until the last of them has changed, and goes with what they were.
func TestAHubOnlyPartOfAnotherTypeIsReplacedWithTheComponents(t *testing.T) {
	ctx := context.Background()
	for _, keep := range []bool{false, true} {
		f, props := retyped(t)
		f.e.Retires = func(context.Context, string, string) (bool, error) { return true, nil }
		f.shop("store", "thing", ", hubOnly: true")
		f.defs["was"] = f.defs["shop"]
		f.defs["blob"].Template = `import "vela/composition"

parameter: {base: string}
#apply: {
	rec: composition.#Record & {$params: {kind: "blob", id: {name: context.name}, fields: {}}}
	outputs: {size: "blob"}
	errs: []
}
`
		f.defs["blob"].HealthPolicy = ""
		f.shop("store", "blob", ", hubOnly: true")
		for _, p := range []Placement{east, west} {
			f.reconcile(t, "x", "was", props, p)
		}
		f.api.take()

		r := f.reconcile(t, "x", "shop", props, east)
		require.True(t, r.Healthy, "the rollout goes on: %s", r.Message)
		require.Equal(t, "s", r.Outputs["size"])
		if !keep {
			// What is done at east goes before west changes.
			f.pruneRetired(t)
			require.Zero(t, count(f.api.take(), "DELETE store"))
		}
		r = f.reconcile(t, "x", "shop", props, west)
		require.True(t, r.Healthy, r.Message)
		require.Equal(t, "blob", r.Outputs["size"])
		require.Equal(t, "blob", f.reconcile(t, "x", "shop", props, east).Outputs["size"])
		require.Equal(t, []string{"east", "west"}, askers(f.store.Get("x/store", "local")))

		if keep {
			for _, c := range []string{"east", "west"} {
				require.NoError(t, f.e.OfRetired("was").LetGo(ctx, "x", c, releaseNothing))
			}
			require.Zero(t, count(f.api.take(), "DELETE store"))
		} else {
			f.pruneRetired(t)
			require.Equal(t, 1, count(f.api.take(), "DELETE store"))
		}
		require.Empty(t, f.store.Retired())
		require.Equal(t, "blob", f.store.Get("x/store", "local").Type)
	}
}

func TestAReplacedHubOnlyPartComesBackWithItsType(t *testing.T) {
	f, props := retyped(t)
	f.e.Retires = func(context.Context, string, string) (bool, error) { return true, nil }
	f.shop("store", "thing", ", hubOnly: true")
	f.defs["was"] = f.defs["shop"]
	f.shop("store", "blob", ", hubOnly: true")
	for _, typ := range []string{"was", "shop", "was"} {
		for _, p := range []Placement{local, east} {
			require.True(t, f.reconcile(t, "x", typ, props, p).Healthy, typ)
		}
	}
	require.Equal(t, "thing", f.store.Get("x/store", "local").Type)
	require.Len(t, f.store.List(), 3)
	require.Len(t, f.store.Retired(), 3, "what it was for a while")
	f.pruneRetired(t)
	require.Empty(t, f.store.Retired())
	require.Len(t, f.store.List(), 3)
}

func TestAPlanShowsThatAHubOnlyPartIsReplaced(t *testing.T) {
	ctx := context.Background()
	f, props := retyped(t)
	f.e.Compiler = cuex.NewCompilerWithInternalPackages(compprovider.Package, guardedhttp.Package)
	f.e.Retires = func(context.Context, string, string) (bool, error) { return true, nil }
	f.shop("store", "thing", ", hubOnly: true")
	f.defs["was"] = f.defs["shop"]
	f.shop("store", "blob", ", hubOnly: true")
	var plans []*PlanResult
	for _, p := range []Placement{east, west} {
		f.reconcile(t, "x", "was", props, p)
	}
	for _, p := range []Placement{east, west} {
		plan, err := f.e.Plan(ctx, "x", "shop", props, p)
		require.NoError(t, err)
		require.Empty(t, plan.Errors)
		plans = append(plans, plan)
	}
	was, err := f.e.PlanRetired(ctx, "x", plans, func(v1beta1.CompositionEntry) bool { return false })
	require.NoError(t, err)
	require.Equal(t, ActionDelete, actionOf(was, "x/store"))
}

// The last placement of the old type goes rather than changes.
func TestAHubOnlyPartIsReplacedOnceNobodyHasTheOldType(t *testing.T) {
	ctx := context.Background()
	for name, migrated := range map[string]bool{"after the others were migrated": true, "before": false} {
		t.Run(name, func(t *testing.T) {
			f, props := retyped(t)
			f.e.Retires = func(context.Context, string, string) (bool, error) { return true, nil }
			f.shop("store", "thing", ", hubOnly: true")
			f.defs["was"] = f.defs["shop"]
			f.shop("store", "blob", ", hubOnly: true")
			for _, p := range []Placement{east, west} {
				f.reconcile(t, "x", "was", props, p)
			}
			f.reconcile(t, "x", "shop", props, east)
			if migrated {
				f.pruneRetired(t)
			}
			f.api.take()
			res, err := f.e.Delete(ctx, "x", "west")
			require.NoError(t, err)
			require.Empty(t, res.Held)
			if migrated {
				require.Equal(t, 1, count(f.api.take(), "DELETE store"))
			} else {
				require.Zero(t, count(f.api.take(), "DELETE store"), "its migration says what becomes of it")
			}
			require.True(t, f.reconcile(t, "x", "shop", props, east).Healthy)
			require.Equal(t, "blob", f.store.Get("x/store", "local").Type)
			f.pruneRetired(t)
			require.Equal(t, []string{"east"}, askers(f.store.Get("x/store", "local")))
			require.Empty(t, f.store.Retired())
		})
	}
}

// A placement that goes while the part is held leaves it to the others.
func TestAHeldHubOnlyPartIsNotDeletedWithAPlacement(t *testing.T) {
	f, props := retyped(t)
	f.shop("store", "thing", ", hubOnly: true")
	for _, p := range []Placement{east, west} {
		f.reconcile(t, "x", "shop", props, p)
	}
	f.shop("store", "blob", ", hubOnly: true")
	f.reconcile(t, "x", "shop", props, east)
	f.api.take()
	_, err := f.e.Delete(context.Background(), "x", "west")
	require.NoError(t, err)
	require.Zero(t, count(f.api.take(), "DELETE store"))
	require.Equal(t, "store: "+cantChange, f.reconcile(t, "x", "shop", props, east).Message)
}

func TestAHeldPartRunsTheDefinitionItWasMadeWith(t *testing.T) {
	f, props := retyped(t)
	f.e.Definitions = keptDefs{defs: f.defs, kept: map[string]*Definition{}}
	f.shop("store", "thing", "")
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
	f.api.take()
	republished := *f.defs["thing"]
	republished.Revision, republished.Template = "2", strings.ReplaceAll(republished.Template, "/things/", "/elsewhere/")
	f.defs["thing"] = &republished
	f.shop("store", "blob", "")
	f.reconcile(t, "x", "shop", props, local)
	require.Zero(t, count(f.api.take(), "PUT /elsewhere/store"))
	require.Equal(t, "1", f.store.Get("x/store", "local").DefinitionRevision)
}
