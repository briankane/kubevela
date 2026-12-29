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

package operation

import (
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func TestARunTakesNoTemplateOfAKindTakenAway(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableTenants, true)
	for name, c := range map[string]struct {
		home  string
		mode  access.Mode
		fails string
	}{
		"its own":     {home: "team", mode: access.ModeEnforce, fails: "project acme/team may not author operation definitions, so its own run is not used"},
		"under audit": {home: "team", mode: access.ModeAudit},
		"the hub's":   {home: oam.SystemDefinitionNamespace, mode: access.ModeEnforce},
	} {
		t.Run(name, func(t *testing.T) {
			prev := access.AccessMode
			t.Cleanup(func() { access.AccessMode = prev })
			access.AccessMode = c.mode
			tmpl := hubTemplate("record")
			tmpl.Namespace = c.home
			tmpl.Spec.Parameters = &v2alpha1.OperationTemplateParameters{CUE: "parameter: {size: *3 | int}"}
			h := newHub(t, append(installed(oam.SystemDefinitionNamespace, "record", recordStep), tmpl,
				&v1alpha1.Tenant{ObjectMeta: metav1.ObjectMeta{Name: "acme"}, Spec: v1alpha1.TenantSpec{LocalDefinitions: []v1alpha1.LocalDefinitionKind{"trait"}}},
				&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "team"}},
				&v1alpha1.Project{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-tenant-acme", Name: "team"}, Status: v1alpha1.ProjectStatus{Namespace: "team", Phase: v1alpha1.NamespaceReady}})...)
			op := h.run(t, "")
			if c.fails == "" {
				require.NotContains(t, op.Status.Message, "may not author")
				require.NotNil(t, op.Status.Template)
				return
			}
			require.Equal(t, v2alpha1.OperationPhaseFailed, op.Status.Phase)
			require.Contains(t, op.Status.Message, c.fails)
			require.Nil(t, op.Status.Template)
		})
	}
}
