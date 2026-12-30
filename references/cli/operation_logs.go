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
	"slices"
	"strings"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/util/wait"
	"sigs.k8s.io/controller-runtime/pkg/client"

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"
	wfTypes "github.com/kubevela/workflow/pkg/types"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewOperationLogsCommand creates the `vela operation logs` command.
func NewOperationLogsCommand(c common.Args, ioStreams cmdutil.IOStreams) *cobra.Command {
	var step, cluster, output string
	cmd := &cobra.Command{
		Use:   "logs <name>",
		Short: "Show the logs of a step of an Operation.",
		Long: "Show the logs of a step of an Operation. A step has logs if its definition says where they are, with util.#Log. " +
			"--step can be left out where only one step has any. A pod's logs are followed until the step is over.",
		Example: "vela operation logs backup-abc123\nvela operation logs backup-abc123 --step snapshot --cluster eu-central-1",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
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
			id, logs, err := operationStepLogs(ctx, k8sClient, op, cluster, step)
			if err != nil {
				return err
			}
			if logs.Data || logs.Source != nil && len(logs.Source.Resources) > 0 {
				config, err := c.GetConfig()
				if err != nil {
					return err
				}
				config.Wrap(pkgmulticluster.NewTransportWrapper())
			}
			w := &WorkflowArgs{Args: c, Output: output, ControllerLabels: map[string]string{"app.kubernetes.io/name": "vela-core"},
				Over: whenStepOver(ctx, k8sClient, client.ObjectKeyFromObject(op), id)}
			return w.printLogs(ctx, k8sClient, ioStreams, logs, []string{fmt.Sprintf("stepSessionID=%q", id)})
		},
	}
	cmd.Flags().StringVarP(&step, FlagStep, "s", "", "the step whose logs to show, or a pass of a loop")
	cmd.Flags().StringVar(&cluster, FlagCluster, "", "the cluster whose workflow has the step, where the Operation runs in several")
	cmd.Flags().StringVarP(&output, "output", "o", defaultLogOutputFormat, "output format for logs, support: [default, raw, json]")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// stepPollInterval is how often a followed step is looked at.
const stepPollInterval = 2 * time.Second

// whenStepOver gets the time once the run of a step with the given ID is over.
func whenStepOver(ctx context.Context, k8sClient client.Client, op client.ObjectKey, id string) <-chan time.Time {
	over := make(chan time.Time, 1)
	go func() {
		_ = wait.PollUntilContextCancel(ctx, stepPollInterval, true, func(ctx context.Context) (bool, error) {
			return stepOver(ctx, k8sClient, op, id), nil
		})
		over <- time.Now()
	}()
	return over
}

// stepOver reports whether the run of a step with the given ID is over: it has ended, another has replaced it, or its
// Operation has ended or is gone.
func stepOver(ctx context.Context, k8sClient client.Client, key client.ObjectKey, id string) bool {
	op := &v2alpha1.Operation{}
	if err := k8sClient.Get(ctx, key, op); err != nil {
		return apierrors.IsNotFound(err)
	}
	if op.IsTerminal() {
		return true
	}
	for _, ws := range op.Status.Workflows {
		for _, s := range ws.Steps {
			for _, run := range append([]workflowv1alpha1.StepStatus{s.StepStatus}, s.SubStepsStatus...) {
				if run.ID == id {
					return wfTypes.IsStepFinish(run.Phase, run.Reason)
				}
			}
		}
	}
	return true
}

// operationStepLogs is where the logs of step are, and the ID of its latest run. Without a step it is the only one with logs.
func operationStepLogs(ctx context.Context, k8sClient client.Client, op *v2alpha1.Operation, cluster, step string) (string, *wfTypes.LogConfig, error) {
	workflows, err := operationWorkflows(op, cluster)
	if err != nil {
		return "", nil, err
	}
	if len(workflows) > 1 {
		return "", nil, fmt.Errorf("operation %q runs in %s: say which with --%s", op.Name, strings.Join(op.Spec.Clusters, ", "), FlagCluster)
	}
	if len(workflows) == 0 || workflows[0].ContextBackend == nil {
		return "", nil, fmt.Errorf("operation %q has not started", op.Name)
	}
	ws, kept, logs := &workflows[0], &corev1.ConfigMap{}, map[string]*wfTypes.LogConfig{}
	if err := k8sClient.Get(ctx, client.ObjectKey{Namespace: op.Namespace, Name: ws.ContextBackend.Name}, kept); err != nil {
		return "", nil, errors.Wrap(err, "read where the logs are")
	}
	if raw := kept.Data[wfTypes.ContextKeyLogConfig]; raw != "" {
		if err := json.Unmarshal([]byte(raw), &logs); err != nil {
			return "", nil, errors.Wrap(err, "read where the logs are")
		}
	}
	ids, asked, with := map[string]string{}, []string{step}, []string(nil)
	for _, s := range ws.Steps {
		names := []string{s.Name}
		ids[s.Name] = s.ID
		for _, sub := range s.SubStepsStatus {
			names, ids[sub.Name] = append(names, sub.Name), sub.ID
		}
		if s.Name == step {
			asked = names
		}
		for _, name := range names {
			if logs[name] != nil {
				with = append(with, name)
			}
		}
	}
	if step != "" {
		if _, ran := ids[step]; !ran {
			return "", nil, fmt.Errorf("step %s of operation %q has not started, or there is none", step, op.Name)
		}
		if logs[step] != nil {
			return ids[step], logs[step], nil
		}
		if children := dispatchedBy(ws, asked...); len(children) > 0 {
			var names []string
			for _, c := range children {
				names = append(names, c.Name)
			}
			return "", nil, fmt.Errorf("step %s has no logs of its own, but the Operations it started may: %s", step, strings.Join(names, ", "))
		}
		with = slices.DeleteFunc(with, func(name string) bool { return !slices.Contains(asked, name) })
	}
	switch len(with) {
	case 0:
		if step != "" {
			return "", nil, fmt.Errorf("step %s has no logs: its definition does not say where they are", step)
		}
		return "", nil, fmt.Errorf("no step of operation %q has logs", op.Name)
	case 1:
		return ids[with[0]], logs[with[0]], nil
	}
	return "", nil, fmt.Errorf("several steps have logs, %s: say which with --%s", strings.Join(with, ", "), FlagStep)
}
