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

package policy

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestPlaceComponents(t *testing.T) {
	multicluster.ClusterGatewaySecretNamespace = types.DefaultKubeVelaNS
	cluster := func(name string, labels ...string) *corev1.Secret {
		s := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: types.DefaultKubeVelaNS,
			Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate"}},
			Data: map[string][]byte{"endpoint": []byte("https://" + name)}}
		for _, l := range labels {
			s.Labels[l] = "yes"
		}
		return s
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		cluster("a", "prod"), cluster("b", "prod", "disk"), cluster("c", "prod", "disk", "fast"), cluster("d", "dev", "disk"),
		&v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "c"}, Status: v1beta1.SpokeClusterStatus{
			Planes: []v1beta1.SpokeClusterPlane{{Name: "persistence", Phase: v1beta1.SpokePlaneHealthy}}}}).Build()

	const prod = `"clusterLabelSelector":{"prod":"yes"}`
	storage := map[string][]planeneeds.Need{"db": {{Definition: "postgres", Plane: "persistence"}}}
	reads := func(who, what string) apicommon.ComponentDependency {
		return apicommon.ComponentDependency{Component: who, DependsOn: what, Source: apicommon.DependencySourceExpression}
	}
	type at = map[string][]string
	for name, tc := range map[string]struct {
		topologies []string
		needs      map[string][]planeneeds.Need
		reads      []apicommon.ComponentDependency
		dependsOn  string // what web depends on
		want       at
		recorded   at
		err        string
	}{
		"nothing said":  {topologies: []string{`{` + prod + `}`}, want: at{"web": {"a", "b", "c"}, "db": {"a", "b", "c"}, "cache": {"a", "b", "c"}}, recorded: at{}},
		"no topology":   {want: at{"web": {"local"}, "db": {"local"}, "cache": {"local"}}, recorded: at{}},
		"its own label": {topologies: []string{`{` + prod + `,"components":[{"name":"db","clusterLabelSelector":{"disk":"yes"}}]}`}, want: at{"web": {"a", "b", "c"}, "db": {"b", "c"}, "cache": {"a", "b", "c"}}, recorded: at{"db": {"b", "c"}}},
		"its own label never widens": {topologies: []string{`{` + prod + `,"components":[{"name":"db","clusterLabelSelector":{"dev":"yes"}}]}`},
			err: "component db: no cluster of topology t0 has the labels dev=yes"},
		"none has its label, which is fine": {topologies: []string{`{` + prod + `,"allowEmpty":true,"components":[{"name":"db","clusterLabelSelector":{"dev":"yes"}}]}`},
			want: at{"web": {"a", "b", "c"}, "db": nil, "cache": {"a", "b", "c"}}, recorded: at{"db": nil}},
		"in one topology only": {topologies: []string{`{` + prod + `,"components":[{"name":"db","clusterLabelSelector":{"fast":"yes"}}]}`, `{"clusterLabelSelector":{"dev":"yes"}}`},
			want: at{"web": {"a", "b", "c", "d"}, "db": {"c", "d"}, "cache": {"a", "b", "c", "d"}}, recorded: at{"db": {"c"}}},
		"a plane keeps only its own component away": {topologies: []string{`{` + prod + `}`}, needs: storage, want: at{"web": {"a", "b", "c"}, "db": {"c"}, "cache": {"a", "b", "c"}}, recorded: at{"db": {"c"}}},
		"a plane, and a label no cluster has with it": {topologies: []string{`{"clusterLabelSelector":{"disk":"yes"},"components":[{"name":"db","clusterLabelSelector":{"dev":"yes"}}]}`}, needs: storage,
			err: "postgres needs the plane persistence, which no cluster the topology picks for component db has"},
		"with":                          {topologies: []string{`{` + prod + `,"components":[{"name":"cache","with":"db"},{"name":"db","clusterLabelSelector":{"disk":"yes"}}]}`}, want: at{"web": {"a", "b", "c"}, "db": {"b", "c"}, "cache": {"b", "c"}}, recorded: at{"db": {"b", "c"}, "cache": {"b", "c"}}},
		"with, what the follower needs": {topologies: []string{`{` + prod + `,"components":[{"name":"db","with":"cache"}]}`}, needs: storage, want: at{"web": {"a", "b", "c"}, "db": {"c"}, "cache": {"c"}}, recorded: at{"db": {"c"}, "cache": {"c"}}},
		"a reader goes where what it reads is": {topologies: []string{`{` + prod + `,"components":[{"name":"db","clusterLabelSelector":{"disk":"yes"}}]}`}, reads: []apicommon.ComponentDependency{reads("web", "db"), reads("cache", "web")},
			want: at{"web": {"b", "c"}, "db": {"b", "c"}, "cache": {"b", "c"}}, recorded: at{"web": {"b", "c"}, "db": {"b", "c"}, "cache": {"b", "c"}}},
		"dependsOn too": {topologies: []string{`{` + prod + `}`}, needs: storage, dependsOn: "db", want: at{"web": {"c"}, "db": {"c"}, "cache": {"a", "b", "c"}}, recorded: at{"web": {"c"}, "db": {"c"}}},
		"reading a named cluster holds nobody": {topologies: []string{`{` + prod + `}`}, needs: storage,
			reads: []apicommon.ComponentDependency{{Component: "web", DependsOn: "db", Cluster: "c", Source: apicommon.DependencySourceExpression}},
			want:  at{"web": {"a", "b", "c"}, "db": {"c"}, "cache": {"a", "b", "c"}}, recorded: at{"db": {"c"}}},
		"what it reads is in another step": {topologies: []string{`{` + prod + `}`}, dependsOn: "elsewhere", want: at{"web": {"a", "b", "c"}, "db": {"a", "b", "c"}, "cache": {"a", "b", "c"}}, recorded: at{}},
		"a reader whose own label keeps it elsewhere": {topologies: []string{`{"clusterLabelSelector":{"disk":"yes"},"components":[{"name":"web","clusterLabelSelector":{"dev":"yes"}}]}`}, needs: storage, dependsOn: "db",
			err: "component web goes only where db is, and none of those clusters suits it"},
		"a circle through with": {topologies: []string{`{` + prod + `,"components":[{"name":"cache","with":"web"}]}`}, reads: []apicommon.ComponentDependency{reads("web", "db"), reads("db", "cache")},
			err: "component web goes only where it goes itself"},
		"counted": {topologies: []string{`{` + prod + `,"minClusters":4,"components":[{"name":"db","minClusters":0}]}`}, want: at{"web": {"a", "b", "c"}, "db": {"a", "b", "c"}, "cache": {"a", "b", "c"}}, recorded: at{"web": {"a", "b", "c"}, "cache": {"a", "b", "c"}}},
	} {
		t.Run(name, func(t *testing.T) {
			var policies []v1beta1.AppPolicy
			for i, p := range tc.topologies {
				policies = append(policies, v1beta1.AppPolicy{Name: "t" + string(rune('0'+i)), Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(p)}})
			}
			components := []apicommon.ApplicationComponent{{Name: "web"}, {Name: "db"}, {Name: "cache"}}
			if tc.dependsOn != "" {
				components[0].DependsOn = []string{tc.dependsOn}
			}
			got, err := PlaceComponents(context.Background(), cli, "shop", true, Step{Policies: policies, Components: components, Dependencies: tc.reads, Needs: tc.needs})
			if tc.err != "" {
				require.ErrorContains(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			have := at{}
			for _, c := range components {
				have[c.Name] = clustersOf(got.At[c.Name])
			}
			require.Equal(t, tc.want, have)
			recorded := at{}
			for _, r := range got.Recorded {
				require.Equal(t, "t0", r.Topology)
				recorded[r.Component] = r.Clusters
			}
			require.Equal(t, tc.recorded, recorded)
			require.Len(t, got.Topologies, len(tc.topologies))
		})
	}
}

type before struct {
	was   []apicommon.ComponentPlacement
	runs  map[string][]string
	leave string
}

func (b *before) Was() []apicommon.ComponentPlacement     { return b.was }
func (b *before) Runs(component string) []string          { return b.runs[component] }
func (b *before) MayLeave(component, cluster string) bool { return b.leave == component+"/"+cluster }

func TestChosenClusters(t *testing.T) {
	multicluster.ClusterGatewaySecretNamespace = types.DefaultKubeVelaNS
	ctx := context.Background()
	const max1 = `{"clusterLabelSelector":{"env":"prod"},"components":[{"name":"db","maxClusters":1,"clusterLabelSelector":{"disk":"yes"}},{"name":"web","maxClusters":2}]}`
	type world struct {
		cli     client.Client
		before  *before
		topo    string
		off     []MoveOff
		follows bool
		reads   []apicommon.ComponentDependency
		cluster func(name string, change func(*corev1.Secret))
	}
	setUp := func(t *testing.T, objects ...client.Object) *world {
		w := &world{before: &before{}, topo: max1}
		for _, name := range []string{"a", "b", "c", "d"} {
			objects = append(objects, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: types.DefaultKubeVelaNS,
				Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate", "env": "prod", "disk": "yes"}},
				Data: map[string][]byte{"endpoint": []byte("https://" + name)}})
		}
		w.cli = fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objects...).Build()
		w.cluster = func(name string, change func(*corev1.Secret)) {
			s := &corev1.Secret{}
			require.NoError(t, w.cli.Get(ctx, client.ObjectKey{Namespace: types.DefaultKubeVelaNS, Name: name}, s))
			change(s)
			require.NoError(t, w.cli.Update(ctx, s))
		}
		return w
	}
	placed := func(w *world) (*Placed, error) {
		return PlaceComponents(ctx, w.cli, "shop", true, Step{App: "bookshop", Before: w.before, MoveOff: w.off, Dependencies: w.reads, Follows: w.follows,
			Policies:   []v1beta1.AppPolicy{{Name: "prod", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(w.topo)}}},
			Components: []apicommon.ApplicationComponent{{Name: "db"}, {Name: "web"}, {Name: "all"}}})
	}
	place := func(w *world) (map[string][]string, error) {
		got, err := placed(w)
		if err != nil {
			return nil, err
		}
		w.before.was = got.Recorded
		at := map[string][]string{}
		for name, d := range got.At {
			at[name] = clustersOf(d)
		}
		return at, nil
	}
	must := func(t *testing.T, w *world) map[string][]string {
		at, err := place(w)
		require.NoError(t, err)
		return at
	}
	claim := func(ns string) *corev1.PersistentVolumeClaim {
		return &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "pg-1"}, Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}
	}
	unlabel := func(label string) func(*corev1.Secret) {
		return func(s *corev1.Secret) { delete(s.Labels, label) }
	}

	t.Run("the emptiest first, then by name, and kept to", func(t *testing.T) {
		busy := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "other", Name: "busy"}, Status: apicommon.AppStatus{
			Services: []apicommon.ApplicationComponentStatus{{Name: "x", Cluster: "a"}, {Name: "y", Cluster: "a"}, {Name: "x", Cluster: "b"}}}}
		w := setUp(t, busy)
		require.Equal(t, map[string][]string{"db": {"c"}, "web": {"b", "d"}, "all": {"a", "b", "c", "d"}}, must(t, w))
		require.Equal(t, []string{"a", "b", "c", "d"}, w.before.was[0].Suitable)
		busy.Status.Services = append(busy.Status.Services, apicommon.ApplicationComponentStatus{Name: "z", Cluster: "c"}, apicommon.ApplicationComponentStatus{Name: "w", Cluster: "c"})
		require.NoError(t, w.cli.Update(ctx, busy))
		require.Equal(t, []string{"c"}, must(t, w)["db"], "a fuller cluster is no reason to move")
	})
	t.Run("moved off in a step", func(t *testing.T) {
		off := func(component, cluster string, withData bool) []MoveOff {
			return []MoveOff{{component, cluster, withData}}
		}
		onA := func(t *testing.T, objects ...client.Object) *world {
			w := setUp(t, objects...)
			w.before.was = []apicommon.ComponentPlacement{{Topology: "prod", Component: "db", Clusters: []string{"a"}}}
			return w
		}
		w := onA(t)
		w.off = off("db", "a", false)
		require.Equal(t, []string{"b"}, must(t, w)["db"])
		require.Equal(t, []string{"b"}, must(t, w)["db"], "the step looks again")
		w.off = nil
		require.Equal(t, []string{"b"}, must(t, w)["db"], "it keeps to where it went")

		w = onA(t, claim("shop"))
		w.off = off("db", "a", false)
		_, err := place(w)
		require.ErrorContains(t, err, "moving component db off cluster a could lose data: shop/pg-1. Set withData")
		w.off = off("db", "b", false)
		require.Equal(t, []string{"a"}, must(t, w)["db"], "it isn't on b, so nothing of it is lost there")
		w.off = off("db", "a", true)
		require.Equal(t, []string{"d"}, must(t, w)["db"], "the emptiest of the others, as web is on b and c")
		w = onA(t, claim("other"))
		w.off = off("db", "a", false)
		require.Equal(t, []string{"b"}, must(t, w)["db"])

		// One on every cluster that nothing was recorded of, which is back at the next deploy.
		w = setUp(t, claim("shop"))
		w.before.runs = map[string][]string{"all": {"a", "b", "c", "d"}}
		w.off = off("all", "c", false)
		_, err = place(w)
		require.ErrorContains(t, err, "moving component all off cluster c could lose data")
		w.off = off("all", "c", true)
		require.Equal(t, []string{"a", "b", "d"}, must(t, w)["all"])
		i := slices.IndexFunc(w.before.was, func(p apicommon.ComponentPlacement) bool { return p.Component == "all" })
		require.Equal(t, []string{"c"}, w.before.was[i].Leaving, "so that it is removed there")
		w.off = nil
		require.Equal(t, []string{"a", "b", "c", "d"}, must(t, w)["all"])

		// Those that share its clusters go with it, whichever is named.
		w = onA(t)
		w.topo = `{"clusterLabelSelector":{"env":"prod"},"components":[{"name":"db","maxClusters":1},{"name":"web","with":"db"}]}`
		w.off = off("web", "a", false)
		at := must(t, w)
		require.Equal(t, []string{"b"}, at["db"])
		require.Equal(t, []string{"b"}, at["web"])

		// One it would only stay on for having lost its label.
		w = onA(t, claim("shop"))
		w.topo = max1
		must(t, w)
		w.cluster("a", unlabel("disk"))
		require.Equal(t, []string{"a"}, must(t, w)["db"])
		w.off = off("db", "a", false)
		_, err = place(w)
		require.ErrorContains(t, err, "could lose data")
		w.off = off("db", "a", true)
		require.Equal(t, []string{"d"}, must(t, w)["db"])

		w = onA(t)
		w.off = off("cache", "a", false)
		_, err = place(w)
		require.EqualError(t, err, "moveOff: there is no component cache in this step")
		w.off = off("db", "", false)
		_, err = place(w)
		require.EqualError(t, err, "moveOff: component db has to say which cluster it leaves")
		w.off = nil
		for _, c := range []string{"a", "b", "c", "d"} {
			w.off = append(w.off, MoveOff{Component: "db", Cluster: c})
		}
		_, err = place(w)
		require.EqualError(t, err, "component db has no cluster of topology prod to go to once it is off a, b, c, d")
	})
	t.Run("one that isn't ready comes last, and is no reason to move", func(t *testing.T) {
		sick := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "a"}}
		w := setUp(t, sick)
		require.Equal(t, []string{"b"}, must(t, w)["db"])
		w.before.was = []apicommon.ComponentPlacement{{Topology: "prod", Component: "db", Clusters: []string{"a"}}}
		require.Equal(t, []string{"a"}, must(t, w)["db"])
	})
	t.Run("its cluster doesn't answer", func(t *testing.T) {
		member := func(name string, ready bool, quiet time.Duration) *v1beta1.SpokeCluster {
			sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name}}
			if quiet > 0 {
				sc.Status.UnansweredSince = ptr.To(metav1.NewTime(time.Now().Add(-quiet)))
			}
			if ready {
				sc.Status.Connection, sc.Status.Health = v1beta1.ConnectionStateConnected, &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
			}
			return sc
		}
		for name, tc := range map[string]struct {
			quiet        time.Duration
			data, nobody bool
			after, want  string
		}{
			"for long":                         {quiet: 6 * time.Minute, want: "c"},
			"not for long yet":                 {quiet: 4 * time.Minute, want: "a"},
			"for long, but it may have data":   {quiet: time.Hour, data: true, want: "a"},
			"for long, and nor does any other": {quiet: time.Hour, nobody: true, want: "a"},
			"it waits longer":                  {quiet: 6 * time.Minute, after: "10m", want: "a"},
			"it waits less":                    {quiet: 4 * time.Minute, after: "2m", want: "c"},
			"it waits for good":                {quiet: time.Hour, after: "never", want: "a"},
		} {
			t.Run(name, func(t *testing.T) {
				// b isn't ready, and nothing is known of d.
				w := setUp(t, member("a", false, tc.quiet), member("b", false, 0), member("c", !tc.nobody, 0))
				w.topo = `{"clusterLabelSelector":{"env":"prod"},"components":[{"name":"db","maxClusters":1,"startElsewhereAfter":"` + tc.after + `"}]}`
				w.before.was = []apicommon.ComponentPlacement{{Topology: "prod", Component: "db", Clusters: []string{"a"}, WithoutData: []string{"a"}, Suitable: []string{"a", "b", "c", "d"}}}
				if tc.data {
					w.before.was[0].WithoutData = nil
				}
				app := &v1beta1.Application{Status: apicommon.AppStatus{Placements: w.before.was}, Spec: v1beta1.ApplicationSpec{
					Policies: []v1beta1.AppPolicy{{Name: "prod", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(w.topo)}}}}}
				members, err := planeneeds.Load(ctx, w.cli)
				require.NoError(t, err)
				at, is := StartsElsewhere(app, "a", members)
				require.Equal(t, tc.want == "c", is && !at.After(time.Now()), "placed again just when that moves it")

				require.Equal(t, []string{tc.want}, must(t, w)["db"])
			})
		}
	})
	t.Run("the record is lost", func(t *testing.T) {
		w := setUp(t)
		w.before.runs = map[string][]string{"db": {"d"}}
		require.Equal(t, []string{"d"}, must(t, w)["db"])
	})
	t.Run("its cluster is gone", func(t *testing.T) {
		w := setUp(t)
		require.Equal(t, []string{"a"}, must(t, w)["db"])
		require.NoError(t, w.cli.Delete(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: types.DefaultKubeVelaNS, Name: "a"}}))
		require.Equal(t, []string{"d"}, must(t, w)["db"], "b and c have web")
	})
	t.Run("its cluster no longer matches the topology", func(t *testing.T) {
		w := setUp(t)
		must(t, w)
		w.cluster("a", unlabel("env"))
		require.Equal(t, []string{"d"}, must(t, w)["db"])
	})
	t.Run("the same, with data on it", func(t *testing.T) {
		w := setUp(t, claim("shop"))
		must(t, w)
		w.cluster("a", unlabel("env"))
		_, err := place(w)
		require.ErrorContains(t, err, `component db is on cluster a, which no longer suits it, and moving it could lose data: shop/pg-1. Annotate the Application with app.oam.dev/move-off: "db/a"`)
		w.before.leave = "db/a"
		require.Equal(t, []string{"d"}, must(t, w)["db"])
	})
	t.Run("data of another namespace holds nobody", func(t *testing.T) {
		w := setUp(t, claim("elsewhere"))
		must(t, w)
		w.cluster("a", unlabel("env"))
		require.Equal(t, []string{"d"}, must(t, w)["db"])
	})
	t.Run("a pool that takes the cluster out has seen to its data", func(t *testing.T) {
		w := setUp(t, claim("shop"), &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "a",
			Annotations: map[string]string{v1beta1.AnnotationPoolMemberLeaving: "2026-12-28T00:00:00Z"}}})
		must(t, w)
		require.Equal(t, "db", w.before.was[0].Component)
		w.before.was[0].Clusters = []string{"a"}
		w.cluster("a", unlabel("env"))
		require.NotEqual(t, []string{"a"}, must(t, w)["db"])
	})
	t.Run("its cluster lost the label it asked for itself", func(t *testing.T) {
		w := setUp(t)
		must(t, w)
		w.cluster("a", unlabel("disk"))
		for range 2 {
			require.Equal(t, []string{"a"}, must(t, w)["db"], "it stays")
			require.Equal(t, "db stays on a, without the labels it asks for", Staying(w.before.was))
		}
		w.before.leave = "db/a"
		require.Equal(t, []string{"d"}, must(t, w)["db"])
		require.Empty(t, Staying(w.before.was))
	})
	t.Run("the Application asks for something else", func(t *testing.T) {
		w := setUp(t, claim("shop"))
		must(t, w)
		w.cluster("c", func(s *corev1.Secret) { s.Labels["fast"] = "yes" })
		w.topo = `{"clusterLabelSelector":{"env":"prod"},"components":[{"name":"db","maxClusters":1,"clusterLabelSelector":{"fast":"yes"}}]}`
		require.Equal(t, []string{"c"}, must(t, w)["db"])
	})
	t.Run("a reader moves along", func(t *testing.T) {
		w := setUp(t)
		w.reads = []apicommon.ComponentDependency{{Component: "web", DependsOn: "db"}}
		require.Equal(t, []string{"a"}, must(t, w)["web"], "it may be on two, and db is on one")
		w.cluster("a", unlabel("env"))
		at := must(t, w)
		require.Equal(t, []string{"b"}, at["db"])
		require.Equal(t, []string{"b"}, at["web"])
	})
	t.Run("the Application follows its topologies", func(t *testing.T) {
		w := setUp(t)
		w.topo = `{"clusterLabelSelector":{"env":"prod"}}`
		w.follows = true
		got, err := placed(w)
		require.NoError(t, err)
		require.Equal(t, []apicommon.TopologyPlaces{{Name: "prod", Places: []string{"a", "b", "c", "d"}}}, got.Came)
		require.Len(t, got.Recorded, 3, "each component, though it goes everywhere")
		require.Empty(t, got.Recorded[0].Suitable)
		w.before.was = got.Recorded

		require.NoError(t, w.cli.Create(ctx, claim("shop")))
		w.cluster("a", unlabel("env"))
		got, err = placed(w)
		require.ErrorContains(t, err, "component db is on cluster a, which no longer suits it, and moving it could lose data")
		require.Equal(t, []string{"b", "c", "d"}, got.Came[0].Places, "a deploy that was refused has seen the change")

		w.topo = `{"clusters":["a"]}`
		got, err = placed(w)
		require.NoError(t, err)
		require.Empty(t, got.Came, "clusters that it names itself don't change")
		require.Empty(t, got.Recorded)
	})
}
