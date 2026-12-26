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
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// drifted makes x at local with size s, read once, and returns its inputs.
func drifted(t *testing.T, f *fixture) map[string]any {
	t.Helper()
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: resRead}
	props := map[string]any{"base": f.base, "size": "s"}
	require.True(t, f.reconcile(t, "x", "res", props, local).Settled)
	f.api.take()
	return props
}

// editByHand changes x behind the composition's back and lets its next read
// fall due.
func editByHand(f *fixture) {
	f.api.mu.Lock()
	f.api.items["x"] = `{"size":"m"}`
	f.api.mu.Unlock()
	f.now = f.now.Add(DefaultReadInterval)
}

// correct runs the reconcile that finds the drift and the one that corrects
// it, returning the calls the second made.
func correct(t *testing.T, f *fixture, props map[string]any) []string {
	t.Helper()
	r := f.reconcile(t, "x", "res", props, local)
	require.False(t, f.store.Get("x", "local").Settled, "found drift unsettles the part")
	require.Equal(t, DefaultRecheck, r.Next)
	require.Equal(t, 1, gets(f.api.take()), "the read alone")
	f.now = f.now.Add(r.Next)
	r = f.reconcile(t, "x", "res", props, local)
	require.True(t, r.Settled)
	require.Empty(t, r.DriftHolds)
	return f.api.take()
}

// Drift a read finds is corrected by #apply at the next reconcile, and read
// again straight after, so the drift it reported clears.
func TestDriftIsCorrectedByDefault(t *testing.T) {
	f := newFixture(t, "", "")
	props := drifted(t, f)
	editByHand(f)
	calls := correct(t, f, props)
	require.Equal(t, 1, puts(calls), "one update puts it back")
	require.Equal(t, 2, gets(calls), "#apply's look, then the read")
	require.JSONEq(t, `{"size":"s"}`, f.api.items["x"])
	e := f.store.Get("x", "local")
	require.Empty(t, mapOf(e.Observed)["drift"])
	require.Len(t, e.Corrections, 1)

	// Settled again: nothing more until the next read.
	f.now = f.now.Add(time.Second)
	f.reconcile(t, "x", "res", props, local)
	require.Empty(t, f.api.take())
}

// With mode report, drift is reported and never corrected.
func TestDriftInReportModeIsOnlyReported(t *testing.T) {
	f := newFixture(t, "", "")
	f.e.Drift = DriftPolicy{Mode: DriftReport}
	props := drifted(t, f)
	editByHand(f)
	r := f.reconcile(t, "x", "res", props, local)
	require.True(t, r.Settled)
	require.Equal(t, []any{"size"}, mapOf(f.store.Get("x", "local").Observed)["drift"])
	f.now = f.now.Add(DefaultRecheck)
	f.reconcile(t, "x", "res", props, local)
	require.Zero(t, puts(f.api.take()))
	require.Empty(t, f.store.Get("x", "local").Corrections)
}

// A writer that undoes every correction is fought maxCorrections times in
// the window, then held: drift is reported, nothing is changed, and the hold
// names the fields.
func TestAFightWithAnotherWriterIsHeld(t *testing.T) {
	f := newFixture(t, "", "")
	props := drifted(t, f)
	for i := 0; i < DefaultMaxCorrections; i++ {
		editByHand(f) // a read interval apart, so all within the hour
		require.Equal(t, 1, puts(correct(t, f, props)), "correction %d", i+1)
	}
	editByHand(f)
	r := f.reconcile(t, "x", "res", props, local)
	require.True(t, r.Settled, "held: left as it is")
	require.Equal(t, []DriftHold{{Path: "x", Cluster: "local", Fields: []string{"size"}}}, r.DriftHolds)
	f.now = f.now.Add(DefaultRecheck)
	r = f.reconcile(t, "x", "res", props, local)
	require.Zero(t, puts(f.api.take()), "nothing changed while held")
	require.Len(t, r.DriftHolds, 1, "still reported")
	require.JSONEq(t, `{"size":"m"}`, f.api.items["x"])
}

// New inputs end a fight's hold and clear its count.
func TestNewInputsEndADriftHold(t *testing.T) {
	f := newFixture(t, "", "")
	f.e.Drift = DriftPolicy{MaxCorrections: 1}
	props := drifted(t, f)
	editByHand(f)
	correct(t, f, props)
	editByHand(f)
	require.Len(t, f.reconcile(t, "x", "res", props, local).DriftHolds, 1)

	props = map[string]any{"base": f.base, "size": "l"}
	f.now = f.now.Add(time.Second)
	r := f.reconcile(t, "x", "res", props, local)
	require.True(t, r.Settled)
	require.Empty(t, r.DriftHolds)
	require.JSONEq(t, `{"size":"l"}`, f.api.items["x"])
	e := f.store.Get("x", "local")
	require.Nil(t, e.DriftHold)
	require.Empty(t, e.Corrections)
}

// A hold ends when a read finds the drift gone, whoever put it back.
func TestADriftHoldEndsWhenTheDriftDoes(t *testing.T) {
	f := newFixture(t, "", "")
	f.e.Drift = DriftPolicy{MaxCorrections: 1}
	props := drifted(t, f)
	editByHand(f)
	correct(t, f, props)
	editByHand(f)
	require.Len(t, f.reconcile(t, "x", "res", props, local).DriftHolds, 1)

	f.api.mu.Lock()
	f.api.items["x"] = `{"size":"s"}`
	f.api.mu.Unlock()
	f.now = f.now.Add(DefaultReadInterval)
	r := f.reconcile(t, "x", "res", props, local)
	require.Empty(t, r.DriftHolds)
	require.Nil(t, f.store.Get("x", "local").DriftHold)
}

// Corrections older than the window no longer count.
func TestCorrectionsOutsideTheWindowDoNotCount(t *testing.T) {
	f := newFixture(t, "", "")
	f.e.Drift = DriftPolicy{MaxCorrections: 1, Window: 30 * time.Minute}
	props := drifted(t, f)
	editByHand(f)
	correct(t, f, props)
	editByHand(f)
	f.now = f.now.Add(30 * time.Minute)
	require.Equal(t, 1, puts(correct(t, f, props)), "the first correction has left the window")
}

// A held inner part's drift reaches the composition's result.
func TestAnInnerPartsDriftHoldIsReported(t *testing.T) {
	f := newFixture(t, "", "")
	f.e.Drift = DriftPolicy{MaxCorrections: 1}
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: resRead}
	f.defs["outer"] = &Definition{Name: "outer", Namespace: "vela-system", Revision: "1", Composition: true, Template: `import "vela/composition"
parameter: {base: string}
#apply: {
	x: composition.#Component & {$params: {name: "x", type: "res", properties: {base: parameter.base, size: "s"}}}
	outputs: {}
	errs: []
}
`}
	props := map[string]any{"base": f.base}
	require.True(t, f.reconcile(t, "o", "outer", props, local).Settled)
	for i := 0; i < 3; i++ {
		f.api.mu.Lock()
		f.api.items["x"] = `{"size":"m"}`
		f.api.mu.Unlock()
		f.now = f.now.Add(DefaultReadInterval)
		for j := 0; j < 3; j++ {
			f.reconcile(t, "o", "outer", props, local)
			f.now = f.now.Add(DefaultRecheck)
		}
	}
	r := f.reconcile(t, "o", "outer", props, local)
	require.Equal(t, []DriftHold{{Path: "o/x", Cluster: "local", Fields: []string{"size"}}}, r.DriftHolds)
}
