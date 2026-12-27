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
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/apptemplate/registry"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// templateInstalled is an Application made from a template.
type templateInstalled struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	Template  string `json:"template"`
	Version   string `json:"version"`
	// Newest is the template's newest release, where the hub says.
	Newest string `json:"newest,omitempty"`
	// Outdated is that Newest is newer than Version.
	Outdated bool   `json:"outdated"`
	Status   string `json:"status,omitempty"`
}

func newTemplateInstallsCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var project, format string
	var everywhere, outdated bool
	cmd := &cobra.Command{
		Use:   "installs [template]",
		Short: "List the Applications made from templates, and which have a newer version to move to.",
		Long: "List the Applications made from templates, or from one template, in the project you are working in, the one named, or " +
			"every one. NEWER is the template's newest release where that is newer than what the Application runs.",
		Example: `  vela template installs --project payments/api
  vela template installs redis --all-projects --outdated
  vela template installs --all-projects -o json`,
		Args: templateArgs(cobra.MaximumNArgs(1)),
		RunE: templateRun(streams, &format, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			ns, of := "", ""
			if len(args) > 0 {
				of = args[0]
			}
			if everywhere {
				if project != "" || cmd.Flags().Changed("namespace") || cmd.Flags().Changed("env") {
					return ui.Usagef("--all-projects is every project: give it without --project, --namespace or --env")
				}
			} else {
				var err error
				if ns, err = commandNamespace(cmd, f, project); err != nil {
					return err
				}
			}
			found, err := templateInstalls(cmd.Context(), f, ns, of)
			if err != nil {
				return err
			}
			if outdated {
				found = slices.DeleteFunc(found, func(i templateInstalled) bool { return !i.Outdated })
			}
			none := "No Application is made from a template"
			switch {
			case outdated:
				none = "Nothing made from a template is behind"
			case of != "":
				none = "No Application is made from template " + of
			}
			if ns != "" {
				none += " in namespace " + ns
			}
			table := ui.Table{Columns: []string{"NAME", "NAMESPACE", "TEMPLATE", "VERSION", "NEWER", "STATUS"}, Empty: none}
			for _, i := range found {
				newer := ""
				if i.Outdated {
					newer = i.Newest
				}
				table.Rows = append(table.Rows, []string{i.Name, i.Namespace, i.Template, i.Version, newer, i.Status})
			}
			return u.Print(format, found, table)
		}),
	}
	cmd.Flags().StringVar(&project, "project", "", "The project to look in: <tenant>/<project>, or its namespace.")
	cmd.Flags().BoolVar(&everywhere, "all-projects", false, "Look in every namespace.")
	cmd.Flags().BoolVar(&outdated, "outdated", false, "List only what has a newer version to move to.")
	addTemplateOutputFlag(cmd, &format)
	return velacmd.NewCommandBuilder(f, cmd).WithNamespaceFlag().Build()
}

// templateInstalls are the Applications in ns, or everywhere for no ns, made from the template of, or from any for no of.
func templateInstalls(ctx context.Context, f velacmd.Factory, ns, of string) ([]templateInstalled, error) {
	apps := &v1beta1.ApplicationList{}
	switch err := f.Client().List(ctx, apps, client.InNamespace(ns)); {
	case kerrors.IsForbidden(err) && ns == "":
		return nil, ui.Exit(ui.CodeNotPermitted, "you may not list the Applications of every project: name one with --project: %w", err)
	case err != nil:
		return nil, err
	}
	out := []templateInstalled{}
	reported := map[string]string{}
	for _, app := range apps.Items {
		ref := app.Spec.Template
		if ref == nil || of != "" && ref.Name != of {
			continue
		}
		i := templateInstalled{Name: app.Name, Namespace: app.Namespace, Template: ref.Name, Version: strings.TrimPrefix(ref.Version, "v"),
			Status: string(app.Status.Phase)}
		if st := app.Status.Template; st != nil && st.Version == i.Version {
			reported[i.Namespace+"/"+i.Name] = st.Available
		}
		out = append(out, i)
	}
	if len(out) == 0 {
		return out, nil
	}
	newest, err := newestTemplates(ctx, f, ns)
	if err != nil {
		return nil, err
	}
	for n := range out {
		i := &out[n]
		// What the controller last saw is all there is to go by where the hub's templates cannot be read.
		i.Newest = cmp.Or(newest[i.Template], reported[i.Namespace+"/"+i.Name])
		i.Outdated = i.Newest != "" && i.Newest != i.Version && tenancy.Newest([]string{i.Version, i.Newest}) == i.Newest
	}
	slices.SortFunc(out, func(a, b templateInstalled) int {
		return cmp.Or(cmp.Compare(a.Namespace, b.Namespace), cmp.Compare(a.Name, b.Name))
	})
	return out, nil
}

// newestTemplates is the newest release of each template, as far as whoever asks may know: the hub's own, or what the project
// in ns may install.
func newestTemplates(ctx context.Context, f velacmd.Factory, ns string) (map[string]string, error) {
	out, versions := map[string]string{}, map[string][]string{}
	revs := &v1alpha1.ApplicationTemplateRevisionList{}
	switch err := listTemplateObjects(ctx, f.Client(), revs); {
	case kerrors.IsForbidden(err) && ns == "":
		return out, nil
	case kerrors.IsForbidden(err):
		found, _, _, err := installableTemplates(ctx, f, ns, err)
		if err != nil && !kerrors.IsForbidden(err) {
			return nil, err
		}
		for _, t := range found {
			versions[t.Spec.Name] = t.Spec.Versions
		}
	case err != nil:
		return nil, err
	}
	for _, rev := range revs.Items {
		name := rev.Labels[oam.LabelTemplateName]
		versions[name] = append(versions[name], rev.Spec.Version)
	}
	for name, all := range versions {
		out[name], _ = registry.Newest(registry.NewestFirst(all))
	}
	return out, nil
}
