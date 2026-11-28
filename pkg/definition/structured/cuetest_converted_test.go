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

package structured_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/cuetest"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// convertedOutcomes are the cases whose outcome converting their definitions
// changes, by directory and case, with why.
var convertedOutcomes = map[string]string{
	// The converted definition is upgraded CUE, which needs no upgrader.
	"upgrade/legacy_test.cue: appends extra args":             "passes",
	"upgrade-known/known_test.cue: known upgrader dependency": "passes as written: remove @upgrade",
	"upgrade-marked/marked_test.cue: needs the upgrader":      "passes as written: remove @upgrade",
	// A loop over an unset parameter leaves out the outputs it would have
	// made, so the context is readable.
	"traits/traits_test.cue: asking about an unreadable context fails": "passes",
	// The same failure, at the path the converted status program has.
	"defs/web_test.cue: status errors before any status exists": "_def.status._health.isHealth: undefined field: readyReplicas",
}

// The test runner's own suites, run against their legacy definitions
// converted, end as they do against the originals.
func TestCuetestSuitesConverted(t *testing.T) {
	root := "../cuetest/testdata"
	tmp := t.TempDir()
	converted := map[string]bool{}
	require.NoError(t, filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		dst := filepath.Join(tmp, rel)
		if info.IsDir() {
			return os.MkdirAll(dst, 0o755)
		}
		bs, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if strings.HasSuffix(p, ".cue") && !strings.HasSuffix(p, "_test.cue") && defType.Match(bs) && strings.Contains(string(bs), "template:") {
			c, err := structured.FromLegacy(string(bs))
			require.NoError(t, err, rel)
			bs, converted[filepath.Dir(rel)] = []byte(c), true
		}
		return os.WriteFile(dst, bs, 0o600)
	}))
	compared := 0
	for dir := range converted {
		if tests, _ := filepath.Glob(filepath.Join(root, dir, "*_test.cue")); len(tests) == 0 {
			continue
		}
		want, got := suiteOutcomes(t, filepath.Join(root, dir)), suiteOutcomes(t, filepath.Join(tmp, dir))
		for name, w := range want {
			key := filepath.ToSlash(filepath.Join(dir, name))
			if why, ok := convertedOutcomes[key]; ok {
				require.Contains(t, got[name], why, key)
				continue
			}
			require.Equal(t, w, got[name], key)
			compared++
		}
	}
	require.Greater(t, compared, 50, "cases compared")
}

// suiteOutcomes are each case of the suites in dir, by file and name: pass,
// pending, or its failures.
func suiteOutcomes(t *testing.T, dir string) map[string]string {
	suites, err := cuetest.Load(dir)
	require.NoError(t, err, dir)
	out := map[string]string{}
	for _, s := range suites {
		require.NoError(t, s.Err, s.File)
		var run []*cuetest.Case
		for _, c := range s.Cases {
			if c.Pending {
				out[filepath.Base(s.File)+": "+c.Name] = "pending"
				continue
			}
			run = append(run, c)
		}
		for i, o := range s.Evaluate(run, cuetest.RunOptions{}) {
			r := "passes"
			if len(o.Failures) > 0 {
				r = fmt.Sprint(o.Failures)
			}
			out[filepath.Base(s.File)+": "+run[i].Name] = r
		}
	}
	return out
}
