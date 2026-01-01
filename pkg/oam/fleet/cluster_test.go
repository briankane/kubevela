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
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// dataEU is a cluster that its blueprint made, with neverShown wherever it can hold what somebody typed in.
func dataEU() *v1beta1.SpokeCluster {
	sc := cluster("data-eu", "data", "data-v1.0.0")
	sc.Annotations = map[string]string{"kubectl.kubernetes.io/last-applied-configuration": neverShown}
	sc.Spec.Mode = v1beta1.SpokeClusterModeProvision
	sc.Spec.Provision = &v1beta1.SpokeClusterProvision{DeletionPolicy: v1beta1.ProvisionDeletionPolicyDelete}
	sc.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"db":{"password":"` + neverShown + `","size":2},"net":{}}`)}
	sc.Spec.Credential = v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeCredentialProvider,
		CredentialProvider: &v1beta1.CredentialProviderCredential{Name: "aws", Config: &runtime.RawExtension{Raw: []byte(`{"token":"` + neverShown + `"}`)}}}
	sc.Status.ClusterInfo.APIServerEndpoint = "https://" + neverShown
	sc.Status.Planes = []v1beta1.SpokeClusterPlane{
		{Name: "net", Phase: v1beta1.SpokePlaneHealthy, Outputs: map[string]string{"host": "db.example"}},
		{Name: "db", Phase: v1beta1.SpokePlaneHealthy, Given: &runtime.RawExtension{Raw: []byte(`{"password":"` + neverShown + `"}`)}},
	}
	return sc
}

func TestAClusterIsShownWithoutWhatCanBeASecret(t *testing.T) {
	sc := dataEU()
	f, err := Load(ctx, hub(nil, sc, version("data", "1.0.0", nil, planeAt("net", "1.0.0"), planeAt("db", "1.0.0"))), ns)
	require.NoError(t, err)
	c := f.ShowCluster(sc, "EU")
	require.NotContains(t, shown(t, c), neverShown)
	require.Equal(t, map[string][]string{"db": {"password", "size"}}, c.Spec.Properties)
	require.Equal(t, "1.0.0", c.Blueprint.Version)
	require.Contains(t, shown(t, c), "db.example")

	without := c.WithoutOutputs()
	require.NotContains(t, shown(t, without), "db.example")
	require.Equal(t, map[string]string{"host": Hidden}, without.Status.Planes[0].Outputs)
	require.Contains(t, shown(t, c), "db.example", "what it was made from stays as it was")
}

func TestOutputsOfOtherClustersAreHiddenToo(t *testing.T) {
	c := &Cluster{Status: ClusterStatus{
		Shared: []v1beta1.SharedInfrastructureUse{{Name: "vpc", Outputs: map[string]string{"id": neverShown}}},
		Requirements: []v1beta1.SpokeClusterRequirement{{Name: "models", Clusters: []v1beta1.SpokeRequiredCluster{{Name: "gpu",
			Planes: []v1beta1.SpokeRequiredPlane{{Name: "s3", Outputs: map[string]string{"key": neverShown}}}}}}},
	}}
	require.NotContains(t, shown(t, c.WithoutOutputs()), neverShown)
	require.Contains(t, shown(t, c), neverShown)
}

func TestEveryJoinedClusterIsListed(t *testing.T) {
	f, err := Load(ctx, hub(nil, cluster("eu", "data", ""), &v1beta1.SharedInfrastructure{ObjectMeta: named("vpc")}), ns)
	require.NoError(t, err)
	var got []string
	for _, c := range f.Clusters([]Joined{{Name: "old"}, {Name: "eu", Alias: "Europe"}, {Name: "local"}}) {
		got = append(got, c.Metadata.Name+"/"+c.Alias)
		require.Equal(t, c.Metadata.Name != "eu", c.Unmanaged)
	}
	require.Equal(t, []string{"local/", "eu/Europe", "old/"}, got)
}

func TestAClusterIsFoundByItsName(t *testing.T) {
	one, other := cluster("eu", "data", ""), cluster("eu", "data", "")
	other.Namespace = "edge"
	shared := clusterrequires.Shared(&v1beta1.SharedInfrastructure{ObjectMeta: named("vpc")})
	sc, err := FindCluster([]v1beta1.SpokeCluster{*one}, "eu")
	require.NoError(t, err)
	require.Equal(t, ns, sc.Namespace)
	_, err = FindCluster([]v1beta1.SpokeCluster{*one, *other}, "eu")
	require.EqualError(t, err, "namespaces platform and edge both have a cluster named eu")
	_, err = FindCluster([]v1beta1.SpokeCluster{*shared}, "vpc")
	require.EqualError(t, err, "there is no cluster vpc")
}

func TestWhatABlueprintIsSetToIsAllThatChanges(t *testing.T) {
	sc := dataEU()
	cli := hub(nil, sc, &v1beta1.ClusterBlueprint{ObjectMeta: named("data")}, version("data", "1.0.0", nil))
	now := func() *v1beta1.SpokeCluster {
		got := &v1beta1.SpokeCluster{}
		require.NoError(t, cli.Get(ctx, client.ObjectKeyFromObject(sc), got))
		return got
	}
	require.NoError(t, SetBlueprint(ctx, cli, now(), &v1beta1.BlueprintReference{Name: "data", Revision: "data-v1.0.0"}))
	require.Equal(t, "data-v1.0.0", now().Spec.BlueprintRef.Revision)
	require.Equal(t, sc.Spec.Credential.CredentialProvider.Name, now().Spec.Credential.CredentialProvider.Name)
	require.NoError(t, SetBlueprint(ctx, cli, now(), &v1beta1.BlueprintReference{Name: "data"}))
	require.Equal(t, &v1beta1.BlueprintReference{Name: "data"}, now().Spec.BlueprintRef, "the pin is gone")
	require.ErrorContains(t, SetBlueprint(ctx, cli, now(), &v1beta1.BlueprintReference{Name: "data", Revision: "data-v2.0.0"}), "has no version")
	require.ErrorContains(t, SetBlueprint(ctx, cli, now(), &v1beta1.BlueprintReference{Name: "none"}), "there is no blueprint none")
	require.NoError(t, SetBlueprint(ctx, cli, now(), nil))
	require.Nil(t, now().Spec.BlueprintRef)
}

func TestWhatAClusterCanFollowIsListed(t *testing.T) {
	got, err := BlueprintChoices(ctx, hub(nil, &v1beta1.ClusterBlueprint{ObjectMeta: named("data")}, &v1beta1.ClusterBlueprint{ObjectMeta: named("ai")},
		version("data", "1.0.0", nil), version("data", "1.10.0", nil)), ns)
	require.NoError(t, err)
	require.Len(t, got, 2)
	require.Equal(t, "ai", got[0].Name)
	require.Equal(t, "1.10.0", got[1].Revisions[0].Spec.Version)
}

func TestAClusterIsNotDeletedFromUnderWhatNeedsIt(t *testing.T) {
	gone := func(cli client.Client, sc *v1beta1.SpokeCluster) bool {
		return cli.Get(ctx, client.ObjectKeyFromObject(sc), &v1beta1.SpokeCluster{}) != nil
	}
	sc := dataEU()
	busy := append(placedOn("shop", "web", "net", "data-eu"), sc)
	cli := hub(nil, busy...)
	err := DeleteCluster(ctx, cli, sc)
	var occupied *OccupiedError
	require.ErrorAs(t, err, &occupied)
	require.EqualError(t, err, "applications are still on cluster data-eu: shop/web. Remove them first")
	require.False(t, gone(cli, sc))

	kept := dataEU()
	kept.Spec.Provision.DeletionPolicy = v1beta1.ProvisionDeletionPolicyOrphan
	cli = hub(nil, append(placedOn("shop", "web", "net", "data-eu"), kept)...)
	require.NoError(t, DeleteCluster(ctx, cli, kept), "the cluster stays, and so do they")
	require.True(t, gone(cli, kept))

	held := dataEU()
	held.Status.ClusterInfo = &v1beta1.SpokeClusterInfo{}
	claim := &corev1.PersistentVolumeClaim{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "pg-1"}, Status: corev1.PersistentVolumeClaimStatus{Phase: corev1.ClaimBound}}
	cli = hub(nil, held, claim)
	var data *DataError
	require.ErrorAs(t, DeleteCluster(ctx, cli, held), &data)
	require.EqualError(t, data, "data would be lost with cluster data-eu: shop/pg-1")
	held.Annotations = map[string]string{v1beta1.AnnotationDeleteData: "true"}
	require.NoError(t, DeleteCluster(ctx, cli, held))

	member := dataEU()
	member.OwnerReferences = []metav1.OwnerReference{{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: PoolKind, Name: "p", UID: "p", Controller: ptr.To(true)}}
	cli = hub(nil, member)
	require.ErrorIs(t, DeleteCluster(ctx, cli, member), ErrPoolMember)
	require.False(t, gone(cli, member))
}

func TestApplicationsOnAClusterAreFound(t *testing.T) {
	objs := append(placedOn("shop", "web", "net", "eu", "us"), placedOn("shop", "till", "net", "us")...)
	app := objs[0].(*v1beta1.Application)
	app.Status.Phase = common.ApplicationRunning
	app.Status.Services = []common.ApplicationComponentStatus{{Name: "ui", Cluster: "eu", Healthy: false, Message: "no pods"}, {Name: "ui", Cluster: "us", Healthy: true}}
	app.Status.AppliedResources = []common.ClusterObjectReference{{Cluster: "eu"}, {Cluster: "us"}}
	got, err := ApplicationsOn(context.Background(), hub(nil, objs...), "eu")
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "web", got[0].Name)
	require.Equal(t, ClusterApplicationUnhealthy, got[0].Health)
	require.Equal(t, []string{"us"}, got[0].AlsoOn)
	require.Equal(t, "no pods", got[0].Components[0].Message)
}

func TestHistoryIsOfTheClusterAndNotOfItsName(t *testing.T) {
	moved := func(uid types.UID, at int64) func(*v1beta1.ClusterRollout) {
		return func(ro *v1beta1.ClusterRollout) {
			ro.Status.Clusters = []v1beta1.ClusterRolloutCluster{{Name: "eu", UID: uid, MovedAt: ptr.To(metav1.Unix(at, 0))}}
		}
	}
	sc := cluster("eu", "llm", "")
	inRole := rollout("second", moved("eu", 200))
	inRole.Spec.Invoker.Person = "bea"
	f, err := Load(ctx, hub(nil, sc, rollout("first", moved("eu", 100)), inRole, rollout("before", moved("another", 300))), ns)
	require.NoError(t, err)
	got := f.History(sc)
	require.Len(t, got, 2)
	require.Equal(t, "second", got[0].Rollout.Name)
	require.Equal(t, "bea", got[0].Rollout.By, "whoever was in the role")
	require.Equal(t, "cormac", got[1].Rollout.By)
	require.NotContains(t, shown(t, got), neverShown)
}

func TestWhatPlanesReadOfEachOther(t *testing.T) {
	db := planeVersion("db", "1.0.0")
	db.Spec.Plane.Components[0].Properties = &runtime.RawExtension{Raw: []byte(`{"host":"$(context.planes.net.host)","vpc":"$(context.shared.vpc.id)"}`)}
	sc := dataEU()
	sc.Spec.Shared = map[string]v1beta1.SharedInfrastructureReference{"vpc": {Name: "vpc-eu"}}
	f, err := Load(ctx, hub(nil, sc, db, planeVersion("net", "1.0.0"), version("data", "1.0.0", nil, planeAt("net", "1.0.0"), planeAt("db", "1.0.0"))), ns)
	require.NoError(t, err)
	flows := f.Flows(sc)
	require.Len(t, flows, 2)
	require.Equal(t, PlaneFlowEnd{Of: "data-eu", Plane: "net"}, flows[0].From)
	require.Equal(t, PlaneFlowEnd{Of: "data-eu", Plane: "db"}, flows[0].To)
	require.Equal(t, "db.example", flows[0].Items[0].Value)
	require.Equal(t, "vpc-eu", flows[1].From.Of)
}

func TestASecretIsNeverRead(t *testing.T) {
	cli := WithoutSecrets{Client: hub(nil)}
	u := &metav1.PartialObjectMetadata{}
	u.SetGroupVersionKind(SecretKind.WithVersion("v1"))
	require.ErrorContains(t, cli.Get(ctx, client.ObjectKey{Namespace: ns, Name: "s"}, u), "ecret")
}
