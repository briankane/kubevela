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
	"fmt"
	"slices"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	v2alpha1 "github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// checkApproval is why request cannot approve op, or nil. Nobody approves a run they asked for, or a migration that
// their change of the component led to.
func checkApproval(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) error {
	if !op.AwaitsApproval() {
		return fmt.Errorf("operation %s does not wait for approval", op.Name)
	}
	a := op.Status.Approval
	switch {
	case request.Step != "":
		return fmt.Errorf("an approval is for the whole run, so it names no step")
	case a.ExpiresAt != nil && !time.Now().Before(a.ExpiresAt.Time):
		return fmt.Errorf("operation %s waited for approval until %s, and is over", op.Name, a.ExpiresAt.Format(time.RFC3339))
	case op.Spec.Invoker == nil || request.By == op.Spec.Invoker.User:
		return fmt.Errorf("operation %s was created by %s, so somebody else must approve it", op.Name, request.By)
	case op.Spec.Migration != nil && request.By == op.Spec.Migration.ChangedBy:
		return fmt.Errorf("operation %s migrates the component because %s changed its type, so somebody else must approve it", op.Name, request.By)
	case request.By == a.RestartedBy:
		return fmt.Errorf("operation %s was restarted by %s, so somebody else must approve it", op.Name, request.By)
	case slices.ContainsFunc(a.Approvals, func(g v2alpha1.OperationApprovalGiven) bool { return g.By == request.By }):
		return fmt.Errorf("%s has approved operation %s already, and it needs %d people", request.By, op.Name, a.Needed)
	}
	return nil
}

// approve records request's approval, and lets the run go on once it is the last one needed. The steps it held start their
// clocks then: a step's timeout is for its work, not for the wait.
func approve(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) {
	a := op.Status.Approval
	given := v2alpha1.OperationApprovalGiven{By: request.By, Time: metav1.Now()}
	if request.Time != nil {
		given.Time = *request.Time
	}
	a.Approvals = append(a.Approvals, given)
	if int32(len(a.Approvals)) < a.Needed { //nolint:gosec // one a person
		return
	}
	for _, ws := range selected(op, "") {
		held := unstarted(op, ws.Cluster)
		for i := range ws.Steps {
			if held[ws.Steps[i].Name] {
				ws.Steps[i].FirstExecuteTime = metav1.Now()
			}
		}
	}
	a.WaitingFor, a.ExpiresAt = nil, nil
	if !anySuspended(op) {
		op.Status.Phase, op.Status.Message = v2alpha1.OperationPhaseRunning, ""
	}
}

// Lapse ends op, whose approval did not come in time.
func Lapse(op *v2alpha1.Operation) {
	Cancel(op, fmt.Sprintf("not approved by %s", op.Status.Approval.ExpiresAt.Format(time.RFC3339)))
}

// Cancel ends op as a terminate does, saying why.
func Cancel(op *v2alpha1.Operation, why string) {
	operator{operation: op}.terminate()
	op.Status.Message = why
}

// StatusReasonTargetDeleted is the reason of a step whose Operation's target went while it ran.
const StatusReasonTargetDeleted = "TargetDeleted"

// StatusReasonDisconnected is why what ran in a cluster ended before it began, as the cluster was known to be down.
const StatusReasonDisconnected = "ClusterDisconnected"

// LoseTarget ends what was running in op, whose target is gone.
func LoseTarget(op *v2alpha1.Operation, why string) {
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; !oamoperation.WorkflowOver(ws) {
			End(op, ws, workflowv1alpha1.WorkflowStateFailed, StatusReasonTargetDeleted, why)
		}
	}
}

// unstarted are the steps op holds in cluster, or held when it ended, for an approval.
func unstarted(op *v2alpha1.Operation, cluster string) map[string]bool {
	out := map[string]bool{}
	if op.Status.Approval != nil {
		for _, s := range op.Status.Approval.WaitingFor {
			if s.Cluster == cluster {
				out[s.Step] = true
			}
		}
	}
	return out
}
