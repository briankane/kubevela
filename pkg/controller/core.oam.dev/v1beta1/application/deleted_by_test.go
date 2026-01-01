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
// Package deletedby keeps who deleted something on it, since Kubernetes does not: whoever it is may not approve the Operation
package application

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/deletedby"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestWhatAnApplicationDeletesSaysForWhom(t *testing.T) {
	now := metav1.Now()
	outer := func(annotations map[string]string, components ...string) *v1beta1.Application {
		app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "outer", UID: "outer", Annotations: annotations}}
		for _, name := range components {
			app.Spec.Components = append(app.Spec.Components, common.ApplicationComponent{Name: name, Type: "k8s-objects"})
		}
		return app
	}
	gone := func(app *v1beta1.Application) *v1beta1.Application {
		app.DeletionTimestamp = &now
		return app
	}
	deletedBy := `{"user":"cat","uid":"outer","at":"` + now.Format(time.RFC3339) + `"}`
	for name, tc := range map[string]struct {
		app     *v1beta1.Application
		cluster string
		off     bool
		// says is whoever it names, and unknown whether it says that nobody is on record.
		says    string
		unknown bool
	}{
		"whoever took its component out":              {app: outer(map[string]string{oam.AnnotationComponentRemovedBy: `{"inner":{"user":"ann"}}`}), says: "ann"},
		"whoever changed it, where that is there yet": {app: outer(map[string]string{oam.AnnotationComponentChangedBy: `{"inner":"bob"}`}, "inner"), says: "bob"},
		"whoever deleted the Application":             {app: gone(outer(map[string]string{oam.AnnotationDeletedBy: deletedBy}, "inner")), says: "cat"},
		"nobody, where nobody is on record for that":  {app: gone(outer(nil, "inner")), unknown: true},
		"nothing where no one person did it":          {app: outer(nil)},
		"nothing in another cluster":                  {app: outer(map[string]string{oam.AnnotationComponentRemovedBy: `{"inner":{"user":"ann"}}`}), cluster: "east"},
		"nothing with Operations off":                 {app: outer(map[string]string{oam.AnnotationComponentRemovedBy: `{"inner":{"user":"ann"}}`}), off: true},
	} {
		t.Run(name, func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableOperations, !tc.off)
			inner := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "inner", UID: "inner", Labels: map[string]string{oam.LabelAppComponent: "inner"}}}
			cli := fake.NewClientBuilder().WithScheme(velacommon.Scheme).WithObjects(inner).Build()
			h := &AppHandler{Client: cli, apiReader: cli, app: tc.app}
			opts := &resourcekeeper.Options{}
			h.keeperOptions(opts)
			require.Equal(t, tc.off, opts.BeforeDelete == nil)
			if tc.off {
				return
			}
			obj := &unstructured.Unstructured{}
			obj.SetGroupVersionKind(v1beta1.ApplicationKindVersionKind)
			obj.SetNamespace("prod")
			obj.SetName("inner")
			obj.SetLabels(inner.Labels)
			ready, err := opts.BeforeDelete(multicluster.ContextWithClusterName(context.Background(), normaliseCluster(tc.cluster)), obj)
			require.NoError(t, err)
			require.True(t, ready)

			got := &v1beta1.Application{}
			require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(inner), got))
			_, said := got.Annotations[oam.AnnotationDeletedBy]
			require.Equal(t, tc.says != "" || tc.unknown, said)
			require.Equal(t, said, deletedby.Keeps(got, deletedby.Record{User: "outer-runs-as", At: metav1.Now()}), "its own delete does not change that")
			got.DeletionTimestamp = &now
			if r := deletedby.Of(got); tc.says == "" {
				require.Nil(t, r)
			} else {
				require.Equal(t, tc.says, r.User)
			}
		})
	}
}
