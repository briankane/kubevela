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
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// byRecord is res found only through its record, as a type whose identity
// the server assigns is; with none it creates at its own name.
var byRecord = strings.NewReplacer(
	"_url: \"\\(parameter.base)/things/\\(context.name)\"",
	`_recorded: [for r in context.records if r.kind == "res" {r.id}]
_id: [for i in _recorded {i}, {name: context.name}][0]
_url: "\(parameter.base)/things/\(_id.name)"`,
	"known: true", "known: len(_recorded) > 0\n\tchanges: !context.observeOnly",
	"id: {name: context.name}", "id: {name: _id.name}",
).Replace(res)

func adoptFixture(t *testing.T) *fixture {
	f := newFixture(t, "", "")
	f.defs["res"] = &Definition{Name: "res", Namespace: "vela-system", Revision: "1", Composition: true, Template: byRecord}
	f.e.Drift = DriftPolicy{Adopt: []Adopt{{Path: "x", Kind: "res", ID: map[string]any{"name": "legacy"}}}}
	return f
}

// The object named is read and recorded, nothing sent that would change
// it; from then on it is the part's, under the policy's mode.
func TestAdoptRecordsWhatTheIDNames(t *testing.T) {
	f := adoptFixture(t)
	f.api.items["legacy"] = `{"size":"m"}`
	r := f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, local)
	require.Empty(t, r.Errs)
	require.True(t, r.Settled)
	require.Equal(t, []string{"GET legacy"}, f.api.take())
	e := f.store.Get("x", "local")
	require.Len(t, e.Records, 1)
	require.JSONEq(t, `{"name":"legacy"}`, string(e.Records[0].ID.Raw))
	require.False(t, e.Orphan, "adopted under correct, so deleted with the part")

	// Adopted, it is corrected like anything the part made.
	r = f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "l"}, local)
	require.Empty(t, r.Errs)
	require.Equal(t, []string{"GET legacy", "PUT legacy"}, f.api.take())
	require.JSONEq(t, `{"size":"l"}`, f.api.items["legacy"])
	require.NotContains(t, f.api.items, "x", "nothing made at the part's own name")
}

// An id naming nothing fails the part rather than creating one.
func TestAdoptCreatesNothingWhenTheIDNamesNothing(t *testing.T) {
	f := adoptFixture(t)
	r := f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, local)
	require.Equal(t, []string{`res {"name":"legacy"} is not there to adopt: nothing is created`}, r.Errs)
	require.False(t, r.Settled)
	require.Equal(t, []string{"GET legacy"}, f.api.take())
	require.Empty(t, f.store.Get("x", "local").Records)
}

// A part that already holds a record of the kind keeps it: the policy's id
// only ever seeds the first.
func TestAdoptLeavesARecordedPartAlone(t *testing.T) {
	f := adoptFixture(t)
	f.e.Drift = DriftPolicy{}
	f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "s"}, local)
	f.api.take()
	f.e.Drift = DriftPolicy{Adopt: []Adopt{{Path: "x", Kind: "res", ID: map[string]any{"name": "legacy"}}}}
	r := f.reconcile(t, "x", "res", map[string]any{"base": f.base, "size": "m"}, local)
	require.Empty(t, r.Errs)
	require.Equal(t, []string{"GET x", "PUT x"}, f.api.take())
}

func TestPolicyForReadsAdopt(t *testing.T) {
	app := func(props string) *v1beta1.Application {
		return &v1beta1.Application{Spec: v1beta1.ApplicationSpec{Policies: []v1beta1.AppPolicy{{
			Name: "p", Type: v1alpha1.DriftPolicyType, Properties: &runtime.RawExtension{Raw: []byte(props)},
		}}}}
	}
	got, err := PolicyFor(app(`{"components":["db"],"adopt":[{"kind":"res","id":{"name":"legacy"}},{"path":"db/user","kind":"u","id":{"n":1}},{"path":"other","kind":"u","id":{"n":2}}]}`), "db", DriftPolicy{})
	require.NoError(t, err)
	b, _ := json.Marshal(got.Adopt)
	require.JSONEq(t, `[{"Path":"db","Kind":"res","ID":{"name":"legacy"}},{"Path":"db/user","Kind":"u","ID":{"n":1}}]`, string(b))

	_, err = PolicyFor(app(`{"adopt":[{"kind":"res"}]}`), "db", DriftPolicy{})
	require.EqualError(t, err, "drift policy p: adopt needs a kind and an id")
	_, err = PolicyFor(app(`{"adopt":[{"kind":"res","id":{"a":1}}]}`), "db", DriftPolicy{})
	require.EqualError(t, err, "drift policy p: adopt needs a path unless the policy names one component")
}
