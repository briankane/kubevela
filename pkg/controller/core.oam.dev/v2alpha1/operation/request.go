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
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/util/retry"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfContext "github.com/kubevela/workflow/pkg/context"
	"github.com/kubevela/workflow/pkg/executor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	workflowoperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
)

// maxAttempts is how many entries status.attempts keeps.
const maxAttempts = 50

// answer does what status.request asks and records it in status.attempts, in a write of its own: nothing has run yet, so
// a conflict with a newer request costs only another look.
func (r *Reconciler) answer(ctx context.Context, op *v2alpha1.Operation) error {
	request, asked, wasOver := op.Status.Request, op.DeepCopy(), op.IsTerminal()
	attempt := v2alpha1.OperationAttempt{Action: request.Action, By: request.By, Person: request.Person, Cluster: request.Cluster, Step: request.Step,
		FailedOnly: request.FailedOnly, Only: request.Only, RefreshInputs: request.RefreshInputs, StepSession: request.StepSession, StartTime: request.Time}
	now := metav1.Now()
	if err := workflowoperation.Apply(ctx, r.APIReader, r.Client, op, request); err != nil {
		if opoperation.Passing(err) || kerrors.ReasonForError(err) != metav1.StatusReasonUnknown {
			return err
		}
		asked.DeepCopyInto(op)
		attempt.Refused, attempt.EndTime = err.Error(), &now
	} else {
		switch request.Action {
		case v2alpha1.OperationActionTerminate, v2alpha1.OperationActionSkip:
			endAttempts(op)
			attempt.EndTime = &now
		case v2alpha1.OperationActionSuspend, v2alpha1.OperationActionApprove:
			attempt.EndTime = &now
		case v2alpha1.OperationActionResume:
			// Over when the run is.
		case v2alpha1.OperationActionRestart:
			endAttempts(op)
			forgetRun(op, request.Cluster)
			if wasOver && meta.FindStatusCondition(op.Status.Conditions, v2alpha1.OperationConditionLeaseHeld) != nil {
				// Another Operation may have the target since.
				setCondition(op, v2alpha1.OperationConditionLeaseHeld, false, "Restarted", "")
			}
		}
	}
	op.Status.Request = nil
	op.Status.Attempts = append(op.Status.Attempts, attempt)
	if over := len(op.Status.Attempts) - maxAttempts; over > 0 {
		op.Status.Attempts = op.Status.Attempts[over:]
		op.Status.DroppedAttempts += int64(over)
	}
	summarise(op)
	return r.Status().Update(ctx, op)
}

// endAttempts closes the attempts that were waiting on the run.
func endAttempts(op *v2alpha1.Operation) {
	end := op.Status.CompletionTime
	if end == nil {
		now := metav1.Now()
		end = &now
	}
	for i := range op.Status.Attempts {
		if op.Status.Attempts[i].EndTime == nil {
			op.Status.Attempts[i].EndTime = end
		}
	}
}

// forgetRun drops what the engine holds in memory of the run op restarts in cluster, or in all of them when it is "". It
// takes fewer steps than it last counted as a stale read, and runs nothing until that count expires.
func forgetRun(op *v2alpha1.Operation, cluster string) {
	executor.InitStepStatusCache(context.Background())
	for _, c := range op.Spec.Clusters {
		if cluster == "" || c == cluster {
			name := instanceName(op, c)
			executor.StepStatusCache.Delete(executor.StepStatusCacheKey(name, op.Namespace))
			wfContext.CleanupMemoryStore(name, op.Namespace)
		}
	}
}

// record writes how op's status differs from read, whatever else was written since: a request made while the steps ran
// must neither be lost nor cost the record of what they did. It tries for a while, and on past KubeVela being told to
// stop, since the steps cannot be asked again.
func (r *Reconciler) record(ctx context.Context, read, op *v2alpha1.Operation) error {
	summarise(op)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), recordTimeout)
	defer cancel()
	want := op.DeepCopy()
	return retry.OnError(recordBackoff, opoperation.Passing, func() error {
		want.DeepCopyInto(op)
		return r.Status().Patch(ctx, op, client.MergeFrom(read))
	})
}

const recordTimeout = 20 * time.Second

var recordBackoff = wait.Backoff{Duration: 200 * time.Millisecond, Factor: 2, Steps: 6}

// starting writes that step is about to run in cluster, beside any others of this reconcile, and into read, so that the record of
// what they did clears it.
func (r *Reconciler) starting(ctx context.Context, read *v2alpha1.Operation, cluster, step string) error {
	if ref := (v2alpha1.OperationStepRef{Cluster: cluster, Step: step}); !slices.Contains(read.Status.Starting, ref) {
		read.Status.Starting = append(read.Status.Starting, ref)
	}
	raw, err := json.Marshal(map[string]interface{}{"status": map[string]interface{}{"starting": read.Status.Starting}})
	if err != nil {
		return err
	}
	return r.Status().Patch(ctx, read.DeepCopy(), client.RawPatch(types.MergePatchType, raw))
}

// cutShort leaves op Suspended on the steps KubeVela stopped during.
func (r *Reconciler) cutShort(ctx context.Context, read, op *v2alpha1.Operation) (ctrl.Result, error) {
	if op.Status.FirstStepTime == nil {
		now := metav1.Now()
		op.Status.FirstStepTime = &now
	}
	op.Status.Phase = v2alpha1.OperationPhaseSuspended
	op.Status.Message = fmt.Sprintf("KubeVela stopped while %s ran, and cannot tell whether it finished: look, then resume to run it again, or terminate",
		opoperation.StepNames(op, op.Status.Starting))
	if equality.Semantic.DeepEqual(read, op) {
		return ctrl.Result{}, nil
	}
	return ctrl.Result{}, r.record(ctx, read, op)
}
