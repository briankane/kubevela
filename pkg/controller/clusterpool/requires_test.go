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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// inNetwork has the members of the pool made in the network vpc.
func inNetwork(t *testing.T) *world {
	t.Helper()
	return newWorld(t, func(p *v1beta1.ClusterPool) {
		p.Spec.Template.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"cluster":{"vpc":"$(context.shared.network.id)","of":"$(context.pool.name)-$(context.cluster.index)","n":3}}`)}
		p.Spec.Template.Spec.Shared = sharing("vpc")
	})
}

func sharing(name string) map[string]v1beta1.SharedInfrastructureReference {
	return map[string]v1beta1.SharedInfrastructureReference{"network": {Name: name}}
}

// blueprint has the one that the pool follows be as change makes it.
func (w *world) blueprint(change func(b *v1beta1.ClusterBlueprintSpec)) {
	w.Helper()
	rev := &v1beta1.ClusterBlueprintRevision{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "standard-v1.0.0"}, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "1.0.0", Hash: "x"}}
	change(&rev.Spec.Blueprint)
	require.NoError(w, w.Create(context.Background(), rev))
}

// network sets the network name up, or changes it, to give id. It is healthy unless id is "".
func (w *world) network(name, id string) {
	w.Helper()
	ctx := context.Background()
	si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name}}
	if err := w.Get(ctx, client.ObjectKeyFromObject(si), si); err != nil {
		require.NoError(w, w.Create(ctx, si))
	}
	si.Status.Health = &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeProgressing}
	if id != "" {
		si.Status.Health.Status = v1beta1.SpokeHealthy
		si.Status.Phase, si.Status.Outputs = v1beta1.SpokePlaneHealthy, map[string]string{"id": id}
	}
	require.NoError(w, w.Status().Update(ctx, si))
}

func (w *world) fleet() clusterrequires.Fleet {
	w.Helper()
	fleet, err := clusterrequires.Load(context.Background(), w.Client, "infra")
	require.NoError(w, err)
	return fleet
}

func TestMembersAreMadeOnceWhatTheyShareIsThere(t *testing.T) {
	w := inNetwork(t)
	w.turn(2)
	require.Equal(t, "2 wanted, 0 there, 0 ready", w.counts())
	require.Equal(t, "waiting to create clusters: shared.network: there is no SharedInfrastructure vpc", w.pool().Status.Message)
	w.network("vpc", "")
	w.turn(2)
	require.Equal(t, "waiting to create clusters: shared.network: vpc is not healthy", w.pool().Status.Message)
	require.Empty(t, w.events)
	w.network("vpc", "vpc-1")
	w.watch(20, w.updated(2))
	require.Equal(t, sharing("vpc"), w.spokes()[0].Spec.Shared, "and each member uses it itself")
	require.Contains(t, w.fleet().UsedBy("vpc"), "pool web")
	require.Len(t, w.fleet().UsedBy("vpc"), 3)
}

func TestAPoolWithNoMembersKeepsWhatItShares(t *testing.T) {
	w := inNetwork(t)
	w.network("vpc", "vpc-1")
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(0)) })
	w.turn(2)
	require.Equal(t, []string{"pool web"}, w.fleet().UsedBy("vpc"))
	require.NoError(t, w.Client.Delete(context.Background(), w.pool()))
	w.turn(1)
	require.Empty(t, w.fleet().UsedBy("vpc"))
}

func TestMembersStayWhileWhatTheyShareIsDown(t *testing.T) {
	w := inNetwork(t)
	w.network("vpc", "vpc-1")
	w.watch(20, w.updated(2))
	was := names(w.spokes())
	w.network("vpc", "")
	w.edit(func(p *v1beta1.ClusterPool) {
		p.Spec.Replicas = ptr.To(int32(3))
		p.Spec.Template.Labels["changed"] = "yes"
	})
	w.turn(6)
	require.Equal(t, was, names(w.spokes()), "none can be made for one that goes")
	require.Equal(t, int32(2), w.pool().Status.OutdatedReplicas)
	require.Equal(t, "waiting to create clusters: shared.network: vpc is not healthy", w.pool().Status.Message)
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(1)) })
	w.turn(12)
	require.Len(t, w.spokes(), 1, "fewer are always possible")
	w.network("vpc", "vpc-1")
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Replicas = ptr.To(int32(2)) })
	w.watch(60, w.updated(2))
	require.NotContains(t, names(w.spokes()), was[0])
	require.NotContains(t, names(w.spokes()), was[1])
}

// What a member reads of what it shares, it follows itself.
func TestAChangedValueIsTheMembersToFollow(t *testing.T) {
	w := inNetwork(t)
	w.network("vpc", "vpc-1")
	w.watch(20, w.updated(2))
	was := names(w.spokes())
	for _, sc := range w.spokes() {
		require.JSONEq(t, fmt.Sprintf(`{"cluster":{"vpc":"$(context.shared.network.id)","of":"web-%s","n":3}}`, sc.Labels[v1beta1.LabelClusterPoolIndex]), string(sc.Spec.Properties.Raw))
	}
	w.network("vpc", "vpc-2")
	w.turn(6)
	require.Equal(t, was, names(w.spokes()))
	require.Zero(t, w.pool().Status.OutdatedReplicas)
}

func TestAPoolMovesToAnotherNetwork(t *testing.T) {
	w := inNetwork(t)
	w.network("vpc", "vpc-1")
	w.network("green", "vpc-2")
	w.watch(20, w.updated(2))
	was := names(w.spokes())
	w.edit(func(p *v1beta1.ClusterPool) { p.Spec.Template.Spec.Shared = sharing("green") })
	w.watch(80, func() bool {
		for _, m := range w.pool().Status.Members {
			if (m.Name == was[0] || m.Name == was[1]) && w.joined(m.Name) {
				require.Contains(t, w.fleet().UsedBy("vpc"), m.Name, "until nothing is left of it")
			}
		}
		return w.updated(2)()
	})
	require.Empty(t, w.fleet().UsedBy("vpc"))
	require.Contains(t, w.fleet().UsedBy("green"), "pool web")
	for _, sc := range w.spokes() {
		require.Equal(t, sharing("green"), sc.Spec.Shared)
	}
}

func TestATemplateThatReadsWhatIsNotShared(t *testing.T) {
	for name, tc := range map[string]struct{ properties, credential, says string }{
		"properties":        {"$(context.shared.dns.id)", "x", "the template: $(context.shared.dns) is read, and spec.shared does not have dns"},
		"credential":        {"x", "$(context.shared.dns.id)", "the template: $(context.shared.dns) is read, and spec.shared does not have dns"},
		"both in one value": {"$(context.shared.network.id)-$(context.pool.name)", "x", "only the name and labels of the cluster can be read, not context.pool.name"},
		"another root":      {"x", "$(source.x.y)", "an expression reads source"},
		"a component":       {"$(component.cluster.output.data.host)", "x", "an expression reads component"},
	} {
		t.Run(name, func(t *testing.T) {
			w := inNetwork(t)
			w.network("vpc", "vpc-1")
			w.edit(func(p *v1beta1.ClusterPool) {
				p.Spec.Template.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"app":{"x":"` + tc.properties + `"}}`)}
				p.Spec.Template.Spec.Credential.CredentialProvider.Config = &runtime.RawExtension{Raw: []byte(`{"x":"` + tc.credential + `"}`)}
			})
			w.turn(2)
			require.Contains(t, w.pool().Status.Message, tc.says)
			require.Empty(t, w.events)
		})
	}
	w := inNetwork(t)
	w.network("vpc", "vpc-1")
	w.blueprint(func(b *v1beta1.ClusterBlueprintSpec) {
		b.Planes = []v1beta1.ClusterBlueprintPlane{{Name: "app", Properties: &runtime.RawExtension{Raw: []byte(`{"zone":"$(context.shared.dns.id)"}`)}}}
	})
	w.turn(2)
	require.Contains(t, w.pool().Status.Message, "standard-v1.0.0: $(context.shared.dns) is read, and spec.shared does not have dns")
	require.Empty(t, w.events)
}

// The blueprint of the pool requires another cluster, that the template reads an output of.
func TestMembersAreMadeOnceTheClusterTheyRequireIsThere(t *testing.T) {
	w := newWorld(t, func(p *v1beta1.ClusterPool) {
		p.Spec.Template.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"cluster":{"version":"$(context.requires.data.planes.pg.host)"}}`)}
	})
	w.blueprint(func(b *v1beta1.ClusterBlueprintSpec) {
		b.Requires = []v1beta1.ClusterBlueprintRequirement{{Name: "data", Blueprint: "data", Version: "^1.0", SameLabels: []string{"region"}}}
	})
	w.turn(2)
	require.Equal(t, "waiting to create clusters: it requires data: nothing follows data with region=eu", w.pool().Status.Message)
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: "data-eu", Labels: map[string]string{"region": "eu"}},
		Spec: v1beta1.SpokeClusterSpec{BlueprintRef: &v1beta1.BlueprintReference{Name: "data"}}}
	require.NoError(t, w.Create(context.Background(), sc))
	w.events = nil
	sc.Status = v1beta1.SpokeClusterStatus{Connection: v1beta1.ConnectionStateConnected, DispatchedRevision: "data-v1.0.0", Health: &v1beta1.SpokeClusterHealth{Status: v1beta1.SpokeHealthy},
		Planes: []v1beta1.SpokeClusterPlane{{Name: "pg", Phase: v1beta1.SpokePlaneHealthy, Outputs: map[string]string{"host": "db.eu"}}}}
	require.NoError(t, w.Status().Update(context.Background(), sc))
	w.turn(2)
	require.True(t, w.pool().Status.Requirements[0].Met)
	require.Empty(t, w.pool().Status.Message)
	require.Equal(t, []string{"db.eu", "db.eu"}, w.versions())
	was := names(w.spokes())
	sc = w.spoke("data-eu")
	sc.Status.Planes[0].Outputs["host"] = "db2.eu"
	require.NoError(t, w.Status().Update(context.Background(), sc))
	w.watch(60, w.updated(2))
	require.Equal(t, []string{"db2.eu", "db2.eu"}, w.versions(), "a member keeps what it was made with")
	require.NotSubset(t, names(w.spokes()), was)

	w.edit(func(p *v1beta1.ClusterPool) {
		p.Spec.Template.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"cluster":{"version":"$(context.requires.dns.planes.vpc.id)"}}`)}
	})
	w.turn(1)
	require.Contains(t, w.pool().Status.Message, "the blueprint has no requirement dns")
}
