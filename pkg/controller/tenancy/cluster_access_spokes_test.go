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

package tenancy

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/access/onclusters"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// The fake client would otherwise add the kind to the scheme while other calls read it.
func init() {
	if !common.Scheme.Recognizes(spokeClusterGVK) {
		common.Scheme.AddKnownTypeWithName(spokeClusterGVK, &unstructured.Unstructured{})
		common.Scheme.AddKnownTypeWithName(spokeClusterGVK.GroupVersion().WithKind("SpokeClusterList"), &unstructured.UnstructuredList{})
	}
}

// owned are a SpokeCluster and the credential Secret it registered.
func owned(name, policy string, finalizers ...string) (*unstructured.Unstructured, *corev1.Secret) {
	sc := newSpokeCluster()
	sc.SetNamespace("vela-system")
	sc.SetName(name)
	sc.SetFinalizers(append([]string{"spokecluster.core.oam.dev/finalizer"}, finalizers...))
	_ = unstructured.SetNestedField(sc.Object, policy, "spec", "deletionPolicy")
	s := joined(name)
	s.Annotations = map[string]string{annotationSpokeOwner: "vela-system/" + name}
	return sc, s
}

// detach marks the cluster's credential Secret, as what detaches it does.
func detach(t *testing.T, f *fleet, name string) {
	t.Helper()
	s := &corev1.Secret{}
	require.NoError(t, f.Get(context.Background(), client.ObjectKeyFromObject(joined(name)), s))
	metav1.SetMetaDataAnnotation(&s.ObjectMeta, onclusters.AnnotationDetaching, "true")
	require.NoError(t, f.Update(context.Background(), s))
}

func spokeOn(t *testing.T, f *fleet, name string) *unstructured.Unstructured {
	t.Helper()
	sc := newSpokeCluster()
	require.NoError(t, f.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, sc))
	return sc
}

func platformAccess(t *testing.T, sc *unstructured.Unstructured) *metav1.Condition {
	t.Helper()
	conds, err := spokeConditions(sc)
	require.NoError(t, err)
	return meta.FindStatusCondition(conds, conditionPlatformAccess)
}

func TestASpokeClusterIsHeldWhileThereIsAccessOnIt(t *testing.T) {
	ctx, hub := context.Background(), multicluster.ClusterNameInContext(context.Background())
	sc, secret := owned("dev", "detach")
	f, a := accessFleet(t, map[string][]client.Object{hub: {sc, secret, clusterAccess(samReads)}})
	a.SpokeClusters = true
	_, err := a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.Equal(t, []string{"sam view"}, bindingsOn(t, f, "dev"))
	got := spokeOn(t, f, "dev")
	require.Contains(t, got.GetFinalizers(), finalizerClusterAccess)
	require.Equal(t, metav1.ConditionTrue, platformAccess(t, got).Status)

	require.NoError(t, f.Delete(ctx, got))
	_, err = a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.Equal(t, []string{"sam view"}, bindingsOn(t, f, "dev"), "one others still require is not detached yet")
	require.Contains(t, spokeOn(t, f, "dev").GetFinalizers(), finalizerClusterAccess)

	detach(t, f, "dev")
	_, err = a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.Empty(t, bindingsOn(t, f, "dev"))
	require.Empty(t, bindingsOn(t, f, hub), "nor is there a way to it through the hub")
	require.Equal(t, []string{"spokecluster.core.oam.dev/finalizer"}, spokeOn(t, f, "dev").GetFinalizers())
	_, err = a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.Empty(t, bindingsOn(t, f, "dev"), "and nothing is written back")
}

func TestASpokeClusterIsLetGoWhenThereIsNoAccessLeft(t *testing.T) {
	ctx, hub := context.Background(), multicluster.ClusterNameInContext(context.Background())
	sc, secret := owned("dev", "")
	f, a := accessFleet(t, map[string][]client.Object{hub: {sc, secret, clusterAccess(samReads)}})
	a.SpokeClusters = true
	_, err := a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.NoError(t, f.Delete(ctx, clusterAccess("")))
	_, err = a.Reconcile(ctx, everything)
	require.NoError(t, err)
	got := spokeOn(t, f, "dev")
	require.NotContains(t, got.GetFinalizers(), finalizerClusterAccess)
	require.Nil(t, platformAccess(t, got))
}

func TestAnOrphanedSpokeClusterKeepsItsAccess(t *testing.T) {
	ctx, hub := context.Background(), multicluster.ClusterNameInContext(context.Background())
	sc, secret := owned("dev", "orphan")
	f, a := accessFleet(t, map[string][]client.Object{hub: {sc, secret, clusterAccess(samReads)}})
	a.SpokeClusters = true
	_, err := a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.NoError(t, f.Delete(ctx, spokeOn(t, f, "dev")))
	_, err = a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.Equal(t, []string{"sam view"}, bindingsOn(t, f, "dev"), "the cluster stays registered")
}

// Its own controller stops waiting after a minute, and takes the finalizer off itself.
func TestAClusterThatCannotBeReachedIsTriedAgainWhileItIsDetached(t *testing.T) {
	ctx, hub := context.Background(), multicluster.ClusterNameInContext(context.Background())
	sc, secret := owned("dead", "detach", finalizerClusterAccess)
	f, a := accessFleet(t, map[string][]client.Object{hub: {sc, secret, clusterAccess(`{"rules":"invalid"}`)}})
	a.SpokeClusters = true
	detach(t, f, "dead")
	res, err := a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.NotZero(t, res.RequeueAfter)
	require.Contains(t, spokeOn(t, f, "dead").GetFinalizers(), finalizerClusterAccess)

	f.back.Store(true)
	require.Eventually(t, func() bool {
		_, err := a.Reconcile(ctx, everything)
		return err == nil && len(spokeOn(t, f, "dead").GetFinalizers()) == 1
	}, 5*time.Second, 20*time.Millisecond, "an invalid Config does not hold it")
}

// Two SpokeClusters may have one name, and only one of them the cluster.
func TestASpokeClusterThatIsNotTheClustersTouchesNothing(t *testing.T) {
	ctx, hub := context.Background(), multicluster.ClusterNameInContext(context.Background())
	sc, _ := owned("dev", "detach", finalizerClusterAccess)
	f, a := accessFleet(t, map[string][]client.Object{hub: {sc, joined("dev"), clusterAccess(samReads)}})
	a.SpokeClusters = true
	_, err := a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.Nil(t, platformAccess(t, spokeOn(t, f, "dev")))
	require.NoError(t, f.Delete(ctx, spokeOn(t, f, "dev")))
	_, err = a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.Equal(t, []string{"sam view"}, bindingsOn(t, f, "dev"))
}

func TestASpokeClusterSaysWhyItHasNoAccess(t *testing.T) {
	ctx, hub := context.Background(), multicluster.ClusterNameInContext(context.Background())
	sc, secret := owned("dead", "detach")
	f, a := accessFleet(t, map[string][]client.Object{hub: {sc, secret, clusterAccess(samReads)}})
	a.SpokeClusters = true
	_, err := a.Reconcile(ctx, everything)
	require.NoError(t, err)
	c := platformAccess(t, spokeOn(t, f, "dead"))
	require.Equal(t, metav1.ConditionFalse, c.Status)
	require.Contains(t, c.Message, "did not answer")

	f.back.Store(true)
	require.Eventually(t, func() bool {
		_, err := a.Reconcile(ctx, everything)
		return err == nil && platformAccess(t, spokeOn(t, f, "dead")).Status == metav1.ConditionTrue
	}, 5*time.Second, 20*time.Millisecond)
}
