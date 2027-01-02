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

package tenancy

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access/roles"
	velaaccess "github.com/oam-dev/kubevela/pkg/controller/access"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Whose a cluster is changes on its SpokeCluster and nowhere else, so that alone has to bring the sets up to date.
func TestSetsFollowWhoseAClusterIs(t *testing.T) {
	e := start(t)
	_, err := envtest.InstallCRDs(e.cfg, envtest.CRDInstallOptions{Paths: []string{filepath.Join("..", "..", "..", "charts", "vela-core", "crds")}, ErrorIfPathMissing: true})
	require.NoError(t, err)
	e.create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}})
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	sc := newSpokeCluster()
	sc.SetNamespace("vela-system")
	sc.SetName("kept")
	sc.SetAnnotations(map[string]string{tenancy.AnnotationLeftBy: "gone"})
	sc.Object["spec"] = map[string]interface{}{"mode": "connect", "credential": map[string]interface{}{
		"type": "kubeconfig", "kubeconfig": map[string]interface{}{"secretRef": map[string]interface{}{"name": "kc", "key": "config"}}}}
	eventually(t, "the SpokeCluster kind is served", func() error { return client.IgnoreAlreadyExists(e.admin.Create(ctx, sc.DeepCopy())) })
	s := joined("kept")
	s.Labels["region"], s.Annotations = "eu", map[string]string{annotationSpokeOwner: "vela-system/kept"}
	e.create(s, &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "t"}, Spec: v1alpha1.TenantSpec{
		AllowedDestinations: []v1alpha1.DestinationSelector{{ClusterSelector: &metav1.LabelSelector{}, Envs: []string{"*"}}},
		Sets:                []v1alpha1.NamedSet{{Name: "eu", Kind: "clusters", Selector: metav1.LabelSelector{MatchLabels: map[string]string{"region": "eu"}}}}}})

	mgr, err := ctrl.NewManager(e.cfg, ctrl.Options{Scheme: e.scheme, Metrics: metricsserver.Options{BindAddress: "0"}})
	require.NoError(t, err)
	require.NoError(t, (&velaaccess.Generator{Client: mgr.GetClient(), SystemNamespace: "vela-system"}).SetupWithManager(mgr))
	done := make(chan error, 1)
	go func() { done <- mgr.Start(ctx) }()
	defer func() { stop(); <-done }()
	has := func(want bool) func() error {
		return func() error {
			var role rbacv1.ClusterRole
			if err := e.admin.Get(ctx, client.ObjectKey{Name: roles.TenantClusterSetRole("t", "eu")}, &role); err != nil {
				return err
			}
			if len(role.Rules) == 0 {
				return errors.New("no rules")
			}
			if got := role.Rules[0].ResourceNames; slices.Contains(got, "kept") != want {
				return fmt.Errorf("the set has %v", got)
			}
			return nil
		}
	}
	eventually(t, "a kept cluster is in no set", has(false))
	// What the generator writes brings it round again, which would hide a change it does not watch for.
	time.Sleep(3 * time.Second)
	require.NoError(t, e.admin.Get(ctx, client.ObjectKeyFromObject(sc), sc))
	sc.SetAnnotations(nil)
	require.NoError(t, e.admin.Update(ctx, sc))
	eventually(t, "until a hub admin says so", has(true))
}
