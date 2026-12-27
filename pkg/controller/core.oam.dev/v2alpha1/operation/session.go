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

package operation

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/people"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// sessionOver is why op may not start, or "": it was started from a role, and the session has ended before any step ran.
// One that has run a step goes on without the session, and a child is part of a run that has.
func (r *Reconciler) sessionOver(ctx context.Context, op *v2alpha1.Operation) (string, error) {
	who := op.Spec.Invoker
	if who == nil || op.Status.FirstStepTime != nil || opoperation.IsChild(op) {
		return "", nil
	}
	open, err := people.SessionOpen(ctx, r.APIReader, who.User, who.Credential, time.Now())
	if err != nil {
		return "", errors.Wrap(err, "find whether the session the Operation was started from is open")
	}
	if open {
		return "", nil
	}
	_, role, _ := sessions.RoleOf(who.User)
	by := ""
	if who.Person != "" {
		by = " that " + who.Person + " started it from"
	}
	return fmt.Sprintf("the session of role %s%s has ended, so it was not run: assume the role again and start a new Operation", role, by), nil
}

// noteFirstStep records in op that a step has run, once one has in ws. One that waits at g for approval has not.
func noteFirstStep(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, g *approvalGate) {
	if op.Status.FirstStepTime != nil {
		return
	}
	held := map[string]bool{}
	for _, ref := range g.waitingIn(ws, op.Status.Approval) {
		held[ref.Step] = true
	}
	for _, s := range ws.Steps {
		switch s.Phase { //nolint:exhaustive // the rest have run, or run now
		case "", workflowv1alpha1.WorkflowStepPhasePending, workflowv1alpha1.WorkflowStepPhaseSkipped:
			continue
		}
		if !held[s.Name] {
			now := metav1.Now()
			op.Status.FirstStepTime = &now
			return
		}
	}
}
