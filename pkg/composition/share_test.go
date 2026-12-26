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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// both makes a thing every placement shares (named after the component) and
// one of its own (named after the cluster too), recording both in one part.
const both = `import (
	"vela/composition"
	"vela/http"
)

parameter: {base: string}

_own: "\(context.name)-\(context.cluster)"

#apply: {
	shared: http.#Put & {$params: {url: "\(parameter.base)/things/\(context.name)", request: body: "s"}}
	own: http.#Put & {$params: {url: "\(parameter.base)/things/\(_own)", request: body: "s"}}
	recShared: composition.#Record & {$params: {kind: "shared", id: {name: context.name}, fields: {}}}
	recOwn: composition.#Record & {$params: {kind: "own", id: {name: _own}, fields: {}}}
	outputs: {}
	errs: []
}

#delete: {
	_shared: len([for r in context.records if r.kind == "shared" {r}]) > 0
	_mine: len([for r in context.records if r.kind == "own" {r}]) > 0
	delShared: {if _shared {http.#Delete & {$params: url: "\(parameter.base)/things/\(context.name)"}}}
	delOwn: {if _mine {http.#Delete & {$params: url: "\(parameter.base)/things/\(_own)"}}}
	errs: []
}
`

// A placement that shares some of what it recorded deletes only the rest:
// nothing it alone made is left behind, nothing another still holds is
// deleted.
func TestALeavingPlacementDeletesOnlyWhatItAloneRecorded(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["both"] = &Definition{Name: "both", Namespace: "vela-system", Revision: "1", Composition: true, Template: both}
	props := map[string]any{"base": f.base}
	east := Placement{Cluster: "east", Namespace: "team-a"}
	f.reconcile(t, "x", "both", props, local)
	f.reconcile(t, "x", "both", props, east)
	f.api.take()

	res, err := f.e.Prune(context.Background(), func(e v1beta1.CompositionEntry) bool { return e.Cluster == "local" })
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.Equal(t, []string{"DELETE x-east"}, f.api.take())
	require.Nil(t, f.store.Get("x", "east"))
	require.Contains(t, f.api.items, "x")

	res, err = f.e.Prune(context.Background(), nil)
	require.NoError(t, err)
	require.Empty(t, res.Held)
	require.ElementsMatch(t, []string{"DELETE x", "DELETE x-local"}, f.api.take())
}

// res is one thing behind #Resource: found by name, made with PUT when
// missing, put again where its size differs.
const res = `import (
	"encoding/json"
	"vela/composition"
	"vela/http"
)

parameter: {base: string, size: *"s" | string}

_url: "\(parameter.base)/things/\(context.name)"

#apply: composition.#Resource & {
	kind:  "res"
	known: true
	desired: {size: parameter.size}
	#get: {
		_r: http.#Get & {$params: url: _url}
		$params: {method: "GET", url: _url}
		status: _r.$returns.statusCode
		response: [if status == 200 {json.Unmarshal(_r.$returns.body)}, {}][0]
	}
	#create: {
		_r: http.#Put & {$params: {url: _url, request: body: json.Marshal(desired)}}
		$params: {method: "PUT", url: _url}
		status: _r.$returns.statusCode
		response: desired
		$returns: body: _r.$returns.body
	}
	#update: #create
	state: _
	id: {name: context.name}
	outputs: {}
}
`

func puts(calls []string) int {
	n := 0
	for _, c := range calls {
		if c == "PUT x" {
			n++
		}
	}
	return n
}

// Placements that record one object with different inputs do not take turns
// changing it: the placement that recorded it first keeps it, the other is
// held with a conflict and never changes it.
func TestPlacementsThatDisagreeOnAnObjectConflict(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: res}
	east := Placement{Cluster: "east", Namespace: "team-a"}

	r := f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, local)
	require.True(t, r.Settled)
	require.Empty(t, r.Conflicts)
	f.api.take()

	for i := 0; i < 3; i++ {
		r = f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "m"}, east)
		require.False(t, r.Settled)
		require.Len(t, r.Conflicts, 1)
		c := r.Conflicts[0]
		require.Equal(t, "x", c.Path)
		require.Equal(t, "east", c.Cluster)
		require.Equal(t, "local", c.Holder)
		require.Equal(t, "res", c.Kind)
		require.Zero(t, puts(f.api.take()), "east never changes what local recorded first")
	}
	require.JSONEq(t, `{"size":"s"}`, f.api.items["x"])
	require.Empty(t, f.store.Get("x", "east").Records)

	// local keeps converging what it recorded.
	r = f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "l"}, local)
	require.True(t, r.Settled)
	require.Equal(t, 1, puts(f.api.take()))
}

// Placements that want the same thing share it as before.
func TestPlacementsThatAgreeOnAnObjectShareIt(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: res}
	props := map[string]any{"base": f.base, "size": "s"}
	require.True(t, f.reconcile(t, "x", "res", props, local).Settled)
	r := f.reconcile(t, "x", "res", props, Placement{Cluster: "east", Namespace: "team-a"})
	require.True(t, r.Settled)
	require.Empty(t, r.Conflicts)
	require.Equal(t, 1, puts(f.api.take()))
	require.Len(t, f.store.Get("x", "east").Records, 1)
}

// A placement that recorded first and then changes its inputs still wins.
func TestThePlacementThatRecordedFirstMayChangeIt(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: res}
	props := map[string]any{"base": f.base, "size": "s"}
	east := Placement{Cluster: "east", Namespace: "team-a"}
	f.reconcile(t, "x", "res", props, local)
	f.now = f.now.Add(time.Second)
	f.reconcile(t, "x", "res", props, east)
	f.api.take()

	r := f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "m"}, local)
	require.True(t, r.Settled)
	require.Empty(t, r.Conflicts)
	require.Equal(t, 1, puts(f.api.take()))

	f.now = f.now.Add(time.Second)
	r = f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "l"}, east)
	require.False(t, r.Settled)
	require.Len(t, r.Conflicts, 1)
	require.Zero(t, puts(f.api.take()))
}

// wrap runs res as an inner part.
const wrap = `import "vela/composition"

parameter: {base: string, size: string}
#apply: {
	inner: composition.#Component & {$params: {name: "inner", type: "res", properties: {base: parameter.base, size: parameter.size}}}
	outputs: {}
	errs: []
}
`

// An inner part's conflict reaches the component that runs it.
func TestAnInnerPartsConflictReachesItsComponent(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: res}
	f.defs["wrap"] = &Definition{Name: "wrap", Namespace: "vela-system", Revision: "1", Composition: true, Template: wrap}
	east := Placement{Cluster: "east", Namespace: "team-a"}
	require.True(t, f.reconcile(t, "x", "wrap", map[string]any{"base": f.base, "size": "s"}, local).Settled)

	r := f.reconcile(t, "x", "wrap", map[string]any{"base": f.base, "size": "m"}, east)
	require.False(t, r.Settled)
	require.Len(t, r.Conflicts, 1)
	require.Equal(t, "x/inner", r.Conflicts[0].Path)
}

// resRead is res with a #read that reports the object's drift.
const resRead = res + `
#read: {
	get: http.#Get & {$params: url: _url}
	exists: get.$returns.statusCode == 200
	_live: [if exists {json.Unmarshal(get.$returns.body)}, {}][0]
	drift: [if exists if _live.size != parameter.size {"size"}]
	keep: {}
	outputs: {}
}
`

// The conflict is what a held placement reports, ahead of what its status
// rules say about the drift it leaves in place.
func TestAConflictIsTheHeldPlacementsMessage(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: resRead,
		CustomStatus: `message: "\(len(context.observed.drift)) fields drifted"`}
	east := Placement{Cluster: "east", Namespace: "team-a"}
	require.True(t, f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, local).Settled)

	r := f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "m"}, east)
	require.False(t, r.Settled)
	require.False(t, r.Healthy)
	require.Contains(t, r.Message, "local, which recorded it first")
}
