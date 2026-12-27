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
	"os"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// A composition written as a Definition runs as one written as a
// ComponentDefinition: its program holds #apply, #read and #delete, and its
// status slots judge what #read kept.
func TestCompositionOfADefinition(t *testing.T) {
	src, err := os.ReadFile("../../../../definition/cuetest/testdata/compositions/thing.cue")
	require.NoError(t, err)
	member, err := structured.FromLegacy(string(src))
	require.NoError(t, err)
	spec, ok, err := structured.Read(member, func(s string) (cue.Value, error) {
		return velacuex.CompositionCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	d := &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Name: "thing", Namespace: "vela-system", UID: "u", Generation: 2}, Spec: *spec}

	def, kind, err := compositionOf("thing", &appfile.Template{Definition: d, CapabilityCategory: types.CompositionCategory})
	require.NoError(t, err)
	require.Equal(t, v2alpha1.DefinitionKind, kind)
	require.True(t, def.Composition)
	require.Equal(t, "u/2", def.Revision)
	for _, fn := range []string{"#apply", "#read", "#delete"} {
		require.Contains(t, def.Template, "\n"+fn+": ")
	}

	healthy, failed, message, err := def.Judge(map[string]any{"exists": true, "drift": []any{"size"}}, nil)
	require.NoError(t, err)
	require.True(t, healthy)
	require.False(t, failed)
	require.Equal(t, "1 field drifted", message)
	healthy, _, _, err = def.Judge(map[string]any{"exists": false, "drift": []any{}}, nil)
	require.NoError(t, err)
	require.False(t, healthy)

	plain, _, err := compositionOf("thing", &appfile.Template{Definition: d, CapabilityCategory: types.CUECategory})
	require.NoError(t, err)
	require.False(t, plain.Composition)
}
