/*
 Copyright 2026. The KubeVela Authors.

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
	"strings"
	"time"

	"github.com/gosuri/uitable"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	types2 "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
	veloperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
)

// systemDefinitionNamespace is the fallback namespace OperationTemplates are
// also looked up in, mirroring the two-tier resolution used for
// ComponentDefinition et al.
const systemDefinitionNamespace = "vela-system"

// operationPollInterval is how often `vela operation run`/`restart`/`resume`/
// `suspend` poll status.phase while waiting for the Operation to reach the
// phase they care about.
const operationPollInterval = 2 * time.Second

const (
	// FlagStep command flag to specify a single workflow step, shared by
	// `vela operation restart`/`resume`/`suspend`.
	FlagStep = "step"
	// FlagOnly command flag to restart only the named step, without
	// cascading the reset to steps positioned after it.
	FlagOnly = "only"
	// FlagCluster command flag to specify the target cluster. Accepted but,
	// until multi-cluster dispatch lands, only "local" (or unset) is valid --
	// matches OperationSpec.Clusters' current single-cluster restriction.
	FlagCluster = "cluster"
	// FlagApplication specifies an Application target directly by
	// name, alongside --component.
	FlagApplication = "application"
)

// localCluster is the only cluster value accepted by --cluster so far,
// mirroring the controller's own single-cluster restriction
// (pkg/controller/core.oam.dev/v2alpha1/operation).
const localCluster = "local"

// NewOperationCommand groups the commands for the Operations KEP
// implementation (KEP 2.15).
//
// TODO(KEP 2.15): relies entirely on the caller's own RBAC. There is no
// permission-filtered discovery and no admission control yet -- do not run
// this against a shared cluster.
func NewOperationCommand(c common.Args, order string, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "operation",
		Aliases: []string{"op"},
		Short:   "Discover and invoke Operations against a Component.",
		Long: "Discover and invoke Operations against a Component. This command is a " +
			"work-in-progress implementation of the Operations KEP: it has no permission " +
			"model yet, relies entirely on your own RBAC, and should only be used against a " +
			"disposable namespace.",
		Annotations: map[string]string{
			types.TagCommandType:  types.TypeCD,
			types.TagCommandOrder: order,
		},
	}
	cmd.SetOut(ioStreams.Out)
	cmd.AddCommand(
		NewOperationListCommand(c, ioStreams),
		NewOperationRunCommand(c, ioStreams),
		NewOperationStatusCommand(c, ioStreams),
		NewOperationRestartCommand(c, ioStreams),
		NewOperationResumeCommand(c, ioStreams),
		NewOperationSuspendCommand(c, ioStreams),
		NewOperationTerminateCommand(c, ioStreams),
		NewOperationApproveCommand(c, ioStreams),
	)
	return cmd
}

// operationNamespace resolves the namespace an Operation subcommand should
// operate in: --namespace if given, else the current env's namespace.
// Shared by every subcommand below that takes an existing Operation by name.
func operationNamespace(cmd *cobra.Command, c common.Args) (string, error) {
	ns, err := GetFlagNamespace(cmd, c)
	if err != nil {
		return "", err
	}
	if ns != "" {
		return ns, nil
	}
	return GetNamespaceFromEnv(cmd, c)
}

// getOperationByName fetches an Operation by name in ns, translating a
// not-found error into a friendlier message.
func getOperationByName(ctx context.Context, k8sClient client.Client, ns, name string) (*v2alpha1.Operation, error) {
	op := &v2alpha1.Operation{}
	if err := k8sClient.Get(ctx, types2.NamespacedName{Namespace: ns, Name: name}, op); err != nil {
		if kerrors.IsNotFound(err) {
			return nil, fmt.Errorf("operation %q not found in namespace %q", name, ns)
		}
		return nil, errors.Wrap(err, "get operation")
	}
	return op, nil
}

// validateOperationClusterFlag rejects any --cluster value other than
// "local" (or unset) -- multi-cluster dispatch isn't implemented yet.
func validateOperationClusterFlag(cluster string) error {
	if cluster != "" && cluster != localCluster {
		return fmt.Errorf("--cluster only supports %q so far, got %q", localCluster, cluster)
	}
	return nil
}

// validateOperationTargetFlags rejects an explicitly-empty --component or
// --application (e.g. `--application=""`), which cobra makes
// indistinguishable from an omitted flag once read as a plain string --
// without this check, `list`/`run` would silently take the None-scope path
// instead of erroring on what was clearly meant as a value.
func validateOperationTargetFlags(cmd *cobra.Command, componentRef, appRef string) error {
	if cmd.Flags().Changed(FlagComponent) && componentRef == "" {
		return fmt.Errorf("--component must not be empty")
	}
	if cmd.Flags().Changed(FlagApplication) && appRef == "" {
		return fmt.Errorf("--application must not be empty")
	}
	return nil
}

// validateOperationRestartOnlyFlag rejects flag combinations `restart`
// doesn't support: --only without --step, and --only itself, since
// restartFromStep (pkg/workflow/operation) always cascades to every step
// positioned after the target -- there is no "reset just this one step,
// leave downstream steps alone" mode implemented yet. Failing loudly here
// beats silently performing that same cascading restart while --only
// claims to have prevented it.
func validateOperationRestartOnlyFlag(step string, only bool) error {
	if !only {
		return nil
	}
	if step == "" {
		return fmt.Errorf("--only requires --step")
	}
	return fmt.Errorf("--only is not implemented yet: restarting %q would still cascade to every step after it, the same as without --only", step)
}

// pollOperationUntilTerminal polls op's status.phase until it reaches a
// terminal phase, refreshing op in place, then prints it. Shared by
// `run`/`restart`/`resume` so "watch it finish" renders identically
// everywhere.
func pollOperationUntilTerminal(ctx context.Context, cmd *cobra.Command, k8sClient client.Client, op *v2alpha1.Operation) error {
	for {
		if err := k8sClient.Get(ctx, types2.NamespacedName{Namespace: op.Namespace, Name: op.Name}, op); err != nil {
			return errors.Wrap(err, "get operation")
		}
		if op.IsTerminal() {
			break
		}
		time.Sleep(operationPollInterval)
	}
	printOperationStatus(cmd, op)
	if op.Status.Phase != v2alpha1.OperationPhaseSucceeded {
		return fmt.Errorf("operation %q did not succeed: %s", op.Name, op.Status.Message)
	}
	return nil
}

// pollOperationUntilSuspended polls op's status.phase until it reaches
// Suspended -- IsTerminal() won't do, Suspended is deliberately non-terminal --
// or, failing that, any terminal phase (so a race against the workflow
// finishing on its own doesn't hang the CLI forever).
func pollOperationUntilSuspended(ctx context.Context, cmd *cobra.Command, k8sClient client.Client, op *v2alpha1.Operation) error {
	for {
		if err := k8sClient.Get(ctx, types2.NamespacedName{Namespace: op.Namespace, Name: op.Name}, op); err != nil {
			return errors.Wrap(err, "get operation")
		}
		if op.Status.Phase == v2alpha1.OperationPhaseSuspended || op.IsTerminal() {
			break
		}
		time.Sleep(operationPollInterval)
	}
	printOperationStatus(cmd, op)
	return nil
}

// askOperation asks KubeVela for action on op and waits until it is done, or refused.
func askOperation(ctx context.Context, k8sClient client.Client, op *v2alpha1.Operation, action v2alpha1.OperationAction, step string, force bool) error {
	if err := veloperation.Ask(ctx, k8sClient, op, action, step, force); err != nil {
		return err
	}
	asked := op.Status.Request
	for asked != nil && equality.Semantic.DeepEqual(op.Status.Request, asked) {
		time.Sleep(operationPollInterval)
		if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(op), op); err != nil {
			return errors.Wrap(err, "get operation")
		}
	}
	for i := len(op.Status.Attempts) - 1; asked != nil && i >= 0; i-- {
		done := op.Status.Attempts[i]
		if done.Action != asked.Action || done.By != asked.By || done.Step != asked.Step || !done.StartTime.Equal(asked.Time) {
			continue
		}
		if done.Refused != "" {
			return errors.New(done.Refused)
		}
		return nil
	}
	return fmt.Errorf("another request took its place, see `vela operation status %s`", op.Name)
}

// confirmForcedRestart asks whether to go on when KubeVela would refuse the restart but for its force, with KubeVela's
// own reason, which names the steps that would run again.
func confirmForcedRestart(ctx context.Context, k8sClient client.Client, op *v2alpha1.Operation, step string, in *UserInput, assumeYes bool) (bool, error) {
	try := func(force bool) error {
		return veloperation.Ask(ctx, k8sClient, op.DeepCopy(), v2alpha1.OperationActionRestart, step, force, client.DryRunAll)
	}
	if err := try(true); err != nil {
		return false, err
	}
	why := try(false)
	if why == nil {
		return true, nil
	}
	return in.AskBool(why.Error()+"\nRestart it all the same?", &UserInputOptions{AssumeYes: assumeYes}), nil
}

// NewOperationTerminateCommand creates the `vela operation terminate` command.
func NewOperationTerminateCommand(c common.Args, _ cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "terminate <name>",
		Short:   "End an Operation's run.",
		Long:    "End an Operation's run where it stands. The Operation is Cancelled, and what its steps have done stays done.",
		Example: "vela operation terminate restart-abc123",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			ns, err := operationNamespace(cmd, c)
			if err != nil {
				return err
			}
			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}
			op, err := getOperationByName(ctx, k8sClient, ns, args[0])
			if err != nil {
				return err
			}
			if err := askOperation(ctx, k8sClient, op, v2alpha1.OperationActionTerminate, "", false); err != nil {
				return errors.Wrap(err, "terminate operation")
			}
			printOperationStatus(cmd, op)
			return nil
		},
	}
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// NewOperationApproveCommand creates the `vela operation approve` command.
func NewOperationApproveCommand(c common.Args, _ cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "approve <name>",
		Short: "Approve an Operation that waits for it.",
		Long: "Let an Operation go on past the steps it waits for approval of. Nobody approves an Operation they created " +
			"or restarted, and it takes the approve verb on its template. See what it has done and what it waits for with " +
			"`vela operation status`.",
		Example: "vela operation approve failover-abc123",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			ns, err := operationNamespace(cmd, c)
			if err != nil {
				return err
			}
			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}
			op, err := getOperationByName(ctx, k8sClient, ns, args[0])
			if err != nil {
				return err
			}
			if err := askOperation(ctx, k8sClient, op, v2alpha1.OperationActionApprove, "", false); err != nil {
				return errors.Wrap(err, "approve operation")
			}
			printOperationStatus(cmd, op)
			return nil
		},
	}
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// NewOperationRestartCommand creates the `vela operation restart` command.
func NewOperationRestartCommand(c common.Args, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "restart <name>",
		Short: "Restart an Operation's workflow.",
		Long: "Restart an Operation's workflow, either from the beginning or from a specific step " +
			"with --step. Running again what has Succeeded, or a step whose definition does not say it is idempotent, " +
			"needs --force.",
		Example: "vela operation restart restart-abc123\nvela operation restart restart-abc123 --step backup",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			ns, err := operationNamespace(cmd, c)
			if err != nil {
				return err
			}
			step, err := cmd.Flags().GetString(FlagStep)
			if err != nil {
				return err
			}
			only, err := cmd.Flags().GetBool(FlagOnly)
			if err != nil {
				return err
			}
			force, err := cmd.Flags().GetBool("force")
			if err != nil {
				return err
			}
			cluster, err := cmd.Flags().GetString(FlagCluster)
			if err != nil {
				return err
			}
			if err := validateOperationClusterFlag(cluster); err != nil {
				return err
			}
			if err := validateOperationRestartOnlyFlag(step, only); err != nil {
				return err
			}
			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}
			op, err := getOperationByName(ctx, k8sClient, ns, args[0])
			if err != nil {
				return err
			}
			if force {
				if sure, err := confirmForcedRestart(ctx, k8sClient, op, step, NewUserInput(), assumeYes); err != nil {
					return errors.Wrap(err, "restart operation")
				} else if !sure {
					return nil
				}
			}
			if err := askOperation(ctx, k8sClient, op, v2alpha1.OperationActionRestart, step, force); err != nil {
				return errors.Wrap(err, "restart operation")
			}
			return pollOperationUntilTerminal(ctx, cmd, k8sClient, op)
		},
	}
	cmd.Flags().StringP(FlagStep, "s", "", "restart from this step onward, instead of the whole workflow")
	cmd.Flags().Bool("force", false, "restart even though the Operation Succeeded or a step is not safe to run again; asks first unless --yes")
	cmd.Flags().Bool(FlagOnly, false, "restart only the named step (requires --step), without cascading to downstream steps")
	cmd.Flags().String(FlagCluster, "", "the cluster to restart against (only \"local\" is supported so far)")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// NewOperationResumeCommand creates the `vela operation resume` command.
func NewOperationResumeCommand(c common.Args, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "resume <name>",
		Short:   "Resume a suspended Operation's workflow.",
		Long:    "Resume a suspended Operation's workflow, either entirely or from a specific step with --step.",
		Example: "vela operation resume restart-abc123",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			ns, err := operationNamespace(cmd, c)
			if err != nil {
				return err
			}
			step, err := cmd.Flags().GetString(FlagStep)
			if err != nil {
				return err
			}
			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}
			op, err := getOperationByName(ctx, k8sClient, ns, args[0])
			if err != nil {
				return err
			}
			if err := askOperation(ctx, k8sClient, op, v2alpha1.OperationActionResume, step, false); err != nil {
				return errors.Wrap(err, "resume operation")
			}
			return pollOperationUntilTerminal(ctx, cmd, k8sClient, op)
		},
	}
	cmd.Flags().StringP(FlagStep, "s", "", "resume from this step, instead of the whole workflow")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// NewOperationSuspendCommand creates the `vela operation suspend` command.
func NewOperationSuspendCommand(c common.Args, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "suspend <name>",
		Short:   "Suspend a running Operation's workflow.",
		Long:    "Suspend a running Operation's workflow, either entirely or from a specific step with --step.",
		Example: "vela operation suspend restart-abc123",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			ns, err := operationNamespace(cmd, c)
			if err != nil {
				return err
			}
			step, err := cmd.Flags().GetString(FlagStep)
			if err != nil {
				return err
			}
			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}
			op, err := getOperationByName(ctx, k8sClient, ns, args[0])
			if err != nil {
				return err
			}
			if err := askOperation(ctx, k8sClient, op, v2alpha1.OperationActionSuspend, step, false); err != nil {
				return errors.Wrap(err, "suspend operation")
			}
			return pollOperationUntilSuspended(ctx, cmd, k8sClient, op)
		},
	}
	cmd.Flags().StringP(FlagStep, "s", "", "suspend from this step, instead of the whole workflow")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// splitComponentRef parses the "<app>/<name>" shorthand shared by
// `vela operation list` and `vela operation run`.
func splitComponentRef(ref string) (app, name string, err error) {
	parts := strings.SplitN(ref, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("--component must be in the form <app>/<name>, got %q", ref)
	}
	return parts[0], parts[1], nil
}

// resolveComponentType looks up the ComponentDefinition type of a named
// component within an Application, straight from spec.components -- the CLI
// trusts the caller's own RBAC and does no further resolution.
func resolveComponentType(ctx context.Context, k8sClient client.Client, ns, appName, compName string) (string, error) {
	app := &v1beta1.Application{}
	if err := k8sClient.Get(ctx, types2.NamespacedName{Namespace: ns, Name: appName}, app); err != nil {
		return "", errors.Wrapf(err, "get application %q", appName)
	}
	for _, comp := range app.Spec.Components {
		if comp.Name == compName {
			return comp.Type, nil
		}
	}
	return "", fmt.Errorf("component %q not found in application %q", compName, appName)
}

// operationListMode is which kind of target `vela operation list` is
// discovering templates for -- exactly one of --component/--application, or
// neither (None-scope discovery).
type operationListMode int

const (
	operationListModeNone operationListMode = iota
	operationListModeComponent
	operationListModeApplication
)

// listAllowedOperationTemplates lists OperationTemplates in ns and (if
// different) vela-system, filtered by mode: Component mode keeps
// Component-scoped templates where allowedComponentTypes is empty or
// contains componentType; Application mode keeps Application-scoped
// templates whose selector (if any) matches app; None mode keeps
// None-scoped templates. Templates in ns take precedence over a same-named
// template in vela-system.
func listAllowedOperationTemplates(ctx context.Context, k8sClient client.Client, ns string, mode operationListMode, componentType string, app *v1beta1.Application) ([]v2alpha1.OperationTemplate, error) {
	seen := map[string]bool{}
	var out []v2alpha1.OperationTemplate
	namespaces := []string{ns}
	if ns != systemDefinitionNamespace {
		namespaces = append(namespaces, systemDefinitionNamespace)
	}
	for _, tmplNS := range namespaces {
		list := &v2alpha1.OperationTemplateList{}
		if err := k8sClient.List(ctx, list, client.InNamespace(tmplNS)); err != nil {
			return nil, errors.Wrapf(err, "list operation templates in namespace %q", tmplNS)
		}
		for _, tmpl := range list.Items {
			if seen[tmpl.Name] {
				continue
			}
			// Mark seen by name now, before filtering: a template shadowed
			// by a non-matching scope in the higher-precedence namespace
			// must not fall through to a same-named template further down
			// -- `run` still resolves the higher-precedence copy first and
			// would fail on it.
			seen[tmpl.Name] = true

			scope := tmpl.Spec.Attach.Scope
			if scope == "" {
				scope = v2alpha1.OperationAttachScopeComponent
			}

			switch mode {
			case operationListModeComponent:
				if scope != v2alpha1.OperationAttachScopeComponent {
					continue
				}
				if allowed := tmpl.Spec.Attach.AllowedComponentTypes; len(allowed) > 0 {
					matched := false
					for _, t := range allowed {
						if t == componentType {
							matched = true
							break
						}
					}
					if !matched {
						continue
					}
				}
			case operationListModeApplication:
				if scope != v2alpha1.OperationAttachScopeApplication {
					continue
				}
				if err := opoperation.MatchesApplication(app, &tmpl.Spec.Attach); err != nil {
					continue
				}
			default: // operationListModeNone
				if scope != v2alpha1.OperationAttachScopeNone {
					continue
				}
			}
			out = append(out, tmpl)
		}
	}
	return out, nil
}

// NewOperationListCommand creates the `vela operation list` command.
func NewOperationListCommand(c common.Args, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List OperationTemplates allowed against a target.",
		Long: "List OperationTemplates in the target namespace and vela-system that can be invoked against a " +
			"given target: a Component (--component), an Application (--application), or -- with neither -- " +
			"None-scoped templates, which take no target at all.",
		Example: "vela operation list --component myapp/myserver\nvela operation list --application myapp\nvela operation list",
		Args:    cobra.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			componentRef, err := cmd.Flags().GetString(FlagComponent)
			if err != nil {
				return err
			}
			appRef, err := cmd.Flags().GetString(FlagApplication)
			if err != nil {
				return err
			}
			if err := validateOperationTargetFlags(cmd, componentRef, appRef); err != nil {
				return err
			}
			ns, err := GetFlagNamespace(cmd, c)
			if err != nil {
				return err
			}
			if ns == "" {
				ns, err = GetNamespaceFromEnv(cmd, c)
				if err != nil {
					return err
				}
			}
			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}

			var (
				mode          operationListMode
				componentType string
				app           *v1beta1.Application
			)
			switch {
			case componentRef != "":
				appName, compName, err := splitComponentRef(componentRef)
				if err != nil {
					return err
				}
				componentType, err = resolveComponentType(ctx, k8sClient, ns, appName, compName)
				if err != nil {
					return err
				}
				mode = operationListModeComponent
			case appRef != "":
				app = &v1beta1.Application{}
				if err := k8sClient.Get(ctx, types2.NamespacedName{Namespace: ns, Name: appRef}, app); err != nil {
					return errors.Wrapf(err, "get application %q", appRef)
				}
				mode = operationListModeApplication
			default:
				mode = operationListModeNone
			}

			templates, err := listAllowedOperationTemplates(ctx, k8sClient, ns, mode, componentType, app)
			if err != nil {
				return err
			}
			if len(templates) == 0 {
				cmd.Println("No operation template found.")
				return nil
			}
			table := newUITable()
			table.AddRow("NAME", "ALLOWED TYPES", "DESCRIPTION")
			for _, tmpl := range templates {
				allowed := "*"
				if len(tmpl.Spec.Attach.AllowedComponentTypes) > 0 {
					allowed = strings.Join(tmpl.Spec.Attach.AllowedComponentTypes, ",")
				}
				table.AddRow(tmpl.Name, allowed, tmpl.Spec.Description)
			}
			cmd.Println(table)
			return nil
		},
	}
	cmd.Flags().StringP(FlagComponent, "c", "", "the target component, as <app>/<name>")
	cmd.Flags().String(FlagApplication, "", "the target application, by name")
	cmd.MarkFlagsMutuallyExclusive(FlagComponent, FlagApplication)
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// NewOperationRunCommand creates the `vela operation run` command.
func NewOperationRunCommand(c common.Args, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run <template>",
		Short: "Invoke an OperationTemplate against a target.",
		Long: "Create an Operation from the given OperationTemplate against a target: a Component " +
			"(--component), an Application (--application), or -- with neither -- no target at all, " +
			"for a None-scoped template. Then wait for it to finish.",
		Example: "vela operation run restart --component myapp/myserver --param force=true",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			templateName := args[0]
			componentRef, err := cmd.Flags().GetString(FlagComponent)
			if err != nil {
				return err
			}
			appRef, err := cmd.Flags().GetString(FlagApplication)
			if err != nil {
				return err
			}
			ns, err := operationNamespace(cmd, c)
			if err != nil {
				return err
			}
			paramFlags, err := cmd.Flags().GetStringArray(FlagParam)
			if err != nil {
				return err
			}
			params, err := parseOperationParams(paramFlags)
			if err != nil {
				return err
			}

			if err := validateOperationTargetFlags(cmd, componentRef, appRef); err != nil {
				return err
			}

			var target *v2alpha1.OperationTarget
			switch {
			case componentRef != "":
				appName, compName, err := splitComponentRef(componentRef)
				if err != nil {
					return err
				}
				target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: appName, Name: compName}
			case appRef != "":
				target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: appRef}
			}
			// Neither given: target stays nil, valid only for a None-scoped
			// template -- enforced by the controller, surfaced via
			// op.Status.Message like any other resolution failure.

			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}

			op := &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{
					GenerateName: templateName + "-",
					Namespace:    ns,
				},
				Spec: v2alpha1.OperationSpec{
					Template: templateName,
					Target:   target,
				},
			}
			if len(params) > 0 {
				raw, err := json.Marshal(params)
				if err != nil {
					return errors.Wrap(err, "marshal --param values")
				}
				op.Spec.Parameters = &runtime.RawExtension{Raw: raw}
			}
			if err := k8sClient.Create(ctx, op); err != nil {
				return errors.Wrap(err, "create operation")
			}
			cmd.Printf("Operation %q created, waiting for it to finish...\n", op.Name)
			return pollOperationUntilTerminal(ctx, cmd, k8sClient, op)
		},
	}
	cmd.Flags().StringP(FlagComponent, "c", "", "the target component, as <app>/<name>")
	cmd.Flags().String(FlagApplication, "", "the target application, by name")
	cmd.MarkFlagsMutuallyExclusive(FlagComponent, FlagApplication)
	cmd.Flags().StringArrayP(FlagParam, "p", nil, "a key=value parameter, may be repeated")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// NewOperationStatusCommand creates the `vela operation status` command.
func NewOperationStatusCommand(c common.Args, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "status <name>",
		Short:   "Show the status of an Operation.",
		Long:    "Fetch and print the current status of an existing Operation.",
		Example: "vela operation status restart-abc123",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			ns, err := operationNamespace(cmd, c)
			if err != nil {
				return err
			}
			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}
			op, err := getOperationByName(ctx, k8sClient, ns, args[0])
			if err != nil {
				return err
			}
			printOperationStatus(cmd, op)
			return nil
		},
	}
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// printOperationStatus is shared by `run`/`restart`/`resume`'s polling
// output and `status`'s one-shot fetch, so "watch it finish" and "check on
// it later" render identically.
func printOperationStatus(cmd *cobra.Command, op *v2alpha1.Operation) {
	if t := op.Spec.Target; t != nil {
		if t.Kind == v2alpha1.OperationTargetComponent {
			cmd.Printf("Target: Component %s/%s\n", t.Application, t.Name)
		} else {
			cmd.Printf("Target: Application %s\n", t.Name)
		}
	}
	cmd.Printf("Phase: %s\n", op.Status.Phase)
	if op.Status.Message != "" {
		cmd.Printf("Message: %s\n", op.Status.Message)
	}
	if a := op.Status.Approval; op.AwaitsApproval() {
		cmd.Printf("Approvals: %d of %d\n", len(a.Approvals), a.Needed)
		if a.ExpiresAt != nil {
			cmd.Printf("Approve by: %s\n", a.ExpiresAt.Format(time.RFC3339))
		}
	}
	if op.Status.CompletionTime != nil {
		cmd.Printf("Completed: %s\n", op.Status.CompletionTime.Format(time.RFC3339))
	}
	if len(op.Status.Attempts) > 0 {
		asked := newUITable()
		asked.AddRow("ACTION", "BY", "STEP", "ASKED", "REFUSED")
		for _, a := range op.Status.Attempts {
			at := ""
			if a.StartTime != nil {
				at = a.StartTime.Format(time.RFC3339)
			}
			asked.AddRow(a.Action, a.By, a.Step, at, a.Refused)
		}
		cmd.Println(asked)
	}
	if len(op.Status.Workflows) == 0 || len(op.Status.Workflows[0].Steps) == 0 {
		return
	}
	table := newUITable()
	table.AddRow("STEP", "PHASE", "MESSAGE")
	for _, step := range op.Status.Workflows[0].Steps {
		table.AddRow(step.Name, step.Phase, step.Message)
	}
	cmd.Println(table)

	var history *uitable.Table
	for _, step := range op.Status.Workflows[0].Steps {
		for _, attempt := range step.Attempts {
			if history == nil {
				history = newUITable()
				history.AddRow("STEP", "ATTEMPT", "PHASE", "MESSAGE")
			}
			history.AddRow(step.Name, attempt.AttemptNumber, attempt.Phase, attempt.Message)
		}
	}
	if history != nil {
		cmd.Println("Attempt history:")
		cmd.Println(history)
	}
}

// parseOperationParams parses "key=value" flags into a map.
// TODO(KEP 2.15): values are kept as strings -- no schema validation or
// type coercion is performed yet.
func parseOperationParams(flags []string) (map[string]interface{}, error) {
	if len(flags) == 0 {
		return nil, nil
	}
	out := make(map[string]interface{}, len(flags))
	for _, f := range flags {
		parts := strings.SplitN(f, "=", 2)
		if len(parts) != 2 || parts[0] == "" {
			return nil, fmt.Errorf("--param must be in the form key=value, got %q", f)
		}
		out[parts[0]] = parts[1]
	}
	return out, nil
}
