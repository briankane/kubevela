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
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

func TestSharedObjects(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, rbacv1.AddToScheme(scheme))
	require.NoError(t, v1alpha1.AddToScheme(scheme))
	mapper := meta.NewDefaultRESTMapper([]schema.GroupVersion{{Version: "v1"}, {Group: "apps", Version: "v1"}})
	mapper.Add(schema.GroupVersionKind{Version: "v1", Kind: "ConfigMap"}, meta.RESTScopeNamespace)
	mapper.Add(schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"}, meta.RESTScopeNamespace)

	project := func(tenant, name string) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: TenantNamespace(tenant), Name: name},
			Status: v1alpha1.ProjectStatus{Phase: v1alpha1.NamespaceReady, Namespace: tenant + "-" + name}}
	}
	api := project("pay", "api")
	api.Spec.Environments = []v1alpha1.ProjectEnvironment{{Name: "dev", Namespace: "pay-api-dev"}}
	api.Status.Environments = []v1alpha1.EnvironmentStatus{{Name: "dev", Namespace: "pay-api-dev", Phase: v1alpha1.NamespaceReady}}
	bind := func(ns, name, kind, role, project string) *rbacv1.RoleBinding {
		return &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
			RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: kind, Name: role}, Subjects: []rbacv1.Subject{saSubject(project)}}
	}
	objs := []client.Object{api, project("pay", "batch"), project("pay", "ledger"), project("risk", "scoring"), project("pay", "prod"),
		// api reads batch, uses ledger, is shared one ConfigMap of scoring's, and may deploy to prod's namespace.
		bind("pay-batch", "vela-share:pay-api:read", "ClusterRole", RoleProjectReader, "pay-api"),
		bind("pay-ledger", "vela-share:pay-api:use", "ClusterRole", RoleProjectUser, "pay-api"),
		bind("risk-scoring", ShareRole("pay-api"), "Role", ShareRole("pay-api"), "pay-api"),
		&rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: "risk-scoring", Name: ShareRole("pay-api")},
			Rules: []rbacv1.PolicyRule{{Verbs: []string{"get"}, APIGroups: []string{""}, Resources: []string{"configmaps"}, ResourceNames: []string{"rates"}}}},
		bind("pay-prod", DestinationBinding("pay-api"), "ClusterRole", RoleDeployer, "pay-api"),
		// A binding of the name that is somebody else's.
		bind("pay-prod", "vela-share:pay-api:read", "ClusterRole", RoleProjectReader, "pay-batch"),
	}
	for _, r := range ShippedRoles() {
		objs = append(objs, r.DeepCopy())
	}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithRESTMapper(mapper).WithObjects(objs...).Build()

	cm := schema.GroupKind{Kind: "ConfigMap"}
	for name, tc := range map[string]struct {
		access   renderscope.Access
		consumer string
		target   renderscope.Target
		want     bool
	}{
		"a project it reads":                    {renderscope.Read, "pay-api", renderscope.Target{Namespace: "pay-batch", Name: "x", GroupKind: cm}, true},
		"from an environment it adopted":        {renderscope.Read, "pay-api-dev", renderscope.Target{Namespace: "pay-batch", Name: "x", GroupKind: cm}, true},
		"a list there":                          {renderscope.Read, "pay-api", renderscope.Target{Namespace: "pay-batch", GroupKind: cm, List: true}, true},
		"a kind reads does not give":            {renderscope.Read, "pay-api", renderscope.Target{Namespace: "pay-batch", Name: "x", GroupKind: schema.GroupKind{Group: "apps", Kind: "Deployment"}}, false},
		"a kind the hub does not serve":         {renderscope.Read, "pay-api", renderscope.Target{Namespace: "pay-batch", Name: "x", GroupKind: schema.GroupKind{Group: "x.io", Kind: "Thing"}}, false},
		"reads writes nothing":                  {renderscope.Write, "pay-api", renderscope.Target{Namespace: "pay-batch", Name: "x", GroupKind: cm}, false},
		"a project it uses":                     {renderscope.Write, "pay-api", renderscope.Target{Namespace: "pay-ledger", Name: "x", GroupKind: cm}, true},
		"what another Tenant shares":            {renderscope.Read, "pay-api", renderscope.Target{Namespace: "risk-scoring", Name: "rates", GroupKind: cm}, true},
		"what it does not":                      {renderscope.Read, "pay-api", renderscope.Target{Namespace: "risk-scoring", Name: "other", GroupKind: cm}, false},
		"a list of what is shared by name":      {renderscope.Read, "pay-api", renderscope.Target{Namespace: "risk-scoring", GroupKind: cm, List: true}, false},
		"where it may only deploy":              {renderscope.Read, "pay-api", renderscope.Target{Namespace: "pay-prod", Name: "x", GroupKind: cm}, false},
		"the other way round":                   {renderscope.Read, "pay-batch", renderscope.Target{Namespace: "pay-api", Name: "x", GroupKind: cm}, false},
		"from a namespace that is no project's": {renderscope.Read, "plain", renderscope.Target{Namespace: "pay-batch", Name: "x", GroupKind: cm}, false},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := SharedObjects(cli)(context.Background(), tc.access, tc.consumer, tc.target)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}
