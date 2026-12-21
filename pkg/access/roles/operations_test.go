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

package roles

import (
	"reflect"
	"testing"
)

func TestOperationRoles(t *testing.T) {
	in := paymentsInputs(Parity())
	in.OperationTemplates = []OperationTemplate{
		{Namespace: "vela-system", Name: "pg-backup", Module: "postgres", Category: "database", Impact: "safe"},
		{Namespace: "vela-system", Name: "pg-failover", Module: "postgres", Category: "database", Impact: "irreversible"},
		{Namespace: "payments-api", Name: "warm-cache", Module: "postgres", Impact: "disruptive"},
	}
	roles := index(Desired(in))

	backup := roles[OperationRole("vela-system", "pg-backup")]
	if backup.Rules[0].ResourceNames[0] != "vela-system.pg-backup" || backup.Rules[0].Verbs[0] != "invoke" {
		t.Errorf("per-template role %+v", backup.Rules)
	}
	if backup.Labels[LabelOperationModule] != "postgres" || backup.Labels[LabelImpact] != "safe" || backup.Labels[LabelModule] != "" {
		t.Errorf("a template carries its own level labels, never a definition's: %v", backup.Labels)
	}
	own := roles[OperationRole("payments-api", "warm-cache")]
	if own.Labels[LabelOperation] != "" || own.Labels[LabelOperationModule] != "" {
		t.Errorf("a project's own template joins no level: %v", own.Labels)
	}
	combined := roles["vela:operations:module:postgres:impact:irreversible"]
	want := map[string]string{LabelOperationModule: "postgres", LabelImpact: "irreversible"}
	if combined.AggregationRule == nil || !reflect.DeepEqual(combined.AggregationRule.ClusterRoleSelectors[0].MatchLabels, want) {
		t.Errorf("combined role selects both labels: %+v", combined.AggregationRule)
	}
	for _, name := range []string{RoleOperationsAll, "vela:operations:impact:safe", "vela:operations:impact:disruptive", "vela:operations:impact:irreversible",
		"vela:operations:module:postgres", "vela:operations:category:database", "vela:operations:category:database:impact:safe"} {
		if _, ok := roles[name]; !ok {
			t.Errorf("missing %s", name)
		}
	}
	if def := roles["vela:definitions:module:postgres"]; def.Name != "" {
		t.Error("templates must not make a definition level")
	}
	op := roles[ClusterOperateRole(ClusterRole("prod-eu"))]
	if len(op.Rules) != 1 || op.Rules[0].Verbs[0] != "operate" || op.Rules[0].ResourceNames[0] != "prod-eu" {
		t.Errorf("cluster operate role %+v", op.Rules)
	}
	if _, ok := roles[ClusterOperateRole(TenantClusterSetRole("payments", "payments-eu"))]; !ok {
		t.Error("a tenant set gets an operate role too")
	}
	if all := roles[ClusterOperateRole(RoleClustersAll)]; len(all.Rules) != 1 || len(all.Rules[0].ResourceNames) != 0 {
		t.Errorf("hub admins operate on every cluster: %+v", all.Rules)
	}
}
