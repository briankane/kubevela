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
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
	utilcommon "github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestADispatchedComponentRendersPostDispatchTraitsFromItsOwnReport(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableComponentDispatch, true)
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "default",
		Annotations: map[string]string{oam.AnnotationDispatch: oam.DispatchComponent}}}
	wl := &appfile.Component{Name: "web"}
	spoke := componentTarget{app: "shop", appNamespace: "default", component: "web", cluster: "spoke", namespace: "default"}
	component := func(reported *common.ApplicationComponentStatus) *v1alpha1.Component {
		c := &v1alpha1.Component{ObjectMeta: metav1.ObjectMeta{Name: spoke.name(), Namespace: "default", Labels: spoke.labels()}}
		c.Spec.Revision, c.Status.ObservedRevision, c.Status.Health = 2, 1, reported
		return c
	}
	ready := func(c *v1alpha1.Component, services ...common.ApplicationComponentStatus) bool {
		cli := fake.NewClientBuilder().WithScheme(utilcommon.Scheme).WithObjects(c).Build()
		h := &AppHandler{Client: cli, app: app, services: services}
		ok, err := h.postDispatchReady(multicluster.ContextWithClusterName(context.Background(), "spoke"), wl)
		require.NoError(t, err)
		return ok
	}

	healthyOnHub := common.ApplicationComponentStatus{Name: "web", Cluster: "local", Healthy: true, WorkloadHealthy: true}
	require.False(t, ready(component(nil), healthyOnHub), "another cluster's health is not the spoke's")
	require.True(t, ready(component(&common.ApplicationComponentStatus{WorkloadHealthy: true})),
		"the spoke's last report stands while vela-agent has not reported on the newest revision")
	require.False(t, ready(component(&common.ApplicationComponentStatus{Healthy: false, WorkloadHealthy: false}), healthyOnHub))
}
