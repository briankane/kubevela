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

package calls

import (
	"testing"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/stretchr/testify/require"
)

// What a function of vela/fleet does is a write unless it is known not to be.
func TestWhatTheFleetFunctionsDo(t *testing.T) {
	require.Equal(t, map[string]string{
		"#GetCluster": cuexruntime.EffectRead, "#ClusterData": cuexruntime.EffectRead, "#ListClusters": cuexruntime.EffectList, "#GetBlueprint": cuexruntime.EffectRead,
		"#CurrentRollout": cuexruntime.EffectRead, "#WaitClusters": cuexruntime.EffectRead, "#GetRollout": cuexruntime.EffectRead, "#WaitRollout": cuexruntime.EffectRead,
		"#GetPool": cuexruntime.EffectRead, "#ListPools": cuexruntime.EffectList, "#WaitPool": cuexruntime.EffectRead,
	}, BuiltinEffects["vela/fleet"])
	require.Equal(t, "clusters", builtinGroup("vela/fleet", "#GetPool"))
}
