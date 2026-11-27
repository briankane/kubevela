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
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ktypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/utils/common"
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

// NewDefinitionDecompileCommand writes a definition as SDK code: an SDK's
// document, a Definition in a file, or a Definition in the cluster.
func NewDefinitionDecompileCommand(c common.Args) *cobra.Command {
	var lang string
	cmd := &cobra.Command{
		Use:   "decompile DOCUMENT.json|DEFINITION.yaml|NAME",
		Short: "Write a definition as SDK code.",
		Long: "Write a definition as code for the Go, TypeScript, Python, Kotlin or Rust SDK: a document as any SDK publishes it, " +
			"a Definition in a YAML or JSON file, or, given a name that is not a file, the Definition of that name in the cluster. " +
			"The code publishes the same definition again. A document carries no comments other than field docs, nor the names of loop variables, so those do not come back from one. " +
			"CUE no SDK says in its own terms is written through the SDK's raw escape, and each such part is named on stderr.",
		Example: "> vela def decompile scaler.json --lang go\n" +
			"> vela def decompile scaler-definition.yaml --lang python\n" +
			"> vela def decompile scaler -n vela-system --lang typescript > scaler.ts",
		Args: cobra.ExactArgs(1),
		Annotations: map[string]string{
			types.TagCommandType: types.TypeDefManagement,
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			pick, ok := decompileLangs[strings.ToLower(lang)]
			if !ok {
				return fmt.Errorf("--lang %q: one of go, typescript, python, kotlin, rust", lang)
			}
			namespace, err := cmd.Flags().GetString(Namespace)
			if err != nil {
				return err
			}
			bindings, err := packageBindings()
			if err != nil {
				return err
			}
			code, err := decompile(cmd.Context(), c, args[0], namespace, bindings)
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
	cmd.Flags().StringP(Namespace, "n", types.DefaultKubeVelaNS, "the namespace of a Definition read from the cluster")
	return cmd
}

// decompile reads arg as a file holding a document or a Definition, or as
// the name of a Definition in namespace, and decompiles it.
func decompile(ctx context.Context, c common.Args, arg, namespace string, bindings structured.Bindings) (*structured.SDKCode, error) {
	bs, err := os.ReadFile(arg)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist) && !strings.ContainsAny(arg, `/\`) && filepath.Ext(arg) == "":
		cli, err := c.GetClient()
		if err != nil {
			return nil, err
		}
		d := &v2alpha1.Definition{}
		if err := cli.Get(ctx, ktypes.NamespacedName{Namespace: namespace, Name: arg}, d); err != nil {
			return nil, err
		}
		return structured.DecompileDefinition(&d.Spec, bindings)
	default:
		return nil, err
	}
	var obj metav1.TypeMeta
	if yaml.Unmarshal(bs, &obj) == nil && obj.Kind == v2alpha1.DefinitionKind {
		d := &v2alpha1.Definition{}
		if err := yaml.Unmarshal(bs, d); err != nil {
			return nil, err
		}
		return structured.DecompileDefinition(&d.Spec, bindings)
	}
	return structured.Decompile(bs, bindings)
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
