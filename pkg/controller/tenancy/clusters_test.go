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

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// A project's identity may write anything in its namespace, so clusters and what they are made of are kept out of it.
func TestClustersArePlatforms(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	crds := filepath.Join("..", "..", "..", "charts", "vela-core", "crds")
	var paths []string
	for _, n := range []string{"spokeclusters", "sharedinfrastructures", "clusterplanes", "clusterplanerevisions", "clusterblueprints", "clusterblueprintrevisions", "clusterpools", "clusterrollouts", "clusterrolloutstrategies"} {
		paths = append(paths, filepath.Join(crds, "core.oam.dev_"+n+".yaml"))
	}
	_, err := envtest.InstallCRDs(e.cfg, envtest.CRDInstallOptions{Paths: paths})
	require.NoError(t, err)
	e.create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}}, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "infra"}})
	e.create(&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}})
	e.reconcile()

	cm := []common.ApplicationComponent{{Name: "a", Type: "cm"}}
	objects := func(ns string) []client.Object {
		at := metav1.ObjectMeta{Namespace: ns, Name: "x"}
		return []client.Object{
			&v1beta1.SpokeCluster{ObjectMeta: at, Spec: v1beta1.SpokeClusterSpec{Credential: v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeCredentialProvider,
				CredentialProvider: &v1beta1.CredentialProviderCredential{Name: "x"}}}},
			&v1beta1.SharedInfrastructure{ObjectMeta: at, Spec: v1beta1.SharedInfrastructureSpec{Plane: v1beta1.SharedPlaneSpec{Components: cm}}},
			&v1beta1.ClusterPlane{ObjectMeta: at, Spec: v1beta1.ClusterPlaneSpec{Components: cm}},
			&v1beta1.ClusterPlaneRevision{ObjectMeta: at, Spec: v1beta1.ClusterPlaneRevisionSpec{Version: "1.0.0", Hash: "x", Plane: v1beta1.ClusterPlaneSpec{Components: cm}}},
			&v1beta1.ClusterBlueprint{ObjectMeta: at},
			&v1beta1.ClusterRollout{ObjectMeta: at, Spec: v1beta1.ClusterRolloutSpec{TargetBlueprint: &v1beta1.ClusterRolloutTarget{Name: "x"}}},
			&v1beta1.ClusterRolloutStrategy{ObjectMeta: at, Spec: v1beta1.ClusterRolloutStrategySpec{Workflow: v1beta1.ClusterRolloutWorkflow{
				Steps: []wfv1alpha1.WorkflowStep{{WorkflowStepBase: wfv1alpha1.WorkflowStepBase{Name: "roll", Type: v1beta1.RollClustersStepType}}}}}},
			&v1beta1.ClusterBlueprintRevision{ObjectMeta: at, Spec: v1beta1.ClusterBlueprintRevisionSpec{Version: "1.0.0", Hash: "x"}},
			&v1beta1.ClusterPool{ObjectMeta: at, Spec: v1beta1.ClusterPoolSpec{Replicas: ptr.To(int32(1)), Template: v1beta1.ClusterPoolTemplate{
				Spec: v1beta1.SpokeClusterSpec{Mode: v1beta1.SpokeClusterModeProvision, BlueprintRef: &v1beta1.BlueprintReference{Name: "x"}, Credential: v1beta1.CredentialSpec{Type: v1beta1.CredentialTypeCredentialProvider, CredentialProvider: &v1beta1.CredentialProviderCredential{Name: "x"}}}}}},
		}
	}
	for _, ns := range []string{"payments-api", "vela-tenant-payments"} {
		for _, o := range objects(ns) {
			refused(t, ns, "clusters and what they are made of are the Platform's", func() error { return e.admin.Create(ctx, o) })
		}
	}
	for _, ns := range []string{"vela-system", "infra"} {
		for _, o := range objects(ns) {
			require.NoError(t, e.admin.Create(ctx, o), "%T in %s", o, ns)
		}
	}
}
