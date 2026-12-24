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
	"slices"
	"strings"

	coordinationv1 "k8s.io/api/coordination/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
)

// holder is how a Lease names op. A name holds no underscore, so the first ends it.
func holder(op *v2alpha1.Operation) string {
	return op.Name + "_" + string(op.UID)
}

// acquire takes the Lease on op's target in each cluster op has yet to finish in, or names the Operation that has one of
// them, and where. They are taken by the cluster's name, so that no two Operations hold what the other waits for.
func (r *Reconciler) acquire(ctx context.Context, op *v2alpha1.Operation) (heldBy, cluster string, err error) {
	if !opoperation.Exclusive(op, &op.Status.Template.Spec) {
		return "", "", nil
	}
	clusters := slices.Clone(op.Spec.Clusters)
	for i := range op.Status.Workflows {
		if ws := &op.Status.Workflows[i]; opoperation.WorkflowOver(ws) {
			clusters = slices.DeleteFunc(clusters, func(c string) bool { return c == ws.Cluster })
		}
	}
	slices.Sort(clusters)
	for _, c := range clusters {
		if heldBy, err := r.acquireIn(ctx, op, c); err != nil || heldBy != "" {
			return heldBy, c, err
		}
	}
	return "", "", nil
}

// acquireIn takes the Lease on op's target in cluster, or names the Operation that has it. The Lease is held for as long
// as its holder is there and not over, and never by the clock: after KubeVela was down, a run cut short still has its
// target.
func (r *Reconciler) acquireIn(ctx context.Context, op *v2alpha1.Operation, cluster string) (heldBy string, err error) {
	key := client.ObjectKey{Namespace: op.Namespace, Name: opoperation.LeaseName(op, cluster)}
	now := metav1.NowMicro()
	lease := &coordinationv1.Lease{}
	err = r.APIReader.Get(ctx, key, lease)
	missing := kerrors.IsNotFound(err)
	if err != nil && !missing {
		return "", err
	}
	if !missing {
		who := ptr.Deref(lease.Spec.HolderIdentity, "")
		if who == holder(op) && meta.IsStatusConditionTrue(op.Status.Conditions, v2alpha1.OperationConditionLeaseHeld) {
			return "", nil
		}
		if who != holder(op) {
			name, live, err := r.holds(ctx, op.Namespace, who)
			if err != nil || live {
				return name, err
			}
		}
	}
	lease.Namespace, lease.Name, lease.Labels = key.Namespace, key.Name, opoperation.LeaseLabels(op, cluster)
	lease.OwnerReferences = []metav1.OwnerReference{{APIVersion: v2alpha1.SchemeGroupVersion.String(), Kind: v2alpha1.OperationKind, Name: op.Name, UID: op.UID}}
	lease.Spec = coordinationv1.LeaseSpec{HolderIdentity: ptr.To(holder(op)), AcquireTime: &now, RenewTime: &now}
	// Either write fails if another Operation got there first, and the next look finds out which.
	if missing {
		err = r.Create(ctx, lease)
	} else {
		err = r.Update(ctx, lease)
	}
	return "", err
}

// holds reports whether who still holds its Lease, and its name.
func (r *Reconciler) holds(ctx context.Context, namespace, who string) (string, bool, error) {
	name, uid, _ := strings.Cut(who, "_")
	if name == "" {
		return "", false, nil
	}
	other := &v2alpha1.Operation{}
	if err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: namespace, Name: name}, other); err != nil {
		return "", false, client.IgnoreNotFound(err)
	}
	return name, string(other.UID) == uid && !other.IsTerminal(), nil
}

// release gives up the Leases op holds, if it does.
func (r *Reconciler) release(ctx context.Context, op *v2alpha1.Operation) error {
	if op.Spec.Target == nil {
		return nil
	}
	for _, cluster := range op.Spec.Clusters {
		if err := r.releaseIn(ctx, op, cluster); err != nil {
			return err
		}
	}
	return nil
}

func (r *Reconciler) releaseIn(ctx context.Context, op *v2alpha1.Operation, cluster string) error {
	lease := &coordinationv1.Lease{}
	key := client.ObjectKey{Namespace: op.Namespace, Name: opoperation.LeaseName(op, cluster)}
	if err := r.APIReader.Get(ctx, key, lease); err != nil {
		return client.IgnoreNotFound(err)
	}
	if ptr.Deref(lease.Spec.HolderIdentity, "") != holder(op) {
		return nil
	}
	err := r.Delete(ctx, lease, client.Preconditions{UID: &lease.UID, ResourceVersion: &lease.ResourceVersion})
	if kerrors.IsConflict(err) {
		return nil
	}
	return client.IgnoreNotFound(err)
}

// letGo releases the target of op, which is over, and says so.
func (r *Reconciler) letGo(ctx context.Context, op *v2alpha1.Operation) error {
	held := meta.FindStatusCondition(op.Status.Conditions, v2alpha1.OperationConditionLeaseHeld)
	if held == nil || (held.Status == metav1.ConditionFalse && held.Reason == leaseReleased) {
		return nil
	}
	if err := r.release(ctx, op); err != nil {
		return fmt.Errorf("release the target: %w", err)
	}
	read := op.DeepCopy()
	setCondition(op, v2alpha1.OperationConditionLeaseHeld, false, leaseReleased, "")
	return r.record(ctx, read, op)
}

// leaseReleased is the reason of a LeaseHeld condition whose Leases are all given up. False for any other reason, some may
// still be held: an Operation waiting for one has those before it.
const leaseReleased = "Released"

func setCondition(op *v2alpha1.Operation, kind string, is bool, reason, message string) {
	status := metav1.ConditionFalse
	if is {
		status = metav1.ConditionTrue
	}
	meta.SetStatusCondition(&op.Status.Conditions, metav1.Condition{Type: kind, Status: status, Reason: reason, Message: message, ObservedGeneration: op.Generation})
}

// summarise sets the conditions that follow from the rest of op's status, and drops what it no longer waits for.
func summarise(op *v2alpha1.Operation) {
	if op.Status.Phase != v2alpha1.OperationPhasePending {
		op.Status.WaitsFor = nil
	}
	switch {
	case op.Status.Template != nil:
		setCondition(op, v2alpha1.OperationConditionAdmitted, true, "Checked", "")
	case op.Status.Phase == v2alpha1.OperationPhaseFailed:
		setCondition(op, v2alpha1.OperationConditionAdmitted, false, "Refused", op.Status.Message)
	}
	phase := op.Status.Phase
	if phase == "" {
		phase = v2alpha1.OperationPhasePending
	}
	setCondition(op, v2alpha1.OperationConditionReady, phase == v2alpha1.OperationPhaseSucceeded, string(phase), op.Status.Message)
}
