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

package crates_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/crate"
	craterender "github.com/oam-dev/kubevela/pkg/crate/service"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

func TestMain(m *testing.M) {
	cuex.EnableExternalPackageForDefaultCompiler = false
	os.Exit(m.Run())
}

const acmeWeb = "acme-web"

// bindings are the crate's naming package as each language binds it, by file.
func bindings(t *testing.T) map[string]string {
	src, err := os.ReadFile(filepath.Join(acmeWeb, "naming.cue"))
	require.NoError(t, err)
	out := map[string]string{}
	for lang, file := range map[string]string{
		"go": "go/naming/naming_gen.go", "ts": "ts/naming.ts", "py": "py/naming.py",
		"kt": "kt/Naming.kt", "rs": "rs/src/naming.rs",
	} {
		code, err := structured.GeneratePackageSDK(lang, crate.PackagePath(acmeWeb, "v1", "naming"), string(src),
			structured.PackageSDK{GoPackage: "naming", KtPackage: "acme.naming", TSImport: "../../../ts"})
		require.NoError(t, err, lang)
		out[filepath.Join(acmeWeb, file)] = code
	}
	return out
}

// The naming package's bindings in every language are generated from its
// CUE; UPDATE=1 writes them, and otherwise what is committed must be current.
func TestCrateBindings(t *testing.T) {
	for path, want := range bindings(t) {
		if os.Getenv("UPDATE") != "" {
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
			require.NoError(t, os.WriteFile(path, []byte(want), 0o600))
			continue
		}
		got, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Equal(t, want, string(got), "%s is stale: run with UPDATE=1", path)
	}
}

// run is a command's output, run in the crate's directory.
func run(t *testing.T, env []string, name string, args ...string) []byte {
	cmd := exec.Command(name, args...)
	cmd.Dir = acmeWeb
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	require.NoError(t, err, "%s %v: %s", name, args, stderr.String())
	return out
}

// goDocument is the crate written with the Go SDK: its document, and with
// addon its addon's.
func goDocument(t *testing.T, addon bool) []byte {
	args := []string{"run", "./go"}
	if addon {
		args = append(args, "-addon")
	}
	return run(t, nil, "go", args...)
}

// The crate in Go reads as a crate: every member checked, the package its
// definitions import available as it will be on the cluster.
func TestGoCrate(t *testing.T) {
	c, err := crate.ReadDocument(goDocument(t, false))
	require.NoError(t, err)
	require.Equal(t, "acme-web", c.Name)
	require.Equal(t, []string{"v1", "v2"}, sortedLines(c))
	require.NotNil(t, c.Install)
	require.Len(t, c.Bootstrap, 2, "the install component and v2's condition")
	require.Equal(t, crate.ConditionSourceName("acme-web", "v2"), c.Lines["v2"].Condition)
	require.Len(t, c.Lines["v1"].Definitions, 2)
	require.Len(t, c.Lines["v1"].Auxiliary, 2, "the package and the info ConfigMap")

	app, err := craterender.RenderApplicationWith(c, "vela-system", nil, craterender.RenderOptions{Install: map[string]any{"team": "payments"}})
	require.NoError(t, err)
	bs, err := json.MarshalIndent(app, "", "  ")
	require.NoError(t, err)
	if d := os.Getenv("DUMP"); d != "" {
		require.NoError(t, os.WriteFile(filepath.Join(d, "app.json"), bs, 0o600))
	}
	s := string(bs)
	for _, want := range []string{
		`"name": "acme-web-v1-web-service"`, `"name": "acme-web-v1-scaler"`, `"name": "acme-web-v2-web-service"`,
		`"path": "acme-web/v1/naming"`, `"type": "acme-web-install"`, `"team": "payments"`,
		`"type": "crate-line"`, `"type": "acme-web-v2-enabled"`, `"type": "crate-line-installed"`,
		`"enabled": "$(source.v2-enabled.enabled)"`,
	} {
		require.Contains(t, s, want)
	}
}

func sortedLines(c *crate.Crate) []string {
	var out []string
	for _, v := range []string{"v1", "v2", "v3"} {
		if _, ok := c.Lines[v]; ok {
			out = append(out, v)
		}
	}
	return out
}
