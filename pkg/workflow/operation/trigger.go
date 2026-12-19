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
	"io"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/apptrigger"
)

// TriggerOperator runs an Application trigger's workflow action as vela
// workflow does. An action with nothing to act on, such as suspending a
// workflow that has finished, does nothing.
type TriggerOperator struct {
	Client client.Client
}

// NewTriggerOperator is the operator Application triggers run with.
func NewTriggerOperator(cli client.Client) apptrigger.WorkflowOperator {
	return TriggerOperator{Client: cli}
}

// Operate runs action on app.
func (o TriggerOperator) Operate(ctx context.Context, app *v1beta1.Application, action v1beta1.ApplicationTriggerAction) error {
	wf := app.Status.Workflow
	running := wf != nil && !wf.Finished && !wf.Terminated
	var out io.Writer
	switch action.Type {
	case apptrigger.ActionSuspend:
		if !running || wf.Suspend {
			return nil
		}
		if action.Step != "" {
			return NewApplicationWorkflowStepOperator(o.Client, out, app).Suspend(ctx, action.Step)
		}
		return NewApplicationWorkflowOperator(o.Client, out, app).Suspend(ctx)
	case apptrigger.ActionResume:
		if wf == nil || wf.Terminated {
			return nil
		}
		if action.Step != "" {
			return NewApplicationWorkflowStepOperator(o.Client, out, app).Resume(ctx, action.Step)
		}
		return NewApplicationWorkflowOperator(o.Client, out, app).Resume(ctx)
	case apptrigger.ActionTerminate:
		if !running {
			return nil
		}
		return NewApplicationWorkflowOperator(o.Client, out, app).Terminate(ctx)
	case apptrigger.ActionRestartStep:
		if wf == nil {
			return fmt.Errorf("the workflow has not run yet")
		}
		return NewApplicationWorkflowStepOperator(o.Client, out, app).Restart(ctx, action.Step)
	case apptrigger.ActionRollback:
		return NewApplicationWorkflowOperator(o.Client, out, app).Rollback(ctx)
	}
	return fmt.Errorf("%s is not a workflow action", action.Type)
}
