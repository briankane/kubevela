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
	"slices"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

// ConditionTargetPaused is the condition of an Application that is True while an Operation has it leave a target as it is.
const ConditionTargetPaused = "TargetReconciliationSuspended"

// MayPause reports whether op could have app leave its target as it is, now or once a step runs.
func MayPause(op *v2alpha1.Operation, app *v1beta1.Application) bool {
	return op.Namespace == app.Namespace && op.Spec.Target.OfApplication() && op.Spec.Target.ApplicationName() == app.Name && !op.IsTerminal() &&
		(op.Status.Template == nil || op.Status.Template.Spec.SuspendTargetReconciliation)
}

// PausedIn are the clusters where op's target is left as it is: from the first step in any of them, all those the run is
// not over in. One it has yet to reach is among them, since its first step there doesn't wait for a correction that is
// under way. A run that waits before its first step, for approval or to be resumed, leaves the Application to it.
func PausedIn(op *v2alpha1.Operation) []string {
	if op.IsTerminal() || op.Status.Template == nil || !op.Status.Template.Spec.SuspendTargetReconciliation || !op.Spec.Target.OfApplication() {
		return nil
	}
	var in []string
	begun := false
	for i := range op.Status.Workflows {
		ws := &op.Status.Workflows[i]
		begun = begun || begunIn(op, ws)
		if !WorkflowOver(ws) {
			in = append(in, ws.Cluster)
		}
	}
	if !begun {
		return nil
	}
	return in
}

// Pauses reports whether op has the Application leave component as it is in cluster. A component of "" is what the
// Application has beside its components.
func Pauses(op *v2alpha1.Operation, component, cluster string) bool {
	in := PausedIn(op)
	if len(in) == 0 || op.Spec.Target.Kind == v2alpha1.OperationTargetComponent && op.Spec.Target.Name != component {
		return false
	}
	// A template that runs once does so in the hub, for every cluster the Application is in.
	return op.Status.Template.Spec.Attach.RunOnce || slices.Contains(in, cluster)
}

// begunIn reports whether a step of ws has started since op was last restarted. KubeVela writes that one starts before it does.
func begunIn(op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus) bool {
	if slices.ContainsFunc(op.Status.Starting, func(ref v2alpha1.OperationStepRef) bool { return ref.Cluster == ws.Cluster }) {
		return true
	}
	return op.Status.FirstStepTime != nil && slices.ContainsFunc(ws.Steps, func(s v2alpha1.OperationWorkflowStepStatus) bool {
		switch s.Phase { //nolint:exhaustive // the rest have run, or run now
		case "", workflowv1alpha1.WorkflowStepPhasePending, workflowv1alpha1.WorkflowStepPhaseSkipped:
			return false
		}
		return op.Status.Approval == nil || !slices.Contains(op.Status.Approval.WaitingFor, v2alpha1.OperationStepRef{Cluster: ws.Cluster, Step: s.Name})
	})
}
