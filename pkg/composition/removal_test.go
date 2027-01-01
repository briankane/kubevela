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

	"github.com/stretchr/testify/require"
)

// row makes shop of a thing for each of names, in their order.
func (f *fixture) row(names ...string) {
	rev := "1"
	if was := f.defs["shop"]; was != nil {
		rev = was.Revision + "1"
	}
	tmpl := "import \"vela/composition\"\n\nparameter: {base: string}\n#apply: {\n"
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
