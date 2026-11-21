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

package sdk_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/util/singleton"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/definition/cuetest"
	"github.com/oam-dev/kubevela/pkg/definition/structured/sdk"
)

func TestMain(m *testing.M) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	singleton.KubeClient.Set(fake.NewClientBuilder().Build())
	os.Exit(m.Run())
}

// Definitions written in Go against the generated types emit CUE that passes
// the shipped definition's own tests.
func TestGoWrittenDefinitions(t *testing.T) {
	emitted := map[string]func() (string, error){
		"expose": func() (string, error) { d, f := expose(); return sdk.Emit("expose", d, f) },
		"apply-deployment": func() (string, error) {
			d, f := applyDeployment()
			return sdk.Emit("apply-deployment", d, f)
		},
		"vela-env": func() (string, error) { d, f := velaEnv(); return sdk.Emit("vela-env", d, f) },
	}
	for name, emit := range emitted {
		t.Run(name, func(t *testing.T) {
			src, err := emit()
			require.NoError(t, err)
			if os.Getenv("SHOW") != "" {
				t.Log(src)
			}
			tests, err := filepath.Glob(filepath.Join("../../../../vela-templates/definitions/internal/*", name+"_test.cue"))
			require.NoError(t, err)
			require.Len(t, tests, 1)
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, name+".cue"), []byte(src), 0o600))
			shippedTest, err := os.ReadFile(tests[0])
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(filepath.Join(dir, name+"_test.cue"), shippedTest, 0o600))
			suites, err := cuetest.Load(dir)
			require.NoError(t, err)
			ran := 0
			for _, s := range suites {
				require.NoError(t, s.Err)
				for i, o := range s.Evaluate(s.Cases, cuetest.RunOptions{}) {
					require.Emptyf(t, o.Failures, "%s", s.Cases[i].Name)
				}
				ran += len(s.Cases)
			}
			t.Logf("%d shipped cases pass", ran)
		})
	}
}
