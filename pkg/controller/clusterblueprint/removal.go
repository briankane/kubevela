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

package clusterblueprint

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// mayHold puts the finalizer on sc that has its deletion wait, where some template is for that, and otherwise takes it off, so
// that a hub that has none deletes clusters without KubeVela's core controller.
func (r *Reconciler) mayHold(ctx context.Context, sc *v1beta1.SpokeCluster) error {
	holds := false
	if r.Operations {
		var err error
		if holds, err = operation.HoldsClusterRemoval(ctx, r.Client, sc); err != nil {
			return err
		}
	}
	switch has := controllerutil.ContainsFinalizer(sc, v1beta1.SpokeClusterRemovalFinalizer); {
	case holds && !has:
		return r.finalizer(ctx, sc, v1beta1.SpokeClusterRemovalFinalizer, controllerutil.AddFinalizer)
	case has && !holds:
		return r.finalizer(ctx, sc, v1beta1.SpokeClusterRemovalFinalizer, controllerutil.RemoveFinalizer)
	}
	return nil
}

// heldBy are the clusters whose deletion o, an OperationTemplate, may be for: every one, where it is for that of clusters.
func (r *Reconciler) heldBy(ctx context.Context, o client.Object) []reconcile.Request {
	tmpl, ok := o.(*v2alpha1.OperationTemplate)
	if !ok || tmpl.Namespace != oam.SystemDefinitionNamespace || !tmpl.Spec.Attach.Removal() || operation.Scope(&tmpl.Spec.Attach) != v2alpha1.OperationAttachScopeCluster {
		return nil
	}
	all, err := r.mine(ctx, "")
	if err != nil {
		return nil
	}
	out := make([]reconcile.Request, len(all))
	for i := range all {
		out[i].NamespacedName = client.ObjectKeyFromObject(&all[i])
	}
	return out
}

// holdRemoval is whether sc, which is being deleted, waits for an Operation, which it starts. Nothing of sc may go until then.
// The finalizer says that it was not let go yet: once it is off, sc is never held again, since some of it may be gone. Whatever
// upgrades it ends.
func (r *Reconciler) holdRemoval(ctx context.Context, sc *v1beta1.SpokeCluster) (bool, error) {
	if r.Operations {
		if err := fleet.EndUpgrades(ctx, r.Client, sc); err != nil {
			return false, err
		}
	}
	if err := fleet.SayUpgrade(ctx, r.Client, sc, operation.Hold{}); err != nil {
		return false, client.IgnoreNotFound(err)
	}
	if !controllerutil.ContainsFinalizer(sc, v1beta1.SpokeClusterRemovalFinalizer) {
		return false, nil
	}
	hold, err := r.removal(ctx, sc)
	if err != nil {
		return false, fmt.Errorf("find what the removal of cluster %s waits for: %w", sc.Name, err)
	}
	if err := r.sayRemoval(ctx, sc, hold); err != nil {
		return false, client.IgnoreNotFound(err)
	}
	if hold.Held {
		return true, nil
	}
	return false, client.IgnoreNotFound(r.finalizer(ctx, sc, v1beta1.SpokeClusterRemovalFinalizer, controllerutil.RemoveFinalizer))
}

// removal is how the removal of sc stands with its Operation. A cluster that KubeVela never reached has nothing for one to keep,
// and in a namespace that is going Kubernetes lets no Operation be created.
func (r *Reconciler) removal(ctx context.Context, sc *v1beta1.SpokeCluster) (operation.Hold, error) {
	free := operation.Hold{Reason: tenancy.RemovalReleased}
	if !r.Operations || clusterdata.NeverReached(sc) {
		return free, nil
	}
	ns := &corev1.Namespace{}
	err := r.uncached().Get(ctx, client.ObjectKey{Name: sc.Namespace}, ns)
	if client.IgnoreNotFound(err) != nil {
		return free, fmt.Errorf("read namespace %s: %w", sc.Namespace, err)
	}
	if apierrors.IsNotFound(err) || ns.DeletionTimestamp != nil {
		free.Message = "namespace " + sc.Namespace + " is being deleted, and nothing can run in it"
		return free, nil
	}
	is, err := fleet.Describe(ctx, r.Client, sc)
	if err != nil {
		return free, err
	}
	return operation.HoldRemoval(ctx, r.Client, operation.Removal{
		Target: v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: sc.Name}, UID: sc.UID, By: operation.DeletedBy(sc), Cluster: sc,
		Describe: func() (*v2alpha1.OperationRemoved, string) {
			return &v2alpha1.OperationRemoved{UID: sc.UID, Namespace: sc.Namespace,
				Cluster: &v2alpha1.OperationRemovedCluster{OperationCluster: *is, Destroyed: sc.TakesDown()}}, ""
		}})
}

// sayRemoval writes hold on sc. One that nothing was ever for says nothing.
func (r *Reconciler) sayRemoval(ctx context.Context, sc *v1beta1.SpokeCluster, hold operation.Hold) error {
	was := sc.DeepCopy()
	if !hold.Held && meta.FindStatusCondition(sc.Status.Conditions, tenancy.ConditionRemovalHeld) == nil {
		return nil
	}
	cond := metav1.Condition{Type: tenancy.ConditionRemovalHeld, Status: metav1.ConditionFalse, Reason: hold.Reason, Message: hold.Message, ObservedGeneration: sc.Generation}
	if hold.Held {
		cond.Status = metav1.ConditionTrue
	}
	meta.SetStatusCondition(&sc.Status.Conditions, cond)
	if !equality.Semantic.DeepEqual(was.Status, sc.Status) {
		// The connect controller writes the other conditions, and the list is written whole.
		if err := clusterrequires.PatchStatus(ctx, r.Client, sc, was, true); err != nil {
			return err
		}
	}
	if !hold.Held {
		return nil
	}
	next := sc.Status.DeepCopy()
	stays(sc, next, v1beta1.SpokeDegraded, "deletion blocked: "+hold.Message)
	return r.write(ctx, sc, next)
}

// changedCluster is the SpokeCluster that o, an Operation, removes or upgrades.
func changedCluster(_ context.Context, o client.Object) []reconcile.Request {
	op, ok := o.(*v2alpha1.Operation)
	if !ok || op.Spec.Target == nil {
		return nil
	}
	if (op.Spec.Removal == nil || op.Spec.Removal.Cluster == nil) && (op.Spec.Upgrade == nil || op.Spec.Upgrade.Cluster == nil) {
		return nil
	}
	return []reconcile.Request{{NamespacedName: operation.TargetKey(op.Namespace, op.Spec.Target)}}
}
