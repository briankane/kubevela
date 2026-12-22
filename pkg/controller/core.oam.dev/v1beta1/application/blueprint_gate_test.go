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
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func TestBlueprintWaiting(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	s := runtime.NewScheme()
	_ = clientgoscheme.AddToScheme(s)
	_ = v1alpha1.AddToScheme(s)
	_ = v1beta1.AddToScheme(s)
	stamp := func(name, scope, destination string, firstHealthy, healthy bool) *v1beta1.Application {
		a := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "vela-system", Annotations: map[string]string{},
			Labels: map[string]string{tenancy.LabelBlueprint: "vela-system." + name, tenancy.LabelProject: "payments-api", tenancy.LabelScope: scope}}}
		if destination != "" {
			a.Labels[tenancy.LabelDestination] = destination
		}
		if firstHealthy {
			a.Annotations[tenancy.AnnotationFirstHealthy] = "2026-12-20T00:00:00Z"
		}
		if healthy {
			a.Status.Phase = common.ApplicationRunning
		}
		return a
	}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{}, Status: v1alpha1.ProjectStatus{Namespace: "payments-api", Phase: v1alpha1.NamespaceReady}},
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "payments-api", Labels: map[string]string{tenancy.LabelTenant: "payments"}}},
		stamp("limits", "project", "", true, true),
		stamp("quota", "destination", "spoke.payments-api", false, false),
		stamp("isolation", "destination", "spoke.payments-api-dev", true, false),
	).WithStatusSubresource(&v1beta1.Application{}).Build()
	h := &AppHandler{Client: c, app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "payments-api"}}}
	ctx := context.Background()

	if w := h.blueprintWaiting(ctx, "", ""); w != "" {
		t.Errorf("its own namespace has a healthy project stamp: %q", w)
	}
	if w := h.blueprintWaiting(ctx, "spoke", "payments-api"); !strings.Contains(w, "waiting for blueprint vela-system.quota to set up spoke/payments-api") {
		t.Errorf("an env whose stamp was never healthy waits: %q", w)
	}
	if w := h.blueprintWaiting(ctx, "spoke", "payments-api-dev"); w != "" {
		t.Errorf("a degraded stamp does not hold the dispatch: %q", w)
	}
	if w := h.blueprintWaiting(ctx, "spoke", "elsewhere"); w != "" {
		t.Errorf("an env with no stamp does not wait: %q", w)
	}
	var status common.AppStatus
	h.reportBlueprintGates(&status)
	if c := status.GetCondition(blueprintsCondition); c.Reason != reasonWaitingForBlueprint || !strings.Contains(c.Message, "spoke/payments-api ") && !strings.Contains(c.Message, "spoke/payments-api first") {
		t.Errorf("condition %+v", c)
	}
	h2 := &AppHandler{Client: c, app: h.app}
	h2.blueprintWaiting(ctx, "spoke", "payments-api-dev")
	status = common.AppStatus{}
	h2.reportBlueprintGates(&status)
	if c := status.GetCondition(blueprintsCondition); c.Reason != reasonBlueprintDegraded {
		t.Errorf("degraded alone %+v", c)
	}
	// A reconcile that dispatched nothing (the workflow had ended) leaves the condition as it was.
	idle := &AppHandler{Client: c, app: h.app}
	idle.reportBlueprintGates(&status)
	if c := status.GetCondition(blueprintsCondition); c.Reason != reasonBlueprintDegraded {
		t.Errorf("an idle reconcile cleared the condition: %+v", c)
	}
	clean := &AppHandler{Client: c, app: h.app}
	clean.blueprintWaiting(ctx, "", "")
	clean.reportBlueprintGates(&status)
	if c := status.GetCondition(blueprintsCondition); c.Status != corev1.ConditionTrue {
		t.Errorf("a checked run with nothing waiting clears it: %+v", c)
	}
	outside := &AppHandler{Client: c, app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "x", Namespace: "team-x"}}}
	if w := outside.blueprintWaiting(ctx, "spoke", "payments-api"); w != "" {
		t.Errorf("outside a project nothing waits: %q", w)
	}
}
