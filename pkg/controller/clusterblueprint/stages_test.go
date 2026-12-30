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
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clustercredential"
)

// making is start with a cluster that is not there yet, and that makes itself.
func making(t *testing.T, policy v1beta1.ProvisionDeletionPolicy) *env {
	t.Helper()
	e := start(t)
	e.making = map[string]bool{"iam": true, "cluster": true, "eks": true, "dns": true}
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.create(&v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: e.ns, Name: e.ns, Labels: map[string]string{"region": "eu"}},
		Spec: v1beta1.SpokeClusterSpec{Mode: v1beta1.SpokeClusterModeProvision, BlueprintRef: &v1beta1.BlueprintReference{Name: "std"},
			Provision: &v1beta1.SpokeClusterProvision{DeletionPolicy: policy},
			Credential: v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeKubeconfig, Kubeconfig: &v1beta1.KubeconfigCredential{
				SecretRef: v1beta1.SecretKeyRef{Name: "$(context.planes.cluster.secret)"}}}}})
	return e
}

// first has p make the cluster.
func first(p *v1beta1.ClusterPlane) *v1beta1.ClusterPlane {
	p.Spec.Stage = v1beta1.ClusterPlaneProvision
	return p
}

// standard is a blueprint of two planes that make the cluster and two that go on it, the last listed first.
func (e *env) standard() *v1beta1.ClusterBlueprint {
	e.Helper()
	cluster := first(e.plane("cluster", "1.0.0", "", cm("eks", `{"name":"$(context.cluster.name)-eks","data":{"slow":"yes","secret":"$(context.cluster.name)-kubeconfig","role":"$(context.planes.iam.role)"}}`)))
	cluster.Spec.Outputs = []v1beta1.ClusterPlaneOutput{{Name: "secret", ValueFrom: v1beta1.ClusterPlaneOutputFrom{Component: "eks", FieldPath: "data.secret"}}}
	iam := first(e.plane("iam", "1.0.0", "", cm("role", `{"name":"$(context.cluster.name)-role","data":{"role":"r-1"}}`)))
	iam.Spec.Outputs = []v1beta1.ClusterPlaneOutput{{Name: "role", ValueFrom: v1beta1.ClusterPlaneOutputFrom{Component: "role", FieldPath: "data.role"}}}
	bp := e.blueprint("1.0.0", in("mon", ""), in("net", "", "cluster"), in("cluster", "", "iam"), in("iam", ""))
	e.create(cluster, iam, e.plane("mon", "1.0.0", "", cm("agent", `{}`)), e.plane("net", "1.0.0", "", cm("cni", `{"data":{"of":"$(context.planes.cluster.secret)"}}`)), bp)
	return bp
}

// The planes that make a cluster run on the hub before there is one, and every other waits for it to be connected.
func TestClusterThatMakesItself(t *testing.T) {
	e := making(t, v1beta1.ProvisionDeletionPolicyDelete)
	e.standard()
	e.pass()
	require.Equal(t, "iam=Healthy@v1.0.0 cluster=Progressing@v1.0.0 mon=Waiting@ net=Waiting@", e.phases())
	sc := e.spoke()
	require.Equal(t, v1beta1.ClusterPlaneProvision, sc.Status.Planes[1].Stage)
	require.Equal(t, v1beta1.ClusterPlaneDeploy, sc.Status.Planes[2].Stage)
	require.Equal(t, v1beta1.SpokeProgressing, sc.Status.Health.Status)
	require.Nil(t, sc.Status.Health.LastPulledAt)
	require.Equal(t, "r-1", e.cm(e.ns + "-eks").Data["role"])
	require.Equal(t, "plane cluster is not healthy", clustercredential.Unmade(sc))

	e.ok(e.ns + "-eks")
	e.pass()
	require.Equal(t, "iam=Healthy@v1.0.0 cluster=Healthy@v1.0.0 mon=Waiting@ net=Waiting@", e.phases())
	sc = e.spoke()
	require.Equal(t, unreached, sc.Status.Planes[2].Message)
	require.Nil(t, e.cm("agent"))
	require.Empty(t, clustercredential.Unmade(sc))
	cred, waits, err := clustercredential.Resolve(sc)
	require.NoError(t, err)
	require.Empty(t, waits)
	require.Equal(t, e.ns+"-kubeconfig", cred.Kubeconfig.SecretRef.Name)

	e.connected(v1beta1.ConnectionStateConnected)
	e.pass()
	require.Equal(t, "iam=Healthy@v1.0.0 cluster=Healthy@v1.0.0 mon=Healthy@v1.0.0 net=Healthy@v1.0.0", e.phases())
	require.Equal(t, e.ns+"-kubeconfig", e.cm("cni").Data["of"])
	require.Equal(t, v1beta1.SpokeHealthy, e.spoke().Status.Health.Status)
	require.NotNil(t, e.spoke().Status.Health.LastPulledAt)

	// Out of reach, what is on it stays as it was last seen, and what made it is still seen to.
	e.connected(v1beta1.ConnectionStateDisconnected)
	require.NoError(t, admin.Delete(context.Background(), e.cm(e.ns+"-role")))
	require.NoError(t, admin.Delete(context.Background(), e.cm("agent")))
	e.pass()
	require.NotNil(t, e.cm(e.ns+"-role"))
	require.Nil(t, e.cm("agent"))
	require.Equal(t, "iam=Healthy@v1.0.0 cluster=Healthy@v1.0.0 mon=Healthy@v1.0.0 net=Healthy@v1.0.0", e.phases())
	require.Equal(t, v1beta1.SpokeHealthUnknown, e.spoke().Status.Health.Status)
	require.Equal(t, "cluster not connected", e.spoke().Status.Health.Message)
}

// provisioned is a cluster that has made itself and is connected.
func provisioned(t *testing.T, policy v1beta1.ProvisionDeletionPolicy) *env {
	t.Helper()
	e := making(t, policy)
	e.standard()
	e.pass()
	e.ok(e.ns + "-eks")
	e.connected(v1beta1.ConnectionStateConnected)
	e.pass()
	require.Equal(t, "iam=Healthy@v1.0.0 cluster=Healthy@v1.0.0 mon=Healthy@v1.0.0 net=Healthy@v1.0.0", e.phases())
	return e
}

func (e *env) gone() bool {
	return apierrors.IsNotFound(e.Get(context.Background(), client.ObjectKey{Namespace: e.ns, Name: e.ns}, &v1beta1.SpokeCluster{}))
}

// goes runs the controller until the cluster is gone.
func (e *env) goes() {
	e.Helper()
	for i := 0; i < 20 && !e.gone(); i++ {
		e.once()
	}
	require.True(e, e.gone())
}

// hold keeps name from going until it is let go.
func (e *env) hold(name string, held bool) {
	e.Helper()
	c := e.cm(name)
	c.Finalizers = nil
	if held {
		c.Finalizers = []string{"example.com/wait"}
	}
	require.NoError(e, admin.Update(context.Background(), c))
}

func TestClusterIsTakenDown(t *testing.T) {
	e := provisioned(t, v1beta1.ProvisionDeletionPolicyDelete)
	e.hold("cni", true)
	e.hold(e.ns+"-eks", true)
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	for range 6 {
		e.once()
	}
	require.NotNil(t, e.cm("cni").DeletionTimestamp)
	require.Nil(t, e.cm(e.ns+"-eks").DeletionTimestamp, "the cluster stays until nothing is left on it")
	require.Contains(t, e.spoke().Status.Health.Message, "deleting: plane ")

	e.hold("cni", false)
	for range 8 {
		e.once()
	}
	require.Nil(t, e.cm("cni"))
	require.Nil(t, e.cm("agent"))
	require.NotNil(t, e.cm(e.ns+"-eks").DeletionTimestamp)
	require.Nil(t, e.cm(e.ns+"-role").DeletionTimestamp)
	require.False(t, e.gone())

	e.hold(e.ns+"-eks", false)
	e.goes()
	require.Nil(t, e.cm(e.ns+"-role"))
	require.Empty(t, e.trackers())
}

func TestClusterIsLeftRunning(t *testing.T) {
	e := provisioned(t, v1beta1.ProvisionDeletionPolicyOrphan)
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.once()
	require.True(t, e.gone())
	require.Empty(t, e.trackers())
	for _, name := range []string{"cni", "agent", e.ns + "-eks", e.ns + "-role"} {
		require.NotNil(t, e.cm(name), name)
		require.Nil(t, e.cm(name).DeletionTimestamp, name)
	}
}

// One that was never connected has nothing on it to wait for, and one that is lost is not waited for for ever.
func TestTakenDownOutOfReach(t *testing.T) {
	e := making(t, v1beta1.ProvisionDeletionPolicyDelete)
	e.standard()
	e.pass()
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.goes()
	require.Nil(t, e.cm(e.ns+"-eks"))
}

func TestTakenDownOnceLost(t *testing.T) {
	e := provisioned(t, v1beta1.ProvisionDeletionPolicyDelete)
	cut := func(since time.Duration) {
		sc := e.spoke()
		sc.Status.Connection = v1beta1.ConnectionStateDisconnected
		sc.Status.Conditions = []metav1.Condition{{Type: v1beta1.SpokeClusterConditionConnected, Status: metav1.ConditionFalse, Reason: "ProbeFailed",
			LastTransitionTime: metav1.NewTime(time.Now().Add(-since))}}
		require.NoError(t, e.Status().Update(context.Background(), sc))
	}
	cut(time.Minute)
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	for range 3 {
		e.once()
	}
	require.Nil(t, e.cm(e.ns+"-eks").DeletionTimestamp)
	require.Equal(t, unreached, planeStatus(e.spoke().Status.Planes, "net").Message)

	cut(lostAfter + time.Minute)
	e.away = errors.New("no answer")
	e.once()
	require.Contains(t, e.spoke().Status.Health.Message, "deletion blocked: data would be lost: can't tell: no answer")
	e.change(func(sc *v1beta1.SpokeCluster) {
		metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationDeleteData, "true")
	})
	e.goes()
	require.Nil(t, e.cm(e.ns+"-eks"))
	require.NotNil(t, e.cm("cni"), "nobody could be asked to delete it")
}

// A cluster is not destroyed under the Applications on it.
func TestTakenDownWithApplications(t *testing.T) {
	e := provisioned(t, v1beta1.ProvisionDeletionPolicyDelete)
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: e.ns + "-shop", Labels: map[string]string{oam.LabelAppName: "shop", oam.LabelAppNamespace: "team", oam.LabelAppUID: "u-1"}}}
	rt.Spec.ManagedResources = []v1beta1.ManagedResource{{ClusterObjectReference: common.ClusterObjectReference{Cluster: e.ns,
		ObjectReference: corev1.ObjectReference{APIVersion: "v1", Kind: "ConfigMap", Namespace: "team", Name: "x"}}}}
	e.create(rt)
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.once()
	require.Contains(t, e.spoke().Status.Health.Message, "deletion blocked: Applications are still on it: team/shop")
	require.Nil(t, e.cm("cni").DeletionTimestamp)
	// Its pool has waited for them for long enough.
	sc := e.spoke()
	metav1.SetMetaDataAnnotation(&sc.ObjectMeta, v1beta1.AnnotationPoolMemberDrained, "now")
	require.NoError(t, e.Update(context.Background(), sc))
	e.goes()
}

// A cluster is not destroyed with data on it. Once it is on its way, whether it answers says nothing.
func TestTakenDownWithData(t *testing.T) {
	e := provisioned(t, v1beta1.ProvisionDeletionPolicyDelete)
	e.claims = []corev1.PersistentVolumeClaim{{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "pg-1"}, Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}}
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.once()
	require.Contains(t, e.spoke().Status.Health.Message, "deletion blocked: data would be lost: team/pg-1")
	require.Nil(t, e.cm("cni").DeletionTimestamp)

	e.claims = nil
	e.hold(e.ns+"-eks", true)
	for i := 0; i < 20 && e.cm(e.ns+"-eks").DeletionTimestamp == nil; i++ {
		e.once()
	}
	e.away = errors.New("no answer")
	e.once()
	require.Contains(t, e.spoke().Status.Health.Message, "deleting: plane ")
	e.hold(e.ns+"-eks", false)
	e.goes()
}

// One that is left running keeps its data.
func TestLeftRunningWithData(t *testing.T) {
	e := provisioned(t, v1beta1.ProvisionDeletionPolicyOrphan)
	e.away = errors.New("no answer")
	require.NoError(t, e.Delete(context.Background(), e.spoke()))
	e.once()
	require.True(t, e.gone())
}

// A blueprint is for a cluster that is there, or for one that is not.
func TestBlueprintFitsTheMode(t *testing.T) {
	e := start(t)
	e.create(first(e.plane("iam", "1.0.0", "", cm("role", `{}`))), e.blueprint("1.0.0", in("iam", "")))
	e.follow("")
	e.pass()
	require.Equal(t, v1beta1.SpokeDegraded, e.spoke().Status.Health.Status)
	require.Equal(t, "std-v1.0.0 has Provision planes, which would make a cluster, and this one is there already", e.spoke().Status.Health.Message)
	require.Nil(t, e.cm("role"))
}

func TestBlueprintThatMakesNothing(t *testing.T) {
	e := making(t, v1beta1.ProvisionDeletionPolicyDelete)
	e.create(e.plane("net", "1.0.0", "", cm("cni", `{}`)), e.blueprint("1.0.0", in("net", "")))
	e.pass()
	require.Equal(t, "std-v1.0.0 has no Provision plane, so nothing would make the cluster", e.spoke().Status.Health.Message)
}

func TestStagesPublished(t *testing.T) {
	e := start(t)
	iam, net := first(e.plane("iam", "1.0.0", "", cm("role", `{}`))), e.plane("net", "1.0.0", "", cm("cni", `{}`))
	bp := e.blueprint("1.0.0", in("iam", "", "net"), in("net", ""))
	e.create(iam, net, bp)
	e.published()
	require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(bp), bp))
	require.Contains(t, bp.Status.Conditions[0].Message, "plane iam makes the cluster, so it can't depend on net, which goes on it")

	e.republish(net, v1alpha1.AnnotationPlaneVersion, "2.0.0", func() { first(net) })
	e.published()
	require.NoError(t, e.Get(context.Background(), client.ObjectKeyFromObject(net), net))
	require.Contains(t, net.Status.Conditions[0].Message, "stage is provision, and version 1.0.0 was published with deploy")
	require.Equal(t, "net-v1.0.0", net.Status.LatestRevision)
}

// What a plane that makes the cluster triggers runs on the hub, whether there is a cluster yet or not.
func TestTriggerOfAProvisionPlane(t *testing.T) {
	e := making(t, v1beta1.ProvisionDeletionPolicyDelete).triggered("")
	e.making["db"] = true
	e.create(first(e.database("1.0.0", nil)), e.blueprint("1.0.0", in("db", "")))
	e.pass()
	require.Len(t, e.status(), 1)
	require.NoError(t, e.fires("2026-12-25T02:00:00Z"))
	ops := e.operations()
	require.Len(t, ops, 1)
	require.Equal(t, []string{"local"}, ops[0].Spec.Clusters)
}

// A cluster says why the blueprint it follows has no version yet.
func TestWhyABlueprintIsNotPublished(t *testing.T) {
	e := start(t)
	bp := e.blueprint("1.0.0", in("net", ""))
	bp.Spec.Planes[0].Properties = raw(`{"a":"$(context.planes.x.y)"}`)
	e.create(e.plane("net", "1.0.0", "a: string", cm("web", `{}`)), bp)
	e.follow("")
	e.pass()
	require.Contains(t, e.spoke().Status.Health.Message, "ClusterBlueprint std has no published revision: plane net: properties can read")
}
