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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
)

// owning is a hub where Tenants t and u, and the Platform, each have a project, and cluster own is t-web's.
func owning(allowed ...v1alpha1.DestinationSelector) State {
	st := State{Tenants: map[string]*v1alpha1.Tenant{}, Projects: map[string]*v1alpha1.Project{}, Bound: map[string][]string{}, Environments: map[string][]v1alpha1.EnvironmentStatus{},
		Roles:    kepState().Roles,
		Clusters: []roles.Cluster{{Name: "local"}, {Name: "own", Labels: map[string]string{"size": "small"}, Project: "t-web"}, {Name: "left", Project: roles.NoProject}, {Name: "shared"}}}
	st.Tenants[PlatformTenant()] = &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: PlatformTenant()}}
	for _, name := range []string{"t", "u"} {
		st.Tenants[name] = &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{AllowedDestinations: allowed}}
	}
	add := func(tenant, name string) {
		p := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace(tenant), Name: name}}
		ns := ProjectNamespace(p)
		st.Projects[ns], st.Bound[ns] = p, []string{tenant}
		st.Environments[ns] = []v1alpha1.EnvironmentStatus{{Name: v1alpha1.DefaultEnvironment, Namespace: ns, Phase: v1alpha1.NamespaceReady}}
	}
	add("t", "web")
	add("t", "api")
	add("u", "web")
	return st
}

func TestAProjectsOwnClusterIsItsAlone(t *testing.T) {
	everywhere := v1alpha1.DestinationSelector{ClusterSelector: &metav1.LabelSelector{}, Envs: []string{"*"}}
	named := v1alpha1.DestinationSelector{Clusters: []string{"own", "left"}, Envs: []string{"*"}}

	t.Run("allowed with nothing listed", func(t *testing.T) {
		p := Compute(owning())
		require.Equal(t, []string{"own/t-web"}, p.Projects["t-web"].Destinations)
		require.Empty(t, p.Projects["t-web"].Problems)
		require.Empty(t, p.Projects["t-api"].Destinations, "another project of the same Tenant")
		require.Empty(t, p.Projects["u-web"].Destinations)
	})
	t.Run("no selector or name takes it in for another", func(t *testing.T) {
		p := Compute(owning(everywhere, named))
		require.Equal(t, []string{"own/t-web", "shared/t-web"}, p.Projects["t-web"].Destinations)
		require.Equal(t, []string{"shared/t-api"}, p.Projects["t-api"].Destinations)
		require.Equal(t, []string{"shared/u-web"}, p.Projects["u-web"].Destinations)
	})
	t.Run("nor does the project naming it", func(t *testing.T) {
		st := owning(everywhere, named)
		u := &st.Projects["u-web"].Spec
		u.Clusters = []string{"own", "shared"}
		u.AllowedDestinations = []v1alpha1.DestinationSelector{{Clusters: []string{"own"}, Envs: []string{"u-web"}}}
		p := Compute(st)
		require.Equal(t, []string{"shared/u-web"}, p.Projects["u-web"].Destinations)
		require.NotEmpty(t, p.Projects["u-web"].Problems)
	})
	t.Run("its own clusters may leave it out", func(t *testing.T) {
		st := owning(everywhere)
		st.Projects["t-web"].Spec.Clusters = []string{"shared"}
		require.Equal(t, []string{"shared/t-web"}, Compute(st).Projects["t-web"].Destinations)
	})
	t.Run("a namespace that is not its environment is still for its Tenants to allow", func(t *testing.T) {
		st := owning()
		st.Projects["t-web"].Spec.AllowedDestinations = []v1alpha1.DestinationSelector{{Clusters: []string{"own"}, Envs: []string{"kube-system"}}}
		p := Compute(st).Projects["t-web"]
		require.Equal(t, []string{"own/t-web"}, p.Destinations)
		require.NotEmpty(t, p.Problems)
	})
	t.Run("the Platform is unaffected", func(t *testing.T) {
		st := owning()
		plat := &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: PlatformTenant(), Name: "ops"}, Spec: v1alpha1.ProjectSpec{
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"own", "left"}, Envs: []string{"tools"}}}}}
		ns := ProjectNamespace(plat)
		st.Projects[ns], st.Bound[ns] = plat, []string{PlatformTenant()}
		require.Equal(t, []string{"left/tools", "own/tools"}, Compute(st).Projects[ns].Destinations)
	})
}

func TestWhoseClusterItIs(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(s))
	s.AddKnownTypeWithName(SpokeClusterGVK, &unstructured.Unstructured{})
	s.AddKnownTypeWithName(SpokeClusterGVK.GroupVersion().WithKind("SpokeClusterList"), &unstructured.UnstructuredList{})
	var objs []client.Object
	secret := func(name string, notes map[string]string) {
		objs = append(objs, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name, Annotations: notes, Labels: map[string]string{"cluster.core.oam.dev/cluster-credential-type": "X509Certificate"}}})
	}
	registered := func(name string, labels, notes map[string]string) {
		sc := &unstructured.Unstructured{}
		sc.SetGroupVersionKind(SpokeClusterGVK)
		sc.SetNamespace("vela-system")
		sc.SetName(name)
		sc.SetLabels(labels)
		sc.SetAnnotations(notes)
		objs = append(objs, sc)
		secret(name, map[string]string{AnnotationSpokeOwner: "vela-system/" + name})
	}
	registered("a-own", map[string]string{LabelPlane: "vela-system.cluster", LabelProject: "t-web"}, nil)
	registered("b-left", nil, map[string]string{AnnotationLeftBy: "t"})
	registered("c-shared", nil, nil)
	registered("d-taken-up", map[string]string{LabelPlane: "vela-system.cluster", LabelProject: "t-web"}, map[string]string{AnnotationLeftBy: "t"})
	registered("e-claimed", map[string]string{LabelProject: "t-web"}, nil)
	secret("f-joined", nil)
	secret("g-lost", map[string]string{AnnotationSpokeOwner: "vela-system/gone"})
	secret("h-kept", map[string]string{AnnotationSpokeOwner: "vela-system/gone", annotationSpokePolicy: "orphan"})
	got, err := JoinedClusters(context.Background(), fake.NewClientBuilder().WithScheme(s).WithObjects(objs...).Build())
	require.NoError(t, err)
	whose := map[string]string{}
	for _, c := range got {
		whose[c.Name] = c.Project
	}
	require.Equal(t, map[string]string{"local": "", "a-own": "t-web", "b-left": roles.NoProject, "c-shared": "", "d-taken-up": "t-web",
		"e-claimed": "", "f-joined": "", "g-lost": roles.NoProject, "h-kept": ""}, whose)
	require.Equal(t, "local", got[0].Name)
}
