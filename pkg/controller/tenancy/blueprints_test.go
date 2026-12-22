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

package tenancy

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func raw(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

func cm(name, props string) common.ApplicationComponent {
	return common.ApplicationComponent{Name: name, Type: "cm", Properties: raw(props)}
}

func (e *env) stamps(selector client.MatchingLabels) map[string]*v1beta1.Application {
	e.t.Helper()
	var list v1beta1.ApplicationList
	if err := e.admin.List(context.Background(), &list, selector); err != nil {
		e.t.Fatal(err)
	}
	out := map[string]*v1beta1.Application{}
	for i := range list.Items {
		a := &list.Items[i]
		out[a.Labels[tenancy.LabelBlueprint]+"|"+a.Labels[tenancy.LabelScope]+"|"+a.Labels[tenancy.LabelProject]+"|"+a.Labels[tenancy.LabelDestination]] = a
	}
	return out
}

func TestBlueprints(t *testing.T) {
	e := start(t)
	ctx := context.Background()
	e.create(&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "vela-system"}})
	standard := &v1alpha1.TenantBlueprint{ObjectMeta: metav1.ObjectMeta{Name: "standard-team", Namespace: "vela-system"},
		Spec: v1alpha1.TenantBlueprintSpec{Version: "1.0.0", Parameter: `{quotaCpu: *"20" | string}`, Scopes: v1alpha1.BlueprintScopes{
			Project:     &v1alpha1.BlueprintScope{Components: []common.ApplicationComponent{cm("limits", `{"tenant":"$(context.tenant.name)"}`)}},
			Destination: &v1alpha1.BlueprintScope{Components: []common.ApplicationComponent{cm("quota", `{"cpu":"$(parameter.quotaCpu)"}`)}},
		}}}
	extra := &v1alpha1.TenantBlueprint{ObjectMeta: metav1.ObjectMeta{Name: "payments-extra", Namespace: "vela-system"},
		Spec: v1alpha1.TenantBlueprintSpec{Version: "0.1.0", Scopes: v1alpha1.BlueprintScopes{
			Tenant:  &v1alpha1.BlueprintScope{Components: []common.ApplicationComponent{cm("index", `{}`)}},
			Project: &v1alpha1.BlueprintScope{Components: []common.ApplicationComponent{cm("log-index", `{"index":"$(context.project.name)"}`)}},
		}}}
	e.create(standard, extra,
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"*"}}},
			Blueprints:          []v1alpha1.BlueprintRef{{Name: "vela-system.standard-team", Properties: raw(`{"quotaCpu":"40"}`)}}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme",
			Admins:              []v1alpha1.TenantAdmin{{Subject: group("payments-leads")}},
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"payments-*"}}},
			Blueprints:          []v1alpha1.BlueprintRef{{Name: "vela-system.payments-extra"}}}},
		&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "risk"}, Spec: v1alpha1.TenantSpec{Parent: "acme",
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"payments-*"}}}}},
		&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{
			AllowedDestinations: []v1alpha1.DestinationSelector{{Clusters: []string{"local"}, Envs: []string{"payments-api-dev"}}}}},
	)
	e.reconcile()

	t.Run("published and stamped down the tree", func(t *testing.T) {
		var b v1alpha1.TenantBlueprint
		_ = e.admin.Get(ctx, client.ObjectKeyFromObject(standard), &b)
		if len(b.Status.Revisions) != 1 || b.Status.Revisions[0].Version != "1.0.0" {
			t.Fatalf("revisions %+v", b.Status.Revisions)
		}
		got := e.stamps(nil)
		for _, k := range []string{
			"vela-system.standard-team|project|payments-api|",
			"vela-system.standard-team|destination|payments-api|local.payments-api-dev",
			"vela-system.payments-extra|tenant||",
			"vela-system.payments-extra|project|payments-api|",
		} {
			if got[k] == nil {
				t.Errorf("missing stamp %s (have %v)", k, keys(got))
			}
		}
		if len(got) != 4 {
			t.Errorf("stamps %v", keys(got))
		}
		q := got["vela-system.standard-team|destination|payments-api|local.payments-api-dev"]
		if q != nil {
			if p := string(q.Spec.Components[0].Properties.Raw); p != `{"cpu":"40"}` {
				t.Errorf("acme's properties reach payments' project: %s", p)
			}
			if q.Labels[tenancy.LabelTenant] != "acme" || q.Annotations[tenancy.AnnotationRevision] != "1.0.0" {
				t.Errorf("stamp labels %v annotations %v", q.Labels, q.Annotations)
			}
		}
	})

	t.Run("a published version does not change", func(t *testing.T) {
		var b v1alpha1.TenantBlueprint
		_ = e.admin.Get(ctx, client.ObjectKeyFromObject(standard), &b)
		b.Spec.Scopes.Destination.Components[0] = cm("quota", `{"cpu":"1"}`)
		if err := e.admin.Update(ctx, &b); err != nil {
			t.Fatal(err)
		}
		e.reconcile()
		_ = e.admin.Get(ctx, client.ObjectKeyFromObject(standard), &b)
		if c := findCondition(b.Status.Conditions, "Published"); c == nil || c.Reason != "VersionChanged" {
			t.Errorf("Published %+v", c)
		}
		q := e.stamps(client.MatchingLabels{tenancy.LabelScope: "destination"})["vela-system.standard-team|destination|payments-api|local.payments-api-dev"]
		if p := string(q.Spec.Components[0].Properties.Raw); p != `{"cpu":"40"}` {
			t.Errorf("the stamp keeps the published spec: %s", p)
		}
	})

	t.Run("first healthy, and health on the Tenant", func(t *testing.T) {
		for _, a := range e.stamps(nil) {
			a.Status.Phase = common.ApplicationRunning
			a.Status.Services = []common.ApplicationComponentStatus{{Name: a.Spec.Components[0].Name, Healthy: true}}
			a.Status.AppliedResources = []common.ClusterObjectReference{{ObjectReference: corev1.ObjectReference{APIVersion: "v1", Kind: "ConfigMap", Namespace: "payments-api", Name: a.Spec.Components[0].Name}}}
			if err := e.admin.Status().Update(ctx, a); err != nil {
				t.Fatal(err)
			}
		}
		e.reconcile()
		for k, a := range e.stamps(nil) {
			if a.Annotations[tenancy.AnnotationFirstHealthy] == "" {
				t.Errorf("%s is not marked first healthy", k)
			}
		}
		var acme v1alpha1.Tenant
		_ = e.admin.Get(ctx, client.ObjectKey{Name: "acme"}, &acme)
		if c := findCondition(acme.Status.Conditions, "BlueprintsReady"); c == nil || c.Status != metav1.ConditionTrue || len(acme.Status.Blueprints) != 2 {
			t.Errorf("acme blueprints %+v %+v", acme.Status.Blueprints, c)
		}
	})

	t.Run("what a stamp makes is not the project's to change", func(t *testing.T) {
		e.namespace("payments-api-dev") // the pin's env, created by the controller
		e.create(&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "quota", Namespace: "payments-api-dev", Labels: map[string]string{tenancy.LabelBlueprint: "vela-system.standard-team"}}})
		refused(t, "anyone else edits a stamped object", "is a tenant blueprint's", func() error {
			var c corev1.ConfigMap
			_ = e.admin.Get(ctx, client.ObjectKey{Namespace: "payments-api-dev", Name: "quota"}, &c)
			c.Data = map[string]string{"cpu": "999"}
			return e.as("mallory", "system:masters").Update(ctx, &c)
		})
		refused(t, "anyone else deletes one", "is a tenant blueprint's", func() error {
			return e.as("mallory", "system:masters").Delete(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "quota", Namespace: "payments-api-dev"}})
		})
	})

	t.Run("naming a blueprint is a grant", func(t *testing.T) {
		name := func() error {
			var p v1alpha1.Tenant
			_ = e.admin.Get(ctx, client.ObjectKey{Name: "payments"}, &p)
			p.Spec.Blueprints = append(p.Spec.Blueprints, v1alpha1.BlueprintRef{Name: "vela-system.standard-team"})
			return e.as("lee", "payments-leads").Update(ctx, &p)
		}
		refused(t, "payments' admin names standard-team", "naming a blueprint needs use", name)
		e.create(&rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: "use-standard"}, Rules: []rbacv1.PolicyRule{{Verbs: []string{"use"},
			APIGroups: []string{"core.oam.dev"}, Resources: []string{"tenantblueprints"}, ResourceNames: []string{"vela-system.standard-team"}}}},
			&rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: "use-standard"}, RoleRef: rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: "use-standard"},
				Subjects: []rbacv1.Subject{group("payments-leads")}})
		eventually(t, "with use granted", name)
	})

	t.Run("a move releases the old tenant's stamps and keeps the common ancestor's", func(t *testing.T) {
		var p v1alpha1.Tenant
		_ = e.admin.Get(ctx, client.ObjectKey{Name: "payments"}, &p)
		p.Spec.Blueprints = p.Spec.Blueprints[:1] // back to payments-extra alone
		if err := e.admin.Update(ctx, &p); err != nil {
			t.Fatal(err)
		}
		e.reconcile()
		before := e.stamps(client.MatchingLabels{tenancy.LabelProject: "payments-api"})
		proj := e.project("payments/api")
		spec := *proj.Spec.DeepCopy()
		spec.Namespace = "payments-api"
		e.create(&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-risk", Name: "api",
			Annotations: map[string]string{tenancy.AnnotationMovedFrom: "payments"}}, Spec: spec})
		e.reconcile()
		after := e.stamps(client.MatchingLabels{tenancy.LabelProject: "payments-api"})
		for k, a := range after {
			if strings.HasPrefix(k, "vela-system.standard-team|") {
				if a.DeletionTimestamp != nil || a.UID != before[k].UID {
					t.Errorf("acme's stamp %s is kept as it was", k)
				}
				continue
			}
			if a.DeletionTimestamp == nil || !containsString(a.Finalizers, oam.FinalizerOrphanResource) {
				t.Errorf("payments' stamp %s is released, orphaning what it made: %v %v", k, a.DeletionTimestamp, a.Finalizers)
			}
		}
		e.create(&corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "log-index", Namespace: "payments-api", Labels: map[string]string{tenancy.LabelBlueprint: "vela-system.payments-extra"}}})
		e.reconcile()
		var released []v1alpha1.ObjectRef
		_ = json.Unmarshal([]byte(e.project("risk/api").Annotations[tenancy.AnnotationReleased]), &released)
		left := e.project("risk/api").Status.LeftByMove
		if len(released) != 1 || released[0].Name != "log-index" || len(left) != 1 || left[0].Name != "log-index" {
			t.Errorf("released %+v, leftByMove %+v", released, left)
		}
		var c corev1.ConfigMap
		_ = e.admin.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: "log-index"}, &c)
		if _, ok := c.Labels[tenancy.LabelBlueprint]; ok {
			t.Error("what the move left behind is no longer guarded as the old blueprint's")
		}
	})
}
