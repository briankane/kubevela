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

package apiserver

import (
	"context"
	"testing"

	"github.com/kubevela/pkg/multicluster"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestWhatIsReadFromTheCache(t *testing.T) {
	ctx := context.Background()
	hub := func(name string) client.Client {
		return fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
			&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}}, &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "ns"}}).Build()
	}
	c := newCaching(hub("live"), hub("cached"), hub("elsewhere"))
	require.NoError(t, c.Get(ctx, client.ObjectKey{Name: "cached"}, &corev1.Namespace{}))
	var all corev1.NamespaceList
	require.NoError(t, c.List(ctx, &all))
	require.Equal(t, "cached", all.Items[0].Name)
	require.NoError(t, c.Get(ctx, client.ObjectKey{Namespace: "ns", Name: "live"}, &corev1.Secret{}), "a Secret is never held")
	spoke := multicluster.WithCluster(ctx, "spoke")
	require.NoError(t, c.Get(spoke, client.ObjectKey{Name: "elsewhere"}, &corev1.Namespace{}), "the cache is the hub's")
	require.NoError(t, c.Get(spoke, client.ObjectKey{Namespace: "ns", Name: "elsewhere"}, &corev1.Secret{}), "live reads only the hub")
	var there corev1.SecretList
	require.NoError(t, c.List(spoke, &there))
	require.Equal(t, "elsewhere", there.Items[0].Name)
}
