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
	"slices"

	"github.com/spf13/cobra"

	commontypes "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/oam/appedit"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// partFlags are what the commands that add or edit a part of an Application take.
type partFlags struct {
	typ       string
	dependsOn []string
	values    params.Flags
}

// needsType refuses a script's command without the type of what it adds.
func (f *partFlags) needsType(cmd *cobra.Command) func(bool) error {
	return func(interactive bool) error {
		if err := notEmpty(cmd, "type")(nil); err != nil {
			return err
		}
		if f.typ == "" && !interactive {
			return ui.Usagef("say which type it is of: --type <type>")
		}
		return nil
	}
}

// needsChange refuses a script's command that changes nothing.
func (f *partFlags) needsChange(cmd *cobra.Command) func(bool) error {
	return func(interactive bool) error {
		if interactive || slices.ContainsFunc([]string{"set", "values", "depends-on"}, cmd.Flags().Changed) {
			return nil
		}
		return ui.Usagef("nothing to change: add --set <name>=<value> or --values <file>")
	}
}

// componentEdits are the commands that change the components of an Application.
func componentEdits(c common.Args, streams cmdutil.IOStreams) []*cobra.Command {
	add := &cobra.Command{Use: "add", Short: "Add a component to an application.",
		Long: "Add a component to an application. In a terminal it asks for what is left out, with the form of the type. " +
			"What changes is shown first, and applies at once, unless the application deploys only when it is published.",
		Example: "vela component add shop\nvela component add shop api --type webservice --set image=ghcr.io/acme/api:1.4.0 --depends-on db --yes"}
	of := &partFlags{}
	add.Flags().StringVar(&of.typ, "type", "", "the type of component, such as webservice")
	add.Flags().StringSliceVar(&of.dependsOn, "depends-on", nil, "the components that it waits for")
	of.values.AddTo(add.Flags())
	editsApp(add, c, streams, []string{"component"}, func(ctx context.Context, r *appEditor) error { return r.addComponent(ctx, of) }, of.needsType(add))

	edit := &cobra.Command{Use: "edit", Short: "Change a component of an application.",
		Long: "Change the parameters of a component, or what it waits for. In a terminal, with nothing given, you pick what to change in the form of its type. " +
			"What changes is shown first, and applies at once, unless the application deploys only when it is published.",
		Example: "vela component edit shop api\nvela component edit shop api --set image=ghcr.io/acme/api:1.5.0 --yes\nvela component edit shop api --depends-on db,cache --yes"}
	to := &partFlags{}
	edit.Flags().StringSliceVar(&to.dependsOn, "depends-on", nil, "the components that it waits for, in place of those it does now; '' for none")
	to.values.AddTo(edit.Flags())
	editsApp(edit, c, streams, []string{"component"}, func(ctx context.Context, r *appEditor) error { return r.editComponent(ctx, to) }, to.needsChange(edit))

	remove := &cobra.Command{Use: "delete", Short: "Delete a component of an application, with what it runs.",
		Long:    "Delete a component of an application, with its traits and what they run. One that another component, a policy or a step uses is not deleted.",
		Example: "vela component delete shop api\nvela component delete shop api --yes"}
	editsApp(remove, c, streams, []string{"component"}, func(ctx context.Context, r *appEditor) error {
		name, err := r.part(ctx, 1, "component", r.componentOptions())
		if err != nil {
			return err
		}
		return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error { return appedit.RemoveComponent(spec, name) },
			fmt.Sprintf("Delete component %s of %s, with what it runs?", name, r.app.Name), fmt.Sprintf("Component %s is deleted from %s.", name, r.app.Name))
	})
	return []*cobra.Command{add, edit, remove}
}

func (r *appEditor) addComponent(ctx context.Context, f *partFlags) error {
	r.values = &f.values
	name, err := r.newName(ctx, 1, func(name string) error {
		return appedit.AddComponent(r.app.Spec.DeepCopy(), commontypes.ApplicationComponent{Name: name, DependsOn: f.dependsOn})
	})
	if err != nil {
		return err
	}
	typ, err := r.pickType(ctx, partComponent, f.typ)
	if err != nil {
		return err
	}
	if err := r.checkUsable(ctx, partComponent, typ); err != nil {
		return err
	}
	properties, err := r.fill(ctx, partComponent, typ, form.ModeNew, nil)
	if err != nil {
		return err
	}
	if !appedit.Deploys(&r.app.Spec) && len(appedit.StepsFor(&r.app.Spec, name)) == 0 {
		r.Notef("No step of the workflow deploys %s yet. To add one: vela workflow step add %s", name, r.app.Name)
	}
	return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error {
		return appedit.AddComponent(spec, commontypes.ApplicationComponent{Name: name, Type: typ, Properties: properties, DependsOn: f.dependsOn})
	}, fmt.Sprintf("Add component %s to %s?", name, r.app.Name), fmt.Sprintf("Component %s is added to %s.", name, r.app.Name))
}

func (r *appEditor) editComponent(ctx context.Context, f *partFlags) error {
	r.values = &f.values
	name, err := r.part(ctx, 1, "component", r.componentOptions())
	if err != nil {
		return err
	}
	is, err := appedit.Component(&r.app.Spec, name)
	if err != nil {
		return err
	}
	waits := r.cmd.Flags().Changed("depends-on")
	if waits {
		if err := appedit.DependOn(r.app.Spec.DeepCopy(), name, f.dependsOn); err != nil {
			return ui.Exit(ui.CodeUsage, "%w", err)
		}
	}
	properties := is.Properties
	if !waits || len(f.values.Sets)+len(f.values.Files) > 0 {
		if properties, err = r.fill(ctx, partComponent, is.Type, form.ModeEdit, is.Properties); err != nil {
			return err
		}
	}
	return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error {
		if waits {
			if err := appedit.DependOn(spec, name, f.dependsOn); err != nil {
				return err
			}
		}
		to, err := appedit.Component(spec, name)
		if err == nil {
			to.Properties = properties
		}
		return err
	}, fmt.Sprintf("Change component %s of %s?", name, r.app.Name), fmt.Sprintf("Component %s of %s is changed.", name, r.app.Name))
}

// traitEdits are the commands that change the traits of an Application's components.
func traitEdits(c common.Args, streams cmdutil.IOStreams) []*cobra.Command {
	parts := []string{"component", "trait"}
	add := &cobra.Command{Use: "add", Short: "Add a trait to a component of an application.",
		Long: "Add a trait to a component of an application. In a terminal it asks for what is left out, offering the traits that go with the component. " +
			"What changes is shown first, and applies at once, unless the application deploys only when it is published.",
		Example: "vela trait add shop api\nvela trait add shop api scaler --set replicas=3 --yes"}
	of := &partFlags{}
	of.values.AddTo(add.Flags())
	editsApp(add, c, streams, parts, func(ctx context.Context, r *appEditor) error { return r.addTrait(ctx, of) })

	edit := &cobra.Command{Use: "edit", Short: "Change a trait of a component.",
		Long: "Change the parameters of a trait. In a terminal, with nothing given, you pick what to change in the form of its type. " +
			"What changes is shown first, and applies at once, unless the application deploys only when it is published.",
		Example: "vela trait edit shop api\nvela trait edit shop api scaler --set replicas=5 --yes"}
	to := &partFlags{}
	to.values.AddTo(edit.Flags())
	editsApp(edit, c, streams, parts, func(ctx context.Context, r *appEditor) error { return r.editTrait(ctx, to) }, to.needsChange(edit))

	remove := &cobra.Command{Use: "delete", Short: "Delete a trait of a component.",
		Example: "vela trait delete shop api scaler\nvela trait delete shop api scaler --yes"}
	editsApp(remove, c, streams, parts, func(ctx context.Context, r *appEditor) error {
		component, is, err := r.trait(ctx)
		if err != nil {
			return err
		}
		return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error { return appedit.RemoveTrait(spec, component, is.Type) },
			fmt.Sprintf("Delete trait %s of %s in %s?", is.Type, component, r.app.Name), fmt.Sprintf("Trait %s of %s in %s is deleted.", is.Type, component, r.app.Name))
	})
	return []*cobra.Command{add, edit, remove}
}

// trait is the trait that the command names, or that is picked, and the component it is on.
func (r *appEditor) trait(ctx context.Context) (string, *commontypes.ApplicationTrait, error) {
	var with []ui.Option
	for i, o := range r.componentOptions() {
		if len(r.app.Spec.Components[i].Traits) > 0 {
			with = append(with, o)
		}
	}
	if len(with) == 0 && len(r.args) < 3 {
		return "", nil, fmt.Errorf("no component of %s has a trait", r.app.Name)
	}
	name, err := r.part(ctx, 1, "component", with)
	if err != nil {
		return "", nil, err
	}
	c, err := appedit.Component(&r.app.Spec, name)
	if err != nil {
		return "", nil, err
	}
	if len(c.Traits) == 0 {
		return "", nil, fmt.Errorf("component %s has no traits", name)
	}
	options := make([]ui.Option, len(c.Traits))
	for i, t := range c.Traits {
		options[i] = ui.Option{Value: t.Type}
	}
	typ, err := r.part(ctx, 2, "trait", options)
	if err != nil {
		return "", nil, err
	}
	t, err := appedit.Trait(c, typ)
	return name, t, err
}

func (r *appEditor) addTrait(ctx context.Context, f *partFlags) error {
	r.values = &f.values
	component, err := r.part(ctx, 1, "component", r.componentOptions())
	if err != nil {
		return err
	}
	on, err := appedit.Component(&r.app.Spec, component)
	if err != nil {
		return err
	}
	var options []ui.Option
	if len(r.args) < 3 {
		if options, err = r.typeOptions(ctx, partTrait, on.Type); err != nil {
			return err
		}
		options = slices.DeleteFunc(options, func(o ui.Option) bool {
			return slices.ContainsFunc(on.Traits, func(t commontypes.ApplicationTrait) bool { return appedit.SameType(t.Type, o.Value) })
		})
	}
	typ, err := r.part(ctx, 2, "trait", options)
	if err != nil {
		return err
	}
	if err := appedit.AddTrait(r.app.Spec.DeepCopy(), component, commontypes.ApplicationTrait{Type: typ}); err != nil {
		return err
	}
	if err := r.checkUsable(ctx, partTrait, typ); err != nil {
		return err
	}
	properties, err := r.fill(ctx, partTrait, typ, form.ModeNew, nil)
	if err != nil {
		return err
	}
	return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error {
		return appedit.AddTrait(spec, component, commontypes.ApplicationTrait{Type: typ, Properties: properties})
	}, fmt.Sprintf("Add trait %s to %s in %s?", typ, component, r.app.Name), fmt.Sprintf("Trait %s is added to %s in %s.", typ, component, r.app.Name))
}

func (r *appEditor) editTrait(ctx context.Context, f *partFlags) error {
	r.values = &f.values
	component, is, err := r.trait(ctx)
	if err != nil {
		return err
	}
	properties, err := r.fill(ctx, partTrait, is.Type, form.ModeEdit, is.Properties)
	if err != nil {
		return err
	}
	return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error {
		c, err := appedit.Component(spec, component)
		if err != nil {
			return err
		}
		to, err := appedit.Trait(c, is.Type)
		if err == nil {
			to.Properties = properties
		}
		return err
	}, fmt.Sprintf("Change trait %s of %s in %s?", is.Type, component, r.app.Name), fmt.Sprintf("Trait %s of %s in %s is changed.", is.Type, component, r.app.Name))
}

// policyEdits are the commands that change the policies of an Application.
func policyEdits(c common.Args, streams cmdutil.IOStreams) []*cobra.Command {
	add := &cobra.Command{Use: "add", Short: "Add a policy to an application.",
		Long: "Add a policy to an application. In a terminal it asks for what is left out, with the form of the type. " +
			"What changes is shown first, and applies at once, unless the application deploys only when it is published.",
		Example: "vela policy add shop\nvela policy add shop keep-data --type garbage-collect --values rules.yaml --yes"}
	of := &partFlags{}
	add.Flags().StringVar(&of.typ, "type", "", "the type of policy, such as topology")
	of.values.AddTo(add.Flags())
	editsApp(add, c, streams, []string{"policy"}, func(ctx context.Context, r *appEditor) error { return r.addPolicy(ctx, of) }, of.needsType(add))

	edit := &cobra.Command{Use: "edit", Short: "Change a policy of an application.",
		Long: "Change the parameters of a policy. In a terminal, with nothing given, you pick what to change in the form of its type. " +
			"What changes is shown first, and applies at once, unless the application deploys only when it is published.",
		Example: "vela policy edit shop eu\nvela policy edit shop eu --values eu.yaml --yes"}
	to := &partFlags{}
	to.values.AddTo(edit.Flags())
	editsApp(edit, c, streams, []string{"policy"}, func(ctx context.Context, r *appEditor) error { return r.editPolicy(ctx, to) }, to.needsChange(edit))

	remove := &cobra.Command{Use: "delete", Short: "Delete a policy of an application.",
		Long:    "Delete a policy of an application. One that a step of its workflow names is not deleted.",
		Example: "vela policy delete shop eu\nvela policy delete shop eu --yes"}
	editsApp(remove, c, streams, []string{"policy"}, func(ctx context.Context, r *appEditor) error {
		name, err := r.part(ctx, 1, "policy", r.policyOptions())
		if err != nil {
			return err
		}
		return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error { return appedit.RemovePolicy(spec, name) },
			fmt.Sprintf("Delete policy %s of %s?", name, r.app.Name), fmt.Sprintf("Policy %s is deleted from %s.", name, r.app.Name))
	})
	return []*cobra.Command{add, edit, remove}
}

func (r *appEditor) policyOptions() []ui.Option {
	out := make([]ui.Option, len(r.app.Spec.Policies))
	for i, p := range r.app.Spec.Policies {
		if out[i] = (ui.Option{Value: p.Name, Note: p.Type}); p.Name == "" {
			out[i] = ui.Option{Value: p.Type}
		}
	}
	return out
}

func (r *appEditor) addPolicy(ctx context.Context, f *partFlags) error {
	r.values = &f.values
	name, err := r.newName(ctx, 1, func(name string) error {
		return appedit.AddPolicy(r.app.Spec.DeepCopy(), v1beta1.AppPolicy{Name: name})
	})
	if err != nil {
		return err
	}
	typ, err := r.pickType(ctx, partPolicy, f.typ)
	if err != nil {
		return err
	}
	if err := r.checkUsable(ctx, partPolicy, typ); err != nil {
		return err
	}
	properties, err := r.fill(ctx, partPolicy, typ, form.ModeNew, nil)
	if err != nil {
		return err
	}
	if appedit.NeedsStep(&r.app.Spec, typ) {
		r.Notef("No step of the workflow uses %s yet: a deploy step has to name it before it does anything. To add one: vela workflow step add %s --type deploy", name, r.app.Name)
	}
	return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error {
		return appedit.AddPolicy(spec, v1beta1.AppPolicy{Name: name, Type: typ, Properties: properties})
	}, fmt.Sprintf("Add policy %s to %s?", name, r.app.Name), fmt.Sprintf("Policy %s is added to %s.", name, r.app.Name))
}

func (r *appEditor) editPolicy(ctx context.Context, f *partFlags) error {
	r.values = &f.values
	name, err := r.part(ctx, 1, "policy", r.policyOptions())
	if err != nil {
		return err
	}
	is, err := appedit.Policy(&r.app.Spec, name)
	if err != nil {
		return err
	}
	properties, err := r.fill(ctx, partPolicy, is.Type, form.ModeEdit, is.Properties)
	if err != nil {
		return err
	}
	return r.save(ctx, func(spec *v1beta1.ApplicationSpec) error {
		to, err := appedit.Policy(spec, name)
		if err == nil {
			to.Properties = properties
		}
		return err
	}, fmt.Sprintf("Change policy %s of %s?", name, r.app.Name), fmt.Sprintf("Policy %s of %s is changed.", name, r.app.Name))
}
