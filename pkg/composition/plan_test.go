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
	"strings"
	"testing"
	"time"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/callmode"
	compprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
)

// planFixture runs res through the guarded vela/http, which is what honours
// a plan.
func planFixture(t *testing.T) (*fixture, map[string]any) {
	f := newFixture(t, "", "")
	f.e.Compiler = cuex.NewCompilerWithInternalPackages(compprovider.Package, guardedhttp.Package)
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: resRead,
		HealthPolicy: "isHealth: context.observed.exists"}
	return f, map[string]any{"base": f.base, "size": "s"}
}

func (f *fixture) plan(t *testing.T, props map[string]any) *PlanResult {
	t.Helper()
	p, err := f.e.Plan(context.Background(), "x", "res", props, local)
	require.NoError(t, err)
	return p
}

func TestAPlanChangesNothing(t *testing.T) {
	f, props := planFixture(t)
	p := f.plan(t, props)
	require.Equal(t, []Change{{Path: "x", Cluster: "local", Type: "res", Action: ActionCreate,
		Calls: []callmode.Call{{Part: "x@local", Method: "PUT", URL: f.base + "/things/x"}}}}, p.Changes)
	require.Equal(t, []string{"GET x", "GET x"}, f.api.take(), "reads only: #apply's look and the read")
	require.Empty(t, f.api.items)
	require.Nil(t, f.store.Get("x", "local"), "the engine's state is untouched")
	require.Equal(t, p.Changes, f.plan(t, props).Changes, "the same changes again")

	// Applied: nothing left to plan.
	require.True(t, f.reconcile(t, "x", "res", props, local).Settled)
	f.api.take()
	p = f.plan(t, props)
	require.Empty(t, p.Changes)
}

func TestAPlanShowsTheUpdateAndItsFields(t *testing.T) {
	f, props := planFixture(t)
	f.reconcile(t, "x", "res", props, local)
	f.api.take()
	props["size"] = "m"
	p := f.plan(t, props)
	require.Len(t, p.Changes, 1)
	require.Equal(t, ActionUpdate, p.Changes[0].Action)
	require.Equal(t, []string{"size"}, p.Changes[0].Fields)
	require.JSONEq(t, `{"size":"s"}`, f.api.items["x"], "not sent")
}

// Drift a read would find is planned as the correction the next reconcile
// would make.
func TestAPlanShowsADriftCorrection(t *testing.T) {
	f, props := planFixture(t)
	f.reconcile(t, "x", "res", props, local)
	f.api.mu.Lock()
	f.api.items["x"] = `{"size":"m"}`
	f.api.mu.Unlock()
	f.now = f.now.Add(DefaultReadInterval)
	p := f.plan(t, props)
	require.Len(t, p.Changes, 1)
	require.Equal(t, ActionUpdate, p.Changes[0].Action)
	require.Equal(t, []string{"size"}, p.Changes[0].Fields)
	require.JSONEq(t, `{"size":"m"}`, f.api.items["x"])
}

func TestAPlanOfARemovalDeletesOrForgets(t *testing.T) {
	f, props := planFixture(t)
	f.reconcile(t, "x", "res", props, local)
	gone := func(v1beta1.CompositionEntry) bool { return false }

	p, err := f.e.PlanPrune(context.Background(), gone, nil)
	require.NoError(t, err)
	require.Equal(t, ActionDelete, p.Changes[0].Action)
	require.NotNil(t, f.store.Get("x", "local"), "still there")

	e := f.store.Get("x", "local")
	e.Orphan = true
	require.NoError(t, f.store.Save(context.Background(), e))
	p, err = f.e.PlanPrune(context.Background(), gone, nil)
	require.NoError(t, err)
	require.Equal(t, ActionForget, p.Changes[0].Action)
	require.Empty(t, p.Changes[0].Calls)
}

func TestAPlanAsTerraformJSON(t *testing.T) {
	f, props := planFixture(t)
	b, err := TerraformJSON("shop", f.plan(t, props))
	require.NoError(t, err)
	require.Contains(t, string(b), `"complete": false`, "what follows the create is known after it")
	var got map[string]any
	require.NoError(t, json.Unmarshal(b, &got))
	rc := got["resource_changes"].([]any)[0].(map[string]any)
	require.Equal(t, "shop.x", rc["address"])
	require.Equal(t, "res", rc["type"])
	require.Equal(t, map[string]any{"actions": []any{"create"}}, rc["change"])

	f.reconcile(t, "x", "res", props, local)
	b, err = TerraformJSON("shop", f.plan(t, props))
	require.NoError(t, err)
	require.Contains(t, string(b), `"complete": true`)
}

// assigned is res with an identity only the API's answer holds.
var assigned = strings.Replace(resRead, "\tid: {name: context.name}", "\tid: {id: state.id}", 1)

// What a create returns is known only after the apply: the plan says so,
// rather than failing on the record it cannot make.
func TestAPlanStopsAtWhatTheCreateReturns(t *testing.T) {
	f, props := planFixture(t)
	f.defs["res"].Template = assigned
	p := f.plan(t, props)
	require.Len(t, p.Changes, 1)
	require.Equal(t, ActionCreate, p.Changes[0].Action)
	require.Equal(t, []string{"x: what follows needs the API's answer to the change, known after apply"}, p.Waiting)
	require.Empty(t, p.Unplanned())
	require.Empty(t, p.Errors)
}

// A part whose calls fail is named with why, rather than planned as though
// nothing would change.
func TestAPlanNamesWhatItCouldNotRun(t *testing.T) {
	f, props := planFixture(t)
	props["base"] = "nope://refused"
	p := f.plan(t, props)
	require.Empty(t, p.Changes)
	require.Len(t, p.Waiting, 1)
	require.Contains(t, p.Waiting[0], "nope://refused")
	require.Equal(t, p.Waiting, p.Unplanned())
	require.Equal(t, p.Waiting, p.Errors)

	b, err := TerraformJSON("shop", p)
	require.NoError(t, err)
	require.Contains(t, string(b), `"complete": false`, "a policy check is told it has not seen everything")
}

// A part waiting its turn is not a failure, and one that failed inside another is named where it is.
func TestAPlanTellsAFailureFromAWait(t *testing.T) {
	f, props := planFixture(t)
	outer := func(second string) *Definition {
		return &Definition{Name: "outer", Composition: true, Template: `
import "vela/composition"
parameter: {base: string, size: string}
#apply: {
	first: composition.#Component & {$params: {name: "first", type: "res", properties: parameter}}
	` + second + `
	errs: []
}`}
	}
	plan := func(second string) *PlanResult {
		f.defs["outer"] = outer(second)
		p, err := f.e.Plan(context.Background(), "x", "outer", props, local)
		require.NoError(t, err)
		require.Len(t, p.Changes, 1)
		return p
	}
	p := plan(`ready: composition.#Wait & {$params: {continue: first.healthy, message: "waiting for first"}}`)
	require.NotEmpty(t, p.Waiting)
	require.Empty(t, p.Errors)

	p = plan(`second: composition.#Component & {$params: {name: "second", type: "res", properties: {base: "nope://refused", size: parameter.size}}}`)
	require.Len(t, p.Errors, 1)
	require.Contains(t, p.Errors[0], "x/second: ")
	require.Contains(t, p.Errors[0], "nope://refused")
}

// An unchanged part whose read fails cannot be called unchanged.
func TestAPreviewOfAnUnchangedPartNamesAFailedRead(t *testing.T) {
	f, props := planFixture(t)
	f.reconcile(t, "x", "res", props, local)
	f.now = f.now.Add(time.Hour)
	require.Empty(t, f.plan(t, props).Waiting, "settled while its API answers")

	f.api.down = true
	p := f.plan(t, props)
	require.Empty(t, p.Changes)
	require.NotEmpty(t, p.Unplanned(), "a read that failed leaves the preview incomplete")
	require.NotEmpty(t, p.Errors)
	b, err := TerraformJSON("shop", p)
	require.NoError(t, err)
	require.Contains(t, string(b), `"complete": false`)
}

// A preview reads afresh, however recently the controller read.
func TestAPreviewReadsAfresh(t *testing.T) {
	f, props := planFixture(t)
	f.reconcile(t, "x", "res", props, local)
	f.api.take()

	require.Empty(t, f.plan(t, props).Waiting)
	require.Equal(t, []string{"GET x"}, f.api.take(), "read within the interval")

	f.api.down = true
	require.NotEmpty(t, f.plan(t, props).Unplanned(), "an API that stopped answering since the last read")
}
