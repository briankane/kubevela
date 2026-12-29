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

package clusterpool

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func names(l []v1beta1.SpokeCluster) (out []string) {
	for _, sc := range l {
		out = append(out, sc.Name)
	}
	slices.Sort(out)
	return out
}

// version gives the template another version, which its members' clusters are to be of.
func version(v string) func(p *v1beta1.ClusterPool) {
	return func(p *v1beta1.ClusterPool) {
		p.Spec.Template.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"cluster":{"name":"$(context.cluster.name)","version":"` + v + `"}}`)}
	}
}

func strategy(surge, unavailable string) func(p *v1beta1.ClusterPool) {
	return func(p *v1beta1.ClusterPool) {
		p.Spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{MaxSurge: ptr.To(intstr.Parse(surge)), MaxUnavailable: ptr.To(intstr.Parse(unavailable))}
	}
}

// versions are the versions of the members that are not on their way out.
func (w *world) versions() (out []string) {
	w.Helper()
	for _, m := range w.pool().Status.Members {
		if m.Phase == v1beta1.PoolMemberLeaving {
			continue
		}
		_, v, _ := strings.Cut(string(w.spoke(m.Name).Spec.Properties.Raw), `"version":"`)
		out = append(out, strings.TrimSuffix(v, `"}}`))
	}
	slices.Sort(out)
	return out
}

// watch turns until done, and returns the most clusters there were, and the fewest that Applications could be on.
func (w *world) watch(turns int, done func() bool) (most, fewest int) {
	w.Helper()
	fewest = 1 << 10
	for range turns {
		w.turn(1)
		s := w.pool().Status
		most, fewest = max(most, len(s.Members)), min(fewest, int(s.ReadyReplicas))
		if done() {
			return most, fewest
		}
	}
	require.Fail(w, "it is not done", "%+v", w.pool().Status)
	return 0, 0
}

func (w *world) updated(n int) func() bool {
	return func() bool {
		s := w.pool().Status
		return s.OutdatedReplicas == 0 && len(s.Members) == n && int(s.ReadyReplicas) == n && s.Message == ""
	}
}

func TestAChangedTemplateReplacesMembers(t *testing.T) {
	for name, tc := range map[string]struct {
		surge, unavailable string
		most, fewest       int
	}{
		"one more at a time":     {"1", "0", 4, 3},
		"all beside the others":  {"100%", "0", 6, 3},
		"a part, rounded up":     {"40%", "0", 5, 3},
		"none more":              {"0", "1", 3, 2},
		"neither":                {"0", "0", 3, 2},
		"a part, rounded down":   {"1", "60%", 4, 2},
		"no more than the bound": {"0", "2", 3, 1},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, func(p *v1beta1.ClusterPool) {
				version("1")(p)
				strategy(tc.surge, tc.unavailable)(p)
				p.Spec.Replicas = ptr.To(int32(3))
			})
			w.turn(10)
			was := names(w.spokes())
			w.edit(version("2"))
			most, fewest := w.watch(200, w.updated(3))
			require.Equal(t, []string{"2", "2", "2"}, w.versions())
			require.Equal(t, tc.most, most, "clusters at a time")
			require.Equal(t, tc.fewest, fewest, "ready at a time")
			require.Equal(t, 3, w.where(), "the shop moved")
			for _, n := range names(w.spokes()) {
				require.NotContains(t, was, n)
			}
			w.events = nil
			w.turn(5)
			require.Empty(t, w.events, "it is over")
		})
	}
}

// A template that makes no good cluster costs none of the others, and the one before it brings the pool back.
func TestAReplacementThatIsNotGoodStopsThere(t *testing.T) {
	for name, tc := range map[string]struct {
		spoil func(w *world, bad func(sc *v1beta1.SpokeCluster) bool)
		says  string
	}{
		"its cluster never comes up":          {func(w *world, _ func(sc *v1beta1.SpokeCluster) bool) { w.stuck = true }, "plane cluster is not healthy"},
		"its blueprint is not healthy":        {func(w *world, bad func(sc *v1beta1.SpokeCluster) bool) { w.down = bad }, "blueprint not installed yet"},
		"an Application is not healthy on it": {func(w *world, bad func(sc *v1beta1.SpokeCluster) bool) { w.sick = bad }, "Application team/shop is not healthy: component shop"},
		"an Application is not placed there":  {func(w *world, _ func(sc *v1beta1.SpokeCluster) bool) { w.stay = true }, "Application team/shop is not scheduled yet"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, version("1"))
			w.turn(10)
			was := names(w.spokes())
			tc.spoil(w, func(sc *v1beta1.SpokeCluster) bool { return !slices.Contains(was, sc.Name) })
			w.edit(version("2"))
			w.turn(25)
			require.Subset(t, names(w.spokes()), was)
			require.Len(t, w.pool().Status.Members, 3)
			require.EqualValues(t, 2, w.pool().Status.OutdatedReplicas)
			for _, m := range w.pool().Status.Members {
				require.Equal(t, slices.Contains(was, m.Name), m.Outdated)
				require.NotEqual(t, v1beta1.PoolMemberLeaving, m.Phase)
			}
			require.Contains(t, w.pool().Status.Message, tc.says)

			w.edit(version("1"))
			w.stay = false
			w.watch(30, w.updated(2))
			require.Equal(t, was, names(w.spokes()), "they were never touched")
		})
	}
}

func TestATemplateChangedAgainMidway(t *testing.T) {
	w := newWorld(t, version("1"))
	w.turn(10)
	w.edit(version("2"))
	w.turn(1)
	w.edit(version("3"))
	_, fewest := w.watch(100, w.updated(2))
	require.Equal(t, []string{"3", "3"}, w.versions())
	require.Equal(t, 2, fewest)
}

// One that never came up is not waited for once the template it was made from is changed.
func TestAMemberThatNeverCameUpGoesAtOnce(t *testing.T) {
	w := newWorld(t, version("1"))
	w.stuck = true
	w.turn(2)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Template.Labels["region"] = "us"; version("2")(p) })
	w.turn(8)
	require.Equal(t, []string{"2", "2"}, w.versions(), "while nothing comes up at all")
	require.Len(t, w.spokes(), 2)
	w.stuck = false
	w.watch(40, w.updated(2))
}

func TestOnDeleteLeavesMembers(t *testing.T) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) {
		version("1")(p)
		p.Spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{Type: v1beta1.PoolOnDelete}
	})
	w.turn(10)
	was := names(w.spokes())
	w.edit(version("2"))
	w.turn(10)
	require.Equal(t, was, names(w.spokes()))
	require.EqualValues(t, 2, w.pool().Status.OutdatedReplicas)
	goes := w.spokes()[0]
	require.NoError(t, w.r.annotate(context.Background(), &goes, v1beta1.AnnotationPoolMemberLeaving, "please"))
	w.turn(15)
	require.Equal(t, []string{"1", "2"}, w.versions())
}

func TestScalingWhileMembersAreReplaced(t *testing.T) {
	for _, to := range []int32{0, 1, 5} {
		t.Run(fmt.Sprint(to), func(t *testing.T) {
			w := newWorld(t, func(p *v1beta1.ClusterPool) { version("1")(p); p.Spec.Replicas = ptr.To(int32(3)) })
			w.turn(10)
			w.edit(version("2"))
			w.turn(4)
			w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = &to })
			_, fewest := w.watch(150, w.updated(int(to)))
			require.GreaterOrEqual(t, fewest, int(min(to, 3)))
			require.Len(t, w.versions(), int(to))
			require.NotContains(t, w.versions(), "1")
		})
	}
}

// Members from before there was a mark are taken to be of the template there is.
func TestMembersWithNoMarkAreNotReplaced(t *testing.T) {
	w := newWorld(t, version("1"))
	w.turn(10)
	was := names(w.spokes())
	for _, n := range was {
		a := w.spoke(n)
		delete(a.Annotations, v1beta1.AnnotationPoolMemberTemplate)
		require.NoError(t, w.Update(context.Background(), a))
	}
	w.turn(5)
	require.Equal(t, was, names(w.spokes()))
	w.edit(version("2"))
	w.watch(60, w.updated(2))
	require.Equal(t, []string{"2", "2"}, w.versions())
}

// A member is closed by the labels it was opened with.
func TestAChangedPlacementLabel(t *testing.T) {
	w := newWorld(t, version("1"))
	w.turn(10)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Template.PlacementLabels = map[string]string{"group": "web"} })
	closed := false
	w.watch(60, func() bool {
		for _, m := range w.pool().Status.Members {
			for _, sc := range w.spokes() {
				if sc.Name == m.Name && m.Phase == v1beta1.PoolMemberLeaving && sc.Labels["pool"] == "" {
					closed = true
				}
			}
		}
		return w.updated(2)()
	})
	require.True(t, closed)
}

func TestTemplateOf(t *testing.T) {
	pool := func(raw string) *v1beta1.ClusterPool {
		p := &v1beta1.ClusterPool{}
		p.Spec.Template.Labels = map[string]string{"a": "b"}
		p.Spec.Template.Spec.Credential.Type = "credentialProvider"
		p.Spec.Template.Spec.Properties = &runtime.RawExtension{Raw: []byte(raw)}
		return p
	}
	is := func(p *v1beta1.ClusterPool) string {
		out, err := templateOf(p)
		require.NoError(t, err)
		return out
	}
	was := is(pool(`{"a": 1, "b": 2}`))
	require.Equal(t, was, is(pool(`{"b":2,"a":1}`)), "order is no change")
	require.NotEqual(t, was, is(pool(`{"a":1,"b":3}`)))
	named := pool(`{"a":1,"b":2}`)
	named.Spec.Template.NamePrefix, named.Spec.DrainTimeout = "x", nil
	require.Equal(t, was, is(named))
}

// One that is down may come back, and the new ones may be no better.
func TestAMemberThatIsDownStaysUntilThereIsAnother(t *testing.T) {
	w := newWorld(t, version("1"))
	w.turn(10)
	was := names(w.spokes())
	w.down = func(sc *v1beta1.SpokeCluster) bool { return sc.Name != was[1] }
	w.edit(version("2"))
	w.turn(20)
	require.Subset(t, names(w.spokes()), was)
	w.down = func(sc *v1beta1.SpokeCluster) bool { return sc.Name == was[0] }
	w.watch(20, func() bool { return !slices.Contains(names(w.spokes()), was[0]) })
	require.Contains(t, names(w.spokes()), was[1], "the one that is down goes first")
	w.watch(60, w.updated(2))
}

func TestHealthyOn(t *testing.T) {
	at := time.Now()
	app := func(started time.Time, phase workflowv1alpha1.WorkflowRunPhase, healthy bool) *v1beta1.Application {
		a := &v1beta1.Application{}
		a.Status.Workflow = &common.WorkflowStatus{Finished: true, Phase: phase, StartTime: metav1.NewTime(started)}
		a.Status.Services = []common.ApplicationComponentStatus{{Name: "c", Cluster: "web-1", Healthy: healthy, Message: "0/1"}, {Name: "c", Cluster: "web-2"}}
		return a
	}
	later := at.Add(time.Minute)
	require.Empty(t, healthyOn(app(later, workflowv1alpha1.WorkflowStateSucceeded, true), "web-1", at))
	require.Equal(t, "is not healthy: component c: 0/1", healthyOn(app(later, workflowv1alpha1.WorkflowStateSucceeded, false), "web-1", at))
	require.Empty(t, healthyOn(app(at, workflowv1alpha1.WorkflowStateSucceeded, true), "web-1", at), "it is there already")
	require.Equal(t, "is not scheduled yet", healthyOn(app(at, workflowv1alpha1.WorkflowStateSucceeded, true), "web-3", at), "it may have run before the cluster was there")
	require.Equal(t, "did not finish its workflow: failed", healthyOn(app(later, workflowv1alpha1.WorkflowStateFailed, true), "web-1", at))
	require.Equal(t, "did not finish its workflow: terminated", healthyOn(app(later, workflowv1alpha1.WorkflowStateTerminated, true), "web-1", at))
	require.Equal(t, "is not scheduled yet", healthyOn(&v1beta1.Application{}, "web-1", at))
}

// An Application that fails everywhere later does not make a member that has been good any less of one.
func TestAMemberThatWasGoodCounts(t *testing.T) {
	w := newWorld(t, version("1"))
	w.turn(10)
	w.edit(version("2"))
	w.watch(60, func() bool { return slices.Contains(w.versions(), "2") && len(w.versions()) == 2 })
	w.sick = func(*v1beta1.SpokeCluster) bool { return true }
	w.turn(2)
	ctx := context.Background()
	members, err := w.r.members(ctx, w.pool())
	require.NoError(t, err)
	seen := false
	for _, m := range members {
		if m.spoke.Annotations[annotationAvailable] != "" {
			m.phase = v1beta1.PoolMemberReady
			ok, why, err := w.r.available(ctx, m)
			require.NoError(t, err)
			require.True(t, ok, why)
			seen = true
		}
	}
	require.True(t, seen)
}

// Times are kept to the second, and a run may start in the one that the member was opened in.
func TestAnApplicationThatIsPlacedAtOnce(t *testing.T) {
	for name, tc := range map[string]struct {
		prompt, runs int
		bare         bool
	}{
		"and says so":                      {prompt: 100, runs: 3},
		"and says nothing of its clusters": {prompt: 1, runs: 4, bare: true},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t, func(p *v1beta1.ClusterPool) { version("1")(p); p.Spec.Replicas = ptr.To(int32(1)) })
			w.turn(10)
			was := w.runs["shop"]
			w.prompt, w.bare = tc.prompt, tc.bare
			if tc.bare {
				a := w.app("team", "shop")
				a.Status.Services = nil
				require.NoError(t, w.Status().Update(context.Background(), a))
			}
			w.edit(version("2"))
			w.watch(40, func() bool { return !slices.Contains(w.versions(), "1") })
			require.LessOrEqual(t, w.runs["shop"]-was, tc.runs)
		})
	}
}

func TestAReplacementWaitsForProjectsToTakeItIn(t *testing.T) {
	multicluster.ClusterGatewaySecretNamespace = types.DefaultKubeVelaNS
	ctx := context.Background()
	for name, tc := range map[string]struct {
		opened time.Duration
		at     []string
		want   bool
		why    string
	}{
		"the project doesn't have it yet":    {opened: time.Second, why: "may be scheduled yet, once its project has the cluster"},
		"it never comes to it":               {opened: time.Minute, want: true},
		"it has it, and it isn't placed":     {opened: time.Minute, at: []string{"web-2/shop"}, why: "is not scheduled yet"},
		"it has it at once, and isn't there": {opened: time.Second, at: []string{"web-2/shop"}, why: "is not scheduled yet"},
	} {
		t.Run(name, func(t *testing.T) {
			sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "web-2",
				Annotations: map[string]string{annotationOpened: time.Now().Add(-tc.opened).UTC().Format(time.RFC3339)}}}
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "website"},
				Spec:   v1beta1.ApplicationSpec{Policies: []v1beta1.AppPolicy{{Name: "where", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(`{"environment":"prod"}`)}}}},
				Status: common.AppStatus{Workflow: &common.WorkflowStatus{Finished: true, StartTime: metav1.NewTime(time.Now().Add(-time.Hour))}}}
			cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithStatusSubresource(app).WithObjects(sc, app,
				&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: types.DefaultKubeVelaNS, Name: "web-2"}},
				&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "shop"}, Status: v1alpha1.ProjectStatus{Phase: v1alpha1.NamespaceReady, Namespace: "shop",
					Environments: []v1alpha1.EnvironmentStatus{{Name: "prod", Phase: v1alpha1.NamespaceReady, Destinations: append([]string{"web-1/shop"}, tc.at...)}}}}).Build()
			got, why, err := (&Reconciler{Client: cli}).available(ctx, &member{name: "web-2", spoke: sc, phase: v1beta1.PoolMemberReady})
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
			require.Contains(t, why, tc.why)
		})
	}
}
