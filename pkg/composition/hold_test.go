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

func gets(calls []string) int {
	n := 0
	for _, c := range calls {
		if c == "GET x" {
			n++
		}
	}
	return n
}

// heldEast records x at local wanting size s, then has east want size m, so
// east is held. It returns east's first result.
func heldEast(t *testing.T, f *fixture) (Placement, *Result) {
	t.Helper()
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: res}
	require.True(t, f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, local).Settled)
	f.api.take()
	east := Placement{Cluster: "east", Namespace: "team-a"}
	r := f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "m"}, east)
	require.Len(t, r.Conflicts, 1)
	require.Equal(t, 1, gets(f.api.take()))
	return east, r
}

// A held placement does not look at the object on every reconcile: it waits
// out a back-off that doubles each time it still conflicts, from the recheck
// up to its read interval, and asks to run again when the back-off ends.
func TestAHeldPlacementBacksOff(t *testing.T) {
	f := newFixture(t, "", "")
	east, r := heldEast(t, f)
	props := map[string]any{"base": f.base, "size": "m"}
	require.Equal(t, DefaultRecheck, r.Next)

	// Within the back-off: nothing is called, and the conflict is still reported.
	f.now = f.now.Add(5 * time.Second)
	r = f.reconcile(t, "x", "res", props, east)
	require.Empty(t, f.api.take())
	require.Len(t, r.Conflicts, 1)
	require.False(t, r.Settled)
	require.Equal(t, DefaultRecheck-5*time.Second, r.Next)

	want := DefaultRecheck
	for want < DefaultReadInterval {
		f.now = f.now.Add(r.Next)
		r = f.reconcile(t, "x", "res", props, east)
		require.Equal(t, 1, gets(f.api.take()), "one look when the back-off ends")
		require.Len(t, r.Conflicts, 1)
		want = min(2*want, DefaultReadInterval)
		require.Equal(t, want, r.Next)
	}
	// It never backs off past the read interval.
	f.now = f.now.Add(r.Next)
	r = f.reconcile(t, "x", "res", props, east)
	require.Equal(t, DefaultReadInterval, r.Next)
}

// The back-off is capped by the read interval the controller is set to.
func TestAHeldPlacementsBackOffStopsAtItsReadInterval(t *testing.T) {
	f := newFixture(t, "", "")
	f.e.ReadInterval = 2 * time.Minute
	east, r := heldEast(t, f)
	props := map[string]any{"base": f.base, "size": "m"}
	for i := 0; i < 4; i++ {
		f.now = f.now.Add(r.Next)
		r = f.reconcile(t, "x", "res", props, east)
	}
	require.Equal(t, 2*time.Minute, r.Next)
}

// New inputs end the hold at once, and a later conflict backs off from the start.
func TestNewInputsEndAHold(t *testing.T) {
	f := newFixture(t, "", "")
	east, r := heldEast(t, f)
	f.now = f.now.Add(r.Next)
	r = f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "m"}, east)
	require.Equal(t, 2*DefaultRecheck, r.Next)

	f.now = f.now.Add(time.Second)
	r = f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, east)
	require.True(t, r.Settled, "agreeing inputs run straight away")
	require.Empty(t, r.Conflicts)
	require.Nil(t, f.store.Get("x", "east").Hold)

	f.now = f.now.Add(time.Second)
	r = f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "l"}, east)
	require.Len(t, r.Conflicts, 1)
	require.Equal(t, DefaultRecheck, r.Next, "a new hold starts from the recheck")
}

// A conflict the holder resolves ends the hold at the next look.
func TestAHoldEndsWhenTheHolderAgrees(t *testing.T) {
	f := newFixture(t, "", "")
	east, r := heldEast(t, f)
	require.True(t, f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "m"}, local).Settled)
	f.api.take()

	f.now = f.now.Add(r.Next)
	r = f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "m"}, east)
	require.True(t, r.Settled)
	require.Empty(t, r.Conflicts)
	require.Nil(t, f.store.Get("x", "east").Hold)
}
