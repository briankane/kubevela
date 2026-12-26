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

package cuex_test

import (
	"context"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// vela/composition is registered by hand in every compiler a composition is
// compiled with; a compiler that misses it fails here, not in a user's
// vela def render.
func TestCompositionPackageInEveryCompiler(t *testing.T) {
	previous := cuex.EnableExternalPackageForDefaultCompiler
	cuex.EnableExternalPackageForDefaultCompiler = false
	t.Cleanup(func() { cuex.EnableExternalPackageForDefaultCompiler = previous })

	workflow := providers.DefaultCompiler.Get()
	src := `import "vela/composition"
d: composition.#Diff & {$params: {desired: {a: 1}, live: {a: 2}}}`
	for name, c := range map[string]*cuex.Compiler{
		"workload":    velacuex.WorkloadCompiler.Get(),
		"composition": velacuex.CompositionCompiler.Get(),
		"workflow":    workflow,
	} {
		v, err := c.CompileStringWithOptions(context.Background(), src, cuex.DisableResolveProviderFunctions{})
		require.NoError(t, err, name)
		require.NoError(t, v.Err(), name)
	}
}

// A generated component reads its credential with vela/config's #ReadConfig.
func TestCompositionCompilerReadsConfigs(t *testing.T) {
	previous := cuex.EnableExternalPackageForDefaultCompiler
	cuex.EnableExternalPackageForDefaultCompiler = false
	t.Cleanup(func() { cuex.EnableExternalPackageForDefaultCompiler = previous })
	v, err := velacuex.CompositionCompiler.Get().CompileStringWithOptions(context.Background(), `import "vela/config"
c: config.#ReadConfig & {$params: {name: "gh", namespace: "team-a"}}
token: c.$returns.config.token`, cuex.DisableResolveProviderFunctions{})
	require.NoError(t, err)
	require.NoError(t, v.Err())
}
