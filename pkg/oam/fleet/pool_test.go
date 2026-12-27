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

package fleet

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// making is the pools web, of 2, and stores, of 1 to 3 by use, whose clusters the plane vcluster makes and the plane serve sets
// up. Each reads shared infrastructure, and stores has one cluster on an older template.
func making() []client.Object {
	vcluster, serve := planeVersion("vcluster", "1.0.0"), planeVersion("serve", "1.0.0")
	vcluster.Spec.Plane = v1beta1.ClusterPlaneSpec{Stage: v1beta1.ClusterPlaneProvision, InPlace: &v1beta1.ClusterPlaneInPlace{Parameters: []string{"size"}},
		Components: []common.ApplicationComponent{{Name: "vcluster", Type: "vcluster", Properties: given(`{"cpu":"$(parameter.cpu)"}`)}}}
	ofVcluster := planeAt("vcluster", "1.0.0")
	ofVcluster.Properties = given(`{"zone":"$(context.shared.net.zone)","tier":"a"}`)
	out := []client.Object{vcluster, serve, version("llm", "1.0.0", nil, planeAt("serve", "1.0.0"), ofVcluster),
		&v1beta1.SharedInfrastructure{ObjectMeta: named("vpc-eu"), Spec: v1beta1.SharedInfrastructureSpec{Plane: v1beta1.SharedPlaneSpec{Outputs: []v1beta1.ClusterPlaneOutput{{Name: "zone"}}}},
			Status: v1beta1.SharedInfrastructureStatus{Outputs: map[string]string{"zone": neverShown}}},
		&v1beta1.SharedInfrastructure{ObjectMeta: named("zone-eu")}, &v1beta1.SharedInfrastructure{ObjectMeta: named("spare")}}
	for name, members := range map[string][]string{"web": {"web-a", "web-b"}, "stores": {"stores-a", "stores-b"}} {
		pool := &v1beta1.ClusterPool{ObjectMeta: named(name), Spec: v1beta1.ClusterPoolSpec{Replicas: ptr.To(int32(2)), UpdateStrategy: &v1beta1.ClusterPoolUpdateStrategy{Type: v1beta1.PoolRollingUpdate}}}
		pool.Generation = 1
		pool.Spec.Template.Spec = v1beta1.SpokeClusterSpec{Mode: v1beta1.SpokeClusterModeProvision, BlueprintRef: &v1beta1.BlueprintReference{Name: "llm"},
			Properties: given(`{"vcluster":{"cpu":{"a":1,"b":2},"size":2,"password":"` + neverShown + `"},"serve":{"replicas":1,"domain":"$(context.shared.dns.name)"}}`),
			Shared:     map[string]v1beta1.SharedInfrastructureReference{"net": {Name: "vpc-eu"}, "dns": {Name: "zone-eu"}}}
		pool.Status = v1beta1.ClusterPoolStatus{ObservedGeneration: 1, Replicas: 2, ReadyReplicas: 2, DesiredReplicas: 2}
		if name == "stores" {
			pool.Spec.Replicas, pool.Status.OutdatedReplicas = nil, 1
			pool.Spec.Autoscaling = &v1beta1.ClusterPoolAutoscaling{MinReplicas: 1, MaxReplicas: 3, Metrics: []v1beta1.ClusterPoolMetric{{Type: "Utilization", Resource: "cpu", Target: 60}}}
		}
		for _, m := range members {
			sc := cluster(m, "llm", "llm-v1.0.0")
			sc.Spec = *pool.Spec.Template.Spec.DeepCopy()
			sc.OwnerReferences = []metav1.OwnerReference{{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: PoolKind, Name: name, UID: types.UID(name), Controller: ptr.To(true)}}
			pool.Status.Members = append(pool.Status.Members, v1beta1.ClusterPoolMember{Name: m, Phase: v1beta1.PoolMemberReady, Outdated: m == "stores-b"})
			out = append(out, sc)
		}
		out = append(out, pool)
	}
	return out
}

func TestWhatAChangeToAPoolDoesToItsClusters(t *testing.T) {
	auto := func(least, most int32) func(*v1beta1.ClusterPoolSpec) {
		return func(s *v1beta1.ClusterPoolSpec) {
			s.Replicas = nil
			s.Autoscaling = &v1beta1.ClusterPoolAutoscaling{MinReplicas: least, MaxReplicas: most, Metrics: []v1beta1.ClusterPoolMetric{{Type: "Utilization", Resource: "cpu", Target: 60}}}
		}
	}
	fixed := func(n int32) func(*v1beta1.ClusterPoolSpec) {
		return func(s *v1beta1.ClusterPoolSpec) { s.Autoscaling, s.Replicas = nil, ptr.To(n) }
	}
	properties := func(v string) func(*v1beta1.ClusterPoolSpec) {
		return func(s *v1beta1.ClusterPoolSpec) { s.Template.Spec.Properties = given(v) }
	}
	shared := func(net, dns string) func(*v1beta1.ClusterPoolSpec) {
		return func(s *v1beta1.ClusterPoolSpec) {
			s.Template.Spec.Shared = map[string]v1beta1.SharedInfrastructureReference{"net": {Name: net}, "dns": {Name: dns}}
		}
	}
	waiting := func(p *v1beta1.ClusterPool) { p.Spec.UpdateStrategy.Type = v1beta1.PoolOnDelete }
	noLonger := func(s *v1beta1.ClusterPoolSpec) { s.UpdateStrategy = nil }
	both, one := []string{"web-a", "web-b"}, []string{"stores-b"}
	for name, tc := range map[string]struct {
		pool   string
		was    func(*v1beta1.ClusterPool)
		change func(*v1beta1.ClusterPoolSpec)
		want   PoolEffect
	}{
		"nothing":                          {pool: "web", change: func(*v1beta1.ClusterPoolSpec) {}},
		"more":                             {pool: "web", change: fixed(3)},
		"fewer":                            {pool: "web", change: fixed(1), want: PoolEffect{Deletes: true, Fewer: 1}},
		"none":                             {pool: "web", change: fixed(0), want: PoolEffect{Deletes: true, Fewer: 2}},
		"higher bounds":                    {pool: "stores", change: auto(2, 5)},
		"a lower most":                     {pool: "stores", change: auto(1, 1), want: PoolEffect{Deletes: true, Fewer: 1}},
		"a lower most that they are under": {pool: "stores", change: auto(1, 2), want: PoolEffect{Deletes: true}},
		"a lower fewest":                   {pool: "stores", was: func(p *v1beta1.ClusterPool) { p.Spec.Autoscaling.MinReplicas = 2 }, change: auto(1, 5), want: PoolEffect{Deletes: true}},
		"by use from as many":              {pool: "web", change: auto(2, 5)},
		"by use from fewer":                {pool: "web", change: auto(1, 5), want: PoolEffect{Deletes: true}},
		"fixed at what there should be":    {pool: "stores", change: fixed(2)},
		"fixed at less":                    {pool: "stores", change: fixed(1), want: PoolEffect{Deletes: true, Fewer: 1}},
		"a name prefix, for new ones only": {pool: "web", change: func(s *v1beta1.ClusterPoolSpec) { s.Template.NamePrefix = "eu" }},
		"a label": {pool: "web", change: func(s *v1beta1.ClusterPoolSpec) { s.Template.Labels = map[string]string{"region": "eu"} },
			want: PoolEffect{Deletes: true, Replaced: both}},
		"what a Provision plane is given": {pool: "web", change: properties(`{"vcluster":{"cpu":{"a":1,"b":3},"size":2,"password":"` + neverShown + `"},"serve":{"replicas":1}}`),
			want: PoolEffect{Deletes: true, Replaced: both}},
		"what it can change in place":             {pool: "web", change: properties(`{"vcluster":{"cpu":{"a":1,"b":2},"size":4,"password":"` + neverShown + `"},"serve":{"replicas":1}}`)},
		"what a Deploy plane is given":            {pool: "web", change: properties(`{"vcluster":{"cpu":{"a":1,"b":2},"size":2,"password":"` + neverShown + `"},"serve":{"replicas":5}}`)},
		"the same properties the other way round": {pool: "web", change: properties(`{"serve":{"replicas":1},"vcluster":{"password":"` + neverShown + `","size":2,"cpu":{"b":2,"a":1}}}`)},
		"what a Provision plane reads of others":  {pool: "web", change: shared("spare", "zone-eu"), want: PoolEffect{Deletes: true, Replaced: both}},
		"what a Deploy plane reads of others":     {pool: "web", change: shared("vpc-eu", "spare")},
		"another blueprint": {pool: "web", change: func(s *v1beta1.ClusterPoolSpec) { s.Template.Spec.BlueprintRef.Name = "persistence" },
			want: PoolEffect{Deletes: true, Replaced: both}},
		"another blueprint, for those to come": {pool: "web", was: waiting, change: func(s *v1beta1.ClusterPoolSpec) { s.Template.Spec.BlueprintRef.Name = "persistence" },
			want: PoolEffect{Deletes: true, Replaced: both, Kept: true}},
		"to no longer waiting, with old clusters": {pool: "stores", was: waiting, change: noLonger, want: PoolEffect{Deletes: true, Replaced: one}},
		"to no longer waiting, with none":         {pool: "web", was: waiting, change: noLonger},
		"to no longer waiting, before KubeVela counted them": {pool: "web", was: func(p *v1beta1.ClusterPool) { waiting(p); p.Generation = 4 }, change: noLonger,
			want: PoolEffect{Deletes: true, Replaced: both}},
	} {
		t.Run(name, func(t *testing.T) {
			f, err := Load(ctx, hub(nil, making()...), ns)
			require.NoError(t, err)
			pool, err := f.FindPool(ns, tc.pool)
			require.NoError(t, err)
			if tc.was != nil {
				tc.was(pool)
			}
			next := pool.Spec.DeepCopy()
			tc.change(next)
			require.Equal(t, tc.want, f.EffectOf(pool, next))
		})
	}
}

func TestAPoolIsShown(t *testing.T) {
	f, err := Load(ctx, hub(nil, making()...), "")
	require.NoError(t, err)
	all := f.ShowPools()
	require.Len(t, all, 2)
	require.Equal(t, "stores", all[0].Metadata.Name)
	web := all[1].WithoutOutputs()
	require.Equal(t, "llm-v1.0.0", web.Status.Members[0].Revision)
	require.Equal(t, "1.0.0", web.Blueprint.Version)
	require.Equal(t, []string{"cpu", "password", "size"}, web.Spec.Template.Spec.Properties["vcluster"])
	require.NotContains(t, shown(t, web), neverShown)
	_, err = f.FindPool(ns, "none")
	require.EqualError(t, err, "there is no pool none in namespace platform")
}

func TestSharedInfrastructureIsShownWithWhatUsesIt(t *testing.T) {
	f, err := Load(ctx, hub(nil, making()...), ns)
	require.NoError(t, err)
	all := f.ShowAllShared()
	require.Len(t, all, 3)
	require.Empty(t, all[0].UsedBy, "spare")
	require.Equal(t, v1beta1.SharedDeletionPolicyDelete, all[0].DeletionPolicy)
	users := map[string]bool{}
	for _, u := range all[1].UsedBy {
		users[u.String()] = true
	}
	require.Subset(t, users, map[string]bool{"pool web": true, "pool stores": true})
	require.NotContains(t, shown(t, all[1].Cluster.WithoutOutputs()), neverShown)

	require.Equal(t, []SharedReader{{Pool: "stores", Reads: []string{"zone"}}, {Pool: "web", Reads: []string{"zone"}}}, f.SharedReaders(ns, "vpc-eu"))
	require.Empty(t, f.SharedReaders(ns, "zone-eu"), "only a Deploy plane reads it")
}

func TestWhatPoolsAndSharedInfrastructureAreDeletedUnder(t *testing.T) {
	cli := hub(nil, making()...)
	_, err := Removing(ctx, cli, KindShared, ns, "vpc-eu")
	var used *InUseError
	require.ErrorAs(t, err, &used)
	require.Contains(t, err.Error(), "pool web")
	for of, name := range map[Kind]string{KindShared: "spare", KindPool: "web"} {
		gone, err := Removing(ctx, cli, of, ns, name)
		require.NoError(t, err)
		require.False(t, gone.Keeps())
		require.NoError(t, gone.Remove(ctx, cli))
		_, err = Removing(ctx, cli, of, ns, name)
		require.ErrorContains(t, err, "there is no "+string(of))
	}
}

func TestAPoolAndItsLabelsAreEditedByWhatWasRead(t *testing.T) {
	cli := hub(nil, making()...)
	was := specOf(t, cli, KindPool, "web")
	require.False(t, Versioned(KindPool))
	next := was.Spec.(v1beta1.ClusterPoolSpec)
	next.Replicas = ptr.To(int32(4))
	kept, state, err := SetSpecAndLabels(ctx, cli, KindPool, ns, "web", was.State, next, &map[string]string{"team": "a"})
	require.NoError(t, err)
	require.Equal(t, int32(4), *kept.(v1beta1.ClusterPoolSpec).Replicas)
	require.NotEqual(t, was.State, state)
	is := &v1beta1.ClusterPool{}
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: ns, Name: "web"}, is))
	require.Equal(t, map[string]string{"team": "a"}, is.Labels)
	require.Empty(t, is.Annotations)

	_, err = SetSpec(ctx, cli, KindPool, ns, "web", was.State, next)
	require.Error(t, err, "it was changed since")
	_, _, err = SetSpecAndLabels(ctx, cli, KindPool, ns, "web", state, next, &map[string]string{})
	require.NoError(t, err)

	raw, err := json.Marshal(SpecChanges(was.Spec, next, false))
	require.NoError(t, err)
	require.Contains(t, string(raw), "replicas")
	require.NotContains(t, string(raw), neverShown)
}
