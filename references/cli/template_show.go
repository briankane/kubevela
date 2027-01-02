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
	views "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/apptemplate/registry"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/schema"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func newTemplateListCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var from, project, format string
	var only templateFilter
	cmd := &cobra.Command{
		Use:     "list [search]",
		Aliases: []string{"ls"},
		Short:   "List the templates published to the hub, or those in a registry.",
		Long: "List the templates published to the hub, which are the ones that can be installed, or with --registry those a registry " +
			"holds. GHCR, Docker Hub and ECR cannot list what they hold. With --project it lists what that project may install, as it does " +
			"for the project you are working in when the hub's templates are not open to you. A search looks in names, titles, " +
			"descriptions and tags.",
		Example: `  vela template list
  vela template list cache --category database
  vela template list --project payments/api -o json
  vela template list --registry catalog`,
		Args: templateArgs(cobra.MaximumNArgs(1)),
		RunE: templateRun(streams, &format, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			if len(args) > 0 {
				only.search = args[0]
			}
			switch {
			case from != "" && project != "":
				return ui.Usagef("a project installs templates from the hub: give --registry or --project, not both")
			case from != "" && only.category != "":
				return ui.Usagef("a registry lists only names and versions: --category is for the hub's templates")
			case from != "":
				return listRegistryTemplates(cmd.Context(), f.Client(), from, only, u, format)
			}
			ns, err := templateProject(cmd.Context(), f.Client(), project)
			if err != nil {
				return err
			}
			var may mayInstall
			if ns != "" {
				may = projectMayInstall(f.Client(), ns)
			}
			err = listHubTemplates(cmd.Context(), f.Client(), may, only, u, format)
			if !kerrors.IsForbidden(err) {
				return err
			}
			return listInstallableTemplates(cmd.Context(), f, ns, err, only, u, format)
		}),
	}
	cmd.Flags().StringVar(&from, "registry", "", "List the templates in this registry instead of the hub's.")
	cmd.Flags().StringVar(&project, "project", "", "List only what this project may install: <tenant>/<project>, or its namespace.")
	cmd.Flags().StringVar(&only.category, "category", "", "List only the templates of this category.")
	addTemplateOutputFlag(cmd, &format)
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

// listedTemplate is a template as a list answers with it.
type listedTemplate struct {
	Name  string `json:"name"`
	Title string `json:"title,omitempty"`
	// Version is its newest release.
	Version     string   `json:"version"`
	Versions    []string `json:"versions"`
	Category    string   `json:"category,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Description string   `json:"description,omitempty"`
}

func listed(name string, versions []string, about v1alpha1.ApplicationTemplateSpec) listedTemplate {
	newest, _ := registry.Newest(versions)
	return listedTemplate{Name: name, Title: about.Title, Version: newest, Versions: versions, Category: about.Category,
		Tags: about.Tags, Description: about.Description}
}

// templateFilter is which templates to list. The zero value is all of them.
type templateFilter struct{ search, category string }

func (o templateFilter) has(t listedTemplate) bool {
	if o.category != "" && !strings.EqualFold(o.category, t.Category) {
		return false
	}
	search := strings.ToLower(o.search)
	return slices.ContainsFunc(append([]string{t.Name, t.Title, t.Description}, t.Tags...),
		func(s string) bool { return strings.Contains(strings.ToLower(s), search) })
}

// print answers with those of all that o has. none is said where there are none at all.
func (o templateFilter) print(u *ui.UI, format string, all []listedTemplate, none string) error {
	found := slices.DeleteFunc(all, func(t listedTemplate) bool { return !o.has(t) })
	if o != (templateFilter{}) {
		none = "No template matches"
	}
	table := ui.Table{Columns: []string{"NAME", "VERSION", "OTHER VERSIONS", "CATEGORY", "DESCRIPTION"}, Empty: none}
	for _, t := range found {
		table.Rows = append(table.Rows, []string{t.Name, t.Version, otherVersions(t), t.Category, t.Description})
	}
	// A registry says no more than what versions it has.
	if !slices.ContainsFunc(found, func(t listedTemplate) bool { return t.Category+t.Description != "" }) {
		table.Columns = table.Columns[:3]
		for i := range table.Rows {
			table.Rows[i] = table.Rows[i][:3]
		}
	}
	return u.Print(format, found, table)
}

func listRegistryTemplates(ctx context.Context, cli client.Client, from string, only templateFilter, u *ui.UI, format string) error {
	held, err := registry.List(ctx, crate.NewStore(cli), from)
	if err != nil {
		return err
	}
	all := make([]listedTemplate, len(held))
	for i, t := range held {
		all[i] = listed(t.Name, t.Versions, v1alpha1.ApplicationTemplateSpec{})
	}
	return only.print(u, format, all, "Registry "+from+" has no templates")
}

func listHubTemplates(ctx context.Context, cli client.Client, may mayInstall, only templateFilter, u *ui.UI, format string) error {
	all, refused, err := publishedTemplates(ctx, cli, may)
	if err != nil {
		return err
	}
	none := "No templates are published to this hub"
	if may != nil {
		none = noneToInstall
	}
	if err := only.print(u, format, all, none); err != nil {
		return err
	}
	for _, t := range refused {
		if only.has(listed(t.Name, nil, t.Spec)) {
			u.Notef("\n%s %s is not published: %s", t.Name, t.Annotations[v1alpha1.AnnotationTemplateVersion], templateNotPublished(&t))
		}
	}
	return nil
}

// publishedTemplates are the hub's templates, and those the hub would not publish as they are now, of the ones that may allows.
func publishedTemplates(ctx context.Context, cli client.Client, may mayInstall) (all []listedTemplate, refused []v1alpha1.ApplicationTemplate, err error) {
	revs, templates := &v1alpha1.ApplicationTemplateRevisionList{}, &v1alpha1.ApplicationTemplateList{}
	if err := listTemplateObjects(ctx, cli, revs); err != nil {
		return nil, nil, err
	}
	if err := listTemplateObjects(ctx, cli, templates); err != nil {
		return nil, nil, err
	}
	allowed := map[string]bool{}
	for _, rev := range revs.Items {
		allowed[rev.Labels[oam.LabelTemplateName]] = true
	}
	for _, t := range templates.Items {
		allowed[t.Name] = true
	}
	if may != nil {
		for name := range allowed {
			if allowed[name], err = may(ctx, name); err != nil {
				return nil, nil, err
			}
		}
	}
	published := map[string]map[string]*v1alpha1.ApplicationTemplateRevision{}
	for i := range revs.Items {
		rev := &revs.Items[i]
		name := rev.Labels[oam.LabelTemplateName]
		if !allowed[name] {
			continue
		}
		if published[name] == nil {
			published[name] = map[string]*v1alpha1.ApplicationTemplateRevision{}
		}
		published[name][rev.Spec.Version] = rev
	}
	all = make([]listedTemplate, 0, len(published))
	for _, name := range slices.Sorted(maps.Keys(published)) {
		versions := registry.NewestFirst(slices.Collect(maps.Keys(published[name])))
		newest, _ := registry.Newest(versions)
		all = append(all, listed(name, versions, published[name][newest].Spec.Template))
	}
	refused = slices.DeleteFunc(templates.Items, func(t v1alpha1.ApplicationTemplate) bool { return templateNotPublished(&t) == "" || !allowed[t.Name] })
	return all, refused, nil
}

// listedView is a template as the hub tells a project of it.
func listedView(t views.Template) listedTemplate {
	return listed(t.Spec.Name, t.Spec.Versions, v1alpha1.ApplicationTemplateSpec{Title: t.Spec.Title, Category: t.Spec.Category,
		Tags: t.Spec.Tags, Description: t.Spec.Description})
}

const noneToInstall = "The project may install no template on this hub"

// listInstallableTemplates lists what the project in ns may install, for someone refused the hub's templates.
func listInstallableTemplates(ctx context.Context, f velacmd.Factory, ns string, refused error, only templateFilter, u *ui.UI, format string) error {
	found, _, ns, err := installableTemplates(ctx, f, ns, refused)
	if err != nil {
		return err
	}
	all := make([]listedTemplate, len(found))
	for i, t := range found {
		all[i] = listedView(t)
	}
	if len(all) > 0 {
		u.Notef("What can be installed in namespace %s\n", ns)
	}
	return only.print(u, format, all, noneToInstall)
}

func listTemplateObjects(ctx context.Context, cli client.Client, list client.ObjectList, opts ...client.ListOption) error {
	err := cli.List(ctx, list, append(opts, client.InNamespace(oam.SystemDefinitionNamespace))...)
	if meta.IsNoMatchError(err) {
		return errNoTemplates
	}
	return err
}

// templateNotPublished is why the hub did not publish a template as it is now, or empty.
func templateNotPublished(t *v1alpha1.ApplicationTemplate) string {
	if c := meta.FindStatusCondition(t.Status.Conditions, "Published"); c != nil && c.Status == "False" {
		return c.Message
	}
	return ""
}

// otherVersions are a few of the versions t has beside the one it shows.
func otherVersions(t listedTemplate) string {
	const shown = 3
	rest := slices.DeleteFunc(slices.Clone(t.Versions), func(v string) bool { return v == t.Version })
	others := strings.Join(rest[:min(len(rest), shown)], ", ")
	if len(rest) > shown {
		others += fmt.Sprintf(" and %d more", len(rest)-shown)
	}
	return others
}

func newTemplateShowCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	var version, project, format string
	cmd := &cobra.Command{
		Use:   "show <name | registry/name | ./folder>",
		Short: "Show a template: what it needs, its parameters and its readme.",
		Example: `  vela template show redis
  vela template show redis --project payments-api
  vela template show catalog/redis --version 1.2.0
  vela template show ./redis -o json`,
		Args: templateArgs(cobra.ExactArgs(1)),
		RunE: templateRun(streams, &format, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			if project != "" && strings.Contains(args[0], "/") {
				return ui.Usagef("a project installs templates from the hub: give --project with one of those, by its bare name")
			}
			ns, err := templateProject(cmd.Context(), f.Client(), project)
			if err != nil {
				return err
			}
			s, err := findTemplate(cmd.Context(), f, ns, args[0], version)
			if err != nil {
				return err
			}
			// Whoever may read the templates and not the definitions is told the rest.
			if s.changed, err = apptemplate.Changed(cmd.Context(), f.Client(), s.pinned); err != nil && !kerrors.IsForbidden(err) {
				u.Notef("whether its definitions have changed could not be read: %s", err)
			}
			if format != ui.FormatTable {
				return u.Print(format, s.data(cmd.Context(), u), ui.Table{})
			}
			s.print(cmd.Context(), streams)
			return nil
		}),
	}
	cmd.Flags().StringVar(&version, "version", "", "The version to show. Empty means the newest release.")
	cmd.Flags().StringVar(&project, "project", "", "The project to read it as, when the hub's templates are not open to you: <tenant>/<project>, or its namespace.")
	addTemplateOutputFlag(cmd, &format)
	return cmd
}

// shownTemplate is one version of a template, wherever it is.
type shownTemplate struct {
	name, version, from string
	versions            []string
	spec                v1alpha1.ApplicationTemplateSpec
	pinned              []v1alpha1.PinnedDefinition
	// changed are those that are not what they were when this version was published.
	changed []apptemplate.ChangedDefinition
	// parameters are the schema and the form the hub gives where the code is not to be read, or nil to read them from spec.
	parameters func(context.Context) (*openapi3.Schema, uischema.UISchema, error)
	// unread is that the hub says nothing of it to whoever asks.
	unread bool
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
		if err := cli.Get(ctx, client.ObjectKey{Namespace: oam.SystemDefinitionNamespace, Name: ref}, t); err == nil && templateNotPublished(t) != "" {
			return nil, fmt.Errorf("template %s is not published: %s", ref, templateNotPublished(t))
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

// templateData is a version of a template as show answers with it: all but its code.
type templateData struct {
	listedTemplate `json:",inline"`
	From           string `json:"from"`
	Icon           string `json:"icon,omitempty"`
	// Requires is left out where the hub does not say.
	Requires *v1alpha1.TemplateRequires `json:"requires,omitempty"`
	// Definitions are what the hub resolved the ones it requires to.
	Definitions []v1alpha1.PinnedDefinition `json:"definitions,omitempty"`
	// Changed are those that have changed on the hub since this version was published.
	Changed []apptemplate.ChangedDefinition `json:"changed,omitempty"`
	// Schema is of its parameters, as OpenAPI v3.
	Schema *openapi3.Schema `json:"schema,omitempty"`
	Readme string           `json:"readme,omitempty"`
}

func (s *shownTemplate) data(ctx context.Context, u *ui.UI) templateData {
	about := listed(s.name, s.versions, s.spec)
	about.Version = s.version
	if len(about.Versions) == 0 {
		about.Versions = []string{s.version}
	}
	of, _, err := s.schemas(ctx)
	if err != nil {
		u.Notef("the parameters could not be read: %s", err)
	}
	out := templateData{listedTemplate: about, From: s.from, Icon: s.spec.Icon, Definitions: s.pinned, Changed: s.changed, Schema: of, Readme: s.spec.Files["README.md"]}
	if s.parameters == nil {
		out.Requires = &s.spec.Requires
	}
	return out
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
	if len(s.changed) > 0 {
		streams.Infof("\nChanged on this hub since %s was published:\n", tl(s.version))
		for _, c := range s.changed {
			streams.Infof("  %s\n", tl(changedDefinition(c)))
		}
		streams.Info("A new install uses these as they are now, and one already here does from its next change. Test the template with them, and publish a new version.")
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

func changedDefinition(c apptemplate.ChangedDefinition) string {
	said := string(c.Kind) + " " + c.Name
	switch {
	case c.Gone:
		return said + ", which is not here any more"
	case c.From != "" && c.To != "":
		return said + " " + c.From + " is " + c.To
	}
	return said
}

type templateParameter struct{ name, typ, byDefault, description string }

// schemas are of its parameters: what they may be, and how a form asks for them.
func (s *shownTemplate) schemas(ctx context.Context) (*openapi3.Schema, uischema.UISchema, error) {
	if s.parameters != nil {
		return s.parameters(ctx)
	}
	src, err := apptemplate.Source(s.spec.Files)
	if err != nil {
		return nil, nil, err
	}
	schemas, err := schema.GenerateParameterSchemas(ctx, src)
	if err != nil {
		return nil, nil, err
	}
	return schemas.OpenAPI, schemas.UI, nil
}

func (s *shownTemplate) listParameters(ctx context.Context) ([]templateParameter, error) {
	of, _, err := s.schemas(ctx)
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
