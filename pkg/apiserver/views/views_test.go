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

package views_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func use(name, resource string, names ...string) *rbacv1.ClusterRole {
	return &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: name}, Rules: []rbacv1.PolicyRule{{
		Verbs: []string{access.VerbUse}, APIGroups: []string{group(resource)}, Resources: []string{resource}, ResourceNames: names}}}
}

func group(resource string) string {
	if resource == "packages/functions" {
		return "cue.oam.dev"
	}
	return "core.oam.dev"
}

func bind(ns, role string) *rbacv1.RoleBinding {
	return &rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Name: role, Namespace: ns},
		RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: role},
		Subjects: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: ns, Name: access.ProjectServiceAccount}}}
}

// hub: payments-api may use the webservice component and vela/kube reads; it authors components but not traits.
// plain is no project's.
func hub() client.Client {
	comp := func(ns, name string) *v1beta1.ComponentDefinition {
		return &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name,
			Annotations: map[string]string{"definition.oam.dev/description": name + " here"}}}
	}
	return fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{LocalDefinitions: []v1alpha1.LocalDefinitionKind{"component"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{},
			Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady, Destinations: []string{"spoke/payments-api-prod"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{tenancy.LabelTenant: "payments"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "plain"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-new", Labels: map[string]string{tenancy.LabelTenant: "payments", tenancy.LabelProject: "new"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-old", Labels: map[string]string{tenancy.LabelRetired: "true"}}},
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "spoke", Annotations: map[string]string{"cluster.core.oam.dev/cluster-alias": "Spoke one"}}},
		comp("vela-system", "webservice"), comp("vela-system", "aws-rds"), comp("payments-api", "checkout"),
		&v1beta1.TraitDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "sidecar"}},
		use("web", "componentdefinitions", "vela-system.webservice"), bind("payments-api", "web"),
		use("kube-read", "packages/functions", "vela/kube.#Get"), bind("payments-api", "kube-read"),
	).Build()
}

type (
	struct2     = api.Definition
	fn          = api.Function
	destination = api.Destination
)

func pkgs(context.Context) ([]roles.Package, error) {
	return []roles.Package{{Path: "vela/kube", Functions: []roles.Function{
		{Name: "#Get", Effect: "read"}, {Name: "#Apply", Effect: "write"}, {Name: "#Hash", Effect: "none"}}}}, nil
}

func names[T any](items []T, name func(T) string) []string {
	out := []string{}
	for _, i := range items {
		out = append(out, name(i))
	}
	return out
}

func TestViewsAnswerForTheNamespacesProject(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	c := hub()
	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
	ctx := context.Background()

	for _, tc := range []struct {
		name, ns string
		mode     access.Mode
		defs     []string
		fns      []string
	}{
		{name: "a project sees what it is granted and its own authorable kinds", ns: "payments-api", mode: access.ModeEnforce,
			defs: []string{"payments-api.checkout", "vela-system.webservice"}, fns: []string{"#Get", "#Hash"}},
		{name: "audit answers as enforce: it says what may be used", ns: "payments-api", mode: access.ModeAudit,
			defs: []string{"payments-api.checkout", "vela-system.webservice"}, fns: []string{"#Get", "#Hash"}},
		{name: "off answers by the rules before tenants", ns: "payments-api", mode: access.ModeOff,
			defs: []string{"payments-api.checkout", "vela-system.aws-rds", "vela-system.webservice", "payments-api.sidecar"}, fns: []string{"#Get", "#Apply", "#Hash"}},
		{name: "a namespace that is no project's sees the hub's catalogue", ns: "plain", mode: access.ModeEnforce,
			defs: []string{"vela-system.aws-rds", "vela-system.webservice"}, fns: []string{"#Get", "#Apply", "#Hash"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			access.AccessMode = tc.mode
			defs, err := v.Definitions(ctx, tc.ns)
			require.NoError(t, err)
			require.Equal(t, tc.defs, names(defs, func(d struct2) string { return d.Name }))
			p, err := v.PackageViews(ctx, tc.ns)
			require.NoError(t, err)
			require.Len(t, p, 1)
			require.Equal(t, roles.PackageRoleSegment("vela/kube"), p[0].Name)
			require.Equal(t, tc.fns, names(p[0].Spec.Functions, func(f fn) string { return f.Name }))
		})
	}

	t.Run("a granted definition says what grants it", func(t *testing.T) {
		access.AccessMode = access.ModeEnforce
		defs, err := v.Definitions(ctx, "payments-api")
		require.NoError(t, err)
		require.Equal(t, "the project's own", defs[0].Spec.Granted)
		require.Contains(t, defs[1].Spec.Granted, "web")
		require.Equal(t, "webservice here", defs[1].Spec.Description)
	})

	t.Run("destinations are the namespace on the hub and the project's resolved destinations, with aliases", func(t *testing.T) {
		ts, err := v.Destinations(ctx, "payments-api")
		require.NoError(t, err)
		require.Equal(t, []string{"local.payments-api", "spoke.payments-api-prod"}, names(ts, func(t destination) string { return t.Name }))
		require.Equal(t, "Spoke one", ts[1].Spec.Alias)
		ts, err = v.Destinations(ctx, "plain")
		require.NoError(t, err)
		require.Equal(t, []string{"local.plain"}, names(ts, func(t destination) string { return t.Name }))
	})
}

func TestANamespaceWhoseProjectDoesNotHoldItYetIsToldNothing(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	c := hub()
	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
	for _, ns := range []string{"payments-new", "payments-old"} {
		defs, err := v.Definitions(context.Background(), ns)
		require.NoError(t, err)
		require.Empty(t, defs, ns)
		p, err := v.PackageViews(context.Background(), ns)
		require.NoError(t, err)
		require.Empty(t, p, ns)
	}
	_, err := v.Definitions(context.Background(), "nowhere")
	require.True(t, apierrors.IsNotFound(err), "a namespace not seen yet is not one everything may be used in: %v", err)
}

func TestAViewReadsAProjectsGrantsOnce(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	c := hub()
	lists := 0
	counted := interceptor.NewClient(c.(client.WithWatch), interceptor.Funcs{List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
		if _, ok := list.(*rbacv1.ClusterRoleBindingList); ok {
			lists++
		}
		return c.List(ctx, list, opts...)
	}})
	v := &views.Views{Client: counted, Decider: access.Local{Reader: counted}, Packages: pkgs}
	_, err := v.Definitions(context.Background(), "payments-api")
	require.NoError(t, err)
	require.Equal(t, 1, lists)
}
