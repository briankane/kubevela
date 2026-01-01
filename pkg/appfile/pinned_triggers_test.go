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

package appfile

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// A pinned Application renders from its latest revision, and keeps its own triggers while it does: triggers are not
// part of a revision, so an edit to them since is still the Application's, and the reconcile syncs them afterwards.
func TestAPinnedApplicationKeepsItsOwnTriggers(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	app := pinnedApp()
	now := []v1beta1.ApplicationTrigger{{Name: "nightly", Source: v1beta1.ApplicationTriggerSource{Type: "cronjob"},
		Action: v1beta1.ApplicationTriggerAction{Type: "restart-workflow"}, Suspend: true}}
	app.Spec.Triggers = now
	rev := revisionFor(app)
	rev.Spec.Application.Spec.Triggers = []v1beta1.ApplicationTrigger{{Name: "old", Source: v1beta1.ApplicationTriggerSource{Type: "cronjob"},
		Action: v1beta1.ApplicationTriggerAction{Type: "restart-workflow"}}}

	p := &Parser{client: fake.NewClientBuilder().WithScheme(scheme).WithObjects(rev).Build()}
	af, err := p.GenerateAppFile(context.Background(), app)
	require.NoError(t, err)
	require.Equal(t, "shop-v3", af.AppRevisionName, "rendered from the revision")
	require.Equal(t, now, app.Spec.Triggers)
}
