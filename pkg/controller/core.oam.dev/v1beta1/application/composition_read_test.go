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
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/resourcekeeper"
)

// readOnlyCompositions is a tracker's compositions, which refuses to be written.
type readOnlyCompositions struct {
	resourcekeeper.CompositionStore
}

func (readOnlyCompositions) Save(context.Context, *v1beta1.CompositionEntry) error {
	return errors.New("a read wrote a composition")
}

type readOnlyKeeper struct {
	gcDoneKeeper
	store resourcekeeper.CompositionStore
}

func (k readOnlyKeeper) Compositions() resourcekeeper.CompositionStore { return k.store }

// An Operation reads a composition as its Application last recorded it, and does not run it.
func TestCheckComponentHealthReadsACompositionAsRecorded(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableCompositions, true)
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1beta1.AddToScheme(s)
	_ = configv1alpha1.AddToScheme(s)
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(
		compositionDef("wrap", `parameter: {}
#apply: {outputs: host: "run again", errs: []}`, true)).Build()
	store := composition.NewMemoryStore()
	require.NoError(t, store.Save(context.Background(), &v1beta1.CompositionEntry{Path: "db", Cluster: "spoke", Namespace: "shop", Settled: true, Healthy: true,
		Message: "as recorded", Outputs: &runtime.RawExtension{Raw: []byte(`{"host":"db.internal","port":5432}`)}}))
	app := compositionApp("web", "shop", compositionComponent("db", "wrap", ""))
	h := &AppHandler{Client: c, resourceKeeper: readOnlyKeeper{store: readOnlyCompositions{store}}, app: app, currentAppRev: &v1beta1.ApplicationRevision{}}
	check := h.CheckComponentHealth(nil, &appfile.Appfile{})

	healthy, status, output, _, err := check(context.Background(), app.Spec.Components[0], nil, "spoke", "shop")
	require.NoError(t, err)
	require.True(t, healthy)
	require.Equal(t, "as recorded", status.Message)
	require.Equal(t, "db.internal", output.Object["host"])
	require.Equal(t, "db.internal", h.StatusDetails("db")["host"])

	healthy, status, output, _, err = check(context.Background(), app.Spec.Components[0], nil, "elsewhere", "shop")
	require.NoError(t, err)
	require.False(t, healthy)
	require.Nil(t, status)
	require.Nil(t, output)
}
