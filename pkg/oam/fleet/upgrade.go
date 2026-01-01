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

package fleet

import (
	"context"
	"slices"

	"github.com/Masterminds/semver/v3"
	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// RevisionOf is the ClusterBlueprintRevision that up, a cluster's upgrade, moves it to.
func RevisionOf(up *v2alpha1.OperationUpgraded) string { return up.Cluster.Blueprint + "-v" + up.To }

// GoesTo reports whether sc is to be on revision: it is assigned it, or is in a rollout that has still to move it there.
func GoesTo(sc *v1beta1.SpokeCluster, revision string) bool {
	return sc.Assigned() == revision || Awaited(sc) == revision
}

// Awaited is the revision that a rollout has still to move sc to, or "". The rollout may be over, or gone.
func Awaited(sc *v1beta1.SpokeCluster) string {
	in, ref := sc.Status.Rollout, sc.Spec.BlueprintRef
	if in == nil || in.MovedAt != nil || in.PutBack || ref == nil || ref.Revision != "" || clusterrequires.VersionOf(ref.Name, in.To) == "" {
		return ""
	}
	return in.To
}

// upgradeTo is how sc moves to revision from what it was last sent, or nil where that is no later version of the same blueprint.
func upgradeTo(sc *v1beta1.SpokeCluster, revision string) *v2alpha1.OperationUpgraded {
	if sc.Spec.BlueprintRef == nil {
		return nil
	}
	blueprint, at := sc.Spec.BlueprintRef.Name, sc.Status.DispatchedRevision
	from, to := clusterrequires.VersionOf(blueprint, at), clusterrequires.VersionOf(blueprint, revision)
	if from == "" || to == "" || from == to {
		return nil
	}
	was, err := semver.NewVersion(from)
	is, err2 := semver.NewVersion(to)
	if err == nil && err2 == nil && !was.LessThan(is) {
		return nil
	}
	return &v2alpha1.OperationUpgraded{UID: sc.UID, Namespace: sc.Namespace, From: from, To: to, Revision: at, Clusters: []string{sc.Name},
		Cluster: &v2alpha1.OperationUpgradedCluster{Blueprint: blueprint, Since: sc.Status.DispatchedAt}}
}

// BeforeUpgrade is the template that runs before sc moves to revision, and how it moves, or nil for both where none does.
func BeforeUpgrade(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, revision string) (*v2alpha1.OperationTemplate, *v2alpha1.OperationUpgraded, error) {
	up := upgradeTo(sc, revision)
	if up == nil {
		return nil, nil, nil
	}
	tmpl, err := operation.FindClusterUpgrade(ctx, cli, sc, operation.ClusterUpgrade(sc.Namespace, up.Cluster.Blueprint), up.From, up.To)
	if err != nil || tmpl == nil {
		return nil, nil, err
	}
	return tmpl, up, nil
}

// Upgrading is the upgrade that UpgradeHeld says sc waits in, with its Operation once there is one, or nil for both.
func Upgrading(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) (*v2alpha1.OperationUpgraded, *v2alpha1.Operation, error) {
	if !meta.IsStatusConditionTrue(sc.Status.Conditions, operation.ConditionUpgradeHeld) {
		return nil, nil, nil
	}
	up := upgradeTo(sc, sc.Assigned())
	if up == nil {
		up = upgradeTo(sc, Awaited(sc))
	}
	if up == nil {
		return nil, nil, nil
	}
	op, err := operation.CurrentUpgrade(ctx, cli, sc, up)
	return up, op, err
}

// Awaits reports whether sc has still to go where op, an upgrade, takes it, and op is the last that was started for that.
func Awaits(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, op *v2alpha1.Operation) (bool, error) {
	up := op.Spec.Upgrade
	if up == nil || up.Cluster == nil || up.UID != sc.UID || !GoesTo(sc, RevisionOf(up)) {
		return false, nil
	}
	is := upgradeTo(sc, RevisionOf(up))
	if is == nil {
		return false, nil
	}
	last, err := operation.CurrentUpgrade(ctx, cli, sc, is)
	return last != nil && last.Name == op.Name, err
}

// HoldUpgrade is how the move of sc to revision stands with its Operation, which it starts if there is a template for one. Going
// to an earlier version waits for none. by is who moves it, or nil where nobody is on record.
func HoldUpgrade(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster, revision string, by *v2alpha1.OperationActor) (operation.Hold, error) {
	up := upgradeTo(sc, revision)
	if up == nil {
		return operation.Hold{Reason: tenancy.RemovalReleased}, nil
	}
	up.ChangedBy = by
	ops, err := operation.UpgradesOf(ctx, cli, sc)
	if err != nil {
		return operation.Hold{}, err
	}
	for _, op := range ops {
		// It has steps to run on the version that the cluster is on.
		if !op.IsTerminal() && op.Spec.Upgrade.To == up.From && operation.UpgradeLetGo(op) {
			return operation.Hold{Held: true, Reason: tenancy.RemovalWaitingForOperation, Message: "waits for Operation " + op.Namespace + "/" + op.Name + ", of its upgrade to " + up.From}, nil
		}
	}
	first := ""
	if sc.Status.Connection != v1beta1.ConnectionStateConnected {
		// One that can't be found out is said by HoldUpgrade.
		if tmpl, _, err := BeforeUpgrade(ctx, cli, sc, revision); err == nil && tmpl != nil {
			first = "waits for the cluster to be connected"
		}
	}
	held := meta.IsStatusConditionTrue(sc.Status.Conditions, operation.ConditionUpgradeHeld)
	return operation.HoldUpgrade(ctx, cli, sc, v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: sc.Name}, *up, held, first)
}

// SayUpgrade writes hold on sc, which says nothing of an upgrade that is not held.
func SayUpgrade(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster, hold operation.Hold) error {
	was := sc.DeepCopy()
	if hold.Held {
		meta.SetStatusCondition(&sc.Status.Conditions, metav1.Condition{Type: operation.ConditionUpgradeHeld, Status: metav1.ConditionTrue,
			Reason: hold.Reason, Message: hold.Message, ObservedGeneration: sc.Generation})
	} else {
		meta.RemoveStatusCondition(&sc.Status.Conditions, operation.ConditionUpgradeHeld)
	}
	if equality.Semantic.DeepEqual(was.Status.Conditions, sc.Status.Conditions) {
		return nil
	}
	// The connect controller writes the other conditions, and the list is written whole.
	return clusterrequires.PatchStatus(ctx, cli, sc, was, true)
}

// EndUpgrades asks for the Operations to end that upgrade sc to what it is no longer to be on. to are the revisions it is still
// going to, or is on. One that upgraded it to what it is on now runs on.
func EndUpgrades(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster, to ...string) error {
	ops, err := operation.UpgradesOf(ctx, cli, sc)
	if err != nil {
		return err
	}
	for _, op := range ops {
		if op.IsTerminal() || op.Spec.Upgrade.Cluster == nil || slices.Contains(to, RevisionOf(op.Spec.Upgrade)) {
			continue
		}
		if err := operation.EndOperation(ctx, cli, sc, op); err != nil {
			return err
		}
	}
	return nil
}
