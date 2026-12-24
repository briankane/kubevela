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
	"maps"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/spf13/cobra"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/apptemplate/registry"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func newTemplateListCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var from, project string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the templates published to the hub, or those in a registry.",
		Long: "List the templates published to the hub, which are the ones that can be installed, or with --registry those a registry " +
			"holds. GHCR, Docker Hub and ECR cannot list what they hold. With --project it lists what that project may install, as it does " +
			"for the project you are working in when the hub's templates are not open to you.",
		Example: `  vela template list
  vela template list --project payments/api
  vela template list --registry catalog`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if from != "" && project != "" {
				return errors.New("a project installs templates from the hub: give --registry or --project, not both")
			}
			if from != "" {
				return listRegistryTemplates(cmd.Context(), f.Client(), from, streams)
			}
			ns, err := templateProject(cmd.Context(), f.Client(), project)
			if err != nil {
				return err
			}
			var may mayInstall
			if ns != "" {
				may = projectMayInstall(f.Client(), ns)
			}
			err = listHubTemplates(cmd.Context(), f.Client(), may, streams)
			if !kerrors.IsForbidden(err) {
				return err
			}
			return listInstallableTemplates(cmd.Context(), f, ns, err, streams)
		},
	}
	cmd.Flags().StringVar(&from, "registry", "", "List the templates in this registry instead of the hub's.")
	cmd.Flags().StringVar(&project, "project", "", "List only what this project may install: <tenant>/<project>, or its namespace.")
	return cmd
}

// templateProject is the namespace of the project a command names, or empty for none.
func templateProject(ctx context.Context, cli client.Client, project string) (string, error) {
	if project == "" {
		return "", nil
	}
	return projectNamespace(ctx, cli, project)
}

// mayInstall says whether a template may be installed. Nil is any of them.
type mayInstall func(ctx context.Context, template string) (bool, error)

func projectMayInstall(cli client.Client, project string) mayInstall {
	return func(ctx context.Context, template string) (bool, error) {
		req, err := (&subjectFlags{project: project}).request(ctx, cli, access.VerbUse,
			"applicationtemplates/"+access.QualifiedName(oam.SystemDefinitionNamespace, template))
		if err != nil {
			return false, err
		}
		ok, _, err := decide(ctx, cli, req)
		if err != nil {
			return false, fmt.Errorf("asking what project %s may install: %w", project, err)
		}
		return ok, nil
	}
}

func listRegistryTemplates(ctx context.Context, cli client.Client, from string, streams util.IOStreams) error {
	listed, err := registry.List(ctx, crate.NewStore(cli), from)
	if err != nil {
		return err
	}
	if len(listed) == 0 {
		streams.Infof("Registry %s has no templates\n", from)
		return nil
	}
	table := newUITable()
	table.AddRow("NAME", "VERSION", "OTHER VERSIONS")
	for _, t := range listed {
		newest, others := splitVersions(t.Versions)
		table.AddRow(tl(t.Name), tl(newest), tl(others))
	}
	streams.Info(table.String())
	return nil
}

func listHubTemplates(ctx context.Context, cli client.Client, may mayInstall, streams util.IOStreams) error {
	revs, templates := &v1alpha1.ApplicationTemplateRevisionList{}, &v1alpha1.ApplicationTemplateList{}
	if err := listTemplateObjects(ctx, cli, revs); err != nil {
		return err
	}
	if err := listTemplateObjects(ctx, cli, templates); err != nil {
		return err
	}
	allowed := map[string]bool{}
	if may != nil {
		for _, rev := range revs.Items {
			allowed[rev.Labels[oam.LabelTemplateName]] = false
		}
		for _, t := range templates.Items {
			allowed[t.Name] = false
		}
		for name := range allowed {
			ok, err := may(ctx, name)
			if err != nil {
				return err
			}
			allowed[name] = ok
		}
	}
	published := map[string]map[string]*v1alpha1.ApplicationTemplateRevision{}
	for i := range revs.Items {
		rev := &revs.Items[i]
		name := rev.Labels[oam.LabelTemplateName]
		if may != nil && !allowed[name] {
			continue
		}
		if published[name] == nil {
			published[name] = map[string]*v1alpha1.ApplicationTemplateRevision{}
		}
		published[name][rev.Spec.Version] = rev
	}
	switch {
	case len(published) == 0 && may != nil:
		streams.Info(noneToInstall)
	case len(published) == 0:
		streams.Info("No templates are published to this hub")
	default:
		rows := make([]templateListRow, 0, len(published))
		for _, name := range slices.Sorted(maps.Keys(published)) {
			versions := registry.NewestFirst(slices.Collect(maps.Keys(published[name])))
			newest, _ := registry.Newest(versions)
			t := published[name][newest].Spec.Template
			rows = append(rows, templateListRow{name, versions, t.Category, t.Description})
		}
		printTemplates(rows, streams)
	}
	for _, t := range templates.Items {
		if why := notPublished(&t); why != "" && (may == nil || allowed[t.Name]) {
			streams.Infof("\n%s %s is not published: %s\n", tl(t.Name), tl(t.Annotations[v1alpha1.AnnotationTemplateVersion]), tl(why))
		}
	}
	return nil
}

const noneToInstall = "The project may install no template on this hub"

// listInstallableTemplates lists what the project in ns may install, for someone refused the hub's templates.
func listInstallableTemplates(ctx context.Context, f velacmd.Factory, ns string, refused error, streams util.IOStreams) error {
	found, _, ns, err := installableTemplates(ctx, f, ns, refused)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		streams.Info(noneToInstall)
		return nil
	}
	rows := make([]templateListRow, len(found))
	for i, t := range found {
		rows[i] = templateListRow{t.Spec.Name, t.Spec.Versions, t.Spec.Category, t.Spec.Description}
	}
	streams.Infof("What can be installed in namespace %s\n\n", ns)
	printTemplates(rows, streams)
	return nil
}

type templateListRow struct {
	name                  string
	versions              []string
	category, description string
}

func printTemplates(rows []templateListRow, streams util.IOStreams) {
	table := newUITable()
	table.AddRow("NAME", "VERSION", "OTHER VERSIONS", "CATEGORY", "DESCRIPTION")
	for _, r := range rows {
		newest, others := splitVersions(r.versions)
		table.AddRow(tl(r.name), newest, others, tl(r.category), tl(r.description))
	}
	streams.Info(table.String())
}

func listTemplateObjects(ctx context.Context, cli client.Client, list client.ObjectList, opts ...client.ListOption) error {
	err := cli.List(ctx, list, append(opts, client.InNamespace(oam.SystemDefinitionNamespace))...)
	if meta.IsNoMatchError(err) {
		return errNoTemplates
	}
	return err
}

// notPublished is why the hub did not publish a template as it is now, or empty.
func notPublished(t *v1alpha1.ApplicationTemplate) string {
	if c := meta.FindStatusCondition(t.Status.Conditions, "Published"); c != nil && c.Status == "False" {
		return c.Message
	}
	return ""
}

// splitVersions is the version to show of versions, newest first, and a few of the others.
func splitVersions(versions []string) (newest, others string) {
	const shown = 3
	newest, _ = registry.Newest(versions)
	rest := slices.DeleteFunc(slices.Clone(versions), func(v string) bool { return v == newest })
	others = strings.Join(rest[:min(len(rest), shown)], ", ")
	if len(rest) > shown {
		others += fmt.Sprintf(" and %d more", len(rest)-shown)
	}
	return newest, others
}

func newTemplateShowCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var version, project string
	cmd := &cobra.Command{
		Use:   "show <name | registry/name | ./folder>",
		Short: "Show a template: what it needs, its parameters and its readme.",
		Example: `  vela template show redis
  vela template show redis --project payments-api
  vela template show catalog/redis --version 1.2.0
  vela template show ./redis`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if project != "" && strings.Contains(args[0], "/") {
				return errors.New("a project installs templates from the hub: give --project with one of those, by its bare name")
			}
			ns, err := templateProject(cmd.Context(), f.Client(), project)
			if err != nil {
				return err
			}
			s, err := findTemplate(cmd.Context(), f, ns, args[0], version)
			if err != nil {
				return err
			}
			s.print(cmd.Context(), streams)
			return nil
		},
	}
	cmd.Flags().StringVar(&version, "version", "", "The version to show. Empty means the newest release.")
	cmd.Flags().StringVar(&project, "project", "", "The project to read it as, when the hub's templates are not open to you: <tenant>/<project>, or its namespace.")
	return cmd
}

// shownTemplate is one version of a template, wherever it is.
type shownTemplate struct {
	name, version, from string
	versions            []string
	spec                v1alpha1.ApplicationTemplateSpec
	pinned              []v1alpha1.PinnedDefinition
	// parameters is the schema the hub gives where the code is not to be read, or nil to read it from spec.
	parameters func(context.Context) (*openapi3.Schema, error)
}

// findTemplate reads a template from the hub by its bare name, and otherwise from a registry or a folder. Someone the hub's
// templates are not open to is told of it as the project in ns is.
func findTemplate(ctx context.Context, f velacmd.Factory, ns, ref, version string) (*shownTemplate, error) {
	if strings.Contains(ref, "/") {
		t, from, err := templateSource{client: f.Client}.load(ctx, ref, version)
		if err != nil {
			return nil, err
		}
		s := &shownTemplate{name: t.Name, version: t.Annotations[v1alpha1.AnnotationTemplateVersion], from: from, spec: t.Spec}
		if reg, ok := strings.CutPrefix(from, fromRegistry); ok {
			s.versions, err = registry.Versions(ctx, crate.NewStore(f.Client()), reg, t.Name)
		}
		return s, err
	}
	cli, revs := f.Client(), &v1alpha1.ApplicationTemplateRevisionList{}
	if err := listTemplateObjects(ctx, cli, revs, client.MatchingLabels{oam.LabelTemplateName: ref}); err != nil {
		if kerrors.IsForbidden(err) {
			return installableTemplate(ctx, f, ns, ref, version, err)
		}
		return nil, err
	}
	byVersion := map[string]*v1alpha1.ApplicationTemplateRevision{}
	for i := range revs.Items {
		byVersion[revs.Items[i].Spec.Version] = &revs.Items[i]
	}
	if len(byVersion) == 0 {
		t := &v1alpha1.ApplicationTemplate{}
		if err := cli.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: ref}, t); err == nil && notPublished(t) != "" {
			return nil, fmt.Errorf("template %s is not published: %s", ref, notPublished(t))
		}
		return nil, fmt.Errorf("no template %s is published to this hub: see vela template list, or name one in a registry as registry/%s, or a folder as ./%s", ref, ref, ref)
	}
	versions := registry.NewestFirst(slices.Collect(maps.Keys(byVersion)))
	if version == "" {
		version, _ = registry.Newest(versions)
	}
	rev := byVersion[version]
	if rev == nil {
		return nil, fmt.Errorf("version %s of template %s is not published to this hub, which has %s", version, ref, strings.Join(versions, ", "))
	}
	return &shownTemplate{name: ref, version: version, from: "the hub", versions: versions, spec: rev.Spec.Template, pinned: rev.Spec.Definitions}, nil
}

func (s *shownTemplate) print(ctx context.Context, streams util.IOStreams) {
	title := s.spec.Title
	if title == "" {
		title = s.name
	}
	streams.Infof("%s: %s %s from %s\n", tl(title), tl(s.name), tl(s.version), tl(s.from))
	if s.spec.Description != "" {
		streams.Infof("%s\n", tb(s.spec.Description))
	}
	streams.Info()
	facts := newUITable()
	add := func(name string, values []string) {
		if len(values) > 0 && values[0] != "" {
			facts.AddRow(name, tl(strings.Join(values, ", ")))
		}
	}
	add("Category:", []string{s.spec.Category})
	add("Tags:", s.spec.Tags)
	add("Versions:", s.versions)
	var needs, uses []string
	if s.spec.Requires.Vela != "" {
		needs = append(needs, "KubeVela "+s.spec.Requires.Vela)
	}
	for _, a := range s.spec.Requires.Addons {
		needs = append(needs, strings.TrimSpace("addon "+a.Name+" "+a.Version))
	}
	for _, d := range s.spec.Requires.Definitions {
		needs = append(needs, strings.TrimSpace(string(d.Kind)+" "+d.Name+" "+d.Version))
	}
	for _, d := range s.pinned {
		uses = append(uses, string(d.Kind)+" "+d.Type)
	}
	add("Needs:", needs)
	add("Uses here:", uses)
	if len(facts.Rows) > 0 {
		streams.Info(facts.String())
	}

	streams.Info("\nParameters")
	params, err := s.listParameters(ctx)
	switch {
	case err != nil:
		streams.Infof("  could not be read: %s\n", tb(err.Error()))
	case len(params) == 0:
		streams.Info("  none")
	default:
		table := newUITable()
		table.AddRow("  NAME", "TYPE", "DEFAULT", "DESCRIPTION")
		for _, p := range params {
			table.AddRow("  "+tl(p.name), tl(p.typ), tl(p.byDefault), tl(p.description))
		}
		streams.Info(table.String())
	}
	if readme := strings.TrimSpace(s.spec.Files["README.md"]); readme != "" {
		streams.Infof("\nReadme\n\n%s\n", tb(readme))
	}
}

type templateParameter struct{ name, typ, byDefault, description string }

func (s *shownTemplate) listParameters(ctx context.Context) ([]templateParameter, error) {
	read := s.parameters
	if read == nil {
		read = func(ctx context.Context) (*openapi3.Schema, error) {
			src, err := apptemplate.Source(s.spec.Files)
			if err != nil {
				return nil, err
			}
			schemas, err := schema.GenerateParameterSchemas(ctx, src)
			if err != nil {
				return nil, err
			}
			return schemas.OpenAPI, nil
		}
	}
	of, err := read(ctx)
	if err != nil {
		return nil, err
	}
	var params []templateParameter
	flattenParameters(of, "", &params)
	return params, nil
}

// flattenParameters appends s's fields to params, a nested one named by its path.
func flattenParameters(s *openapi3.Schema, prefix string, params *[]templateParameter) {
	if s == nil {
		return
	}
	for _, name := range slices.Sorted(maps.Keys(s.Properties)) {
		p := s.Properties[name].Value
		if p == nil {
			continue
		}
		param := templateParameter{name: prefix + name, description: p.Description}
		if p.Type != nil {
			param.typ = strings.Join(p.Type.Slice(), " | ")
		}
		if len(p.Enum) > 0 {
			options := make([]string, len(p.Enum))
			for i, o := range p.Enum {
				options[i] = fmt.Sprint(o)
			}
			param.typ = strings.Join(options, " | ")
		}
		switch {
		case p.Default != nil:
			param.byDefault = fmt.Sprint(p.Default)
		// A group says it through the fields in it.
		case slices.Contains(s.Required, name) && len(p.Properties) == 0:
			param.byDefault = "(required)"
		}
		nested, path := p, prefix+name+"."
		if p.Items != nil && p.Items.Value != nil {
			nested, path = p.Items.Value, prefix+name+"[]."
			if nested.Type != nil {
				param.typ = "list of " + strings.Join(nested.Type.Slice(), " | ")
			}
		}
		*params = append(*params, param)
		flattenParameters(nested, path, params)
	}
}
