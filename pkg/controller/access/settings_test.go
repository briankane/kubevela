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

package access

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestBrokenAccessSettingsChangeNothing(t *testing.T) {
	ctx := context.Background()
	c := fake.NewClientBuilder().WithScheme(common.Scheme).Build()
	settings := &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: roles.ConfigName},
		Spec: configv1alpha1.ConfigSpec{Properties: &runtime.RawExtension{Raw: []byte(`{"defaultGrant":"vela:definitions:standard"}`)}}}
	require.NoError(t, c.Create(ctx, settings))
	given := func() string {
		b := &rbacv1.ClusterRoleBinding{}
		require.NoError(t, c.Get(ctx, client.ObjectKey{Name: roles.DefaultGrantBinding}, b))
		return b.RoleRef.Name
	}
	running := &Generator{Client: c, SystemNamespace: "vela-system"}
	_, err := running.Reconcile(ctx, reconcile.Request{})
	require.NoError(t, err)
	require.Equal(t, "vela:definitions:standard", given())

	settings.Spec.Properties.Raw = []byte(`{"defaultGrant":"vela:all","wildcards":{"all":false}}`)
	require.NoError(t, c.Update(ctx, settings))
	_, err = running.Reconcile(ctx, reconcile.Request{})
	require.NoError(t, err, "the last good settings still hold")
	require.Equal(t, "vela:definitions:standard", given())

	restarted := &Generator{Client: c, SystemNamespace: "vela-system"}
	_, err = restarted.Reconcile(ctx, reconcile.Request{})
	require.ErrorContains(t, err, "access-roles")
	require.Equal(t, "vela:definitions:standard", given(), "a restart gives nobody more")

	settings.Spec.Properties.Raw = []byte(`{"defaultGrant":"none"}`)
	require.NoError(t, c.Update(ctx, settings))
	_, err = restarted.Reconcile(ctx, reconcile.Request{})
	require.NoError(t, err)
	require.True(t, client.IgnoreNotFound(c.Get(ctx, client.ObjectKey{Name: roles.DefaultGrantBinding}, &rbacv1.ClusterRoleBinding{})) == nil)
}
