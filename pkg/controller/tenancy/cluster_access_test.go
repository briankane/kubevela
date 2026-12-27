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
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	accessv1alpha1 "github.com/oam-dev/kubevela/apis/access.oam.dev/v1alpha1"
	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/onclusters"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func joined(name string) *corev1.Secret {
	return &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: multicluster.ClusterGatewaySecretNamespace, Name: name,
		Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "X509Certificate"}}}
}

func clusterAccess(raw string) *configv1alpha1.Config {
	return &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: onclusters.ConfigName},
		Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(raw)}}}
}

const samReads = `{"rules":[{"name":"read","subjects":[{"kind":"User","name":"sam"}],"role":"view"}]}`

func bindingsOn(t *testing.T, f *fleet, cluster string) []string {
	t.Helper()
	var l rbacv1.ClusterRoleBindingList
	require.NoError(t, f.List(multicluster.ContextWithClusterName(context.Background(), cluster), &l))
	out := []string{}
	for _, b := range l.Items {
		for _, s := range b.Subjects {
			out = append(out, s.Name+" "+b.RoleRef.Name)
		}
	}
	return out
}

func accessFleet(t *testing.T, objs map[string][]client.Object) (*fleet, *ClusterAccess) {
	t.Helper()
	old := clusterAnswer
	clusterAnswer = 100 * time.Millisecond
	r := &Reconciler{}
	t.Cleanup(func() {
		// A silent cluster may still be being asked.
		require.Eventually(t, func() bool {
			r.silent.mu.Lock()
			defer r.silent.mu.Unlock()
			for _, asking := range r.silent.asking {
				if asking {
					return false
				}
			}
			return true
		}, 5*time.Second, 5*time.Millisecond)
		clusterAnswer = old
	})
	hub := multicluster.ClusterNameInContext(context.Background())
	objs[hub] = append(objs[hub], &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "view"}})
	f := newFleet(objs)
	r.Client = f
	return f, &ClusterAccess{Client: f, Clusters: r}
}

func TestPlatformPeopleAreBoundOnEveryJoinedCluster(t *testing.T) {
	ctx, hub := context.Background(), multicluster.ClusterNameInContext(context.Background())
	f, a := accessFleet(t, map[string][]client.Object{hub: {joined("dev"), clusterAccess(samReads)}})
	pass := func() {
		t.Helper()
		_, err := a.Reconcile(ctx, everything)
		require.NoError(t, err)
	}
	pass()
	require.Equal(t, []string{"sam view"}, bindingsOn(t, f, "dev"))
	require.Equal(t, []string{"sam vela-cluster-reach:read"}, bindingsOn(t, f, hub), "and the way there through the hub")

	require.NoError(t, f.Create(ctx, joined("prod")))
	pass()
	require.Equal(t, []string{"sam view"}, bindingsOn(t, f, "prod"), "one joined later")

	cfg := clusterAccess("")
	require.NoError(t, f.Get(ctx, client.ObjectKeyFromObject(cfg), cfg))
	cfg.Spec.Properties.Raw = []byte(`{"rules":[{"name":"read","subjects":"sam"}]}`)
	require.NoError(t, f.Update(ctx, cfg))
	pass()
	require.Equal(t, []string{"sam view"}, bindingsOn(t, f, "dev"), "an invalid Config changes nothing")

	require.NoError(t, f.Delete(ctx, cfg))
	pass()
	for _, c := range []string{hub, "dev", "prod"} {
		require.Empty(t, bindingsOn(t, f, c), "nothing is left on %q", c)
	}
}

func TestAClusterThatWasAwayLosesWhatItMissed(t *testing.T) {
	ctx, hub := context.Background(), multicluster.ClusterNameInContext(context.Background())
	f, a := accessFleet(t, map[string][]client.Object{hub: {joined("dead"), joined("dev"), clusterAccess(samReads)}})
	f.back.Store(true)
	_, err := a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.Equal(t, []string{"sam view"}, bindingsOn(t, f, "dead"))

	f.back.Store(false)
	require.NoError(t, f.Delete(ctx, clusterAccess("")))
	res, err := a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.NotZero(t, res.RequeueAfter, "it is tried again")
	require.Empty(t, bindingsOn(t, f, "dev"), "no other cluster waits on it")

	f.back.Store(true)
	require.Eventually(t, func() bool {
		_, err := a.Reconcile(ctx, everything)
		return err == nil && len(bindingsOn(t, f, "dead")) == 0
	}, 5*time.Second, 20*time.Millisecond)
}

func TestABindingSomebodyElseWroteIsLeftAlone(t *testing.T) {
	ctx, hub := context.Background(), multicluster.ClusterNameInContext(context.Background())
	theirs := &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "vela-cluster-access:read:view"},
		RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "theirs"}, Subjects: []rbacv1.Subject{{Kind: "User", Name: "kim"}}}
	f, a := accessFleet(t, map[string][]client.Object{hub: {joined("dev"), clusterAccess(samReads)}, "dev": {theirs}})
	res, err := a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.NotZero(t, res.RequeueAfter)
	require.Equal(t, []string{"kim theirs"}, bindingsOn(t, f, "dev"))
	require.NoError(t, f.Delete(ctx, clusterAccess("")))
	_, err = a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.Equal(t, []string{"kim theirs"}, bindingsOn(t, f, "dev"))
}

func TestNothingIsWrittenOnAClusterBeingDetached(t *testing.T) {
	ctx, hub := context.Background(), multicluster.ClusterNameInContext(context.Background())
	leaving := joined("dev")
	leaving.Annotations = map[string]string{onclusters.AnnotationDetaching: "true"}
	f, a := accessFleet(t, map[string][]client.Object{hub: {leaving, clusterAccess(samReads)}})
	_, err := a.Reconcile(ctx, everything)
	require.NoError(t, err)
	require.Empty(t, bindingsOn(t, f, "dev"))
	require.Empty(t, bindingsOn(t, f, hub))
}

func TestAnInstallsAdminsStartWithAccessToClusters(t *testing.T) {
	ctx := context.Background()
	defer func(old tenancy.PlatformAdminMembers) { tenancy.PlatformAdmins = old }(tenancy.PlatformAdmins)
	require.NoError(t, tenancy.PlatformAdmins.Set("group:platform-team"))
	c := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	r := &Reconciler{Client: c}
	require.NoError(t, r.ensurePlatform(ctx))
	cfg := clusterAccess("")
	require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(cfg), cfg))
	require.Contains(t, string(cfg.Spec.Properties.Raw), "platform-team")
	role := &accessv1alpha1.AccessRole{}
	require.NoError(t, c.Get(ctx, client.ObjectKey{Namespace: "vela-system", Name: onclusters.FullRole}, role))
	require.Equal(t, []string{tenancy.RoleClustersOperator, roles.RoleOperationsAll}, role.Spec.Grants, "an Operation started in it may go to clusters")

	require.NoError(t, c.Delete(ctx, cfg))
	require.NoError(t, r.ensurePlatform(ctx))
	require.True(t, apierrors.IsNotFound(c.Get(ctx, client.ObjectKeyFromObject(cfg), cfg)), "what a hub admin takes away stays away, and an upgraded hub gains nothing")
}

// A hub may be joined to itself, where what is held on the cluster and the way there through the hub are side by side.
func TestAHubJoinedToItselfKeepsBothHalves(t *testing.T) {
	ctx := context.Background()
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(joined("itself"), clusterAccess(samReads),
		&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "view"}}).Build()
	a := &ClusterAccess{Client: c, Clusters: &Reconciler{Client: c}}
	for range 3 {
		_, err := a.Reconcile(ctx, everything)
		require.NoError(t, err)
		var l rbacv1.ClusterRoleBindingList
		require.NoError(t, c.List(ctx, &l))
		require.Len(t, l.Items, 2)
	}
	// A detach clears the cluster by this label.
	require.NoError(t, c.DeleteAllOf(ctx, &rbacv1.ClusterRoleBinding{}, client.MatchingLabels{onclusters.Label: "true"}))
	var l rbacv1.ClusterRoleBindingList
	require.NoError(t, c.List(ctx, &l))
	require.Len(t, l.Items, 1, "the way to the other clusters stays")
}
