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

package spokecluster

import (
	"context"
	"errors"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// selfMade is a provider spoke that makes itself, whose credential reads its plane "cluster".
func selfMade(name string) *v1beta1.SpokeCluster {
	sc := providerSpoke(name)
	sc.Spec.Mode = v1beta1.SpokeClusterModeProvision
	sc.Spec.BlueprintRef = &v1beta1.BlueprintReference{Name: "std"}
	sc.Spec.Provision = &v1beta1.SpokeClusterProvision{DeletionPolicy: v1beta1.ProvisionDeletionPolicyDelete}
	sc.Spec.Credential.CredentialProvider.Config = &runtime.RawExtension{
		Raw: []byte(`{"clusterName":"$(context.cluster.name)","region":"us-west-2","roleArn":"$(context.planes.cluster.role)","externalId":"ext"}`)}
	return sc
}

var _ = Describe("a cluster that makes itself", func() {
	const role, other = "arn:aws:iam::222222222222:role/a", "arn:aws:iam::222222222222:role/b"
	var (
		t   GinkgoTInterface
		ctx = context.Background()
		sc  *v1beta1.SpokeCluster
		r   *Reconciler
	)

	// planes has vela-core say how far the cluster is.
	planes := func(phase v1beta1.SpokePlanePhase, outputs map[string]string) {
		GinkgoHelper()
		latest := readSpoke(t, r, sc)
		latest.Status.DispatchedRevision = "std-v1.0.0"
		latest.Status.Planes = []v1beta1.SpokeClusterPlane{
			{Name: "cluster", Stage: v1beta1.ClusterPlaneProvision, Phase: phase, Outputs: outputs},
			{Name: "net", Stage: v1beta1.ClusterPlaneDeploy, Phase: v1beta1.SpokePlaneWaiting},
		}
		Expect(r.Status().Update(ctx, latest)).To(Succeed())
	}
	once := func() *v1beta1.SpokeCluster {
		GinkgoHelper()
		_, err := reconcileOnce(t, r, sc)
		Expect(err).NotTo(HaveOccurred())
		return readSpoke(t, r, sc)
	}
	message := func(of *v1beta1.SpokeCluster, cond string) string {
		for _, c := range of.Status.Conditions {
			if c.Type == cond {
				return c.Message
			}
		}
		return ""
	}
	registered := func() string { return string(readGatewaySecret(t, r.Client, sc.Name).Data["provider-config"]) }

	BeforeEach(func() {
		t = GinkgoT()
		sc = selfMade("made")
		r = providerReconciler(t, sc, nil)
	})

	It("is not registered until it is made and its outputs are there", func() {
		latest := once()
		wantCondition(t, latest, v1beta1.SpokeClusterConditionRegistered, metav1.ConditionFalse, reasonWaiting)
		wantCondition(t, latest, v1beta1.SpokeClusterConditionConnected, metav1.ConditionUnknown, reasonWaiting)
		Expect(message(latest, v1beta1.SpokeClusterConditionCredentialValid)).To(Equal("the cluster is not made yet"))
		Expect(secretExists(t, r.Client, sc.Name)).To(BeFalse())

		planes(v1beta1.SpokePlaneProgressing, map[string]string{"role": role})
		Expect(message(once(), v1beta1.SpokeClusterConditionCredentialValid)).To(Equal("plane cluster is not healthy"))

		planes(v1beta1.SpokePlaneHealthy, map[string]string{"role": ""})
		Expect(message(once(), v1beta1.SpokeClusterConditionCredentialValid)).To(Equal("$(context.planes.cluster.role) has no value yet"))
		Expect(secretExists(t, r.Client, sc.Name)).To(BeFalse())

		planes(v1beta1.SpokePlaneHealthy, map[string]string{"role": role})
		latest = once()
		Expect(latest.Status.Connection).To(Equal(v1beta1.ConnectionStateConnected))
		Expect(registered()).To(ContainSubstring(role))
		Expect(registered()).To(ContainSubstring(`"clusterName":"made"`))
		Expect(string(latest.Spec.Credential.CredentialProvider.Config.Raw)).To(ContainSubstring("$(context.planes.cluster.role)"), "the spec stays as it was written")
	})

	It("waits for its planes when its credential reads nothing", func() {
		latest := readSpoke(t, r, sc)
		latest.Spec.Credential = providerSpoke("x").Spec.Credential
		Expect(r.Update(ctx, latest)).To(Succeed())
		wantCondition(t, once(), v1beta1.SpokeClusterConditionRegistered, metav1.ConditionFalse, reasonWaiting)
		planes(v1beta1.SpokePlaneHealthy, nil)
		Expect(once().Status.Connection).To(Equal(v1beta1.ConnectionStateConnected))
	})

	It("follows an output that changes, and keeps the last where one goes", func() {
		planes(v1beta1.SpokePlaneHealthy, map[string]string{"role": role})
		once()
		planes(v1beta1.SpokePlaneHealthy, map[string]string{"role": other})
		once()
		Expect(registered()).To(ContainSubstring(other))

		planes(v1beta1.SpokePlaneDegraded, nil)
		latest := once()
		Expect(registered()).To(ContainSubstring(other))
		Expect(latest.Status.Connection).To(Equal(v1beta1.ConnectionStateConnected))
		wantCondition(t, latest, v1beta1.SpokeClusterConditionCredentialValid, metav1.ConditionUnknown, reasonWaiting)
		Expect(message(latest, v1beta1.SpokeClusterConditionCredentialValid)).To(Equal("using the last credential: $(context.planes.cluster.role) has no value yet"))

		r.probeFn = func(context.Context, *v1beta1.SpokeCluster) (time.Duration, error) { return 0, errors.New("no route") }
		latest = once()
		Expect(latest.Status.Connection).To(Equal(v1beta1.ConnectionStateDisconnected))
		wantCondition(t, latest, v1beta1.SpokeClusterConditionConnected, metav1.ConditionFalse, reasonProbeFailed)
	})

	It("stays registered while it is taken down", func() {
		latest := readSpoke(t, r, sc)
		latest.Finalizers = append(latest.Finalizers, finalizerBlueprint)
		Expect(r.Update(ctx, latest)).To(Succeed())
		planes(v1beta1.SpokePlaneHealthy, map[string]string{"role": role})
		once()
		Expect(r.Delete(ctx, readSpoke(t, r, sc))).To(Succeed())
		Expect(once().Status.Connection).To(Equal(v1beta1.ConnectionStateConnected))
		Expect(secretExists(t, r.Client, sc.Name)).To(BeTrue())

		latest = readSpoke(t, r, sc)
		latest.Finalizers = []string{FinalizerName}
		Expect(r.Update(ctx, latest)).To(Succeed())
		_, err := reconcileOnce(t, r, sc)
		Expect(err).NotTo(HaveOccurred())
		Expect(client.IgnoreNotFound(r.Get(ctx, client.ObjectKeyFromObject(sc), &v1beta1.SpokeCluster{}))).To(Succeed())
		Expect(secretExists(t, r.Client, sc.Name)).To(BeFalse())
	})

	It("is looked at again when what its credential reads changes, and not for other status", func() {
		with := func(phase v1beta1.SpokePlanePhase, value, note string) *v1beta1.SpokeCluster {
			c := sc.DeepCopy()
			c.Status.DispatchedRevision = "std-v1.0.0"
			c.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "cluster", Stage: v1beta1.ClusterPlaneProvision, Phase: phase, Message: note, Outputs: map[string]string{"role": value, "note": note}}}
			return c
		}
		seen := func(a, b *v1beta1.SpokeCluster) bool {
			return ignoreOwnStatusWrites.Update(event.UpdateEvent{ObjectOld: a, ObjectNew: b})
		}
		healthy := v1beta1.SpokePlaneHealthy
		Expect(seen(sc, with(healthy, role, ""))).To(BeTrue())
		Expect(seen(with(v1beta1.SpokePlaneProgressing, role, ""), with(healthy, role, ""))).To(BeTrue())
		Expect(seen(with(healthy, role, ""), with(healthy, other, ""))).To(BeTrue())
		Expect(seen(with(healthy, role, ""), with(healthy, role, "note"))).To(BeFalse())

		going, done := with(healthy, role, ""), with(healthy, role, "")
		now := metav1.Now()
		going.DeletionTimestamp, done.DeletionTimestamp = &now, &now
		going.Finalizers = []string{FinalizerName, finalizerBlueprint}
		done.Finalizers = []string{FinalizerName}
		Expect(seen(going, done)).To(BeTrue())
	})

	It("is found by the ConfigMap and the Secret its outputs name", func() {
		c := configFromSpoke("made", "$(context.planes.cluster.map)")
		c.Spec.Mode = v1beta1.SpokeClusterModeProvision
		c.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "cluster", Stage: v1beta1.ClusterPlaneProvision, Outputs: map[string]string{"map": "account"}}}
		Expect(configMapRefIndexKeys(c)).To(ConsistOf(c.Namespace + "/account"))

		k := connectableSpoke("kube")
		k.Spec.Mode = v1beta1.SpokeClusterModeProvision
		k.Spec.Credential.Kubeconfig.SecretRef.Name = "$(context.planes.cluster.secret)"
		k.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: "cluster", Stage: v1beta1.ClusterPlaneProvision, Outputs: map[string]string{"secret": "kube-admin"}}}
		kr := newTestReconciler(t, k)
		Expect(kr.mapKubeconfigSecret(ctx, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: k.Namespace, Name: "kube-admin"}})).To(HaveLen(1))
	})
})
