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
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/sdk/ported"
)

func TestDefinitionDecompile(t *testing.T) {
	doc, err := ported.Scaler()
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "scaler.json")
	require.NoError(t, os.WriteFile(path, doc, 0o600))
	for lang, want := range map[string]string{
		"go":         `func Scaler() ([]byte, error)`,
		"typescript": `defineTrait({`,
		"python":     `print(define_trait(`,
		"kotlin":     `fun scaler(): String = defineTrait(`,
		"rust":       `pub fn scaler() -> String`,
	} {
		t.Run(lang, func(t *testing.T) {
			cmd := NewDefinitionDecompileCommand()
			var out bytes.Buffer
			cmd.SetOut(&out)
			cmd.SetArgs([]string{path, "--lang", lang})
			require.NoError(t, cmd.Execute())
			require.Contains(t, out.String(), want)
		})
	}
	t.Run("an unknown language", func(t *testing.T) {
		cmd := NewDefinitionDecompileCommand()
		cmd.SetOut(&bytes.Buffer{})
		cmd.SetErr(&bytes.Buffer{})
		cmd.SetArgs([]string{path, "--lang", "cobol"})
		require.ErrorContains(t, cmd.Execute(), "one of go, typescript")
	})
}
