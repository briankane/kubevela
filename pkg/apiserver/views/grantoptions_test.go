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
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	authenticationv1 "k8s.io/api/authentication/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestWhatMayBeGranted(t *testing.T) {
	const web, scaler, rds = "vela:definitions:components:vela-system.webservice", "vela:definitions:traits:vela-system.scaler", "vela:definitions:components:vela-system.rds"
	comp, trait := roles.DefinitionKinds[0], roles.DefinitionKinds[1]
	made := roles.Desired(roles.Inputs{SystemNamespace: "vela-system", Config: roles.FreshInstall(), Definitions: []roles.Definition{
		{Kind: comp, Namespace: "vela-system", Name: "webservice"}, {Kind: comp, Namespace: "vela-system", Name: "rds"}, {Kind: trait, Namespace: "vela-system", Name: "scaler"}}})
	user := func(n string) rbacv1.Subject {
		return rbacv1.Subject{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: n}
	}
	b := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme", Annotations: map[string]string{"tenant.oam.dev/alias": "Acme"}}, Spec: v1alpha1.TenantSpec{Ceiling: []string{web, scaler, "vela:clusters:all"}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme", Admins: []v1alpha1.TenantAdmin{{Subject: user("lead"), Assume: true}}, Grants: []string{web}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{Members: []v1alpha1.Member{{Subject: user("dev"), Role: "viewer"}}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}})
	for i := range made.Roles {
		b.WithObjects(made.Roles[i].DeepCopy())
	}
	may := map[string]bool{"root update tenants/": true, "root update tenants/acme": true, "root update tenants/vela-system": true, "role update tenants/payments": true}
	c := interceptor.NewClient(b.Build(), interceptor.Funcs{Create: func(ctx context.Context, w client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
		if r, ok := obj.(*authorizationv1.SubjectAccessReview); ok {
			a := r.Spec.ResourceAttributes
			r.Status.Allowed = may[r.Spec.User+" "+a.Verb+" "+a.Resource+"/"+a.Name]
			return nil
		}
		return w.Create(ctx, obj, opts...)
	}})
	ask := func(who, ns string, spec api.GrantOptionsSpec) (map[string]api.GrantOption, api.GrantOptionsStatus, error) {
		got, err := (&views.GrantFinder{Client: c}).Find(context.Background(), ns, &api.GrantOptions{Spec: spec}, authenticationv1.UserInfo{Username: who})
		if err != nil {
			return nil, api.GrantOptionsStatus{}, err
		}
		by := map[string]api.GrantOption{}
		for _, o := range got.Status.Options {
			by[o.Name] = o
		}
		return by, got.Status, nil
	}

	by, st, err := ask("lead", "vela-tenant-payments", api.GrantOptionsSpec{Add: []string{"trait/scaler"}})
	require.NoError(t, err)
	require.True(t, by["component/webservice"].Granted)
	require.NotContains(t, by, "component/rds", "what the limit above rules out is not told")
	require.Equal(t, api.GrantLists{Grants: []string{web}}, st.Now)
	require.Equal(t, api.GrantLists{Grants: []string{web, scaler}}, st.Next)
	_, _, err = ask("lead", "vela-tenant-payments", api.GrantOptionsSpec{Add: []string{"component/rds"}})
	require.ErrorContains(t, err, "there is no component/rds to grant here")

	by, _, err = ask("dev", "payments-api", api.GrantOptionsSpec{})
	require.NoError(t, err)
	require.False(t, by["component/webservice"].Granted)
	require.Contains(t, by["component/webservice"].From, "payments")
	_, _, err = ask("dev", "payments-api", api.GrantOptionsSpec{Remove: []string{"component/webservice"}})
	require.ErrorContains(t, err, "component/webservice is not granted here: it comes from")
	_, _, err = ask("role", "vela-tenant-payments", api.GrantOptionsSpec{})
	require.NoError(t, err, "a role that may change it")
	for who, ns := range map[string]string{"dev": "vela-tenant-payments", "nobody": "payments-api", "lead": "vela-tenant-acme", "eve": "no-such"} {
		_, _, err = ask(who, ns, api.GrantOptionsSpec{})
		require.True(t, apierrors.IsForbidden(err), "%s in %s: %v", who, ns, err)
	}

	_, _, err = ask("lead", "vela-tenant-payments", api.GrantOptionsSpec{Limit: true})
	require.True(t, apierrors.IsForbidden(err), "its own admins are not told of its limit: %v", err)
	by, st, err = ask("root", "vela-tenant-payments", api.GrantOptionsSpec{Limit: true, Add: []string{"trait/scaler"}})
	require.NoError(t, err)
	require.False(t, st.Limited)
	require.NotContains(t, by, "component/rds", "nor given past the limit above it")
	require.Contains(t, st.Next.Ceiling, scaler)
	require.Contains(t, st.Next.Ceiling, roles.RoleClustersAll, "a first limit leaves the clusters as they were")
	_, st, err = ask("root", "vela-tenant-acme", api.GrantOptionsSpec{Limit: true, Remove: []string{"trait/scaler"}})
	require.NoError(t, err)
	require.Equal(t, []string{web, "vela:clusters:all"}, sorted(st.Next.Ceiling))
	_, _, err = ask("root", "vela-tenant-acme", api.GrantOptionsSpec{Limit: true, Remove: []string{"trait/scaler", "component/webservice"}})
	require.ErrorContains(t, err, "leave nothing in the limit")
	_, _, err = ask("root", "vela-tenant-payments", api.GrantOptionsSpec{Limit: true, Remove: []string{"trait/scaler"}})
	require.ErrorContains(t, err, "has no limit")
	_, _, err = ask("root", "payments-api", api.GrantOptionsSpec{Limit: true})
	require.True(t, apierrors.IsBadRequest(err))
	_, _, err = ask("root", "vela-tenant-vela-system", api.GrantOptionsSpec{})
	require.Error(t, err)
}

func TestThePlatformsRulesAreGrantedLikeAnythingElse(t *testing.T) {
	config := func(name, template, props string) client.Object {
		return &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Spec: configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: template},
			Properties: &runtime.RawExtension{Raw: []byte(props)}}}
	}
	admin := []v1alpha1.TenantAdmin{{Subject: rbacv1.Subject{Kind: rbacv1.UserKind, APIGroup: rbacv1.GroupName, Name: "lead"}}}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{PlatformNamespaceRules: []string{"ingress"}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme", Admins: admin, ClusterScopedRules: []string{"gone"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}},
		config("crds", "cluster-scoped-access", `{"rules":[{"name":"team-crds","title":"Its own CRDs","tenants":["payments"],"read":["CustomResourceDefinition.v1.apiextensions.k8s.io"]},
			{"name":"not-yours","tenants":["other"],"read":["Node.v1"]},{"name":"api-only","projects":["payments/api"],"read":["Node.v1"]}]}`),
		config("spaces", "platform-namespace-access", `{"rules":[{"name":"ingress","tenants":["acme"],"namespaces":["ingress"],"configMaps":true}]}`)).Build()
	ask := func(ns string, spec api.GrantOptionsSpec) (map[string]api.GrantOption, api.GrantLists, error) {
		got, err := (&views.GrantFinder{Client: c}).Find(context.Background(), ns, &api.GrantOptions{Spec: spec}, authenticationv1.UserInfo{Username: "lead"})
		if err != nil {
			return nil, api.GrantLists{}, err
		}
		by := map[string]api.GrantOption{}
		for _, o := range got.Status.Options {
			by[o.Name] = o
		}
		return by, got.Status.Next, nil
	}
	by, _, err := ask("vela-tenant-payments", api.GrantOptionsSpec{})
	require.NoError(t, err)
	require.Equal(t, map[string]api.GrantOption{"cluster-rule/team-crds": {Name: "cluster-rule/team-crds", Title: "Its own CRDs"}, "namespace-rule/ingress": {Name: "namespace-rule/ingress", From: []string{"acme"}}}, by)
	_, next, err := ask("vela-tenant-payments", api.GrantOptionsSpec{Add: []string{"cluster-rule/team-crds"}, Remove: []string{"cluster-rule/gone"}})
	require.NoError(t, err)
	require.Equal(t, api.GrantLists{ClusterScopedRules: []string{"team-crds"}}, next, "one offered no longer can still be given up")
	for want, spec := range map[string]api.GrantOptionsSpec{
		"there is no cluster-rule/not-yours to grant here":               {Add: []string{"cluster-rule/not-yours"}},
		"there is no cluster-rule/no-such to grant here":                 {Add: []string{"cluster-rule/no-such"}},
		"namespace-rule/ingress is not granted here: it comes from acme": {Remove: []string{"namespace-rule/ingress"}},
	} {
		_, _, err = ask("vela-tenant-payments", spec)
		require.EqualError(t, err, want)
	}
	by, _, err = ask("payments-api", api.GrantOptionsSpec{})
	require.NoError(t, err)
	require.Equal(t, []string{"the Platform"}, by["cluster-rule/api-only"].From)
}

func sorted(in []string) []string {
	out := append([]string{}, in...)
	slices.SortFunc(out, func(a, b string) int { return strings.Compare(b, a) })
	return out
}
