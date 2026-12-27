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
	"maps"
	"os"
	"reflect"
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
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// templateInstall is what the install and upgrade commands are asked for.
type templateInstall struct {
	namespace, project      string
	version, publishVersion string
	files, set, setString   []string
	// to is where it goes, as --to names it. None is where the Application is.
	to     []string
	dryRun bool
	wait   templateWait
}

func (o *templateInstall) addFlags(cmd *cobra.Command) {
	cmd.Flags().StringVar(&o.project, "project", "", "The project it is in: <tenant>/<project>, or its namespace.")
	cmd.Flags().StringArrayVar(&o.files, "values", nil, "A YAML file of parameters. Can be given more than once: a later one wins.")
	cmd.Flags().StringArrayVar(&o.set, "set", nil, "Set a parameter, such as memory=2Gi or backup.days=7. null removes one. Wins over --values.")
	cmd.Flags().StringArrayVar(&o.setString, "set-string", nil, "Set a parameter to a string, whatever it looks like.")
	o.wait.addFlags(cmd)
}

// in settles the namespace.
func (o *templateInstall) in(cmd *cobra.Command, f velacmd.Factory) (err error) {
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
		Use:   "install <template>",
		Short: "Install a template published to the hub, as an Application.",
		Long: "Write an Application made from a template on the hub. It is an ordinary Application: vela status, vela delete and " +
			"the rest work on it. Its version stays as it is until vela template upgrade changes it.",
		Example: `  vela template install redis --project payments/api --name cache --to prod-eu --set memory=2Gi
  vela template install redis -n demo --version 1.2.0 --values cache.yaml --wait --timeout 10m
  vela template install redis -n demo --dry-run > cache.yaml`,
		Args: templateArgs(cobra.ExactArgs(1)),
		RunE: templateRun(streams, nil, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			if err := o.wait.check(cmd, o.dryRun); err != nil {
				return err
			}
			if err := o.in(cmd, f); err != nil {
				return err
			}
			if name == "" {
				name = args[0]
			}
			return o.install(cmd.Context(), f, args[0], name, u)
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
		Use:   "upgrade <application>",
		Short: "Change the version or the parameters of an Application made from a template.",
		Long: "Change the version of the template an Application is made from, its parameters, or both. Parameters that are not named " +
			"stay as they are. An older version can be named too.",
		Example: `  vela template upgrade cache --project payments/api --dry-run
  vela template upgrade cache -n demo --version 1.3.0 --set memory=4Gi`,
		Args: templateArgs(cobra.ExactArgs(1)),
		RunE: templateRun(streams, nil, func(cmd *cobra.Command, args []string, u *ui.UI) error {
			if err := o.wait.check(cmd, o.dryRun); err != nil {
				return err
			}
			if err := o.in(cmd, f); err != nil {
				return err
			}
			return o.upgrade(cmd.Context(), f, args[0], u)
		}),
	}
	cmd.Flags().StringVar(&o.version, "version", "", "The version to move to. Empty means the newest release.")
	cmd.Flags().StringVar(&o.publishVersion, "publish-version", "", "The new value of the "+oam.AnnotationPublishVersion+" annotation, for an Application that has one.")
	cmd.Flags().BoolVar(&o.dryRun, "dry-run", false, "Have the hub check the change and show what it does, writing nothing.")
	o.addFlags(cmd)
	return velacmd.NewCommandBuilder(f, cmd).WithNamespaceFlag().Build()
}

func (o *templateInstall) install(ctx context.Context, f velacmd.Factory, template, name string, u *ui.UI) error {
	if strings.Contains(template, "/") {
		return fmt.Errorf("only a template on the hub can be installed: vela template publish %s first, then install it by its name", template)
	}
	version, err := hubVersion(ctx, f, o.namespace, template, o.version)
	if err != nil {
		return err
	}
	app := &v1beta1.Application{
		TypeMeta:   metav1.TypeMeta{APIVersion: v1beta1.SchemeGroupVersion.String(), Kind: v1beta1.ApplicationKind},
		ObjectMeta: metav1.ObjectMeta{Namespace: o.namespace, Name: name},
		Spec:       v1beta1.ApplicationSpec{Template: &v1beta1.ApplicationTemplateRef{Name: template, Version: version}},
	}
	if app.Spec.Parameters, err = o.parameters(nil); err != nil {
		return err
	}
	if app.Spec.Policies, err = goTo(ctx, f, o.namespace, o.to); err != nil {
		return err
	}
	written := map[string]any{"apiVersion": app.APIVersion, "kind": app.Kind, "metadata": map[string]any{"name": name, "namespace": o.namespace}, "spec": app.Spec}
	var opts []client.CreateOption
	if o.dryRun {
		opts = append(opts, client.DryRunAll)
	}
	switch err := f.Client().Create(ctx, app, opts...); {
	case kerrors.IsAlreadyExists(err):
		return fmt.Errorf("namespace %s has an Application %s already: give this one a --name, or change that one with vela template upgrade %s", o.namespace, name, name)
	case err != nil:
		return err
	}
	if o.dryRun {
		out, err := yaml.Marshal(written)
		if err != nil {
			return err
		}
		_, err = u.Out.Write(out)
		return err
	}
	u.Notef("Installed %s %s as %s in namespace %s", template, version, name, o.namespace)
	return o.wait.after(ctx, u, f.Client(), o.namespace, name)
}

func (o *templateInstall) upgrade(ctx context.Context, f velacmd.Factory, name string, u *ui.UI) error {
	var before, after *v1beta1.Application
	var changed bool
	// The controller writes to the Application too, most of all just after it is installed.
	if err := retry.RetryOnConflict(retry.DefaultBackoff, func() (err error) {
		before, after, changed, err = o.change(ctx, f, name)
		return err
	}); err != nil {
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
	from, to := ref.Name+" "+ref.Version, ref.Name+" "+version
	if !o.dryRun {
		if from == to {
			u.Notef("Changed the parameters of %s, which stays at %s", name, to)
		} else {
			u.Notef("Moved %s from %s to %s", name, from, to)
		}
		return o.wait.after(ctx, u, f.Client(), o.namespace, name)
	}
	if from == to {
		u.Infof("%s would stay at %s\n", name, to)
	} else {
		u.Infof("%s would go from %s to %s\n", name, from, to)
	}
	u.Info("\nParameters")
	had, err := decodeParameters(before.Spec.Parameters)
	if err != nil {
		return err
	}
	has, err := decodeParameters(after.Spec.Parameters)
	if err != nil {
		return err
	}
	if err := printChange(u.IOStreams, had, has); err != nil {
		return err
	}
	u.Info("\nWhat it makes")
	was, is, at, err := rendered(ctx, f, before, after)
	if err != nil {
		u.Infof("  cannot be compared: %s: %s\n", at, tb(err.Error()))
		return nil
	}
	return printChange(u.IOStreams, was, is)
}

// change makes the change to the Application as it is now, and returns it before and after.
func (o *templateInstall) change(ctx context.Context, f velacmd.Factory, name string) (before, after *v1beta1.Application, changed bool, err error) {
	app := &v1beta1.Application{}
	if err := f.Client().Get(ctx, client.ObjectKey{Namespace: o.namespace, Name: name}, app); err != nil {
		return nil, nil, false, err
	}
	if app.Spec.Template == nil {
		return nil, nil, false, fmt.Errorf("the Application %s is not made from a template", name)
	}
	before = app.DeepCopy()
	ref := app.Spec.Template
	version, err := hubVersion(ctx, f, o.namespace, ref.Name, o.version)
	if err != nil {
		return nil, nil, false, err
	}
	// The newest release can be older than a prerelease somebody chose.
	if o.version == "" && tenancy.Newest([]string{version, ref.Version}) != version {
		version = ref.Version
	}
	ref.Version = version
	if app.Spec.Parameters, err = o.parameters(app.Spec.Parameters); err != nil {
		return nil, nil, false, err
	}
	same, err := sameParameters(before.Spec.Parameters, app.Spec.Parameters)
	if err != nil {
		return nil, nil, false, err
	}
	if same {
		app.Spec.Parameters = before.Spec.Parameters
	}
	if same && version == before.Spec.Template.Version {
		return before, app, false, nil
	}
	current := oam.GetPublishVersion(app)
	switch {
	case current != "" && (o.publishVersion == "" || o.publishVersion == current):
		return nil, nil, false, fmt.Errorf("%s is deployed only when its %s annotation changes, which is %s now: give a new one with --publish-version", name, oam.AnnotationPublishVersion, current)
	case o.publishVersion != "":
		oam.SetPublishVersion(app, o.publishVersion)
	}
	after = app.DeepCopy()
	var opts []client.UpdateOption
	if o.dryRun {
		opts = append(opts, client.DryRunAll)
	}
	return before, after, true, f.Client().Update(ctx, app, opts...)
}

// hubVersion is the version of a template to use: the one asked for, if the hub has it, or its newest release. Somebody the
// hub does not say it to can still name a version, which admission checks.
func hubVersion(ctx context.Context, f velacmd.Factory, ns, name, version string) (string, error) {
	version = strings.TrimPrefix(version, "v")
	t, err := findTemplate(ctx, f, ns, name, version)
	switch {
	case kerrors.IsForbidden(err) && version != "":
		return version, nil
	case kerrors.IsForbidden(err):
		return "", fmt.Errorf("you may not read the hub's templates, so say which version with --version: %w", err)
	case err != nil:
		return "", err
	}
	return t.version, nil
}

// parameters are current with what the flags change.
func (o *templateInstall) parameters(current *runtime.RawExtension) (*runtime.RawExtension, error) {
	values, err := decodeParameters(current)
	if err != nil {
		return nil, err
	}
	for _, file := range o.files {
		raw, err := os.ReadFile(file) // #nosec G304 -- the user's own file
		if err != nil {
			return nil, err
		}
		if raw, err = yaml.YAMLToJSON(raw); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		more := map[string]any{}
		if err := json.Unmarshal(raw, &more); err != nil {
			return nil, fmt.Errorf("%s is not a set of parameters: %w", file, err)
		}
		mergeParameters(values, more)
	}
	for _, s := range o.set {
		if err := strvals.ParseInto(s, values); err != nil {
			return nil, fmt.Errorf("--set %s: %w", s, err)
		}
	}
	for _, s := range o.setString {
		if err := strvals.ParseIntoString(s, values); err != nil {
			return nil, fmt.Errorf("--set-string %s: %w", s, err)
		}
	}
	dropNulls(values)
	if len(values) == 0 {
		return nil, nil
	}
	raw, err := json.Marshal(values)
	return &runtime.RawExtension{Raw: raw}, err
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

func sameParameters(a, b *runtime.RawExtension) (bool, error) {
	x, err := decodeParameters(a)
	if err != nil {
		return false, err
	}
	y, err := decodeParameters(b)
	return reflect.DeepEqual(x, y), err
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
