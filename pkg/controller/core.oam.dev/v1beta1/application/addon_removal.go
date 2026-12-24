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
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"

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

// removalRequeue is how soon an addon whose removal is held is looked at again: what refuses its Operation, two templates
// or an account, is not watched.
const removalRequeue = 30 * time.Second

// holdAddon is whether app, which is being deleted, is an addon that waits for an Operation, which it starts. Nothing of
// app may go until then. One that is let go is never held again, since some of it may be gone.
func (r *Reconciler) holdAddon(ctx context.Context, app *v1beta1.Application) (operation.Hold, error) {
	var none operation.Hold
	was := app.Status.GetCondition(tenancy.ConditionRemovalHeld)
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) || was.Status == corev1.ConditionFalse {
		return none, nil
	}
	target := operation.AddonTarget(app)
	if target == nil && was.Status == corev1.ConditionTrue {
		// Without its label it is still the addon it was when it was held.
		target = &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: addonutil.AppName2Addon(app.Name)}
	}
	if target == nil {
		return none, nil
	}
	if err := r.endUpgrades(ctx, app, ""); err != nil {
		return none, err
	}
	hold, err := operation.HoldRemoval(ctx, r.Client, *target, app.UID, nil, func() (*v2alpha1.OperationRemoved, string) {
		return &v2alpha1.OperationRemoved{UID: app.UID, Namespace: app.Namespace,
			Addon: &v2alpha1.OperationRemovedAddon{Version: app.Labels[oam.LabelAddonVersion], Clusters: clustersOf(app)}}, ""
	})
	if err != nil {
		return none, fmt.Errorf("find what the removal of addon %s waits for: %w", target.Name, err)
	}
	if !hold.Held && was.Status == corev1.ConditionUnknown {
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
		return none, fmt.Errorf("say what the removal of addon %s waits for: %w", target.Name, err)
	}
	return hold, nil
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
