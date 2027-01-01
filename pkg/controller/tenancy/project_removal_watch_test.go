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
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// connectedClusterTemplate makes a cluster that the SpokeCluster kind itself takes.
const connectedClusterTemplate = `output: {apiVersion: "core.oam.dev/v1beta1", kind: "SpokeCluster", metadata: name: "x", spec: {
	mode: "connect", credential: {type: "kubeconfig", kubeconfig: secretRef: {name: "kc", key: "config"}}}}
parameter: {}`

// A project being removed moves on when its last Application goes, sooner than either controller would look again.
func TestRemovalGoesOnWhenTheLastApplicationGoes(t *testing.T) {
	e := startSetup(t)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	_, err := envtest.InstallCRDs(e.cfg, envtest.CRDInstallOptions{Paths: []string{filepath.Join("..", "..", "..", "charts", "vela-core", "crds")}, ErrorIfPathMissing: true})
	require.NoError(t, err)
	// The chart may have the kind itself.
	stub := spokeClusterCRD()
	if err := e.admin.Get(ctx, client.ObjectKeyFromObject(stub), stub); apierrors.IsNotFound(err) {
		e.create(stub)
	} else {
		require.NoError(t, err)
	}
	eventually(t, "the SpokeCluster kind is served", func() error {
		l := &unstructured.UnstructuredList{}
		l.SetGroupVersionKind(spokeClusterGVK.GroupVersion().WithKind("SpokeClusterList"))
		return e.admin.List(ctx, l)
	})
	def := &v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "own-cluster"}, Spec: v1beta1.ComponentDefinitionSpec{
		Workload:  common.WorkloadTypeDescriptor{Type: "autodetects.core.oam.dev"},
		Schematic: &common.Schematic{CUE: &common.CUE{Template: connectedClusterTemplate}}}}
	e.create(def)
	e.defRevision(def, 1)
	makes := common.ApplicationComponent{Name: "cluster", Type: "own-cluster", Properties: raw(`{}`)}
	e.create(plane("own", "1.0.0", "", v1alpha1.PlaneScopes{Project: scope(makes)}), blueprint("customer", "1.0.0", inBlueprint("own", "1.0.0")))
	names := []string{"acorn", "cedar"}
	for _, name := range names {
		e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: name}, Spec: v1alpha1.TenantSpec{DeletionPolicy: v1alpha1.DeletionPolicyDelete}},
			&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-" + name, Name: "app"}})
		e.changeTenant(name, func(t *v1alpha1.Tenant) { t.Spec.BlueprintRef = &v1alpha1.BlueprintRef{Name: "customer"} })
	}
	e.pass()
	for _, name := range names {
		sc := e.spoke(name + "-app-cluster")
		require.NotNil(t, sc)
		sc.SetFinalizers([]string{"cluster.oam.dev/removal"})
		require.NoError(t, e.admin.Update(ctx, sc))
		e.create(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: name + "-app", Name: "web", Finalizers: []string{heldByTest}},
			Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "web", Type: "cm"}}}})
	}

	mgr, err := ctrl.NewManager(e.cfg, ctrl.Options{Scheme: e.scheme, Metrics: metricsserver.Options{BindAddress: "0"}})
	require.NoError(t, err)
	tenants := &Reconciler{Client: mgr.GetClient()}
	require.NoError(t, tenants.SetupWithManager(mgr))
	require.NoError(t, (&Setup{Client: mgr.GetClient()}).SetupWithManager(mgr))
	done := make(chan error, 1)
	go func() { done <- mgr.Start(ctx) }()
	defer func() { stop(); <-done }()
	ready := func(name string) string {
		if c := findCondition(e.project(name+"/app").Status.Conditions, "Ready"); c != nil {
			return c.Reason
		}
		return ""
	}
	for name, remove := range map[string]client.Object{"acorn": e.project("acorn/app"), "cedar": e.tenant("cedar")} {
		t.Run("with "+name+"'s "+map[string]string{"acorn": "project", "cedar": "Tenant"}[name]+" removed", func(t *testing.T) {
			require.NoError(t, e.admin.Delete(ctx, remove))
			require.Eventually(t, func() bool { return ready(name) == "WaitingForApplications" }, 20*time.Second, 50*time.Millisecond)
			// What the removal itself writes brings both round again: let that pass, well inside the time until they look again.
			time.Sleep(3 * time.Second)
			require.Nil(t, e.spoke(name+"-app-cluster").GetDeletionTimestamp())
			e.letGo(name+"-app", "web")
			require.Eventually(t, func() bool {
				return e.spoke(name+"-app-cluster").GetDeletionTimestamp() != nil && ready(name) == "WaitingForCluster"
			}, setupRetry-6*time.Second, 50*time.Millisecond, "%s", ready(name))
		})
	}
}
