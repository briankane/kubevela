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
	"slices"
	"strings"
	"testing"

	rbacv1 "k8s.io/api/rbac/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/accessrules"
)

func shareRole(p Plan, ns, name string) *rbacv1.Role {
	for i := range p.Roles {
		if p.Roles[i].Namespace == ns && p.Roles[i].Name == name {
			return &p.Roles[i]
		}
	}
	return nil
}

func sharingState() State {
	s := kepState()
	s.Projects["payments-batch"].Spec.SharingRules = []v1alpha1.SharingRule{{
		With:    v1alpha1.SharingTargets{Tenants: []string{"risk"}},
		Configs: []string{"ledger-*"}, Secrets: []string{"signing"},
		Objects: []v1alpha1.SharedObjects{{Kind: "ComponentDefinition.v1beta1.core.oam.dev", Names: []string{"*"}, Verbs: []string{"use"}}},
	}}
	s.Names = func(ns, group, resource string) []string {
		if ns == "payments-batch" && group == "config.oam.dev" && resource == "configs" {
			return []string{"ledger-eu", "ledger-us", "other"}
		}
		return nil
	}
	return s
}

func TestASharingRuleNeedsAConnection(t *testing.T) {
	p := Compute(sharingState())
	if r := shareRole(p, "payments-batch", ShareRole("scoring")); r != nil {
		t.Errorf("nothing is shared without a connection: %v", r.Rules)
	}
	if !slices.ContainsFunc(p.Projects["payments-batch"].Problems, func(o v1alpha1.ObjectProblem) bool {
		return o.Kind == "SharingRule" && strings.Contains(o.Reason, "no connection from payments to risk")
	}) {
		t.Errorf("and the owner hears why: %v", p.Projects["payments-batch"].Problems)
	}
}

func TestAConnectionCapsWhatASharingRuleShares(t *testing.T) {
	s := sharingState()
	// acme connects to risk: payments is below acme, so the connection covers it.
	s.Connections = []accessrules.Connection{{Name: "acme-to-risk", From: "acme", To: "risk", Configs: true}}
	p := Compute(s)
	r := shareRole(p, "payments-batch", ShareRole("scoring"))
	if r == nil {
		t.Fatal("the rule is inside a connection, so it is bound")
	}
	if len(r.Rules) != 1 || r.Rules[0].Resources[0] != "configs" || strings.Join(r.Rules[0].ResourceNames, ",") != "ledger-eu,ledger-us" {
		t.Errorf("configs alone, wildcards resolved to what exists: %+v", r.Rules)
	}
	if got := bindingsIn(p, "payments-batch")[ShareRole("scoring")]; !slices.Contains(got, "scoring/vela-project") {
		t.Errorf("bound to scoring's identity: %v", got)
	}
	for _, want := range []string{"secrets", "ComponentDefinition"} {
		if !slices.ContainsFunc(p.Projects["payments-batch"].Problems, func(o v1alpha1.ObjectProblem) bool { return strings.Contains(o.Reason, want) }) {
			t.Errorf("what the connection keeps closed is reported: %s, %v", want, p.Projects["payments-batch"].Problems)
		}
	}

	s.Connections[0].Secrets = true
	s.Connections[0].Rules = []accessrules.ConnectionRule{{Kinds: []string{"ComponentDefinition.v1beta1.core.oam.dev"}, Verbs: []string{"use"}}}
	r = shareRole(Compute(s), "payments-batch", ShareRole("scoring"))
	var got []string
	for _, rule := range r.Rules {
		got = append(got, rule.APIGroups[0]+"/"+rule.Resources[0]+":"+strings.Join(rule.Verbs, ",")+":"+strings.Join(rule.ResourceNames, ","))
	}
	want := "config.oam.dev/configs:get:ledger-eu,ledger-us /secrets:get:signing core.oam.dev/componentdefinitions:use:"
	if strings.Join(got, " ") != want {
		t.Errorf("opened by the connection:\n got %s\nwant %s", strings.Join(got, " "), want)
	}
}

func TestAConnectionRunsOneWay(t *testing.T) {
	s := sharingState()
	s.Connections = []accessrules.Connection{{Name: "risk-to-payments", From: "risk", To: "payments", Configs: true}}
	if r := shareRole(Compute(s), "payments-batch", ShareRole("scoring")); r != nil {
		t.Error("risk to payments does not let payments share with risk")
	}
}

func TestATenantSharesItsOwnNamespace(t *testing.T) {
	s := sharingState()
	s.Projects["payments-batch"].Spec.SharingRules = nil
	s.Tenants["payments"].Spec.SharingRules = []v1alpha1.SharingRule{{With: v1alpha1.SharingTargets{Projects: []string{"risk/scoring"}}, ConfigMaps: []string{"*"}}}
	s.Connections = []accessrules.Connection{{Name: "c", From: "payments", To: "risk", ConfigMaps: true}}
	r := shareRole(Compute(s), "vela-tenant-payments", ShareRole("scoring"))
	if r == nil || r.Rules[0].Resources[0] != "configmaps" || len(r.Rules[0].ResourceNames) != 0 {
		t.Errorf("a bare * shares the whole kind: %+v", r)
	}
}

func TestSharingWithinATenantIsReadsAndUses(t *testing.T) {
	s := sharingState()
	s.Projects["payments-batch"].Spec.SharingRules[0].With = v1alpha1.SharingTargets{Projects: []string{"payments/api"}}
	s.Connections = []accessrules.Connection{{Name: "c", From: "acme", To: "acme", Configs: true}}
	p := Compute(s)
	if r := shareRole(p, "payments-batch", ShareRole("payments-api")); r != nil {
		t.Error("a sharing rule reaches other Tenants only")
	}
}

func TestATenantAndItsProjectShareOneNamespace(t *testing.T) {
	s := sharingState()
	s.SharedNamespaces = map[string]string{"payments": "payments-batch"}
	s.Tenants["payments"].Spec.SharingRules = []v1alpha1.SharingRule{{
		With: v1alpha1.SharingTargets{Tenants: []string{"risk"}}, ConfigMaps: []string{"rates"}}}
	s.Connections = []accessrules.Connection{{Name: "acme-to-risk", From: "acme", To: "risk", Configs: true, ConfigMaps: true}}
	p := Compute(s)
	var roles int
	var resources []string
	for _, r := range p.Roles {
		if r.Namespace == "payments-batch" && r.Name == ShareRole("scoring") {
			roles++
			for _, rule := range r.Rules {
				resources = append(resources, rule.Resources...)
			}
		}
	}
	slices.Sort(resources)
	if roles != 1 || strings.Join(resources, ",") != "configmaps,configs" {
		t.Errorf("one Role carries what both share, got %d with %v", roles, resources)
	}
	if got := bindingsIn(p, "payments-batch"); len(got[TenantAdminRole("payments")]) == 0 {
		t.Errorf("the Tenant's admins hold tenant-admin where its shared objects live: %v", got)
	}
	if got := bindingsIn(p, "vela-tenant-payments"); len(got[TenantAdminRole("payments")]) == 0 {
		t.Errorf("and still where its Projects live: %v", got)
	}
}

func TestClosedSaysWhatOfARuleReachesNobody(t *testing.T) {
	s := sharingState()
	rule := v1alpha1.SharingRule{With: v1alpha1.SharingTargets{Tenants: []string{"risk"}, Projects: []string{"risk/scoring"}},
		Configs: []string{"*"}, Secrets: []string{"signing"}}
	if got := Closed(s.Tenants, nil, "payments", rule); strings.Join(got, "; ") != "no connection to risk" {
		t.Errorf("%v", got)
	}
	conns := []accessrules.Connection{{Name: "acme-to-risk", From: "acme", To: "risk", Configs: true}}
	if got := Closed(s.Tenants, conns, "payments", rule); strings.Join(got, "; ") != "connection acme-to-risk does not open Secrets" {
		t.Errorf("%v", got)
	}
	conns[0].Secrets = true
	if got := Closed(s.Tenants, conns, "payments", rule); len(got) != 0 {
		t.Errorf("all open: %v", got)
	}
}
