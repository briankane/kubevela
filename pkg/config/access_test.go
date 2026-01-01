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

package config

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"time"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	apitypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestAccessToConfig(t *testing.T) {
	sys := apitypes.DefaultKubeVelaNS
	for _, c := range []struct {
		name                  string
		verb, namespace, from string
		shared, wantReview    bool
	}{
		{"own namespace", "get", "team-a", "team-a", false, false},
		{"own namespace write", "delete", "team-a", "team-a", false, false},
		{"another tenant", "get", "team-b", "team-a", false, true},
		{"a shared system config is read from anywhere", "get", sys, "team-a", true, false},
		{"a shared system config is listed from anywhere", "list", sys, "team-a", true, false},
		{"a system config that is not shared", "get", sys, "team-a", false, true},
		{"a shared system config is not written from elsewhere", "create", sys, "team-a", true, true},
		{"a shared system config is not deleted from elsewhere", "delete", sys, "team-a", true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			access := AccessToConfig(c.verb, c.namespace, "db", c.from, c.shared)
			require.Equal(t, c.wantReview, access.Review != nil)
			if c.wantReview {
				require.Equal(t, c.verb, access.Review.Verb)
				require.Equal(t, c.namespace, access.Review.Namespace)
				require.NotEmpty(t, access.Reason)
			}
		})
	}
}

func TestSharedSystemConfig(t *testing.T) {
	sys := apitypes.DefaultKubeVelaNS
	template := func(name string, scope configv1alpha1.ConfigTemplateScope) client.Object {
		return &configv1alpha1.ConfigTemplate{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: sys},
			Spec:       configv1alpha1.ConfigTemplateSpec{Scope: scope, Template: "template: parameter: {}"},
		}
	}
	cfg := func(name, tmpl string) client.Object {
		return &configv1alpha1.Config{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: sys},
			Spec:       configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: tmpl}},
		}
	}
	legacy := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "legacy-registry", Namespace: sys,
		Labels: map[string]string{apitypes.LabelConfigCatalog: apitypes.VelaCoreConfig, apitypes.LabelConfigType: "registry"}}}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		template("registry", configv1alpha1.ConfigTemplateScopeSystem),
		template("tenant-db", configv1alpha1.ConfigTemplateScopeNamespace),
		cfg("registry", "registry"), cfg("tenant-db", "tenant-db"), legacy,
	).Build()

	for name, want := range map[string]bool{
		"registry":        true,
		"tenant-db":       false,
		"legacy-registry": true,
		"missing":         false,
	} {
		got, err := SharedSystemConfig(context.Background(), cli, name)
		require.NoError(t, err, name)
		require.Equal(t, want, got, name)
	}
}

func TestAllowConfigAccessAsksAboutWhatHoldsTheConfig(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateApplication, true)
	asAlice := request.WithUser(context.Background(), &user.DefaultInfo{Name: "alice"})
	reviewed := func(scheme *runtime.Scheme, mapper meta.RESTMapper) authorizationv1.ResourceAttributes {
		var got authorizationv1.ResourceAttributes
		cli := fake.NewClientBuilder().WithScheme(scheme).WithRESTMapper(mapper).WithInterceptorFuncs(interceptor.Funcs{
			Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
				if sar, ok := obj.(*authorizationv1.SubjectAccessReview); ok {
					got = *sar.Spec.ResourceAttributes
					sar.Status.Allowed = true
					return nil
				}
				return c.Create(ctx, obj, opts...)
			},
		}).Build()
		require.NoError(t, AllowConfigAccess(asAlice, cli, "create", "team-b", "db", "", "team-a"))
		return got
	}

	withConfig := meta.NewDefaultRESTMapper(nil)
	withConfig.Add(configv1alpha1.ConfigGroupVersionKind, meta.RESTScopeNamespace)
	served := reviewed(common.Scheme, withConfig)
	require.Equal(t, "config.oam.dev", served.Group)
	require.Equal(t, "configs", served.Resource)

	legacy := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(legacy))
	unserved := reviewed(legacy, meta.NewDefaultRESTMapper(nil))
	require.Equal(t, authorizationv1.ResourceAttributes{Verb: "create", Version: "v1", Resource: "secrets", Namespace: "team-b", Name: "db"}, unserved)
}

// With the gate off the controller acts as itself and the user is only the Application's own
// annotation, so a read outside its namespace is refused rather than reviewed for that name.
func TestAllowConfigAccessIgnoresTheUserWithTheGateOff(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateApplication, false)
	asAlice := request.WithUser(context.Background(), &user.DefaultInfo{Name: "alice"})
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithInterceptorFuncs(interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			t.Fatalf("no review is asked for with the gate off")
			return nil
		},
	}).Build()
	require.ErrorContains(t, AllowConfigAccess(asAlice, cli, "get", "team-b", "db", "", "team-a"), "feature gate is off")
}

func TestConfigsAndTemplatesAreSharedDownTheTenantChain(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateApplication, false)
	cfg := func(ns, name string, private bool) *configv1alpha1.Config {
		c := &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
		if private {
			c.Labels = map[string]string{access.LabelPrivate: "true"}
		}
		return c
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{access.LabelTenant: "payments"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "plain"}},
		cfg("vela-tenant-acme", "registry", false), cfg("vela-tenant-payments", "signing", true),
		cfg("vela-tenant-risk", "scoring", false), cfg("vela-system", "mirror", false),
	).Build()
	ctx := context.Background()
	for _, tc := range []struct {
		from, ns, name string
		shared         bool
	}{
		{"payments-api", "vela-tenant-acme", "registry", true},
		{"payments-api", "vela-system", "mirror", true},
		{"payments-api", "vela-tenant-payments", "signing", false},
		{"payments-api", "vela-tenant-risk", "scoring", false},
		{"plain", "vela-system", "mirror", false},
	} {
		err := AllowConfigAccess(ctx, cli, "get", tc.ns, tc.name, "", tc.from)
		require.Equal(t, tc.shared, err == nil, "%s reading %s/%s: %v", tc.from, tc.ns, tc.name, err)
	}
	require.Error(t, AllowConfigAccess(ctx, cli, "create", "vela-tenant-acme", "registry", "", "payments-api"), "shared for reading only")

	tmpl := &ResolvedTemplate{Name: "image-registry", Namespace: "vela-tenant-acme"}
	got, err := AccessToTemplateFrom(ctx, cli, tmpl, "payments-api")
	require.NoError(t, err)
	require.Nil(t, got.Review, "a Tenant's template is usable below it")
	tmpl.Private = true
	got, err = AccessToTemplateFrom(ctx, cli, tmpl, "payments-api")
	require.NoError(t, err)
	require.NotNil(t, got.Review, "unless private")
}

// KubeVela's own settings are told to nobody by default, whatever their label or template says.
func TestSettingsConfigsAreNotShared(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateApplication, false)
	cfg := func(ns, name, template string) *configv1alpha1.Config {
		c := &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name}}
		if template != "" {
			c.Spec.TemplateRef = &configv1alpha1.ConfigTemplateReference{Name: template}
		}
		return c
	}
	template := func(name string) *configv1alpha1.ConfigTemplate {
		return &configv1alpha1.ConfigTemplate{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "vela-system"}, Spec: configv1alpha1.ConfigTemplateSpec{Scope: configv1alpha1.ConfigTemplateScopeSystem}}
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{access.LabelTenant: "payments"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "plain"}},
		template("namespace-sharing"), template("image-registry"),
		cfg("vela-system", "links", "namespace-access"), cfg("vela-system", "crds", "cluster-scoped-access"), cfg("vela-system", "spaces", "platform-namespace-access"),
		cfg("vela-system", "shares", "namespace-sharing"), cfg("vela-system", "access-roles", ""), cfg("vela-system", "identity-links", "identity-links"), cfg("vela-system", "tenancy", "tenancy"), cfg("vela-system", "cluster-access", "cluster-access"), cfg("vela-system", "composition-settings", "composition-settings"),
		cfg("vela-system", "mirror", "image-registry"), cfg("vela-tenant-payments", "access-roles", ""),
	).Build()
	ctx := context.Background()
	for _, from := range []string{"payments-api", "plain"} {
		for _, name := range []string{"links", "crds", "spaces", "shares", "access-roles", "identity-links", "tenancy", "cluster-access", "composition-settings"} {
			require.Error(t, AllowConfigAccess(ctx, cli, "get", "vela-system", name, "", from), "%s reading %s", from, name)
		}
		require.Error(t, AllowConfigAccess(ctx, cli, "list", "vela-system", "", "namespace-sharing", from))
		require.NoError(t, AllowConfigAccess(ctx, cli, "get", "vela-system", "mirror", "", from))
		require.NoError(t, AllowConfigAccess(ctx, cli, "list", "vela-system", "", "image-registry", from))
	}
	require.NoError(t, AllowConfigAccess(ctx, cli, "get", "vela-tenant-payments", "access-roles", "", "payments-api"), "only vela-system's is KubeVela's")
	require.NoError(t, AllowConfigAccess(ctx, cli, "get", "vela-system", "links", "", "vela-system"))
}

// A namespace-sharing Config lets named namespaces read its namespace's Configs, legacy
// Secrets and Config CRs alike, with no user to ask. Sensitive templates, and Configs whose
// properties come from a Secret, are never shared, and writes never are.
func TestAllowConfigAccessThroughSharing(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateApplication, false)
	ctx := context.Background()
	template := func(name string, sensitive bool) *configv1alpha1.ConfigTemplate {
		return &configv1alpha1.ConfigTemplate{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "vela-system"},
			Spec: configv1alpha1.ConfigTemplateSpec{Sensitive: sensitive, Scope: configv1alpha1.ConfigTemplateScopeSystem}}
	}
	cfg := func(name, tmpl string) *configv1alpha1.Config {
		return &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "team-b"},
			Spec: configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: tmpl},
				Properties: &runtime.RawExtension{Raw: []byte(`{}`)}}}
	}
	fromSecret := cfg("from-secret", "image-registry")
	fromSecret.Spec.Properties = nil
	fromSecret.Spec.PropertiesFrom = &configv1alpha1.PropertiesReference{SecretRef: configv1alpha1.SecretKeySelector{Name: "s"}}
	sharing := cfg("sharing", accessrules.TemplateNamespaceSharing)
	sharing.Spec.Properties = &runtime.RawExtension{Raw: []byte(`{"readableBy":{"namespaces":{"names":["team-a"]}},
		"configs":[{"namespaces":{"names":["team-a"]},"templates":["image-registry","creds","dns"]}]}`)}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "team-a"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "team-b"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "team-c"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "platform-config", Labels: map[string]string{"platform": "true"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "locked", Annotations: map[string]string{accessrules.AnnotationIsolated: "true"}}},
		template("image-registry", false), template("creds", true), template("dns", false),
		cfg("registry", "image-registry"), cfg("token", "creds"), fromSecret, sharing,
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "legacy-dns", Namespace: "team-b",
			Labels: map[string]string{apitypes.LabelConfigCatalog: apitypes.VelaCoreConfig, apitypes.LabelConfigType: "dns"}}},
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "legacy-local-registry", Namespace: "team-b",
			Labels:      map[string]string{apitypes.LabelConfigCatalog: apitypes.VelaCoreConfig, apitypes.LabelConfigType: "image-registry"},
			Annotations: map[string]string{apitypes.AnnotationConfigTemplateNamespace: "team-b"}}},
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "typed-only", Namespace: "team-b",
			Labels: map[string]string{apitypes.LabelConfigType: "dns"}}},
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "legacy-sensitive-dns", Namespace: "team-b",
			Labels:      map[string]string{apitypes.LabelConfigCatalog: apitypes.VelaCoreConfig, apitypes.LabelConfigType: "dns"},
			Annotations: map[string]string{apitypes.AnnotationConfigSensitive: SensitiveAnnotationValue}}},
		inNamespace(cfg("registry", "image-registry"), "locked"),
		&configv1alpha1.ConfigTemplate{ObjectMeta: metav1.ObjectMeta{Name: "image-registry", Namespace: "team-b"}},
		&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Name: "local-registry", Namespace: "team-b"},
			Spec: configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: "image-registry", Namespace: "team-b"},
				Properties: &runtime.RawExtension{Raw: []byte(`{}`)}}},
		inNamespace(cfg("sharing", accessrules.TemplateNamespaceSharing), "locked", `{"configs":[{"namespaces":{"names":["team-a"]},"templates":["image-registry"]}]}`),
		inNamespace(cfg("platform", accessrules.TemplateNamespaceAccess), "vela-system", `{"configs":{"rules":[{"name":"registry",
			"namespaces":{"names":["team-b"]},"readableFrom":{"matchLabels":{"platform":"true"}},"templates":["image-registry"]}]}}`),
	).Build()
	prevRules, prevGrants := accessrules.Default, renderscope.DefaultGrants
	accessrules.Default = accessrules.NewStore(func() client.Reader { return cli }, time.Second, nil)
	renderscope.DefaultGrants = renderscope.NewGrants(func() client.Reader { return cli }, time.Second)
	t.Cleanup(func() { accessrules.Default, renderscope.DefaultGrants = prevRules, prevGrants })

	require.NoError(t, AllowConfigAccess(ctx, cli, "get", "team-b", "registry", "", "team-a"))
	require.NoError(t, AllowConfigAccess(ctx, cli, "list", "team-b", "", "image-registry", "team-a"))
	require.NoError(t, AllowConfigAccess(ctx, cli, "get", "team-b", "legacy-dns", "", "team-a"), "a legacy config Secret")
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "team-b", "token", "", "team-a"), "a sensitive template")
	require.Error(t, AllowConfigAccess(ctx, cli, "list", "team-b", "", "creds", "team-a"), "a sensitive template")
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "team-b", "from-secret", "", "team-a"), "properties from a Secret")
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "team-b", "registry", "", "team-c"), "not named")
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "team-b", "missing", "", "team-a"))
	require.Error(t, AllowConfigAccess(ctx, cli, "create", "team-b", "registry", "", "team-a"), "never a write")
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "team-b", "legacy-sensitive-dns", "", "team-a"), "a legacy Secret marked sensitive")
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "team-b", "local-registry", "", "team-a"),
		"a rule's templates are vela-system's: a template of the same name in another namespace is not one of them")
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "team-b", "legacy-local-registry", "", "team-a"),
		"a legacy config made from team-b's own image-registry template")
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "team-b", "typed-only", "", "team-a"),
		"a Secret with a config type label but not the config catalog label is not a config")
	require.Error(t, AllowConfigAccess(ctx, cli, "list", "team-b", "", "team-b/image-registry", "team-a"))

	require.NoError(t, AllowConfigAccess(ctx, cli, "get", "team-b", "registry", "", "platform-config"), "an admin's namespace-access configs rule")
	require.NoError(t, AllowConfigAccess(ctx, cli, "list", "team-b", "", "image-registry", "platform-config"))
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "team-b", "legacy-dns", "", "platform-config"), "the rule names image-registry only")

	err := AllowConfigAccess(ctx, cli, "get", "locked", "registry", "", "team-a")
	require.Error(t, err, "an isolated namespace shares nothing, its own sharing Config included")

	// A list shared by template holds each config to what a read of it is.
	require.Equal(t, []string{"registry"}, ReadableConfigs(ctx, cli, "team-b", "team-a",
		[]string{"registry", "from-secret", "local-registry", "legacy-local-registry", "legacy-sensitive-dns"}))
	require.Equal(t, []string{"a", "b"}, ReadableConfigs(ctx, cli, "team-a", "team-a", []string{"a", "b"}), "its own namespace")
}

// inNamespace moves cfg into namespace, with props when given.
func inNamespace(cfg *configv1alpha1.Config, namespace string, props ...string) *configv1alpha1.Config {
	cfg.Namespace = namespace
	if len(props) > 0 {
		cfg.Spec.Properties = &runtime.RawExtension{Raw: []byte(props[0])}
	}
	return cfg
}

func TestAProjectReadsAConfigItsIdentityMayGet(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.AuthenticateApplication, false)
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "risk"}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "risk-scoring", Labels: map[string]string{access.LabelTenant: "risk"}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "scoring"}, Status: v1alpha1.ProjectStatus{Namespace: "risk-scoring", Phase: v1alpha1.NamespaceReady}},
		&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "data-warehouse", Name: "warehouse-dsn"}},
		&rbacv1.Role{ObjectMeta: metav1.ObjectMeta{Namespace: "data-warehouse", Name: "vela-share:risk-scoring"},
			Rules: []rbacv1.PolicyRule{{Verbs: []string{"get"}, APIGroups: []string{"config.oam.dev"}, Resources: []string{"configs"}, ResourceNames: []string{"warehouse-dsn"}}}},
		&rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Namespace: "data-warehouse", Name: "vela-share:risk-scoring"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: "vela-share:risk-scoring"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: "risk-scoring", Name: access.ProjectServiceAccount}}},
	).Build()
	ctx := context.Background()
	require.NoError(t, AllowConfigAccess(ctx, cli, "get", "data-warehouse", "warehouse-dsn", "", "risk-scoring"), "shared with scoring")
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "data-warehouse", "other", "", "risk-scoring"), "only what the share names")
	require.Error(t, AllowConfigAccess(ctx, cli, "get", "data-warehouse", "warehouse-dsn", "", "plain"), "not for a namespace in no Tenant")
}
