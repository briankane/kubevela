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
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// vpc is a stand-in for one, which tells what it was made of.
func vpc(cidr string) v1beta1.SharedPlaneSpec {
	return v1beta1.SharedPlaneSpec{
		Components: []common.ApplicationComponent{cm("net", `{"name":"$(context.infrastructure.name)","data":{"id":"vpc-$(context.infrastructure.labels.region)","cidr":"`+cidr+`"}}`)},
		Outputs: []v1beta1.ClusterPlaneOutput{{Name: "vpcId", ValueFrom: v1beta1.ClusterPlaneOutputFrom{Component: "net", FieldPath: "data.id"}},
			{Name: "cidr", ValueFrom: v1beta1.ClusterPlaneOutputFrom{Component: "net", FieldPath: "data.cidr"}}}}
}

func (e *env) shared(name string, change func(si *v1beta1.SharedInfrastructure)) *v1beta1.SharedInfrastructure {
	si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name, Labels: map[string]string{"region": "eu"}},
		Spec: v1beta1.SharedInfrastructureSpec{Plane: vpc("10.0.0.0/16")}}
	si.Spec.Plane.Namespace = e.ns
	if change != nil {
		change(si)
	}
	return si
}

func (e *env) reshare(name string, change func(si *v1beta1.SharedInfrastructure)) {
	e.Helper()
	si := e.si(name)
	change(si)
	require.NoError(e, e.Update(context.Background(), si))
}

func (e *env) onHub() *env {
	e.hub = &Reconciler{Shared: true, Client: e.Client, Deliverer: deployer(e.Client)}
	return e
}

func (e *env) si(name string) *v1beta1.SharedInfrastructure {
	e.Helper()
	si := &v1beta1.SharedInfrastructure{}
	err := e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: name}, si)
	if apierrors.IsNotFound(err) {
		return nil
	}
	require.NoError(e, err)
	return si
}

// settle runs both controllers until they have had time to settle.
func (e *env) settle(names ...string) {
	e.Helper()
	for range 4 {
		e.pass()
		for _, name := range names {
			_, err := e.hub.Reconcile(context.Background(), reconcile.Request{NamespacedName: client.ObjectKey{Namespace: e.ns, Name: name}})
			require.NoError(e, err)
		}
		var list corev1.ConfigMapList
		require.NoError(e, e.List(context.Background(), &list, client.InNamespace(e.ns)))
		for i := range list.Items {
			if c := &list.Items[i]; controllerutil.RemoveFinalizer(c, metav1.FinalizerDeleteDependents) {
				require.NoError(e, admin.Update(context.Background(), c))
			}
		}
	}
}

func sharing(as, name string) map[string]v1beta1.SharedInfrastructureReference {
	return map[string]v1beta1.SharedInfrastructureReference{as: {Name: name}}
}

// uses has the test's cluster share name, and follow a blueprint that gives its plane the ID of it.
func (e *env) uses(name string) *v1beta1.ClusterBlueprint {
	e.Helper()
	app := in("app", "")
	app.Properties = raw(`{"vpc":"$(context.shared.network.vpcId)"}`)
	bp := e.blueprint("1.0.0", app)
	e.create(e.plane("app", "1.0.0", "vpc: string, cidr: *\"\" | string", cm("web", `{"data":{"vpc":"$(parameter.vpc)","cidr":"$(parameter.cidr)"}}`)), bp)
	e.change(func(sc *v1beta1.SpokeCluster) {
		sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "std"}
		if name != "" {
			sc.Spec.Shared = sharing("network", name)
		}
	})
	return bp
}

func TestSharedInfrastructure(t *testing.T) {
	e := start(t).onHub()
	e.uses("eu-net")
	e.settle()
	require.Nil(t, e.cm("web"))
	require.Equal(t, "waiting to receive std-v1.0.0: shared.network: there is no SharedInfrastructure eu-net", e.spoke().Status.Health.Message)

	e.create(e.shared("eu-net", nil))
	e.settle("eu-net")
	si := e.si("eu-net")
	require.Equal(t, v1beta1.SpokeHealthy, si.Status.Health.Status, si.Status.Health.Message)
	require.Equal(t, v1beta1.SpokePlaneHealthy, si.Status.Phase)
	require.Equal(t, map[string]string{"vpcId": "vpc-eu", "cidr": "10.0.0.0/16"}, si.Status.Outputs)
	require.Equal(t, "vpc-eu", e.cm("web").Data["vpc"], "the cluster reads it once it is there")
	require.Equal(t, []v1beta1.SharedInfrastructureUse{{Name: "network", Infrastructure: "eu-net", Ready: true, Outputs: si.Status.Outputs}}, e.spoke().Status.Shared)

	// The cluster's own properties go over the blueprint's, and may read it too.
	e.change(func(sc *v1beta1.SpokeCluster) {
		sc.Spec.Properties = raw(`{"app":{"cidr":"$(context.shared.network.cidr) of $(context.cluster.name)"}}`)
	})
	e.settle("eu-net")
	require.Equal(t, map[string]string{"vpc": "vpc-eu", "cidr": "10.0.0.0/16 of " + e.ns}, e.cm("web").Data)

	// An edit is applied at once, and what reads it follows.
	e.reshare("eu-net", func(si *v1beta1.SharedInfrastructure) { si.Spec.Plane.Components = vpc("10.9.0.0/16").Components })
	e.settle("eu-net")
	require.Equal(t, "10.9.0.0/16", e.cm("eu-net").Data["cidr"])
	require.Equal(t, "10.9.0.0/16 of "+e.ns, e.cm("web").Data["cidr"])
}

func TestAClusterOutlastsWhatItShares(t *testing.T) {
	e := start(t).onHub()
	e.uses("eu-net")
	e.create(e.shared("eu-net", nil))
	e.settle("eu-net")
	require.NotNil(t, e.cm("web"))
	e.reshare("eu-net", func(si *v1beta1.SharedInfrastructure) {
		si.Spec.Plane.Components = append(si.Spec.Plane.Components, cm("late", slow))
	})
	e.settle("eu-net")
	require.NotEqual(t, v1beta1.SpokeHealthy, e.si("eu-net").Status.Health.Status)
	require.True(t, e.spoke().Status.Shared[0].Ready)
	require.Contains(t, e.spoke().Status.Shared[0].Message, "eu-net is not healthy")
	require.Equal(t, v1beta1.SpokeHealthy, e.spoke().Status.Health.Status, e.spoke().Status.Health.Message)
	require.Equal(t, "vpc-eu", e.cm("web").Data["vpc"])
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.Properties = raw(`{"app":{"cidr":"changed"}}`) })
	e.settle("eu-net")
	require.Equal(t, "changed", e.cm("web").Data["cidr"], "with the values that it had")
}

func TestSharedInfrastructureInUseStays(t *testing.T) {
	e := start(t).onHub()
	e.uses("eu-net")
	e.create(e.shared("eu-net", nil))
	e.settle("eu-net")
	require.NoError(t, e.Delete(context.Background(), e.si("eu-net")))
	e.settle("eu-net")
	require.NotNil(t, e.si("eu-net"))
	require.Contains(t, e.si("eu-net").Status.Health.Message, "deletion blocked: used by "+e.ns)
	require.NotNil(t, e.cm("eu-net"))
	require.Equal(t, "vpc-eu", e.cm("web").Data["vpc"])
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef, sc.Spec.Shared = nil, nil })
	e.settle("eu-net")
	require.Empty(t, e.spoke().Status.Shared)
	require.Nil(t, e.si("eu-net"))
	require.Nil(t, e.cm("eu-net"), "what it made goes with it")
}

func TestSharedInfrastructureIsLeftBehind(t *testing.T) {
	e := start(t).onHub()
	e.create(e.shared("eu-net", func(si *v1beta1.SharedInfrastructure) { si.Spec.DeletionPolicy = v1beta1.SharedDeletionPolicyOrphan }))
	e.settle("eu-net")
	require.NotNil(t, e.cm("eu-net"))
	require.NoError(t, e.Delete(context.Background(), e.si("eu-net")))
	e.settle("eu-net")
	require.Nil(t, e.si("eu-net"))
	require.NotNil(t, e.cm("eu-net"))
}

func TestSharedInfrastructureOfAnother(t *testing.T) {
	e := start(t).onHub()
	e.create(e.shared("gateway", func(si *v1beta1.SharedInfrastructure) {
		si.Spec.Shared = sharing("network", "eu-net")
		si.Spec.Plane = v1beta1.SharedPlaneSpec{Namespace: e.ns, Components: []common.ApplicationComponent{cm("gateway", `{"data":{"in":"$(context.shared.network.vpcId)"}}`)}}
	}))
	e.settle("gateway")
	require.Nil(t, e.cm("gateway"))
	require.Equal(t, "waiting: shared.network: there is no SharedInfrastructure eu-net", e.si("gateway").Status.Health.Message)
	e.create(e.shared("eu-net", nil))
	e.settle("eu-net", "gateway")
	require.Equal(t, "vpc-eu", e.cm("gateway").Data["in"])
	require.NoError(t, e.Delete(context.Background(), e.si("eu-net")))
	e.settle("eu-net", "gateway")
	require.Contains(t, e.si("eu-net").Status.Health.Message, "used by gateway")
}

// Both make the Namespace-like object common, and each something of its own.
func TestSharedInfrastructureThatMakesTheSame(t *testing.T) {
	e := start(t).onHub()
	both := func(mode string) func(si *v1beta1.SharedInfrastructure) {
		return func(si *v1beta1.SharedInfrastructure) {
			si.Spec.Plane.Components = []common.ApplicationComponent{cm("net", `{"name":"$(context.infrastructure.name)"}`), cm("common", `{"data":{"mode":"`+mode+`"}}`)}
			si.Spec.Plane.Outputs = nil
		}
	}
	e.create(e.shared("one", both("a")))
	e.settle("one")
	e.create(e.shared("two", both("a")), e.shared("three", both("b")))
	e.settle("two", "three", "one")
	for _, name := range []string{"one", "two"} {
		require.Equal(t, v1beta1.SpokeHealthy, e.si(name).Status.Health.Status, "%s: %s", name, e.si(name).Status.Health.Message)
	}
	require.NotEqual(t, v1beta1.SpokeHealthy, e.si("three").Status.Health.Status)
	require.Contains(t, e.si("three").Status.Health.Message, "ConfigMap "+e.ns+"/common is shared with "+e.ns+"/one-plane, which wants it otherwise: data.mode")
	require.Equal(t, "a", e.cm("common").Data["mode"])

	// Whoever is left has it.
	require.NoError(t, e.Delete(context.Background(), e.si("one")))
	e.settle("one", "two")
	require.Nil(t, e.si("one"))
	require.Nil(t, e.cm("one"))
	require.NotNil(t, e.cm("common"))
	require.Equal(t, v1beta1.SpokeHealthy, e.si("two").Status.Health.Status, e.si("two").Status.Health.Message)

	// It is put right by an edit to either.
	e.reshare("two", both("b"))
	e.settle("two", "three")
	require.Equal(t, "b", e.cm("common").Data["mode"])
	require.Equal(t, v1beta1.SpokeHealthy, e.si("three").Status.Health.Status, e.si("three").Status.Health.Message)
	for _, name := range []string{"two", "three"} {
		require.NoError(t, e.Delete(context.Background(), e.si(name)))
	}
	e.settle("two", "three")
	require.Nil(t, e.cm("common"), "the last one takes it along")
}

func TestSharedInfrastructureThatCannotBeSetUp(t *testing.T) {
	for name, tc := range map[string]struct{ reads, says string }{
		"parameter": {"$(parameter.cidr)", "parameter"},
		"cluster":   {"$(context.cluster.name)", "cluster"},
		"unshared":  {"$(context.shared.dns.zoneId)", "spec.plane: $(context.shared.dns) is read, and spec.shared does not have dns"},
	} {
		t.Run(name, func(t *testing.T) {
			e := start(t).onHub()
			e.create(e.shared("eu-net", func(si *v1beta1.SharedInfrastructure) {
				si.Spec.Plane = v1beta1.SharedPlaneSpec{Namespace: e.ns, Components: []common.ApplicationComponent{cm("net", `{"data":{"x":"`+tc.reads+`"}}`)}}
			}))
			e.settle("eu-net")
			require.Contains(t, e.si("eu-net").Status.Health.Message, tc.says)
			require.NotEqual(t, v1beta1.SpokeHealthy, e.si("eu-net").Status.Health.Status)
			require.Nil(t, e.cm("net"))
		})
	}
}

// A blueprint reads what each cluster shares by the name it has there.
func TestABlueprintThatReadsWhatIsNotShared(t *testing.T) {
	e := start(t).onHub()
	e.uses("")
	e.settle()
	require.Nil(t, e.cm("web"))
	require.Equal(t, v1beta1.SpokeDegraded, e.spoke().Status.Health.Status)
	require.Equal(t, "std-v1.0.0: $(context.shared.network) is read, and spec.shared does not have network", e.spoke().Status.Health.Message)
	e.create(e.shared("us-net", func(si *v1beta1.SharedInfrastructure) { si.Labels["region"] = "us" }))
	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.Shared = sharing("network", "us-net") })
	e.settle("us-net")
	require.Equal(t, "vpc-us", e.cm("web").Data["vpc"])
}

func TestWhoMayReadWhatIsShared(t *testing.T) {
	require.NoError(t, readsShared(v1beta1.ClusterPlaneSpec{Components: []common.ApplicationComponent{cm("web", `{"data":{"x":"$(parameter.vpc)"}}`)}}))
	require.EqualError(t, readsShared(v1beta1.ClusterPlaneSpec{Components: []common.ApplicationComponent{cm("web", `{"data":{"x":"$(context.shared.network.vpcId)"}}`)}}),
		"a plane can't read $(context.shared.network): give it a parameter, for the blueprint or the cluster to set")
	for reads, ok := range map[string]bool{"$(context.shared.network.vpcId)": true, "$(context.cluster.labels.region)": true, "plain": true,
		"$(context.requires.net.planes.vpc.id)": false, "$(context.shared.network)": false, "$(context.planes.a.b)": false, "$(parameter.x)": false} {
		p := in("app", "")
		p.Properties = raw(`{"x":"` + reads + `"}`)
		err := propertiesProblem(v1beta1.ClusterBlueprintSpec{Planes: []v1beta1.ClusterBlueprintPlane{p}})
		require.Equal(t, ok, err == nil, "%s: %v", reads, err)
	}
}
