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
	"strings"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	compprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
)

var errTwo = errors.New("two templates")

// fakeMigrations has a way between the types in ways, and stands where stand
// says.
type fakeMigrations struct {
	ways    map[string]bool
	stand   Stand
	ending  string
	planErr error

	told  []string
	ended []string
	asked []string
}

func (m *fakeMigrations) Plan(_ context.Context, move *Move) (bool, error) {
	move.Operation = "op-" + move.Since.UTC().Format("150405")
	return m.ways[move.From+">"+move.To], m.planErr
}

func (m *fakeMigrations) Stand(_ context.Context, move Move) (*Stand, error) {
	m.asked = append(m.asked, move.Path+"@"+move.Cluster+" "+move.Operation)
	out := m.stand
	return &out, nil
}

func (m *fakeMigrations) Tell(_ context.Context, _ Move, healthy bool, message string) error {
	m.told = append(m.told, strings.TrimSpace(map[bool]string{true: "healthy ", false: "unhealthy "}[healthy]+message))
	return nil
}

func (m *fakeMigrations) End(_ context.Context, move Move) (string, error) {
	m.ended = append(m.ended, move.Path+" to "+move.To)
	return m.ending, nil
}

// storeAndAPI makes shop a composition of store, and of api, which reads
// store's size and is called api-<the type of store it reads>.
func (f *fixture) storeAndAPI(typ, more string) {
	rev := "1"
	if was := f.defs["shop"]; was != nil {
		rev = was.Revision + "1"
	}
	f.defs["shop"] = &Definition{Name: "shop", Namespace: "vela-system", Revision: rev, Composition: true, Template: `import "vela/composition"

parameter: {base: string, check: *true | bool}
#apply: {
	store: composition.#Component & {$params: {name: "store", type: "` + typ + `", properties: {base: parameter.base, size: "` + typ + `", check: parameter.check}}}
	api: {if store.$returns.settled {composition.#Component & {$params: {name: "api", type: "thing", properties: {base: parameter.base, size: store.outputs.size}}}}}
	` + more + `
	outputs: {if store.$returns.settled {size: store.outputs.size}}
	errs: []
}
`}
}

// migrating is a fixture whose store was made as thing and is a blob now.
func migrating(t *testing.T) (*fixture, *fakeMigrations, map[string]any) {
	f, props := retyped(t)
	// Each type has things of its own.
	f.defs["blob"].Template = strings.NewReplacer("/things/", "/things/blob-", `"thing"`, `"blob"`).Replace(f.defs["blob"].Template)
	m := &fakeMigrations{ways: map[string]bool{"thing>blob": true}, stand: Stand{Message: "waits for Operation op"}}
	f.e.Migrations = m
	f.storeAndAPI("thing", "")
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
	f.api.take()
	f.storeAndAPI("blob", "")
	return f, m, props
}

func (f *fixture) retiredAs(path, typ string) *v1beta1.CompositionEntry {
	for _, e := range f.store.Retired() {
		if e.Path == path && e.Retired == typ {
			return &e
		}
	}
	return nil
}

func TestAPartIsLeftAloneUntilItsMigrationAppliesIt(t *testing.T) {
	f, m, props := migrating(t)
	for range 2 {
		r := f.reconcile(t, "x", "shop", props, local)
		require.False(t, r.Healthy)
		require.False(t, r.Settled)
		require.Nil(t, r.Outputs)
		require.Empty(t, r.Errs)
		require.Positive(t, r.Next)
		require.Equal(t, "waits for Operation op", r.Parts[0].Message)
		require.Equal(t, "thing", r.Parts[0].Type)
		require.Equal(t, "blob", r.Parts[0].Migrating.To)
		require.True(t, r.Parts[1].Healthy, "api is as it was")
	}
	require.Empty(t, f.api.take(), "neither store nor what reads it is touched")
	require.Equal(t, []string{"x/store@local op-090000", "x/store@local op-090000"}, m.asked)
	require.Empty(t, m.told)
}

func TestAPartIsMadeBesideWhatItWasAndReadOnceItsMigrationIsOver(t *testing.T) {
	f, m, props := migrating(t)
	f.reconcile(t, "x", "shop", props, local)

	m.stand = Stand{Apply: true, Message: "is applied as blob, and waits for Operation op to finish"}
	r := f.reconcile(t, "x", "shop", props, local)
	require.False(t, r.Healthy)
	require.False(t, r.Settled)
	require.Equal(t, []string{"PUT blob-store", "GET blob-store"}, f.api.take())
	require.Equal(t, []string{"healthy"}, m.told)
	require.Equal(t, m.stand.Message, r.Parts[0].Message)
	require.Equal(t, "blob", f.store.Get("x/store", "local").Type)
	was := f.retiredAs("x/store", "thing")
	require.NotNil(t, was)
	require.True(t, was.Replaced)
	require.Len(t, was.Records, 1)
	require.Equal(t, map[string]any{"size": "thing"}, map[string]any{"size": mapOf(f.store.Get("x/api", "local").Properties)["size"]})

	// It is applied no more once its step has what it waited for, and what it was isn't deleted.
	m.stand = Stand{Message: "waits for Operation op to finish"}
	f.reconcile(t, "x", "shop", props, local)
	res, err := f.e.PruneRetired(context.Background(), func(v1beta1.CompositionEntry) bool { return false })
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Empty(t, f.api.take())

	m.stand = Stand{Done: true}
	r = f.reconcile(t, "x", "shop", props, local)
	require.True(t, r.Settled, r.Message)
	require.Equal(t, map[string]any{"size": "blob"}, r.Outputs)
	require.Nil(t, r.Parts[0].Migrating)
	require.Equal(t, "blob", mapOf(f.store.Get("x/api", "local").Properties)["size"], "what reads it has the new one now")
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
	f.api.take()

	_, err = f.e.PruneRetired(context.Background(), func(v1beta1.CompositionEntry) bool { return false })
	require.NoError(t, err)
	require.Equal(t, []string{"DELETE store"}, f.api.take())
	require.Empty(t, f.store.Retired())
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
}

func TestASkippedMigrationAppliesThePartAtOnce(t *testing.T) {
	f, m, props := migrating(t)
	m.stand = Stand{Done: true}
	r := f.reconcile(t, "x", "shop", props, local)
	require.True(t, r.Settled, r.Message)
	require.Equal(t, "blob", r.Parts[0].Type)
	require.NotNil(t, f.retiredAs("x/store", "thing"))
}

func TestAMigrationIsToldWhyItsPartIsNotHealthy(t *testing.T) {
	f, m, props := migrating(t)
	props["check"] = false
	m.stand = Stand{Apply: true}
	r := f.reconcile(t, "x", "shop", props, local)
	require.Equal(t, []string{"unhealthy the check failed"}, m.told)
	require.Equal(t, "is applied as blob, which is not healthy yet: the check failed", r.Parts[0].Message)
	require.Empty(t, r.Errs)
}

func TestAPartPutBackBeforeItIsAppliedIsAsItWas(t *testing.T) {
	f, m, props := migrating(t)
	f.reconcile(t, "x", "shop", props, local)
	f.storeAndAPI("thing", "")
	m.ending = "waits for Operation op to end"
	r := f.reconcile(t, "x", "shop", props, local)
	require.False(t, r.Healthy)
	require.Equal(t, m.ending, r.Parts[0].Message)
	m.ending = ""
	require.True(t, f.reconcile(t, "x", "shop", props, local).Healthy)
	require.Nil(t, f.store.Get("x/store", "local").Migrating)
	require.Empty(t, f.store.Retired())
	require.Zero(t, count(f.api.take(), "DELETE store"))
}

func TestAPartPutBackAfterItIsAppliedTakesUpWhatItWas(t *testing.T) {
	f, m, props := migrating(t)
	m.stand = Stand{Apply: true}
	f.reconcile(t, "x", "shop", props, local)
	f.storeAndAPI("thing", "")
	r := f.reconcile(t, "x", "shop", props, local)
	require.True(t, r.Settled, r.Message)
	is := f.store.Get("x/store", "local")
	require.Equal(t, "thing", is.Type)
	require.False(t, is.Replaced)
	require.Nil(t, is.Migrating)
	require.Len(t, is.Records, 1)
	require.NotNil(t, f.retiredAs("x/store", "blob"), "the new one is to go")
	require.Nil(t, f.retiredAs("x/store", "thing"))
	f.api.take()
	_, err := f.e.PruneRetired(context.Background(), func(v1beta1.CompositionEntry) bool { return false })
	require.NoError(t, err)
	require.Equal(t, []string{"DELETE blob-store"}, f.api.take())
	require.Equal(t, "thing", f.store.Get("x/store", "local").Type)
}

func TestAPartChangedAgainBeforeItIsAppliedStartsOver(t *testing.T) {
	f, m, props := migrating(t)
	m.ways["thing>file"] = true
	file := *f.defs["blob"]
	f.defs["file"] = &file
	f.reconcile(t, "x", "shop", props, local)
	f.storeAndAPI("file", "")
	f.reconcile(t, "x", "shop", props, local)
	require.Equal(t, []string{"x/store to blob"}, m.ended)
	require.Equal(t, "file", f.store.Get("x/store", "local").Migrating.To)
}

func TestAPartChangedToAThirdTypeHalfWayIsHeld(t *testing.T) {
	f, m, props := migrating(t)
	m.ways["thing>file"], m.ways["blob>file"] = true, true
	file := *f.defs["blob"]
	f.defs["file"] = &file
	m.stand = Stand{Apply: true}
	f.reconcile(t, "x", "shop", props, local)
	f.api.take()
	f.storeAndAPI("file", "")
	r := f.reconcile(t, "x", "shop", props, local)
	require.False(t, r.Healthy)
	require.Equal(t, "was half way from thing to blob when it was changed to file. Go back to either and let that finish first", r.Parts[0].Message)
	require.Empty(t, f.api.take())
	require.Equal(t, "blob", f.store.Get("x/store", "local").Type)
}

func TestAPartWithNoWayToItsNewTypeIsHeld(t *testing.T) {
	f, m, props := migrating(t)
	delete(m.ways, "thing>blob")
	r := f.reconcile(t, "x", "shop", props, local)
	require.Equal(t, strings.Replace(cantChange, ", or give the new part another name", ", give the new part another name, or have an OperationTemplate that migrates the one to the other", 1), r.Parts[0].Message)
	require.Nil(t, f.store.Get("x/store", "local").Migrating)

	// A template made since is found, and has the new type's properties.
	m.ways["thing>blob"], m.stand = true, Stand{Done: true}
	f.reconcile(t, "x", "shop", props, local)
	require.Equal(t, "blob", mapOf(f.store.Get("x/store", "local").Properties)["size"])
}

func TestAPartWithTwoWaysToItsNewTypeSaysSo(t *testing.T) {
	f, m, props := migrating(t)
	m.planErr = errTwo
	r := f.reconcile(t, "x", "shop", props, local)
	require.Equal(t, "can't change from thing to blob: two templates", r.Parts[0].Message)
	require.Empty(t, f.api.take())
}

func TestAPartTakenOutGoesOnceItsMigrationHasEnded(t *testing.T) {
	f, m, props := migrating(t)
	m.stand = Stand{Apply: true}
	f.reconcile(t, "x", "shop", props, local)
	f.api.take()
	f.shop("files", "thing", "")
	m.ending = "waits for Operation op to end"
	r := f.reconcile(t, "x", "shop", props, local)
	require.False(t, r.Settled)
	require.Contains(t, r.Message, "deleting x/store: waits for Operation op to end")
	require.NotNil(t, f.store.Get("x/store", "local"))
	m.ending = ""
	require.True(t, f.reconcile(t, "x", "shop", props, local).Settled)
	require.Nil(t, f.store.Get("x/store", "local"))
	_, err := f.e.PruneRetired(context.Background(), func(v1beta1.CompositionEntry) bool { return false })
	require.NoError(t, err)
	require.Empty(t, f.store.Retired(), "what it was goes too")
	calls := f.api.take()
	require.Contains(t, calls, "DELETE store")
	require.Contains(t, calls, "DELETE blob-store")
}

func TestAMigrationCutShortWhileItSwitchesGoesOn(t *testing.T) {
	for typ, want := range map[string]string{"blob": "blob", "thing": "thing"} {
		f, m, props := migrating(t)
		m.stand = Stand{Apply: true}
		f.reconcile(t, "x", "shop", props, local)
		// As it is where the entry of the new type was not kept.
		require.NoError(t, f.store.Remove(context.Background(), "x/store", "local"))
		f.storeAndAPI(typ, "")
		f.reconcile(t, "x", "shop", props, local)
		is := f.store.Get("x/store", "local")
		require.Equal(t, want, is.Type)
		require.Equal(t, typ == "blob", is.Migrating != nil)
		require.Equal(t, typ == "blob", f.retiredAs("x/store", "thing") != nil)
	}
}

func TestAPartOfAPartIsMigratedAsTheOutermostThatChanged(t *testing.T) {
	f, m, props := migrating(t)
	blob := *f.defs["pair"]
	f.defs["blob"] = &blob
	m.stand = Stand{Apply: true}
	f.defs["shop"].Template = strings.ReplaceAll(f.defs["shop"].Template, `{base: parameter.base, size: "blob", check: parameter.check}`, `{base: parameter.base}`)
	f.reconcile(t, "x", "shop", props, local)
	require.NotNil(t, f.store.Get("x/store/a", "local"))
	require.Equal(t, []string{"x/store@local op-090000"}, m.asked)

	// Back again, its parts are set aside with it.
	f.storeAndAPI("thing", "")
	f.reconcile(t, "x", "shop", props, local)
	require.Nil(t, f.store.Get("x/store/a", "local"))
	require.NotNil(t, f.retiredAs("x/store/a", "blob"))
	_, err := f.e.PruneRetired(context.Background(), func(v1beta1.CompositionEntry) bool { return false })
	require.NoError(t, err)
	require.Empty(t, f.store.Retired())
}

func TestAComponentChangesTypeOnceItsPartsMigrationsHaveEnded(t *testing.T) {
	f, m, props := migrating(t)
	f.e.Retires = func(context.Context, string, string) (bool, error) { return true, nil }
	f.reconcile(t, "x", "shop", props, local)
	m.ending = "waits for Operation op to end"
	r := f.reconcile(t, "x", "thing", props, local)
	require.Equal(t, "x/store "+m.ending, r.Message)
	require.Equal(t, "shop", f.store.Get("x", "local").Type)
	m.ending = ""
	f.reconcile(t, "x", "thing", props, local)
	require.Equal(t, "thing", f.store.Get("x", "local").Type)
}

// hubStore is a composition of store, at the hub, as typ.
func (f *fixture) hubStore(name, typ string) {
	f.defs[name] = &Definition{Name: name, Namespace: "vela-system", Revision: typ, Composition: true, Template: `import "vela/composition"

parameter: {base: string}
#apply: {
	store: composition.#Component & {$params: {name: "store", type: "` + typ + `", hubOnly: true, properties: {base: parameter.base, size: "` + typ + `"}}}
	outputs: {size: store.outputs.size}
	errs: []
}
`}
}

func TestAHubOnlyPartIsMigratedOnceEveryPlacementAsks(t *testing.T) {
	f, m, props := migrating(t)
	f.hubStore("shop", "thing")
	for _, p := range []Placement{east, west} {
		require.True(t, f.reconcile(t, "y", "shop", props, p).Healthy)
	}
	f.api.take()
	f.hubStore("shop", "blob")
	r := f.reconcile(t, "y", "shop", props, east)
	require.True(t, r.Settled, r.Message)
	require.Equal(t, map[string]any{"size": "thing"}, r.Outputs, "the old one still")
	require.Contains(t, r.Parts[0].Message, "waits for its placements to agree: east, west")
	require.Empty(t, m.asked)

	r = f.reconcile(t, "y", "shop", props, west)
	require.False(t, r.Healthy)
	require.Equal(t, []string{"y/store@local op-090000"}, m.asked)
	require.False(t, f.reconcile(t, "y", "shop", props, east).Healthy)

	m.stand = Stand{Apply: true}
	for _, p := range []Placement{west, east} {
		require.False(t, f.reconcile(t, "y", "shop", props, p).Settled)
	}
	require.Equal(t, 1, count(f.api.take(), "PUT blob-store"), "once for both")
	require.ElementsMatch(t, []string{"east", "west"}, askers(f.store.Get("y/store", "local")))

	m.stand = Stand{Done: true}
	for _, p := range []Placement{west, east} {
		r = f.reconcile(t, "y", "shop", props, p)
		require.True(t, r.Settled, r.Message)
		require.Equal(t, map[string]any{"size": "blob"}, r.Outputs)
	}
	f.api.take()
	_, err := f.e.PruneRetired(context.Background(), func(v1beta1.CompositionEntry) bool { return false })
	require.NoError(t, err)
	require.Equal(t, 1, count(f.api.take(), "DELETE store"))
	require.ElementsMatch(t, []string{"east", "west"}, askers(f.store.Get("y/store", "local")))

	// It goes with the last of them.
	for _, p := range []string{"east", "west"} {
		_, err := f.e.Delete(context.Background(), "y", p)
		require.NoError(t, err)
	}
	require.Nil(t, f.store.Get("y/store", "local"))
}

func TestAHubOnlyPartIsPutBackOnceEveryPlacementAsks(t *testing.T) {
	f, m, props := migrating(t)
	f.hubStore("shop", "thing")
	ps := []Placement{east, west}
	for _, p := range ps {
		f.reconcile(t, "y", "shop", props, p)
	}
	f.hubStore("shop", "blob")
	m.stand = Stand{Apply: true}
	for range 2 {
		for _, p := range ps {
			f.reconcile(t, "y", "shop", props, p)
		}
	}
	require.Equal(t, "blob", f.store.Get("y/store", "local").Type)

	f.hubStore("shop", "thing")
	r := f.reconcile(t, "y", "shop", props, east)
	require.Empty(t, m.ended)
	require.Equal(t, map[string]any{"size": "thing"}, r.Outputs)
	for range 2 {
		for _, p := range ps {
			r = f.reconcile(t, "y", "shop", props, p)
		}
	}
	require.True(t, r.Healthy, r.Message)
	require.NotEmpty(t, m.ended)
	require.Equal(t, "thing", f.store.Get("y/store", "local").Type)
	require.ElementsMatch(t, []string{"east", "west"}, askers(f.store.Get("y/store", "local")))
	_, err := f.e.PruneRetired(context.Background(), func(v1beta1.CompositionEntry) bool { return false })
	require.NoError(t, err)
	require.Empty(t, f.store.Retired())
	require.NotNil(t, f.store.Get("y/store", "local"))
}

func TestAPlanShowsAMigratedPartAsItWillBe(t *testing.T) {
	for _, tc := range []struct {
		keep   bool
		action string
		call   string
	}{{false, ActionDelete, "DELETE"}, {true, ActionForget, ""}} {
		f, m, props := migrating(t)
		m.stand = Stand{Done: true}
		f.e.Compiler = cuex.NewCompilerWithInternalPackages(compprovider.Package, guardedhttp.Package)
		plan, err := f.e.Plan(context.Background(), "x", "shop", props, local)
		require.NoError(t, err)
		made := map[string]string{}
		for _, c := range plan.Changes {
			made[c.Path+" "+c.Type] = c.Action
		}
		require.Equal(t, ActionCreate, made["x/store blob"], "%+v", plan)
		require.NotContains(t, made, "x/store thing")
		require.Empty(t, plan.Errors)
		was, err := f.e.PlanRetired(context.Background(), "x", []*PlanResult{plan}, func(e v1beta1.CompositionEntry) bool {
			require.Equal(t, "x/store", e.Path)
			require.Equal(t, "blob", e.Migrating.To)
			return tc.keep
		})
		require.NoError(t, err)
		require.Len(t, was.Changes, 1)
		require.Equal(t, "thing", was.Changes[0].Type)
		require.Equal(t, tc.action, was.Changes[0].Action)
		if tc.call == "" {
			require.Empty(t, was.Changes[0].Calls)
		} else {
			require.Equal(t, tc.call, was.Changes[0].Calls[len(was.Changes[0].Calls)-1].Method)
		}
		for _, call := range f.api.take() {
			require.True(t, strings.HasPrefix(call, "GET"), call)
		}
		require.Empty(t, f.store.Retired(), "a preview changes nothing")
		require.Equal(t, "thing", f.store.Get("x/store", "local").Type)
	}
}
