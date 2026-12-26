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
	"io"
	"slices"
	"sort"
	"strings"
	"time"

	ctrlrec "github.com/kubevela/pkg/controller/reconciler"
	"github.com/olekukonko/tablewriter"
	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/duration"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velatypes "github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/apptrigger"
	velacommon "github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// triggerView is one of an Application's triggers: what it is, and how the
// controller last reported it.
type triggerView struct {
	App       string                           `json:"app,omitempty"`
	Namespace string                           `json:"namespace,omitempty"`
	Name      string                           `json:"name"`
	Source    string                           `json:"source"`
	When      string                           `json:"when"`
	Does      string                           `json:"does"`
	State     string                           `json:"state"`
	Spec      v1beta1.ApplicationTrigger       `json:"spec"`
	Status    *common.ApplicationTriggerStatus `json:"status,omitempty"`
}

// triggersOutput is `vela status --triggers -o`: an object, not a bare list,
// since jsonpath cannot address a bare list's items.
type triggersOutput struct {
	Name      string        `json:"name"`
	Namespace string        `json:"namespace"`
	Paused    bool          `json:"paused"`
	Triggers  []triggerView `json:"triggers"`
}

// triggerListOutput is `vela trigger ls -o`.
type triggerListOutput struct {
	Triggers []triggerView `json:"triggers"`
}

// triggerViews pairs each of app's spec.triggers with its status, in spec order. Those a template makes are known by
// their status alone, and come first.
func triggerViews(app *v1beta1.Application) []triggerView {
	byName := map[string]common.ApplicationTriggerStatus{}
	for _, st := range app.Status.Triggers {
		byName[st.Name] = st
	}
	out := make([]triggerView, 0, len(app.Spec.Triggers))
	if ref := app.Spec.Template; ref != nil {
		for _, st := range app.Status.Triggers {
			if slices.ContainsFunc(app.Spec.Triggers, func(t v1beta1.ApplicationTrigger) bool { return t.Name == st.Name }) {
				continue
			}
			t := v1beta1.ApplicationTrigger{Name: st.Name, Suspend: st.Suspended, FromTemplate: true}
			out = append(out, triggerView{Name: st.Name, Source: "template", When: ref.Name + " " + ref.Version, Does: "-",
				Spec: t, Status: &st, State: triggerState(t, &st)})
		}
	}
	for _, t := range app.Spec.Triggers {
		v := triggerView{
			Name:   t.Name,
			Source: t.Source.Type,
			When:   triggerWhen(t),
			Does:   triggerDoes(t),
			Spec:   t,
		}
		if st, ok := byName[t.Name]; ok {
			st := st
			v.Status = &st
		}
		v.State = triggerState(t, v.Status)
		out = append(out, v)
	}
	return out
}

// triggerWhen is what fires a trigger, in a few words.
func triggerWhen(t v1beta1.ApplicationTrigger) string {
	p := map[string]interface{}{}
	if t.Source.Properties != nil {
		_ = json.Unmarshal(t.Source.Properties.Raw, &p)
	}
	s := func(k string) string {
		if v, ok := p[k].(string); ok {
			return v
		}
		return ""
	}
	list := func(k string) string {
		items, _ := p[k].([]interface{})
		parts := make([]string, 0, len(items))
		for _, i := range items {
			parts = append(parts, fmt.Sprint(i))
		}
		return strings.Join(parts, ", ")
	}
	or := func(v, alt string) string {
		if v == "" {
			return alt
		}
		return v
	}
	switch t.Source.Type {
	case "resource-watcher":
		what := strings.TrimSpace(or(s("kind"), "?") + " " + s("name"))
		if ev := list("events"); ev != "" {
			return what + " (" + ev + ")"
		}
		return what
	case "cronjob":
		return strings.TrimSpace(s("schedule") + " " + s("timeZone"))
	case "application":
		return or(list("phases"), "any phase")
	case "helm-repository":
		return strings.TrimSpace(or(s("registry"), "?") + "/" + or(s("chart"), "?") + " " + s("version"))
	case "oci":
		at := ""
		if s("tag") != "" {
			at = ":" + s("tag")
		} else if s("version") != "" {
			at = " " + s("version")
		}
		return or(s("registry"), "?") + "/" + or(s("repository"), "?") + at
	case "git":
		return strings.TrimSpace(or(s("registry"), "?") + " " + or(s("ref"), s("version")))
	}
	return ""
}

// triggerDoes is what a trigger does, in a few words.
func triggerDoes(t v1beta1.ApplicationTrigger) string {
	props := map[string]interface{}{}
	if t.Action.Properties != nil {
		_ = json.Unmarshal(t.Action.Properties.Raw, &props)
	}
	if step, ok := props["step"].(string); ok && step != "" {
		return t.Action.Type + " " + step
	}
	if version, ok := props["version"].(string); ok && version != "" {
		return t.Action.Type + " to " + version
	}
	return t.Action.Type
}

// triggerState is a trigger's state in a word: Suspended, or how it last
// fired, or Watching before it has.
func triggerState(t v1beta1.ApplicationTrigger, st *common.ApplicationTriggerStatus) string {
	if t.Suspend || (st != nil && st.Suspended) {
		return "Suspended"
	}
	if st == nil {
		return "Pending"
	}
	switch st.LastResult {
	case "Succeeded":
		return "Fired"
	case "":
		return "Watching"
	}
	return st.LastResult
}

func triggerIndicator(state string) string {
	switch state {
	case "Fired", "Watching":
		return emojiSucceed
	case "Failed":
		return emojiFail
	case "Suspended", "Dropped":
		return emojiSkip
	}
	return emojiExecuting
}

// ago is how long before now t was, or "-".
func ago(t *metav1.Time, now time.Time) string {
	if t == nil {
		return "-"
	}
	if t.Time.After(now) {
		return "in " + duration.HumanDuration(t.Time.Sub(now))
	}
	return duration.HumanDuration(now.Sub(t.Time)) + " ago"
}

func lastFired(v triggerView, now time.Time) string {
	if v.Status == nil {
		return "-"
	}
	return ago(v.Status.LastFired, now)
}

func nextFire(v triggerView, now time.Time) string {
	if v.Status == nil {
		return "-"
	}
	return ago(v.Status.NextFire, now)
}

// printReconciliation says when the controller has stopped reconciling app,
// since everything else status shows is then as it was when it stopped.
func printReconciliation(ioStreams cmdutil.IOStreams, app *v1beta1.Application) {
	if ctrlrec.IsPaused(app) {
		ioStreams.Infof("Reconciliation is paused (%s=%s): status is as it was when paused, and changes wait. Resume with: vela app resume %s -n %s\n\n",
			ctrlrec.LabelPause, ctrlrec.ValueTrue, tl(app.Name), tl(app.Namespace))
	}
}

// printTriggersOverview is the Triggers section of `vela status`.
func printTriggersOverview(ioStreams cmdutil.IOStreams, app *v1beta1.Application, now time.Time) {
	views := triggerViews(app)
	if len(views) == 0 {
		return
	}
	ioStreams.Infof("Triggers:\n\n")
	table := newUITable()
	table.AddRow("  NAME", "WHEN", "DOES", "STATE", "LAST FIRED", "NEXT")
	for _, v := range views {
		table.AddRow("  "+tl(v.Name), tl(v.Source+": "+v.When), tl(v.Does),
			triggerIndicator(v.State)+" "+v.State, lastFired(v, now), nextFire(v, now))
	}
	ioStreams.Infof("%s\n", table.String())
	for _, v := range views {
		if v.Status != nil && v.State == "Failed" && v.Status.Message != "" {
			ioStreams.Infof("  %s: %s\n", tl(v.Name), tb(v.Status.Message))
		}
	}
	ioStreams.Infof("\n")
}

// printAppTriggers is `vela status --triggers`: each trigger, its last firings
// and what its source last found.
func printAppTriggers(c client.Client, namespace, appName, outputFormat string, out io.Writer, now time.Time) error {
	app, err := loadRemoteApplication(c, namespace, appName)
	if err != nil {
		return err
	}
	views := triggerViews(app)
	if outputFormat != "" {
		str, err := printObj(outputFormat, triggersOutput{Name: appName, Namespace: namespace, Paused: ctrlrec.IsPaused(app), Triggers: views})
		if err != nil {
			return err
		}
		_, err = out.Write([]byte(str))
		return err
	}
	if len(views) == 0 {
		fmt.Fprintf(out, "Application %s/%s has no triggers.\n", namespace, appName)
		return nil
	}
	fmt.Fprintf(out, "Triggers of %s/%s:\n\n", namespace, appName)
	if ctrlrec.IsPaused(app) {
		fmt.Fprintf(out, "Reconciliation is paused: triggers keep firing, but their status is as it was when paused; Events show the firings since.\n\n")
	}
	table := tablewriter.NewWriter(out)
	table.SetColWidth(60)
	table.SetHeader([]string{"NAME", "SOURCE", "WHEN", "DOES", "STATE", "LAST FIRED", "NEXT"})
	for _, v := range views {
		table.Append(termCells([]string{v.Name, v.Source, orDash(v.When), v.Does, v.State, lastFired(v, now), nextFire(v, now)}))
	}
	table.Render()
	for _, v := range views {
		if v.Status == nil {
			continue
		}
		st := v.Status
		obs := apptrigger.ObservedOf(*st)
		if len(st.History) == 0 && len(obs) == 0 && st.Message == "" {
			continue
		}
		fmt.Fprintf(out, "\n%s:\n", tl(v.Name))
		if st.Message != "" {
			fmt.Fprintf(out, "  Message: %s\n", tb(st.Message))
		}
		if len(obs) > 0 {
			keys := make([]string, 0, len(obs))
			for k := range obs {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			parts := make([]string, 0, len(keys))
			for _, k := range keys {
				parts = append(parts, k+"="+foundValue(obs[k]))
			}
			fmt.Fprintf(out, "  Last found: %s\n", tl(strings.Join(parts, " ")))
		}
		if len(st.History) > 0 {
			fmt.Fprintf(out, "  Last firings:\n")
			for _, f := range st.History {
				f := f
				line := fmt.Sprintf("    %s  %s %s", f.Time.UTC().Format("2006-01-02 15:04:05Z"), triggerIndicator(historyState(f.Result)), f.Result)
				if f.Message != "" {
					line += "  " + f.Message
				}
				fmt.Fprintln(out, tl(line))
			}
		}
	}
	return nil
}

func historyState(result string) string {
	if result == "Succeeded" {
		return "Fired"
	}
	return result
}

// TriggerCommandGroup is `vela trigger`: Application triggers across apps,
// and suspending or resuming one.
func TriggerCommandGroup(c velacommon.Args, order string, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "trigger",
		Short: "List, suspend and resume Application triggers.",
		Long:  "List the triggers Applications declare in spec.triggers, and suspend or resume one. An Application's own triggers, with their last firings, are in vela status APP --triggers.",
		Annotations: map[string]string{
			velatypes.TagCommandOrder: order,
			velatypes.TagCommandType:  velatypes.TypeCD,
		},
	}
	cmd.AddCommand(
		newTriggerListCommand(c),
		newTriggerSuspendCommand(c, ioStreams, true),
		newTriggerSuspendCommand(c, ioStreams, false),
	)
	return cmd
}

func newTriggerListCommand(c velacommon.Args) *cobra.Command {
	var all bool
	var outputFormat string
	cmd := &cobra.Command{
		Use:     "ls [APP]",
		Aliases: []string{"list"},
		Short:   "List Application triggers.",
		Long:    "List the triggers of every Application in a namespace, or in all of them, or of one Application: what fires each, what it does, and how it last fired.",
		Example: `  # Every trigger in the namespace
  vela trigger ls -n prod

  # Every trigger in the cluster, as JSON
  vela trigger ls -A -o json`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, namespace, err := triggerTarget(cmd, c)
			if err != nil {
				return err
			}
			if all {
				namespace = ""
			}
			app := ""
			if len(args) == 1 {
				app = args[0]
			}
			return listTriggers(cmd.Context(), cli, namespace, app, outputFormat, cmd.OutOrStdout(), time.Now())
		},
	}
	addNamespaceAndEnvArg(cmd)
	cmd.Flags().BoolVarP(&all, "all-namespaces", "A", false, "list triggers in all namespaces")
	cmd.Flags().StringVarP(&outputFormat, "output", "o", "", "output format. One of: (json, yaml, jsonpath)")
	return cmd
}

// listTriggers is `vela trigger ls`: namespace "" is every namespace, app ""
// every Application.
func listTriggers(ctx context.Context, c client.Reader, namespace, appName, outputFormat string, out io.Writer, now time.Time) error {
	apps := &v1beta1.ApplicationList{}
	if err := c.List(ctx, apps, client.InNamespace(namespace)); err != nil {
		return err
	}
	var views []triggerView
	for i := range apps.Items {
		app := &apps.Items[i]
		if appName != "" && app.Name != appName {
			continue
		}
		for _, v := range triggerViews(app) {
			v.App, v.Namespace = app.Name, app.Namespace
			views = append(views, v)
		}
	}
	sort.SliceStable(views, func(i, j int) bool {
		if views[i].Namespace != views[j].Namespace {
			return views[i].Namespace < views[j].Namespace
		}
		return views[i].App < views[j].App
	})
	if outputFormat != "" {
		if views == nil {
			views = []triggerView{}
		}
		str, err := printObj(outputFormat, triggerListOutput{Triggers: views})
		if err != nil {
			return err
		}
		_, err = out.Write([]byte(str))
		return err
	}
	if len(views) == 0 {
		fmt.Fprintln(out, "No triggers found.")
		return nil
	}
	table := newUITable()
	table.AddRow("NAMESPACE", "APP", "TRIGGER", "WHEN", "DOES", "STATE", "LAST FIRED")
	for _, v := range views {
		table.AddRow(tl(v.Namespace), tl(v.App), tl(v.Name), tl(v.Source+": "+v.When), tl(v.Does), v.State, lastFired(v, now))
	}
	fmt.Fprintln(out, table.String())
	return nil
}

func newTriggerSuspendCommand(c velacommon.Args, ioStreams cmdutil.IOStreams, suspend bool) *cobra.Command {
	verb, done := "suspend", "suspended"
	short := "Suspend an Application's trigger, so it stops firing."
	if !suspend {
		verb, done = "resume", "resumed"
		short = "Resume a suspended Application trigger."
	}
	return withNamespace(&cobra.Command{
		Use:     verb + " APP TRIGGER",
		Short:   short,
		Long:    short + " This sets spec.triggers[].suspend on the Application, so a GitOps tool applying the Application will set it back.",
		Example: fmt.Sprintf("  vela trigger %s checkout nightly -n prod", verb),
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, namespace, err := triggerTarget(cmd, c)
			if err != nil {
				return err
			}
			changed, err := apptrigger.SetSuspended(cmd.Context(), cli, types.NamespacedName{Namespace: namespace, Name: args[0]}, args[1], suspend)
			if err != nil {
				return err
			}
			if changed {
				ioStreams.Infof("Trigger %s of %s/%s %s.\n", tl(args[1]), tl(namespace), tl(args[0]), done)
			} else {
				ioStreams.Infof("Trigger %s of %s/%s is already %s.\n", tl(args[1]), tl(namespace), tl(args[0]), done)
			}
			return nil
		},
	})
}

// AppCommandGroup is `vela app`: pausing and resuming an Application's
// reconciliation.
func AppCommandGroup(c velacommon.Args, order string, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "app",
		Short: "Pause and resume an Application's reconciliation.",
		Annotations: map[string]string{
			velatypes.TagCommandOrder: order,
			velatypes.TagCommandType:  velatypes.TypeApp,
		},
	}
	cmd.AddCommand(newAppPauseCommand(c, ioStreams, true), newAppPauseCommand(c, ioStreams, false))
	return cmd
}

func newAppPauseCommand(c velacommon.Args, ioStreams cmdutil.IOStreams, pause bool) *cobra.Command {
	verb, done := "pause", "paused"
	short := "Stop the controller reconciling an Application."
	long := short + " Nothing is applied or garbage collected, and its status is not written, until it is resumed; its triggers keep firing. This sets the " +
		ctrlrec.LabelPause + " label, as the pause-reconciliation trigger action and VelaUX's Pause do."
	if !pause {
		verb, done = "resume", "resumed"
		short = "Let the controller reconcile a paused Application again."
		long = short + " This removes the " + ctrlrec.LabelPause + " label."
	}
	return withNamespace(&cobra.Command{
		Use:     verb + " APP",
		Short:   short,
		Long:    long,
		Example: fmt.Sprintf("  vela app %s checkout -n prod", verb),
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, namespace, err := triggerTarget(cmd, c)
			if err != nil {
				return err
			}
			changed, err := apptrigger.SetPaused(cmd.Context(), cli, types.NamespacedName{Namespace: namespace, Name: args[0]}, "", pause)
			if err != nil {
				return err
			}
			if changed {
				ioStreams.Infof("Reconciliation of %s/%s %s.\n", tl(namespace), tl(args[0]), done)
			} else {
				ioStreams.Infof("Reconciliation of %s/%s is already %s.\n", tl(namespace), tl(args[0]), done)
			}
			return nil
		},
	})
}

func withNamespace(cmd *cobra.Command) *cobra.Command {
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// triggerTarget is the client and namespace a trigger or app command acts in.
func triggerTarget(cmd *cobra.Command, c velacommon.Args) (client.Client, string, error) {
	cli, err := c.GetClient()
	if err != nil {
		return nil, "", err
	}
	namespace, err := GetFlagNamespace(cmd, c)
	if err != nil {
		return nil, "", err
	}
	if namespace == "" {
		namespace, err = GetNamespaceFromEnv(cmd, c)
	}
	return cli, namespace, err
}

// foundValue is one field of what a trigger found, as the CLI prints it: a
// string as it is, anything else as JSON.
func foundValue(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}
