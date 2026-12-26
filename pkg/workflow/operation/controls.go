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

package operation

import (
	"context"
	"fmt"

	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/rollout"
)

// WorkflowAction is what an Operation may do to the workflow of the Application it runs against.
type WorkflowAction string

const (
	// WorkflowSuspend stops the workflow where it is, and the rollouts under way.
	WorkflowSuspend WorkflowAction = "suspend"
	// WorkflowResume has a suspended workflow go on, and its rollouts.
	WorkflowResume WorkflowAction = "resume"
	// WorkflowRestart runs the workflow again, from the start or from one step.
	WorkflowRestart WorkflowAction = "restart"
	// WorkflowTerminate ends the workflow, as failed.
	WorkflowTerminate WorkflowAction = "terminate"
	// WorkflowRollback puts the Application back to the last revision that succeeded.
	WorkflowRollback WorkflowAction = "rollback"
)

// ControlWorkflow does action to the workflow of the Application at key, and says what it did. Done again, as after a
// stop, it changes nothing more. What only writes the workflow's status is done with account, and first; what reaches
// past it, to rollouts, revisions, trackers and the workflow's context, with kubevela.
func ControlWorkflow(account, kubevela context.Context, cli client.Client, key client.ObjectKey, action WorkflowAction, step string) (string, error) {
	if step != "" && action != WorkflowRestart {
		return "", fmt.Errorf("step is given and the action is %s: only restart takes a step", action)
	}
	message := ""
	err := retry.RetryOnConflict(retry.DefaultBackoff, func() (err error) {
		message, err = controlWorkflow(account, kubevela, cli, key, action, step)
		return err
	})
	return message, err
}

func controlWorkflow(account, kubevela context.Context, cli client.Client, key client.ObjectKey, action WorkflowAction, step string) (string, error) {
	reader := account
	if action == WorkflowRollback || step != "" {
		reader = kubevela
	}
	app := &v1beta1.Application{}
	if err := cli.Get(reader, key, app); err != nil {
		return "", err
	}
	workflow, of := app.Status.Workflow, "the workflow of Application "+app.Name
	switch action {
	case WorkflowRollback:
		return "rolled Application " + app.Name + " back", NewApplicationWorkflowOperator(cli, nil, app).Rollback(kubevela)
	case WorkflowRestart:
		if step != "" {
			return "restarted " + of + " from step " + step, NewApplicationWorkflowStepOperator(cli, nil, app).Restart(kubevela, step)
		}
		if workflow == nil {
			return of + " is starting already", nil
		}
		return "restarted " + of, NewApplicationWorkflowOperator(cli, nil, app).Restart(account)
	case WorkflowSuspend, WorkflowResume, WorkflowTerminate:
	default:
		return "", fmt.Errorf("there is no action %q", action)
	}

	if workflow == nil {
		return "", fmt.Errorf("Application %s has no workflow yet", app.Name) //nolint:staticcheck // a kind starts with a capital
	}
	if action == WorkflowTerminate {
		if workflow.Terminated || workflow.Finished {
			return of + " is over already", nil
		}
		return "terminated " + of, TerminateWorkflow(account, cli, app)
	}
	if workflow.Terminated {
		return "", fmt.Errorf("%s was terminated: restart it instead", of)
	}
	if action == WorkflowSuspend {
		if err := SuspendWorkflow(account, cli, app, ""); err != nil {
			return "", err
		}
		return "suspended " + of, rollout.SuspendRollout(kubevela, cli, app, nil)
	}
	if err := ResumeWorkflow(account, cli, app, ""); err != nil {
		return "", err
	}
	_, err := rollout.ResumeRollout(kubevela, cli, app, nil)
	return "resumed " + of, err
}
