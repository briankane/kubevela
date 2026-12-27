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
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/aryann/difflib"
	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"helm.sh/helm/v3/pkg/strvals"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/json"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/oam"
	formrules "github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// templateInstall is what the install and upgrade commands are asked for.
type templateInstall struct {
	namespace, project      string
	version, publishVersion string
	params.Flags
	setString []string
	// to is where it goes, as --to names it. None is where the Application is.
	to     []string
	dryRun bool
	wait   templateWait

	// chosen are the parameters somebody settled on in the form, made from base.
	chosen, base map[string]any
}

func (o *templateInstall) addFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&o.project, "project", "", "The project it is in: <tenant>/<project>, or its namespace.")
	o.AddTo(cmd.Flags())
	cmd.Flags().Lookup("set").Usage += "; name=null removes one"
	cmd.Flags().StringArrayVar(&o.setString, "set-string", nil, "Set a parameter to a string, whatever it looks like.")
	o.wait.addFlags(cmd)
}

// in settles the namespace. With nothing to say which, somebody at a terminal picks a project.
func (o *templateInstall) in(cmd *cobra.Command, f velacmd.Factory, u *ui.UI) (err error) {
	if o.project == "" && u.Interactive() && velacmd.GetNamespace(f, cmd) == "" {
		if o.project, err = pickProject(cmd.Context(), f.Client(), u); err != nil {
			return err
		}
	}
	o.namespace, err = commandNamespace(cmd, f, o.project)
	return err
}

// commandNamespace is the namespace of project, or for none what -n and the current env say.
func commandNamespace(cmd *cobra.Command, f velacmd.Factory, project string) (string, error) {
	if project == "" {
		return cmp.Or(velacmd.GetNamespace(f, cmd), metav1.NamespaceDefault), nil
	}
	if cmd.Flags().Changed("namespace") {
		return "", ui.Usagef("give --project or --namespace, not both")
	}
	return projectNamespace(cmd.Context(), f.Client(), project)
}

func newTemplateInstallCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	o, name := templateInstall{}, ""
	cmd := &cobra.Command{
		Use:   "install [template]",
		Short: "Install a template published to the hub, as an Application.",
		Long: "Write an Application made from a template on the hub. It is an ordinary Application: vela status, vela delete and " +
			"the rest work on it. Its version stays as it is until vela template upgrade changes it.\n\n" +
			"At a terminal, a template that is not named is picked, and one that takes parameters opens as a form unless some are given. " +
			"--no-input asks nothing and takes the defaults.",
		Example: `  vela template install
  vela template install redis --project payments/api --name cache --to prod-eu --set memory=2Gi
  vela template install redis -n demo --version 1.2.0 --values cache.yaml --wait --timeout 10m
  vela template install redis -n demo --dry-run > cache.yaml`,
		Args: templateArgs(cobra.MaximumNArgs(1)),
		RunE: templateRun(streams, nil, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			if err := o.wait.check(cmd, o.dryRun); err != nil {
				return err
			}
			template := ""
			if len(args) > 0 {
				template = args[0]
			}
			if template == "" && !u.Interactive() {
				return ui.Usagef("a template is required: vela template install <template>")
			}
			if err := o.in(cmd, f, u); err != nil {
				return err
			}
			return o.install(cmd.Context(), f, template, name, u)
		}),
	}
	cmd.Flags().StringVar(&name, "name", "", "The Application's name. Empty means the template's.")
	cmd.Flags().StringVar(&o.version, "version", "", "The version to install. Empty means the newest release.")
	cmd.Flags().StringArrayVar(&o.to, "to", nil, "Where it goes: a cluster, or <cluster>/<namespace>, as vela project destinations lists them. Can be given more than once. "+
		"None is the namespace it is in, on the hub.")
	cmd.Flags().BoolVar(&o.dryRun, "dry-run", false, "Have the hub check the Application and print it as YAML, writing nothing.")
	o.addFlags(cmd)
	return velacmd.NewCommandBuilder(f, cmd).WithNamespaceFlag().Build()
}

func newTemplateUpgradeCommand(f velacmd.Factory, streams util.IOStreams) *cobra.Command {
	o := templateInstall{}
	cmd := &cobra.Command{
		Use:   "upgrade [application]",
		Short: "Change the version or the parameters of an Application made from a template.",
		Long: "Change the version of the template an Application is made from, its parameters, or both. Parameters that are not named " +
			"stay as they are. An older version can be named too.\n\n" +
			"At a terminal it opens with the parameters as they are, unless some are given, and shows what changes before it asks to go on.",
		Example: `  vela template upgrade cache --project payments/api --dry-run
  vela template upgrade cache -n demo --version 1.3.0 --set memory=4Gi`,
		Args: templateArgs(cobra.MaximumNArgs(1)),
		RunE: templateRun(streams, nil, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			if err := o.wait.check(cmd, o.dryRun); err != nil {
				return err
			}
			name := ""
			if len(args) > 0 {
				name = args[0]
			}
			if name == "" && !u.Interactive() {
				return ui.Usagef("an Application is required: vela template upgrade <application>")
			}
			if err := o.in(cmd, f, u); err != nil {
				return err
			}
			return o.upgrade(cmd.Context(), f, name, u)
		}),
	}
	cmd.Flags().StringVar(&o.version, "version", "", "The version to move to. Empty means the newest release.")
	cmd.Flags().StringVar(&o.publishVersion, "publish-version", "", "The new value of the "+oam.AnnotationPublishVersion+" annotation, for an Application that has one.")
	cmd.Flags().BoolVar(&o.dryRun, "dry-run", false, "Have the hub check the change and show what it does, writing nothing.")
	o.addFlags(cmd)
	return velacmd.NewCommandBuilder(f, cmd).WithNamespaceFlag().Build()
}

func (o *templateInstall) install(ctx context.Context, f velacmd.Factory, template, name string, u *ui.UI) (err error) {
	if strings.Contains(template, "/") {
		return ui.Usagef("only a template on the hub can be installed: vela template publish %s first, then install it by its name", template)
	}
	if u.Interactive() {
		if err := mayWriteApplications(ctx, f.Client(), "create", o.namespace, ""); err != nil {
			return err
		}
	}
	picked := template == ""
	if picked {
		if template, err = pickTemplate(ctx, f, o.namespace, u); err != nil {
			return err
		}
	}
	t, err := hubTemplate(ctx, f, o.namespace, template, o.version)
	if err != nil {
		return err
	}
	asks := t.form(ctx, u)
	given, some, err := o.values(asks, nil, u.In)
	if err != nil {
		return err
	}
	opened := u.Interactive() && !some && (picked || len(asks) > 0)
	if opened {
		if name == "" {
			if name, err = askName(ctx, u, template); err != nil {
				return err
			}
		}
		if len(o.to) == 0 {
			if o.to, err = askDestinations(ctx, f, o.namespace, u); err != nil {
				return err
			}
		}
	}
	name = cmp.Or(name, template)
	policies, err := goTo(ctx, f, o.namespace, o.to)
	if err != nil {
		return err
	}
	values, err := o.form(f, asks, formrules.ModeNew, nil).Fill(ctx, u, given)
	if err != nil {
		return err
	}
	app := &v1beta1.Application{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: v1beta1.ApplicationKind},
		ObjectMeta: metav1.ObjectMeta{Namespace: o.namespace, Name: name},
		Spec:       v1beta1.ApplicationSpec{Template: &v1beta1.ApplicationTemplateRef{Name: template, Version: t.version}, Policies: policies},
	}
	create := func(opts ...client.CreateOption) error {
		if app.Spec.Parameters, err = encodeParameters(values); err != nil {
			return err
		}
		err := f.Client().Create(ctx, app.DeepCopy(), opts...)
		if kerrors.IsAlreadyExists(err) {
			return fmt.Errorf("namespace %s has an Application %s already: give this one a --name, or change that one with vela template upgrade %s", o.namespace, name, name)
		}
		return err
	}
	asked := opened || u.Interactive() && !sameValues(given, values)
	if asked || o.dryRun {
		err := create(client.DryRunAll)
		for asked && refusedParameters(err) {
			if values, err = o.correct(ctx, f, u, asks, values, err); err != nil {
				return err
			}
			err = create(client.DryRunAll)
		}
		if err != nil {
			return err
		}
	}
	if o.dryRun {
		out, err := yaml.Marshal(map[string]any{"apiVersion": app.APIVersion, "kind": app.Kind, "metadata": map[string]any{"name": name, "namespace": o.namespace}, "spec": app.Spec})
		if err != nil {
			return err
		}
		_, err = u.Out.Write(out)
		return err
	}
	if asked {
		to := ""
		if len(o.to) > 0 {
			to = ", to " + strings.Join(o.to, " and ")
		}
		detail := fmt.Sprintf("Installs %s %s as %s in %s%s.", template, t.version, name, cmp.Or(o.project, o.namespace), to)
		if makes := installMakes(ctx, f, app); makes != "" {
			detail += "\nMakes " + makes + "."
		}
		if err := u.Confirm(ctx, "Install?", detail); err != nil {
			return err
		}
	}
	if err := create(); err != nil {
		return err
	}
	u.Notef("Installed %s %s as %s in namespace %s", template, t.version, name, o.namespace)
	o.sendConfigs(ctx, f, u, asks, app, nil, values)
	err = o.wait.after(ctx, u, f.Client(), o.namespace, name)
	if asked {
		args := append([]ui.Arg{{Value: template}}, o.where()...)
		args = append(args, ui.Arg{Flag: "--name", Value: name}, ui.Arg{Flag: "--version", Value: t.version})
		for _, to := range o.to {
			args = append(args, ui.Arg{Flag: "--to", Value: to})
		}
		u.Repeat("vela template install", append(args, repeatParameters(asks, nil, values)...)...)
	}
	return err
}

// where is the flag that says which namespace.
func (o *templateInstall) where() []ui.Arg {
	if o.project != "" {
		return []ui.Arg{{Flag: "--project", Value: o.project}}
	}
	return []ui.Arg{{Flag: "-n", Value: o.namespace}}
}

func (o *templateInstall) upgrade(ctx context.Context, f velacmd.Factory, name string, u *ui.UI) (err error) {
	if u.Interactive() {
		if err := mayWriteApplications(ctx, f.Client(), "update", o.namespace, name); err != nil {
			return err
		}
	}
	if name == "" {
		if name, err = pickInstall(ctx, f, o.namespace, u); err != nil {
			return err
		}
	}
	var asks schema.UISchema
	if u.Interactive() {
		if asks, err = o.askUpgrade(ctx, f, name, u); err != nil {
			return err
		}
	}
	var before, after *v1beta1.Application
	var changed bool
	send := func(dryRun bool) error {
		// The controller writes to the Application too, most of all just after it is installed.
		return retry.RetryOnConflict(retry.DefaultBackoff, func() (err error) {
			before, after, changed, err = o.change(ctx, f, name, dryRun, u)
			return err
		})
	}
	if u.Interactive() || o.dryRun {
		err := send(true)
		for u.Interactive() && refusedParameters(err) {
			if o.chosen, err = o.correct(ctx, f, u, asks, o.chosen, err); err != nil {
				return err
			}
			err = send(true)
		}
		if err != nil {
			return err
		}
	} else if err := send(false); err != nil {
		return err
	}
	ref, version := before.Spec.Template, after.Spec.Template.Version
	if !changed {
		u.Notef("%s is at %s %s already, with these parameters", name, ref.Name, version)
		if o.wait.on {
			return o.wait.follow(ctx, u, f.Client(), o.namespace, name)
		}
		return nil
	}
	if o.dryRun {
		return o.showChange(ctx, f, u, u.Out, before, after)
	}
	if u.Interactive() {
		if err := o.showChange(ctx, f, u, u.ErrOut, before, after); err != nil {
			return err
		}
		if err := u.Confirm(ctx, "Upgrade "+name+"?", ""); err != nil {
			return err
		}
		if err := send(false); err != nil {
			return err
		}
	}
	if from, to := ref.Name+" "+ref.Version, ref.Name+" "+version; from == to {
		u.Notef("Changed the parameters of %s, which stays at %s", name, to)
	} else {
		u.Notef("Moved %s from %s to %s", name, from, to)
	}
	o.sendNewConfigs(ctx, f, u, before, after)
	err = o.wait.after(ctx, u, f.Client(), o.namespace, name)
	if u.Interactive() {
		args := append([]ui.Arg{{Value: name}}, o.where()...)
		args = append(args, ui.Arg{Flag: "--version", Value: version})
		if o.publishVersion != "" {
			args = append(args, ui.Arg{Flag: "--publish-version", Value: o.publishVersion})
		}
		u.Repeat("vela template upgrade", append(args, repeatParameters(asks, o.base, o.chosen)...)...)
	}
	return err
}

// askUpgrade settles what an upgrade changes with whoever is at the terminal, and gives the form it asked with.
func (o *templateInstall) askUpgrade(ctx context.Context, f velacmd.Factory, name string, u *ui.UI) (schema.UISchema, error) {
	app, t, err := o.target(ctx, f, name)
	if err != nil {
		return nil, err
	}
	o.version = t.version
	asks := t.form(ctx, u)
	if o.base, err = decodeParameters(app.Spec.Parameters); err != nil {
		return nil, err
	}
	given, some, err := o.values(asks, o.base, u.In)
	if err != nil {
		return nil, err
	}
	form := o.form(f, asks, formrules.ModeEdit, o.base)
	switch {
	case some || len(asks) == 0:
		o.chosen, err = form.Fill(ctx, u, given)
	case len(o.base) == 0:
		o.chosen, err = o.form(f, asks, formrules.ModeNew, nil).Fill(ctx, u, nil)
	default:
		if added := addedParameters(ctx, f, app, asks); app.Spec.Template.Version != t.version && len(added) > 0 {
			u.Notef("New in %s %s: %s", t.name, t.version, strings.Join(added, ", "))
		}
		if err := leaveOut(ctx, u, t, asks, given); err != nil {
			return nil, err
		}
		form.Stored = given
		// What a new version needs first, then whatever they want to change.
		if form.Stored, err = form.Fill(ctx, u, given); err != nil {
			return nil, err
		}
		dropNulls(form.Stored)
		o.chosen, err = form.Fill(ctx, u, nil)
	}
	if err != nil {
		return nil, err
	}
	dropNulls(o.chosen)
	current := oam.GetPublishVersion(app)
	if current == "" || o.publishVersion != "" || t.version == app.Spec.Template.Version && sameValues(o.base, o.chosen) {
		return asks, nil
	}
	o.publishVersion, err = askPublishVersion(ctx, u, current)
	return asks, err
}

// showChange writes what an upgrade changes to w, with no secret in it.
func (o *templateInstall) showChange(ctx context.Context, f velacmd.Factory, u *ui.UI, w io.Writer, before, after *v1beta1.Application) error {
	streams := util.IOStreams{In: u.In, Out: w, ErrOut: u.ErrOut}
	from, to := before.Spec.Template.Name+" "+before.Spec.Template.Version, after.Spec.Template.Name+" "+after.Spec.Template.Version
	if from == to {
		streams.Infof("%s would stay at %s\n", before.Name, to)
	} else {
		streams.Infof("%s would go from %s to %s\n", before.Name, from, to)
	}
	streams.Info("\nParameters")
	had, err := decodeParameters(before.Spec.Parameters)
	if err != nil {
		return err
	}
	has, err := decodeParameters(after.Spec.Parameters)
	if err != nil {
		return err
	}
	hide := secretsOf(ctx, f, u, before, after, had, has)
	if err := printChange(streams, hide(had), hide(has)); err != nil {
		return err
	}
	streams.Info("\nWhat it makes")
	was, is, at, err := rendered(ctx, f, before, after)
	if err != nil {
		streams.Infof("  cannot be compared: %s: %s\n", at, tb(err.Error()))
		return nil
	}
	return printChange(streams, hide(was), hide(is))
}

// target is the Application, and its template at the version to move it to.
func (o *templateInstall) target(ctx context.Context, f velacmd.Factory, name string) (*v1beta1.Application, *shownTemplate, error) {
	app := &v1beta1.Application{}
	if err := f.Client().Get(ctx, client.ObjectKey{Namespace: o.namespace, Name: name}, app); err != nil {
		return nil, nil, err
	}
	ref := app.Spec.Template
	if ref == nil {
		return nil, nil, fmt.Errorf("the Application %s is not made from a template", name)
	}
	t, err := hubTemplate(ctx, f, o.namespace, ref.Name, o.version)
	if err != nil {
		return nil, nil, err
	}
	// The newest release can be older than a prerelease somebody chose.
	if o.version == "" && tenancy.Newest([]string{t.version, ref.Version}) != t.version {
		t, err = hubTemplate(ctx, f, o.namespace, ref.Name, ref.Version)
	}
	return app, t, err
}

// change makes the change to the Application as it is now, and returns it before and after.
func (o *templateInstall) change(ctx context.Context, f velacmd.Factory, name string, dryRun bool, u *ui.UI) (before, after *v1beta1.Application, changed bool, err error) {
	app, t, err := o.target(ctx, f, name)
	if err != nil {
		return nil, nil, false, err
	}
	before = app.DeepCopy()
	app.Spec.Template.Version = t.version
	stored, err := decodeParameters(app.Spec.Parameters)
	if err != nil {
		return nil, nil, false, err
	}
	values := o.chosen
	if values == nil {
		asks := t.form(ctx, u)
		given, _, err := o.values(asks, stored, u.In)
		if err != nil {
			return nil, nil, false, err
		}
		if values, err = (params.Form{Schema: asks, Mode: formrules.ModeEdit, Stored: stored}).Fill(ctx, u, given); err != nil {
			return nil, nil, false, err
		}
		dropNulls(values)
	} else if !sameValues(o.base, stored) {
		return nil, nil, false, fmt.Errorf("the parameters of %s were changed while you were changing them: run it again", name)
	}
	same := sameValues(stored, values)
	if !same {
		if app.Spec.Parameters, err = encodeParameters(values); err != nil {
			return nil, nil, false, err
		}
	}
	if same && t.version == strings.TrimPrefix(before.Spec.Template.Version, "v") {
		app.Spec.Template.Version = before.Spec.Template.Version
		return before, app, false, nil
	}
	current := oam.GetPublishVersion(app)
	switch {
	case current != "" && (o.publishVersion == "" || o.publishVersion == current):
		return nil, nil, false, ui.Usagef("%s is deployed only when its %s annotation changes, which is %s now: give a new one with --publish-version", name, oam.AnnotationPublishVersion, current)
	case o.publishVersion != "":
		oam.SetPublishVersion(app, o.publishVersion)
	}
	after = app.DeepCopy()
	var opts []client.UpdateOption
	if dryRun {
		opts = append(opts, client.DryRunAll)
	}
	return before, after, true, f.Client().Update(ctx, app, opts...)
}

// hubTemplate is a template at the version asked for, if the hub has it, or at its newest release. Somebody the hub does not
// say it to can still name a version, which admission checks; what is known of it then is only that.
func hubTemplate(ctx context.Context, f velacmd.Factory, ns, name, version string) (*shownTemplate, error) {
	version = strings.TrimPrefix(version, "v")
	t, err := findTemplate(ctx, f, ns, name, version)
	switch {
	case kerrors.IsForbidden(err) && version != "":
		return &shownTemplate{name: name, version: version, unread: true}, nil
	case kerrors.IsForbidden(err):
		return nil, fmt.Errorf("you may not read the hub's templates, so say which version with --version: %w", err)
	}
	return t, err
}

// form is what asks for the template's parameters, or nil where it is not known.
func (s *shownTemplate) form(ctx context.Context, u *ui.UI) schema.UISchema {
	if s.unread {
		return nil
	}
	_, asks, err := s.schemas(ctx)
	if err != nil {
		u.Notef("what parameters %s %s takes could not be read: %s", s.name, s.version, err)
		return nil
	}
	return asks
}

// values are the parameters the flags give on top of stored, null for one they remove, and whether they give any.
func (o *templateInstall) values(asks schema.UISchema, stored map[string]any, stdin io.Reader) (map[string]any, bool, error) {
	// Helm's own reading is kept for what the form does not take: null, and one item of a list.
	typed, plain := params.Flags{Files: o.Files}, []string(nil)
	for _, set := range o.Sets {
		path, value, _ := strings.Cut(set, "=")
		if value == "null" || strings.Contains(path, "[") {
			plain = append(plain, set)
			continue
		}
		typed.Sets = append(typed.Sets, set)
	}
	given, err := typed.Read(asks, stdin)
	if err != nil {
		return nil, false, err
	}
	values := runtime.DeepCopyJSON(stored)
	if values == nil {
		values = map[string]any{}
	}
	mergeParameters(values, given)
	for _, s := range plain {
		if err := strvals.ParseInto(s, values); err != nil {
			return nil, false, ui.Usagef("--set %s: %w", s, err)
		}
	}
	for _, s := range o.setString {
		if err := strvals.ParseIntoString(s, values); err != nil {
			return nil, false, ui.Usagef("--set-string %s: %w", s, err)
		}
	}
	return values, len(o.Files)+len(o.Sets)+len(o.setString) > 0, nil
}

func encodeParameters(values map[string]any) (*runtime.RawExtension, error) {
	dropNulls(values)
	if len(values) == 0 {
		return nil, nil
	}
	raw, err := json.Marshal(values)
	return &runtime.RawExtension{Raw: raw}, err
}

// sameValues compares what two sets of parameters are written as.
func sameValues(a, b map[string]any) bool {
	x, err := encodeParameters(maps.Clone(a))
	if err != nil {
		return false
	}
	y, err := encodeParameters(maps.Clone(b))
	return err == nil && (x == nil) == (y == nil) && (x == nil || string(x.Raw) == string(y.Raw))
}

func decodeParameters(p *runtime.RawExtension) (map[string]any, error) {
	values := map[string]any{}
	if p == nil || len(p.Raw) == 0 {
		return values, nil
	}
	err := json.Unmarshal(p.Raw, &values)
	if values == nil {
		values = map[string]any{}
	}
	return values, err
}

// mergeParameters puts from into to, object by object. Anything else, a list included, is replaced.
func mergeParameters(to, from map[string]any) {
	for k, v := range from {
		mine, ok := to[k].(map[string]any)
		theirs, both := v.(map[string]any)
		if ok && both {
			mergeParameters(mine, theirs)
			continue
		}
		to[k] = v
	}
}

func dropNulls(values map[string]any) {
	maps.DeleteFunc(values, func(_ string, v any) bool { return v == nil })
	for _, v := range values {
		if nested, ok := v.(map[string]any); ok {
			dropNulls(nested)
		}
	}
}

// rendered is what each of two Applications makes: the specs their templates give them, or for someone who may not read
// those, the objects the hub renders. at is the template the error is of.
func rendered(ctx context.Context, f velacmd.Factory, before, after *v1beta1.Application) (was, is any, at string, err error) {
	apps, out := []*v1beta1.Application{before, after}, make([]any, 2)
	asHub := func(refused error) error {
		for i, app := range apps {
			at = app.Spec.Template.Name + " " + app.Spec.Template.Version
			if out[i], err = renderedObjects(ctx, f, app, refused); err != nil {
				return err
			}
		}
		return nil
	}
	for i, app := range apps {
		at = app.Spec.Template.Name + " " + app.Spec.Template.Version
		if out[i], err = renderedSpec(ctx, f, app); err != nil {
			if errors.Is(err, errWithoutCode) || kerrors.IsForbidden(err) {
				err = asHub(err)
			}
			break
		}
	}
	return out[0], out[1], at, err
}

var errWithoutCode = errors.New("you may not read the template's code")

// renderedSpec is what app's template makes of it, or an error if whoever asks cannot read what that takes.
func renderedSpec(ctx context.Context, f velacmd.Factory, app *v1beta1.Application) (*v1beta1.ApplicationSpec, error) {
	ref := app.Spec.Template
	t, err := findTemplate(ctx, f, app.Namespace, ref.Name, ref.Version)
	if err != nil {
		return nil, err
	}
	if t.parameters != nil {
		return nil, errWithoutCode
	}
	m, err := tenancy.Lookup(ctx, f.Client(), app.Namespace)
	if err != nil {
		return nil, err
	}
	in := apptemplate.Install{Name: app.Name, Info: m.Info()}
	if app.Spec.Parameters != nil {
		in.Parameters = app.Spec.Parameters.Raw
	}
	out, err := apptemplate.Render(t.spec, in)
	if err != nil {
		return nil, err
	}
	out.Pin(t.pinned)
	spec := out.Spec()
	return &spec, nil
}

// printChange prints how b differs from a, as YAML.
func printChange(streams util.IOStreams, a, b any) error {
	was, err := yamlLines(a)
	if err != nil {
		return err
	}
	is, err := yamlLines(b)
	if err != nil {
		return err
	}
	if slices.Equal(was, is) {
		streams.Info("  no change")
		return nil
	}
	for _, d := range difflib.Diff(was, is) {
		switch line := tl(d.Payload); d.Delta {
		case difflib.LeftOnly:
			streams.Info(color.RedString("  - %s", line))
		case difflib.RightOnly:
			streams.Info(color.GreenString("  + %s", line))
		default:
			streams.Infof("    %s\n", line)
		}
	}
	return nil
}

func yamlLines(v any) ([]string, error) {
	out, err := yaml.Marshal(v)
	if text := strings.TrimSpace(string(out)); err == nil && text != "{}" {
		return strings.Split(text, "\n"), nil
	}
	return nil, err
}
