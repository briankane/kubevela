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

package definition

import (
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// The composition type is written attributes: type in CUE and reaches
// spec.type; the top-level type stays the definition's kind.
func TestCompositionTypeReachesSpec(t *testing.T) {
	def := Definition{}
	require.NoError(t, def.FromCUEString(`
"db": {
	type: "component"
	attributes: {
		type: "composition"
		workload: type: "autodetects.core.oam.dev"
	}
}
template: {
	parameter: {}
	#apply: {errs: []}
}
`, nil))
	require.Equal(t, "ComponentDefinition", def.GetKind())
	cd := &v1beta1.ComponentDefinition{}
	require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(def.Object, cd))
	require.Equal(t, v1beta1.ComponentTypeComposition, cd.Spec.Type)
}
