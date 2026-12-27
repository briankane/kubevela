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

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	workflowoperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// workflowControl is how a step of op controls the workflow of op's Application. What takes more than the Application's
// status KubeVela does itself, with own, but only for a template of the system namespace: whoever writes any other would
// have its access by it, so theirs does no more than the account it runs as may.
func (r *Reconciler) workflowControl(own context.Context, op *v2alpha1.Operation) oamprovidertypes.ControlWorkflow {
	return func(ctx context.Context, action, step, revision string) (oamprovidertypes.Outcome, error) {
		target := op.Spec.Target
		if !target.OfApplication() {
			return oamprovidertypes.Outcome{Failed: true, Message: "the Operation runs against no Application"}, nil
		}
		kubevela := own
		if op.Status.Template.Namespace != oam.SystemDefinitionNamespace {
			kubevela = ctx
		}
		message, err := workflowoperation.ControlWorkflow(ctx, kubevela, r.StepClient,
			client.ObjectKey{Namespace: op.Namespace, Name: target.ApplicationName()}, workflowoperation.WorkflowControl{
				Action: workflowoperation.WorkflowAction(action), Step: step, Revision: revision, Run: fmt.Sprintf("%.8s", op.UID)})
		if err != nil && opoperation.Passing(err) {
			return oamprovidertypes.Outcome{}, err
		}
		if err != nil {
			return oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf("%s: %s", action, err)}, nil
		}
		return oamprovidertypes.Outcome{Message: message}, nil
	}
}
