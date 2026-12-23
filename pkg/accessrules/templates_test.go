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

package accessrules_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/cue/script"
)

// The Config webhook checks a rule against the chart's template before KubeVela reads it, so the template has to take
// every rule KubeVela does.
func TestTheChartsTemplatesTakeThePlatformsRules(t *testing.T) {
	for name, tc := range map[string]struct {
		good, bad []string
	}{
		accessrules.TemplateClusterScopedAccess: {
			good: []string{
				`{"rules":[{"name":"payments-crossplane","title":"Crossplane AWS resources","tenants":["payments"],"clusters":["dev"],"enforceTenantPrefix":true,"write":[{"kind":"*.aws.upbound.io","names":["*"]}],"read":["Namespace.v1"]}]}`,
				`{"rules":[{"name":"one","projects":["search/indexer"],"write":[{"kind":"ClusterRole.v1.rbac.authorization.k8s.io","names":["search-reader"]}]}]}`,
				`{"rules":[{"name":"plain","namespaces":{"names":["team-a"]},"write":["StorageClass.v1.storage.k8s.io"],"refObjects":["Namespace.v1"]}]}`,
			},
			bad: []string{`{"rules":[{"tenants":["payments"]}]}`, `{"rules":[{"name":"x","tenant":["payments"]}]}`},
		},
		accessrules.TemplateNamespaceAccess: {
			good: []string{`{"connections":[{"name":"search","from":"payments","to":"search","configs":true,"rules":[{"kinds":["Service.v1"],"verbs":["get"]}]}]}`},
			bad:  []string{`{"connections":[{"name":"search","from":["payments"],"to":"search"}]}`},
		},
		accessrules.TemplatePlatformNamespaceAccess: {
			good: []string{`{"rules":[{"name":"payments-monitoring","title":"Monitoring","tenants":["payments"],"clusters":["local"],"namespaces":["monitoring"],"configMaps":true,"rules":[{"kinds":["ServiceMonitor.v1.monitoring.coreos.com"],"verbs":["get","create"]}]}]}`},
			bad:  []string{`{"rules":[{"name":"x","tenants":["payments"]}]}`},
		},
	} {
		t.Run(name, func(t *testing.T) {
			b, err := os.ReadFile("../../charts/vela-core/config-templates/" + name + ".cue")
			require.NoError(t, err)
			check := func(raw string) error {
				props := map[string]interface{}{}
				require.NoError(t, json.Unmarshal([]byte(raw), &props))
				return script.CUE(b).ValidatePropertiesWithCueX(context.Background(), props)
			}
			for _, raw := range tc.good {
				require.NoError(t, check(raw), raw)
				_, err := accessrules.Parse("vela-system", "rules", name, []byte(raw))
				require.NoError(t, err, raw)
			}
			for _, raw := range tc.bad {
				_, err := accessrules.Parse("vela-system", "rules", name, []byte(raw))
				require.True(t, check(raw) != nil || err != nil, raw)
			}
		})
	}
}
