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

package clusterblueprint

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// needs has a blueprint require db, a cluster in the same region.
func needs(bp *v1beta1.ClusterBlueprint, version string, use v1beta1.ClusterRequirementUse) *v1beta1.ClusterBlueprint {
	bp.Spec.Requires = []v1beta1.ClusterBlueprintRequirement{{Name: "db", Blueprint: "data", Version: version, SameLabels: []string{"region"}, Use: use}}
	return bp
}

// other writes another cluster, as its own controllers would leave it.
func (e *env) other(name string, change func(sc *v1beta1.SpokeCluster)) {
	e.Helper()
	ctx, key := context.Background(), client.ObjectKey{Namespace: e.ns, Name: name}
	sc := &v1beta1.SpokeCluster{}
	if err := e.Get(ctx, key, sc); apierrors.IsNotFound(err) {
		sc = &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name, Labels: map[string]string{"region": "eu"}}, Spec: *e.spoke().Spec.DeepCopy()}
		sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "data"}
		e.create(sc)
	} else {
		require.NoError(e, err)
	}
	change(sc)
	status := sc.Status.DeepCopy()
	require.NoError(e, e.Update(ctx, sc))
	sc.Status = *status
	require.NoError(e, e.Status().Update(ctx, sc))
}

// provides has a cluster on a revision of data, with a host for others to read.
func provides(version, host string) func(sc *v1beta1.SpokeCluster) {
	return func(sc *v1beta1.SpokeCluster) {
		sc.Status.Connection, sc.Status.DispatchedRevision = v1beta1.ConnectionStateConnected, "data-v"+version
		sc.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy}
		sc.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "pg", Phase: v1beta1.SpokePlaneHealthy, Outputs: map[string]string{"host": host}}}
	}
}

const readsHost = `{"data":{"db":"$(context.requires.db.planes.pg.host) on $(context.requires.db.cluster)"}}`

func TestRequires(t *testing.T) {
	e := start(t)
	app := e.plane("app", "1.0.0", "", cm("web", `{"data":{"v":"1"}}`))
	bp := e.blueprint("1.0.0", in("app", ""))
	e.create(app, bp)
	e.follow("")
	e.pass()
	require.Equal(t, "1", e.cm("web").Data["v"])
	require.Empty(t, e.spoke().Status.Requirements)

	e.republish(app, v1alpha1.AnnotationPlaneVersion, "2.0.0", func() { app.Spec.Components = []common.ApplicationComponent{cm("web", readsHost)} })
	e.pass()
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "2.0.0", func() { needs(bp, "^1.2", "") })
	e.pass()
	e.assign("std-v2.0.0")
	held := func(message string, clusters ...string) {
		t.Helper()
		given := e.cm("web").ResourceVersion
		e.pass()
		sc := e.spoke()
		require.Equal(t, "std-v1.0.0", sc.Status.DispatchedRevision)
		require.Equal(t, v1beta1.SpokeProgressing, sc.Status.Health.Status)
		require.Equal(t, "waiting to receive std-v2.0.0: it requires db: "+message, sc.Status.Health.Message)
		require.Equal(t, []int{1, 1}, []int{sc.Status.Health.PlanesHealthy, sc.Status.Health.PlanesTotal})
		require.Equal(t, given, e.cm("web").ResourceVersion, "what it was sent is untouched")
		require.Equal(t, map[string]string{"v": "1"}, e.cm("web").Data)
		require.Len(t, sc.Status.Requirements, 1)
		got := sc.Status.Requirements[0]
		require.Equal(t, []any{"db", "std-v2.0.0", "data", "^1.2", v1beta1.RequireOne, false, message}, []any{got.Name, got.Revision, got.Blueprint, got.Version, got.Use, got.Met, got.Message})
		var names []string
		for _, c := range got.Clusters {
			names = append(names, c.Name)
		}
		require.Equal(t, clusters, names)
	}
	held("nothing follows data with region=eu")
	e.other("db1", provides("1.1.0", "one"))
	held("db1 is on data-v1.1.0, which is not in ^1.2", "db1")
	e.other("db1", provides("1.2.0", "one"))
	e.other("db2", provides("1.2.0", "two"))
	held("db1, db2 all match, and it has to be one", "db1", "db2")
	e.other("db2", func(sc *v1beta1.SpokeCluster) { sc.Labels = map[string]string{"region": "us"} })
	e.other("db1", func(sc *v1beta1.SpokeCluster) { sc.Status.Health.Status = v1beta1.SpokeDegraded })
	held("db1 is not healthy", "db1")
	ro := &v1beta1.ClusterRollout{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "db-move"}, Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "data"}, StrategyRef: &v1beta1.ClusterRolloutStrategyReference{Name: "x"}}}
	e.create(ro)
	e.other("db1", func(sc *v1beta1.SpokeCluster) {
		provides("1.2.0", "one")(sc)
		sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: ro.Name, UID: ro.UID}
	})
	held("db1 is in rollout db-move", "db1")
	ro.Status.Phase = v1beta1.RolloutSucceeded
	require.NoError(t, e.Status().Update(context.Background(), ro))

	e.pass()
	sc := e.spoke()
	require.Equal(t, "std-v2.0.0", sc.Status.DispatchedRevision)
	require.Equal(t, v1beta1.SpokeHealthy, sc.Status.Health.Status)
	require.Equal(t, "one on db1", e.cm("web").Data["db"])
	require.Equal(t, []v1beta1.SpokeClusterRequirement{{Name: "db", Revision: "std-v2.0.0", Blueprint: "data", Version: "^1.2", Use: v1beta1.RequireOne, Met: true,
		Clusters: []v1beta1.SpokeRequiredCluster{{Name: "db1", Revision: "data-v1.2.0", Planes: []v1beta1.SpokeRequiredPlane{{Name: "pg", Outputs: map[string]string{"host": "one"}}}}}}}, sc.Status.Requirements)

	// Once it runs on it, only a changed value reaches it.
	e.other("db2", func(sc *v1beta1.SpokeCluster) { sc.Labels = map[string]string{"region": "eu"} })
	e.other("db1", func(sc *v1beta1.SpokeCluster) {
		sc.Status.Connection, sc.Status.Health.Status, sc.Status.Planes = v1beta1.ConnectionStateDisconnected, v1beta1.SpokeHealthUnknown, nil
	})
	given := e.cm("web").ResourceVersion
	e.pass()
	sc = e.spoke()
	require.Equal(t, given, e.cm("web").ResourceVersion)
	require.Equal(t, v1beta1.SpokeHealthy, sc.Status.Health.Status)
	require.Equal(t, "one on db1", e.cm("web").Data["db"])
	require.False(t, sc.Status.Requirements[0].Met)
	require.Equal(t, "db1 is not connected", sc.Status.Requirements[0].Message)
	e.other("db1", provides("1.2.0", "three"))
	e.pass()
	require.Equal(t, "three on db1", e.cm("web").Data["db"])
}

func TestRequiresAll(t *testing.T) {
	e := start(t)
	e.create(e.plane("app", "1.0.0", "", cm("web", `{"data":{"all":"$(context.requires.db)!"}}`)), needs(e.blueprint("1.0.0", in("app", "")), "1.x", v1beta1.RequireAll))
	e.follow("")
	e.other("db1", provides("1.0.0", "one"))
	e.other("db2", provides("2.0.0", "two"))
	e.pass()
	require.Empty(t, e.spoke().Status.DispatchedRevision)
	require.Nil(t, e.cm("web"))
	require.Contains(t, e.spoke().Status.Health.Message, "db2 is on data-v2.0.0, which is not in 1.x")
	e.other("db2", provides("1.4.0", "two"))
	e.pass()
	require.JSONEq(t, `[{"cluster":"db1","planes":{"pg":{"host":"one"}}},{"cluster":"db2","planes":{"pg":{"host":"two"}}}]`, strings.TrimSuffix(e.cm("web").Data["all"], "!"))
}

// Between the first look at a provider and what is recorded of it, a rollout may have claimed it.
func TestRequiresLooksTwice(t *testing.T) {
	e := start(t)
	e.create(e.plane("app", "1.0.0", "", cm("web", readsHost)), needs(e.blueprint("1.0.0", in("app", "")), "1.x", ""))
	e.other("db1", provides("1.0.0", "one"))
	e.follow("")
	stale := e.other
	e.r.Reader = before{Reader: e.Client, do: func() { stale("db1", provides("2.0.0", "one")) }}
	e.pass()
	require.Empty(t, e.spoke().Status.DispatchedRevision)
	require.Nil(t, e.cm("web"))
}

type before struct {
	client.Reader
	do func()
}

func (b before) List(ctx context.Context, l client.ObjectList, opts ...client.ListOption) error {
	b.do()
	return b.Reader.List(ctx, l, opts...)
}

// What others require stays, unless one says to break it.
func TestInUse(t *testing.T) {
	const at = "app-v1.0.0"
	uses := func(sc *v1beta1.SpokeCluster) {
		sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "app"}
		sc.Status.DispatchedRevision = at
		sc.Status.Requirements = []v1beta1.SpokeClusterRequirement{{Name: "base", Revision: at, Blueprint: "std", Version: "^1.0", Use: v1beta1.RequireOne, Met: true,
			Clusters: []v1beta1.SpokeRequiredCluster{{Name: sc.Namespace, Revision: "std-v1.0.0"}}}}
	}
	broken := func(sc *v1beta1.SpokeCluster) {
		sc.Annotations = map[string]string{v1beta1.AnnotationBreakRequirements: "true"}
	}
	begin := func(t *testing.T) (*env, *record.FakeRecorder) {
		e := start(t)
		events := record.NewFakeRecorder(100)
		e.r.Recorder = events
		bp := e.blueprint("1.0.0", in("net", ""))
		e.create(e.plane("net", "1.0.0", "", cm("cni", `{}`)), bp)
		e.follow("")
		e.pass()
		e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "1.1.0", func() { bp.Spec.Description = "in the range" })
		e.pass()
		e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "2.0.0", func() { bp.Spec.Description = "outside it" })
		e.pass()
		e.other("shop", uses)
		return e, events
	}
	says := func(e *env, message string) {
		e.Helper()
		e.pass()
		h := e.spoke().Status.Health
		require.Equal(e, v1beta1.SpokeDegraded, h.Status)
		require.Contains(e, h.Message, message)
		require.Contains(e, h.Message, "shop requires std ^1.0: the annotation cluster.oam.dev/break-requirements")
		require.NotNil(e, e.cm("cni"))
	}
	t.Run("pin", func(t *testing.T) {
		e, events := begin(t)
		e.follow("std-v1.1.0")
		e.pass()
		require.Equal(t, "std-v1.1.0", e.spoke().Status.DispatchedRevision)
		e.follow("std-v2.0.0")
		says(e, "not updated to std-v2.0.0: ")
		require.Equal(t, "std-v1.1.0", e.spoke().Status.DispatchedRevision)
		require.Equal(t, "std-v1.1.0", e.spoke().Status.AssignedBlueprint.Revision)
		e.change(broken)
		e.pass()
		require.Equal(t, "std-v2.0.0", e.spoke().Status.DispatchedRevision)
		require.Len(t, events.Events, 1)
		require.Contains(t, <-events.Events, "RequirementsBroken shop requires std ^1.0")
	})
	t.Run("rollout", func(t *testing.T) {
		e, _ := begin(t)
		e.assign("std-v2.0.0")
		says(e, "not updated to std-v2.0.0: ")
		sc := e.spoke()
		sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "r", UID: "u", To: "std-v2.0.0", BreakRequirements: true}
		require.NoError(t, e.Status().Update(context.Background(), sc))
		e.pass()
		require.Equal(t, "std-v2.0.0", e.spoke().Status.DispatchedRevision)
	})
	t.Run("detach", func(t *testing.T) {
		e, _ := begin(t)
		e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil })
		says(e, "can't detach the blueprint:")
		e.change(broken)
		e.pass()
		e.pass()
		require.Nil(t, e.cm("cni"))
		require.Empty(t, e.spoke().Status.DispatchedRevision)
	})
	t.Run("delete", func(t *testing.T) {
		e, _ := begin(t)
		require.NoError(t, e.Delete(context.Background(), e.spoke()))
		says(e, "deletion blocked:")
		e.other("shop", func(sc *v1beta1.SpokeCluster) { sc.Status.Requirements = nil })
		e.once()
		require.True(t, apierrors.IsNotFound(e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: e.ns}, &v1beta1.SpokeCluster{})))
	})
}

func TestPublishRequires(t *testing.T) {
	one, all := v1beta1.RequireOne, v1beta1.RequireAll
	req := func(name, blueprint, version string, use v1beta1.ClusterRequirementUse) v1beta1.ClusterBlueprintRequirement {
		return v1beta1.ClusterBlueprintRequirement{Name: name, Blueprint: blueprint, Version: version, Use: use}
	}
	for name, tc := range map[string]struct {
		requires []v1beta1.ClusterBlueprintRequirement
		reads    string
		problem  string
	}{
		"not there yet": {requires: []v1beta1.ClusterBlueprintRequirement{req("db", "nowhere", ">=1.2 <2", one)}, reads: "$(context.requires.db.planes.pg.host)"},
		"range":         {requires: []v1beta1.ClusterBlueprintRequirement{req("db", "data", "one", one)}, problem: `requirement db: "one" is not a range`},
		"itself":        {requires: []v1beta1.ClusterBlueprintRequirement{req("db", "std", "1.x", one)}, problem: "requirement db refers to its own blueprint"},
		"twice":         {requires: []v1beta1.ClusterBlueprintRequirement{req("db", "data", "1.x", one), req("db", "more", "1.x", one)}, problem: "requirement db is declared twice"},
		"undeclared":    {reads: "$(context.requires.db.planes.pg.host)", problem: "plane app reads $(context.requires.db.planes.pg.host): the blueprint has no requirement db"},
		"in a text":     {reads: "at $(context.requires.db.cluster)", problem: "the blueprint has no requirement db"},
		"no such thing": {requires: []v1beta1.ClusterBlueprintRequirement{req("db", "data", "1.x", one)}, reads: "$(context.requires.db.host)", problem: "a requirement has cluster, and planes.<plane>.<output>"},
		"into a list":   {requires: []v1beta1.ClusterBlueprintRequirement{req("db", "data", "1.x", all)}, reads: "$(context.requires.db.planes.pg.host)", problem: "db is a list"},
		"the list":      {requires: []v1beta1.ClusterBlueprintRequirement{req("db", "data", "1.x", all)}, reads: "$(context.requires.db)"},
	} {
		t.Run(strings.ReplaceAll(name, " ", "-"), func(t *testing.T) {
			spec := v1beta1.ClusterBlueprintSpec{Requires: tc.requires, Planes: []v1beta1.ClusterBlueprintPlane{in("app", "1.0.0")}}
			pub := published{planes: map[string]*v1beta1.ClusterPlaneRevision{"n/app-v1.0.0": {ObjectMeta: metav1.ObjectMeta{Namespace: "n", Name: "app-v1.0.0"},
				Spec: v1beta1.ClusterPlaneRevisionSpec{Version: "1.0.0", Plane: v1beta1.ClusterPlaneSpec{Components: []common.ApplicationComponent{cm("web", `{"data":{"x":"`+tc.reads+`"}}`)}}}}}}
			err := requiresProblem("std", spec.Requires)
			if err == nil {
				_, err = pub.reads("n", spec)
			}
			if tc.problem == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.problem)
		})
	}
}

func TestPublishRequiresCycle(t *testing.T) {
	e := start(t)
	named := func(name, blueprint string) *v1beta1.ClusterBlueprint {
		bp := e.blueprint("1.0.0", in("app", ""))
		bp.Name = name
		bp.Spec.Requires = []v1beta1.ClusterBlueprintRequirement{{Name: "it", Blueprint: blueprint, Version: "*"}}
		return bp
	}
	a, b, c := named("a", "b"), named("b", "c"), named("c", "a")
	bad := e.blueprint("1.0.0", in("app", ""))
	bad.Spec.Requires = []v1beta1.ClusterBlueprintRequirement{{Name: "it", Blueprint: "a", Version: "new"}}
	e.create(e.plane("app", "1.0.0", "", cm("web", `{}`)), a, b, bad)
	e.pass()
	e.create(c)
	e.pass()
	said := func(o *v1beta1.ClusterBlueprint) string {
		require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(o), o))
		return o.Status.Conditions[0].Reason + ": " + o.Status.Conditions[0].Message
	}
	require.Equal(t, "Published: version 1.0.0", said(a), "one that it requires need not be there")
	require.Equal(t, "Published: version 1.0.0", said(b))
	require.Contains(t, said(c), "Invalid: the blueprint requires itself: c > a > b > c")
	require.Contains(t, said(bad), `Invalid: requirement it: "new" is not a range`)
}

func TestConsumersAreQueued(t *testing.T) {
	e := start(t)
	entry := func(met bool, revision string) func(sc *v1beta1.SpokeCluster) {
		return func(sc *v1beta1.SpokeCluster) {
			sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "app"}
			sc.Status.DispatchedRevision = "app-v1.0.0"
			sc.Status.Requirements = []v1beta1.SpokeClusterRequirement{{Name: "db", Revision: revision, Blueprint: "data", Use: v1beta1.RequireOne, Met: met}}
		}
	}
	e.other("running", entry(true, "app-v1.0.0"))
	e.other("waiting", entry(false, "app-v2.0.0"))
	e.other("neither", func(sc *v1beta1.SpokeCluster) {})
	was := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: "db1"}}
	was.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "data"}
	provides("1.0.0", "one")(was)
	for name, tc := range map[string]struct {
		change     func(sc *v1beta1.SpokeCluster)
		now, later int
	}{
		"a probe":      {change: func(sc *v1beta1.SpokeCluster) { sc.Status.Health.Message = "x"; sc.ResourceVersion = "9" }},
		"its health":   {change: func(sc *v1beta1.SpokeCluster) { sc.Status.Health.Status = v1beta1.SpokeDegraded }, now: 1, later: 1},
		"an output":    {change: provides("1.0.0", "two"), now: 2},
		"its revision": {change: provides("1.1.0", "one"), now: 2},
		"another":      {change: func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef.Name = "x" }, now: 2},
	} {
		sc := was.DeepCopy()
		tc.change(sc)
		q := &counting{TypedRateLimitingInterface: workqueue.NewTypedRateLimitingQueue(workqueue.DefaultTypedControllerRateLimiter[reconcile.Request]())}
		e.r.consumers().Update(context.Background(), event.UpdateEvent{ObjectOld: was, ObjectNew: sc}, q)
		require.Equal(t, []int{tc.now, tc.later}, []int{q.Len(), q.later}, name)
		q.ShutDown()
	}
}

type counting struct {
	workqueue.TypedRateLimitingInterface[reconcile.Request]
	later int
}

func (c *counting) AddAfter(reconcile.Request, time.Duration) { c.later++ }
