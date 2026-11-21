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
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/kubevela/pkg/util/singleton"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/definition/cuetest"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

func TestMain(m *testing.M) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	singleton.KubeClient.Set(fake.NewClientBuilder().Build())
	os.Exit(m.Run())
}

// typescript is node and the TypeScript compiler: TSC, or the first
// node_modules/typescript found above the working directory.
func typescript(t *testing.T) (node, tsc string) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node")
	}
	if tsc = os.Getenv("TSC"); tsc != "" {
		return node, tsc
	}
	dir, _ := os.Getwd()
	for ; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		for _, c := range []string{"node_modules/typescript/bin/tsc", "vela-vscode/node_modules/typescript/bin/tsc"} {
			if _, err := os.Stat(filepath.Join(dir, c)); err == nil {
				return node, filepath.Join(dir, c)
			}
		}
	}
	t.Skip("no TypeScript compiler (set TSC)")
	return "", ""
}

// A workflow step written in typed TypeScript, with no CUE, passes the shipped
// step's own tests against a cluster; the mistakes its types exist to catch
// do not compile.
func TestTypedWorkflowStep(t *testing.T) {
	node, tsc := typescript(t)
	args := []string{tsc, "--strict", "--target", "es2019", "--module", "commonjs"}

	bs, err := exec.Command(node, append(args, "--noEmit", "testdata/step-mistakes.ts")...).CombinedOutput()
	require.NoError(t, err, "a mistake compiled:\n%s", bs)

	out := t.TempDir()
	bs, err = exec.Command(node, append(args, "--outDir", out, "testdata/apply-deployment.ts")...).CombinedOutput()
	require.NoError(t, err, string(bs))
	var js string
	require.NoError(t, filepath.WalkDir(out, func(p string, _ fs.DirEntry, _ error) error {
		if filepath.Base(p) == "apply-deployment.js" {
			js = p
		}
		return nil
	}))
	doc, err := exec.Command(node, js).Output()
	require.NoError(t, err)
	src, err := structured.FromJSON(doc)
	require.NoError(t, err)

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "apply-deployment.cue"), []byte(src), 0o600))
	shipped, err := os.ReadFile("../../../vela-templates/definitions/internal/workflowstep/apply-deployment_test.cue")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "apply-deployment_test.cue"), shipped, 0o600))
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
	require.Positive(t, ran)
	t.Logf("%d shipped cases pass", ran)
}
