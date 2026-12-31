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
	crdv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const ownClusterTemplate = `output: {apiVersion: "core.oam.dev/v1beta1", kind: "SpokeCluster", metadata: name: "x", spec: size: parameter.size}
outputs: values: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "values"}
parameter: size: *"small" | string`

// spokeClusterCRD is the kind as far as a hub without the cluster controllers needs it.
func spokeClusterCRD() *crdv1.CustomResourceDefinition {
	keep := true
	return &crdv1.CustomResourceDefinition{ObjectMeta: metav1.ObjectMeta{Name: "spokeclusters.core.oam.dev"}, Spec: crdv1.CustomResourceDefinitionSpec{
		Group: "core.oam.dev", Scope: crdv1.NamespaceScoped, Names: crdv1.CustomResourceDefinitionNames{Kind: "SpokeCluster", ListKind: "SpokeClusterList", Plural: "spokeclusters", Singular: "spokecluster"},
		Versions: []crdv1.CustomResourceDefinitionVersion{{Name: "v1beta1", Served: true, Storage: true,
			Schema: &crdv1.CustomResourceValidation{OpenAPIV3Schema: &crdv1.JSONSchemaProps{Type: "object", XPreserveUnknownFields: &keep}}}}}}
}

func (e *setupEnv) spoke(name string) *unstructured.Unstructured {
	e.t.Helper()
	sc := newSpokeCluster()
	err := e.admin.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: name}, sc)
	if apierrors.IsNotFound(err) {
		return nil
	}
	require.NoError(e.t, err)
	return sc
}

func TestAProjectsClusterFromItsBlueprint(t *testing.T) {
	e := startSetup(t)
	ctx := context.Background()
	e.create(spokeClusterCRD())
	eventually(t, "the SpokeCluster kind is served", func() error {
		l := &unstructured.UnstructuredList{}
		l.SetGroupVersionKind(spokeClusterGVK.GroupVersion().WithKind("SpokeClusterList"))
		return e.admin.List(ctx, l)
	})
	def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "own-cluster"}, Spec: v1beta1.ComponentDefinitionSpec{
		Workload:  common.WorkloadTypeDescriptor{Type: "autodetects.core.oam.dev"},
		Schematic: &common.Schematic{CUE: &common.CUE{Template: ownClusterTemplate}}}}
	e.create(def)
	e.defRevision(def, 1)
	makes := common.ApplicationComponent{Name: "cluster", Type: "own-cluster", Properties: raw(`{}`)}
	tenant := func(name string, policy v1alpha1.DeletionPolicy) *v1alpha1.Tenant {
		return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{DeletionPolicy: policy}}
	}
	project := func(tenant, name string) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-" + tenant, Name: name}}
	}
	e.create(plane("own", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(makes)}), plane("wrong", "1.0.0", "", v1alpha1.PlaneScopes{Tenant: scope(makes)}),
		blueprint("customer", "1.0.0", inBlueprint("own", "1.0.0")), blueprint("wrong", "1.0.0", inBlueprint("wrong", "1.0.0")),
		tenant("acorn", v1alpha1.DeletionPolicyDelete), tenant("birch", v1alpha1.DeletionPolicyRetain), tenant("other", v1alpha1.DeletionPolicyDelete),
		project("acorn", "production"), project("birch", "production"), project("other", "app"))
	for name, bp := range map[string]string{"acorn": "customer", "birch": "customer", "other": "wrong"} {
		e.changeTenant(name, func(t *v1alpha1.Tenant) { t.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: bp} })
	}
	e.pass()
	for _, name := range []string{"acorn", "birch"} {
		// What the cluster controllers do: hold it while it is removed, and register it.
		sc := e.spoke(name + "-production-cluster")
		require.NotNil(t, sc, "%+v", e.tenant(name).Status)
		require.Equal(t, name+"-production", sc.GetLabels()[tenancy.LabelProject])
		sc.SetFinalizers([]string{"cluster.oam.dev/removal"})
		require.NoError(t, e.admin.Update(ctx, sc))
		s := joined(sc.GetName())
		s.Annotations = map[string]string{annotationSpokeOwner: "vela-system/" + sc.GetName()}
		s.Labels["region"] = "eu"
		e.create(s)
	}
	e.changeTenant("other", func(t *v1alpha1.Tenant) {
		t.Spec.AllowedDestinations = []v1alpha1.DestinationSelector{{ClusterSelector: &metav1.LabelSelector{}, Envs: []string{"*"}}}
	})
	e.pass()

	t.Run("only a project's plane makes one", func(t *testing.T) {
		require.Contains(t, ready(e.tenant("other")).Message, "only a plane in vela-system")
	})
	t.Run("only its project deploys to it", func(t *testing.T) {
		require.Equal(t, []string{"acorn-production-cluster/acorn-production"}, e.project("acorn/production").Status.Destinations)
		require.Equal(t, []string{"birch-production-cluster/birch-production"}, e.project("birch/production").Status.Destinations)
		require.Empty(t, e.project("other/app").Status.Destinations)
	})
	t.Run("removing the project waits for it, then takes the rest", func(t *testing.T) {
		require.NoError(t, e.admin.Delete(ctx, e.project("acorn/production")))
		e.pass()
		sc := e.spoke("acorn-production-cluster")
		require.NotNil(t, sc)
		require.NotNil(t, sc.GetDeletionTimestamp(), "it is asked to go")
		p := e.project("acorn/production")
		c := findCondition(p.Status.Conditions, "Ready")
		require.Equal(t, "WaitingForCluster", c.Reason)
		require.Contains(t, c.Message, "acorn-production-cluster")
		require.NotNil(t, e.cm("acorn-production", "values"), "what it is made from stays until it has gone")
		require.Nil(t, e.namespace("acorn-production").DeletionTimestamp)

		sc.SetFinalizers(nil)
		require.NoError(t, e.admin.Update(ctx, sc))
		e.pass()
		require.Nil(t, e.spoke("acorn-production-cluster"))
		require.Nil(t, e.cm("acorn-production", "values"))
		require.NotNil(t, e.namespace("acorn-production").DeletionTimestamp)
		require.True(t, apierrors.IsNotFound(e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-acorn", Name: "production"}, &v1alpha1.Project{})))
	})
	t.Run("one that is kept is the Platform's alone", func(t *testing.T) {
		require.NoError(t, e.admin.Delete(ctx, e.project("birch/production")))
		e.pass()
		require.True(t, apierrors.IsNotFound(e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-birch", Name: "production"}, &v1alpha1.Project{})), "nothing to wait for")
		sc := e.spoke("birch-production-cluster")
		require.NotNil(t, sc)
		require.Nil(t, sc.GetDeletionTimestamp())
		require.Empty(t, sc.GetLabels()[tenancy.LabelProject])
		require.Empty(t, e.project("other/app").Status.Destinations, "though its selector takes every cluster")

		notes := sc.GetAnnotations()
		delete(notes, tenancy.AnnotationLeftBy)
		sc.SetAnnotations(notes)
		require.NoError(t, e.admin.Update(ctx, sc))
		e.pass()
		require.Equal(t, []string{"birch-production-cluster/other-app"}, e.project("other/app").Status.Destinations, "until a hub admin says so")
	})
}
