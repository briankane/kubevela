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
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/apptrigger"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func triggerApp(props string) *v1beta1.Application {
	return &v1beta1.Application{
		ObjectMeta: metav1.ObjectMeta{Name: "app", Namespace: "default",
			Annotations: map[string]string{oam.AnnotationCelExpressions: "true"}},
		Spec: v1beta1.ApplicationSpec{Triggers: []v1beta1.ApplicationTrigger{{
			Name:   "follow",
			Source: v1beta1.ApplicationTriggerSource{Type: "helm-repository", Properties: &runtime.RawExtension{Raw: []byte(props)}},
			Action: v1beta1.ApplicationTriggerAction{Type: "restart-workflow"},
		}}},
	}
}

// A trigger whose properties hold an expression waits until they resolve; one
// with none needs no resolution.
func TestTriggerResolutions(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableCelExpressions, true)
	tr := &appTriggers{resolved: map[types.NamespacedName]apptrigger.Resolutions{}}

	require.Empty(t, tr.resolutions(triggerApp(`{"registry":"charts","chart":"redis"}`)))

	app := triggerApp(`{"registry":"charts","chart":"$(source.which.data.chart)"}`)
	require.Contains(t, tr.resolutions(app)["follow"].Waiting, "waiting")

	// A source the Application does not declare cannot resolve, so the trigger
	// says why it waits.
	res := resolveTrigger(context.Background(), &appfile.Appfile{Name: "app", Namespace: "default",
		AppAnnotations: app.Annotations}, app.Spec.Triggers[0], "")
	require.Nil(t, res.Properties)
	require.Contains(t, res.Waiting, "which")
	require.Equal(t, app.Spec.Triggers[0].Source.Properties.Raw, res.For)

	// A refused read is not resolved.
	res = resolveTrigger(context.Background(), &appfile.Appfile{}, app.Spec.Triggers[0], "it loops")
	require.Equal(t, "it loops", res.Waiting)

	// A context read resolves with no source at all.
	app = triggerApp(`{"registry":"charts","chart":"$(context.appName)"}`)
	res = resolveTrigger(context.Background(), &appfile.Appfile{Name: "app", Namespace: "default",
		AppAnnotations: app.Annotations}, app.Spec.Triggers[0], "")
	require.Empty(t, res.Waiting)
	require.JSONEq(t, `{"registry":"charts","chart":"app"}`, string(res.Properties.Raw))

	// A running trigger whose source fails keeps its last properties.
	app = triggerApp(`{"registry":"charts","chart":"$(source.which.data.chart)"}`)
	key := types.NamespacedName{Namespace: "default", Name: "app"}
	good := apptrigger.Resolution{For: app.Spec.Triggers[0].Source.Properties.Raw,
		Properties: &runtime.RawExtension{Raw: []byte(`{"registry":"charts","chart":"redis"}`)}}
	tr.resolved[key] = apptrigger.Resolutions{"follow": good}
	tr.resolveProperties(context.Background(), app, &appfile.Appfile{Name: "app", Namespace: "default", AppAnnotations: app.Annotations})
	require.Equal(t, good, tr.resolved[key]["follow"])
}
