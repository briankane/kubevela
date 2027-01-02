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

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func TestPartsOf(t *testing.T) {
	require.Nil(t, PartsOf(nil))

	root := &v1beta1.ResourceTracker{Spec: v1beta1.ResourceTrackerSpec{Compositions: []v1beta1.CompositionEntry{
		{Path: "front", Type: "storefront", Settled: true, Healthy: true,
			Children: []v1beta1.CompositionChild{{Name: "web"}, {Name: "db"}}},
		{Path: "front/web", Type: "webservice", Settled: true, Healthy: true},
		{Path: "front/db", Type: "dbaas-database", Message: "creating",
			Records:  []v1beta1.CompositionRecord{{Kind: "database", ID: &runtime.RawExtension{Raw: []byte(`{"id":"db-1"}`)}}},
			Observed: &runtime.RawExtension{Raw: []byte(`{"observedAt":"2026-12-27T10:00:00Z","drift":["size"]}`)}},
		{Path: "front/dns", Type: "dns-record", Failed: true, Message: "403"},
		{Path: "front/cache", Type: "cache", Settled: true, DriftHold: &v1beta1.CompositionDriftHold{}, Orphan: true},
	}}}
	parts := PartsOf(root)
	require.Len(t, parts, 5)

	require.Equal(t, "front", parts[0].Component)
	require.Equal(t, []string{"web", "db"}, parts[0].Children)
	require.Equal(t, "front", parts[1].Component, "an inner part belongs to its composition's component")

	db := parts[2]
	require.Equal(t, "2026-12-27T10:00:00Z", db.ObservedAt)
	require.Equal(t, []string{"size"}, db.Drift)
	require.Len(t, db.Records, 1)
	require.True(t, parts[4].DriftHeld)
	require.True(t, parts[4].Orphan)

	var states []string
	for _, p := range parts {
		states = append(states, p.State())
	}
	require.Equal(t, []string{StateHealthy, StateHealthy, StateDrifted, StateFailed, StateUnhealthy}, states)
}

func TestPartState(t *testing.T) {
	require.Equal(t, StateProgressing, RecordedPart{}.State(), "an unsettled part is still being made")
	require.Equal(t, StateFailed, RecordedPart{Failed: true, Drift: []string{"x"}}.State(), "failed is final")
	require.Equal(t, StateDrifted, RecordedPart{Drift: []string{"x"}}.State(), "drift is named before health")
}

func TestComponentName(t *testing.T) {
	require.Equal(t, "front-web", ComponentName("front/web"))
	require.Equal(t, "front-web-cache", ComponentName("front/web/cache"))
	require.Equal(t, "front-web", ComponentName("front-web"))
	require.Equal(t, "front", ComponentName("front"))
}
