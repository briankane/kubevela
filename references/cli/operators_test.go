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
package cli

import (
	"bytes"
	"context"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func operatorsHub(t *testing.T) (client.Client, func(args ...string) (string, string, error)) {
	c := interceptor.NewClient(fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{ProjectRoles: map[v1alpha1.ProjectRole]v1alpha1.ProjectRoleSettings{"developer": {OperationImpact: []v1alpha1.OperationImpact{"safe"}}}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Status: v1alpha1.ProjectStatus{Destinations: []string{"prod/payments-api"}}},
		&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "registry", Labels: map[string]string{"a": "b"}}}).Build(), interceptor.Funcs{
		List: func(ctx context.Context, w client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
			if _, ok := list.(*configv1alpha1.ConfigTemplateList); ok { // as a Tenant's admin, whose role leaves them out
				return apierrors.NewForbidden(configTemplates.GroupResource(), "", nil)
			}
			return w.List(ctx, list, opts...)
		},
		Get: func(ctx context.Context, w client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			if _, ok := obj.(*configv1alpha1.ConfigTemplate); ok {
				return apierrors.NewForbidden(configTemplates.GroupResource(), key.Name, nil)
			}
			return w.Get(ctx, key, obj, opts...)
		}})
	return c, func(args ...string) (string, string, error) {
		out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
		f, streams := velacmd.NewTestFactory(&rest.Config{}, c), util.IOStreams{In: &bytes.Buffer{}, Out: out, ErrOut: errOut}
		cmd := &cobra.Command{Use: "vela", SilenceErrors: true, SilenceUsage: true}
		cmd.AddCommand(TenantCommandGroup(f, "", streams), ProjectCommandGroup(f, common.Args{Schema: common.Scheme}, "", streams), AccessCommandGroup(f, "", streams))
		cmd.SetArgs(args)
		err := cmd.ExecuteContext(t.Context())
		return out.String(), errOut.String(), err
	}
}

func TestSettingWhoRunsAndApproves(t *testing.T) {
	c, vela := operatorsHub(t)
	show := func() string {
		out, _, err := vela("tenant", "operators", "show", "payments")
		require.NoError(t, err)
		return out
	}
	require.Regexp(t, `developer +safe +-`, show(), "what the Tenant above says is counted")
	_, _, err := vela("tenant", "operators", "set", "payments", "developer", "--runs", "safe,disruptive")
	require.NoError(t, err)
	_, _, err = vela("tenant", "operators", "set", "payments", "developer", "--approves", "safe")
	require.NoError(t, err)
	require.Regexp(t, `developer +safe, disruptive +safe`, show(), "one not given stays")
	_, _, err = vela("tenant", "operators", "set", "payments", "developer", "--runs", "none")
	require.NoError(t, err)
	require.Regexp(t, `developer +- +safe`, show())
	_, _, err = vela("tenant", "operators", "set", "payments", "developer", "--inherit")
	require.NoError(t, err)
	require.Empty(t, tenant(t, c, "payments").Spec.ProjectRoles)
	for _, bad := range [][]string{{"viewer", "--runs", "safe"}, {"developer"}, {"developer", "--runs", "risky"}, {"developer", "--runs", "safe", "--inherit"}} {
		_, _, err = vela(append([]string{"tenant", "operators", "set", "payments"}, bad...)...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}
	_, _, err = vela("tenant", "operators", "show", "none")
	require.ErrorContains(t, err, "there is no Tenant none")

	_, said, err := vela("project", "operators", "set", "payments/api", "prod", "--roles", "operator,admin")
	require.NoError(t, err)
	require.Contains(t, said, "On prod, operations of project payments/api are run by: operator, admin.")
	out, _, err := vela("project", "operators", "show", "payments/api")
	require.NoError(t, err)
	require.Regexp(t, `(?s)local +admin, developer, operator\n.*prod +admin, operator\n`, out)
	_, _, err = vela("project", "operators", "set", "payments/api", "mars", "--roles", "all")
	require.ErrorContains(t, err, "does not deploy to mars")
	_, _, err = vela("project", "operators", "set", "payments/api", "prod", "--roles", "viewer")
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
}

func TestKeepingAConfigFromATenantsProjects(t *testing.T) {
	c, vela := operatorsHub(t)
	labels := func() map[string]string {
		got := &configv1alpha1.Config{}
		require.NoError(t, c.Get(t.Context(), client.ObjectKey{Namespace: "vela-tenant-payments", Name: "registry"}, got))
		return got.Labels
	}
	_, _, err := vela("access", "private", "config/registry", "--tenant", "payments")
	require.NoError(t, err)
	require.Equal(t, map[string]string{"a": "b", access.LabelPrivate: "true"}, labels())
	out, _, err := vela("access", "private", "--tenant", "payments")
	require.NoError(t, err)
	require.Regexp(t, `config/registry +no`, out)
	_, _, err = vela("access", "private", "config/registry", "--tenant", "payments", "--off")
	require.NoError(t, err)
	require.Equal(t, map[string]string{"a": "b"}, labels())
	_, _, err = vela("access", "private", "config/none", "--tenant", "payments")
	require.ErrorContains(t, err, "there is no config/none in Tenant payments")
	_, _, err = vela("access", "private", "config-template/registry", "--tenant", "payments")
	require.Equal(t, ui.CodeNotPermitted, ui.ExitCode(err))
	require.ErrorContains(t, err, "config templates are the Platform's")
	for _, bad := range [][]string{{"config/registry"}, {"registry", "--tenant", "payments"}, {"--tenant", "payments", "--off"}} {
		_, _, err = vela(append([]string{"access", "private"}, bad...)...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}
}
