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
	"sort"
	"strings"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ktypes "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	pkgdef "github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/filters"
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
		Use:   "decompile DOCUMENT.json|DEFINITION.yaml|DEFINITION.cue|NAME",
		Short: "Write a definition as SDK code.",
		Long: "Write a definition as code for the Go, TypeScript, Python, Kotlin or Rust SDK: a document as any SDK publishes it, " +
			"a Definition in a YAML or JSON file, a definition in CUE, or, given a name that is not a file, the Definition of that name in the cluster. " +
			"An X-Definition of the earlier kinds (ComponentDefinition, TraitDefinition, PolicyDefinition, WorkflowStepDefinition), in CUE, in YAML or in the cluster, " +
			"is converted to the Definition form first; one whose parameter is not a set of named parameters, such as a list or a map of any names, does not convert yet. " +
			"The code publishes the same definition again. A document carries no comments other than field docs, nor the names of loop variables, so those do not come back from one. " +
			"CUE no SDK says in its own terms is written through the SDK's raw escape, and each such part is named on stderr.",
		Example: "> vela def decompile scaler.json --lang go\n" +
			"> vela def decompile scaler-definition.yaml --lang python\n" +
			"> vela def decompile webservice.cue --lang kotlin\n" +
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

// decompile reads arg as a file holding a document, a Definition, an
// X-Definition or a definition in CUE, or as the name of a Definition or an
// X-Definition in namespace, and decompiles it.
func decompile(ctx context.Context, c common.Args, arg, namespace string, bindings structured.Bindings) (*structured.SDKCode, error) {
	bs, err := os.ReadFile(arg)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist) && !strings.ContainsAny(arg, `/\`) && filepath.Ext(arg) == "":
		return decompileFromCluster(ctx, c, arg, namespace, bindings)
	default:
		return nil, err
	}
	if filepath.Ext(arg) == ".cue" {
		return structured.DecompileCUE(string(bs), bindings)
	}
	var obj metav1.TypeMeta
	if yaml.Unmarshal(bs, &obj) == nil {
		switch {
		case obj.Kind == v2alpha1.DefinitionKind:
			d := &v2alpha1.Definition{}
			if err := yaml.Unmarshal(bs, d); err != nil {
				return nil, err
			}
			return structured.DecompileDefinition(&d.Spec, bindings)
		case legacyKinds[obj.Kind]:
			d := &pkgdef.Definition{}
			if err := d.FromYAML(bs); err != nil {
				return nil, err
			}
			return decompileLegacyObject(d, bindings)
		}
	}
	return structured.Decompile(bs, bindings)
}

// legacyKinds are the X-Definition kinds before Definition.
var legacyKinds = func() map[string]bool {
	kinds := map[string]bool{}
	for _, k := range pkgdef.DefinitionTypeToKind {
		kinds[k] = true
	}
	return kinds
}()

// decompileFromCluster decompiles the Definition named name in namespace,
// or, with none, the one X-Definition of that name there.
func decompileFromCluster(ctx context.Context, c common.Args, name, namespace string, bindings structured.Bindings) (*structured.SDKCode, error) {
	cli, err := c.GetClient()
	if err != nil {
		return nil, err
	}
	d := &v2alpha1.Definition{}
	err = cli.Get(ctx, ktypes.NamespacedName{Namespace: namespace, Name: name}, d)
	switch {
	case err == nil:
		return structured.DecompileDefinition(&d.Spec, bindings)
	case !apierrors.IsNotFound(err) && !meta.IsNoMatchError(err):
		return nil, err
	}
	found, err := pkgdef.SearchDefinition(cli, "", namespace, filters.ByName(name))
	if err != nil {
		return nil, err
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("no Definition or X-Definition named %s in namespace %s", name, namespace)
	case 1:
		return decompileLegacyObject(&pkgdef.Definition{Unstructured: found[0]}, bindings)
	}
	var kinds []string
	for _, f := range found {
		kinds = append(kinds, f.GetKind())
	}
	sort.Strings(kinds)
	return nil, fmt.Errorf("%d X-Definitions named %s in namespace %s (%s): export the one wanted with vela def get and decompile the file", len(found), name, namespace, strings.Join(kinds, ", "))
}

// decompileLegacyObject decompiles an X-Definition by way of its CUE.
func decompileLegacyObject(d *pkgdef.Definition, bindings structured.Bindings) (*structured.SDKCode, error) {
	src, err := d.ToCUEString()
	if err != nil {
		return nil, err
	}
	return structured.DecompileLegacy(src, bindings)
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
