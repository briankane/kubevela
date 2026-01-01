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

package placeagain

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestSelects(t *testing.T) {
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(&v1alpha1.Project{
		ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "shop"}, Status: v1alpha1.ProjectStatus{Phase: v1alpha1.NamespaceReady, Namespace: "shop",
			Environments: []v1alpha1.EnvironmentStatus{{Name: "prod", Phase: v1alpha1.NamespaceReady, Destinations: []string{"a/shop-prod"}}},
			Targets:      []v1alpha1.TargetStatus{{Name: "eu", Destinations: []string{"a/shop"}}}}}).Build()
	record := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "a", Labels: map[string]string{"env": "prod"}}}
	other := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "b", Labels: map[string]string{"env": "dev"}}}
	for topology, tc := range map[string]struct{ selects, asks bool }{
		`{"clusterLabelSelector":{"env":"prod"}}`: {selects: true},
		`{"environment":"prod"}`:                  {selects: true, asks: true},
		`{"targets":["eu"]}`:                      {selects: true, asks: true},
		`{"environment":"none"}`:                  {asks: true},
		`{"clusters":["a"]}`:                      {},
		`{}`:                                      {},
	} {
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "shop", Name: "website"}, Spec: v1beta1.ApplicationSpec{
			Policies: []v1beta1.AppPolicy{{Name: "where", Type: "topology", Properties: &runtime.RawExtension{Raw: []byte(topology)}}}}}
		require.Equal(t, tc.selects, Selects(context.Background(), cli, app, record), topology)
		require.False(t, Selects(context.Background(), cli, app, other), topology)
		require.Equal(t, tc.asks, AsksProject(app), topology)
	}
}
