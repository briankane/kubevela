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
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/calls"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

// tenantHub is payments and its project payments-api, whose composition definitions the hub honours, under enforce.
// grants are the roles payments holds, by name, as verb-use rules.
func tenantHub(t *testing.T, grants []rbacv1.PolicyRule, objs ...client.Object) client.Client {
	t.Helper()
	prev, external := access.AccessMode, cuex.EnableExternalPackageForDefaultCompiler
	access.AccessMode, cuex.EnableExternalPackageForDefaultCompiler = access.ModeEnforce, false
	objs = append(objs,
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{tenancy.LabelTenant: "payments"}}},
		&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Name: CompositionSettingsName, Namespace: "vela-system"},
			Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(`{"allowedNamespaces":["vela-tenant-payments"]}`)}}},
		&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "granted"}, Rules: grants},
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "vela:tenant:payments:grant:granted"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "granted"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: access.TenantGroup("payments")}}})
	c := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(objs...).Build()
	check := &calls.Check{Reader: c, Decider: access.Local{Reader: c}}
	velacuex.SetCallCheck(check.Call)
	CheckCompositions(check)
	t.Cleanup(func() {
		access.AccessMode, cuex.EnableExternalPackageForDefaultCompiler = prev, external
		velacuex.SetCallCheck(nil)
		CheckCompositions(nil)
	})
	return c
}

func use(resource string, names ...string) rbacv1.PolicyRule {
	group := "core.oam.dev"
	if resource == calls.ResourceFunctions {
		group = "cue.oam.dev"
	}
	return rbacv1.PolicyRule{Verbs: []string{access.VerbUse}, APIGroups: []string{group}, Resources: []string{resource}, ResourceNames: names}
}

// A Tenant's composition makes the calls its Tenant is granted, and no others; one of the hub's makes any.
func TestATenantsCompositionCallsWhatItsTenantIsGranted(t *testing.T) {
	var sent atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		sent.Add(1)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	reads := "import \"vela/http\"\nparameter: {}\n#apply: {get: http.#Do & {$params: {method: \"GET\", url: \"" + srv.URL + "\"}}, errs: []}"
	for _, tc := range []struct {
		name, home string
		grants     []rbacv1.PolicyRule
		refused    bool
	}{
		{name: "not granted", home: "vela-tenant-payments", refused: true},
		{name: "granted", home: "vela-tenant-payments", grants: []rbacv1.PolicyRule{use(calls.ResourceFunctions, "vela/http.#Do")}},
		{name: "the hub's", home: "vela-system"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sent.Store(0)
			def := compositionDef("reads", reads, true)
			def.Namespace = tc.home
			c := tenantHub(t, tc.grants, def)
			app := compositionApp("shop", "payments-api", common.ApplicationComponent{Name: "s", Type: "reads"})
			plans, err := PlanApplication(context.Background(), c, app, nil)
			if tc.refused {
				require.Contains(t, planText(plans, err), "vela-tenant-payments/reads may not call vela/http.#Do")
				require.Zero(t, sent.Load())
				return
			}
			require.NoError(t, err)
			require.NotContains(t, planText(plans, err), "may not call")
			require.Equal(t, int32(1), sent.Load())
		})
	}
}

// A part is made from a definition the composition's own home may use: a Tenant's composition is no way round a grant.
func TestATenantsCompositionUsesWhatItsTenantIsGranted(t *testing.T) {
	const wraps = "import \"vela/composition\"\nparameter: {}\n#apply: {in: composition.#Component & {$params: {name: \"in\", type: \"inner\", properties: {}}}, errs: []}"
	inner := "parameter: {}\n#apply: {errs: []}"
	for _, tc := range []struct {
		name, home, innerHome string
		privileged            bool
		grants                []rbacv1.PolicyRule
		refused               bool
	}{
		{name: "the hub's, not granted", home: "vela-tenant-payments", innerHome: "vela-system", refused: true},
		{name: "the hub's, granted", home: "vela-tenant-payments", innerHome: "vela-system", grants: []rbacv1.PolicyRule{use("componentdefinitions", "vela-system.inner")}},
		{name: "its own", home: "vela-tenant-payments", innerHome: "vela-tenant-payments"},
		{name: "a privileged one of its own", home: "vela-tenant-payments", innerHome: "vela-tenant-payments", privileged: true, refused: true},
		{name: "from a composition of the hub's", home: "vela-system", innerHome: "vela-system"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outer, in := compositionDef("wraps", wraps, true), compositionDef("inner", inner, true)
			outer.Namespace, in.Namespace = tc.home, tc.innerHome
			if tc.privileged {
				in.Labels = map[string]string{"access.oam.dev/privileged": "true"}
			}
			c := tenantHub(t, tc.grants, outer, in)
			app := compositionApp("shop", "payments-api", common.ApplicationComponent{Name: "s", Type: "wraps"})
			plans, err := PlanApplication(context.Background(), c, app, nil)
			const why = "may not use ComponentDefinition"
			if tc.refused {
				require.Contains(t, planText(plans, err), "ComponentDefinition vela-tenant-payments/wraps "+why)
				return
			}
			require.NoError(t, err)
			require.NotContains(t, planText(plans, err), why)
		})
	}
}

func planText(plans []ComponentPlan, err error) string {
	if err != nil {
		return err.Error()
	}
	var b strings.Builder
	WriteCompositionPlans(&b, "shop", []string{"s"}, plans)
	return b.String()
}
