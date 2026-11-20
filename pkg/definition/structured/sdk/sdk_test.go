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
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/definition/structured/sdk"
)

func TestMain(m *testing.M) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	singleton.KubeClient.Set(fake.NewClientBuilder().Build())
	os.Exit(m.Run())
}

// A definition written in Go against the generated types emits CUE that
// passes the shipped definition's own tests, under both strategies.
func TestGoWrittenDefinitions(t *testing.T) {
	for name, build := range map[string]func() (sdk.Trait, sdk.File){"expose": expose} {
		def, file := build()
		src, err := sdk.Emit(name, def, file)
		require.NoError(t, err)
		if os.Getenv("SHOW") != "" {
			t.Log(src)
		}
		for _, mode := range []structured.Strategy{structured.Lowering, structured.Conversion} {
			structured.Mode = mode
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, name+".cue"), []byte(src), 0o600))
			shippedTest, err := os.ReadFile(filepath.Join("../../../../vela-templates/definitions/internal/trait", name+"_test.cue"))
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
			t.Logf("%s, strategy %d: %d shipped cases pass", name, mode, ran)
		}
		structured.Mode = structured.Lowering
	}
}
