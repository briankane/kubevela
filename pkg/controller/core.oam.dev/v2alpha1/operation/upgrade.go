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

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// upgrade is how an upgrade-target step of op has the new version rolled out. The controller that holds it lets it go once it
// sees the step running, and the step waits until that version is rolled out. KubeVela looks for it, with own: the account
// the step runs as need not be able to.
func (r *Reconciler) upgrade(own context.Context, op *v2alpha1.Operation) oamprovidertypes.UpgradeTarget {
	return func() (oamprovidertypes.Outcome, error) {
		fail := func(format string, args ...interface{}) (oamprovidertypes.Outcome, error) {
			return oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf(format, args...)}, nil
		}
		up := op.Spec.Upgrade
		if up == nil {
			return fail("the Operation upgrades nothing")
		}
		if up.Tenant != nil {
			return r.upgradeTenant(own, op)
		}
		if up.Cluster != nil {
			return r.upgradeCluster(own, op)
		}
		addon, app := op.Spec.Target.Name, &v1beta1.Application{}
		err := r.APIReader.Get(own, opoperation.TargetKey(op.Namespace, op.Spec.Target), app)
		switch {
		case err != nil && !apierrors.IsNotFound(err):
			return oamprovidertypes.Outcome{}, fmt.Errorf("look for addon %s: %w", addon, err)
		case err != nil || app.UID != up.UID || app.DeletionTimestamp != nil:
			return fail("addon %s is being removed, or was", addon)
		case app.Labels[oam.LabelAddonVersion] != up.To:
			return fail("addon %s is to be at version %s now, not %s", addon, app.Labels[oam.LabelAddonVersion], up.To)
		}
		if done, err := opoperation.RolledOut(own, r.Client, app, up.To); err != nil || done {
			return oamprovidertypes.Outcome{}, err
		}
		return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for version %s of addon %s to be rolled out: its Application is %s", up.To, addon, app.Status.Phase)}, nil
	}
}

// upgradeTenant is how the move of a Tenant to the version op upgrades it to stands. It is over once all that the version has
// for the Tenant is there and healthy.
func (r *Reconciler) upgradeTenant(own context.Context, op *v2alpha1.Operation) (oamprovidertypes.Outcome, error) {
	up, name, t := op.Spec.Upgrade, op.Spec.Target.Name, &v1alpha1.Tenant{}
	fail := func(format string, args ...interface{}) (oamprovidertypes.Outcome, error) {
		return oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf(format, args...)}, nil
	}
	err := r.APIReader.Get(own, client.ObjectKey{Name: name}, t)
	is := t.Status.Blueprint
	switch {
	case client.IgnoreNotFound(err) != nil:
		return oamprovidertypes.Outcome{}, fmt.Errorf("look for Tenant %s: %w", name, err)
	case err != nil || t.UID != up.UID || t.DeletionTimestamp != nil:
		return fail("Tenant %s is being removed, or was", name)
	case is == nil || is.Name != up.Tenant.Blueprint || is.Namespace != up.Tenant.BlueprintNamespace:
		return fail("Tenant %s follows blueprint %s no more", name, up.Tenant.Blueprint)
	case is.Revision == up.Revision:
		return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for Tenant %s to move to version %s of blueprint %s", name, up.To, is.Name)}, nil
	case is.Revision != tenancy.RevisionName(is.Name, up.To):
		return fail("Tenant %s is on %s now, not on version %s", name, is.Revision, up.To)
	}
	ready := meta.FindStatusCondition(t.Status.Conditions, "BlueprintReady")
	if ready != nil && ready.Status == metav1.ConditionTrue {
		return oamprovidertypes.Outcome{}, nil
	}
	why := ""
	if ready != nil {
		why = ": " + ready.Message
	}
	return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for version %s of blueprint %s to be set up for Tenant %s%s", up.To, is.Name, name, why)}, nil
}

// upgradeCluster is how the move of a cluster to the version op upgrades it to stands. It is over once every plane of the version
// is healthy there.
func (r *Reconciler) upgradeCluster(own context.Context, op *v2alpha1.Operation) (oamprovidertypes.Outcome, error) {
	up, name, sc := op.Spec.Upgrade, op.Spec.Target.Name, &v1beta1.SpokeCluster{}
	fail := func(format string, args ...interface{}) (oamprovidertypes.Outcome, error) {
		return oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf(format, args...)}, nil
	}
	err := r.APIReader.Get(own, client.ObjectKey{Namespace: op.Namespace, Name: name}, sc)
	ref, to := sc.Spec.BlueprintRef, fleet.RevisionOf(up)
	switch {
	case client.IgnoreNotFound(err) != nil:
		return oamprovidertypes.Outcome{}, fmt.Errorf("look for cluster %s: %w", name, err)
	case err != nil || sc.UID != up.UID || sc.DeletionTimestamp != nil:
		return fail("cluster %s is being removed, or was", name)
	case ref == nil || ref.Name != up.Cluster.Blueprint:
		return fail("cluster %s is on blueprint %s no more", name, up.Cluster.Blueprint)
	case !fleet.GoesTo(sc, to):
		return fail("cluster %s is not to be on version %s now", name, up.To)
	case sc.Status.DispatchedRevision != to:
		return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for cluster %s to be sent version %s of blueprint %s", name, up.To, ref.Name)}, nil
	}
	why := ""
	if h := sc.Status.Health; h != nil {
		if h.Status == v1beta1.SpokeHealthy {
			return oamprovidertypes.Outcome{}, nil
		}
		if h.Message != "" {
			why = ": " + h.Message
		}
	}
	return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for version %s of blueprint %s to be healthy on cluster %s%s", up.To, ref.Name, name, why)}, nil
}
