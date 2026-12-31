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

package application

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	corev1 "k8s.io/api/core/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

type openRules map[string]bool

func (o openRules) Opens(_ context.Context, _, cluster string, gk schema.GroupKind, namespace, name string) (bool, error) {
	return o[cluster+"/"+namespace+"/"+gk.Kind+"/"+name], nil
}

func applied(cluster, apiVersion, kind, namespace, name string) common.ClusterObjectReference {
	return common.ClusterObjectReference{Cluster: cluster, ObjectReference: corev1.ObjectReference{APIVersion: apiVersion, Kind: kind, Namespace: namespace, Name: name}}
}

func TestWithdrawnAccess(t *testing.T) {
	modes(t, access.ModeEnforce, tenancy.ProjectModeEnforceWhereDefined)
	ctx, hub := context.Background(), accessHub(t)
	class := applied("prod-eu", "storage.k8s.io/v1", "StorageClass", "", "fast")
	secret := applied("local", "v1", "ConfigMap", "monitoring", "rules")
	rules := openRules{"prod-eu//StorageClass/fast": true, "local/monitoring/ConfigMap/rules": true}
	app := accessApp("payments-api", []string{"webservice", "aws-rds"}, nil, topology("eu", "payments-api", "prod-eu"))
	app.Status.AppliedResources = []common.ClusterObjectReference{class, secret,
		applied("prod-eu", "apps/v1", "Deployment", "payments-api", "api"), applied("", "v1", "Service", "payments-api", "api"),
		applied("local", "core.oam.dev/v1beta1", "Application", "vela-system", "addon-x")}
	lost := func(app *v1beta1.Application, r AppliedRules) []string {
		out, err := WithdrawnAccess(ctx, hub, r, app)
		require.NoError(t, err)
		return out
	}

	require.Empty(t, lost(app, rules), "it holds all it uses")
	require.Equal(t, []string{"StorageClass fast on cluster prod-eu", "namespace monitoring on cluster local"}, lost(app, openRules{}), "rules taken back")
	require.Equal(t, []string{"namespace monitoring on cluster local"}, lost(app, nil), "no rules in force: only places are judged")

	project := &v1alpha1.Project{}
	require.NoError(t, hub.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-payments", Name: "api"}, project))
	project.Status.Destinations = nil
	require.NoError(t, hub.Update(ctx, project))
	require.Equal(t, []string{"namespace payments-api on cluster prod-eu"}, lost(app, rules), "said once, though a topology and an object are both there")
	byTarget := app.DeepCopy()
	byTarget.Spec.Policies = []v1beta1.AppPolicy{{Name: "gone", Type: v1alpha1.TopologyPolicyType, Properties: &runtime.RawExtension{Raw: []byte(`{"targets":["prod-eu"]}`)}}}
	require.Equal(t, []string{"namespace payments-api on cluster prod-eu"}, lost(byTarget, rules), "what it left running where its target no longer leads")

	var bindings rbacv1.ClusterRoleBindingList
	require.NoError(t, hub.List(ctx, &bindings))
	for i := range bindings.Items {
		if bindings.Items[i].RoleRef.Name == "vela:definitions:standard" {
			require.NoError(t, hub.Delete(ctx, &bindings.Items[i]))
		}
	}
	app.Spec.Policies = nil
	app.Status.AppliedResources = nil
	require.Equal(t, []string{"component type webservice"}, lost(app, rules))

	tenancy.Mode, access.AccessMode = tenancy.ProjectModeOff, access.ModeOff
	require.Empty(t, lost(app, rules), "nothing is checked while access is off")
	access.AccessMode = access.ModeEnforce
	elsewhere := accessApp("elsewhere", []string{"k8s-objects"}, nil)
	require.Empty(t, lost(elsewhere, rules), "a namespace that is no project's")
	require.Empty(t, lost(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "a"}}, rules), "the Platform's own")
}

func TestADefinitionOfAKindTakenAwayDoesNotRender(t *testing.T) {
	modes(t, access.ModeEnforce, tenancy.ProjectModeEnforceWhereDefined)
	ctx, hub := context.Background(), accessHub(t)
	refused := func(app *v1beta1.Application) error { return LocalDefinitionsRefused(ctx, hub, app) }
	trait := accessApp("payments-api", []string{"webservice"}, []string{"my-trait"})

	require.ErrorContains(t, refused(trait), "project payments/api may not author trait definitions, so its own my-trait is not used")
	require.NoError(t, refused(accessApp("payments-api", []string{"webservice"}, nil, v1beta1.AppPolicy{Name: "mine", Type: "my-policy"})), "a kind it may author")
	require.NoError(t, refused(accessApp("payments-api", []string{"k8s-objects"}, nil)), "a grant taken away is reported, and what runs goes on")
	require.NoError(t, refused(accessApp("elsewhere", []string{"webservice"}, []string{"my-trait"})), "a namespace that is no project's")

	access.AccessMode = access.ModeAudit
	require.NoError(t, refused(trait), "audit refuses nothing")
	access.AccessMode = access.ModeEnforce
	tenant := &v1alpha1.Tenant{}
	require.NoError(t, hub.Get(ctx, client.ObjectKey{Name: "payments"}, tenant))
	tenant.Spec.LocalDefinitions = nil
	require.NoError(t, hub.Update(ctx, tenant))
	require.NoError(t, refused(trait), "given back")
}

func TestLostPlace(t *testing.T) {
	modes(t, access.ModeEnforce, tenancy.ProjectModeEnforceWhereDefined)
	ctx, hub := context.Background(), accessHub(t)
	app := accessApp("payments-api", []string{"webservice"}, nil)
	lost := func(cluster, namespace string) string {
		out, err := LostPlace(ctx, hub, app, cluster, namespace)
		require.NoError(t, err)
		return out
	}
	require.Empty(t, lost("prod-eu", "payments-api"), "it is the project's")
	require.Equal(t, "This project no longer has access to this namespace", lost("prod-eu", "elsewhere"), "the cluster is still its own")

	project := &v1alpha1.Project{}
	require.NoError(t, hub.Get(ctx, client.ObjectKey{Namespace: "vela-tenant-payments", Name: "api"}, project))
	project.Status.Destinations = nil
	require.NoError(t, hub.Update(ctx, project))
	require.Equal(t, "This project no longer has access to this cluster", lost("prod-eu", "payments-api"))
	require.Equal(t, "This project no longer has access to this cluster", lost("prod-eu", ""), "no namespace is the Application's own")
	require.Empty(t, lost("", ""), "its own namespace on the hub is always its own")

	tenancy.Mode = tenancy.ProjectModeOff
	require.Empty(t, lost("prod-eu", "payments-api"), "projects hold nobody to their places")
	tenancy.Mode = tenancy.ProjectModeEnforceWhereDefined
	app = accessApp("elsewhere", []string{"k8s-objects"}, nil)
	require.Empty(t, lost("prod-eu", "elsewhere"), "a namespace that is no project's")
}

// BenchmarkWithdrawnAccess is what a reconcile pays to check an Application of 20 components and 100 objects.
func BenchmarkWithdrawnAccess(b *testing.B) {
	t := &testing.T{}
	modes(t, access.ModeEnforce, tenancy.ProjectModeEnforceWhereDefined)
	ctx, hub := context.Background(), accessHub(t)
	var types []string
	for i := 0; i < 10; i++ {
		types = append(types, "webservice", "aws-rds")
	}
	app := accessApp("payments-api", types, nil, topology("eu", "payments-api", "prod-eu"))
	for i := 0; i < 100; i++ {
		app.Status.AppliedResources = append(app.Status.AppliedResources, applied("prod-eu", "apps/v1", "Deployment", "payments-api", fmt.Sprint(i)))
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if lost, err := WithdrawnAccess(ctx, hub, openRules{}, app); err != nil || len(lost) > 0 {
			b.Fatal(lost, err)
		}
	}
}
