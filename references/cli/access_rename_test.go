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
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func TestAccessRename(t *testing.T) {
	tenant := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{
		Admins: []v1alpha1.TenantAdmin{{Subject: rbacv1.Subject{Kind: rbacv1.UserKind, Name: "ann"}}}}}
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(tenant, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "other"}}).Build()
	run := func(args ...string) string {
		out := &bytes.Buffer{}
		cmd := newAccessRenameCommand(fixedClient{c}, util.IOStreams{Out: out, ErrOut: out})
		cmd.SetArgs(args)
		require.NoError(t, cmd.Execute())
		return out.String()
	}
	admins := func() (out []string) {
		got := &v1alpha1.Tenant{}
		require.NoError(t, c.Get(context.Background(), client.ObjectKeyFromObject(tenant), got))
		for _, a := range got.Spec.Admins {
			out = append(out, a.Subject.Name)
		}
		return out
	}
	require.Equal(t, "Tenant payments\n1 would change, 0 failed\n", run("ann", "oidc:ann", "--dry-run"))
	require.Equal(t, []string{"ann"}, admins())
	require.Equal(t, "Tenant payments\n1 changed, 0 failed\n", run("ann", "oidc:ann"))
	require.Equal(t, []string{"ann", "oidc:ann"}, admins())
	require.Equal(t, "0 changed, 0 failed\n", run("ann", "oidc:ann"))
	file := filepath.Join(t.TempDir(), "names.yaml")
	require.NoError(t, os.WriteFile(file, []byte("ann: oidc:ann\nbob: oidc:bob\n"), 0o600))
	run("-f", file, "--finish")
	require.Equal(t, []string{"oidc:ann"}, admins())
}

func TestAccessRenameRefusesNamesItWouldMix(t *testing.T) {
	file := filepath.Join(t.TempDir(), "names.yaml")
	for content, want := range map[string]string{"ann: eve\nbob: eve\n": "both become eve", "ann: bob\nbob: cat\n": "both an old and a new", "ann: ann\n": "not a rename", "": "names nobody"} {
		require.NoError(t, os.WriteFile(file, []byte(content), 0o600))
		_, err := renames(nil, file)
		require.ErrorContains(t, err, want)
	}
	_, err := renames([]string{"ann"}, "")
	require.Error(t, err)
}
