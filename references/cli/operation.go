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
	"slices"
	"strings"
	"time"

	"github.com/gosuri/uitable"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	types2 "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/multicluster"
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
	// FlagFailedOnly command flag to restart only the Operations an Operation started that did not succeed.
	FlagFailedOnly = "failed-only"
	// FlagOnly command flag to restart only the named step, without
	// cascading the reset to steps positioned after it.
	FlagOnly = "only"
	// FlagCluster command flag to pick one of the clusters an Operation runs in.
	FlagCluster = "cluster"
	// FlagClusters command flag for the clusters an Operation is to run in.
	FlagClusters = "clusters"
	// FlagApplication specifies an Application target directly by
	// name, alongside --component.
	FlagApplication = "application"
)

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

// resolveOperationClusters are the clusters --clusters asks for: the names in it, or, when it is a label selector, those
// that match it and target is in. skipped match it, and target is not in them. None are returned when given is empty, for
// KubeVela to run wherever target is.
func resolveOperationClusters(ctx context.Context, k8sClient client.Client, ns, given string, target *v2alpha1.OperationTarget) (clusters, skipped []string, err error) {
	if given == "" {
		return nil, nil, nil
	}
	// A cluster's name cannot hold a "=".
	if !strings.Contains(given, "=") {
		for _, name := range strings.Split(given, ",") {
			if name = strings.TrimSpace(name); name == "" {
				return nil, nil, fmt.Errorf("--clusters takes names split by commas, or a label selector, got %q", given)
			}
			if !slices.Contains(clusters, name) {
				clusters = append(clusters, name)
			}
		}
		return clusters, nil, nil
	}
	selector, err := labels.Parse(given)
	if err != nil {
		return nil, nil, errors.Wrap(err, "--clusters")
	}
	known, err := multicluster.ListVirtualClusters(ctx, k8sClient)
	if err != nil {
		return nil, nil, errors.Wrap(err, "list clusters")
	}
	for _, c := range known {
		if selector.Matches(labels.Set(c.Labels)) {
			clusters = append(clusters, c.Name)
		}
	}
	slices.Sort(clusters)
	if len(clusters) == 0 {
		return nil, nil, fmt.Errorf("no cluster matches --clusters %s", given)
	}
	if target == nil {
		return clusters, nil, nil
	}
	app := &v1beta1.Application{}
	if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: target.ApplicationName()}, app); err != nil {
		return nil, nil, errors.Wrapf(err, "get application %q", target.ApplicationName())
	}
	placements, err := opoperation.Placements(ctx, k8sClient, app, target)
	if err != nil {
		return nil, nil, err
	}
	in := opoperation.ClusterNames(placements)
	there := func(c string) bool { return slices.Contains(in, c) }
	for _, c := range clusters {
		if !there(c) {
			skipped = append(skipped, c)
		}
	}
	if clusters = slices.DeleteFunc(clusters, func(c string) bool { return !there(c) }); len(clusters) == 0 {
		return nil, nil, fmt.Errorf("%s %s is in none of the clusters --clusters %s matches (%s)", target.Kind, target.Name, given, strings.Join(skipped, ", "))
	}
	return clusters, skipped, nil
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

// askOperation asks KubeVela for request on op and waits until it is done, or refused.
func askOperation(ctx context.Context, k8sClient client.Client, op *v2alpha1.Operation, request v2alpha1.OperationRequest) error {
	if err := veloperation.Ask(ctx, k8sClient, op, request); err != nil {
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
		if done.Action != asked.Action || done.By != asked.By || done.Cluster != asked.Cluster || done.Step != asked.Step || !done.StartTime.Equal(asked.Time) {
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
func confirmForcedRestart(ctx context.Context, k8sClient client.Client, op *v2alpha1.Operation, restart v2alpha1.OperationRequest, in *UserInput, assumeYes bool) (bool, error) {
	try := func(force bool) error {
		restart.Force = force
		return veloperation.Ask(ctx, k8sClient, op.DeepCopy(), restart, client.DryRunAll)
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
			if err := askOperation(ctx, k8sClient, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate}); err != nil {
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
			if err := askOperation(ctx, k8sClient, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionApprove}); err != nil {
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
			"needs --force. Once the run is over, --cluster restarts it in one cluster and leaves the others as they are. " +
			"--failed-only leaves alone those of the Operations it started that Succeeded.",
		Example: "vela operation restart restart-abc123\nvela operation restart restart-abc123 --step backup\nvela operation restart restart-abc123 --cluster eu-central-1\nvela operation restart nightly-abc123 --failed-only",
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
			failedOnly, err := cmd.Flags().GetBool(FlagFailedOnly)
			if err != nil {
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
			restart := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Cluster: cluster, Step: step, Force: force, FailedOnly: failedOnly}
			if force {
				if sure, err := confirmForcedRestart(ctx, k8sClient, op, restart, NewUserInput(), assumeYes); err != nil {
					return errors.Wrap(err, "restart operation")
				} else if !sure {
					return nil
				}
			}
			if err := askOperation(ctx, k8sClient, op, restart); err != nil {
				return errors.Wrap(err, "restart operation")
			}
			return pollOperationUntilTerminal(ctx, cmd, k8sClient, op)
		},
	}
	cmd.Flags().StringP(FlagStep, "s", "", "restart from this step onward, instead of the whole workflow")
	cmd.Flags().Bool("force", false, "restart even though the Operation Succeeded or a step is not safe to run again; asks first unless --yes")
	cmd.Flags().Bool(FlagFailedOnly, false, "restart from the first step that started Operations of which some did not succeed, or from --step, and of those only the ones that did not")
	cmd.Flags().Bool(FlagOnly, false, "restart only the named step (requires --step), without cascading to downstream steps")
	cmd.Flags().String(FlagCluster, "", "restart in this cluster only, instead of every cluster the Operation runs in")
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
			if err := askOperation(ctx, k8sClient, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionResume, Step: step}); err != nil {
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
			if err := askOperation(ctx, k8sClient, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionSuspend, Step: step}); err != nil {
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

			if tmpl.Spec.Attach.Migration != nil {
				continue // only KubeVela runs one
			}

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
			"for a None-scoped template. Then wait for it to finish. It runs in every cluster its target is dispatched to, " +
			"or in those --clusters gives, by name or by label.",
		Example: "vela operation run restart --component myapp/myserver --param force=true\n" +
			"vela operation run backup --component myapp/db --clusters eu-west-1,eu-central-1\n" +
			"vela operation run backup --component myapp/db --clusters region=eu",
		Args: cobra.ExactArgs(1),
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
			// Neither given: target stays nil, valid only for a None-scoped template.
			clustersFlag, err := cmd.Flags().GetString(FlagClusters)
			if err != nil {
				return err
			}
			if cmd.Flags().Changed(FlagClusters) && clustersFlag == "" {
				return fmt.Errorf("--clusters must not be empty")
			}

			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}

			clusters, skipped, err := resolveOperationClusters(ctx, k8sClient, ns, clustersFlag, target)
			if err != nil {
				return err
			}

			op := &v2alpha1.Operation{
				ObjectMeta: metav1.ObjectMeta{
					GenerateName: templateName + "-",
					Namespace:    ns,
				},
				Spec: v2alpha1.OperationSpec{
					Template: templateName,
					Target:   target,
					Clusters: clusters,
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
			for _, c := range skipped {
				cmd.Printf("Skipped %s: %s %s is not dispatched there\n", c, target.Kind, target.Name)
			}
			cmd.Printf("Operation %q created in %s, waiting for it to finish...\n", op.Name, strings.Join(op.Spec.Clusters, ", "))
			return pollOperationUntilTerminal(ctx, cmd, k8sClient, op)
		},
	}
	cmd.Flags().StringP(FlagComponent, "c", "", "the target component, as <app>/<name>")
	cmd.Flags().String(FlagApplication, "", "the target application, by name")
	cmd.MarkFlagsMutuallyExclusive(FlagComponent, FlagApplication)
	cmd.Flags().String(FlagClusters, "", "the clusters to run in, as names split by commas or a label selector such as region=eu")
	cmd.Flags().StringArrayP(FlagParam, "p", nil, "a key=value parameter, may be repeated")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// NewOperationStatusCommand creates the `vela operation status` command.
func NewOperationStatusCommand(c common.Args, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "status <name>",
		Short:   "Show the status of an Operation.",
		Long:    "Print how an Operation is getting on, cluster by cluster when it runs in several. --cluster shows the steps in one.",
		Example: "vela operation status restart-abc123\nvela operation status restart-abc123 --cluster eu-central-1",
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
			cluster, err := cmd.Flags().GetString(FlagCluster)
			if err != nil {
				return err
			}
			if cluster == "" {
				printOperationStatus(cmd, op)
				return nil
			}
			i := slices.IndexFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool { return ws.Cluster == cluster })
			if i < 0 {
				return fmt.Errorf("operation %q does not run in cluster %s, only in %s", op.Name, cluster, strings.Join(op.Spec.Clusters, ", "))
			}
			ws := &op.Status.Workflows[i]
			cmd.Printf("Cluster: %s\nPhase: %s\n", ws.Cluster, operationWorkflowPhase(ws))
			if ws.Message != "" {
				cmd.Printf("Message: %s\n", ws.Message)
			}
			printOperationSteps(cmd, ws)
			return nil
		},
	}
	cmd.Flags().String(FlagCluster, "", "show the steps in this cluster only")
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
		asked.AddRow("ACTION", "BY", "CLUSTER", "STEP", "ASKED", "REFUSED")
		for _, a := range op.Status.Attempts {
			at := ""
			if a.StartTime != nil {
				at = a.StartTime.Format(time.RFC3339)
			}
			asked.AddRow(a.Action, a.By, a.Cluster, a.Step, at, a.Refused)
		}
		cmd.Println(asked)
	}
	switch len(op.Status.Workflows) {
	case 0:
	case 1:
		printOperationSteps(cmd, &op.Status.Workflows[0])
	default:
		table := newUITable()
		table.AddRow("CLUSTER", "PHASE", "STEP", "MESSAGE")
		for i := range op.Status.Workflows {
			ws := &op.Status.Workflows[i]
			step, message := operationWorkflowAt(ws)
			table.AddRow(ws.Cluster, operationWorkflowPhase(ws), step, message)
		}
		cmd.Println(table)
	}
}

// operationWorkflowPhase is the phase of ws to show, spelt as an Operation's own, and Pending until it starts.
func operationWorkflowPhase(ws *v2alpha1.OperationWorkflowStatus) string {
	if ws.Phase == "" {
		return "Pending"
	}
	return strings.ToUpper(string(ws.Phase[:1])) + string(ws.Phase[1:])
}

// operationWorkflowAt is the step ws is at, or ended at, and what there is to say of it. A workflow that Succeeded is at
// none.
func operationWorkflowAt(ws *v2alpha1.OperationWorkflowStatus) (step, message string) {
	for _, s := range ws.Steps {
		if s.Phase == workflowv1alpha1.WorkflowStepPhaseSucceeded || s.Phase == workflowv1alpha1.WorkflowStepPhaseSkipped {
			continue
		}
		if step, message = s.Name, s.Message; s.Phase == workflowv1alpha1.WorkflowStepPhaseFailed {
			break
		}
	}
	if message == "" {
		message = ws.Message
	}
	return step, message
}

// printOperationSteps shows the steps of ws, and the earlier attempts at them.
func printOperationSteps(cmd *cobra.Command, ws *v2alpha1.OperationWorkflowStatus) {
	if len(ws.Steps) == 0 {
		return
	}
	table := newUITable()
	table.AddRow("STEP", "PHASE", "MESSAGE")
	for _, step := range ws.Steps {
		table.AddRow(step.Name, step.Phase, step.Message)
	}
	cmd.Println(table)

	var history *uitable.Table
	for _, step := range ws.Steps {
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
