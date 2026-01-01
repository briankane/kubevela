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

package application

import (
	"context"
	"fmt"
	"slices"

	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/addon"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// holdUpgrade is whether app is an addon whose move to a later version waits for an Operation, which it starts. Until then
// app is not parsed, revised, dispatched or collected, so the version that is installed stays as it is. What an upgrade that
// waits for nothing left to be applied beside app is applied here, and waited for too: app is looked at again with it there.
func (r *Reconciler) holdUpgrade(ctx context.Context, app *v1beta1.Application) (operation.Hold, error) {
	target := operation.AddonTarget(app)
	if target == nil {
		return operation.Hold{}, nil
	}
	was := app.Status.GetCondition(operation.ConditionUpgradeHeld)
	hold, err := r.upgradeHold(ctx, app, *target, was.Status == corev1.ConditionTrue)
	if err != nil {
		return hold, fmt.Errorf("find what the upgrade of addon %s waits for: %w", target.Name, err)
	}
	if hold.Held {
		app.Status.SetConditions(condition.Condition{Type: operation.ConditionUpgradeHeld, Status: corev1.ConditionTrue, LastTransitionTime: metav1.Now(),
			Reason: condition.ConditionReason(hold.Reason), Message: hold.Message})
		if err := r.patchStatus(ctx, app, common.ApplicationRunningWorkflow); err != nil {
			return hold, fmt.Errorf("say what the upgrade of addon %s waits for: %w", target.Name, err)
		}
		return hold, nil
	}
	applied, err := addon.ApplyStaged(auth.ContextWithUserInfo(ctx, app), ctx, r.reader(), r.Client, app)
	if err != nil {
		return hold, fmt.Errorf("apply the definitions of version %s of addon %s: %w", app.Labels[oam.LabelAddonVersion], target.Name, err)
	}
	app.Status.Conditions = slices.DeleteFunc(app.Status.Conditions, func(c condition.Condition) bool {
		return c.Type == operation.ConditionUpgradeHeld
	})
	hold.Held = applied
	return hold, nil
}

// upgradeHold is how the upgrade that app, the addon target, is in stands with its Operation. An Operation for a version app
// no longer is to move to is ended.
func (r *Reconciler) upgradeHold(ctx context.Context, app *v1beta1.Application, target v2alpha1.OperationTarget, was bool) (operation.Hold, error) {
	free := operation.Hold{Reason: tenancy.RemovalReleased}
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return free, nil
	}
	templates, err := operation.UpgradeTemplates(ctx, r.Client, target.Name)
	if err != nil || (len(templates) == 0 && !was) {
		return free, err
	}
	to := app.Labels[oam.LabelAddonVersion]
	if err := r.endUpgrades(ctx, app, to); err != nil {
		return free, err
	}
	move, err := operation.FindMove(ctx, r.Client, app, to)
	if err != nil || move == nil {
		return free, err
	}
	move.Clusters = clustersOf(app)
	return operation.HoldUpgrade(ctx, r.Client, app, target, *move, was)
}

// endUpgrades asks for the Operations to end that upgrade app to another version than to.
func (r *Reconciler) endUpgrades(ctx context.Context, app *v1beta1.Application, to string) error {
	ops := &v2alpha1.OperationList{}
	if err := r.List(ctx, ops, client.InNamespace(app.Namespace)); err != nil {
		return fmt.Errorf("list the addon's Operations: %w", err)
	}
	for i := range ops.Items {
		op := &ops.Items[i]
		if op.Spec.Upgrade == nil || op.Spec.Upgrade.To == to || op.IsTerminal() || !metav1.IsControlledBy(op, app) {
			continue
		}
		if err := endOperation(ctx, r.Client, app, op); err != nil {
			return err
		}
	}
	return nil
}

// endOperation asks for op, which app no longer wants, to end.
func endOperation(ctx context.Context, cli client.Client, app *v1beta1.Application, op *v2alpha1.Operation) error {
	if op.DeletionTimestamp != nil || op.Status.Request != nil && op.Status.Request.Action == v2alpha1.OperationActionTerminate {
		return nil
	}
	was, now := op.DeepCopy(), metav1.Now()
	asks := op.DeepCopy()
	asks.Status.Request = &v2alpha1.OperationRequest{Action: v2alpha1.OperationActionTerminate, By: operation.EndedFor(app), Time: &now}
	err := cli.Status().Patch(ctx, asks, client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{}))
	if kerrors.IsConflict(err) || kerrors.IsNotFound(err) {
		// The next reconcile sees what it has become.
		return nil
	}
	if err != nil {
		return fmt.Errorf("end Operation %s, which is no longer wanted: %w", op.Name, err)
	}
	op.Status.Request = asks.Status.Request
	return nil
}

// reader reads past the cache where it can.
func (r *Reconciler) reader() client.Reader {
	if r.APIReader != nil {
		return r.APIReader
	}
	return r.Client
}
