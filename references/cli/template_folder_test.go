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
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/cmd/ui"
)

func TestTemplateInitWritesOneThatWorks(t *testing.T) {
	f := as(twoTemplates())
	dir := filepath.Join(t.TempDir(), "shop")
	out, said, err := runTemplate(t, f, "init", dir)
	require.NoError(t, err)
	require.Empty(t, out)
	require.Contains(t, said, "Wrote template shop")

	_, said, err = runTemplate(t, f, "lint", dir)
	require.NoError(t, err)
	require.Contains(t, said, "shop 0.1.0 is ready to publish")
	require.NotContains(t, said, "not rendered")
	require.NotContains(t, said, "README")

	out, _, err = runTemplate(t, f, "test", dir)
	require.NoError(t, err, out)
	require.Contains(t, out, "3 passed, 0 failed")

	_, _, err = runTemplate(t, f, "init", dir)
	require.ErrorContains(t, err, "has files in it")
	_, _, err = runTemplate(t, f, "init", filepath.Join(t.TempDir(), "My Shop"))
	require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
	_, _, err = runTemplate(t, f, "init", filepath.Join(t.TempDir(), "My Shop"), "--name", "shop")
	require.NoError(t, err)
}

func TestTemplateTest(t *testing.T) {
	f := as(twoTemplates())
	dir := filepath.Join(t.TempDir(), "shop")
	require.NoError(t, initTemplate(dir, "shop"))
	broken := []byte("import \"vela/test\"\n\"wrong\": test.#TemplateRender & {expect: components: test: type: \"worker\"}\n")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "more_test.cue"), broken, 0o600))

	out, _, err := runTemplate(t, f, "test", dir)
	require.Equal(t, ui.CodeFailed, ui.ExitCode(err))
	require.Contains(t, out, "shop / wrong")
	require.Contains(t, out, "3 passed, 1 failed")

	out, _, err = runTemplate(t, f, "test", dir, "-o", "json")
	require.Error(t, err)
	var results []defTestResult
	require.NoError(t, json.Unmarshal([]byte(out), &results))
	require.Len(t, results, 4)

	out, _, err = runTemplate(t, f, "test", dir, "--focus", "copies", "-v")
	require.NoError(t, err)
	require.Contains(t, out, "1 passed, 0 failed, 3 skipped")

	_, _, err = runTemplate(t, f, "test", t.TempDir())
	require.ErrorContains(t, err, "is not a template's folder")

	_, said, err := runTemplate(t, f, "publish", dir, "--timeout", "1s")
	require.ErrorContains(t, err, "1 of 4 definition tests failed", "one that fails its tests is not published")
	require.Contains(t, said, "shop / wrong")
	_, said, err = runTemplate(t, f, "push", dir, "somewhere")
	require.ErrorContains(t, err, "tests failed")
	require.Contains(t, said, "shop / wrong")
}
