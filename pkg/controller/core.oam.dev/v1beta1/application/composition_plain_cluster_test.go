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

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/composition"
)

// A plain part's health is read on the cluster the part is placed on.
func TestPlainPartHealthReadsItsOwnCluster(t *testing.T) {
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1beta1.AddToScheme(s)
	var clusters []string
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(
		compositionDef("cm", `output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name}
parameter: {}`, false),
		&corev1.ConfigMap{TypeMeta: metav1.TypeMeta{APIVersion: "v1", Kind: "ConfigMap"},
			ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "web-db"}},
	).WithInterceptorFuncs(interceptor.Funcs{Get: func(ctx context.Context, cli client.WithWatch, key client.ObjectKey,
		obj client.Object, opts ...client.GetOption) error {
		if obj.GetObjectKind().GroupVersionKind().Kind == "ConfigMap" {
			cluster, _ := pkgmulticluster.ClusterFrom(ctx)
			clusters = append(clusters, cluster)
		}
		return cli.Get(ctx, key, obj, opts...)
	}}).Build()
	app := compositionApp("web", "shop")
	h := &AppHandler{Client: c, resourceKeeper: gcDoneKeeper{}, app: app, currentAppRev: &v1beta1.ApplicationRevision{}}
	parts := &plainParts{h: h, appParser: appfile.NewApplicationParser(c), af: &appfile.Appfile{Name: "web", Namespace: "shop", Context: context.Background()}}

	res, err := parts.Check(context.Background(), composition.PlainComponent{Path: "web/db", Type: "cm",
		Properties: map[string]any{}, Placement: composition.Placement{Cluster: "spoke", Namespace: "shop"}}, nil)

	require.NoError(t, err)
	require.True(t, res.Healthy)
	require.NotEmpty(t, clusters)
	for _, cluster := range clusters {
		require.Equal(t, "spoke", cluster)
	}
}
