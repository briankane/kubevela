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
	"errors"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// An API server refuses a status that lacks what the shipped CRD requires.
func TestAgainstAnAPIServer(t *testing.T) {
	var paths []string
	for _, n := range []string{"clusterpools", "spokeclusters", "sharedinfrastructures", "clusterrollouts", "clusterplanerevisions", "clusterblueprintrevisions", "applications", "resourcetrackers"} {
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
	var made v1beta1.SpokeCluster
	require.NoError(t, hub.Get(ctx, client.ObjectKey{Namespace: "infra", Name: pool.Status.Members[0].Name}, &made))
	require.Equal(t, "a2b526bab3b03d9e", made.Annotations[v1beta1.AnnotationPoolMemberTemplate])

	for _, bad := range []string{"some", "-1", "5.5%"} {
		pool.Spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{MaxSurge: ptr.To(intstr.FromString(bad))}
		require.Error(t, hub.Update(ctx, pool.DeepCopy()), bad)
	}
	pool.Spec.UpdateStrategy = &v1beta1.ClusterPoolUpdateStrategy{MaxSurge: ptr.To(intstr.FromString("100%"))}
	require.NoError(t, hub.Update(ctx, pool))
	require.Equal(t, v1beta1.ClusterPoolUpdateStrategy{Type: v1beta1.PoolRollingUpdate, MaxSurge: ptr.To(intstr.FromString("100%")), MaxUnavailable: ptr.To(intstr.FromInt32(0))}, *pool.Spec.UpdateStrategy)

	for _, bad := range []func(s *v1beta1.SpokeClusterSpec){
		func(s *v1beta1.SpokeClusterSpec) { s.Mode = v1beta1.SpokeClusterModeConnect },
		func(s *v1beta1.SpokeClusterSpec) { s.BlueprintRef = nil },
		func(s *v1beta1.SpokeClusterSpec) {
			s.Provision = &v1beta1.SpokeClusterProvision{DeletionPolicy: v1beta1.ProvisionDeletionPolicyOrphan}
		},
	} {
		p := pool.DeepCopy()
		bad(&p.Spec.Template.Spec)
		require.ErrorContains(t, hub.Update(ctx, p), "has to be")
	}

	// A refusal names the member, which has another name at every try.
	refused := &v1beta1.ClusterPool{}
	require.NoError(t, yaml.Unmarshal([]byte(poolYAML), refused))
	refused.Name, refused.UID = "refused", ""
	require.NoError(t, hub.Create(ctx, refused))
	watching, err := client.NewWithWatch(cfg, client.Options{Scheme: scheme})
	require.NoError(t, err)
	var tries atomic.Int32
	refusing := interceptor.NewClient(watching, interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
		if o.GetLabels()[v1beta1.LabelClusterPool] != "refused" {
			return c.Create(ctx, o, opts...)
		}
		tries.Add(1)
		return errors.New(o.GetName() + " is refused")
	}})
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{Scheme: scheme, Metrics: metricsserver.Options{BindAddress: "0"}})
	require.NoError(t, err)
	require.NoError(t, (&Reconciler{Client: refusing, APIReader: hub}).SetupWithManager(mgr))
	running, stop := context.WithCancel(ctx)
	ended := make(chan error, 1)
	go func() { ended <- mgr.Start(running) }()
	defer func() { stop(); require.NoError(t, <-ended) }()
	said := func() string {
		require.NoError(t, hub.Get(ctx, client.ObjectKeyFromObject(refused), refused))
		return refused.Status.Message
	}
	require.Eventually(t, func() bool { return strings.Contains(said(), "is refused") }, 10*time.Second, 50*time.Millisecond)
	time.Sleep(3 * time.Second)
	require.Equal(t, int32(1), tries.Load(), "what a pool says of itself is no reason to try again at once")
	require.Equal(t, int64(1), refused.Generation, "only the finalizer was written")

	said()
	refused.Spec.Template.NamePrefix = "other"
	require.NoError(t, hub.Update(ctx, refused))
	require.Eventually(t, func() bool { return strings.Contains(said(), "other-") }, 5*time.Second, 50*time.Millisecond, "a changed pool is looked at at once")
}
