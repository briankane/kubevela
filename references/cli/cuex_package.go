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
	"io"
	"sort"
	"strings"

	cuexv1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/spf13/cobra"
	"k8s.io/kubectl/pkg/util/i18n"
	"k8s.io/kubectl/pkg/util/templates"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/types"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/describe"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// packageUI is how the package commands ask and answer.
var packageUI = commandUI

func commandUI(cmd *cobra.Command) *ui.UI {
	return NewUI(util.IOStreams{In: cmd.InOrStdin(), Out: cmd.OutOrStdout(), ErrOut: cmd.ErrOrStderr()})
}

// packageCompilers are the --compiler values and the built-in UsedBy name each stands for.
var packageCompilers = map[string]string{"components": "components", "workflow": "workflow steps"}

// NewCueXPackageCommand is `vela cuex package`, also reachable as `vela package`.
func NewCueXPackageCommand(f velacmd.Factory, hidden bool) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "package",
		Aliases: []string{"pkg"},
		Short:   i18n.T("List and show the CueX packages a definition can import."),
		Long: templates.LongDesc(i18n.T(`
			List and show the CueX packages a definition can import: the Package
			resources in the cluster and the packages built into KubeVela.

			Built-in packages are the ones this vela binary was built with; a
			controller of another version may have different ones.`)),
		Hidden: hidden,
		Annotations: map[string]string{
			types.TagCommandType: types.TypeAuxiliary,
		},
	}
	cmd.AddCommand(newCueXPackageListCommand(f), newCueXPackageShowCommand(f))
	return cmd
}

type packageListOption struct {
	namespace string
	all       bool
	builtin   bool
	output    string
}

func newCueXPackageListCommand(f velacmd.Factory) *cobra.Command {
	o := &packageListOption{output: "table", builtin: true}
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   i18n.T("List the Package resources and the built-in packages."),
		Example: templates.Examples(i18n.T(`
			# Every package, in every namespace you can read, and the built-ins
			vela cuex package list

			# The Packages in team-a, without the built-ins
			vela cuex package list -n team-a --builtin=false -o json`)),
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("namespace") && o.all {
				return ui.Usagef("--namespace and --all-namespaces cannot both be set")
			}
			pkgs, err := listPackages(cmd, f.Client(), o.namespace)
			if err != nil {
				return err
			}
			out := make([]*describe.Summary, 0, len(pkgs))
			for i := range pkgs {
				out = append(out, describe.Summarize(&pkgs[i]))
			}
			if o.builtin {
				for _, b := range describe.Builtins() {
					out = append(out, b.Summary())
				}
			}
			return printPackageList(packageUI(cmd), out, o.output)
		},
	}
	cmd.Flags().StringVarP(&o.namespace, "namespace", "n", "", "list the Packages in this namespace only")
	cmd.Flags().BoolVarP(&o.all, "all-namespaces", "A", false, "list the Packages in every namespace (the default)")
	cmd.Flags().BoolVar(&o.builtin, "builtin", o.builtin, "list the packages built into KubeVela too")
	cmd.Flags().StringVarP(&o.output, "output", "o", o.output, "output format: table, json or yaml")
	return cmd
}

func listPackages(cmd *cobra.Command, c client.Client, namespace string) ([]cuexv1alpha1.Package, error) {
	var list cuexv1alpha1.PackageList
	var opts []client.ListOption
	if namespace != "" {
		opts = append(opts, client.InNamespace(namespace))
	}
	if err := c.List(cmd.Context(), &list, opts...); err != nil {
		return nil, fmt.Errorf("listing Packages: %w", err)
	}
	describe.Sort(list.Items)
	return list.Items, nil
}

func printPackageList(u *ui.UI, pkgs []*describe.Summary, format string) error {
	t := ui.Table{Columns: []string{"PATH", "PACKAGE", "FUNCTIONS", "RUNS"}, Empty: "No packages."}
	for _, p := range pkgs {
		t.Rows = append(t.Rows, []string{p.Path, packageWhere(p), fmt.Sprint(p.Functions), packageRuns(p)})
	}
	return u.Print(format, pkgs, t)
}

// packageWhere is the Package resource's namespace and name, or "built in".
func packageWhere(p *describe.Summary) string {
	if p.Builtin {
		return "built in"
	}
	return p.Namespace + "/" + p.Name
}

// packageRuns is what runs a package's functions: its provider, or what imports a built-in.
func packageRuns(p *describe.Summary) string {
	switch {
	case p.Builtin:
		return strings.Join(p.UsedBy, ", ")
	case p.Provider != nil:
		return p.Provider.Protocol + " " + p.Provider.Endpoint
	}
	return "CUE only"
}

type packageShowOption struct {
	compiler string
	files    bool
	output   string
}

func newCueXPackageShowCommand(f velacmd.Factory) *cobra.Command {
	o := &packageShowOption{output: "table"}
	cmd := &cobra.Command{
		Use:   "show <path>|<namespace>/<name>",
		Short: i18n.T("Show a package's functions, types and files."),
		Example: templates.Examples(i18n.T(`
			# A Package resource, by the path definitions import it as
			vela cuex package show ext/db/mysql

			# A Package resource, by namespace and name
			vela cuex package show vela-system/mysql

			# A built-in package as workflow steps see it
			vela cuex package show vela/kube --compiler workflow

			# With its CUE files
			vela cuex package show ext/db/mysql --files`)),
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			u := packageUI(cmd)
			if o.compiler != "" && packageCompilers[o.compiler] == "" {
				return ui.Usagef("unknown compiler %q: use components or workflow", o.compiler)
			}
			switch o.output {
			case ui.FormatTable, ui.FormatJSON, ui.FormatYAML:
			default:
				return ui.Usagef("-o %s is not one of table, json, yaml", o.output)
			}
			// A built-in package shows without a cluster; a Package resource needs one.
			pkgs, listErr := listPackages(cmd, f.Client(), "")
			builtins := describe.Builtins()
			ref, picked := "", false
			if len(args) == 1 {
				ref = args[0]
			} else {
				if listErr != nil && u.Interactive() {
					u.Notef("Only the built-in packages to pick from: %v", listErr)
				}
				var err error
				if ref, err = pickPackage(cmd, u, pkgs, builtins); err != nil {
					return err
				}
				ref, o.compiler, _ = strings.Cut(ref, " ")
				picked = true
			}
			d, err := findPackage(ref, o.compiler, pkgs, builtins)
			if listErr != nil {
				if err != nil || !d.Builtin {
					return listErr
				}
				u.Notef("Showing the built-in package only: %v", listErr)
			}
			if err != nil {
				return err
			}
			if o.output != ui.FormatTable {
				if !o.files {
					d.FileList = nil
				}
				return u.Print(o.output, d, ui.Table{})
			}
			if err := printPackageDetail(cmd.OutOrStdout(), d, o.files); err != nil {
				return err
			}
			if picked {
				args := []ui.Arg{{Value: ref}}
				if o.compiler != "" {
					args = append(args, ui.Arg{Flag: "--compiler", Value: o.compiler})
				}
				u.Repeat("vela cuex package show", args...)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&o.compiler, "compiler", "", "for a built-in package two compilers have differently: components or workflow")
	cmd.Flags().BoolVar(&o.files, "files", false, "print the package's CUE files")
	cmd.Flags().StringVarP(&o.output, "output", "o", o.output, "output format: table, json or yaml")
	return cmd
}

// pickPackage asks which package to show. A Package resource's answer is its namespace and name; a built-in's is its
// path, then a space and the compiler where two compilers have it differently.
func pickPackage(cmd *cobra.Command, u *ui.UI, pkgs []cuexv1alpha1.Package, builtins []describe.Builtin) (string, error) {
	paths := map[string]int{}
	for _, b := range builtins {
		paths[b.Package.GetPath()]++
	}
	var of []ui.Option
	for i := range pkgs {
		s := describe.Summarize(&pkgs[i])
		of = append(of, ui.Option{Value: s.Namespace + "/" + s.Name, Label: s.Path, Note: packageWhere(s) + "  " + functionCount(s.Functions)})
	}
	for _, b := range builtins {
		s := b.Summary()
		value := s.Path
		if paths[s.Path] > 1 {
			value += " " + compilerOf(b.UsedBy[0])
		}
		of = append(of, ui.Option{Value: value, Label: s.Path, Note: "built in  " + functionCount(s.Functions) + "  " + packageRuns(s)})
	}
	return u.Pick(cmd.Context(), "package", "vela cuex package show <path>|<namespace>/<name>", of)
}

func functionCount(n int) string {
	if n == 1 {
		return "1 function"
	}
	return fmt.Sprintf("%d functions", n)
}

// findPackage finds a package by the path definitions import it as, or a Package resource by namespace and name.
// A path held by more than one package is refused with the ways to name each.
func findPackage(ref, compiler string, pkgs []cuexv1alpha1.Package, builtins []describe.Builtin) (*describe.Detail, error) {
	var found []*describe.Detail
	var names []string
	for i := range pkgs {
		if pkgs[i].Spec.Path == ref {
			found = append(found, describe.Describe(&pkgs[i]))
			names = append(names, pkgs[i].Namespace+"/"+pkgs[i].Name)
		}
	}
	for _, b := range builtins {
		if b.Package.GetPath() != ref {
			continue
		}
		if compiler != "" && !containsString(b.UsedBy, packageCompilers[compiler]) {
			continue
		}
		found = append(found, b.Detail())
		names = append(names, ref+" --compiler "+compilerOf(b.UsedBy[0]))
	}
	if len(found) == 0 {
		if ns, name, ok := strings.Cut(ref, "/"); ok && !strings.Contains(name, "/") {
			for i := range pkgs {
				if pkgs[i].Namespace == ns && pkgs[i].Name == name {
					return describe.Describe(&pkgs[i]), nil
				}
			}
		}
		return nil, fmt.Errorf("no package %q: vela cuex package list shows them all", ref)
	}
	if len(found) > 1 {
		sort.Strings(names)
		return nil, ui.Usagef("%d packages have the path %q, name one:\n  vela cuex package show %s", len(found), ref,
			strings.Join(names, "\n  vela cuex package show "))
	}
	return found[0], nil
}

func compilerOf(usedBy string) string {
	for k, v := range packageCompilers {
		if v == usedBy {
			return k
		}
	}
	return usedBy
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func printPackageDetail(w io.Writer, d *describe.Detail, files bool) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s  (%s)\n", tl(d.Path), tl(packageWhere(&d.Summary)))
	fmt.Fprintf(&b, "Runs on  %s\n", tl(packageRuns(&d.Summary)))
	if d.Provider != nil && len(d.Provider.Headers) > 0 {
		fmt.Fprintf(&b, "Headers  %s\n", tl(strings.Join(d.Provider.Headers, ", ")))
	}
	if d.Issue != "" {
		fmt.Fprintf(&b, "Its files do not parse: %s\n", tb(d.Issue))
	}
	if len(d.Functions) > 0 {
		b.WriteString("\nFunctions\n")
		for _, fn := range d.Functions {
			fmt.Fprintf(&b, "  %s  %s -> %s\n", tl(fn.Name), fieldSummary(fn.Params, fn.ParamsType), fieldSummary(fn.Returns, fn.ReturnsType))
			if fn.Description != "" {
				fmt.Fprintf(&b, "    %s\n", tl(fn.Description))
			}
			fmt.Fprintf(&b, "    %s\n", strings.ReplaceAll(tb(strings.ReplaceAll(fn.Usage, "\t", "  ")), "\n", "\n    "))
		}
	}
	if len(d.Types) > 0 {
		b.WriteString("\nTypes\n")
		for _, t := range d.Types {
			fmt.Fprintf(&b, "  %s  %s\n", tl(t.Name), fieldSummary(t.Fields, t.Type))
		}
	}
	b.WriteString("\nFiles")
	for _, f := range d.FileList {
		fmt.Fprintf(&b, "  %s (%d lines)", tl(f.Name), strings.Count(strings.TrimRight(f.Content, "\n"), "\n")+1)
	}
	b.WriteString("\n")
	if files {
		for _, f := range d.FileList {
			fmt.Fprintf(&b, "\n// %s\n%s\n", tl(f.Name), tb(strings.TrimRight(f.Content, "\n")))
		}
	} else if len(d.FileList) > 0 {
		b.WriteString("--files to print them\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// fieldSummary is a field list on one line, or the type written in its place.
func fieldSummary(fields []*describe.Field, typ string) string {
	if len(fields) == 0 {
		if typ == "" {
			return "{}"
		}
		return tl(typ)
	}
	parts := make([]string, 0, len(fields))
	for _, f := range fields {
		name := f.Name
		if f.Optional {
			name += "?"
		}
		t := f.Type
		if t == "" {
			t = "{...}"
		}
		parts = append(parts, tl(name+": "+t))
	}
	return strings.Join(parts, ", ")
}
