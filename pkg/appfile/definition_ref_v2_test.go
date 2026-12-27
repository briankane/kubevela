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

package appfile

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

// A Definitions 2.0 definition is named, and tiered by its namespace, as a
// legacy one is: one in the system definition namespace is the platform's.
func TestDefinitionRefNamesAV2Definition(t *testing.T) {
	for ns, tier := range map[string]renderscope.Tier{"vela-system": renderscope.TierPlatform, "team-a": renderscope.TierTenant} {
		d := &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: ns}}
		ref := definitionRef(&Template{Definition: d})
		require.Equal(t, renderscope.DefinitionRef{Kind: v2alpha1.DefinitionKind, Name: "web", Namespace: ns}, ref)
		require.Equal(t, tier, renderscope.TierOf(ref.Namespace))
	}
}
