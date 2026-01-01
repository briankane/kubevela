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
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/gosuri/uitable"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	types2 "k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
	veloperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
)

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
	// FlagOnly command flag to restart only the named step.
	FlagOnly = "only"
	// FlagRefreshInputs command flag to read the sources anew on a restart.
	FlagRefreshInputs = "refresh-inputs"
	// FlagCluster command flag to pick one of the clusters an Operation runs in.
	FlagCluster = "cluster"
	// FlagClusters command flag for the clusters an Operation is to run in.
	FlagClusters = "clusters"
)

// NewOperationCommand groups the commands for running Operations.
func NewOperationCommand(c common.Args, order string, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "operation",
		Aliases: []string{"op"},
		Short:   "Run operations, such as a backup or a failover, against Applications and their components.",
		Long: "Run operations against Applications and their components, and follow them. An OperationTemplate says what is " +
			"done; an Operation is one run of it. `vela op list` says which you may run, and `vela op history` which have.",
		Annotations: map[string]string{
			types.TagCommandType:  types.TypeCD,
			types.TagCommandOrder: order,
		},
	}
	cmd.SetOut(ioStreams.Out)
	cmd.AddCommand(
		NewOperationListCommand(c, ioStreams),
		NewOperationHistoryCommand(c, ioStreams),
		NewOperationRunCommand(c, ioStreams),
		NewOperationRenderCommand(c, ioStreams),
		NewOperationStatusCommand(c, ioStreams),
		NewOperationLogsCommand(c, ioStreams),
		NewOperationRestartCommand(c, ioStreams),
		NewOperationResumeCommand(c, ioStreams),
		NewOperationSuspendCommand(c, ioStreams),
		NewOperationTerminateCommand(c, ioStreams),
		NewOperationApproveCommand(c, ioStreams),
		NewOperationSkipCommand(c, ioStreams),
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
	yes := func(why string) bool {
		return in.AskBool(why+"\nRestart it all the same?", &UserInputOptions{AssumeYes: assumeYes})
	}
	if said, answered, err := veloperation.Review(ctx, k8sClient, op, &restart); err != nil {
		return false, err
	} else if answered && len(said) == 1 {
		if !said[0].Allowed {
			return false, errors.New(said[0].Reason)
		}
		return !said[0].NeedsForce || yes(said[0].Reason), nil
	}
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
	return yes(why.Error()), nil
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

// NewOperationSkipCommand creates the `vela operation skip` command.
func NewOperationSkipCommand(c common.Args, _ cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "skip <name>",
		Short: "Let a change go on without the Operation it waits for.",
		Long: "Let what waits for an Operation, such as a component's change of type, go on without it. A run that is not over is " +
			"ended first, wherever it has got to, and none of it is undone. It takes the skip verb on the template, which nobody " +
			"holds by default, and the Operation keeps a record of who skipped it.",
		Example: "vela operation skip shop-files-abc123",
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
			if !NewUserInput().AskBool(fmt.Sprintf("Operation %s is %s. Go on without it?", op.Name, op.Status.Phase), &UserInputOptions{AssumeYes: assumeYes}) {
				return nil
			}
			if err := askOperation(ctx, k8sClient, op, v2alpha1.OperationRequest{Action: v2alpha1.OperationActionSkip}); err != nil {
				return errors.Wrap(err, "skip operation")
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
			"--failed-only leaves alone those of the Operations it started that Succeeded. --step with --only runs that step and leaves the ones after it as they are. " +
			"The parameters stay as they were; what a source was read as stays too when restarting from a step, unless --refresh-inputs.",
		Example: "vela operation restart restart-abc123\nvela operation restart restart-abc123 --step backup\nvela operation restart restart-abc123 --cluster eu-central-1\nvela operation restart nightly-abc123 --failed-only\nvela operation restart restart-abc123 --step backup --only --refresh-inputs",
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
			if only && step == "" {
				return fmt.Errorf("--only needs --step, the one step to run again")
			}
			refresh, err := cmd.Flags().GetBool(FlagRefreshInputs)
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
			k8sClient, err := c.GetClient()
			if err != nil {
				return errors.Wrap(err, "failed to get k8s client")
			}
			op, err := getOperationByName(ctx, k8sClient, ns, args[0])
			if err != nil {
				return err
			}
			restart := v2alpha1.OperationRequest{Action: v2alpha1.OperationActionRestart, Cluster: cluster, Step: step, Force: force,
				FailedOnly: failedOnly, Only: only, RefreshInputs: refresh}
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
			return followOperation(ctx, cmd, k8sClient, op)
		},
	}
	cmd.Flags().StringP(FlagStep, "s", "", "restart from this step onward, instead of the whole workflow")
	cmd.Flags().Bool("force", false, "restart even though the Operation Succeeded or a step is not safe to run again; asks first unless --yes")
	cmd.Flags().Bool(FlagFailedOnly, false, "restart from the first step that started Operations of which some did not succeed, or from --step, and of those only the ones that did not")
	cmd.Flags().Bool(FlagOnly, false, "run the step --step names again and no other; every other step must be over, and what follows it must not have failed with it")
	cmd.Flags().Bool(FlagRefreshInputs, false, "read the template's sources anew, instead of keeping what the run or KubeVela's cache holds of them")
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
			return followOperation(ctx, cmd, k8sClient, op)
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

// NewOperationStatusCommand creates the `vela operation status` command.
func NewOperationStatusCommand(c common.Args, _ cmdutil.IOStreams) *cobra.Command {
	var cluster, step string
	var tree bool
	cmd := &cobra.Command{
		Use:   "status <name>",
		Short: "Show the status of an Operation.",
		Long: "Print how an Operation is getting on, cluster by cluster when it runs in several. --cluster shows the steps in one, " +
			"--step all there is on one step, and --tree everything at once.",
		Example: "vela operation status restart-abc123\nvela operation status restart-abc123 --cluster eu-central-1\n" +
			"vela operation status restart-abc123 --tree",
		Args: cobra.ExactArgs(1),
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
			workflows, err := operationWorkflows(op, cluster)
			if err != nil {
				return err
			}
			switch {
			case tree:
				drawn, err := operationTree(ctx, k8sClient, op, workflows)
				if err != nil {
					return err
				}
				cmd.Print(drawn)
			case step != "":
				return printOperationStep(cmd, op, workflows, step)
			case cluster != "":
				ws := &workflows[0]
				cmd.Printf("Cluster: %s\nPhase: %s\n", ws.Cluster, operationWorkflowPhase(ws))
				if ws.Message != "" {
					cmd.Printf("Message: %s\n", ws.Message)
				}
				printOperationSteps(cmd, op, ws)
			default:
				printOperationStatus(cmd, op)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&cluster, FlagCluster, "", "show the steps in this cluster only")
	cmd.Flags().StringVarP(&step, FlagStep, "s", "", "show this step only, with every pass of a loop and every Operation it started")
	cmd.Flags().BoolVarP(&tree, "tree", "t", false, "show the clusters, their steps and the Operations those started as a tree")
	cmd.MarkFlagsMutuallyExclusive(FlagStep, "tree")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// operationAsker is who asked for something as people know them: where user is a role's account, the role and whoever was in it.
func operationAsker(user, person string) string {
	_, role, ok := sessions.RoleOf(user)
	switch {
	case !ok:
		return user
	case person == "":
		return "role " + role
	}
	return person + " in role " + role
}

// printOperationStatus is shared by `run`/`restart`/`resume`'s polling
// output and `status`'s one-shot fetch, so "watch it finish" and "check on
// it later" render identically.
func printOperationStatus(cmd *cobra.Command, op *v2alpha1.Operation) {
	if t := op.Spec.Target; t != nil {
		in := t.Application + t.Tenant
		if in != "" {
			in += "/"
		}
		cmd.Printf("Target: %s %s%s\n", t.Kind, in, t.Name)
	}
	if i := op.Spec.Invoker; i != nil {
		cmd.Printf("Started by: %s\n", operationAsker(i.User, i.Person))
	}
	if p := op.Spec.Pool; p != nil {
		cmd.Printf("Pool: %s, %s of %s\n", p.Name, p.When, p.Cluster)
	}
	if op.Spec.Removal != nil {
		by := oamoperation.RemovedBy(op)
		switch {
		case by == nil:
			cmd.Println("Removed by: nobody is on record")
		case by.User != "":
			cmd.Printf("Removed by: %s\n", operationAsker(by.User, by.Person))
		}
	}
	if up := op.Spec.Upgrade; up != nil && up.ChangedBy != nil {
		cmd.Printf("Version changed by: %s\n", operationAsker(up.ChangedBy.User, up.ChangedBy.Person))
	}
	cmd.Printf("Phase: %s\n", op.Status.Phase)
	if op.Status.Message != "" {
		cmd.Printf("Message: %s\n", op.Status.Message)
	}
	if s := op.Status.Skipped; s != nil && s.By != "" {
		cmd.Printf("Skipped by: %s\n", s.By)
	} else if s != nil {
		cmd.Println("Skipped: it did not succeed within its template's timeout")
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
			asked.AddRow(a.Action, operationAsker(a.By, a.Person), a.Cluster, a.Step, at, a.Refused)
		}
		cmd.Println(asked)
	}
	switch len(op.Status.Workflows) {
	case 0:
	case 1:
		printOperationSteps(cmd, op, &op.Status.Workflows[0])
	default:
		table := newUITable()
		dispatches := slices.ContainsFunc(op.Status.Workflows, func(ws v2alpha1.OperationWorkflowStatus) bool { return len(ws.Children) > 0 })
		if dispatches {
			table.AddRow("CLUSTER", "PHASE", "STEP", "CHILDREN", "MESSAGE")
		} else {
			table.AddRow("CLUSTER", "PHASE", "STEP", "MESSAGE")
		}
		for i := range op.Status.Workflows {
			ws := &op.Status.Workflows[i]
			step, message := operationWorkflowAt(ws)
			switch {
			case !dispatches:
				table.AddRow(ws.Cluster, operationWorkflowPhase(ws), step, message)
			case len(ws.Children) == 0:
				table.AddRow(ws.Cluster, operationWorkflowPhase(ws), step, "", message)
			default:
				table.AddRow(ws.Cluster, operationWorkflowPhase(ws), step, succeededOf(ws.Children)+" succeeded", message)
			}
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
func printOperationSteps(cmd *cobra.Command, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus) {
	if len(ws.Steps) == 0 {
		return
	}
	table := newUITable()
	table.AddRow("STEP", "PHASE", "MESSAGE")
	for i := range ws.Steps {
		step := &ws.Steps[i]
		message := step.Message
		if count := operationStepCount(op, ws, step); count != "" && message == "" {
			message = count + " succeeded"
		}
		table.AddRow(step.Name, step.Phase, message)
		for _, sub := range operationSubSteps(op, step) {
			table.AddRow("  "+sub.Name, sub.Phase, sub.Message)
		}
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
