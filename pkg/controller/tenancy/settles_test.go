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
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// The informers' cache lists objects in no fixed order. A pass that let the order show in what it writes would change
// something every time, and each write sets off the next pass.
func TestAPassInStepWritesNothingWhateverTheOrder(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	var writes []string
	note := func(verb string, o client.Object) {
		writes = append(writes, fmt.Sprintf("%s %T %s/%s", verb, o, o.GetNamespace(), o.GetName()))
	}
	base, err := client.NewWithWatch(e.cfg, client.Options{Scheme: e.scheme})
	require.NoError(t, err)
	e.r.Client = interceptor.NewClient(base, interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
			if err := c.List(ctx, l, opts...); err != nil {
				return err
			}
			items, err := meta.ExtractList(l)
			if err != nil {
				return err
			}
			rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
			return meta.SetList(l, items)
		},
		Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			note("update", o)
			return c.Update(ctx, o, opts...)
		},
		Patch: func(ctx context.Context, c client.WithWatch, o client.Object, p client.Patch, opts ...client.PatchOption) error {
			note("patch", o)
			return c.Patch(ctx, o, p, opts...)
		},
		Delete: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.DeleteOption) error {
			note("delete", o)
			return c.Delete(ctx, o, opts...)
		},
		SubResourceUpdate: func(ctx context.Context, c client.Client, sub string, o client.Object, opts ...client.SubResourceUpdateOption) error {
			note("update "+sub+" of", o)
			return c.SubResource(sub).Update(ctx, o, opts...)
		},
	})

	require.NoError(t, client.IgnoreAlreadyExists(e.admin.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: multicluster.ClusterGatewaySecretNamespace}})))
	var clusters []string
	for i := range 8 {
		clusters = append(clusters, fmt.Sprintf("c%d", i))
		e.create(&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: multicluster.ClusterGatewaySecretNamespace, Name: clusters[i],
			Labels: map[string]string{clustercommon.LabelKeyClusterCredentialType: "ServiceAccountToken", "region": "eu"}}})
	}
	for i := range 6 {
		e.create(role(fmt.Sprintf("extra%d", i)))
	}
	for i := range 3 {
		tn := fmt.Sprintf("t%d", i)
		e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: tn}, Spec: v1alpha1.TenantSpec{
			Admins: []v1alpha1.TenantAdmin{{Subject: group(tn + "-leads")}}, Grants: []string{"extra3", "extra1", "extra2"},
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: clusters, Envs: []string{tn + "-*"}}}}})
		for j := range 3 {
			e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-" + tn, Name: fmt.Sprintf("p%d", j)}, Spec: v1alpha1.ProjectSpec{
				Members:      []v1alpha1.Member{{Subject: group("devs"), Role: "developer"}, {Subject: group("ops"), Role: "operator"}},
				Environments: []v1alpha1.ProjectEnvironment{{Name: "prod"}, {Name: "dev", Clusters: clusters[:5]}},
				Targets:      []v1alpha1.Target{{Name: "all", Clusters: clusters}}}})
		}
	}
	e.reconcile()
	e.reconcile()

	var ps v1alpha1.ProjectList
	require.NoError(t, e.admin.List(ctx, &ps, client.InNamespace("vela-tenant-t1")))
	require.Greater(t, len(ps.Items[0].Status.Environments[0].Destinations), 5, "the projects are on enough clusters for order to show: %+v", ps.Items[0].Status)
	for range 5 {
		writes = nil
		_, err := e.r.Reconcile(ctx, everything)
		require.NoError(t, err)
		require.Empty(t, writes)
	}
}
