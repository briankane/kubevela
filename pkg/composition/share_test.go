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
