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

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/features"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestPlanesWaiting(t *testing.T) {
	spoke := func(name string, phase v1beta1.SpokePlanePhase) *v1beta1.SpokeCluster {
		return &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: "infra", Name: name},
			Status: v1beta1.SpokeClusterStatus{Planes: []v1beta1.SpokeClusterPlane{{Name: "serving", Phase: phase}, {Name: "gpu", Phase: v1beta1.SpokePlaneHealthy}}}}
	}
	cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(spoke("good", v1beta1.SpokePlaneHealthy), spoke("sick", v1beta1.SpokePlaneDegraded)).Build()
	requires := func(planes ...string) *v1beta1.DefinitionRequirements {
		return &v1beta1.DefinitionRequirements{Planes: planes}
	}
	component := &appfile.Component{Type: "chat", FullTemplate: &appfile.Template{ComponentDefinition: &v1beta1.ComponentDefinition{},
		AncestorComponentDefinitions: map[string]*v1beta1.ComponentDefinition{"llm": {Spec: v1beta1.ComponentDefinitionSpec{Requirements: requires("serving")}}}},
		Traits: []*appfile.Trait{{Name: "share-gpu", FullTemplate: &appfile.Template{TraitDefinition: &v1beta1.TraitDefinition{Spec: v1beta1.TraitDefinitionSpec{Requirements: requires("gpu")}}}}}}
	h := &AppHandler{Client: cli, app: &v1beta1.Application{}}
	ctx := context.Background()

	_, err := h.planesWaiting(ctx, component, "good")
	require.ErrorContains(t, err, "only with the feature gate EnableClusterInfrastructure")
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableClusterInfrastructure, true)

	waiting, err := h.planesWaiting(ctx, component, "good")
	require.NoError(t, err)
	require.Empty(t, waiting)
	waiting, err = h.planesWaiting(ctx, component, "sick")
	require.NoError(t, err)
	require.Equal(t, "waiting: chat needs the plane serving, which is not healthy on cluster sick", waiting)
	_, err = h.planesWaiting(ctx, component, "")
	require.EqualError(t, err, "chat needs the plane serving, share-gpu needs the plane gpu, which cluster local doesn't have")
	waiting, err = h.planesWaiting(ctx, &appfile.Component{Type: "web", FullTemplate: &appfile.Template{ComponentDefinition: &v1beta1.ComponentDefinition{}}}, "")
	require.NoError(t, err)
	require.Empty(t, waiting)

	h.app.Status.AppliedResources = []common.ClusterObjectReference{{Cluster: "sick"}}
	waiting, err = h.planesWaiting(ctx, component, "sick")
	require.NoError(t, err)
	require.Empty(t, waiting, "what is there already goes on")
}
