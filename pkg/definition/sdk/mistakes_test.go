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
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// markedLines are the lines of file marked as a mistake.
func markedLines(t *testing.T, file string) []int {
	bs, err := os.ReadFile(file)
	require.NoError(t, err)
	var out []int
	for i, line := range strings.Split(string(bs), "\n") {
		if strings.Contains(line, "// mistake:") {
			out = append(out, i+1)
		}
	}
	require.NotEmpty(t, out)
	return out
}

// errorLines are the lines of file the compiler's output reports an error on.
func errorLines(output, file string) []int {
	re := regexp.MustCompile(regexp.QuoteMeta(filepath.Base(file)) + `:(\d+):\d+: error`)
	seen := map[int]bool{}
	var out []int
	for _, m := range re.FindAllStringSubmatch(output, -1) {
		n, _ := strconv.Atoi(m[1])
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Ints(out)
	return out
}

// The mistakes the Kotlin and Rust SDKs' types exist to catch do not compile:
// each marked line is an error, and no other line is.
func TestMistakesDoNotCompile(t *testing.T) {
	t.Run("kotlin", func(t *testing.T) {
		kotlinc, err := exec.LookPath("kotlinc")
		if err != nil {
			t.Skip("no kotlinc")
		}
		file := "testdata/mistakes/Mistakes.kt"
		var srcs []string
		require.NoError(t, filepath.WalkDir("kotlin/src", func(p string, _ fs.DirEntry, err error) error {
			if strings.HasSuffix(p, ".kt") {
				srcs = append(srcs, p)
			}
			return err
		}))
		out, err := exec.Command(kotlinc, append(srcs, file, "-nowarn", "-d", t.TempDir())...).CombinedOutput()
		require.Error(t, err, "the mistakes compiled")
		require.Equal(t, markedLines(t, file), errorLines(string(out), file), string(out))
	})
	t.Run("rust", func(t *testing.T) {
		cargo, err := exec.LookPath("cargo")
		if err != nil {
			t.Skip("no cargo")
		}
		file, err := filepath.Abs("testdata/mistakes/mistakes.rs")
		require.NoError(t, err)
		sdk, err := filepath.Abs("rust")
		require.NoError(t, err)
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "Cargo.toml"), []byte(`[package]
name = "mistakes"
version = "0.1.0"
edition = "2024"

[[bin]]
name = "mistakes"
path = `+strconv.Quote(file)+`

[dependencies]
vela-definitions = { path = `+strconv.Quote(sdk)+` }
`), 0o600))
		cmd := exec.Command(cargo, "build", "-q", "--message-format=short", "--manifest-path", filepath.Join(dir, "Cargo.toml"))
		cmd.Env = append(os.Environ(), "CARGO_TARGET_DIR="+filepath.Join(dir, "target"))
		out, err := cmd.CombinedOutput()
		require.Error(t, err, "the mistakes compiled")
		require.Equal(t, markedLines(t, file), errorLines(string(out), file), string(out))
	})
}
