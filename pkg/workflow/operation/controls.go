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
	"strings"

	"github.com/pkg/errors"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/rollout"
)

// WorkflowAction is what an Operation may do to the workflow of the Application it runs against.
type WorkflowAction string

const (
	// WorkflowSuspend stops the workflow where it is, and the rollouts under way, or one step and no rollouts.
	WorkflowSuspend WorkflowAction = "suspend"
	// WorkflowResume has a suspended workflow go on, and its rollouts, or one step and no rollouts.
	WorkflowResume WorkflowAction = "resume"
	// WorkflowRestart runs the workflow again, from the start or from one step.
	WorkflowRestart WorkflowAction = "restart"
	// WorkflowTerminate ends the workflow, as failed.
	WorkflowTerminate WorkflowAction = "terminate"
	// WorkflowRollback puts the Application back to the last revision that succeeded, or to one that is named.
	WorkflowRollback WorkflowAction = "rollback"
)

// WorkflowControl is one thing done to the workflow of an Application.
type WorkflowControl struct {
	Action WorkflowAction
	// Step is the one to suspend, resume or restart from. The whole workflow, if empty.
	Step string
	// Revision is the one to go back to, for a rollback only, as RevisionName takes it. The last that succeeded, if empty.
	Revision string
	// Run tells what asks for this from anything else that does. Asked again by the same, a rollback to Revision is done once.
	Run string
}

// ControlWorkflow does what control says to the workflow of the Application at key, and says what it did. Done again, as after a
// stop, it changes nothing more. What only writes the workflow's status is done with account, and first; what reaches
// past it, to rollouts, revisions, trackers and the workflow's context, with kubevela.
func ControlWorkflow(account, kubevela context.Context, cli client.Client, key client.ObjectKey, control WorkflowControl) (string, error) {
	if control.Step != "" && control.Action != WorkflowSuspend && control.Action != WorkflowResume && control.Action != WorkflowRestart {
		return "", fmt.Errorf("step is given, and %s takes no step", control.Action)
	}
	if control.Revision != "" && control.Action != WorkflowRollback {
		return "", fmt.Errorf("revision is given and the action is %s: only rollback takes a revision", control.Action)
	}
	message := ""
	err := retry.RetryOnConflict(retry.DefaultBackoff, func() (err error) {
		message, err = controlWorkflow(account, kubevela, cli, key, control)
		return err
	})
	return message, err
}

func controlWorkflow(account, kubevela context.Context, cli client.Client, key client.ObjectKey, control WorkflowControl) (string, error) {
	action, step := control.Action, control.Step
	reader := account
	if action == WorkflowRollback || action == WorkflowRestart && step != "" {
		reader = kubevela
	}
	app := &v1beta1.Application{}
	if err := cli.Get(reader, key, app); err != nil {
		return "", err
	}
	workflow, of := app.Status.Workflow, "the workflow of Application "+app.Name
	switch action {
	case WorkflowRollback:
		if control.Revision != "" {
			return rollbackOnce(kubevela, cli, app, control)
		}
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
		return "", fmt.Errorf("the Application %s has no workflow yet", app.Name)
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
	if step != "" {
		return controlStep(account, cli, app, action, step)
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

// controlStep suspends or resumes one step of the workflow of app, which has one that was not terminated.
func controlStep(ctx context.Context, cli client.Client, app *v1beta1.Application, action WorkflowAction, step string) (string, error) {
	of := fmt.Sprintf("step %s of the workflow of Application %s", step, app.Name)
	phase, found := phaseOf(app.Status.Workflow.Steps, step)
	if !found {
		return "", fmt.Errorf("the workflow of Application %s has no step %s that has started", app.Name, step)
	}
	if action == WorkflowSuspend {
		switch phase {
		case workflowv1alpha1.WorkflowStepPhaseSuspending:
			return of + " is suspended already", nil
		case workflowv1alpha1.WorkflowStepPhaseRunning:
			return "suspended " + of, SuspendWorkflow(ctx, cli, app, step)
		default:
			return "", fmt.Errorf("%s is not running: it is %s", of, phase)
		}
	}
	switch phase {
	case workflowv1alpha1.WorkflowStepPhaseSuspending:
		return "resumed " + of, ResumeWorkflow(ctx, cli, app, step)
	case workflowv1alpha1.WorkflowStepPhasePending:
		return "", fmt.Errorf("%s has not started", of)
	default:
		return of + " is not suspended: it has gone on already", nil
	}
}

func phaseOf(steps []workflowv1alpha1.WorkflowStepStatus, name string) (workflowv1alpha1.WorkflowStepPhase, bool) {
	for _, s := range steps {
		if s.Name == name {
			return s.Phase, true
		}
		for _, sub := range s.SubStepsStatus {
			if sub.Name == name {
				return sub.Phase, true
			}
		}
	}
	return "", false
}

// rollbackOnce puts app back to the revision control names, unless control's run has done so already.
func rollbackOnce(ctx context.Context, cli client.Client, app *v1beta1.Application, control WorkflowControl) (string, error) {
	name := RevisionName(app, control.Revision)
	version := fmt.Sprintf("rollback-%s-%s", strings.TrimPrefix(name, app.Name+"-"), control.Run)
	// One stopped half way has left KubeVela off for the Application, so it is not done.
	if oam.GetPublishVersion(app) == version && oam.GetControllerRequirement(app) == "" {
		return "rolled Application " + app.Name + " back to " + name + " already", nil
	}
	_, err := RollbackTo(ctx, cli, app, name, version)
	if errors.Is(err, ErrAtRevision) {
		return "Application " + app.Name + " is at " + name + " already", nil
	}
	return "rolled Application " + app.Name + " back to " + name, err
}
