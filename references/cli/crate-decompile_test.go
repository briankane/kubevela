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

package cli

import (
	"bytes"
	"go/parser"
	gotoken "go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

func runCrateDecompile(t *testing.T, args ...string) (string, error) {
	var out bytes.Buffer
	cmd := NewCrateDecompileCommand(common.Args{}, cmdutil.IOStreams{Out: &out, ErrOut: &out})
	cmd.SetArgs(args)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	err := cmd.Execute()
	return out.String(), err
}

// An addon directory is written as a program in every SDK, the Go one
// formatted and parsing.
func TestCrateDecompileWritesEveryLanguage(t *testing.T) {
	out := t.TempDir()
	msg, err := runCrateDecompile(t, "../../pkg/addon/testdata/example", out)
	require.NoError(t, err, msg)
	for _, f := range []string{"go/addon.go", "ts/addon.ts", "py/addon.py", "kt/Addon.kt", "rs/main.rs"} {
		_, err := os.Stat(filepath.Join(out, f))
		require.NoError(t, err, f)
	}
	_, err = parser.ParseFile(gotoken.NewFileSet(), filepath.Join(out, "go/addon.go"), nil, 0)
	require.NoError(t, err)
	kt, err := os.ReadFile(filepath.Join(out, "kt/Addon.kt"))
	require.NoError(t, err)
	require.Contains(t, string(kt), "package addonexample\n")
	ts, err := os.ReadFile(filepath.Join(out, "ts/addon.ts"))
	require.NoError(t, err)
	require.Contains(t, string(ts), `"../../ts/`)
	require.Contains(t, msg, "wrote ")
}

// --lang writes only the languages named, and refuses one no SDK has.
func TestCrateDecompileLang(t *testing.T) {
	out := t.TempDir()
	msg, err := runCrateDecompile(t, "../../pkg/addon/testdata/example", out, "--lang", "go,python")
	require.NoError(t, err, msg)
	entries, err := os.ReadDir(out)
	require.NoError(t, err)
	var dirs []string
	for _, e := range entries {
		dirs = append(dirs, e.Name())
	}
	require.Equal(t, []string{"go", "py"}, dirs)

	_, err = runCrateDecompile(t, "../../pkg/addon/testdata/example", t.TempDir(), "--lang", "java")
	require.ErrorContains(t, err, "--lang java")
}
