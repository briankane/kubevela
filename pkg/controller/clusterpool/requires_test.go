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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// inNetwork has the pool's blueprint require a network of the same region, and its template read that network's ID.
func inNetwork(t *testing.T) *world {
	t.Helper()
	w := newWorld(t, func(p *v1beta1.ClusterPool) {
		p.Spec.Template.Components[0].Properties = &runtime.RawExtension{Raw: []byte(`{"version":"$(context.requires.net.planes.vpc.id)"}`)}
	})
	rev := &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "standard-v1.0.0"}, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "1.0.0", Hash: "x"}}
	rev.Spec.Blueprint.Requires = []v1beta1.ClusterBlueprintRequirement{{Name: "net", Blueprint: "network", Version: "^1.0", SameLabels: []string{"region"}}}
	require.NoError(t, w.Create(context.Background(), rev))
	return w
}

// network sets the network name of region up, or changes it, to give id. It is healthy unless id is "".
func (w *world) network(name, region, id string) {
	w.Helper()
	ctx := context.Background()
	si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name, Labels: map[string]string{"region": region}},
		Spec: v1beta1.SharedInfrastructureSpec{BlueprintRef: v1beta1.BlueprintReference{Name: "network"}}}
	if err := w.Get(ctx, client.ObjectKeyFromObject(si), si); err != nil {
		require.NoError(w, w.Create(ctx, si))
	}
	si.Status.DispatchedRevision, si.Status.Health = "network-v1.0.0", &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing}
	if id != "" {
		si.Status.Health.Status = v1beta1.SpokeHealthy
		si.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "vpc", Revision: "vpc-v1.0.0", Phase: v1beta1.SpokePlaneHealthy, Outputs: map[string]string{"id": id}}}
	}
	require.NoError(w, w.Status().Update(ctx, si))
}

// needing are those who keep the network name from being deleted.
func (w *world) needing(name string) string {
	w.Helper()
	si := &v1beta1.SharedInfrastructure{}
	require.NoError(w, w.Get(context.Background(), client.ObjectKey{Namespace: "infra", Name: name}, si))
	fleet, err := clusterrequires.Load(context.Background(), w.Client, "infra")
	require.NoError(w, err)
	return clusterrequires.Says(fleet.Broken(clusterrequires.Shared(si), "", ""))
}

func TestMembersAreMadeOnceWhatTheyRequireIsThere(t *testing.T) {
	w := inNetwork(t)
	w.turn(2)
	require.Equal(t, "2 wanted, 0 there, 0 ready", w.counts())
	require.Equal(t, "waiting to create clusters: it requires net: nothing follows network with region=eu", w.pool().Status.Message)
	w.network("vpc-us", "us", "vpc-9")
	w.network("vpc-eu", "eu", "")
	w.turn(2)
	require.Equal(t, "waiting to create clusters: it requires net: vpc-eu is not healthy", w.pool().Status.Message)
	require.Empty(t, w.events)
	w.network("vpc-eu", "eu", "vpc-1")
	w.watch(20, w.updated(2))
	require.Equal(t, []string{"vpc-1", "vpc-1"}, w.versions())
	require.Equal(t, []string{"vpc-eu"}, w.pool().Status.Members[0].Requires)
	require.True(t, w.pool().Status.Requirements[0].Met)
	require.Contains(t, w.needing("vpc-eu"), "pool web requires network ^1.0")
	require.Empty(t, w.needing("vpc-us"))
}

func TestAPoolWithNoMembersKeepsWhatItRequires(t *testing.T) {
	w := inNetwork(t)
	w.network("vpc", "eu", "vpc-1")
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(0)) })
	w.turn(2)
	require.Equal(t, "pool web requires network ^1.0", w.needing("vpc"))
	require.NoError(t, w.Client.Delete(context.Background(), w.pool()))
	w.turn(1)
	require.Empty(t, w.needing("vpc"))
}

func TestMembersStayWhileWhatTheyRequireIsDown(t *testing.T) {
	w := inNetwork(t)
	w.network("vpc", "eu", "vpc-1")
	w.watch(20, w.updated(2))
	was := names(w.spokes())
	w.network("vpc", "eu", "")
	w.edit(func(p *v1beta1.ClusterPool) {
		p.Spec.Replicas = ptr.To(int32(3))
		p.Spec.Template.Components[0].Name = "changed"
	})
	w.turn(6)
	require.Equal(t, was, names(w.spokes()), "none can be made for one that goes")
	require.Equal(t, int32(2), w.pool().Status.OutdatedReplicas)
	require.Equal(t, "waiting to create clusters: it requires net: vpc is not healthy", w.pool().Status.Message)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(12)
	require.Len(t, w.spokes(), 1, "fewer are always possible")
	w.network("vpc", "eu", "vpc-1")
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(2)) })
	w.watch(60, w.updated(2))
	require.NotContains(t, names(w.spokes()), was[0])
	require.NotContains(t, names(w.spokes()), was[1])
}

func TestAChangedValueReplacesMembers(t *testing.T) {
	w := inNetwork(t)
	w.network("vpc", "eu", "vpc-1")
	w.watch(20, w.updated(2))
	was := names(w.spokes())
	w.edit(func(p *v1beta1.ClusterPool) {
		p.Spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{Type: v1beta1.PoolOnDelete}
	})
	w.network("vpc", "eu", "vpc-2")
	w.turn(4)
	require.Equal(t, was, names(w.spokes()))
	require.Equal(t, []string{"vpc-1", "vpc-1"}, w.versions(), "a member keeps what it was made with")
	require.Equal(t, int32(2), w.pool().Status.OutdatedReplicas)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.UpdateStrategy = nil })
	_, fewest := w.watch(60, w.updated(2))
	require.Equal(t, 2, fewest)
	require.Equal(t, []string{"vpc-2", "vpc-2"}, w.versions())
}

func TestAPoolMovesToAnotherNetwork(t *testing.T) {
	w := inNetwork(t)
	w.network("blue", "eu", "vpc-1")
	w.network("green", "eu2", "vpc-2")
	w.watch(20, w.updated(2))
	was := names(w.spokes())
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Template.Labels = map[string]string{"region": "eu2"} })
	seen := false
	w.watch(80, func() bool {
		s := w.pool().Status
		for _, m := range s.Members {
			if m.Name != was[0] && m.Name != was[1] {
				continue
			}
			require.Contains(t, w.needing("blue"), m.Name+" requires network", "until nothing is left of it")
			seen = seen || m.Phase == v1beta1.PoolMemberLeaving && !strings.Contains(strings.Join(names(w.spokes()), " "), m.Name)
		}
		return w.updated(2)()
	})
	require.True(t, seen, "a member with no SpokeCluster was seen")
	require.Empty(t, w.needing("blue"))
	require.Contains(t, w.needing("green"), "pool web requires network ^1.0")
	require.Equal(t, []string{"vpc-2", "vpc-2"}, w.versions())
}

func TestAnAmbiguousNetworkCanGo(t *testing.T) {
	w := inNetwork(t)
	w.network("one", "eu", "vpc-1")
	w.network("two", "eu", "vpc-2")
	w.turn(2)
	require.Contains(t, w.pool().Status.Message, "one, two all match, and it has to be one")
	require.Empty(t, w.needing("two"), "or nobody could put it right")
}

func TestATemplateThatReadsWhatIsNotThere(t *testing.T) {
	for reads, says := range map[string]string{
		"$(context.requires.dns.planes.vpc.id)":  "the blueprint has no requirement dns",
		"$(context.requires.net.planes.vpc.arn)": "$(context.requires.net.planes.vpc.arn) has no value yet",
		"$(context.requires.net.name)":           "a requirement has cluster, and planes.<plane>.<output>",
	} {
		w := inNetwork(t)
		w.network("vpc", "eu", "vpc-1")
		w.edit(func(p *v1beta1.ClusterPool) {
			p.Spec.Template.Components[0].Properties = &runtime.RawExtension{Raw: []byte(`{"version":"` + reads + `"}`)}
		})
		w.turn(2)
		require.Contains(t, w.pool().Status.Message, says)
		require.Empty(t, w.events)
	}
}
