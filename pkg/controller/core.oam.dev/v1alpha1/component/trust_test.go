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

package component

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/pkg/componentdispatch"
)

func trustNamespace(t *testing.T) string {
	ns := strings.ToLower(strings.ReplaceAll(t.Name(), "/", "-"))
	require.NoError(t, testClient.Create(context.Background(), &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}}))
	return ns
}

func localOnly(context.Context) ([]string, error) { return nil, nil }

func TestPushedKeysAreWhatTheAgentTrusts(t *testing.T) {
	ctx, ns := context.Background(), trustNamespace(t)
	source := SecretKeySource{Reader: testClient, Namespace: ns}
	keys, err := source.TrustedKeys(ctx)
	require.NoError(t, err)
	require.Empty(t, keys, "nothing pushed yet: nothing trusted")

	pusher := &TrustPusher{Client: testClient, Namespace: ns, Clusters: localOnly, Recorder: record.NewFakeRecorder(10)}
	require.NoError(t, pusher.Push(ctx))
	ring, err := componentdispatch.EnsureSigningKeys(ctx, testClient, ns)
	require.NoError(t, err)
	keys, err = source.TrustedKeys(ctx)
	require.NoError(t, err)
	require.Equal(t, ring.Trusted(), keys)

	_, err = componentdispatch.RotateSigningKey(ctx, testClient, ns)
	require.NoError(t, err)
	require.NoError(t, pusher.Push(ctx))
	keys, err = source.TrustedKeys(ctx)
	require.NoError(t, err)
	require.Len(t, keys, 2, "both keys are trusted through a rotation")
}

func TestAKeyTheHubDidNotIssueIsRemoved(t *testing.T) {
	ctx, ns := context.Background(), trustNamespace(t)
	events := record.NewFakeRecorder(10)
	pusher := &TrustPusher{Client: testClient, Namespace: ns, Clusters: localOnly, Recorder: events}
	require.NoError(t, pusher.Push(ctx))

	trust := &corev1.Secret{}
	require.NoError(t, testClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: componentdispatch.TrustSecret}, trust))
	intruder, _, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	trust.Data["hub-intruder"] = intruder
	require.NoError(t, testClient.Update(ctx, trust))

	require.NoError(t, pusher.Push(ctx))
	require.NoError(t, testClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: componentdispatch.TrustSecret}, trust))
	require.NotContains(t, trust.Data, "hub-intruder")
	event := <-events.Events
	require.Contains(t, event, "Warning")
	require.Contains(t, event, "hub-intruder")
	require.Contains(t, event, "local")
}
