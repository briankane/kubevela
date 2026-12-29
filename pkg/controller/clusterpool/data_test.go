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
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// up is a pool of 2 that are open to Applications, and the names of its members, the newest last.
func up(t *testing.T) (*world, []string) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) { p.Spec.Autoscaling, p.Spec.Replicas = nil, ptr.To(int32(2)) })
	w.turn(8)
	require.Equal(t, "2 wanted, 2 there, 2 ready", w.counts())
	w.data, w.away = map[string]bool{}, map[string]bool{}
	return w, w.names()
}

func (w *world) names() []string {
	var out []string
	for _, sc := range w.spokes() {
		out = append(out, sc.Name)
	}
	slices.Sort(out)
	return out
}

func (w *world) resize(n int32) {
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(n) })
}

func TestAMemberWithoutDataGoesFirst(t *testing.T) {
	for _, keep := range []int{0, 1} {
		w, names := up(t)
		w.data[names[keep]] = true
		w.resize(1)
		w.turn(12)
		require.Equal(t, []string{names[keep]}, w.names())
		require.Empty(t, w.pool().Status.Message)
	}
}

func TestMembersWithDataStay(t *testing.T) {
	w, names := up(t)
	w.data[names[0]], w.away[names[1]] = true, true
	w.resize(0)
	w.turn(5)
	require.Equal(t, names, w.names())
	require.Contains(t, w.pool().Status.Message, "can't remove clusters with data on them")
	require.Contains(t, w.pool().Status.Message, names[0]+" (team/pg-1)")
	require.Contains(t, w.pool().Status.Message, names[1]+" (can't tell: no answer)")
	require.Equal(t, 2, w.where(), "Applications stay too")

	// Somebody says that this one may go.
	sc := w.spoke(names[0])
	metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationDeleteData, "true")
	require.NoError(t, w.Update(context.Background(), sc))
	w.turn(12)
	require.Equal(t, names[1:], w.names())

	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.DeleteData = true })
	w.turn(12)
	require.Empty(t, w.names())
}

// A changed template replaces none that has data.
func TestAMemberWithDataIsNotReplaced(t *testing.T) {
	w, names := up(t)
	w.data[names[0]], w.data[names[1]] = true, true
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Template.Labels = map[string]string{"new": "true"} })
	w.turn(30)
	require.Subset(t, w.names(), names)
	require.Contains(t, w.pool().Status.Message, "can't remove clusters with data on them")
}

// Data that turns up once there is another for its member keeps that one, and no other.
func TestAMemberWithDataHoldsUpNoOther(t *testing.T) {
	w := growing(t, strategy("1", "0"))
	was := names(w.spokes())
	require.Len(t, was, 2)
	w.data = map[string]bool{was[0]: true}
	for _, n := range was {
		w.wants(n, func(in *v1beta1.SpokeClusterRollout) { in.Replace = true })
		w.turn(20)
	}
	require.Contains(t, w.names(), was[0])
	require.NotContains(t, w.names(), was[1])
	require.Contains(t, w.pool().Status.Message, was[0]+" (team/pg-1)")
}

// However a member was marked to go, what is on it stays with it, and so do Applications.
func TestAMemberThatIsToGoStaysWithItsData(t *testing.T) {
	for name, going := range map[string]func(w *world, sc *v1beta1.SpokeCluster){
		"marked": func(w *world, sc *v1beta1.SpokeCluster) {
			metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationPoolMemberLeaving, "2026-12-28T00:00:00Z")
			require.NoError(w, w.Update(context.Background(), sc))
		},
		"with the pool": func(w *world, _ *v1beta1.SpokeCluster) {
			require.NoError(w, w.Client.Delete(context.Background(), w.pool()))
		},
	} {
		t.Run(name, func(t *testing.T) {
			w, names := up(t)
			w.data[names[0]] = true
			going(w, w.spoke(names[0]))
			w.turn(15)
			sc := w.spoke(names[0])
			require.Nil(t, sc.DeletionTimestamp)
			require.Equal(t, "web", sc.Labels["pool"], "it is still open to them")
			i := slices.IndexFunc(w.pool().Status.Members, func(m v1beta1.ClusterPoolMember) bool { return m.Name == names[0] })
			require.Contains(t, w.pool().Status.Members[i].Message, "waiting, data would be lost: team/pg-1")

			w.data = nil
			w.turn(15)
			require.NotContains(t, w.names(), names[0])
		})
	}
}

// Data that turns up while Applications leave a member keeps it as well.
func TestDataThatTurnsUpLate(t *testing.T) {
	w, names := up(t)
	w.stay = true
	w.resize(1)
	w.turn(3)
	i := slices.IndexFunc(w.spokes(), func(sc v1beta1.SpokeCluster) bool { return sc.Annotations[v1beta1.AnnotationPoolMemberLeaving] != "" })
	require.GreaterOrEqual(t, i, 0)
	name := w.spokes()[i].Name
	w.data[name], w.stay = true, false
	w.turn(12)
	require.Equal(t, names, w.names())
	require.Nil(t, w.spoke(name).DeletionTimestamp)
}
