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
	"strings"
	"time"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	addonutil "github.com/oam-dev/kubevela/pkg/utils/addon"
)

// removalRequeue is how soon an Application whose removal is held is looked at again: what refuses its Operation, two
// templates or an account, is not watched, nor are the Operations it waits for.
const removalRequeue = 30 * time.Second

// holdRemoval is whether app, which is being deleted, waits for an Operation, which it starts. Nothing of app may go until
// then. One that is let go is never held again, since some of it may be gone.
func (r *Reconciler) holdRemoval(ctx context.Context, app *v1beta1.Application) (operation.Hold, error) {
	var none operation.Hold
	was := app.Status.GetCondition(tenancy.ConditionRemovalHeld).Status
	begun := was == corev1.ConditionUnknown && app.Status.Phase == common.ApplicationDeleting
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || was == corev1.ConditionFalse || begun {
		return none, nil
	}
	var hold operation.Hold
	var err error
	if app.Namespace == oam.SystemDefinitionNamespace {
		hold, err = r.holdAddon(ctx, app, was == corev1.ConditionTrue)
	} else {
		hold, err = r.holdApplication(ctx, app)
	}
	if err != nil {
		return none, fmt.Errorf("find what the removal of Application %s waits for: %w", app.Name, err)
	}
	if !hold.Held && was == corev1.ConditionUnknown {
		// Nothing was ever for it, so there is nothing to say.
		return none, nil
	}
	cond := condition.Condition{Type: tenancy.ConditionRemovalHeld, Status: corev1.ConditionFalse, LastTransitionTime: metav1.Now(),
		Reason: condition.ConditionReason(hold.Reason), Message: hold.Message}
	if hold.Held {
		cond.Status = corev1.ConditionTrue
	}
	app.Status.SetConditions(cond)
	if err := r.patchStatus(ctx, app, common.ApplicationDeleting); err != nil {
		return none, fmt.Errorf("say what the removal of Application %s waits for: %w", app.Name, err)
	}
	return hold, nil
}

// holdAddon is holdRemoval of app if it is an addon's: the rest of vela-system is the platform's own, and waits for nothing.
func (r *Reconciler) holdAddon(ctx context.Context, app *v1beta1.Application, was bool) (operation.Hold, error) {
	target := operation.AddonTarget(app)
	if target == nil && was {
		// Without its label it is still the addon it was when it was held.
		target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: addonutil.AppName2Addon(app.Name)}
	}
	if target == nil {
		return operation.Hold{}, nil
	}
	if err := r.endUpgrades(ctx, app, ""); err != nil {
		return operation.Hold{}, err
	}
	return operation.HoldRemoval(ctx, r.Client, operation.Removal{Target: *target, UID: app.UID, By: operation.DeletedBy(app), Describe: func() (*v2alpha1.OperationRemoved, string) {
		return &v2alpha1.OperationRemoved{UID: app.UID, Namespace: app.Namespace,
			Addon: &v2alpha1.OperationRemovedAddon{Version: app.Labels[oam.LabelAddonVersion], Clusters: clustersOf(app)}}, ""
	}})
}

// holdApplication is holdRemoval of an app that is no addon's. One whose workloads stay loses nothing, and in a namespace that
// is going Kubernetes lets no Operation be created.
func (r *Reconciler) holdApplication(ctx context.Context, app *v1beta1.Application) (operation.Hold, error) {
	free := operation.Hold{Reason: tenancy.RemovalReleased}
	if meta.FinalizerExists(app, oam.FinalizerOrphanResource) {
		return free, nil
	}
	ns := &corev1.Namespace{}
	err := r.reader().Get(ctx, client.ObjectKey{Name: app.Namespace}, ns)
	gone := apierrors.IsNotFound(err)
	if err != nil && !gone {
		return free, fmt.Errorf("read namespace %s: %w", app.Namespace, err)
	}
	if gone || ns.DeletionTimestamp != nil {
		free.Message = "namespace " + app.Namespace + " is being deleted, and nothing can run in it"
		return free, nil
	}
	first, err := r.lastRuns(ctx, app)
	if err != nil {
		return free, err
	}
	hold, err := operation.HoldRemoval(ctx, r.Client, operation.Removal{
		Target: v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app.Name}, UID: app.UID, By: operation.DeletedBy(app), Application: app,
		Describe: func() (*v2alpha1.OperationRemoved, string) {
			was := &v2alpha1.OperationRemovedApplication{Clusters: clustersOf(app)}
			for _, c := range app.Spec.Components {
				was.Components = append(was.Components, v2alpha1.OperationRemovedComponent{Name: c.Name, Type: c.Type})
			}
			return &v2alpha1.OperationRemoved{UID: app.UID, Namespace: app.Namespace, Application: was}, first
		}})
	if err == nil && !hold.Held && first != "" && app.Status.GetCondition(tenancy.ConditionRemovalHeld).Status == corev1.ConditionTrue {
		// Somebody started one while it was held.
		return operation.Hold{Held: true, Reason: tenancy.RemovalWaitingForOthers, Message: first}, nil
	}
	return hold, err
}

// lastRuns says which Operations that run on app it waits for, or "". A migration among them is asked to end, since the rollout
// it is part of never will.
func (r *Reconciler) lastRuns(ctx context.Context, app *v1beta1.Application) (string, error) {
	running, err := operation.RunningOn(ctx, r.Client, app)
	if err != nil || len(running) == 0 {
		return "", err
	}
	names := make([]string, 0, len(running))
	for _, op := range running {
		if operation.MigrationOf(op, app) {
			if err := operation.EndOperation(ctx, r.Client, app, op); err != nil {
				return "", err
			}
		}
		names = append(names, op.Namespace+"/"+op.Name)
	}
	return "waits for Operation " + strings.Join(names, ", ") + " to be over", nil
}

// clustersOf are the clusters app has objects in, by name.
func clustersOf(app *v1beta1.Application) []string {
	var out []string
	for _, o := range app.Status.AppliedResources {
		out = append(out, normaliseCluster(o.Cluster))
	}
	slices.Sort(out)
	return slices.Compact(out)
}
