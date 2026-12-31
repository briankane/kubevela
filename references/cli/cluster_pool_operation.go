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

	"github.com/pkg/errors"
	"github.com/spf13/cobra"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
)

// poolWhens are the points in a cluster's life that a pool runs Operations at, and what waits for them.
var poolWhens = []ui.Option{
	{Value: string(v1beta1.PoolJoin), Note: "before applications may be placed on it"},
	{Value: string(v1beta1.PoolBeforeUpdate), Note: "before it is changed in place"},
	{Value: string(v1beta1.PoolAfterUpdate), Note: "after it is changed in place, before the next cluster is"},
	{Value: string(v1beta1.PoolBeforeRemove), Note: "before it goes"},
}

func whenOf(s string) (v1beta1.ClusterPoolOperationWhen, error) {
	names := make([]string, len(poolWhens))
	for i, o := range poolWhens {
		if names[i] = o.Value; o.Value == s {
			return v1beta1.ClusterPoolOperationWhen(s), nil
		}
	}
	return "", fmt.Errorf("is one of %s, not %q", strings.Join(names, ", "), s)
}

func (c poolCommands) operation() *cobra.Command {
	cmd := &cobra.Command{
		Use: "operation", Aliases: []string{"op"},
		Short: "Manage the Operations a pool runs on its clusters.",
		Long: "Manage the Operations that a pool runs on each of its clusters: as it joins, before and after it is changed in place, and before it goes. " +
			"The cluster waits for them. One that fails holds it until somebody restarts or skips the Operation. " +
			"Each is called by when it runs and its template, as in join/smoke-test.",
		Example: "vela cluster pool operation ls web\nvela cluster pool operation create web --when beforeRemove --template archive-logs --service-account ops --timeout 30m --yes",
		Args:    usageArgs(cobra.NoArgs),
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(c.operationList(), c.operationCreate(), c.operationEdit(), c.operationDelete())
	return cmd
}

func poolOperationTable(all []fleet.PoolOperation) ui.Table {
	out := ui.Table{Columns: []string{"WHEN", "TEMPLATE", "SERVICE ACCOUNT", "TIMEOUT", "SETS"}}
	for _, o := range all {
		timeout := ""
		if o.Timeout != nil {
			timeout = shortTime(o.Timeout)
		}
		out.Rows = append(out.Rows, []string{string(o.When), o.Template, o.ServiceAccount, timeout, strings.Join(o.Sets, ", ")})
	}
	return out
}

// poolRuns are the Operations that a pool ran on each cluster, named if there may be several, and those that failed and one waits for.
func poolRuns(ran map[string][]fleet.PoolRun, named bool) (out ui.Table, failed []string) {
	out.Columns = []string{"WHEN", "OPERATION", "RESULT", "MESSAGE"}
	if named {
		out.Columns = append([]string{"CLUSTER"}, out.Columns...)
	}
	for _, cluster := range slices.Sorted(maps.Keys(ran)) {
		for _, o := range ran[cluster] {
			row := []string{string(o.When), o.Operation, string(o.Result), o.Message}
			if named {
				row = append([]string{cluster}, row...)
			}
			out.Rows = append(out.Rows, row)
			if o.Waits && o.Result == v1beta1.PoolOperationFailed {
				failed = append(failed, o.Operation)
			}
		}
	}
	return out, failed
}

// sayFailed says how to go on after the Operations that a pool waits for and that failed.
func (r *fleetRun) sayFailed(all []string) {
	for _, name := range all {
		r.Notef("The pool waits for %[1]s: vela operation restart %[1]s -n %[2]s, or to go on without it vela operation skip %[1]s -n %[2]s", name, r.ns)
	}
}

func (c poolCommands) operationList() *cobra.Command {
	cmd := c.verb("list [pool]", "List the Operations a pool runs on its clusters.", "List the Operations that a pool runs on its clusters. What each sets is named, and not shown.", "vela cluster pool operation ls web")
	cmd.Aliases = []string{"ls"}
	addFleetOutputFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		name, err := r.pickSpec(ctx, c.kind, args, "operation ls")
		if err != nil {
			return err
		}
		f, err := fleet.Load(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		pool, err := f.FindPool(r.ns, name)
		if err != nil {
			return err
		}
		all := append([]fleet.PoolOperation{}, f.ShowPool(pool).Spec.Operations...)
		table := poolOperationTable(all)
		table.Empty = "Pool " + name + " runs no Operations."
		return r.Print(r.output, all, table)
	}, c.needsName("operation ls"))
}

// poolOperationFlags are what an Operation of a pool is, without being asked.
type poolOperationFlags struct {
	cmd                              *cobra.Command
	when, template, account, timeout string
	values                           params.Flags
}

func addPoolOperationFlags(cmd *cobra.Command) *poolOperationFlags {
	f := &poolOperationFlags{cmd: cmd}
	fs := cmd.Flags()
	fs.StringVar(&f.when, "when", "", "when it runs: join, beforeUpdate, afterUpdate or beforeRemove")
	fs.StringVar(&f.template, "template", "", "the OperationTemplate it runs")
	fs.StringVar(&f.account, "service-account", "", "the ServiceAccount that runs it")
	fs.StringVar(&f.timeout, "timeout", "", "how long it has before it is ended and fails, such as 30m; 0 for as long as it takes")
	f.values.AddTo(fs)
	return f
}

func (f *poolOperationFlags) given() bool {
	return slices.ContainsFunc([]string{"when", "template", "service-account", "timeout", "set", "values"}, f.cmd.Flags().Changed)
}

func (f *poolOperationFlags) check([]string) error {
	for _, name := range []string{"when", "template", "service-account", "timeout"} {
		if err := notEmpty(f.cmd, name)(nil); err != nil {
			return err
		}
	}
	return f.into(&v1beta1.ClusterPoolOperation{})
}

// into puts what the flags say on o, other than what its template is given.
func (f *poolOperationFlags) into(o *v1beta1.ClusterPoolOperation) error {
	var err error
	if f.when != "" {
		if o.When, err = whenOf(f.when); err != nil {
			return ui.Usagef("--when %w", err)
		}
	}
	if f.template != "" && f.template != o.Template {
		o.Template, o.Parameters = f.template, nil
	}
	if f.account != "" {
		o.ServiceAccountName = f.account
	}
	if f.timeout != "" {
		return setTimeout(o, "--timeout", f.timeout)
	}
	return nil
}

func setTimeout(o *v1beta1.ClusterPoolOperation, what, s string) error {
	o.Timeout = nil
	if s == "" || s == "0" {
		return nil
	}
	d, err := lengthOf(what, s)
	if err != nil {
		return ui.Usagef("%w", err)
	}
	if d.Duration > 0 {
		o.Timeout = d
	}
	return nil
}

// operationsOf reads --operation of `vela cluster pool create`.
func operationsOf(all []string) ([]v1beta1.ClusterPoolOperation, error) {
	var out []v1beta1.ClusterPoolOperation
	for _, s := range all {
		o := v1beta1.ClusterPoolOperation{}
		for _, pair := range strings.Split(s, ",") {
			key, value, _ := strings.Cut(pair, "=")
			var err error
			switch strings.TrimSpace(key) {
			case "when":
				if o.When, err = whenOf(value); err != nil {
					return nil, ui.Usagef("--operation: when %w", err)
				}
			case "template":
				o.Template = value
			case "service-account":
				o.ServiceAccountName = value
			case "timeout":
				if err := setTimeout(&o, "--operation: timeout", value); err != nil {
					return nil, err
				}
			default:
				return nil, ui.Usagef("--operation takes when, template, service-account and timeout as key=value, split by commas, not %q", pair)
			}
		}
		if missing := missingOfOperation(&o, ""); len(missing) > 0 {
			return nil, ui.Usagef("--operation %s is missing %s", s, strings.Join(missing, ", "))
		}
		out = append(out, o)
	}
	return out, nil
}

func missingOfOperation(o *v1beta1.ClusterPoolOperation, dashes string) (out []string) {
	for _, of := range [][2]string{{"when", string(o.When)}, {"template", o.Template}, {"service-account", o.ServiceAccountName}} {
		if of[1] == "" {
			out = append(out, dashes+of[0])
		}
	}
	return out
}

func (c poolCommands) operationVerb(verb, short, long, example string) *cobra.Command {
	return &cobra.Command{Use: verb + " [pool] [when/template]", Short: short, Long: long, Example: example, Args: usageArgs(cobra.MaximumNArgs(2))}
}

func poolOperationUsage(verb string) string {
	return "vela cluster pool operation " + verb + " <pool> <when>/<template>"
}

func (c poolCommands) needsOperation(verb string) func([]string) error {
	return func(args []string) error {
		if err := c.needs("pool", poolOperationUsage(verb))(args); err != nil || len(args) == 0 {
			return err
		}
		return c.needs("operation", poolOperationUsage(verb))(args[1:])
	}
}

// pickPoolOperation is the pool that args name, to change, and which of its Operations. What they leave out is asked for.
func (r *fleetRun) pickPoolOperation(ctx context.Context, args []string, verb string) (*poolChange, int, error) {
	p, err := r.poolToChange(ctx, args[:min(1, len(args))], "operation "+verb)
	if err != nil {
		return nil, 0, err
	}
	if len(p.spec.Operations) == 0 {
		return nil, 0, errors.Errorf("pool %s runs no Operations", p.pool.Name)
	}
	var names []string
	var options []ui.Option
	for _, o := range p.spec.Operations {
		name := fleet.ShowPoolOperation(o).Name()
		names, options = append(names, name), append(options, ui.Option{Value: name, Note: "as " + o.ServiceAccountName})
	}
	var name string
	if len(args) > 1 {
		name = args[1]
	} else if name, err = r.Pick(ctx, "operation", poolOperationUsage(verb), options); err != nil {
		return nil, 0, err
	}
	i := slices.Index(names, name)
	switch {
	case i < 0:
		return nil, 0, errors.Errorf("pool %s does not run %s: it runs %s", p.pool.Name, name, strings.Join(names, ", "))
	case slices.Contains(names[i+1:], name):
		return nil, 0, errors.Errorf("pool %[1]s runs %[2]s more than once: change it with vela cluster pool edit %[1]s", p.pool.Name, name)
	}
	return p, i, nil
}

func (c poolCommands) operationCreate() *cobra.Command {
	c.writing("update", "clusterpools")
	cmd := c.verb("create [pool]", "Have a pool run an Operation on its clusters.",
		"Have a pool run an Operation on each of its clusters, after those it runs at the same point already. It applies at once, and to what happens from now on: a cluster that has joined does not run what is for join. "+
			"The ServiceAccount needs what a person running it would. What is set may read $(context.cluster.name), $(context.cluster.index), $(context.cluster.labels.<label>) and $(context.pool.name).",
		"vela cluster pool operation create web\nvela cluster pool operation create web --when join --template smoke-test --service-account ops --set url='https://$(context.cluster.name).example.com' --yes")
	f := addPoolOperationFlags(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		p, err := r.poolToChange(ctx, args, "operation create")
		if err != nil {
			return err
		}
		o := v1beta1.ClusterPoolOperation{}
		asks, err := r.writePoolOperation(ctx, &o, f, false)
		if err != nil {
			return err
		}
		name := fleet.ShowPoolOperation(o).Name()
		if slices.ContainsFunc(p.spec.Operations, func(x v1beta1.ClusterPoolOperation) bool { return fleet.ShowPoolOperation(x).Name() == name }) {
			return errors.Errorf("pool %[1]s runs %[2]s already: vela cluster pool operation edit %[1]s %[2]s%[3]s", p.pool.Name, name, r.inNamespace())
		}
		p.spec.Operations = append(p.spec.Operations, o)
		if changed, err := r.changePool(ctx, p, fmt.Sprintf("Have pool %s run %s?", p.pool.Name, name)); err != nil || !changed {
			return err
		}
		again := []ui.Arg{{Value: p.pool.Name}, {Flag: "--when", Value: string(o.When)}, {Flag: "--template", Value: o.Template}, {Flag: "--service-account", Value: o.ServiceAccountName}}
		if o.Timeout != nil {
			again = append(again, ui.Arg{Flag: "--timeout", Value: shortTime(o.Timeout)})
		}
		r.repeat(c.kind, "operation create", append(again, setArgs("", asks, propsOf(o.Parameters))...)...)
		return nil
	}, f.check, c.needsName("operation create"))
}

func (c poolCommands) operationEdit() *cobra.Command {
	c.writing("update", "clusterpools")
	cmd := c.operationVerb("edit", "Change an Operation a pool runs on its clusters.", "Change an Operation that a pool runs on its clusters. What the flags do not name stays. "+
		"A cluster that waits for it, or for one that failed, has it run anew as it is now.",
		"vela cluster pool operation edit web join/smoke-test\nvela cluster pool operation edit web join/smoke-test --timeout 20m --yes")
	f := addPoolOperationFlags(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		p, i, err := r.pickPoolOperation(ctx, args, "edit")
		if err != nil {
			return err
		}
		name := fleet.ShowPoolOperation(p.spec.Operations[i]).Name()
		if _, err := r.writePoolOperation(ctx, &p.spec.Operations[i], f, true); err != nil {
			return err
		}
		is := fleet.ShowPoolOperation(p.spec.Operations[i]).Name()
		if slices.ContainsFunc(slices.Delete(slices.Clone(p.spec.Operations), i, i+1), func(x v1beta1.ClusterPoolOperation) bool { return fleet.ShowPoolOperation(x).Name() == is }) {
			return errors.Errorf("pool %s runs %s already", p.pool.Name, is)
		}
		_, err = r.changePool(ctx, p, fmt.Sprintf("Change %s of pool %s?", name, p.pool.Name))
		return err
	}, f.check, c.needsOperation("edit"), func([]string) error {
		if !f.given() && !NewUI(c.streams).Interactive() {
			return ui.Usagef("there is nothing to change: name it with a flag such as --timeout")
		}
		return nil
	})
}

func (c poolCommands) operationDelete() *cobra.Command {
	c.writing("update", "clusterpools")
	cmd := c.operationVerb("delete", "Have a pool no longer run an Operation.", "Have a pool no longer run an Operation on its clusters. One that waits for it goes on.", "vela cluster pool operation delete web join/smoke-test --yes")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		p, i, err := r.pickPoolOperation(ctx, args, "delete")
		if err != nil {
			return err
		}
		name := fleet.ShowPoolOperation(p.spec.Operations[i]).Name()
		p.spec.Operations = slices.Delete(p.spec.Operations, i, i+1)
		if changed, err := r.changePool(ctx, p, fmt.Sprintf("Have pool %s no longer run %s?", p.pool.Name, name)); err != nil || !changed {
			return err
		}
		r.repeat(c.kind, "operation delete", ui.Arg{Value: p.pool.Name}, ui.Arg{Value: name})
		return nil
	}, c.needsOperation("delete"))
}

// writePoolOperation puts what the flags or the person says on o, and returns what its template asks for.
func (r *fleetRun) writePoolOperation(ctx context.Context, o *v1beta1.ClusterPoolOperation, f *poolOperationFlags, edit bool) (uischema.UISchema, error) {
	template := o.Template
	if err := f.into(o); err != nil {
		return nil, err
	}
	asks := r.Interactive() && !(edit && f.given())
	if asks {
		if err := r.askPoolOperation(ctx, o, edit); err != nil {
			return nil, err
		}
	}
	if missing := missingOfOperation(o, "--"); len(missing) > 0 {
		return nil, ui.Usagef("missing %s", strings.Join(missing, ", "))
	}
	if !asks && len(f.values.Sets)+len(f.values.Files) == 0 && o.Template == template {
		return nil, nil
	}
	return r.setParameters(ctx, o.Template, &o.Parameters, &f.values, edit)
}

// askPoolOperation asks for what o has not or, in an edit, for what to change.
func (r *fleetRun) askPoolOperation(ctx context.Context, o *v1beta1.ClusterPoolOperation, edit bool) error {
	if o.When == "" {
		when, err := r.Pick(ctx, "when it runs", "", poolWhens)
		if err != nil {
			return err
		}
		o.When = v1beta1.ClusterPoolOperationWhen(when)
	}
	known := map[string]any{}
	var fields []ui.Field
	add := func(f ui.Field, is string) {
		if is != "" {
			if edit {
				f.Current = is
			} else {
				known[f.Name] = is
			}
		}
		fields = append(fields, f)
	}
	timeout := ""
	if o.Timeout != nil {
		timeout = shortTime(o.Timeout)
	}
	add(ui.Field{Name: "template", Title: "Runs", Description: "An OperationTemplate that runs against nothing in particular.", Kind: ui.KindString, Required: true, Options: r.templates(ctx, o.Template)}, o.Template)
	add(ui.Field{Name: "account", Title: "Service account", Description: "Who runs it.", Kind: ui.KindString, Required: true, Suggest: r.accounts(ctx)}, o.ServiceAccountName)
	add(ui.Field{Name: "timeout", Title: "Timeout", Description: "How long it has, such as 30m. Leave it empty for as long as it takes.", Kind: ui.KindString, Check: func(v any) error {
		return setTimeout(&v1beta1.ClusterPoolOperation{}, "it", fmt.Sprint(v))
	}}, timeout)
	said, err := r.Fill(ctx, fields, known)
	if err != nil {
		return err
	}
	if to := textOf(said, "template", o.Template); to != o.Template {
		o.Template, o.Parameters = to, nil
	}
	o.ServiceAccountName = textOf(said, "account", o.ServiceAccountName)
	if to, ok := said["timeout"]; ok {
		text, _ := to.(string)
		return setTimeout(o, "it", text)
	}
	return nil
}
