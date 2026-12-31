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

package application

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	celengine "github.com/kubevela/pkg/cel"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/definition/propexpr"
	"github.com/oam-dev/kubevela/pkg/sources"
)

func placesRead(t *testing.T, scope map[string]interface{}) (clusters []string) {
	t.Helper()
	require.NotNil(t, scope)
	for _, p := range scope["db"].(map[string]interface{})[celengine.QualifiedKey].(map[string]interface{})[propexpr.PlaceAll].([]interface{}) {
		place := p.(map[string]interface{})
		require.Equal(t, "orders", place["namespace"])
		require.Equal(t, endpoint("db."+place["cluster"].(string)), place["output"])
		clusters = append(clusters, place["cluster"].(string))
	}
	return clusters
}

func TestDeliverEveryPlace(t *testing.T) {
	east, west := common.ComponentPlace{Cluster: "east", Namespace: "orders"}, common.ComponentPlace{Cluster: "west", Namespace: "orders"}
	for name, tc := range map[string]struct {
		unhealthy  []string
		was, going []common.ComponentPlace
		counted    []common.ComponentPlacement
		want       []string
		short      string
		waits      string
	}{
		"every place it is healthy in": {want: []string{"east", "west"}},
		"one it isn't up in yet is left out, and waited for": {unhealthy: []string{"west"}, want: []string{"east"},
			short: `waiting to read component "db" in west/orders too, once it is healthy there`},
		"one it has been up in stays": {unhealthy: []string{"west"}, was: []common.ComponentPlace{west}, want: []string{"east", "west"}},
		"one a deploy step has it go to is waited for": {going: []common.ComponentPlace{east, west, {Cluster: "north", Namespace: "orders"}},
			want: []string{"east", "west"}, short: "in north/orders too"},
		"nowhere yet": {unhealthy: []string{"east", "west"}, waits: "to be healthy in 1 cluster(s): it is in 0"},
		"fewer clusters than it needs": {unhealthy: []string{"west"}, counted: []common.ComponentPlacement{{Component: "db", MinClusters: 2, Clusters: []string{"east", "west"}}},
			waits: "to be healthy in 2 cluster(s): it is in 1"},
		"a cluster it is leaving is out": {counted: []common.ComponentPlacement{{Component: "db", Clusters: []string{"east"}, Leaving: []string{"west"}}},
			want: []string{"east"}},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeCluster{unhealthy: map[string]bool{}, workloads: map[string]map[string]interface{}{
				"db@west/orders": endpoint("db.west"), "db@east/orders": endpoint("db.east")}}
			for _, c := range tc.unhealthy {
				f.unhealthy["db@"+c+"/orders"] = true
			}
			d := deliveryFor(f)
			d.was = func(string) []common.ComponentPlace { return tc.was }
			d.going = func(string) []common.ComponentPlace { return tc.going }
			d.counted = func(string) []common.ComponentPlacement { return tc.counted }
			api := reader(`$(component.db.placements().map(p, p.cluster).join(","))`)

			got, err := d.deliver(context.Background(), api, []common.ApplicationComponent{db, api}, "hub", "web")
			if tc.waits != "" {
				require.True(t, sources.IsComponentReadNotReady(err), "%v", err)
				require.ErrorContains(t, err, tc.waits)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, placesRead(t, got))
			if tc.short == "" {
				require.Empty(t, d.shortOf(api, "hub", "web"))
			} else {
				require.Contains(t, d.shortOf(api, "hub", "web"), tc.short)
			}
		})
	}
}

func TestReadPlacesAreKeptUntilTheWorkflowIsOver(t *testing.T) {
	place := func(c string) common.ComponentPlace { return common.ComponentPlace{Cluster: c, Namespace: "orders"} }
	af := &appfile.Appfile{Dependencies: []common.ComponentDependency{
		{Component: "api", DependsOn: "db", EveryPlace: true}, {Component: "api", DependsOn: "cache"}}}
	h := &AppHandler{app: &v1beta1.Application{Status: common.AppStatus{
		ReadPlaces: []common.ComponentPlaces{{Component: "db", Places: []common.ComponentPlace{place("east"), place("west")}}},
	}}}
	h.app.Namespace = "orders"
	h.services = []common.ApplicationComponentStatus{{Name: "db", Cluster: "north", Namespace: "orders", Healthy: true}}

	h.reportReadPlaces(af, &h.app.Status, false)
	require.Equal(t, []common.ComponentPlaces{{Component: "db", Places: []common.ComponentPlace{place("north"), place("east"), place("west")}}},
		h.app.Status.ReadPlaces, "a restarted workflow has yet to come to east and west")

	h.reportReadPlaces(af, &h.app.Status, true)
	require.Equal(t, []common.ComponentPlaces{{Component: "db", Places: []common.ComponentPlace{place("north")}}}, h.app.Status.ReadPlaces)
}
