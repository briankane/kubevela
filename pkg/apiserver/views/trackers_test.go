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
package views_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func tracker(name, ns, app string) *v1beta1.ResourceTracker {
	return &v1beta1.ResourceTracker{
		ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{"app.oam.dev/name": app, "app.oam.dev/namespace": ns},
			Annotations: map[string]string{"app.oam.dev/publishVersion": "v7", "kubectl.kubernetes.io/last-applied-configuration": "HUNTER2"}},
		Spec: v1beta1.ResourceTrackerSpec{Type: v1beta1.ResourceTrackerTypeVersioned, ApplicationGeneration: 3, ManagedResources: []v1beta1.ManagedResource{{
			ClusterObjectReference: apicommon.ClusterObjectReference{Cluster: "spoke", ObjectReference: corev1.ObjectReference{APIVersion: "v1", Kind: "Secret", Namespace: "prod", Name: "db"}},
			OAMObjectReference:     apicommon.OAMObjectReference{Component: "web", Trait: "creds"},
			Data:                   &runtime.RawExtension{Raw: []byte(`{"kind":"Secret","stringData":{"password":"HUNTER2"}}`)},
			Deleted:                true, SkipGC: true,
		}}}}
}

func TestATrackerSaysWhatWasAppliedWhereAndNeverTheObject(t *testing.T) {
	c := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		tracker("shop-v1-payments-api", "payments-api", "shop"), tracker("web-v1-payments-api", "payments-api", "web"),
		// Its name ends as one of payments-api's would.
		tracker("theirs-payments-api", "elsewhere", "theirs")).Build()
	v := &views.Views{Client: c}
	all, err := v.Trackers(context.Background(), "payments-api", labels.Everything())
	require.NoError(t, err)
	require.Equal(t, []string{"shop-v1", "web-v1"}, names(all, func(r api.ApplicationResourceTracker) string { return r.Name }))
	sel, err := labels.Parse("app.oam.dev/name=web")
	require.NoError(t, err)
	some, err := v.Trackers(context.Background(), "payments-api", sel)
	require.NoError(t, err)
	require.Len(t, some, 1)

	one, err := v.Tracker(context.Background(), "payments-api", "shop-v1")
	require.NoError(t, err)
	for _, o := range []interface{}{all, one} {
		b, err := json.Marshal(o)
		require.NoError(t, err)
		require.NotContains(t, string(b), "HUNTER2")
	}
	require.Equal(t, "payments-api", one.Namespace)
	require.Equal(t, "v7", one.Annotations["app.oam.dev/publishVersion"])
	require.Equal(t, api.ApplicationResourceTrackerSpec{Type: "versioned", ApplicationGeneration: 3, ManagedResources: []api.TrackedResource{{
		Cluster: "spoke", APIVersion: "v1", Kind: "Secret", Namespace: "prod", Name: "db", Component: "web", Trait: "creds", Deleted: true, SkipGC: true}}}, one.Spec)

	for _, name := range []string{"theirs", "nothing"} {
		_, err = v.Tracker(context.Background(), "payments-api", name)
		require.True(t, apierrors.IsNotFound(err), name)
	}
}

// What a composition's parts are, and are doing, is read through the view by someone who may not read trackers. What
// they were given, passed on or keep is not.
func TestATrackerSaysWhatACompositionsPartsAreAndNeverTheirValues(t *testing.T) {
	raw := func(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }
	web := apicommon.ClusterObjectReference{Cluster: "spoke", ObjectReference: corev1.ObjectReference{APIVersion: "apps/v1", Kind: "Deployment", Namespace: "prod", Name: "shop-web"}}
	rt := tracker("shop-payments-api", "payments-api", "shop")
	rt.Spec.Type = v1beta1.ResourceTrackerTypeRoot
	rt.Spec.Compositions = []v1beta1.CompositionEntry{{
		Path: "shop", Cluster: "spoke", Namespace: "prod", Type: "storefront", Definition: "vela-system/storefront", InputHash: "HUNTER2", Settled: true,
		Children: []v1beta1.CompositionChild{{Name: "name", Type: "domain", OutputsHash: "HUNTER2"}, {Name: "web", Type: "webservice"}},
	}, {
		Path: "shop/name", Cluster: "spoke", Namespace: "prod", Type: "domain", Settled: true, Healthy: true, Message: "registered",
		Properties: raw(`{"password":"HUNTER2"}`), Outputs: raw(`{"token":"HUNTER2"}`),
		Records:  []v1beta1.CompositionRecord{{Kind: "domain", ID: raw(`{"id":"d-1"}`), Fields: raw(`{"key":"HUNTER2"}`), At: "/v1/domains/d-1", Desired: "HUNTER2"}},
		Observed: raw(`{"observedAt":"2026-12-29T10:00:00Z","exists":true,"drift":["visibility"],"keep":{"key":"HUNTER2"}}`),
		Secrets:  []string{"HUNTER2"}, CreateKey: "HUNTER2", Orphan: true,
		DriftHold: &v1beta1.CompositionDriftHold{InputHash: "HUNTER2", Fields: []string{"visibility"}},
	}, {Path: "shop/web", Cluster: "spoke", Namespace: "prod", Type: "webservice", Objects: []apicommon.ClusterObjectReference{web}}}
	v := &views.Views{Client: fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(rt).Build()}
	one, err := v.Tracker(context.Background(), "payments-api", "shop")
	require.NoError(t, err)
	b, err := json.Marshal(one)
	require.NoError(t, err)
	require.NotContains(t, string(b), "HUNTER2")

	// Read as a ResourceTracker, as vela and VelaUX do.
	read := &v1beta1.ResourceTracker{}
	require.NoError(t, json.Unmarshal(b, read))
	parts := composition.PartsOf(read)
	require.Len(t, parts, 3)
	require.Equal(t, []string{"name", "web"}, parts[0].Children)
	require.Equal(t, composition.StateProgressing, parts[2].State())
	name := parts[1]
	require.Equal(t, []string{"shop/name", "shop", "spoke", "prod", "domain", "registered"}, []string{name.Path, name.Component, name.Cluster, name.Namespace, name.Type, name.Message})
	require.Equal(t, composition.StateDrifted, name.State())
	require.Equal(t, []string{"visibility"}, name.Drift)
	require.Equal(t, "2026-12-29T10:00:00Z", name.ObservedAt)
	require.True(t, name.Orphan)
	require.True(t, name.DriftHeld)
	require.Equal(t, "domain", name.Records[0].Kind)
	require.Equal(t, "/v1/domains/d-1", name.Records[0].At)
	require.JSONEq(t, `{"id":"d-1"}`, string(name.Records[0].ID.Raw))
	require.Equal(t, []apicommon.ClusterObjectReference{web}, read.Spec.Compositions[2].Objects)
}
