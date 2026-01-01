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

	"github.com/stretchr/testify/require"
	admissionv1 "k8s.io/api/admissionregistration/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	crdv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// ownHub is what a cluster with Tenants of its own has: their CRD, its policies, and its bindings.
func ownHub() []client.Object {
	pols, _ := tenancy.Policies([]string{"system:serviceaccount:vela-system:inner"})
	objs := []client.Object{
		&crdv1.CustomResourceDefinition{ObjectMeta: metav1.ObjectMeta{Name: "tenants.core.oam.dev"}},
		&rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: "inner-app", Name: "vela-deployer:inner-app", Labels: map[string]string{tenancy.LabelEnvBinding: "true", tenancy.LabelManaged: "true"}}},
		&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "vela-cluster-scoped:inner-app", Labels: map[string]string{tenancy.LabelPlatformRule: "true"}}},
	}
	for i := range pols {
		objs = append(objs, &pols[i])
	}
	return objs
}

func TestAClusterWithTenantsOfItsOwnIsLeftAlone(t *testing.T) {
	st, plan := deploysTo(fleetOf("dev", "inner"))
	f := newFleet(map[string][]client.Object{"dev": {itsNamespace(st, plan, "dev")}, "inner": ownHub()})
	inner := multicluster.ContextWithClusterName(context.Background(), "inner")
	exempt := func() string {
		var p admissionv1.ValidatingAdmissionPolicy
		require.NoError(t, f.Get(inner, client.ObjectKey{Name: tenancy.SpokePolicyName}, &p))
		return p.Spec.Validations[0].Expression
	}
	was := exempt()
	problems, withheld := (&Reconciler{Client: f}).syncSpokes(context.Background(), st, plan, nil)
	require.Empty(t, problems, "nothing is wrong with the cluster")
	require.True(t, withheld)

	require.NoError(t, f.Get(inner, client.ObjectKey{Namespace: "inner-app", Name: "vela-deployer:inner-app"}, &rbacv1.RoleBinding{}), "its own bindings")
	require.NoError(t, f.Get(inner, client.ObjectKey{Name: "vela-cluster-scoped:inner-app"}, &rbacv1.ClusterRole{}), "its own grants")
	require.Equal(t, was, exempt(), "its policy lets past whom it did")
	var roles rbacv1.ClusterRoleList
	require.NoError(t, f.List(inner, &roles))
	require.Len(t, roles.Items, 1, "nothing is written there")

	res := plan.Projects["t-web"]
	require.Equal(t, []string{"dev/t-web"}, res.Destinations)
	require.Equal(t, []string{"dev/t-web"}, res.EnvironmentDestinations[v1alpha1.DefaultEnvironment])
	require.Len(t, res.Problems, 1)
	require.Contains(t, res.Problems[0].Reason, "cluster inner runs its own Tenants")
	require.Contains(t, res.EnvironmentMessages[v1alpha1.DefaultEnvironment], "cluster inner runs its own Tenants")
}

// A project's own cluster is among its environments without anyone asking, so its running Tenants is no fault of theirs.
func TestAProjectsOwnClusterWithTenantsIsNoProblem(t *testing.T) {
	clusters := fleetOf("inner")
	clusters[1].Project = "t-web"
	st, plan := deploysTo(clusters)
	f := newFleet(map[string][]client.Object{"inner": ownHub()})
	_, withheld := (&Reconciler{Client: f}).syncSpokes(context.Background(), st, plan, nil)
	require.True(t, withheld)
	res := plan.Projects["t-web"]
	require.Empty(t, res.Destinations)
	require.Empty(t, res.Problems)
	require.Contains(t, res.EnvironmentMessages[v1alpha1.DefaultEnvironment], "cluster inner runs its own Tenants")
}

// The CRD alone comes with KubeVela, Tenants on or off, and the policy alone is what turning them off left.
func TestAClusterWithNoTenantsOfItsOwnIsSetUp(t *testing.T) {
	for i, objs := range [][]client.Object{ownHub()[:1], ownHub()[3:]} {
		own, err := tenancy.RunsItsOwnTenants(context.Background(), newFleet(map[string][]client.Object{"local": objs, "": objs}))
		require.NoError(t, err)
		require.False(t, own, i)
	}
}
