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

package clusterscoped

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	storagev1 "k8s.io/api/storage/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

const badge = "vela:cluster-scoped:payments-api"

func class(name string) *storagev1.StorageClass {
	return &storagev1.StorageClass{ObjectMeta: metav1.ObjectMeta{Name: name}, Provisioner: "x"}
}

type fakeRules struct {
	allows func(ctx context.Context, project, cluster string, r Request) accessrules.ClusterScopedGrant
}

func (f fakeRules) Allows(ctx context.Context, project, cluster string, r Request) accessrules.ClusterScopedGrant {
	return f.allows(ctx, project, cluster, r)
}

func (f fakeRules) TenantOf(_ context.Context, namespace string) string {
	return map[string]string{"payments-api": "payments", "payments-batch": "payments", "search-indexer": "search"}[namespace]
}

func TestTheGroupIsAssertedOnlyForWhatARuleAllows(t *testing.T) {
	part, err := accessrules.Parse("vela-system", "rules", accessrules.TemplateClusterScopedAccess, []byte(`{"rules":[
		{"name":"storage","tenants":["payments"],"clusters":["dev"],"enforceTenantPrefix":true,"write":[{"kind":"StorageClass.v1.storage.k8s.io","names":["*"]}],"read":["Node.v1"]},
		{"name":"others","namespaces":{"names":["payments-api"]},"write":["PriorityClass.v1.scheduling.k8s.io"]}]}`))
	require.NoError(t, err)
	rules := accessrules.NewSet(part)
	by := fakeRules{allows: func(_ context.Context, project, cluster string, r Request) accessrules.ClusterScopedGrant {
		return rules.ClusterScopedRequest(time.Now(), renderscope.Namespace{Name: project, Annotations: map[string]string{
			accessrules.AnnotationProjectRef: "payments/api", accessrules.AnnotationTenantChain: "payments", accessrules.AnnotationClusterScopedRules: "storage"}},
			cluster, r.Kind, r.Name)
	}}
	var groups []string
	seen := func(ctx context.Context) {
		groups = nil
		if u, ok := request.UserFrom(ctx); ok {
			groups = u.GetGroups()
		}
	}
	inner := interceptor.NewClient(fake.NewClientBuilder().WithScheme(common.Scheme).Build(), interceptor.Funcs{
		Get: func(ctx context.Context, _ client.WithWatch, key client.ObjectKey, o client.Object, _ ...client.GetOption) error {
			if ActsAsProject(ctx) {
				seen(ctx)
			}
			o.SetName(key.Name)
			o.SetLabels(map[string]string{access.LabelTenant: "payments"})
			return nil
		},
		List: func(ctx context.Context, _ client.WithWatch, _ client.ObjectList, _ ...client.ListOption) error {
			seen(ctx)
			return nil
		},
		Create: func(ctx context.Context, _ client.WithWatch, _ client.Object, _ ...client.CreateOption) error {
			seen(ctx)
			return nil
		},
		Update: func(ctx context.Context, _ client.WithWatch, _ client.Object, _ ...client.UpdateOption) error {
			seen(ctx)
			return nil
		},
		Patch: func(ctx context.Context, _ client.WithWatch, _ client.Object, _ client.Patch, _ ...client.PatchOption) error {
			seen(ctx)
			return nil
		},
		Delete: func(ctx context.Context, _ client.WithWatch, _ client.Object, _ ...client.DeleteOption) error {
			seen(ctx)
			return nil
		},
		DeleteAllOf: func(ctx context.Context, _ client.WithWatch, _ client.Object, _ ...client.DeleteAllOfOption) error {
			seen(ctx)
			return nil
		},
		SubResourcePatch: func(ctx context.Context, _ client.Client, _ string, _ client.Object, _ client.Patch, _ ...client.SubResourcePatchOption) error {
			seen(ctx)
			return nil
		},
	})
	c := NewClient(inner, by)
	who := func(name string) context.Context {
		return multicluster.WithCluster(request.WithUser(context.Background(), &user.DefaultInfo{Name: name, Groups: []string{"vela:tenant:payments"}}), "dev")
	}
	project := who(access.ServiceAccountUser("payments-api", access.ProjectServiceAccount))
	asserted := func(what string, want bool, err error) {
		t.Helper()
		require.NoError(t, err)
		if want {
			require.Equal(t, []string{"vela:tenant:payments", badge}, groups, what)
		} else {
			require.NotContains(t, groups, badge, what)
		}
	}
	patch := client.RawPatch("application/merge-patch+json", []byte(`{}`))
	mine, theirs := class("payments-fast"), class("search-fast")
	asserted("create", true, c.Create(project, mine))
	asserted("update", true, c.Update(project, mine))
	asserted("patch", true, c.Patch(project, mine, patch))
	asserted("delete", true, c.Delete(project, mine))
	asserted("get by key", true, c.Get(project, client.ObjectKey{Name: "payments-fast"}, &storagev1.StorageClass{}))
	u := &unstructured.Unstructured{}
	u.SetAPIVersion("storage.k8s.io/v1")
	u.SetKind("StorageClass")
	u.SetName("payments-fast")
	asserted("unstructured", true, c.Create(project, u))

	asserted("another's name", false, c.Create(project, theirs))
	asserted("another's name, read", false, c.Get(project, client.ObjectKey{Name: "search-fast"}, &storagev1.StorageClass{}))
	asserted("a name the API server makes up", false, c.Create(project, &storagev1.StorageClass{ObjectMeta: metav1.ObjectMeta{GenerateName: "payments-"}}))
	asserted("every one", false, c.List(project, &storagev1.StorageClassList{}))
	asserted("all at once", false, c.DeleteAllOf(project, &storagev1.StorageClass{}))
	asserted("a subresource", false, c.Status().Patch(project, mine, patch))
	asserted("another cluster", false, c.Create(multicluster.WithCluster(project, "prod"), mine))
	asserted("a kind only read", true, c.List(project, &corev1.NodeList{}))
	asserted("a kind only read, written", false, c.Update(project, &corev1.Node{ObjectMeta: metav1.ObjectMeta{Name: "payments-n"}}))
	asserted("a namespaced object", false, c.Create(project, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "payments-fast"}}))
	asserted("a person", false, c.Create(who("nuala"), mine))
	asserted("another ServiceAccount of the project's", false, c.Create(who(access.ServiceAccountUser("payments-api", "default")), mine))
	asserted("KubeVela itself", false, c.Create(context.Background(), mine))
	require.Equal(t, badge, access.ClusterScopedGroup("payments-api"))
}

// The rules are read with the same client, a Namespace among what they read, and that read asks for nothing itself.
func TestReadingTheRulesIsKubeVelasOwn(t *testing.T) {
	asks := 0
	var c client.Client
	c = NewClient(fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api"}}).Build(),
		fakeRules{allows: func(ctx context.Context, project, _ string, _ Request) accessrules.ClusterScopedGrant {
			if asks++; asks > 1 {
				return accessrules.ClusterScopedNone
			}
			cluster, _ := multicluster.ClusterFrom(ctx)
			require.Equal(t, multicluster.Local, cluster, "the rules are the hub's")
			require.False(t, ActsAsProject(ctx))
			require.NoError(t, c.Get(ctx, client.ObjectKey{Name: project}, &corev1.Namespace{}))
			return accessrules.ClusterScopedWrite
		}})
	ctx := multicluster.WithCluster(request.WithUser(context.Background(), &user.DefaultInfo{Name: access.ServiceAccountUser("payments-api", access.ProjectServiceAccount)}), "dev")
	require.NoError(t, c.Create(ctx, class("payments-fast")))
	require.Equal(t, 1, asks)
}

// A rule for a name says nothing of whose object has it.
func TestAProjectReachesOnlyItsOwnTenantsObjects(t *testing.T) {
	labelled := func(name string, labels map[string]string) *storagev1.StorageClass {
		c := class(name)
		c.Labels = labels
		return c
	}
	existing := func() client.Client {
		return fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
			labelled("mine", map[string]string{access.LabelTenant: "payments"}),
			labelled("siblings", map[string]string{"app.oam.dev/namespace": "payments-batch"}),
			labelled("theirs", map[string]string{access.LabelTenant: "search", "app.oam.dev/namespace": "search-indexer"}),
			labelled("theirs-by-app", map[string]string{"app.oam.dev/namespace": "search-indexer"}),
			labelled("platforms", nil)).Build()
	}
	ctx := multicluster.WithCluster(request.WithUser(context.Background(), &user.DefaultInfo{Name: access.ServiceAccountUser("payments-api", access.ProjectServiceAccount)}), "dev")
	patch := client.RawPatch("application/merge-patch+json", []byte(`{"metadata":{"labels":{"tenant.oam.dev/name":"payments"}}}`))
	for name, own := range map[string]bool{"mine": true, "siblings": true, "theirs": false, "theirs-by-app": false, "platforms": false} {
		for verb, do := range map[string]func(c client.Client) error{
			"get": func(c client.Client) error {
				return c.Get(ctx, client.ObjectKey{Name: name}, &storagev1.StorageClass{})
			},
			"update": func(c client.Client) error {
				o := class(name)
				o.ResourceVersion = "999" // what the fake client gives what it is built with
				return c.Update(ctx, o)
			},
			"patch":  func(c client.Client) error { return c.Patch(ctx, class(name), patch) },
			"delete": func(c client.Client) error { return c.Delete(ctx, class(name)) },
		} {
			inner := existing()
			c := NewClient(inner, fakeRules{allows: func(context.Context, string, string, Request) accessrules.ClusterScopedGrant {
				return accessrules.ClusterScopedWrite
			}})
			err := do(c)
			require.Equal(t, own, err == nil, "%s %s: %v", verb, name, err)
			if own {
				continue
			}
			require.True(t, apierrors.IsForbidden(err), "%s %s: %v", verb, name, err)
			require.NotContains(t, err.Error(), "search", "whose it is is not told")
			left := &storagev1.StorageClass{}
			require.NoError(t, inner.Get(context.Background(), client.ObjectKey{Name: name}, left))
			require.NotEqual(t, "payments", left.Labels[access.LabelTenant])
		}
	}
	c := NewClient(existing(), fakeRules{allows: func(context.Context, string, string, Request) accessrules.ClusterScopedGrant {
		return accessrules.ClusterScopedWrite
	}})
	made := class("new")
	made.Labels = map[string]string{access.LabelTenant: "search"}
	require.NoError(t, c.Create(ctx, made))
	got := &storagev1.StorageClass{}
	require.NoError(t, c.Get(ctx, client.ObjectKey{Name: "new"}, got))
	require.Equal(t, "payments", got.Labels[access.LabelTenant], "marked with who made it, whatever it says")
	require.True(t, apierrors.IsNotFound(c.Get(ctx, client.ObjectKey{Name: "none"}, got)))

	reads := NewClient(existing(), fakeRules{allows: func(context.Context, string, string, Request) accessrules.ClusterScopedGrant {
		return accessrules.ClusterScopedRead
	}})
	require.NoError(t, reads.Get(ctx, client.ObjectKey{Name: "theirs"}, got), "a kind opened to reading is read whoever made it")
}

// The rules are read with the client that asks them, so a project's request that finds them due must not read them as the
// project.
func TestTheRulesAreReadAsKubeVelaWhoeverAsks(t *testing.T) {
	var as []string
	c := NewClient(interceptor.NewClient(fake.NewClientBuilder().WithScheme(common.Scheme).Build(), interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, o ...client.ListOption) error {
			if u, ok := request.UserFrom(ctx); ok && u != nil {
				as = append(as, u.GetName())
			}
			return c.List(ctx, l, o...)
		},
	}), InForce{})
	prev := accessrules.Default
	t.Cleanup(func() { accessrules.Default = prev })
	accessrules.Default = accessrules.NewStore(func() client.Reader { return c }, time.Minute, nil)
	accessrules.Default.Tenancy = func(ctx context.Context, _ string) map[string]string {
		if ActsAsProject(ctx) {
			as = append(as, "tenancy")
		}
		return nil
	}
	project := request.WithUser(context.Background(), &user.DefaultInfo{Name: "system:serviceaccount:payments-api" + suffix})
	done := make(chan struct{})
	go func() {
		defer close(done)
		accessrules.Default.CrossNamespace(project, renderscope.Read, renderscope.Namespace{Name: "payments-api"},
			renderscope.Namespace{Name: "payments-batch"}, corev1.SchemeGroupVersion.WithKind("ConfigMap").GroupKind())
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("reading the rules waits on itself")
	}
	require.Empty(t, as, "read as the project")
}
