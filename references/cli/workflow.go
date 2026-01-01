/*
Copyright 2021 The KubeVela Authors.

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
	"io"
	"os"
	"time"

	"github.com/AlecAivazis/survey/v2"
	wfTypesv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	wfTypes "github.com/kubevela/workflow/pkg/types"
	wfUtils "github.com/kubevela/workflow/pkg/utils"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/apptemplate"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	querytypes "github.com/oam-dev/kubevela/pkg/utils/types"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
	"github.com/oam-dev/kubevela/pkg/workflow/operation"
)

// NewWorkflowCommand create `workflow` command
func NewWorkflowCommand(c common.Args, order string, ioStreams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workflow",
		Short: "Operate application delivery workflow.",
		Long: "Operate the workflow of an Application, or a WorkflowRun. A name is looked for among Applications first, then among " +
			"WorkflowRuns; --type says which. Rolling back and scheduling a restart are for Applications only. Where you may not change an " +
			"Application yourself, the command runs the Operation that does the same, if you may.",
		Annotations: map[string]string{
			types.TagCommandType:  types.TypeCD,
			types.TagCommandOrder: order,
		},
	}
	wargs := &WorkflowArgs{
		Args:   c,
		Writer: ioStreams.Out,
	}
	cmd.SetOut(ioStreams.Out)
	steps := newWorkflowStepCommand(c, ioStreams)
	cmd.AddCommand(
		newWorkflowEditCommand(ioStreams, steps),
		steps,
		NewWorkflowSuspendCommand(c, ioStreams, wargs),
		NewWorkflowResumeCommand(c, ioStreams, wargs),
		NewWorkflowTerminateCommand(c, ioStreams, wargs),
		NewWorkflowRestartCommand(c, ioStreams, wargs),
		NewWorkflowRollbackCommand(c, ioStreams, wargs),
		NewWorkflowLogsCommand(c, ioStreams, wargs),
		NewWorkflowDebugCommand(c, ioStreams, wargs),
		NewWorkflowListCommand(c, ioStreams, wargs),
		NewWorkflowShowCommand(c, ioStreams, wargs),
	)
	return cmd
}

// NewWorkflowLogsCommand create workflow logs command
func NewWorkflowLogsCommand(c common.Args, ioStream cmdutil.IOStreams, wargs *WorkflowArgs) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "logs",
		Short:   "Tail logs for workflow steps",
		Long:    "Tail logs for workflow steps, note that you need to use op.#Logs in step definition to set the log config of the step.",
		Example: "vela workflow logs <workflow-name>",
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, err := c.GetClient()
			if err != nil {
				return err
			}
			ctx := contextOf(cmd)
			if err := wargs.openPicked(ctx, cmd, args, ioStream); err != nil {
				return err
			}
			return wargs.printStepLogs(ctx, cli, ioStream)
		},
	}
	cmd.Flags().StringVarP(&wargs.StepName, "step", "s", "", "specify the step name in the workflow")
	cmd.Flags().StringVarP(&wargs.Output, "output", "o", "default", "output format for logs, support: [default, raw, json]")
	cmd.Flags().StringVarP(&wargs.Type, "type", "t", "", "the type of the resource, support: [app, workflow]")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// NewWorkflowDebugCommand create workflow debug command
func NewWorkflowDebugCommand(c common.Args, ioStream cmdutil.IOStreams, wargs *WorkflowArgs) *cobra.Command {
	dOpts := &debugOpts{
		step: wargs.StepName,
	}
	cmd := &cobra.Command{
		Use:     "debug",
		Short:   "Debug workflow steps",
		Long:    "Debug workflow steps",
		Example: "vela workflow debug <workflow-name>",
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, err := c.GetClient()
			if err != nil {
				return err
			}
			ctx := contextOf(cmd)
			if err := wargs.openPicked(ctx, cmd, args, ioStream); err != nil {
				return err
			}
			if err := wargs.notInDebugMode(); err != nil {
				return err
			}
			dOpts.opts = wargs.getWorkflowSteps()
			dOpts.errMap = wargs.ErrMap
			return dOpts.debugWorkflow(ctx, wargs, cli, ioStream)
		},
	}
	cmd.Flags().StringVarP(&wargs.StepName, "step", "s", "", "specify the step name in the workflow")
	cmd.Flags().StringVarP(&dOpts.focus, "focus", "f", "", "specify the focus value to debug, only valid for application with workflow")
	cmd.Flags().StringVarP(&wargs.Type, "type", "t", "", "the type of the resource, support: [app, workflow]")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// WorkflowArgs is the args for workflow command
type WorkflowArgs struct {
	Type             string
	Output           string
	ControllerLabels map[string]string
	Operator         wfUtils.WorkflowOperator
	StepOperator     wfUtils.WorkflowStepOperator
	Writer           io.Writer
	Args             common.Args
	StepName         string
	StepID           string
	ErrMap           map[string]string
	App              *v1beta1.Application
	WorkflowRun      *workflowv1alpha1.WorkflowRun
	WorkflowInstance *wfTypes.WorkflowInstance
	// Over is the same as in Args, for the logs of a step.
	Over <-chan time.Time
}

const (
	instanceTypeApplication string = "app"
	instanceTypeWorkflowRun string = "workflow"
)

func (w *WorkflowArgs) getWorkflowInstance(ctx context.Context, cmd *cobra.Command, args []string) error {
	if len(args) < 1 {
		return ui.Usagef("please specify the name of application/workflow")
	}
	namespace, err := operationNamespace(cmd, w.Args)
	if err != nil {
		return err
	}
	cli, err := w.Args.GetClient()
	if err != nil {
		return err
	}
	return w.load(ctx, cli, namespace, args[0])
}

// load reads the Application or the WorkflowRun of that name, whichever Type says, or the Application first.
func (w *WorkflowArgs) load(ctx context.Context, cli client.Client, namespace, name string) error {
	if err := w.find(ctx, cli, namespace, name); err != nil {
		return err
	}
	config, err := w.Args.GetConfig()
	if err != nil {
		return err
	}
	config.Wrap(pkgmulticluster.NewTransportWrapper())
	return w.generateWorkflowInstance(ctx, cli)
}

func (w *WorkflowArgs) find(ctx context.Context, cli client.Client, namespace, name string) error {
	key := client.ObjectKey{Namespace: namespace, Name: name}
	app, run := &v1beta1.Application{}, &workflowv1alpha1.WorkflowRun{}
	switch w.Type {
	case instanceTypeApplication:
		w.App = app
		return cli.Get(ctx, key, app)
	case instanceTypeWorkflowRun:
		w.WorkflowRun = run
		return cli.Get(ctx, key, run)
	case "":
	default:
		return ui.Usagef("--type %s is not one of %s, %s", w.Type, instanceTypeApplication, instanceTypeWorkflowRun)
	}
	noApp := cli.Get(ctx, key, app)
	if noApp == nil {
		w.Type, w.App = instanceTypeApplication, app
		return nil
	}
	noRun := cli.Get(ctx, key, run)
	if noRun == nil {
		w.Type, w.WorkflowRun = instanceTypeWorkflowRun, run
		return nil
	}
	// One that may not be read is not one that is missing.
	for _, err := range []error{noApp, noRun} {
		if !kerrors.IsNotFound(err) && !meta.IsNoMatchError(err) {
			return errors.Wrapf(err, "look for %s", name)
		}
	}
	return fmt.Errorf("can't find application or workflowrun %s", name)
}

func (w *WorkflowArgs) generateWorkflowInstance(ctx context.Context, cli client.Client) error {
	debug := false
	switch w.Type {
	case instanceTypeApplication:
		if w.App.Status.Workflow == nil {
			return fmt.Errorf("the workflow in application %s is not start", w.App.Name)
		}
		for _, policy := range w.App.Spec.Policies {
			if policy.Type == v1alpha1.DebugPolicyType {
				debug = true
				break
			}
		}
		status := w.App.Status.Workflow
		w.WorkflowInstance = &wfTypes.WorkflowInstance{
			WorkflowMeta: wfTypes.WorkflowMeta{
				Name:      w.App.Name,
				Namespace: w.App.Namespace,
				UID:       w.App.UID,
			},
			Debug: debug,
			Status: workflowv1alpha1.WorkflowRunStatus{
				Phase:          status.Phase,
				Message:        status.Message,
				Suspend:        status.Suspend,
				SuspendState:   status.SuspendState,
				Terminated:     status.Terminated,
				Finished:       status.Finished,
				ContextBackend: status.ContextBackend,
				Steps:          status.Steps,
				StartTime:      status.StartTime,
				EndTime:        status.EndTime,
			},
		}
		running := w.App.DeepCopy()
		if err := apptemplate.Running(ctx, newRevisionReader(w.Args, cli), running); err != nil {
			return err
		}
		if running.Spec.Workflow != nil {
			w.WorkflowInstance.Steps = running.Spec.Workflow.Steps
		}
		w.Operator = operation.NewApplicationWorkflowOperator(newRevisionReader(w.Args, cli), w.Writer, w.App)
		w.StepOperator = operation.NewApplicationWorkflowStepOperator(cli, w.Writer, w.App)
		w.ControllerLabels = map[string]string{"app.kubernetes.io/name": "vela-core"}
	case instanceTypeWorkflowRun:
		var steps []wfTypesv1alpha1.WorkflowStep
		if w.WorkflowRun.Spec.WorkflowRef != "" {
			workflow := &wfTypesv1alpha1.Workflow{}
			if err := cli.Get(ctx, client.ObjectKey{Namespace: w.WorkflowRun.Namespace, Name: w.WorkflowRun.Spec.WorkflowRef}, workflow); err != nil {
				return err
			}
			steps = workflow.Steps
		} else if w.WorkflowRun.Spec.WorkflowSpec != nil {
			steps = w.WorkflowRun.Spec.WorkflowSpec.Steps
		}
		if w.WorkflowRun.Annotations != nil {
			if d, ok := w.WorkflowRun.Annotations[wfTypes.AnnotationWorkflowRunDebug]; ok && d == "true" {
				debug = true
			}
		}
		w.WorkflowInstance = &wfTypes.WorkflowInstance{
			WorkflowMeta: wfTypes.WorkflowMeta{
				Name:      w.WorkflowRun.Name,
				Namespace: w.WorkflowRun.Namespace,
				UID:       w.WorkflowRun.UID,
			},
			Steps:  steps,
			Status: w.WorkflowRun.Status,
			Debug:  debug,
		}
		w.Operator = wfUtils.NewWorkflowRunOperator(cli, w.Writer, w.WorkflowRun)
		w.StepOperator = wfUtils.NewWorkflowRunStepOperator(cli, w.Writer, w.WorkflowRun)
		w.ControllerLabels = map[string]string{"app.kubernetes.io/name": "vela-workflow"}
	default:
		return fmt.Errorf("unknown workflow instance type %s", w.Type)
	}
	return nil
}

func (w *WorkflowArgs) printStepLogs(ctx context.Context, cli client.Client, ioStreams cmdutil.IOStreams) error {
	if w.StepName == "" {
		if err := w.selectWorkflowStep("Select a step to show logs:"); err != nil {
			return err
		}
	}
	if w.WorkflowInstance.Status.ContextBackend == nil {
		return fmt.Errorf("the workflow context backend is not set")
	}
	logConfig, err := wfUtils.GetLogConfigFromStep(ctx, w.WorkflowInstance.Status.ContextBackend.Name, w.WorkflowInstance.Name, w.WorkflowInstance.Namespace, w.StepName)
	if err != nil {
		return errors.WithMessage(err, fmt.Sprintf("step [%s]", w.StepName))
	}
	return w.printLogs(ctx, cli, ioStreams, logConfig, []string{fmt.Sprintf(`stepSessionID="%s"`, w.StepID), fmt.Sprintf("%s/%s", w.WorkflowInstance.Namespace, w.WorkflowInstance.Name), "cue logs"})
}

// printLogs prints what logConfig points at. filters pick out the step's lines where they are in the controller's own logs.
func (w *WorkflowArgs) printLogs(ctx context.Context, cli client.Client, ioStreams cmdutil.IOStreams, logConfig *wfTypes.LogConfig, filters []string) error {
	if err := selectStepLogSource(logConfig); err != nil {
		return err
	}
	switch {
	case logConfig.Data:
		// The controller is looked for in every namespace: that of WorkflowRuns may be installed in any.
		return w.printResourceLogs(ctx, cli, ioStreams, []wfTypes.Resource{{
			LabelSelector: w.ControllerLabels,
		}}, filters)
	case logConfig.Source != nil:
		if len(logConfig.Source.Resources) > 0 {
			return w.printResourceLogs(ctx, cli, ioStreams, logConfig.Source.Resources, nil)
		}
		if logConfig.Source.URL != "" {
			readCloser, err := wfUtils.GetLogsFromURL(ctx, logConfig.Source.URL)
			if err != nil {
				return err
			}
			//nolint:errcheck
			defer readCloser.Close()
			if _, err := io.Copy(ioStreams.Out, readCloser); err != nil {
				return err
			}
		}
	}
	return nil
}

func (w *WorkflowArgs) getWorkflowSteps() []string {
	if w.ErrMap == nil {
		w.ErrMap = make(map[string]string)
	}
	stepsKey := make([]string, 0)
	for _, step := range w.WorkflowInstance.Status.Steps {
		stepsKey = append(stepsKey, wrapStepName(step.StepStatus))
		if step.Phase == workflowv1alpha1.WorkflowStepPhaseFailed {
			w.ErrMap[step.Name] = step.Message
		}
		for _, sub := range step.SubStepsStatus {
			stepsKey = append(stepsKey, fmt.Sprintf("  %s", wrapStepName(sub)))
			if sub.Phase == workflowv1alpha1.WorkflowStepPhaseFailed {
				w.ErrMap[step.Name] = sub.Message
			}
		}
	}
	return stepsKey
}

func (w *WorkflowArgs) selectWorkflowStep(msg string) error {
	stepsKey := w.getWorkflowSteps()
	if len(stepsKey) == 0 {
		return fmt.Errorf("workflow is not start")
	}

	prompt := &survey.Select{
		Message: msg,
		Options: stepsKey,
	}
	var stepName string
	err := survey.AskOne(prompt, &stepName, survey.WithValidator(survey.Required))
	if err != nil {
		return fmt.Errorf("failed to select step %s: %w", unwrapStepName(w.StepName), err)
	}
	w.StepName = unwrapStepName(stepName)
	w.StepID = unwrapStepID(stepName, w.WorkflowInstance)
	return nil
}

func selectStepLogSource(logConfig *wfTypes.LogConfig) error {
	var source string
	if logConfig.Data && logConfig.Source != nil {
		prompt := &survey.Select{
			Message: "Select logs from data or source",
			Options: []string{"data", "source"},
		}
		err := survey.AskOne(prompt, &source, survey.WithValidator(survey.Required))
		if err != nil {
			return fmt.Errorf("failed to select %s: %w", source, err)
		}
		if source != "data" {
			logConfig.Data = false
		}
	}
	return nil
}

// noPodFound is what the workflow engine's own lookup says of resources with no pods.
const noPodFound = "no pod found"

func (w *WorkflowArgs) printResourceLogs(ctx context.Context, cli client.Client, ioStreams cmdutil.IOStreams, resources []wfTypes.Resource, filters []string) error {
	podList, err := podsOf(ctx, cli, resources)
	if err != nil {
		return err
	}
	var selectPod *querytypes.PodBase
	if len(podList) > 1 {
		selectPod, err = AskToChooseOnePod(podList)
		if err != nil {
			return err
		}
	} else {
		// nolint:gosec
		selectPod = &podList[0]
	}
	l := Args{
		Args:   w.Args,
		Output: w.Output,
		Over:   w.Over,
	}
	if selectPod.Cluster != "" {
		ctx = pkgmulticluster.WithCluster(ctx, selectPod.Cluster)
	}
	return l.printPodLogs(ctx, ioStreams, selectPod, filters)
}

// podsAt are the pods resource names. The workflow engine's own lookup by label leaves the namespace out, and few people may
// read pods in all of them.
func podsAt(ctx context.Context, cli client.Client, resource wfTypes.Resource) ([]corev1.Pod, error) {
	if resource.LabelSelector != nil {
		pods := &corev1.PodList{}
		err := cli.List(pkgmulticluster.WithCluster(ctx, resource.Cluster), pods, client.InNamespace(resource.Namespace), client.MatchingLabels(resource.LabelSelector))
		return pods.Items, err
	}
	pods, err := wfUtils.GetPodListFromResources(ctx, cli, []wfTypes.Resource{resource})
	if err != nil && err.Error() == noPodFound {
		return nil, nil
	}
	return pods, err
}

// podsOf are the pods resources name, each with the cluster it is in.
func podsOf(ctx context.Context, cli client.Client, resources []wfTypes.Resource) ([]querytypes.PodBase, error) {
	var out []querytypes.PodBase
	for _, resource := range resources {
		pods, err := podsAt(ctx, cli, resource)
		if err != nil {
			return nil, err
		}
		for _, pod := range pods {
			podBase := querytypes.PodBase{Cluster: resource.Cluster}
			podBase.Metadata.Name = pod.Name
			podBase.Metadata.Namespace = pod.Namespace
			out = append(out, podBase)
		}
	}
	if len(out) == 0 {
		return nil, errors.New(noPodFound)
	}
	return out, nil
}

func (w *WorkflowArgs) checkDebugMode() func(cmd *cobra.Command, args []string) {
	return func(cmd *cobra.Command, args []string) {
		if err := w.getWorkflowInstance(context.Background(), cmd, args); err != nil {
			return
		}
		if err := w.notInDebugMode(); err != nil {
			cmd.Println(err)
			os.Exit(1)
		}
	}
}

func (w *WorkflowArgs) notInDebugMode() error {
	if w.WorkflowInstance.Debug {
		return nil
	}
	msg := "please make sure your workflow have the debug annotation [workflowrun.oam.dev/debug:true] then re-run the workflow"
	if w.Type == instanceTypeApplication {
		msg = "please make sure your application have the debug policy, you can add the debug policy by using `vela up -f <app.yaml> --debug`"
	}
	return fmt.Errorf("workflow %s is not in debug mode, %s", w.WorkflowInstance.Name, msg)
}
