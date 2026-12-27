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
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
)

// sourceFields are what each type of source is given.
var sourceFields = map[v1beta1.ClusterPlaneTriggerSourceType][]ui.Field{
	v1beta1.PlaneTriggerSchedule: {
		{Name: "schedule", Title: "Schedule", Description: "Such as 0 2 * * *.", Kind: ui.KindString, Required: true},
		{Name: "timeZone", Title: "Time zone", Description: "Such as Europe/Dublin.", Kind: ui.KindString},
	},
	v1beta1.PlaneTriggerResource: {
		{Name: "apiVersion", Title: "API version", Description: "Of what is watched, on the hub.", Kind: ui.KindString, Required: true},
		{Name: "kind", Title: "Kind", Kind: ui.KindString, Required: true},
		{Name: "name", Title: "Name", Kind: ui.KindString},
		{Name: "matchingLabels", Title: "Matching labels", Kind: ui.KindObject, Advanced: true},
		{Name: "events", Title: "Events", Kind: ui.KindList, Items: ui.KindString, Advanced: true},
	},
}

func (c planeCommands) trigger() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "trigger",
		Short: "Manage what starts Operations on the clusters that have a plane.",
		Long: "Manage the triggers of a plane, which start an Operation on each cluster that has it, on a schedule or when something on the hub changes. " +
			"They are part of the plane: a change is kept unpublished, and is on clusters once the plane is published and rolled out.",
		Example: "vela plane trigger ls net\nvela plane trigger create net nightly --source cronjob --source-param 'schedule=0 2 * * *' --template backup --service-account ops --yes",
		Args:    usageArgs(cobra.NoArgs),
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(c.triggerList(), c.triggerShow(), c.triggerCreate(), c.triggerEdit(), c.triggerDelete())
	return cmd
}

func firesOn(t fleet.PlaneTrigger) string {
	out := []string{t.Type}
	for _, key := range []string{"schedule", "timeZone", "apiVersion", "kind", "name"} {
		if v, ok := t.Source[key]; ok {
			out = append(out, fmt.Sprint(v))
		}
	}
	return strings.Join(out, " ")
}

func cooldownOf(d *metav1.Duration) string {
	if d == nil {
		return ""
	}
	return d.Duration.String()
}

func triggerTable(all []fleet.PlaneTrigger) ui.Table {
	out := ui.Table{Columns: []string{"NAME", "FIRES ON", "STARTS", "SERVICE ACCOUNT", "COOLDOWN"}}
	for _, t := range all {
		out.Rows = append(out.Rows, []string{t.Name, firesOn(t), t.Template, t.ServiceAccount, cooldownOf(t.Cooldown)})
	}
	return out
}

func (c planeCommands) triggerList() *cobra.Command {
	cmd := c.verb("list [plane[@version]]", "List the triggers of a plane.", "List the triggers of a plane as it is written now, or of a version of it.",
		"vela plane trigger ls net\nvela plane trigger ls net@1.1.0 -o json")
	cmd.Aliases = []string{"ls"}
	addFleetOutputFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		arg, err := r.pickSpec(ctx, c.kind, args, "trigger ls")
		if err != nil {
			return err
		}
		all, err := r.triggersOf(ctx, arg)
		if err != nil {
			return err
		}
		table := triggerTable(all)
		table.Empty = "Plane " + arg + " has no triggers."
		return r.Print(r.output, all, table)
	}, c.needs("plane", "vela plane trigger ls <plane>"), c.checkVersioned)
}

func (r *fleetRun) triggersOf(ctx context.Context, arg string) ([]fleet.PlaneTrigger, error) {
	name, version, err := atVersion(fleet.KindPlane, arg)
	if err != nil {
		return nil, err
	}
	return fleet.PlaneTriggers(ctx, r.hub, r.ns, name, version)
}

// triggerVerb is a command of one trigger of a plane.
func (c planeCommands) triggerVerb(verb, short, long, example string) *cobra.Command {
	return &cobra.Command{Use: verb + " [plane] [trigger]", Short: short, Long: long, Example: example, Args: usageArgs(cobra.MaximumNArgs(2))}
}

// needsTrigger is an error where args leave out what there is nobody to ask for.
func (c planeCommands) needsTrigger(verb string) func([]string) error {
	return func(args []string) error {
		usage := "vela plane trigger " + verb + " <plane> <trigger>"
		if err := c.needs("plane", usage)(args); err != nil || len(args) == 0 {
			return err
		}
		return c.needs("trigger", usage)(args[1:])
	}
}

// pickTrigger asks for the plane and the trigger that args leave out.
func (r *fleetRun) pickTrigger(ctx context.Context, args []string, verb string) (plane, trigger string, all []fleet.PlaneTrigger, err error) {
	if plane, err = r.pickSpec(ctx, fleet.KindPlane, args[:min(1, len(args))], "trigger "+verb); err != nil {
		return "", "", nil, err
	}
	if all, err = r.triggersOf(ctx, plane); err != nil {
		return "", "", nil, err
	}
	if len(args) > 1 {
		trigger = args[1]
	} else {
		var of []ui.Option
		for _, t := range all {
			of = append(of, ui.Option{Value: t.Name, Note: firesOn(t)})
		}
		if trigger, err = r.Pick(ctx, "trigger", "vela plane trigger "+verb+" <plane> <trigger>", of); err != nil {
			return "", "", nil, err
		}
	}
	if !slices.ContainsFunc(all, func(t fleet.PlaneTrigger) bool { return t.Name == trigger }) {
		return "", "", nil, noTrigger(plane, trigger, all)
	}
	return plane, trigger, all, nil
}

func noTrigger(plane, trigger string, all []fleet.PlaneTrigger) error {
	if len(all) == 0 {
		return errors.Errorf("plane %s has no triggers", plane)
	}
	names := make([]string, len(all))
	for i, t := range all {
		names[i] = t.Name
	}
	return errors.Errorf("plane %s has no trigger %s: it has %s", plane, trigger, strings.Join(names, ", "))
}

func (c planeCommands) triggerShow() *cobra.Command {
	cmd := c.triggerVerb("show", "Show a trigger of a plane.", "Show a trigger of a plane as it is written now, or of a version of it. What it gives the Operation is named, and not shown.",
		"vela plane trigger show net nightly")
	addFleetOutputFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		_, name, all, err := r.pickTrigger(ctx, args, "show")
		if err != nil {
			return err
		}
		t := all[slices.IndexFunc(all, func(t fleet.PlaneTrigger) bool { return t.Name == name })]
		if r.output != ui.FormatTable {
			return r.Print(r.output, t, ui.Table{})
		}
		facts := [][2]string{{"Name", t.Name}, {"Fires on", t.Type}}
		for _, f := range sourceFields[v1beta1.ClusterPlaneTriggerSourceType(t.Type)] {
			if v, ok := t.Source[f.Name]; ok {
				text, isText := v.(string)
				if !isText {
					raw, _ := json.Marshal(v)
					text = string(raw)
				}
				facts = append(facts, [2]string{f.Title, text})
			}
		}
		r.facts(append(facts, [][2]string{{"Where", t.Filter}, {"Cooldown", cooldownOf(t.Cooldown)}, {"Starts", t.Template}, {"As", t.ServiceAccount}, {"Sets", strings.Join(t.Sets, ", ")}}...))
		return nil
	}, c.needsTrigger("show"), c.checkVersioned)
}

// triggerFlags are how a trigger is written without being asked.
type triggerFlags struct {
	cmd                                               *cobra.Command
	file, source, filter, cooldown, template, account string
	params                                            []string
	values                                            params.Flags
	// asks are the parameters of the template, once it is read.
	asks uischema.UISchema
}

func addTriggerFlags(cmd *cobra.Command) *triggerFlags {
	f := &triggerFlags{cmd: cmd}
	fs := cmd.Flags()
	fs.StringVarP(&f.file, flagFile, "f", "", "a YAML file of the trigger, as in spec.triggers of a plane, or - for stdin")
	fs.StringVar(&f.source, "source", "", "what fires it: cronjob or resource-watcher")
	fs.StringArrayVar(&f.params, "source-param", nil, "what the source is given as name=value, may be repeated: schedule and timeZone for a cronjob; apiVersion, kind, name, "+
		"matchingLabels.<label> and events, split by commas, for a resource-watcher")
	fs.StringVar(&f.filter, "filter", "", "fire only where this CUE, or CEL in $( ), is true of the event")
	fs.StringVar(&f.cooldown, "cooldown", "", "how long to ignore events after it fired, such as 1h; 0 for none")
	fs.StringVar(&f.template, "template", "", "the OperationTemplate to start")
	fs.StringVar(&f.account, "service-account", "", "the ServiceAccount that starts it")
	f.values.AddTo(fs)
	return f
}

var triggerFlagNames = []string{"source", "source-param", "filter", "cooldown", "template", "service-account", "set", "values"}

// given is whether any but --file is.
func (f *triggerFlags) given() bool {
	return slices.ContainsFunc(triggerFlagNames, f.cmd.Flags().Changed)
}

func (f *triggerFlags) check([]string) error {
	for _, name := range []string{flagFile, "source", "template", "service-account"} {
		if err := notEmpty(f.cmd, name)(nil); err != nil {
			return err
		}
	}
	if f.file != "" && f.given() {
		return ui.Usagef("-f is the whole trigger: leave out the flags that say parts of it")
	}
	if _, ok := sourceFields[v1beta1.ClusterPlaneTriggerSourceType(f.source)]; f.source != "" && !ok {
		return ui.Usagef("--source %s is not one of cronjob, resource-watcher", f.source)
	}
	return f.into(&v1beta1.ClusterPlaneTrigger{Source: v1beta1.ClusterPlaneTriggerSource{}}, false)
}

// into puts what the flags say on t, other than what its template is given. known is whether t's source is.
func (f *triggerFlags) into(t *v1beta1.ClusterPlaneTrigger, known bool) error {
	if to := v1beta1.ClusterPlaneTriggerSourceType(f.source); to != "" && to != t.Source.Type {
		t.Source = v1beta1.ClusterPlaneTriggerSource{Type: to}
	}
	if len(f.params) > 0 {
		if t.Source.Type == "" {
			if known {
				return ui.Usagef("--source-param needs --source")
			}
			return nil
		}
		props := propsOf(t.Source.Properties)
		for _, p := range f.params {
			if err := setSource(t.Source.Type, props, p); err != nil {
				return err
			}
		}
		if err := putProps(&t.Source.Properties, props); err != nil {
			return err
		}
	}
	if f.cmd.Flags().Changed("filter") {
		t.Filter = f.filter
	}
	if f.cooldown != "" {
		var err error
		if t.Cooldown, err = cooldown(f.cooldown); err != nil {
			return ui.Usagef("--%w", err)
		}
	}
	if f.template != "" && f.template != t.Operation.Template {
		t.Operation.Template, t.Operation.Parameters = f.template, nil
	}
	if f.account != "" {
		t.Operation.ServiceAccountName = f.account
	}
	return nil
}

func cooldown(s string) (*metav1.Duration, error) {
	d, err := time.ParseDuration(s)
	if err != nil || d < 0 {
		return nil, errors.Errorf("cooldown %s is not a length of time, such as 30m", s)
	}
	if d == 0 {
		return nil, nil
	}
	return &metav1.Duration{Duration: d}, nil
}

func propsOf(raw *runtime.RawExtension) map[string]any {
	out := map[string]any{}
	if raw != nil {
		_ = json.Unmarshal(raw.Raw, &out)
	}
	return out
}

func putProps(into **runtime.RawExtension, props map[string]any) error {
	if len(props) == 0 {
		*into = nil
		return nil
	}
	raw, err := json.Marshal(props)
	*into = &runtime.RawExtension{Raw: raw}
	return err
}

// setSource puts one --source-param on props. A value is taken as it is written, since a schedule and a label's name hold what
// --set would split at.
func setSource(of v1beta1.ClusterPlaneTriggerSourceType, props map[string]any, param string) error {
	name, value, ok := strings.Cut(param, "=")
	if !ok {
		return ui.Usagef("--source-param takes name=value, not %q", param)
	}
	key, label, labelled := strings.Cut(name, ".")
	i := slices.IndexFunc(sourceFields[of], func(f ui.Field) bool { return f.Name == key })
	if i < 0 || labelled != (key == "matchingLabels") || labelled && label == "" {
		names := make([]string, len(sourceFields[of]))
		for i, f := range sourceFields[of] {
			if names[i] = f.Name; f.Name == "matchingLabels" {
				names[i] += ".<label>"
			}
		}
		return ui.Usagef("a %s has no %s: it takes %s", of, name, strings.Join(names, ", "))
	}
	switch {
	case labelled:
		labels, _ := props[key].(map[string]any)
		if labels == nil {
			labels = map[string]any{}
		}
		if labels[label] = value; value == "" {
			delete(labels, label)
		}
		if props[key] = labels; len(labels) == 0 {
			delete(props, key)
		}
	case value == "":
		delete(props, key)
	case key == "events":
		var events []any
		for _, e := range strings.Split(value, ",") {
			events = append(events, strings.TrimSpace(e))
		}
		props[key] = events
	default:
		props[key] = value
	}
	return nil
}

func (c planeCommands) triggerCreate() *cobra.Command {
	c.writing("update", "clusterplanes")
	cmd := c.triggerVerb("create", "Add a trigger to a plane.",
		"Add a trigger to a plane. It is part of the plane's next version, and starts nothing until that is published and rolled out. "+
			"To give the template its parameters use --set or --values.",
		"vela plane trigger create net\nvela plane trigger create net nightly --source cronjob --source-param 'schedule=0 2 * * *' --template backup --service-account ops --set keep=3 --yes")
	f := addTriggerFlags(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		plane, err := r.pickSpec(ctx, c.kind, args[:min(1, len(args))], "trigger create")
		if err != nil {
			return err
		}
		is, err := r.toChange(ctx, c.kind, plane)
		if err != nil {
			return err
		}
		t := &v1beta1.ClusterPlaneTrigger{}
		if len(args) > 1 {
			t.Name = args[1]
		}
		if err := r.writeTrigger(ctx, t, f, false); err != nil {
			return err
		}
		spec := is.Spec.(v1beta1.ClusterPlaneSpec)
		if slices.ContainsFunc(spec.Triggers, func(o v1beta1.ClusterPlaneTrigger) bool { return o.Name == t.Name }) {
			return errors.Errorf("there is a trigger %s already: vela plane trigger edit %s %s%s", t.Name, plane, t.Name, r.inNamespace())
		}
		spec.Triggers = append(slices.Clone(spec.Triggers), *t)
		if err := r.askToSave(ctx, c.kind, plane, is, spec, fmt.Sprintf("Add trigger %s to plane %s? It is not published.", t.Name, plane),
			fmt.Sprintf("Trigger %s added to plane %s, and not published.", t.Name, plane)); err != nil {
			return err
		}
		if f.file == "" {
			r.repeat(c.kind, "trigger create", append([]ui.Arg{{Value: plane}, {Value: t.Name}}, triggerArgs(*t, f.asks)...)...)
		}
		return nil
	}, f.check, c.needs("plane", "vela plane trigger create <plane> <trigger>"), func(args []string) error {
		if f.file == "" && len(args) == 1 {
			return c.needs("trigger", "vela plane trigger create <plane> <trigger>")(nil)
		}
		return nil
	})
}

func (c planeCommands) triggerEdit() *cobra.Command {
	c.writing("update", "clusterplanes")
	cmd := c.triggerVerb("edit", "Change a trigger of a plane.",
		"Change a trigger of a plane. What the flags do not name stays. The change is part of the plane's next version, and not published.",
		"vela plane trigger edit net nightly\nvela plane trigger edit net nightly --source-param 'schedule=0 3 * * *' --yes")
	f := addTriggerFlags(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		plane, name, _, err := r.pickTrigger(ctx, args, "edit")
		if err != nil {
			return err
		}
		is, err := r.toChange(ctx, c.kind, plane)
		if err != nil {
			return err
		}
		spec := is.Spec.(v1beta1.ClusterPlaneSpec)
		spec.Triggers = slices.Clone(spec.Triggers)
		i := slices.IndexFunc(spec.Triggers, func(o v1beta1.ClusterPlaneTrigger) bool { return o.Name == name })
		if i < 0 {
			return errors.Errorf("plane %s has no trigger %s", plane, name)
		}
		t := spec.Triggers[i].DeepCopy()
		if err := r.writeTrigger(ctx, t, f, true); err != nil {
			return err
		}
		spec.Triggers[i] = *t
		return r.askToSave(ctx, c.kind, plane, is, spec, fmt.Sprintf("Change trigger %s of plane %s? It is not published.", name, plane),
			fmt.Sprintf("Trigger %s of plane %s changed, and not published.", name, plane))
	}, f.check, c.needsTrigger("edit"), func([]string) error {
		if f.file == "" && !f.given() && !NewUI(c.streams).Interactive() {
			return ui.Usagef("there is nothing to change: name it with a flag such as --source-param, or -f <file>")
		}
		return nil
	})
}

func (c planeCommands) triggerDelete() *cobra.Command {
	c.writing("update", "clusterplanes")
	cmd := c.triggerVerb("delete", "Remove a trigger from a plane.", "Remove a trigger from a plane. Clusters have it until the plane is published and rolled out without it.",
		"vela plane trigger delete net nightly --yes")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		plane, name, _, err := r.pickTrigger(ctx, args, "delete")
		if err != nil {
			return err
		}
		is, err := r.toChange(ctx, c.kind, plane)
		if err != nil {
			return err
		}
		spec := is.Spec.(v1beta1.ClusterPlaneSpec)
		spec.Triggers = slices.DeleteFunc(slices.Clone(spec.Triggers), func(o v1beta1.ClusterPlaneTrigger) bool { return o.Name == name })
		if err := r.askToSave(ctx, c.kind, plane, is, spec, fmt.Sprintf("Remove trigger %s from plane %s? It is not published.", name, plane),
			fmt.Sprintf("Trigger %s removed from plane %s, and not published.", name, plane)); err != nil {
			return err
		}
		r.repeat(c.kind, "trigger delete", ui.Arg{Value: plane}, ui.Arg{Value: name})
		return nil
	}, c.needsTrigger("delete"))
}

// writeTrigger puts what the file, the flags or the person says on t.
func (r *fleetRun) writeTrigger(ctx context.Context, t *v1beta1.ClusterPlaneTrigger, f *triggerFlags, edit bool) error {
	if f.file != "" {
		raw, err := r.readFile(f.file)
		if err != nil {
			return err
		}
		is := &v1beta1.ClusterPlaneTrigger{}
		if err := strictly(raw, is); err != nil {
			return err
		}
		if t.Name != "" && is.Name != t.Name {
			return ui.Usagef("the file is of %s, not %s", is.Name, t.Name)
		}
		*t = *is
		return nil
	}
	before := *t.DeepCopy()
	if err := f.into(t, true); err != nil {
		return err
	}
	asks := r.Interactive() && !(edit && f.given())
	if asks {
		if err := r.askTrigger(ctx, t, edit); err != nil {
			return err
		}
	}
	if err := missingOf(t); err != nil {
		return err
	}
	if !asks && len(f.values.Sets)+len(f.values.Files) == 0 && t.Operation.Template == before.Operation.Template {
		return nil
	}
	return r.setTemplate(ctx, t, f, edit)
}

// missingOf is an error where t has not what every trigger needs.
func missingOf(t *v1beta1.ClusterPlaneTrigger) error {
	var out []string
	need := func(flag, value string) {
		if value == "" {
			out = append(out, flag)
		}
	}
	need("--source", string(t.Source.Type))
	props := propsOf(t.Source.Properties)
	for _, f := range sourceFields[t.Source.Type] {
		if _, ok := props[f.Name]; f.Required && !ok {
			out = append(out, "--source-param "+f.Name+"=...")
		}
	}
	need("--template", t.Operation.Template)
	need("--service-account", t.Operation.ServiceAccountName)
	if len(out) > 0 {
		return ui.Usagef("missing %s", strings.Join(out, ", "))
	}
	return nil
}

// askTrigger asks for what t has not or, in an edit, for what to change.
func (r *fleetRun) askTrigger(ctx context.Context, t *v1beta1.ClusterPlaneTrigger, edit bool) error {
	if t.Name == "" {
		name, err := r.newName(ctx, nil)
		if err != nil {
			return err
		}
		t.Name = name
	}
	if t.Source.Type == "" {
		of, err := r.Pick(ctx, "fires on", "", []ui.Option{{Value: string(v1beta1.PlaneTriggerSchedule), Note: "a schedule"}, {Value: string(v1beta1.PlaneTriggerResource), Note: "something on the hub changes"}})
		if err != nil {
			return err
		}
		t.Source.Type = v1beta1.ClusterPlaneTriggerSourceType(of)
	}
	props := propsOf(t.Source.Properties)
	known := map[string]any{}
	var fields []ui.Field
	// In an edit each opens at what it is. Otherwise what a flag gave is not asked for.
	add := func(f ui.Field, is any) {
		if is != nil && is != "" {
			if edit {
				f.Current = is
			} else {
				known[f.Name] = is
			}
		}
		fields = append(fields, f)
	}
	for _, f := range sourceFields[t.Source.Type] {
		is := props[f.Name]
		f.Name = "source." + f.Name
		add(f, is)
	}
	add(ui.Field{Name: "template", Title: "Starts", Description: "An OperationTemplate that runs against nothing in particular.", Kind: ui.KindString, Required: true, Options: r.templates(ctx, t.Operation.Template)}, t.Operation.Template)
	add(ui.Field{Name: "account", Title: "Service account", Description: "Who starts it.", Kind: ui.KindString, Required: true, Suggest: r.accounts(ctx)}, t.Operation.ServiceAccountName)
	add(ui.Field{Name: "filter", Title: "Filter", Description: "Fire only where this CUE, or CEL in $( ), is true of the event.", Kind: ui.KindString, Advanced: true}, t.Filter)
	add(ui.Field{Name: "cooldown", Title: "Cooldown", Description: "How long to ignore events after it fired, such as 1h.", Kind: ui.KindString, Advanced: true, Check: func(v any) error {
		_, err := cooldown(fmt.Sprint(v))
		return err
	}}, cooldownOf(t.Cooldown))
	said, err := r.Fill(ctx, fields, known)
	if err != nil {
		return err
	}
	text := func(v any) string {
		s, _ := v.(string)
		return s
	}
	for name, v := range said {
		if of, ok := strings.CutPrefix(name, "source."); ok {
			if props[of] = v; v == nil {
				delete(props, of)
			}
			continue
		}
		switch name {
		case "template":
			if text(v) != t.Operation.Template {
				t.Operation.Template, t.Operation.Parameters = text(v), nil
			}
		case "account":
			t.Operation.ServiceAccountName = text(v)
		case "filter":
			t.Filter = text(v)
		case "cooldown":
			if t.Cooldown = nil; text(v) != "" {
				if t.Cooldown, err = cooldown(text(v)); err != nil {
					return err
				}
			}
		}
	}
	return putProps(&t.Source.Properties, props)
}

// templates are the OperationTemplates that a trigger can start, or none where they can't be read. now is kept among them.
func (r *fleetRun) templates(ctx context.Context, now string) []ui.Option {
	all, err := opoperation.Offered(ctx, r.hub, r.ns, func(t *v2alpha1.OperationTemplate) (bool, error) {
		return opoperation.Scope(&t.Spec.Attach) == v2alpha1.OperationAttachScopeNone, nil
	})
	if err != nil {
		return nil
	}
	var out []ui.Option
	for _, t := range all {
		out = append(out, ui.Option{Value: t.Name, Note: t.Spec.Description})
	}
	if now != "" && len(out) > 0 && !slices.ContainsFunc(out, func(o ui.Option) bool { return o.Value == now }) {
		out = append(out, ui.Option{Value: now})
	}
	return out
}

func (r *fleetRun) accounts(ctx context.Context) []string {
	var all corev1.ServiceAccountList
	if err := r.hub.List(ctx, &all, client.InNamespace(r.ns)); err != nil {
		return nil
	}
	out := make([]string, len(all.Items))
	for i, a := range all.Items {
		out[i] = a.Name
	}
	slices.Sort(out)
	return out
}

// setTemplate gives t's template its parameters.
func (r *fleetRun) setTemplate(ctx context.Context, t *v1beta1.ClusterPlaneTrigger, f *triggerFlags, edit bool) error {
	of, err := opoperation.FindTemplate(ctx, r.hub, r.ns, t.Operation.Template)
	if err != nil {
		return errors.Wrapf(err, "OperationTemplate %s can't be read", t.Operation.Template)
	}
	if of.Spec.Parameters != nil {
		schemas, err := schema.GenerateParameterSchemas(ctx, of.Spec.Parameters.CUE)
		if err != nil {
			return errors.Wrapf(err, "the parameters of OperationTemplate %s can't be read", of.Name)
		}
		f.asks = schemas.UI
	}
	given, err := f.values.Read(f.asks, r.In)
	if err != nil {
		return err
	}
	mode := form.ModeNew
	if edit && t.Operation.Parameters != nil {
		mode = form.ModeEdit
	}
	set, err := (params.Form{Schema: f.asks, Mode: mode, Stored: propsOf(t.Operation.Parameters)}).Fill(ctx, r.UI, given)
	if err != nil {
		return err
	}
	return putProps(&t.Operation.Parameters, set)
}

// triggerArgs are the flags that say t, whose template asks for these parameters.
func triggerArgs(t v1beta1.ClusterPlaneTrigger, asks uischema.UISchema) []ui.Arg {
	out := []ui.Arg{{Flag: "--source", Value: string(t.Source.Type)}}
	props := propsOf(t.Source.Properties)
	for _, f := range sourceFields[t.Source.Type] {
		switch v := props[f.Name].(type) {
		case nil:
		case map[string]any:
			for _, label := range slices.Sorted(maps.Keys(v)) {
				out = append(out, ui.Arg{Flag: "--source-param", Value: fmt.Sprintf("%s.%s=%v", f.Name, label, v[label])})
			}
		case []any:
			all := make([]string, len(v))
			for i, x := range v {
				all[i] = fmt.Sprint(x)
			}
			out = append(out, ui.Arg{Flag: "--source-param", Value: f.Name + "=" + strings.Join(all, ",")})
		default:
			out = append(out, ui.Arg{Flag: "--source-param", Value: fmt.Sprintf("%s=%v", f.Name, v)})
		}
	}
	add := func(flag, value string) {
		if value != "" {
			out = append(out, ui.Arg{Flag: flag, Value: value})
		}
	}
	add("--filter", t.Filter)
	add("--cooldown", cooldownOf(t.Cooldown))
	add("--template", t.Operation.Template)
	add("--service-account", t.Operation.ServiceAccountName)
	return append(out, setArgs("", asks, propsOf(t.Operation.Parameters))...)
}
