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

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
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
	_ = configv1alpha1.AddToScheme(s)
	project := func(name string, destinations, setUp []string) *v1alpha1.Project {
		return &v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: name},
			Status: v1alpha1.ProjectStatus{Namespace: "payments-" + name, Phase: v1alpha1.NamespaceReady, Destinations: destinations, SetUp: setUp}}
	}
	ns := func(name string) *corev1.Namespace {
		return &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{tenancy.LabelTenant: "payments"}}}
	}
	payments := &v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{BlueprintRef: &v1alpha1.BlueprintRef{Name: "standard"}},
		Status: v1alpha1.TenantStatus{Blueprint: &v1alpha1.BlueprintStatus{Planes: []v1alpha1.PlaneStatus{
			{Name: "isolation", Places: 2, Healthy: 1}, {Name: "quotas", Places: 2, Healthy: 1, Unhealthy: []v1alpha1.UnhealthyPlace{{Place: "spoke/payments-api"}}}}}}}
	c := fake.NewClientBuilder().WithScheme(s).WithObjects(payments,
		project("api", []string{"spoke/payments-api", "spoke/payments-api-dev"}, []string{"local/payments-api", "spoke/payments-api-dev"}), ns("payments-api"),
		project("new", nil, nil), ns("payments-new"), ns("payments-api-dev"),
	).Build()
	h := &AppHandler{Client: c, app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "payments-api"}}}
	ctx := context.Background()

	if w := h.blueprintWaiting(ctx, "", ""); w != "" {
		t.Errorf("its own namespace is set up: %q", w)
	}
	if w := h.blueprintWaiting(ctx, "spoke", "payments-api"); w != "waiting for blueprint standard to be set up on spoke/payments-api first: quotas" {
		t.Errorf("a place that was never ready waits, saying on what: %q", w)
	}
	if w := h.blueprintWaiting(ctx, "spoke", "payments-api-dev"); w != "" {
		t.Errorf("a place that was ready once does not wait: %q", w)
	}
	if w := h.blueprintWaiting(ctx, "spoke", "elsewhere"); w != "" {
		t.Errorf("where it may not deploy is refused elsewhere: %q", w)
	}
	var status common.AppStatus
	h.reportBlueprintGates(&status)
	if c := status.GetCondition(blueprintCondition); c.Reason != reasonWaitingForBlueprint || !strings.Contains(c.Message, "spoke/payments-api first") {
		t.Errorf("condition %+v", c)
	}
	// A reconcile that dispatched nothing (the workflow had ended) leaves the condition as it was.
	idle := &AppHandler{Client: c, app: h.app}
	idle.reportBlueprintGates(&status)
	if c := status.GetCondition(blueprintCondition); c.Reason != reasonWaitingForBlueprint {
		t.Errorf("an idle reconcile cleared the condition: %+v", c)
	}
	clean := &AppHandler{Client: c, app: h.app}
	clean.blueprintWaiting(ctx, "", "")
	clean.reportBlueprintGates(&status)
	if c := status.GetCondition(blueprintCondition); c.Status != corev1.ConditionTrue {
		t.Errorf("a checked run with nothing waiting clears it: %+v", c)
	}
	fresh := &AppHandler{Client: c, app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "payments-new"}}}
	if w := fresh.blueprintWaiting(ctx, "", ""); w == "" {
		t.Error("a new project's own namespace waits too")
	}
	payments.Spec.BlueprintRef = nil
	if err := c.Update(ctx, payments); err != nil {
		t.Fatal(err)
	}
	if w := fresh.blueprintWaiting(ctx, "", ""); w != "" {
		t.Errorf("with no blueprint nothing waits: %q", w)
	}
	outside := &AppHandler{Client: c, app: &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "x", Namespace: "team-x"}}}
	if w := outside.blueprintWaiting(ctx, "spoke", "payments-api"); w != "" {
		t.Errorf("outside a project nothing waits: %q", w)
	}
}
