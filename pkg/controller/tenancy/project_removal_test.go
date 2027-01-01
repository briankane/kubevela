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
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

const heldByTest = "example.com/held"

func (e *env) app(ns, name string) *v1beta1.Application {
	e.t.Helper()
	a := &v1beta1.Application{}
	err := e.admin.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: name}, a)
	if apierrors.IsNotFound(err) {
		return nil
	}
	require.NoError(e.t, err)
	return a
}

// letGo has an Application finish removing itself.
func (e *env) letGo(ns, name string) {
	e.t.Helper()
	a := e.app(ns, name)
	require.NotNil(e.t, a)
	a.Finalizers = nil
	require.NoError(e.t, e.admin.Update(context.Background(), a))
}

func TestRemovingAProjectRemovesItsApplicationsFirst(t *testing.T) {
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
	shares := cm("shared", `{"name":"shared"}`)
	tenant := func(name string, policy v1alpha1.DeletionPolicy) *v1alpha1.Tenant {
		return &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{DeletionPolicy: policy,
			Admins: []v1alpha1.TenantAdmin{{Subject: group(name + "-leads")}}}}
	}
	project := func(tenant string) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-" + tenant, Name: "app"},
			Spec: v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Subject: group(tenant + "-app-admins"), Role: v1alpha1.ProjectRoleAdmin}}}}
	}
	e.create(plane("own", "1.0.0", "", v1alpha1.PlaneScopes{Tenant: scope(shares), Project: scope(makes)}), blueprint("customer", "1.0.0", inBlueprint("own", "1.0.0")),
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "acorn-legacy"}},
		tenant("acorn", v1alpha1.DeletionPolicyDelete), tenant("birch", v1alpha1.DeletionPolicyRetain), tenant("cedar", v1alpha1.DeletionPolicyDelete))
	acorn := project("acorn")
	acorn.Spec.Environments = []v1alpha1.ProjectEnvironment{{Name: "legacy", Namespace: "acorn-legacy"}}
	e.create(acorn, project("birch"), project("cedar"))
	for _, name := range []string{"acorn", "birch", "cedar"} {
		e.changeTenant(name, func(t *v1alpha1.Tenant) { t.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "customer"} })
	}
	e.pass()
	spec := v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "web", Type: "cm"}}}
	for _, name := range []string{"acorn", "birch", "cedar"} {
		sc := e.spoke(name + "-app-cluster")
		require.NotNil(t, sc, "%+v", e.tenant(name).Status)
		sc.SetFinalizers([]string{"cluster.oam.dev/removal"})
		require.NoError(t, e.admin.Update(ctx, sc))
		e.create(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: name + "-app", Name: "web", Finalizers: []string{heldByTest}}, Spec: spec})
	}
	e.create(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "acorn-legacy", Name: "old", Finalizers: []string{heldByTest}}, Spec: spec})
	why := func(name string) metav1.Condition {
		c := findCondition(e.project(name+"/app").Status.Conditions, "Ready")
		require.NotNil(t, c)
		return *c
	}

	t.Run("its Applications are asked to go, and all they need stays", func(t *testing.T) {
		bound := e.bindings("acorn-app")
		require.NotEmpty(t, bound[tenancy.RoleDeployer])
		require.NoError(t, e.admin.Delete(ctx, e.project("acorn/app")))
		e.pass()
		require.NotNil(t, e.app("acorn-app", "web").DeletionTimestamp)
		require.NotNil(t, e.app("acorn-legacy", "old").DeletionTimestamp, "in the namespace its environment adopted too")
		require.Equal(t, "WaitingForApplications", why("acorn").Reason)
		require.Contains(t, why("acorn").Message, "acorn-app/web")
		require.Contains(t, why("acorn").Message, "acorn-legacy/old")
		require.Nil(t, e.spoke("acorn-app-cluster").GetDeletionTimestamp(), "its cluster, which they may be on")
		require.NotNil(t, e.cm("acorn-app", "values"), "what its planes made")
		require.Nil(t, e.namespace("acorn-app").DeletionTimestamp)
		require.Equal(t, bound, e.bindings("acorn-app"), "the rights of its people and of what it runs")
	})
	t.Run("what holds an Application is said", func(t *testing.T) {
		a := e.app("acorn-app", "web")
		a.Status.SetConditions(condition.Condition{Type: "RemovalHeld", Status: corev1.ConditionTrue, Reason: "WaitingForOperation", Message: "Operation backup is running", LastTransitionTime: metav1.Now()})
		require.NoError(t, e.admin.Status().Update(ctx, a))
		e.pass()
		require.Contains(t, why("acorn").Message, "acorn-app/web (Operation backup is running)")
	})
	t.Run("then its cluster goes", func(t *testing.T) {
		e.letGo("acorn-legacy", "old")
		e.pass()
		require.Equal(t, "WaitingForApplications", why("acorn").Reason, "one is still there")
		e.letGo("acorn-app", "web")
		e.pass()
		require.NotNil(t, e.spoke("acorn-app-cluster").GetDeletionTimestamp())
		require.Equal(t, "WaitingForCluster", why("acorn").Reason)
		require.Nil(t, e.namespace("acorn-app").DeletionTimestamp)
	})
	says := func(name, message string) {
		sc := e.spoke(name + "-app-cluster")
		require.NoError(t, unstructured.SetNestedField(sc.Object, message, "status", "health", "message"))
		require.NoError(t, e.admin.Update(ctx, sc))
		e.pass()
	}
	agreed := func(name string) string {
		return e.spoke(name + "-app-cluster").GetAnnotations()["cluster.oam.dev/delete-data"]
	}
	t.Run("what holds the cluster is said, where it is the project's own", func(t *testing.T) {
		says("acorn", `deletion blocked: data would be lost: db/records-1: the annotation cluster.oam.dev/delete-data: "true" overrides this`)
		require.Contains(t, why("acorn").Message, "data would be lost: db/records-1")
		require.Contains(t, why("acorn").Message, tenancy.AnnotationDeleteData)
		require.NotContains(t, why("acorn").Message, "cluster.oam.dev/delete-data", "which nobody may write there")
		says("acorn", `deletion blocked: cluster globex-billing requires it: the annotation cluster.oam.dev/break-requirements: "true" overrides this`)
		require.NotContains(t, why("acorn").Message, "globex")
		require.Contains(t, why("acorn").Message, "a hub admin")
	})
	t.Run("an Operation that has let the cluster go is not what holds it", func(t *testing.T) {
		const waits = "deletion blocked: waits for Operation vela-system/remove-acorn"
		at := time.Now().Add(-time.Minute)
		stands := func(held, message string, changed, said time.Time) string {
			sc := e.spoke("acorn-app-cluster")
			require.NoError(t, unstructured.SetNestedSlice(sc.Object, []interface{}{map[string]interface{}{
				"type": "RemovalHeld", "status": held, "lastTransitionTime": changed.UTC().Format(time.RFC3339)}}, "status", "conditions"))
			require.NoError(t, unstructured.SetNestedMap(sc.Object, map[string]interface{}{
				"message": message, "lastPulledAt": said.UTC().Format(time.RFC3339)}, "status", "health"))
			require.NoError(t, e.admin.Update(ctx, sc))
			e.pass()
			return why("acorn").Message
		}
		require.Contains(t, stands("True", waits, at, at), "an Operation that runs before it is removed")
		require.Equal(t, "waiting for acorn-app-cluster to be removed", stands("False", waits, at.Add(10*time.Second), at), "its last word is from before it let go")
		got := stands("False", "deletion blocked: cluster globex-billing requires it", at.Add(10*time.Second), at.Add(20*time.Second))
		require.Contains(t, got, "a hub admin", "what came in the way since does hold it")
		require.NotContains(t, got, "globex")
	})
	t.Run("the Tenant's admins agree to lose the data", func(t *testing.T) {
		agree := func(c client.Client) error {
			p := e.project("acorn/app")
			metav1.SetMetaDataAnnotation(&p.ObjectMeta, tenancy.AnnotationDeleteData, "true")
			return c.Update(ctx, p)
		}
		refused(t, "the project's own admin", "only Tenant acorn's admins", func() error { return agree(e.as("ada", "acorn-app-admins")) })
		require.Empty(t, agreed("acorn"))
		require.NoError(t, agree(e.as("lee", "acorn-leads")))
		e.pass()
		require.Equal(t, "true", agreed("acorn"))
		sc := e.spoke("acorn-app-cluster")
		sc.SetFinalizers(nil)
		require.NoError(t, e.admin.Update(ctx, sc))
		e.pass()
		require.True(t, apierrors.IsNotFound(e.admin.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-acorn", Name: "app"}, &v1alpha1.Project{})))
		require.NotNil(t, e.namespace("acorn-app").DeletionTimestamp)
		require.Nil(t, e.namespace("acorn-legacy").DeletionTimestamp, "an adopted one stays")
	})
	t.Run("under Retain nothing of it is touched", func(t *testing.T) {
		p := e.project("birch/app")
		metav1.SetMetaDataAnnotation(&p.ObjectMeta, tenancy.AnnotationDeleteData, "true")
		require.NoError(t, e.admin.Update(ctx, p))
		require.NoError(t, e.admin.Delete(ctx, e.project("birch/app")))
		e.pass()
		require.Nil(t, e.app("birch-app", "web").DeletionTimestamp)
		require.Nil(t, e.spoke("birch-app-cluster").GetDeletionTimestamp())
		require.Empty(t, agreed("birch"), "a cluster that is kept is not marked")
	})
	t.Run("a Tenant takes its projects through the same", func(t *testing.T) {
		shared := func() *corev1.ConfigMap { return e.cm("vela-tenant-cedar", "shared") }
		require.NotNil(t, shared())
		c := e.tenant("cedar")
		metav1.SetMetaDataAnnotation(&c.ObjectMeta, tenancy.AnnotationDeleteData, "true")
		require.NoError(t, e.admin.Update(ctx, c))
		e.pass()
		require.Empty(t, agreed("cedar"), "nothing is being deleted")
		require.NoError(t, e.admin.Delete(ctx, e.tenant("cedar")))
		e.pass()
		require.NotNil(t, e.app("cedar-app", "web").DeletionTimestamp)
		require.NotNil(t, shared(), "what the whole Tenant shares stays while an Application is there")
		require.Nil(t, e.spoke("cedar-app-cluster").GetDeletionTimestamp())
		e.letGo("cedar-app", "web")
		e.pass()
		require.Equal(t, "true", agreed("cedar"))
		sc := e.spoke("cedar-app-cluster")
		require.NotNil(t, sc.GetDeletionTimestamp())
		sc.SetFinalizers(nil)
		require.NoError(t, e.admin.Update(ctx, sc))
		e.pass()
		e.pass()
		require.True(t, apierrors.IsNotFound(e.admin.Get(ctx, client.ObjectKey{Name: "cedar"}, &v1alpha1.Tenant{})))
	})
}
