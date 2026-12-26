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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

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
