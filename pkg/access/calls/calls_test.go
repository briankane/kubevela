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

package calls_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/calls"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

type params struct {
	Params string `json:"$params"`
}

type returns struct {
	Returns string `json:"$returns"`
}

// echo is vela/echo, with a read and a write, counting the calls that reach it.
func echo(t *testing.T, made *atomic.Int32) *cuex.Compiler {
	t.Helper()
	fn := cuexruntime.GenericProviderFn[params, returns](func(_ context.Context, p *params) (*returns, error) {
		made.Add(1)
		return &returns{Returns: p.Params}, nil
	})
	pkg, err := cuexruntime.NewInternalPackage("echo", `
package echo

#Get: {
	#do:       "get"
	#provider: "echo"
	#effect:   "read"
	$params:   string
	$returns?: string
}
#Hash: {
	#do:       "hash"
	#provider: "echo"
	#effect:   "none"
	$params:   string
	$returns?: string
}
#Put: {
	#do:       "put"
	#provider: "echo"
	$params:   string
	$returns?: string
}`, map[string]cuexruntime.ProviderFn{"get": fn, "put": fn, "hash": fn})
	require.NoError(t, err)
	return cuex.NewCompilerWithInternalPackages(pkg)
}

// hub has payments-api, a project under payments whose identity may call vela/echo.#Get, and plain, a namespace
// that is no project's.
func hub() client.Client {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	return fake.NewClientBuilder().WithScheme(s).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{}, Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{tenancy.LabelTenant: "payments"}}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "plain"}},
		&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "vela:packages:echo:read"}, Rules: []rbacv1.PolicyRule{{
			Verbs: []string{access.VerbUse}, APIGroups: []string{"cue.oam.dev"}, Resources: []string{"packages/functions"}, ResourceNames: []string{"vela/echo.#Get"}}}},
		&rbacv1.RoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "reads", Namespace: "payments-api"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "vela:packages:echo:read"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.ServiceAccountKind, Namespace: "payments-api", Name: access.ProjectServiceAccount}}},
		// payments' grants go to the group every project and definition under it carries.
		&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "vela:tenant:payments:grant:echo-read"},
			RoleRef:  rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "vela:packages:echo:read"},
			Subjects: []rbacv1.Subject{{Kind: rbacv1.GroupKind, APIGroup: rbacv1.GroupName, Name: access.TenantGroup("payments")}}},
	).Build()
}

func TestCallsAreCheckedAsTheDefinitionsHome(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	c := hub()
	in := func(ns, defNs string) context.Context {
		ctx := renderscope.WithAppNamespace(context.Background(), ns)
		return renderscope.WithDefinition(ctx, renderscope.DefinitionRef{Kind: "WorkflowStepDefinition", Name: "notify", Namespace: defNs})
	}
	for _, tc := range []struct {
		name, fn string
		ctx      context.Context
		mode     access.Mode
		refusal  string
	}{
		{name: "a project's definition calls what its home is granted", fn: "Get", ctx: in("payments-api", "payments-api"), mode: access.ModeEnforce},
		{name: "a project's definition is refused what its home is not granted", fn: "Put", ctx: in("payments-api", "payments-api"), mode: access.ModeEnforce,
			refusal: "WorkflowStepDefinition payments-api/notify may not call vela/echo.#Put: its home payments-api holds no role granting use of packages/functions vela/echo.#Put"},
		{name: "pure computation needs no grant", fn: "Hash", ctx: in("payments-api", "payments-api"), mode: access.ModeEnforce},
		{name: "a Tenant's definition calls what the Tenant is granted", fn: "Get", ctx: in("payments-api", "vela-tenant-payments"), mode: access.ModeEnforce},
		{name: "and nothing else", fn: "Put", ctx: in("payments-api", "vela-tenant-payments"), mode: access.ModeEnforce,
			refusal: "WorkflowStepDefinition vela-tenant-payments/notify may not call vela/echo.#Put: its home vela-tenant-payments holds no role granting use"},
		{name: "a hub definition calls anything for the project", fn: "Put", ctx: in("payments-api", "vela-system"), mode: access.ModeEnforce},
		{name: "a definition with no namespace lives in the Application's", fn: "Put", ctx: in("payments-api", ""), mode: access.ModeEnforce, refusal: "may not call vela/echo.#Put"},
		{name: "a namespace that is no project's keeps the old rules", fn: "Put", ctx: in("plain", "plain"), mode: access.ModeEnforce},
		{name: "outside a render nothing is checked", fn: "Put", ctx: context.Background(), mode: access.ModeEnforce},
		{name: "audit logs the refusal and runs the call", fn: "Put", ctx: in("payments-api", "payments-api"), mode: access.ModeAudit},
		{name: "off checks nothing", fn: "Put", ctx: in("payments-api", "payments-api"), mode: access.ModeOff},
		{name: "a read-only render makes no write, even a hub definition's", fn: "Put", ctx: calls.ReadOnly(in("payments-api", "vela-system")), mode: access.ModeOff,
			refusal: "a render writes nothing, and vela/echo.#Put writes"},
		{name: "a read-only render still reads", fn: "Get", ctx: calls.ReadOnly(in("payments-api", "payments-api")), mode: access.ModeEnforce},
	} {
		t.Run(tc.name, func(t *testing.T) {
			access.AccessMode = tc.mode
			var made atomic.Int32
			compiler := echo(t, &made)
			compiler.CallCheck = (&calls.Check{Reader: c, Decider: access.Local{Reader: c}}).Call
			_, err := compiler.CompileString(tc.ctx, "import \"vela/echo\"\nout: echo.#"+tc.fn+" & {$params: \"hi\"}\n")
			if tc.refusal != "" {
				require.ErrorContains(t, err, tc.refusal)
				require.Zero(t, made.Load(), "a refused call never reaches its provider")
				return
			}
			require.NoError(t, err)
			require.Equal(t, int32(1), made.Load())
		})
	}
}
