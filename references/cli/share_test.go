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
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func TestSharingWithAnotherTenant(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}}, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "retail"}}, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "search"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}},
		&configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "links"}, Spec: configv1alpha1.ConfigSpec{TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: "namespace-access"},
			Properties: &runtime.RawExtension{Raw: []byte(`{"connections":[{"name":"a","from":"payments","to":"retail","configs":true}]}`)}}}).Build()
	vela := func(args ...string) (string, string, error) {
		out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
		cmd := AccessCommandGroup(velacmd.NewTestFactory(&rest.Config{}, c), "", util.IOStreams{In: &bytes.Buffer{}, Out: out, ErrOut: errOut})
		cmd.SilenceErrors, cmd.SilenceUsage = true, true
		cmd.SetArgs(args)
		err := cmd.ExecuteContext(t.Context())
		return out.String(), errOut.String(), err
	}
	rules := func() []v1alpha1.SharingRule {
		p := &v1alpha1.Project{}
		require.NoError(t, c.Get(t.Context(), client.ObjectKey{Namespace: "vela-tenant-payments", Name: "api"}, p))
		return p.Spec.SharingRules
	}

	_, said, err := vela("share", "config/registry", "--project", "payments/api", "--with", "retail/shop")
	require.NoError(t, err)
	require.Equal(t, "config/registry of project payments/api: shared with retail/shop.\n", said)
	require.Equal(t, []v1alpha1.SharingRule{{With: v1alpha1.SharingTargets{Projects: []string{"retail/shop"}}, Configs: []string{"registry"}}}, rules())
	for want, args := range map[string][]string{
		"has no connection to search: a hub admin makes one": {"config/registry", "--with", "search"},
		"its connection to retail opens Configs only":        {"secret/key", "--with", "retail"},
		"it is in the same Tenant":                           {"config/registry", "--with", "payments/web"},
	} {
		_, _, err = vela(append([]string{"share", "--project", "payments/api"}, args...)...)
		require.ErrorContains(t, err, want)
	}
	require.Len(t, rules(), 1, "nothing refused is written")

	// One made while a connection was there, and that is not now.
	tn := tenant(t, c, "payments")
	tn.Spec.SharingRules = []v1alpha1.SharingRule{{With: v1alpha1.SharingTargets{Tenants: []string{"search"}}, Secrets: []string{"old"}}}
	require.NoError(t, c.Update(t.Context(), tn))
	out, said, err := vela("shared", "--tenant", "payments")
	require.NoError(t, err)
	require.Regexp(t, `Tenant payments +secret/old +search +does not reach them: .*no connection to search`, out)
	require.Regexp(t, `payments/api +config/registry +retail/shop +-`, out)
	require.Contains(t, said, "It may share with retail: Configs.")

	_, _, err = vela("unshare", "config/other", "--project", "payments/api", "--with", "retail/shop")
	require.ErrorContains(t, err, "config/other is not shared with retail/shop")
	_, _, err = vela("unshare", "config/registry", "--project", "payments/api", "--with", "retail/shop")
	require.NoError(t, err)
	require.Empty(t, rules())
	for _, bad := range [][]string{{"share", "registry", "--tenant", "payments", "--with", "retail"}, {"share", "config/a", "--tenant", "payments"}, {"share", "config/a", "--with", "retail"}, {"share", "config/a", "--tenant", "payments", "--with", "retail/"}} {
		_, _, err = vela(bad...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err), "%v: %v", bad, err)
	}
}
