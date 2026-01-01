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
	"github.com/oam-dev/kubevela/pkg/access/people"
	oamoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// checkApproval is why request cannot approve op as it stands, or nil; CheckApprover is whether they may.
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
	}
	return nil
}

// CheckApprover is why whoever made request may not approve op, or nil: nobody approves a run they asked for or
// restarted, one that removes what they removed or upgrades what they moved, one that their change of the component led to, or the same one twice, whichever of their names they use and in
// or out of a role. Where nobody can be named for a role, the approval does not count.
func CheckApprover(op *v2alpha1.Operation, request *v2alpha1.OperationRequest, links people.Links) error {
	a, who := op.Status.Approval, people.Recorded(request.By, request.Person)
	if a == nil {
		return nil
	}
	if op.Spec.Invoker == nil {
		return fmt.Errorf("operation %s does not say who created it, so nobody may approve it", op.Name)
	}
	if who == "" {
		return fmt.Errorf("nobody can be named for %s, so its approval does not count: assume the role again", request.By)
	}
	changedBy, changed := "", "migrates the component whose type was changed by"
	if op.Spec.Migration != nil {
		changedBy = op.Spec.Migration.ChangedBy
		if op.Spec.Migration.Part != "" {
			changed = "migrates a part of the component that was last changed by"
		}
	}
	same := func(name string) bool { return name != "" && links.Person(name) == links.Person(who) }
	for _, did := range []struct{ what, user, person string }{
		{"was created by", op.Spec.Invoker.User, op.Spec.Invoker.Person},
		{changed, changedBy, ""},
		{"was restarted by", a.RestartedBy, ""},
	} {
		if did.user == "" {
			continue
		}
		person := people.Recorded(did.user, did.person)
		if person == "" {
			return fmt.Errorf("operation %s %s %s, and nobody can be named for that, so nobody may approve it: create it again", op.Name, did.what, did.user)
		}
		if same(person) {
			return fmt.Errorf("operation %s %s %s, so somebody else must approve it", op.Name, did.what, who)
		}
	}
	if why := TheirChange(op, who, links); why != "" {
		return fmt.Errorf("operation %s %s", op.Name, why)
	}
	if slices.ContainsFunc(a.Approvals, func(g v2alpha1.OperationApprovalGiven) bool { return same(g.By) }) {
		return fmt.Errorf("%s has approved operation %s already, and it needs %d people", who, op.Name, a.Needed)
	}
	return nil
}

// TheirChange is why who may not approve op, or what it dispatched, for having removed what op removes, or moved what it upgrades, or
// "". Where nobody can be named for that, or is on record for deleting it, nobody may.
func TheirChange(op *v2alpha1.Operation, who string, links people.Links) string {
	if up := op.Spec.Upgrade; up != nil && up.ChangedBy != nil {
		return theirs("is for the move to version "+up.To+" by", "moves it", up.ChangedBy, who, links)
	}
	if op.Spec.Removal == nil {
		return ""
	}
	by := oamoperation.RemovedBy(op)
	if by == nil {
		return "removes what nobody is on record for deleting, so nobody may approve it until somebody who can be named deletes that again"
	}
	return theirs("removes what was removed by", "removes that", by, who, links)
}

func theirs(did, does string, by *v2alpha1.OperationActor, who string, links people.Links) string {
	if by.User == "" {
		return ""
	}
	switch person := people.Recorded(by.User, by.Person); {
	case person == "":
		return did + " " + by.User + ", and nobody can be named for that, so nobody may approve it until somebody who can be named " + does + " again"
	case links.Person(person) == links.Person(who):
		return did + " " + who + ", so somebody else must approve it"
	}
	return ""
}

// whoAsked is the username to keep for whoever made request: whoever is behind a role, or else as it was made.
func whoAsked(request *v2alpha1.OperationRequest) string {
	if request.Person != "" {
		return request.Person
	}
	return request.By
}

// approve records request's approval, and lets the run go on once it is the last one needed. The steps it held start their
// clocks then: a step's timeout is for its work, not for the wait.
func approve(op *v2alpha1.Operation, request *v2alpha1.OperationRequest) {
	a := op.Status.Approval
	given := v2alpha1.OperationApprovalGiven{By: whoAsked(request), Time: metav1.Now()}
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
