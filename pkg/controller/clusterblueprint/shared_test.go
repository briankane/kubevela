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
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

const vpcProps = `{"data":{"id":"vpc-$(context.infrastructure.labels.region)","cidr":"$(parameter.cidr)","name":"$(context.infrastructure.name)"}}`

// network is the blueprint of a stand-in for a VPC, and the VPC.
func (e *env) network(version string) (*v1beta1.ClusterPlane, *v1beta1.ClusterBlueprint) {
	vpc := e.plane("vpc", version, `cidr: string, size: *1 | int`, cm("net", vpcProps))
	vpc.Spec.Outputs = []v1beta1.ClusterPlaneOutput{{Name: "vpcId", ValueFrom: v1beta1.ClusterPlaneOutputFrom{Component: "net", FieldPath: "data.id"}}}
	bp := e.blueprint(version, in("vpc", ""))
	bp.Name = "network"
	return vpc, bp
}

func (e *env) shared(name string, change func(si *v1beta1.SharedInfrastructure)) *v1beta1.SharedInfrastructure {
	si := &v1beta1.SharedInfrastructure{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: name, Labels: map[string]string{"region": "eu"}},
		Spec: v1beta1.SharedInfrastructureSpec{BlueprintRef: v1beta1.BlueprintReference{Name: "network"}, Values: raw(`{"vpc":{"cidr":"10.0.0.0/16"}}`)}}
	if change != nil {
		change(si)
	}
	return si
}

func (e *env) onHub() *env {
	e.hub = &Reconciler{Shared: true, Client: e.Client, Deliverer: &Applications{Client: e.Client}}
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
		e.applications()
		var list corev1.ConfigMapList
		require.NoError(e, e.List(context.Background(), &list, client.InNamespace(e.ns)))
		for i := range list.Items {
			if c := &list.Items[i]; controllerutil.RemoveFinalizer(c, metav1.FinalizerDeleteDependents) {
				require.NoError(e, admin.Update(context.Background(), c))
			}
		}
	}
}

// uses has the test's cluster follow a blueprint that requires the network of its region.
func (e *env) uses(version string) *v1beta1.ClusterBlueprint {
	e.Helper()
	bp := e.blueprint("1.0.0", in("app", ""))
	bp.Spec.Requires = []v1beta1.ClusterBlueprintRequirement{{Name: "net", Blueprint: "network", Version: version, SameLabels: []string{"region"}}}
	e.create(e.plane("app", "1.0.0", "", cm("web", `{"data":{"vpc":"$(context.requires.net.planes.vpc.vpcId)"}}`)), bp)
	e.follow("")
	return bp
}

func TestSharedInfrastructure(t *testing.T) {
	e := start(t).onHub()
	e.uses("^1.0")
	e.settle()
	require.Nil(t, e.cm("web"))
	require.Contains(t, e.spoke().Status.Health.Message, "it requires net: nothing follows network with region=eu")

	vpc, bp := e.network("1.0.0")
	e.create(vpc, bp, e.shared("eu-net", nil))
	e.settle("eu-net")
	si := e.si("eu-net")
	require.Equal(t, "network-v1.0.0", si.Status.DispatchedRevision)
	require.Equal(t, v1beta1.SpokeHealthy, si.Status.Health.Status, si.Status.Health.Message)
	require.Equal(t, map[string]string{"id": "vpc-eu", "cidr": "10.0.0.0/16", "name": "eu-net"}, e.cm("net").Data)
	require.Equal(t, "vpc-eu", e.cm("web").Data["vpc"], "the cluster reads it once it is there")
	require.Equal(t, v1beta1.SharedInfrastructureKind, e.spoke().Status.Requirements[0].Clusters[0].Kind)

	// A change to its values is applied at once, over the blueprint's.
	si.Spec.Values = raw(`{"vpc":{"cidr":"10.9.0.0/16"}}`)
	require.NoError(t, e.Update(context.Background(), si))
	e.settle("eu-net")
	require.Equal(t, "10.9.0.0/16", e.cm("net").Data["cidr"])

	// It is not to be deleted, or moved out of range, while the cluster requires it.
	e.republish(bp, v1alpha1.AnnotationBlueprintVersion, "2.0.0", func() {})
	e.settle()
	si = e.si("eu-net")
	si.Status.AssignedBlueprint.Revision = "network-v2.0.0"
	require.NoError(t, e.Status().Update(context.Background(), si))
	e.settle("eu-net")
	si = e.si("eu-net")
	require.Equal(t, "network-v1.0.0", si.Status.DispatchedRevision)
	require.Contains(t, si.Status.Health.Message, "requires network ^1.0")
	require.Contains(t, si.Status.Health.Message, "on this SharedInfrastructure overrides this")
	require.NoError(t, e.Delete(context.Background(), si))
	e.settle("eu-net")
	require.NotNil(t, e.si("eu-net"))
	require.Contains(t, e.si("eu-net").Status.Health.Message, "deletion blocked")
	require.NotNil(t, e.cm("net"))

	e.change(func(sc *v1beta1.SpokeCluster) { sc.Spec.BlueprintRef = nil })
	e.settle("eu-net")
	require.Nil(t, e.si("eu-net"))
	require.Nil(t, e.cm("net"), "what it made goes with it")
}

func TestSharedInfrastructureIsLeftBehind(t *testing.T) {
	e := start(t).onHub()
	vpc, bp := e.network("1.0.0")
	e.create(vpc, bp, e.shared("eu-net", func(si *v1beta1.SharedInfrastructure) { si.Spec.DeletionPolicy = v1beta1.SharedDeletionPolicyOrphan }))
	e.settle("eu-net")
	require.NotNil(t, e.cm("net"))
	require.NoError(t, e.Delete(context.Background(), e.si("eu-net")))
	e.settle("eu-net")
	require.Nil(t, e.si("eu-net"))
	require.NotNil(t, e.cm("net"))
}

func TestSharedInfrastructureThatCannotBeSetUp(t *testing.T) {
	e := start(t).onHub()
	vpc, bp := e.network("1.0.0")
	e.create(vpc, bp,
		e.shared(e.ns, nil),
		e.shared("typo", func(si *v1beta1.SharedInfrastructure) { si.Spec.Values = raw(`{"vcp":{"cidr":"10.0.0.0/16"}}`) }))
	e.settle(e.ns, "typo")
	require.Contains(t, e.si(e.ns).Status.Health.Message, "has the same name")
	require.Equal(t, "spec.values has values for planes the blueprint does not have: vcp", e.si("typo").Status.Health.Message)
	require.Nil(t, e.cm("net"))
}

// Two pieces of shared infrastructure of one blueprint are told apart by a label.
func TestSharedInfrastructureOfTwoRegions(t *testing.T) {
	e := start(t).onHub()
	vpc, bp := e.network("1.0.0")
	vpc.Spec.Components = []common.ApplicationComponent{cm("net", `{"name":"$(context.infrastructure.name)","data":{"id":"vpc-$(context.infrastructure.labels.region)"}}`)}
	e.create(vpc, bp, e.shared("eu-net", nil), e.shared("us-net", func(si *v1beta1.SharedInfrastructure) { si.Labels["region"] = "us" }))
	e.uses("^1.0")
	e.settle("eu-net", "us-net")
	require.Equal(t, "vpc-us", e.cm("us-net").Data["id"])
	require.Equal(t, "vpc-eu", e.cm("web").Data["vpc"])
}
