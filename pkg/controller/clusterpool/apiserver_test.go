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

package clusterpool

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// An API server refuses a status that lacks what the shipped CRD requires.
func TestAgainstAnAPIServer(t *testing.T) {
	var paths []string
	for _, n := range []string{"clusterpools", "spokeclusters", "applications", "resourcetrackers"} {
		paths = append(paths, filepath.Join("..", "..", "..", "charts", "vela-core", "crds", "core.oam.dev_"+n+".yaml"))
	}
	te := &envtest.Environment{CRDInstallOptions: envtest.CRDInstallOptions{Paths: paths, ErrorIfPathMissing: true}}
	cfg, err := te.Start()
	require.NoError(t, err)
	t.Cleanup(func() { _ = te.Stop() })
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, v1beta1.AddToScheme(scheme))
	hub, err := client.New(cfg, client.Options{Scheme: scheme})
	require.NoError(t, err)
	ctx := context.Background()
	for _, ns := range []string{"vela-system", "infra"} {
		require.NoError(t, client.IgnoreAlreadyExists(hub.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: ns}})))
	}
	pool := &v1beta1.ClusterPool{}
	require.NoError(t, yaml.Unmarshal([]byte(poolYAML), pool))
	pool.UID = ""
	require.NoError(t, hub.Create(ctx, pool))

	r := &Reconciler{Client: hub, APIReader: hub}
	at := reconcile.Request{NamespacedName: client.ObjectKeyFromObject(pool)}
	_, err = r.Reconcile(ctx, at)
	require.NoError(t, err, "none is ready yet")
	require.NoError(t, hub.Get(ctx, at.NamespacedName, pool))
	require.Equal(t, []int32{2, 0}, []int32{pool.Status.DesiredReplicas, pool.Status.ReadyReplicas})
	require.Len(t, pool.Status.Members, 2)

	// Every member of every pool would be replaced by a KubeVela that marks this template otherwise, as with a field that has
	// a new default. Members would have to be marked anew before that changes.
	var app v1beta1.Application
	require.NoError(t, hub.Get(ctx, client.ObjectKey{Namespace: "infra", Name: pool.Status.Members[0].Name}, &app))
	require.Equal(t, "61eca405d79bd7ac", app.Annotations[v1beta1.AnnotationPoolMemberTemplate])

	for _, bad := range []string{"some", "-1", "5.5%"} {
		pool.Spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{MaxSurge: ptr.To(intstr.FromString(bad))}
		require.Error(t, hub.Update(ctx, pool.DeepCopy()), bad)
	}
	pool.Spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{MaxSurge: ptr.To(intstr.FromString("100%"))}
	require.NoError(t, hub.Update(ctx, pool))
	require.Equal(t, v1beta1.ClusterPoolUpdateStrategy{Type: v1beta1.PoolRollingUpdate, MaxSurge: ptr.To(intstr.FromString("100%")), MaxUnavailable: ptr.To(intstr.FromInt32(0))}, *pool.Spec.UpdateStrategy)
}
