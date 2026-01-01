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
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/composition"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestCompositionSecrets(t *testing.T) {
	ctx := context.Background()
	theirs := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "theirs", Namespace: "team-a"}, Data: map[string][]byte{"k": []byte("v")}}
	cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(theirs).Build()
	s := compositionSecrets{cli: cli}
	p := composition.Placement{Namespace: "team-a"}
	owner := composition.SecretOwner{App: "shop", AppNamespace: "team-a", Path: "orders/user"}

	require.NoError(t, s.Write(ctx, p, owner, "conn", map[string]string{"password": "pw1"}))
	got := &corev1.Secret{}
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "team-a", Name: "conn"}, got))
	require.Equal(t, "pw1", string(got.Data["password"]))
	require.Equal(t, map[string]string{"app.oam.dev/name": "shop", "app.oam.dev/namespace": "team-a", LabelCompositionPath: "orders.user"}, got.Labels)

	require.NoError(t, s.Write(ctx, p, owner, "conn", map[string]string{"password": "pw2"}), "its own Secret is updated")
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "team-a", Name: "conn"}, got))
	require.Equal(t, "pw2", string(got.Data["password"]))

	err := s.Write(ctx, p, owner, "theirs", map[string]string{"password": "pw"})
	require.ErrorContains(t, err, "Secret team-a/theirs exists and was not written by orders/user of Application shop")
	require.NoError(t, s.Delete(ctx, p, owner, "theirs"), "someone else's is left alone")
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "team-a", Name: "theirs"}, got))
	require.Equal(t, "v", string(got.Data["k"]))

	require.NoError(t, s.Delete(ctx, p, owner, "conn"))
	require.True(t, kerrors.IsNotFound(cli.Get(ctx, client.ObjectKey{Namespace: "team-a", Name: "conn"}, got)))
	require.NoError(t, s.Delete(ctx, p, owner, "conn"), "gone already is no error")
}
