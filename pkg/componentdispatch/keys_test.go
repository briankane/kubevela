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

package componentdispatch

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func fakeClient(t *testing.T) client.Client {
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	return fake.NewClientBuilder().WithScheme(scheme).Build()
}

func TestSigningKeysAreCreatedOnce(t *testing.T) {
	ctx, cli := context.Background(), fakeClient(t)
	first, err := EnsureSigningKeys(ctx, cli, "vela-system")
	require.NoError(t, err)
	require.NotEmpty(t, first.Active)
	require.Len(t, first.Keys, 1)

	again, err := EnsureSigningKeys(ctx, cli, "vela-system")
	require.NoError(t, err)
	require.Equal(t, first.Active, again.Active)
	require.Equal(t, first.Keys, again.Keys, "the stored key is reused, not regenerated")

	c := &v1alpha1.Component{ObjectMeta: metav1.ObjectMeta{Name: "c", Namespace: "ns"}, Spec: v1alpha1.ComponentSpec{Revision: 1}}
	require.NoError(t, again.Signer().Sign(c))
	require.NoError(t, first.Trusted().Verify(c))
}

func TestRotationKeepsTheOldKeyTrustedUntilRetired(t *testing.T) {
	ctx, cli := context.Background(), fakeClient(t)
	before, err := EnsureSigningKeys(ctx, cli, "vela-system")
	require.NoError(t, err)
	signedBefore := &v1alpha1.Component{ObjectMeta: metav1.ObjectMeta{Name: "c", Namespace: "ns"}, Spec: v1alpha1.ComponentSpec{Revision: 1}}
	require.NoError(t, before.Signer().Sign(signedBefore))

	after, err := RotateSigningKey(ctx, cli, "vela-system")
	require.NoError(t, err)
	require.NotEqual(t, before.Active, after.Active)
	require.Len(t, after.Keys, 2)
	require.NoError(t, after.Trusted().Verify(signedBefore), "the old key is still trusted")

	err = RetireSigningKey(ctx, cli, "vela-system", after.Active)
	require.ErrorContains(t, err, "active")

	require.NoError(t, RetireSigningKey(ctx, cli, "vela-system", before.Active))
	retired, err := EnsureSigningKeys(ctx, cli, "vela-system")
	require.NoError(t, err)
	require.Len(t, retired.Keys, 1)
	require.ErrorIs(t, retired.Trusted().Verify(signedBefore), ErrUntrustedKey)
}

func TestTrustSecretRoundTrip(t *testing.T) {
	ring, err := EnsureSigningKeys(context.Background(), fakeClient(t), "vela-system")
	require.NoError(t, err)
	secret := &corev1.Secret{Data: TrustSecretData(ring.Trusted())}
	keys, err := TrustedKeysFromSecret(secret)
	require.NoError(t, err)
	require.Equal(t, ring.Trusted(), keys)

	secret.Data["bad"] = []byte("short")
	_, err = TrustedKeysFromSecret(secret)
	require.ErrorContains(t, err, `"bad"`)
}

func TestNoTrustedKeysSaysSo(t *testing.T) {
	c := &v1alpha1.Component{Spec: v1alpha1.ComponentSpec{Signature: v1alpha1.ComponentSignature{KeyID: "hub-1", Value: "c2ln"}}}
	err := TrustedKeys{}.Verify(c)
	require.ErrorIs(t, err, ErrUntrustedKey)
	require.ErrorContains(t, err, "trusts no hub keys")
}
