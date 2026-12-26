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

	compprovider "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/composition"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
)

// observing is res taking the drift policy's word, as generated
// definitions do.
var observing = strings.Replace(resRead, "#apply: composition.#Resource & {", "#apply: composition.#Resource & {\n\tchanges: !context.observeOnly", 1)

func observeFixture(t *testing.T, tmpl string) *fixture {
	f := newFixture(t, "", "")
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: tmpl,
		HealthPolicy: "isHealth: context.observed.exists"}
	f.e.Drift = DriftPolicy{Mode: DriftObserve}
	return f
}

// What is there is adopted as it is: recorded and read, its drift reported,
// nothing sent that would change it.
func TestObserveAdoptsWithoutChanging(t *testing.T) {
	f := observeFixture(t, observing)
	f.api.items["x"] = `{"size":"m"}`
	r := f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, local)
	require.Empty(t, r.Errs)
	require.True(t, r.Settled)
	require.True(t, r.Healthy)
	require.Equal(t, []string{"GET x", "GET x"}, f.api.take(), "#apply's look and the read, nothing else")
	e := f.store.Get("x", "local")
	require.Len(t, e.Records, 1, "adopted")
	require.Equal(t, []any{"size"}, mapOf(e.Observed)["drift"])
	require.True(t, e.Orphan, "observe never deletes")
	require.JSONEq(t, `{"size":"m"}`, f.api.items["x"])

	// The drift stays reported, never corrected.
	f.now = f.now.Add(DefaultReadInterval)
	f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, local)
	require.Equal(t, []string{"GET x"}, f.api.take())
}

func TestObserveCreatesNothing(t *testing.T) {
	f := observeFixture(t, observing)
	r := f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, local)
	require.Equal(t, []string{"res is not there, and the drift policy only observes: nothing is created"}, r.Errs)
	require.Equal(t, []string{"GET x"}, f.api.take())
}

// A template that ignores context.observeOnly still changes nothing: the
// guarded http provider, which the controller runs, refuses the call.
func TestObserveIsHeldAtTheTransport(t *testing.T) {
	f := observeFixture(t, resRead)
	f.e.Compiler = cuex.NewCompilerWithInternalPackages(compprovider.Package, guardedhttp.Package)
	r := f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, local)
	require.Contains(t, strings.Join(r.Errs, "; "), "PUT "+f.base+"/things/x was not sent: the drift policy only observes")
	require.Equal(t, []string{"GET x"}, f.api.take(), "the PUT never left")
}

// Under deletion: orphan the records are dropped and #delete never runs.
func TestOrphanLeavesWhatItMade(t *testing.T) {
	f := newFixture(t, "", "")
	f.e.Drift = DriftPolicy{Orphan: true}
	f.reconcile(t, "x", "thing", map[string]any{"base": f.base}, local)
	f.api.take()
	res, err := f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Len(t, res.Orphaned, 1)
	require.True(t, res.Orphaned[0].ByPolicy)
	require.Equal(t, `x left thing {"name":"x"}: the drift policy keeps what it made`, res.Orphaned[0].Message())
	require.Empty(t, f.api.take(), "no DELETE")
	require.Contains(t, f.api.items, "x")
	require.Nil(t, f.store.Get("x", "local"))
}

const diffs = `import "vela/composition"

parameter: {}
#apply: {
	d: composition.#Diff & {$params: {
		desired: {a: 1, labels: {team: "x"}, policy: "{\"b\": [1, 2]}", zones: ["a", "b"]}
		live: {a: 1.0, labels: {team: "y"}, policy: "{ \"b\":[1,2] }", zones: ["b", "a"]}
		sets: ["zones"]
	}}
	outputs: {fields: d.$returns.fields}
	errs: []
}
`

// Paths the drift policy ignores are never compared, wherever the template
// calls #Diff.
func TestDiffHonoursThePolicy(t *testing.T) {
	f := newFixture(t, "", "")
	f.defs["diffs"] = &Definition{Name: "diffs", Namespace: "vela-system", Revision: "1", Composition: true, Template: diffs}
	r := f.reconcile(t, "x", "diffs", nil, local)
	require.Equal(t, map[string]any{"fields": []any{"labels.team"}}, r.Outputs)

	f = newFixture(t, "", "")
	f.defs["diffs"] = &Definition{Name: "diffs", Namespace: "vela-system", Revision: "1", Composition: true, Template: diffs}
	f.e.Drift = DriftPolicy{Ignore: []string{"labels"}}
	r = f.reconcile(t, "x", "diffs", nil, local)
	require.Equal(t, map[string]any{"fields": []any{}}, r.Outputs)
}
