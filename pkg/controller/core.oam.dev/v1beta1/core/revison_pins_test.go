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

package core

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacache "github.com/oam-dev/kubevela/pkg/cache"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func planeRevision(name, component string) *v1beta1.ApplicationRevision {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "infra", Annotations: map[string]string{oam.AnnotationPublishVersion: "p1"}}}
	rev.Spec.Application.Spec.Components = []common.ApplicationComponent{{Name: "web", Type: component}}
	return rev
}

func TestCleanUpDefinitionRevisionKeepsPinnedRevisions(t *testing.T) {
	for _, indexed := range []bool{true, false} {
		t.Run(fmt.Sprintf("indexed=%v", indexed), func(t *testing.T) {
			prev := velacache.DefinitionPinIndexed
			velacache.DefinitionPinIndexed = indexed
			t.Cleanup(func() { velacache.DefinitionPinIndexed = prev })

			scheme := runtime.NewScheme()
			require.NoError(t, v1beta1.AddToScheme(scheme))
			objs := []client.Object{
				// Pins v1 from another namespace; the definition is in vela-system, so any may.
				&v1beta1.Application{
					ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "team-a"},
					Spec:       v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{Name: "web", Type: "webservice@v1"}}},
				},
				// A trait of the same name pinned at v2 is not the component's v2.
				&v1beta1.Application{
					ObjectMeta: metav1.ObjectMeta{Name: "blog", Namespace: "team-b"},
					Spec: v1beta1.ApplicationSpec{Components: []common.ApplicationComponent{{
						Name: "web", Type: "worker", Traits: []common.ApplicationTrait{{Type: "webservice@v2"}},
					}}},
				},
				// A plane pins v2.
				&v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Name: "eu", Namespace: "infra"}, Status: v1beta1.SpokeClusterStatus{Planes: []v1beta1.SpokeClusterPlane{
					{Name: "net", Run: &v1beta1.SpokeClusterPlaneRun{Name: "eu-net", Version: "p1", Status: common.AppStatus{LatestRevision: &common.Revision{Name: "eu-net-v1"}}}}}}},
				planeRevision("eu-net-v1", "webservice@v2"),
			}
			for i := 1; i <= 6; i++ {
				objs = append(objs, &v1beta1.DefinitionRevision{
					ObjectMeta: metav1.ObjectMeta{
						Name: fmt.Sprintf("webservice-v%d", i), Namespace: oam.SystemDefinitionNamespace,
						Labels: map[string]string{oam.LabelComponentDefinitionName: "webservice"},
					},
					Spec: v1beta1.DefinitionRevisionSpec{DefinitionType: common.ComponentType, Revision: int64(i)},
				})
			}
			builder := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...)
			if indexed {
				builder = builder.WithIndex(&v1beta1.Application{}, velacache.DefinitionPinIndex, func(obj client.Object) []string {
					return velacache.DefinitionPinsOf(obj.(*v1beta1.Application))
				})
			}
			cli := builder.Build()
			def := &v1beta1.ComponentDefinition{
				ObjectMeta: metav1.ObjectMeta{Name: "webservice", Namespace: oam.SystemDefinitionNamespace},
				Status:     v1beta1.ComponentDefinitionStatus{LatestRevision: &common.Revision{Name: "webservice-v6", Revision: 6}},
			}

			// A limit of 2 keeps v6 (in use) and the two newest besides it, v4 and v5. v1 and v2 are pinned.
			require.NoError(t, CleanUpDefinitionRevision(context.Background(), cli, def, 2))

			list := &v1beta1.DefinitionRevisionList{}
			require.NoError(t, cli.List(context.Background(), list))
			var names []string
			for _, r := range list.Items {
				names = append(names, r.Name)
			}
			require.ElementsMatch(t, []string{"webservice-v1", "webservice-v2", "webservice-v4", "webservice-v5", "webservice-v6"}, names)
		})
	}
}

// A negative limit keeps no extra revisions, as zero does, rather than slicing past the end.
func TestCleanUpDefinitionRevisionWithANegativeLimit(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	var objs []client.Object
	for i := 1; i <= 3; i++ {
		objs = append(objs, &v1beta1.DefinitionRevision{
			ObjectMeta: metav1.ObjectMeta{
				Name: fmt.Sprintf("webservice-v%d", i), Namespace: oam.SystemDefinitionNamespace,
				Labels: map[string]string{oam.LabelComponentDefinitionName: "webservice"},
			},
			Spec: v1beta1.DefinitionRevisionSpec{DefinitionType: common.ComponentType, Revision: int64(i)},
		})
	}
	cli := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build()
	def := &v1beta1.ComponentDefinition{
		ObjectMeta: metav1.ObjectMeta{Name: "webservice", Namespace: oam.SystemDefinitionNamespace},
		Status:     v1beta1.ComponentDefinitionStatus{LatestRevision: &common.Revision{Name: "webservice-v3", Revision: 3}},
	}
	require.NoError(t, CleanUpDefinitionRevision(context.Background(), cli, def, -2))
	list := &v1beta1.DefinitionRevisionList{}
	require.NoError(t, cli.List(context.Background(), list))
	require.Len(t, list.Items, 1, "only the revision in use")
	require.Equal(t, "webservice-v3", list.Items[0].Name)
}

func TestCleanUpDefinitionRevisionKeepsWhatAPublishedTemplatePins(t *testing.T) {
	for _, on := range []bool{true, false} {
		t.Run(fmt.Sprintf("templates=%v", on), func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTemplates, on)
			prev := velacache.DefinitionPinIndexed
			velacache.DefinitionPinIndexed = false
			t.Cleanup(func() { velacache.DefinitionPinIndexed = prev })
			objs := []client.Object{&v1alpha1.ApplicationTemplateRevision{ObjectMeta: metav1.ObjectMeta{Name: "shop-v1.0.0", Namespace: oam.SystemDefinitionNamespace},
				Spec: v1alpha1.ApplicationTemplateRevisionSpec{Version: "1.0.0", Definitions: []v1alpha1.PinnedDefinition{
					{Kind: v1alpha1.DefinitionKindWorkflowStep, Name: "notify", Type: "notify@v1"}, {Kind: v1alpha1.DefinitionKindTrait, Name: "notify", Type: "notify@v2"}}}}}
			for i := 1; i <= 5; i++ {
				objs = append(objs, &v1beta1.DefinitionRevision{ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("notify-v%d", i), Namespace: oam.SystemDefinitionNamespace,
					Labels: map[string]string{oam.LabelWorkflowStepDefinitionName: "notify"}},
					Spec: v1beta1.DefinitionRevisionSpec{DefinitionType: common.WorkflowStepType, Revision: int64(i)}})
			}
			cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(objs...).Build()
			require.NoError(t, CleanUpDefinitionRevision(context.Background(), cli, &v1beta1.WorkflowStepDefinition{
				ObjectMeta: metav1.ObjectMeta{Name: "notify", Namespace: oam.SystemDefinitionNamespace},
				Status:     v1beta1.WorkflowStepDefinitionStatus{LatestRevision: &common.Revision{Name: "notify-v5", Revision: 5}}}, 2))
			list := &v1beta1.DefinitionRevisionList{}
			require.NoError(t, cli.List(context.Background(), list))
			var names []string
			for _, r := range list.Items {
				names = append(names, r.Name)
			}
			want := []string{"notify-v3", "notify-v4", "notify-v5"}
			if on {
				want = append(want, "notify-v1")
			}
			require.ElementsMatch(t, want, names)
		})
	}
}
