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
	"fmt"
	"os"
	"strings"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/spf13/cobra"

	"github.com/oam-dev/kubevela/apis/types"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// decompileLangs are the SDKs a document decompiles to, by --lang.
var decompileLangs = map[string]func(*structured.SDKCode) string{
	"go":         func(c *structured.SDKCode) string { return c.Go },
	"typescript": func(c *structured.SDKCode) string { return c.TS },
	"python":     func(c *structured.SDKCode) string { return c.Python },
	"kotlin":     func(c *structured.SDKCode) string { return c.Kotlin },
	"rust":       func(c *structured.SDKCode) string { return c.Rust },
}

// NewDefinitionDecompileCommand writes a definition document as SDK code.
func NewDefinitionDecompileCommand() *cobra.Command {
	var lang string
	cmd := &cobra.Command{
		Use:   "decompile DOCUMENT.json",
		Short: "Write a definition document as SDK code.",
		Long: "Write a definition document, as any SDK publishes it, as code for the Go, TypeScript, Python, Kotlin or Rust SDK. " +
			"The code publishes the same definition again; comments other than field docs, and the names of loop variables, are not in the document and do not come back. " +
			"CUE no SDK says in its own terms is written through the SDK's raw escape, and each such part is named on stderr.",
		Example: "> vela def decompile scaler.json --lang go\n" +
			"> vela def decompile scaler.json --lang typescript > scaler.ts",
		Args: cobra.ExactArgs(1),
		Annotations: map[string]string{
			types.TagCommandType: types.TypeDefManagement,
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			pick, ok := decompileLangs[strings.ToLower(lang)]
			if !ok {
				return fmt.Errorf("--lang %q: one of go, typescript, python, kotlin, rust", lang)
			}
			doc, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			bindings, err := packageBindings()
			if err != nil {
				return err
			}
			code, err := structured.Decompile(doc, bindings)
			if err != nil {
				return fmt.Errorf("decompile %s: %w", args[0], err)
			}
			if _, err := fmt.Fprint(cmd.OutOrStdout(), pick(code)); err != nil {
				return err
			}
			// Raw CUE is the SDK saying what it has no terms for: name each part,
			// so it is seen rather than found later in the code.
			if len(code.Raw) > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(), "%s: %d part(s) written as raw CUE, which no SDK says in its own terms:\n", code.Name, len(code.Raw))
				for _, r := range code.Raw {
					fmt.Fprintf(cmd.ErrOrStderr(), "  %s\n", firstLineOf(r))
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&lang, FlagLang, "go", "the SDK to write: go, typescript, python, kotlin or rust")
	return cmd
}

func firstLineOf(s string) string {
	first, _, _ := strings.Cut(s, "\n")
	return first
}

// packageBindings are the built-in packages' functions, so a document's
// calls decompile to each SDK's typed calls.
func packageBindings() (structured.Bindings, error) {
	sets := map[string]map[string]string{}
	for set, pkgs := range map[string][]cuexruntime.Package{
		"workflow": providers.WorkflowPackages(), "workload": velacuex.WorkloadPackages(), "source": velacuex.SourcePackages(),
	} {
		sets[set] = map[string]string{}
		for _, p := range pkgs {
			sets[set][p.GetPath()] = strings.Join(p.GetTemplates(), "\n")
		}
	}
	return structured.NewBindings(sets)
}
