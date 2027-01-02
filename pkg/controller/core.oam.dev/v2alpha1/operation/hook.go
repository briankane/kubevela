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

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	workflowoperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
)

// hookOf is what op's template says of the change that waits for op, or nil where nothing does. One whose template is gone
// waits for as long as it takes.
func (r *Reconciler) hookOf(ctx context.Context, op *v2alpha1.Operation) (*v2alpha1.OperationHook, error) {
	if !op.Hooked() {
		return nil, nil
	}
	if op.Spec.Pool != nil {
		return &v2alpha1.OperationHook{Timeout: op.Spec.Pool.Timeout}, nil
	}
	if op.Status.Template != nil {
		return op.Status.Template.Spec.Attach.Hook, nil
	}
	tmpl, err := opoperation.TemplateOf(ctx, r.Client, op.Namespace, op)
	if err != nil {
		return nil, client.IgnoreNotFound(err)
	}
	return tmpl.Spec.Attach.Hook, nil
}

// deadline is when the change that waits for op has waited as long as hook has it, or nil if that is never. A restart
// starts the wait again.
func deadline(op *v2alpha1.Operation, hook *v2alpha1.OperationHook) *time.Time {
	if hook == nil || hook.Timeout == nil {
		return nil
	}
	from := op.CreationTimestamp.Time
	for _, a := range op.Status.Attempts {
		if a.Action == v2alpha1.OperationActionRestart && a.Refused == "" && a.StartTime != nil && a.StartTime.After(from) {
			from = a.StartTime.Time
		}
	}
	at := from.Add(hook.Timeout.Duration)
	return &at
}

// due reports whether op is still to be looked at when its deadline comes. That of a removal does not count once it has let go:
// op waits for the target then, not the other way around.
func due(op *v2alpha1.Operation, hook *v2alpha1.OperationHook) bool {
	return !op.LetsGo() && !opoperation.ReachedRemoval(op) && (!op.IsTerminal() || hook.OnTimeout == v2alpha1.OperationOnTimeoutContinue)
}

// expire ends op, whose deadline has passed, and lets the change go on if hook says so.
func expire(op *v2alpha1.Operation, hook *v2alpha1.OperationHook) {
	if !op.IsTerminal() {
		workflowoperation.Cancel(op, fmt.Sprintf("did not succeed within %s", hook.Timeout.Duration))
	}
	if hook.OnTimeout == v2alpha1.OperationOnTimeoutContinue {
		op.Status.Skipped = &v2alpha1.OperationSkipped{Time: metav1.Now()}
	}
}

// sooner is res, but no later than at.
func sooner(res ctrl.Result, at time.Time) ctrl.Result {
	if left := max(time.Until(at), time.Second); res.RequeueAfter == 0 || left < res.RequeueAfter {
		res.RequeueAfter = left
	}
	return res
}
