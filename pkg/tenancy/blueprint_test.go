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
	"encoding/json"
	"strings"
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
)

func props(s string) *runtime.RawExtension { return &runtime.RawExtension{Raw: []byte(s)} }

func blueprint(name string, spec v1alpha1.TenantBlueprintSpec) *v1alpha1.TenantBlueprint {
	return &v1alpha1.TenantBlueprint{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "vela-system"}, Spec: spec,
		Status: v1alpha1.TenantBlueprintStatus{Revisions: []v1alpha1.BlueprintRevision{{Version: spec.Version, Spec: spec}}}}
}

func TestStamps(t *testing.T) {
	standard := blueprint("standard-team", v1alpha1.TenantBlueprintSpec{Version: "1.2.0", Parameter: `{quotaCpu: *"20" | string}`,
		Scopes: v1alpha1.BlueprintScopes{
			Tenant:      &v1alpha1.BlueprintScope{Components: []common.ApplicationComponent{{Name: "dashboards", Type: "cm", Properties: props(`{"folder":"$(context.tenant.name)"}`)}}},
			Project:     &v1alpha1.BlueprintScope{Components: []common.ApplicationComponent{{Name: "limits", Type: "cm", Properties: props(`{"path":"$(context.tenant.path)","who":"$(context.project.name) of $(context.tenant.name)"}`)}}},
			Destination: &v1alpha1.BlueprintScope{Components: []common.ApplicationComponent{{Name: "quota", Type: "cm", Properties: props(`{"cpu":"$(parameter.quotaCpu)","env":"$(context.destination.env)"}`)}}},
		}})
	extra := blueprint("payments-extra", v1alpha1.TenantBlueprintSpec{Version: "0.1.0",
		Scopes: v1alpha1.BlueprintScopes{Tenant: &v1alpha1.BlueprintScope{Components: []common.ApplicationComponent{{Name: "index", Type: "cm"}}}}})
	bs := Blueprints{"vela-system.standard-team": standard, "vela-system.payments-extra": extra}
	tenants := map[string]*v1alpha1.Tenant{
		"acme":     {ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{Blueprints: []v1alpha1.BlueprintRef{{Name: "vela-system.standard-team", Properties: props(`{"quotaCpu":"40"}`)}}}},
		"payments": {ObjectMeta: metav1.ObjectMeta{Name: "payments"}, Spec: v1alpha1.TenantSpec{Parent: "acme", Blueprints: []v1alpha1.BlueprintRef{{Name: "vela-system.payments-extra"}, {Name: "vela-system.payments-extra", Version: "9.9.9"}}}},
		"search":   {ObjectMeta: metav1.ObjectMeta{Name: "search"}, Spec: v1alpha1.TenantSpec{Blueprints: []v1alpha1.BlueprintRef{{Name: "vela-system.standard-team"}}}},
	}
	projects := map[string]*v1alpha1.Project{
		"payments-api": {ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "api"}, Spec: v1alpha1.ProjectSpec{}},
		"search-ui":    {ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-search", Name: "ui"}, Spec: v1alpha1.ProjectSpec{}},
		"not-ready":    {ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-payments", Name: "not-ready"}, Spec: v1alpha1.ProjectSpec{Namespace: "not-ready"}},
	}
	destinations := map[string][]string{"payments-api": {"spoke/payments-api", "local/payments-api-dev"}, "search-ui": {"spoke/search-ui"}}
	stamps, problems := Stamps(tenants, projects, destinations, bs)

	got := map[string]map[string]any{} // scope|tenant|project|destination -> first component's properties
	for _, s := range stamps {
		key := strings.Join([]string{s.Labels[LabelScope], s.Labels[LabelBlueprint], s.Labels[LabelTenant], s.Labels[LabelProject], s.Labels[LabelDestination]}, "|")
		p := map[string]any{}
		if raw := s.Spec.Components[0].Properties; raw != nil {
			_ = json.Unmarshal(raw.Raw, &p)
		}
		got[key] = p
		if len(s.Name) > 49 || s.Namespace != "vela-system" {
			t.Errorf("stamp %s/%s", s.Namespace, s.Name)
		}
	}
	want := map[string]map[string]any{
		"tenant|vela-system.standard-team|acme||":                                        {"folder": "acme"},
		"tenant|vela-system.payments-extra|payments||":                                   {},
		"project|vela-system.standard-team|acme|payments-api|":                           {"path": []any{"acme", "payments"}, "who": "api of payments"},
		"destination|vela-system.standard-team|acme|payments-api|spoke.payments-api":     {"cpu": "40", "env": "payments-api"},
		"destination|vela-system.standard-team|acme|payments-api|local.payments-api-dev": {"cpu": "40", "env": "payments-api-dev"},
		"tenant|vela-system.standard-team|search||":                                      {"folder": "search"},
		"project|vela-system.standard-team|search|search-ui|":                            {"path": []any{"search"}, "who": "ui of search"},
		"destination|vela-system.standard-team|search|search-ui|spoke.search-ui":         {"cpu": "20", "env": "search-ui"},
	}
	for k, w := range want {
		g, ok := got[k]
		if !ok {
			t.Errorf("missing stamp %s", k)
			continue
		}
		gb, _ := json.Marshal(g)
		wb, _ := json.Marshal(w)
		if string(gb) != string(wb) {
			t.Errorf("%s: got %s, want %s", k, gb, wb)
		}
	}
	for k := range got {
		if _, ok := want[k]; !ok {
			t.Errorf("unexpected stamp %s", k)
		}
	}
	if len(problems) != 1 || !strings.Contains(problems[0].Reason, "no published version 9.9.9") {
		t.Errorf("problems %+v", problems)
	}
	for _, s := range stamps {
		if s.Labels[LabelDestination] == "spoke.payments-api" {
			var place map[string]any
			for _, p := range s.Spec.Policies {
				if p.Type == "topology" {
					_ = json.Unmarshal(p.Properties.Raw, &place)
				}
			}
			if b, _ := json.Marshal(place); string(b) != `{"clusters":["spoke"],"namespace":"payments-api"}` {
				t.Errorf("destination stamp destination %s", b)
			}
		}
	}
}
