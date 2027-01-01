/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/appkeeper"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
)

func TestWhetherACompositionIsStillThere(t *testing.T) {
	entry := func(e v1beta1.CompositionEntry) v1beta1.CompositionEntry {
		e.Namespace = "prod"
		return e
	}
	for name, tc := range map[string]struct {
		entries []v1beta1.CompositionEntry
		change  func(*v1beta1.Application)
		there   bool
		back    bool
	}{
		"of an earlier revision": {entries: []v1beta1.CompositionEntry{entry(v1beta1.CompositionEntry{Path: "db", Cluster: "us", AppRevision: "shop-v1"})}, there: true},
		"no longer in the Application": {
			entries: []v1beta1.CompositionEntry{entry(v1beta1.CompositionEntry{Path: "db", Cluster: "us", AppRevision: "shop-v1"})}, there: true,
			change: func(app *v1beta1.Application) { app.Spec.Components = nil },
		},
		"with the Application": {
			entries: []v1beta1.CompositionEntry{entry(v1beta1.CompositionEntry{Path: "db", Cluster: "us", AppRevision: "shop-v2"})}, there: true,
			change: func(app *v1beta1.Application) {
				app.DeletionTimestamp, app.Finalizers = &metav1.Time{Time: time.Now()}, []string{oam.FinalizerResourceTracker}
			},
		},
		"rolled out again":      {entries: []v1beta1.CompositionEntry{entry(v1beta1.CompositionEntry{Path: "db", Cluster: "us", AppRevision: "shop-v2"})}, back: true},
		"in another cluster":    {entries: []v1beta1.CompositionEntry{entry(v1beta1.CompositionEntry{Path: "db", Cluster: "eu", AppRevision: "shop-v1"})}},
		"another's, and a part": {entries: []v1beta1.CompositionEntry{entry(v1beta1.CompositionEntry{Path: "db2", Cluster: "us"}), entry(v1beta1.CompositionEntry{Path: "api/db", Cluster: "us"})}},
		"kept by its policy":    {entries: []v1beta1.CompositionEntry{entry(v1beta1.CompositionEntry{Path: "db", Cluster: "us", AppRevision: "shop-v1", Orphan: true})}},
	} {
		t.Run(name, func(t *testing.T) {
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "prod", Name: "shop", UID: "shop", Generation: 2}}
			app.Spec.Components = []common.ApplicationComponent{{Name: "db", Type: "postgres"}}
			app.Status.LatestRevision = &common.Revision{Name: "shop-v2"}
			if tc.change != nil {
				tc.change(app)
			}
			tracked := appkeeper.NewAppResourceTracker(app)
			root, err := tracked.NewTracker(v1beta1.ResourceTrackerTypeRoot)
			require.NoError(t, err)
			root.SetLabels(tracked.TrackerLabels())
			root.Spec.Compositions = tc.entries
			s := runtime.NewScheme()
			require.NoError(t, v1beta1.AddToScheme(s))
			cli := fake.NewClientBuilder().WithScheme(s).WithObjects(root).Build()
			left := Left{Component: "db", Cluster: "us", Is: v2alpha1.OperationLeavingComponent{Type: "postgres", Namespace: "prod", Revision: "shop-v1"}}
			there, err := StillThere(context.Background(), cli, app, NewLeaving("", app, left, 0))
			require.NoError(t, err)
			require.Equal(t, tc.there, there != "", there)
			if app.DeletionTimestamp != nil {
				return
			}
			require.Equal(t, tc.back, Back(app, resourcetracker.Trackers{Root: root}, left, "postgres"))
		})
	}
}
