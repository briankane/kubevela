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
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/duration"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// fleetRun is what each command on rollouts, blueprints and planes works with once it runs.
type fleetRun struct {
	*ui.UI

	hub client.Client
	// ns is where it looks, "" for every namespace.
	ns     string
	output string
}

// fleetCommands builds the commands, which share how they reach the hub and how they fail.
type fleetCommands struct {
	args    common.Args
	streams util.IOStreams
}

// usageArgs has a wrong number of arguments exit as wrong usage.
func usageArgs(check cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := check(cmd, args); err != nil {
			return ui.Usagef("%w", err)
		}
		return nil
	}
}

// needs is an error where args name nothing, and there is nobody to ask for it.
func (c fleetCommands) needs(what, usage string) func([]string) error {
	return func(args []string) error {
		if r := NewUI(c.streams); len(args) == 0 && !r.Interactive() {
			_, err := r.Pick(context.Background(), what, usage, nil)
			return err
		}
		return nil
	}
}

// ready gives cmd its --namespace, and has it do run on the hub once checks find that it was asked for correctly.
func (c fleetCommands) ready(cmd *cobra.Command, run func(ctx context.Context, r *fleetRun, args []string) error, checks ...func(args []string) error) *cobra.Command {
	cmd.Flags().StringP(FlagNamespace, "n", types.DefaultKubeVelaNS, "the namespace of the clusters and their blueprints")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		r := &fleetRun{UI: NewUI(c.streams)}
		var err error
		if r.ns, err = cmd.Flags().GetString(FlagNamespace); err != nil {
			return err
		}
		if r.ns == "" {
			return ui.Usagef("--namespace must not be empty")
		}
		if all := cmd.Flags().Lookup("all-namespaces"); all != nil && all.Changed && all.Value.String() == "true" {
			if cmd.Flags().Changed(FlagNamespace) {
				return ui.Usagef("--namespace and --all-namespaces can't be used together")
			}
			r.ns = ""
		}
		if o := cmd.Flags().Lookup("output"); o != nil {
			if r.output = o.Value.String(); !slices.Contains([]string{ui.FormatTable, ui.FormatJSON, ui.FormatYAML}, r.output) {
				return ui.Usagef("-o %s is not one of table, json, yaml", r.output)
			}
		}
		for _, check := range checks {
			if err := check(args); err != nil {
				return err
			}
		}
		if r.hub, err = c.args.GetClient(); err != nil {
			return errors.Wrap(err, "failed to get k8s client")
		}
		return fleetError(run(cmd.Context(), r, args))
	}
	return cmd
}

// notEmpty is an error where a flag is given empty, as from a variable that is not set.
func notEmpty(cmd *cobra.Command, flag string) func([]string) error {
	return func([]string) error {
		if f := cmd.Flags().Lookup(flag); f.Changed && f.Value.String() == "" {
			return ui.Usagef("--%s must not be empty", flag)
		}
		return nil
	}
}

func addOutputFlag(cmd *cobra.Command) {
	cmd.Flags().StringP("output", "o", ui.FormatTable, "how to answer: table, json or yaml")
}

func addAllNamespacesFlag(cmd *cobra.Command) {
	cmd.Flags().BoolP("all-namespaces", "A", false, "look in every namespace")
}

// refusal is what comes before the words of one of KubeVela's webhooks.
var refusal = regexp.MustCompile(`(?s)^admission webhook ".*?" denied the request: (?:[\w.\[\]]+: Forbidden: )?`)

// fleetError is err in words for whoever ran the command, with the code to exit with.
func fleetError(err error) error {
	var coded *ui.ExitError
	var gone *fleet.NotFoundError
	var invalid *fleet.InvalidSpecError
	switch {
	case err == nil, errors.As(err, &coded), errors.As(err, &gone):
		return err
	case meta.IsNoMatchError(err):
		return errors.New("cluster blueprints and rollouts are not installed on this hub: install or upgrade the vela-core chart, with the CRDs under its crds/")
	case refusal.MatchString(err.Error()):
		says := refusal.ReplaceAllString(err.Error(), "")
		if to, ok := strings.CutSuffix(says, "Set spec.breakRequirements to override"); ok {
			says = to + "To go ahead all the same, add --break-requirements"
		}
		return errors.New(says)
	case apierrors.IsForbidden(err), apierrors.IsUnauthorized(err):
		return ui.Exit(ui.CodeNotPermitted, "%w", err)
	case errors.As(err, &invalid), errors.Is(err, fleet.ErrPublishVersion):
		return ui.Usagef("%w", err)
	}
	return err
}

// versionOf is the version that revision is of blueprint, or revision itself where its name does not say.
func versionOf(blueprint, revision string) string {
	return cmp.Or(clusterrequires.VersionOf(blueprint, revision), revision)
}

func ago(t *metav1.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return duration.HumanDuration(time.Since(t.Time))
}

func (r *fleetRun) none(what string) string {
	if r.ns == "" {
		return "There are no " + what + "."
	}
	return fmt.Sprintf("There are no %s in %s.", what, r.ns)
}

// withNamespaces has each row say its namespace, where they are of every one.
func (r *fleetRun) withNamespaces(table ui.Table, of func(row int) string) ui.Table {
	if r.ns != "" {
		return table
	}
	table.Columns = append([]string{"NAMESPACE"}, table.Columns...)
	for i := range table.Rows {
		table.Rows[i] = append([]string{of(i)}, table.Rows[i]...)
	}
	return table
}

// facts says each that is known on a line of its own.
func (r *fleetRun) facts(of [][2]string) {
	width := 0
	for _, f := range of {
		if f[1] != "" {
			width = max(width, len(f[0]))
		}
	}
	for _, f := range of {
		if f[1] != "" {
			_, _ = fmt.Fprintf(r.Out, "%-*s  %s\n", width+1, f[0]+":", util.SanitizeTerminalLine(f[1]))
		}
	}
}

func (r *fleetRun) section(title string, table ui.Table) error {
	if len(table.Rows) == 0 {
		return nil
	}
	_, _ = fmt.Fprintf(r.Out, "\n%s\n", title)
	return r.Print(ui.FormatTable, nil, table)
}

// inNamespace is the flag that a command to run next needs.
func (r *fleetRun) inNamespace() string {
	if r.ns == types.DefaultKubeVelaNS {
		return ""
	}
	return " -n " + r.ns
}
