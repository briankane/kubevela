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

package clusterrequires

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

func db(name, at string, change ...func(*v1beta1.SpokeCluster)) v1beta1.SpokeCluster {
	sc := v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{"region": "eu"}}}
	sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "db"}
	sc.Status.Connection = v1beta1.ConnectionStateConnected
	sc.Status.DispatchedRevision = at
	sc.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
	sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "pg", Outputs: map[string]string{"host": name + ".x"}}, {Name: "logs", Outputs: map[string]string{"url": "u"}}}
	for _, c := range change {
		c(&sc)
	}
	return sc
}

func fleet(all ...v1beta1.SpokeCluster) Fleet {
	return Fleet{Clusters: all, Rolling: func(sc *v1beta1.SpokeCluster) (string, error) {
		if in := sc.Status.Rollout; in != nil {
			return in.Name, nil
		}
		return "", nil
	}}
}

func labelled(region string) func(*v1beta1.SpokeCluster) {
	return func(sc *v1beta1.SpokeCluster) { sc.Labels["region"] = region }
}

func off(sc *v1beta1.SpokeCluster) { sc.Status.Connection = v1beta1.ConnectionStateDisconnected }

func ill(sc *v1beta1.SpokeCluster) {
	sc.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeDegraded, Message: "plane pg: no disk"}
}

func moving(sc *v1beta1.SpokeCluster) { sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "db-2"} }

func leaving(sc *v1beta1.SpokeCluster) {
	sc.Annotations = map[string]string{v1beta1.AnnotationPoolMemberLeaving: "true"}
}

func going(sc *v1beta1.SpokeCluster) { now := metav1.NewTime(time.Now()); sc.DeletionTimestamp = &now }

// shop is a consumer that runs on dispatched, with entries on record.
func shop(dispatched string, entries ...v1beta1.SpokeClusterRequirement) *v1beta1.SpokeCluster {
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Name: "shop", Labels: map[string]string{"region": "eu"}}}
	sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "app"}
	sc.Status.DispatchedRevision, sc.Status.Requirements = dispatched, entries
	return sc
}

func had(revision string, met bool, use v1beta1.ClusterRequirementUse, clusters ...string) v1beta1.SpokeClusterRequirement {
	e := v1beta1.SpokeClusterRequirement{Name: "db", Revision: revision, Blueprint: "db", Version: "^1.0", Use: use, Met: met}
	for _, c := range clusters {
		e.Clusters = append(e.Clusters, v1beta1.SpokeRequiredCluster{Name: c, Revision: "db-v1.0.0",
			Planes: []v1beta1.SpokeRequiredPlane{{Name: "pg", Outputs: map[string]string{"host": "old", "port": "5432"}}}})
	}
	return e
}

func TestResolve(t *testing.T) {
	const next = "app-v2.0.0"
	one, all := v1beta1.RequireOne, v1beta1.RequireAll
	cases := map[string]struct {
		use      v1beta1.ClusterRequirementUse
		consumer *v1beta1.SpokeCluster
		fleet    []v1beta1.SpokeCluster
		clusters []string
		message  string
	}{
		"the one that matches": {fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0"), db("b", "db-v1.2.0", labelled("us"))}, clusters: []string{"a"}},
		"none":                 {fleet: []v1beta1.SpokeCluster{db("b", "db-v1.2.0", labelled("us"))}, message: "nothing follows db with region=eu"},
		"several":              {fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0"), db("b", "db-v1.2.0")}, clusters: []string{"a", "b"}, message: "a, b all match, and it has to be one"},
		"a cluster without the label": {consumer: func() *v1beta1.SpokeCluster { sc := shop(""); sc.Labels = nil; return sc }(),
			fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0", func(sc *v1beta1.SpokeCluster) { sc.Labels = nil })}, message: "this cluster has no label region, which both have to share"},
		"out of range":        {fleet: []v1beta1.SpokeCluster{db("a", "db-v2.0.0")}, clusters: []string{"a"}, message: "a is on db-v2.0.0, which is not in ^1.0"},
		"on nothing yet":      {fleet: []v1beta1.SpokeCluster{db("a", "")}, clusters: []string{"a"}, message: "a is not on db yet"},
		"not connected":       {fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0", off)}, clusters: []string{"a"}, message: "a is not connected"},
		"not healthy":         {fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0", ill)}, clusters: []string{"a"}, message: "a is not healthy: plane pg: no disk"},
		"in a rollout":        {fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0", moving)}, clusters: []string{"a"}, message: "a is in rollout db-2"},
		"on its way out":      {fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0", leaving), db("b", "db-v1.2.0", going)}, message: "nothing follows db with region=eu"},
		"all":                 {use: all, fleet: []v1beta1.SpokeCluster{db("b", "db-v1.2.0"), db("a", "db-v1.3.0")}, clusters: []string{"a", "b"}},
		"all but one is ill":  {use: all, fleet: []v1beta1.SpokeCluster{db("b", "db-v1.2.0", ill), db("a", "db-v1.3.0")}, clusters: []string{"a", "b"}, message: "b is not healthy: plane pg: no disk"},
		"all of none":         {use: all, message: "nothing follows db with region=eu"},
		"the one it chose":    {consumer: shop("", had(next, true, one, "b")), fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0"), db("b", "db-v1.2.0")}, clusters: []string{"b"}},
		"the one it runs on":  {consumer: shop("app-v1.0.0", had("app-v1.0.0", false, one, "b")), fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0"), db("b", "db-v1.2.0")}, clusters: []string{"b"}},
		"one it did not meet": {consumer: shop("", had(next, false, one, "b")), fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0"), db("b", "db-v1.2.0")}, clusters: []string{"a", "b"}, message: "a, b all match, and it has to be one"},
		"running, and it is ill": {consumer: shop(next, had(next, true, one, "a")), fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0", ill)},
			clusters: []string{"a"}, message: "a is not healthy: plane pg: no disk"},
		"running, and it is gone": {consumer: shop(next, had(next, true, one, "a")), clusters: []string{"a"}, message: "nothing follows db with region=eu: what it gave stays"},
		"running, and another took its place": {consumer: shop(next, had(next, true, one, "a")), fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0", leaving), db("b", "db-v1.2.0")},
			clusters: []string{"b"}},
		"running, and the other is ill": {consumer: shop(next, had(next, true, one, "a")), fleet: []v1beta1.SpokeCluster{db("b", "db-v1.2.0", ill)},
			clusters: []string{"a"}, message: "none can take the place of a: what it gave stays"},
		"running on all, one more": {use: all, consumer: shop(next, had(next, true, all, "a")), fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0"), db("b", "db-v1.2.0"), db("c", "db-v1.2.0", ill)},
			clusters: []string{"a", "b"}},
		"running on all, one leaves": {use: all, consumer: shop(next, had(next, true, all, "a", "b")), fleet: []v1beta1.SpokeCluster{db("a", "db-v1.2.0", leaving), db("b", "db-v1.2.0")},
			clusters: []string{"b"}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			sc := tc.consumer
			if sc == nil {
				sc = shop("")
			}
			req := v1beta1.ClusterBlueprintRequirement{Name: "db", Blueprint: "db", Version: "^1.0", SameLabels: []string{"region"}, Use: tc.use}
			got, err := fleet(tc.fleet...).Resolve(sc, next, []v1beta1.ClusterBlueprintRequirement{req}, Reads{"db": {"pg": true}})
			require.NoError(t, err)
			require.Len(t, got, 1)
			var names []string
			for _, c := range got[0].Clusters {
				names = append(names, c.Name)
			}
			require.Equal(t, tc.clusters, names)
			require.Equal(t, tc.message, got[0].Message)
			require.Equal(t, tc.message == "", got[0].Met)
			require.Equal(t, next, got[0].Revision)
		})
	}
}

func TestOutputs(t *testing.T) {
	const at = "app-v1.0.0"
	req := []v1beta1.ClusterBlueprintRequirement{{Name: "db", Blueprint: "db", Version: "^1.0"}}
	a := db("a", "db-v1.2.0", ill)

	got, err := fleet(a).Resolve(shop(at, had(at, true, v1beta1.RequireOne, "a")), at, req, Reads{"db": {"pg": true}})
	require.NoError(t, err)
	require.Equal(t, []v1beta1.SpokeRequiredPlane{{Name: "pg", Outputs: map[string]string{"host": "a.x", "port": "5432"}}}, got[0].Clusters[0].Planes,
		"a changed output comes over, one that is gone stays, and a plane that nothing reads is not recorded")
	require.Equal(t, map[string]any{"db": map[string]any{"cluster": "a", "planes": map[string]any{"pg": map[string]any{"host": "a.x", "port": "5432"}}}}, Values(got))

	got, err = fleet(a).Resolve(shop("app-v0.9.0", had("app-v0.9.0", true, v1beta1.RequireOne, "a")), at, req, Reads{"db": {"pg": true}})
	require.NoError(t, err)
	require.Equal(t, map[string]string{"host": "a.x"}, got[0].Clusters[0].Planes[0].Outputs, "a cluster that is not on the revision starts from what there is")

	req[0].Use = v1beta1.RequireAll
	got, err = fleet(db("a", "db-v1.2.0"), db("b", "db-v1.2.0")).Resolve(shop(""), at, req, Reads{"db": {"": true}})
	require.NoError(t, err)
	require.Len(t, got[0].Clusters[0].Planes, 2)
	all, ok := Values(got)["db"].([]any)
	require.True(t, ok)
	require.Len(t, all, 2)
}

func TestBroken(t *testing.T) {
	const at = "app-v1.0.0"
	a := db("a", "db-v1.2.0")
	on := func(e v1beta1.SpokeClusterRequirement) v1beta1.SpokeCluster { return *shop(at, e) }
	cases := map[string]struct {
		consumer            v1beta1.SpokeCluster
		blueprint, revision string
		broken, needed      bool
	}{
		"in range":                   {consumer: on(had(at, true, "one", "a")), blueprint: "db", revision: "db-v1.9.0"},
		"out of range":               {consumer: on(had(at, true, "one", "a")), blueprint: "db", revision: "db-v2.0.0", broken: true},
		"another blueprint":          {consumer: on(had(at, true, "one", "a")), blueprint: "cache", revision: "cache-v1.2.0", broken: true},
		"another whose name is like": {consumer: on(had(at, true, "one", "a")), blueprint: "db-v1", revision: "db-v1-v1.2.0", broken: true},
		"detached":                   {consumer: on(had(at, true, "one", "a")), broken: true, needed: true},
		"one of all, detached":       {consumer: on(had(at, true, "all", "a", "b")), broken: true},
		"unmet, but it runs on it":   {consumer: on(had(at, false, "one", "a")), blueprint: "db", revision: "db-v2.0.0", broken: true},
		"about to be sent":           {consumer: on(had("app-v2.0.0", true, "one", "a")), blueprint: "db", revision: "db-v2.0.0", broken: true},
		"held":                       {consumer: on(had("app-v2.0.0", false, "one", "a")), blueprint: "db", revision: "db-v2.0.0"},
		"uses another":               {consumer: on(had(at, true, "one", "b"))},
		"going":                      {consumer: func() v1beta1.SpokeCluster { sc := on(had(at, true, "one", "a")); going(&sc); return sc }()},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := fleet(a, tc.consumer)
			got := f.Broken(&a, tc.blueprint, tc.revision)
			require.Equal(t, tc.broken, len(got) == 1)
			if tc.broken {
				require.Equal(t, "shop requires db ^1.0", Says(got))
			}
			if tc.blueprint == "" {
				require.Equal(t, tc.needed, len(f.Needed(&a)) == 1)
			}
		})
	}
	out := db("a", "db-v0.9.0")
	require.Empty(t, fleet(out, on(had(at, true, "one", "a"))).Broken(&out, "db", "db-v0.8.0"), "it is outside the range as it is")
}

func TestARolloutIsNotAnotherOfItsName(t *testing.T) {
	sc := &v1beta1.SpokeCluster{}
	ro := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Name: "db-2", UID: "second"}}
	require.Empty(t, RollingIn(sc, ro))
	sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "db-2", UID: "second"}
	require.Equal(t, "db-2", RollingIn(sc, ro))
	sc.Status.Rollout.UID = "first"
	require.Empty(t, RollingIn(sc, ro))
}
