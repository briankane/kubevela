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
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// growing is a pool of two whose clusters are made by a plane that can be given more nodes in place, and no other range.
func growing(t *testing.T, change func(p *v1beta1.ClusterPool)) *world {
	t.Helper()
	w := newWorld(t, func(p *v1beta1.ClusterPool) {
		asks("1", "10.0.0.0/16", "info")(p)
		if change != nil {
			change(p)
		}
	})
	plane := func(name string, spec v1beta1.ClusterPlaneSpec) {
		require.NoError(t, w.Create(context.Background(), &v1beta1.ClusterPlaneRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name + "-v1.0.0"},
			Spec: v1beta1.ClusterPlaneRevisionSpec{Version: "1.0.0", Plane: spec}}))
	}
	plane("eks", v1beta1.ClusterPlaneSpec{Stage: v1beta1.ClusterPlaneProvision, Parameter: "nodes: string\ncidr: string", InPlace: &v1beta1.ClusterPlaneInPlace{Parameters: []string{"nodes"}}})
	plane("mon", v1beta1.ClusterPlaneSpec{Parameter: "level: string"})
	require.NoError(t, w.Create(context.Background(), &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "standard-v1.0.0"},
		Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "1.0.0", Blueprint: v1beta1.ClusterBlueprintSpec{Planes: []v1beta1.ClusterBlueprintPlane{
			{Name: "cluster", Ref: v1beta1.BlueprintReference{Name: "eks", Revision: "eks-v1.0.0"}}, {Name: "mon", Ref: v1beta1.BlueprintReference{Name: "mon", Revision: "mon-v1.0.0"}}}}}}))
	w.given = func(sc *v1beta1.SpokeCluster) {
		var of map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(sc.Spec.Properties.Raw, &of))
		p := &sc.Status.Planes[0]
		p.Revision, p.Given = "eks-v1.0.0", &runtime.RawExtension{Raw: of["cluster"]}
		if h := sc.Status.Health; h != nil {
			at := metav1.NewTime(w.time)
			h.LastPulledAt = &at
		}
	}
	w.turn(10)
	return w
}

func asks(nodes, cidr, level string) func(p *v1beta1.ClusterPool) {
	return func(p *v1beta1.ClusterPool) {
		p.Spec.Template.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"cluster":{"nodes":"` + nodes + `","cidr":"` + cidr + `"},"mon":{"level":"` + level + `"}}`)}
	}
}

func (w *world) having(part string) (n int) {
	w.Helper()
	for _, sc := range w.spokes() {
		if strings.Contains(string(sc.Spec.Properties.Raw), part) {
			n++
		}
	}
	return n
}

// What the clusters can take as they are is given to them one after the other, and none is replaced.
func TestAMemberIsChangedInPlace(t *testing.T) {
	for name, to := range map[string]struct {
		change func(p *v1beta1.ClusterPool)
		part   string
	}{
		"a plane that goes on it": {asks("1", "10.0.0.0/16", "debug"), `"level":"debug"`},
		"one that makes it":       {asks("3", "10.0.0.0/16", "info"), `"nodes":"3"`},
	} {
		t.Run(name, func(t *testing.T) {
			w := growing(t, func(p *v1beta1.ClusterPool) {
				p.Spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{Type: v1beta1.PoolOnDelete}
			})
			was := names(w.spokes())
			w.events = nil
			w.edit(to.change)
			w.turn(1)
			require.Equal(t, 1, w.having(to.part))
			require.EqualValues(t, 1, w.pool().Status.OutdatedReplicas)
			w.watch(10, w.updated(2))
			require.Equal(t, 2, w.having(to.part))
			require.Equal(t, was, names(w.spokes()))
			require.Empty(t, w.events)
		})
	}
}

// One that goes wrong with it keeps the others from it, and is the first to be put right.
func TestAChangeInPlaceThatIsNotGoodStopsThere(t *testing.T) {
	w := growing(t, nil)
	w.down = func(sc *v1beta1.SpokeCluster) bool {
		return strings.Contains(string(sc.Spec.Properties.Raw), `"level":"loud"`)
	}
	w.edit(asks("1", "10.0.0.0/16", "loud"))
	w.turn(8)
	require.Equal(t, 1, w.having(`"level":"loud"`))
	require.Contains(t, w.pool().Status.Message, "updating to the new template: web-")
	w.edit(asks("1", "10.0.0.0/16", "warn"))
	w.turn(1)
	require.Zero(t, w.having(`"level":"loud"`))
	w.watch(10, w.updated(2))
	require.Equal(t, 2, w.having(`"level":"warn"`))
}

func TestAChangeThatTakesNewClusters(t *testing.T) {
	for name, change := range map[string]func(p *v1beta1.ClusterPool){
		"another range": asks("1", "10.9.0.0/16", "info"),
		"a label with it": func(p *v1beta1.ClusterPool) {
			asks("3", "10.0.0.0/16", "info")(p)
			p.Spec.Template.Labels["tier"] = "gold"
		},
		"another blueprint": func(p *v1beta1.ClusterPool) { p.Spec.Template.Spec.BlueprintRef.Revision = "standard-v2.0.0" },
	} {
		t.Run(name, func(t *testing.T) {
			w := growing(t, nil)
			was := names(w.spokes())
			w.edit(change)
			w.watch(80, w.updated(2))
			for _, n := range names(w.spokes()) {
				require.NotContains(t, was, n)
			}
		})
	}
}

// A cluster that says it needs another one gets it, with nothing changed in the pool.
func TestAMemberThatNeedsReplacementIsReplaced(t *testing.T) {
	w := growing(t, nil)
	was := names(w.spokes())
	keep := w.given
	w.given = func(sc *v1beta1.SpokeCluster) {
		keep(sc)
		if sc.Name == was[0] {
			sc.Status.NeedsReplacement = "plane cluster: cidr can't be changed on an existing cluster"
			sc.Status.Planes[0].Given = &runtime.RawExtension{Raw: []byte(`{"nodes":"1","cidr":"10.1.0.0/16"}`)}
		}
	}
	w.turn(2)
	w.watch(40, w.updated(2))
	require.NotContains(t, names(w.spokes()), was[0])
	require.Contains(t, names(w.spokes()), was[1])
}

// wants has a rollout want another cluster in place of name.
func (w *world) wants(name string, change func(in *v1beta1.SpokeClusterRollout)) {
	w.Helper()
	sc := w.spoke(name)
	if sc.Status.Rollout == nil {
		sc.Status.Rollout = &v1beta1.SpokeClusterRollout{Name: "r", UID: "r", From: "standard-v1.0.0", To: "standard-v2.0.0"}
	}
	change(sc.Status.Rollout)
	require.NoError(w, w.Status().Update(context.Background(), sc))
}

// One that a rollout wants replaced is, as the pool's updateStrategy says, by one that starts where the rollout is going.
func TestAMemberIsReplacedForARollout(t *testing.T) {
	for name, tc := range map[string]struct {
		surge, unavailable string
		back               bool
		on                 string
		most               int
	}{
		"the new one first": {"1", "0", false, "standard-v2.0.0", 3},
		"the old one first": {"0", "1", false, "standard-v2.0.0", 2},
		"an undo":           {"1", "0", true, "standard-v1.0.0", 3},
	} {
		t.Run(name, func(t *testing.T) {
			w := growing(t, strategy(tc.surge, tc.unavailable))
			w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Template.Spec.BlueprintRef.Revision = "" })
			w.watch(80, w.updated(2))
			was := names(w.spokes())
			w.wants(was[0], func(in *v1beta1.SpokeClusterRollout) { in.Replace, in.PutBack = true, tc.back })
			w.turn(1)
			most, _ := w.watch(40, w.updated(2))
			require.Equal(t, tc.most, most)
			now := names(w.spokes())
			require.Contains(t, now, was[1])
			require.NotContains(t, now, was[0])
			for _, n := range now {
				if n == was[1] {
					continue
				}
				require.Equal(t, was[0], w.spoke(n).Annotations[v1beta1.AnnotationPoolMemberReplaces])
				require.Equal(t, tc.on, w.spoke(n).Assigned())
			}
			require.Empty(t, w.pool().Status.Replacing)
			w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(3)) })
			w.watch(20, w.updated(3))
			started := 0
			for _, sc := range w.spokes() {
				if sc.Annotations[v1beta1.AnnotationPoolMemberStartsOn] != "" {
					started++
				}
			}
			require.Equal(t, 1, started, "one more is no replacement")
		})
	}
}

// One that is to stay after all does, and what was made for it goes.
func TestAReplacementThatIsCalledOff(t *testing.T) {
	w := growing(t, nil)
	was := names(w.spokes())
	w.stuck = true
	w.wants(was[0], func(in *v1beta1.SpokeClusterRollout) { in.Replace = true })
	w.turn(4)
	require.Len(t, w.spokes(), 3)
	w.wants(was[0], func(in *v1beta1.SpokeClusterRollout) { in.Replace, in.PutBack = false, true })
	w.watch(20, func() bool { return w.updated(2)() && len(w.spokes()) == 2 })
	require.Equal(t, was, names(w.spokes()))
}

// Where a rollout wants several replaced, the one that has its replacement goes before the next, whichever the pool would pick otherwise.
func TestTheOneThatWasReplacedGoesFirst(t *testing.T) {
	w := growing(t, strategy("1", "0"))
	was := names(w.spokes())
	require.Len(t, was, 2)
	// Of the same age here, so the pool would pick them by name.
	first, next := was[1], was[0]
	w.wants(first, func(in *v1beta1.SpokeClusterRollout) { in.Replace = true })
	stands := func() bool {
		for _, sc := range w.spokes() {
			if sc.Annotations[v1beta1.AnnotationPoolMemberReplaces] == first {
				return true
			}
		}
		return false
	}
	for i := 0; i < 20 && !stands(); i++ {
		w.turn(1)
	}
	require.True(t, stands())
	w.wants(next, func(in *v1beta1.SpokeClusterRollout) { in.Replace = true })
	for i := 0; i < 40 && len(w.pool().Status.Members) > 0; i++ {
		w.turn(1)
		if slices.ContainsFunc(w.pool().Status.Members, func(m v1beta1.ClusterPoolMember) bool {
			return m.Name == next && m.Phase == v1beta1.PoolMemberLeaving
		}) {
			require.NotContains(t, names(w.spokes()), first)
			return
		}
		require.NotNil(t, w.spokes())
	}
	t.Fatal("the next one never went")
}
