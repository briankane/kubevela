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
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/appedit"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// appEditor changes one Application, as the person or in a role they assume.
type appEditor struct {
	*operationRunner

	ns  string
	app *v1beta1.Application
	// publish is the version to deploy the change as.
	publish string
	// picked is set where part of the command was asked for.
	picked bool
	// defs are the definitions the project may use, once read.
	defs []appDefinition
}

// editsApp makes cmd one that changes an Application, whose arguments are its name and then parts. It has run do it once
// the Application is read. checks are made first, of what is wrong with the command itself.
func editsApp(cmd *cobra.Command, c common.Args, streams cmdutil.IOStreams, parts []string, run func(context.Context, *appEditor) error, checks ...func(interactive bool) error) {
	onApp(cmd, c, streams, parts, func(ctx context.Context, r *appEditor) error {
		if err := r.open(ctx); err != nil {
			return err
		}
		return run(ctx, r)
	}, checks...)
}

// onApp is editsApp for an Application that run reads, or makes.
func onApp(cmd *cobra.Command, c common.Args, streams cmdutil.IOStreams, parts []string, run func(context.Context, *appEditor) error, checks ...func(interactive bool) error) {
	use := cmd.Use
	cmd.Use += " [app]"
	usage := " <app>"
	for _, part := range parts {
		cmd.Use += " [" + part + "]"
		usage += " <" + part + ">"
	}
	cmd.Args = usageArgs(cobra.MaximumNArgs(len(parts) + 1))
	who := &acting{ends: true}
	who.addFlags(cmd)
	addNamespaceAndEnvArg(cmd)
	publish := cmd.Flags().String("publish-version", "", "deploy the change as this version, for an application that deploys only when it is published")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		r := &appEditor{publish: *publish, operationRunner: &operationRunner{UI: NewUI(streams), cmd: cmd, args: slices.Clone(args), from: c, who: who, values: &params.Flags{}}}
		who.repeat = r.again
		if err := notEmpty(cmd, "publish-version")(nil); err != nil {
			return err
		}
		if slices.Contains(args, "") {
			return ui.Usagef("a name must not be empty: %s%s", strings.TrimSuffix(cmd.CommandPath(), use)+use, usage)
		}
		if len(args) <= len(parts) && !r.Interactive() {
			missing := append([]string{"application"}, parts...)[len(args)]
			return ui.Usagef("say which %s: %s%s", missing, cmd.CommandPath(), usage)
		}
		for _, check := range checks {
			if err := check(r.Interactive()); err != nil {
				return err
			}
		}
		return run(contextOf(cmd), r)
	}
}

func appNeed(verb, ns, name string) assume.Need { return fleetNeed(verb, "applications", ns, name) }

// connect finds the hub and the namespace.
func (r *appEditor) connect() (err error) {
	if r.hub, err = r.from.GetClient(); err != nil {
		return errors.Wrap(err, "failed to get k8s client")
	}
	if r.ns, err = operationNamespace(r.cmd, r.from); err != nil {
		return err
	}
	if !r.cmd.Flags().Changed(Namespace) && !r.cmd.Flags().Changed("env") {
		// The line that says how to do it again is for any environment.
		return r.cmd.Flags().Set(Namespace, r.ns)
	}
	return nil
}

// open reads the Application that is named, or picked, and has the rest be done as whoever may change it.
func (r *appEditor) open(ctx context.Context) (err error) {
	if err := r.connect(); err != nil {
		return err
	}
	if len(r.args) == 0 {
		name, err := r.pickApp(ctx)
		if err != nil {
			return err
		}
		r.add(name)
	}
	name := r.args[0]
	needs := []assume.Need{appNeed("get", r.ns, name), appNeed("update", r.ns, name)}
	if r.who.role != "" {
		if err := r.may(ctx, needs...); err != nil {
			return err
		}
	}
	r.app = &v1beta1.Application{}
	read := func() error { return r.hub.Get(ctx, client.ObjectKey{Namespace: r.ns, Name: name}, r.app) }
	if err = read(); kerrors.IsForbidden(err) {
		if as := r.may(ctx, needs...); as != nil {
			return as
		}
		err = read()
	}
	if kerrors.IsNotFound(err) {
		return errors.Errorf("there is no application %s in %s", name, r.ns)
	}
	if err != nil {
		return notPermitted(err)
	}
	if err := appedit.Refuse(r.app, "config"); err != nil {
		return err
	}
	return r.may(ctx, needs...)
}

func (r *appEditor) pickApp(ctx context.Context) (string, error) {
	list := &v1beta1.ApplicationList{}
	read := func() error { return r.hub.List(ctx, list, client.InNamespace(r.ns)) }
	err := read()
	if kerrors.IsForbidden(err) {
		if as := r.may(ctx, appNeed("list", r.ns, ""), appNeed("get", r.ns, ""), appNeed("update", r.ns, "")); as != nil {
			return "", as
		}
		err = read()
	}
	if err != nil {
		return "", notPermitted(err)
	}
	var options []ui.Option
	for i := range list.Items {
		if app := &list.Items[i]; appedit.Refuse(app, "") == nil {
			options = append(options, ui.Option{Value: app.Name, Note: fmt.Sprintf("%d components", len(app.Spec.Components))})
		}
	}
	return r.Pick(ctx, "application", "", options)
}

// add is an argument that was asked for.
func (r *appEditor) add(arg string) {
	r.args, r.picked = append(r.args, arg), true
}

// part is the argument at i, or the one picked of options.
func (r *appEditor) part(ctx context.Context, i int, what string, options []ui.Option) (string, error) {
	if len(r.args) <= i {
		picked, err := r.Pick(ctx, what, "", options)
		if err != nil {
			return "", err
		}
		r.add(picked)
	}
	return r.args[i], nil
}

// newName is the argument at i, or the name that is typed for what is new.
func (r *appEditor) newName(ctx context.Context, i int, check func(string) error) (string, error) {
	if len(r.args) <= i {
		answers, err := r.Fill(ctx, []ui.Field{{Name: "name", Title: "Name", Kind: ui.KindString, Required: true, Check: func(v any) error { return check(fmt.Sprint(v)) }}}, map[string]any{})
		if err != nil {
			return "", err
		}
		r.add(fmt.Sprint(answers["name"]))
	}
	if err := check(r.args[i]); err != nil {
		return "", ui.Exit(ui.CodeUsage, "%w", err)
	}
	return r.args[i], nil
}

func (r *appEditor) componentOptions() []ui.Option {
	out := make([]ui.Option, len(r.app.Spec.Components))
	for i, c := range r.app.Spec.Components {
		out[i] = ui.Option{Value: c.Name, Note: c.Type}
	}
	return out
}

// fill gives the properties of a use of the definition that typ names: stored with what --set, --values or a form changes.
func (r *appEditor) fill(ctx context.Context, of definitionPart, typ string, mode form.Mode, stored *runtime.RawExtension) (*runtime.RawExtension, error) {
	asks, err := r.formOf(ctx, of, typ)
	if err != nil {
		return nil, err
	}
	given, err := r.values.Read(asks, r.In)
	if err != nil {
		return nil, err
	}
	was := propsOf(stored)
	set := len(r.values.Sets)+len(r.values.Files) > 0
	if len(asks) == 0 && !set && r.Interactive() {
		r.Notef("%s says nothing of its parameters: give any with --set or --values.", typ)
	}
	out := given
	if len(asks) > 0 {
		if out, err = (params.Form{Schema: asks, Mode: mode, Stored: was, Choices: formChoices(r.from, r.hub, r.ns)}).Fill(ctx, r.UI, given); err != nil {
			return nil, err
		}
	} else if mode == form.ModeEdit {
		out = over(was, given)
	}
	out, _ = withoutNulls(out).(map[string]any)
	r.remember(asks, was, given, out)
	var raw *runtime.RawExtension
	err = putProps(&raw, out)
	return raw, err
}

// remember keeps what a form was answered with, for the line that says how to do it again.
func (r *appEditor) remember(asks uischema.UISchema, was, given, now map[string]any) {
	r.asks, r.asked = asks, answered(was, given, now)
	r.picked = r.picked || len(r.asked) > 0
}

// answered are the values of now that are neither what was there nor given by a flag.
func answered(was, given, now map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range now {
		if _, flag := given[k]; !flag && !sameJSON(v, was[k]) {
			out[k] = v
		}
	}
	return out
}

// over is a copy of was with each value of is put over it.
func over(was, is map[string]any) map[string]any {
	out := runtime.DeepCopyJSON(was)
	for k, v := range is {
		a, okA := out[k].(map[string]any)
		b, okB := v.(map[string]any)
		if okA && okB {
			v = over(a, b)
		}
		out[k] = v
	}
	return out
}

func sameJSON(a, b any) bool {
	plain := func(v any) (out any) {
		raw, _ := json.Marshal(v)
		_ = json.Unmarshal(raw, &out)
		return out
	}
	return reflect.DeepEqual(plain(a), plain(b))
}

// withoutNulls is v without the fields that were emptied.
func withoutNulls(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, x := range v {
			if x != nil {
				out[k] = withoutNulls(x)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = withoutNulls(x)
		}
		return out
	}
	return v
}

// save has change made to the Application, once the hub has said that it would take it and the person agrees. done is what
// is said then.
func (r *appEditor) save(ctx context.Context, change func(*v1beta1.ApplicationSpec) error, question, done string) error {
	next := r.app.DeepCopy()
	if err := change(&next.Spec); err != nil {
		return err
	}
	version := oam.GetPublishVersion(r.app)
	changes := fleet.SpecChanges(r.app.Spec, next.Spec, false)
	if len(changes) == 0 && (r.publish == "" || r.publish == version) {
		r.Notef("Nothing to change.")
		return nil
	}
	if r.publish != "" {
		if r.publish == version {
			return ui.Usagef("%s is published as %s already: give another --publish-version", r.app.Name, version)
		}
		oam.SetPublishVersion(next, r.publish)
	}
	if err := r.update(ctx, next, client.DryRunAll); err != nil {
		return err
	}
	to := *r.UI
	to.Out = r.ErrOut
	_, _ = fmt.Fprint(to.Out, "\nIt changes\n")
	if err := to.Print(ui.FormatTable, nil, changeTable(changes, false)); err != nil {
		return err
	}
	deploys := "It deploys at once."
	waits := r.publish == "" && version != ""
	switch {
	case r.publish != "":
		deploys = fmt.Sprintf("It deploys at once, as version %s.", r.publish)
	case waits:
		deploys = fmt.Sprintf("It is saved, and deploys once %s is next published.", r.app.Name)
	}
	r.Notef("%s", deploys)
	if err := r.Confirm(ctx, question, ""); err != nil {
		return err
	}
	if err := r.update(ctx, next); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(r.Out, done)
	at := r.app.Name + " -n " + r.ns
	if waits {
		r.Notef("To deploy it: vela up %s --publish-version <version>", at)
	} else {
		r.Notef("To see how it goes: vela status %s", at)
	}
	r.sayAgain()
	return nil
}

// sayAgain says how to do the same without being asked.
func (r *appEditor) sayAgain() {
	if !r.picked && r.who.in == "" {
		return
	}
	args := r.again()
	if r.who.in != "" {
		args = append(args, r.who.roleFlags(r.who.in)...)
	}
	r.Repeat(r.cmd.CommandPath(), append(args, ui.Arg{Flag: "--yes"})...)
}

// update writes app, which was read as r.app. The controller writes an Application's status and metadata as it deploys, so a
// conflict is somebody's change only where the spec or the publish version is no longer what was read.
func (r *appEditor) update(ctx context.Context, app *v1beta1.Application, opts ...client.UpdateOption) error {
	err := r.hub.Update(ctx, app.DeepCopy(), opts...)
	for range 10 {
		if !kerrors.IsConflict(err) {
			break
		}
		now := &v1beta1.Application{}
		if err := r.hub.Get(ctx, client.ObjectKeyFromObject(app), now); err != nil {
			return err
		}
		if now.UID != r.app.UID || now.DeletionTimestamp != nil || oam.GetPublishVersion(now) != oam.GetPublishVersion(r.app) || !sameJSON(now.Spec, r.app.Spec) {
			break
		}
		now.Spec = *app.Spec.DeepCopy()
		if version := oam.GetPublishVersion(app); version != "" {
			oam.SetPublishVersion(now, version)
		}
		err = r.hub.Update(ctx, now, opts...)
	}
	switch {
	case kerrors.IsConflict(err):
		return errors.Errorf("application %s was changed meanwhile: do this again", app.Name)
	case kerrors.IsForbidden(err):
		// Admission's refusals are of this kind too, and are not about who asks.
		return r.notEnough(ctx, []assume.Need{appNeed("update", r.ns, app.Name)}, err)
	}
	return err
}
