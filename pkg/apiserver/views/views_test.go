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
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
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
		&corev1.Secret{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "spoke", Annotations: map[string]string{"cluster.core.oam.dev/cluster-alias": "Spoke one"},
			Labels: map[string]string{"region": "eu", "customer": "acme", "cluster.core.oam.dev/cluster-credential-type": "X509Certificate"}}},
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
		require.Empty(t, ts[1].Spec.Labels, "none are shown until the platform says which")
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

// A project uses its Tenants' definitions as its own, but for a privileged one, so it is told of them.
func TestAProjectIsToldOfItsTenantsDefinitions(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	c, ctx := hub(), context.Background()
	comp := func(ns, name string, labels map[string]string) *v1beta1.ComponentDefinition {
		return &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name, Labels: labels}}
	}
	tenant := &v1alpha1.Tenant{}
	require.NoError(t, c.Get(ctx, client.ObjectKey{Name: "payments"}, tenant))
	tenant.Spec.Parent = "acme"
	require.NoError(t, c.Update(ctx, tenant))
	for _, o := range []client.Object{
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}}, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "other"}},
		comp("vela-tenant-payments", "ledger", nil), comp("vela-tenant-acme", "queue", nil), comp("vela-tenant-other", "secret", nil),
		comp("vela-tenant-payments", "raw", map[string]string{roles.LabelPrivileged: "true"}),
	} {
		require.NoError(t, c.Create(ctx, o))
	}
	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
	defs, err := v.Definitions(ctx, "payments-api")
	require.NoError(t, err)
	require.Equal(t, []string{"payments-api.checkout", "vela-system.webservice", "vela-tenant-acme.queue", "vela-tenant-payments.ledger"},
		names(defs, func(d struct2) string { return d.Name }))
	require.Equal(t, "Tenant acme's", defs[2].Spec.Granted)
	require.Equal(t, "Tenant payments's", defs[3].Spec.Granted)
	require.Equal(t, "vela-tenant-payments", defs[3].Spec.Home)
}

// A listing needs what a definition is called and what it is for; its code stays with whoever may read the CRD.
func TestADefinitionsViewSaysWhatItIsAndNeverItsCode(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeOff
	code := &apicommon.Schematic{CUE: &apicommon.CUE{Template: "output: SECRETSAUCE"}}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "plain", Labels: map[string]string{"tier": "gold"}}},
		&v1beta1.ComponentDefinition{
			ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "aws-v1alpha1-rds",
				OwnerReferences: []metav1.OwnerReference{{APIVersion: "core.oam.dev/v1beta1", Kind: "Application", Name: "addon-aws", UID: "1"}},
				Labels:          map[string]string{"definition.oam.dev/crate": "aws", "team": "data", "custom.definition.oam.dev/deprecated": "true"},
				Annotations: map[string]string{
					"definition.oam.dev/crate-full-name":               "aws-v1alpha1-rds",
					"definition.oam.dev/deprecated-by":                 "addon/aws@2.0.0",
					"kubectl.kubernetes.io/last-applied-configuration": "SECRETSAUCE",
					"example.com/notes":                                "SECRETSAUCE"}},
			Spec: v1beta1.ComponentDefinitionSpec{Crate: "aws", APIVersion: "v1alpha1", Abstract: true, Version: "1.2.3",
				Workload: apicommon.WorkloadTypeDescriptor{Definition: apicommon.WorkloadGVK{APIVersion: "apps/v1", Kind: "Deployment"}},
				Status:   &apicommon.Status{HealthPolicy: "isHealth: SECRETSAUCE"}, Schematic: code}},
		&v1beta1.TraitDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "scaler"},
			Spec: v1beta1.TraitDefinitionSpec{AppliesToWorkloads: []string{"deployments.apps"}, Schematic: code}},
	).Build()
	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
	defs, err := v.Definitions(context.Background(), "plain")
	require.NoError(t, err)
	require.Len(t, defs, 2)

	rds := defs[0]
	require.Equal(t, "v1alpha1", rds.Spec.APIVersion)
	require.Equal(t, "1.2.3", rds.Spec.Version)
	require.Equal(t, "aws", rds.Spec.Addon)
	require.True(t, rds.Spec.Abstract)
	require.Equal(t, api.Workload{APIVersion: "apps/v1", Kind: "Deployment"}, *rds.Spec.Workload)
	require.Equal(t, "data", rds.Labels["team"], "vela component --label selects by a definition's own labels")
	require.Equal(t, "component", rds.Labels[views.LabelKind])
	require.Equal(t, map[string]string{"definition.oam.dev/crate-full-name": "aws-v1alpha1-rds", "definition.oam.dev/deprecated-by": "addon/aws@2.0.0"}, rds.Annotations)
	require.Equal(t, []string{"deployments.apps"}, defs[1].Spec.AppliesTo)

	b, err := json.Marshal(defs)
	require.NoError(t, err)
	require.NotContains(t, string(b), "SECRETSAUCE")
}

// Admission refuses a definition whose own restrictions keep it from the namespace, granted or not.
func TestADefinitionRestrictedFromTheNamespaceIsLeftOut(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	restricted := func(name string, r *apicommon.DefinitionRestrictions) *v1beta1.ComponentDefinition {
		return &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Spec: v1beta1.ComponentDefinitionSpec{Restrictions: r}}
	}
	c := hub()
	for _, d := range []*v1beta1.ComponentDefinition{
		restricted("elsewhere", &apicommon.DefinitionRestrictions{Namespaces: []string{"other"}}),
		restricted("by-name", &apicommon.DefinitionRestrictions{Namespaces: []string{"payments-*"}}),
		restricted("by-label", &apicommon.DefinitionRestrictions{NamespaceSelector: &metav1.LabelSelector{MatchLabels: map[string]string{tenancy.LabelTenant: "payments"}}}),
	} {
		require.NoError(t, c.Create(context.Background(), d))
	}
	require.NoError(t, c.Create(context.Background(), use("restricted", "componentdefinitions", "vela-system.elsewhere", "vela-system.by-name", "vela-system.by-label")))
	require.NoError(t, c.Create(context.Background(), bind("payments-api", "restricted")))
	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
	for ns, want := range map[string][]string{
		"payments-api": {"payments-api.checkout", "vela-system.by-label", "vela-system.by-name", "vela-system.webservice"},
		"plain":        {"vela-system.aws-rds", "vela-system.webservice"},
	} {
		access.AccessMode = access.ModeEnforce
		defs, err := v.Definitions(context.Background(), ns)
		require.NoError(t, err)
		require.Equal(t, want, names(defs, func(d struct2) string { return d.Name }), ns)
	}
}

// A get goes by name, so two kinds sharing one must not answer for each other.
func TestTwoKindsSharingANameAreToldApart(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeOff
	at := metav1.ObjectMeta{Namespace: "vela-system", Name: "backup"}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "plain"}},
		&v1beta1.ComponentDefinition{ObjectMeta: at}, &v1beta1.TraitDefinition{ObjectMeta: at},
		&v1beta1.TraitDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "scaler"}}).Build()
	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
	defs, err := v.Definitions(context.Background(), "plain")
	require.NoError(t, err)
	require.Equal(t, []string{"vela-system.backup.component", "vela-system.backup.trait", "vela-system.scaler"}, names(defs, func(d struct2) string { return d.Name }))
}

func TestDestinationsCarryTheLabelsThePlatformShows(t *testing.T) {
	for name, tc := range map[string]struct {
		properties string
		want       map[string]string
	}{
		"those listed":                 {`{"visibleClusterLabels":["region","tier"]}`, map[string]string{"region": "eu"}},
		"none listed":                  {`{"visibleClusterLabels":[]}`, nil},
		"a Config that says nothing":   {`{}`, nil},
		"a Config that cannot be read": {`{"visibleClusterLabels":["region"],"limits":7}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			c := hub()
			require.NoError(t, c.Create(context.Background(), &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: roles.ConfigName},
				Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(tc.properties)}}}))
			ts, err := (&views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}).Destinations(context.Background(), "payments-api")
			require.NoError(t, err)
			require.Equal(t, "Spoke one", ts[1].Spec.Alias)
			require.Equal(t, tc.want, ts[1].Spec.Labels)
		})
	}
}

func TestADefinitionsFormIsGiven(t *testing.T) {
	c := hub()
	in := func(name string, data map[string]string) {
		require.NoError(t, c.Create(context.Background(), &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Data: data}))
	}
	in("component-schema-webservice", map[string]string{"openapi-v3-json-schema": `{"type":"object","properties":{"image":{"type":"string"}}}`,
		"ui-schema": `[{"jsonKey":"image","label":"Image","uiType":"Input"}]`})
	in("component-uischema-webservice", map[string]string{"ui-schema": `[{"jsonKey":"image","label":"Container Image"}]`})
	v := &views.Views{Client: c}
	form := v.Form(context.Background(), "component", "vela-system", "webservice")
	require.NotNil(t, form)
	require.Contains(t, string(form.Raw), `{"parameters":[{`)
	require.Contains(t, string(form.Raw), "Container Image")
	require.Nil(t, v.Form(context.Background(), "component", "vela-system", "aws-rds"))
}
