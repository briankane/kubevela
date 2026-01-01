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

	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/rolloutqueue"
)

// holdUpgrade is what sc waits for before it is sent revision, or "". It starts the Operation there is a template for. A rollout
// moves a cluster only once that is over, and what it moved, or put back, waits for nothing here.
func (r *Reconciler) holdUpgrade(ctx context.Context, sc *v1beta1.SpokeCluster, revision string) (string, error) {
	if !r.Operations || movedByRollout(sc) {
		return "", nil
	}
	var by *v2alpha1.OperationActor
	if ref := sc.Spec.BlueprintRef; ref != nil && ref.Revision == revision {
		by = operation.VersionChangedBy(sc)
	}
	hold, err := fleet.HoldUpgrade(ctx, r.Client, sc, revision, by)
	if err != nil {
		return "", fmt.Errorf("find what the upgrade of cluster %s waits for: %w", sc.Name, err)
	}
	return hold.Message, fleet.SayUpgrade(ctx, r.Client, sc, hold)
}

func movedByRollout(sc *v1beta1.SpokeCluster) bool {
	return sc.Status.Rollout != nil && sc.Status.Rollout.MovedAt != nil && sc.Spec.BlueprintRef != nil && sc.Spec.BlueprintRef.Revision == ""
}

// endUpgrades ends the Operations that upgrade sc to a version it is no longer to go to, and says no more of one that it waited
// for once it goes to none.
func (r *Reconciler) endUpgrades(ctx context.Context, sc *v1beta1.SpokeCluster) error {
	if !r.Operations {
		return fleet.SayUpgrade(ctx, r.Client, sc, operation.Hold{})
	}
	at, to, awaited := sc.Status.DispatchedRevision, sc.Assigned(), fleet.Awaited(sc)
	if awaited != "" {
		ro, err := rolloutqueue.Holder(sc, func(name string) (*v1beta1.ClusterRollout, error) {
			ro := &v1beta1.ClusterRollout{}
			if err := r.uncached().Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: name}, ro); err != nil {
				return nil, client.IgnoreNotFound(err)
			}
			return ro, nil
		})
		if err != nil {
			return err
		}
		if ro == nil || ro.Over() {
			awaited = ""
		}
	}
	if err := fleet.EndUpgrades(ctx, r.Client, sc, at, to, awaited); err != nil {
		return err
	}
	if (to == "" || to == at) && awaited == "" {
		return fleet.SayUpgrade(ctx, r.Client, sc, operation.Hold{})
	}
	return nil
}

// ends lets through a ClusterRollout that is over, or gone: its clusters no longer wait to be moved.
var ends = predicate.Funcs{
	CreateFunc: func(event.CreateEvent) bool { return false },
	UpdateFunc: func(e event.UpdateEvent) bool {
		was, ok := e.ObjectOld.(*v1beta1.ClusterRollout)
		is, ok2 := e.ObjectNew.(*v1beta1.ClusterRollout)
		return ok && ok2 && !was.Over() && is.Over()
	},
	GenericFunc: func(event.GenericEvent) bool { return false },
}

// rolledOut are the clusters of o, a ClusterRollout.
func rolledOut(_ context.Context, o client.Object) []reconcile.Request {
	ro, ok := o.(*v1beta1.ClusterRollout)
	if !ok {
		return nil
	}
	var out []reconcile.Request
	for _, c := range ro.Status.Clusters {
		out = append(out, reconcile.Request{NamespacedName: client.ObjectKey{Namespace: ro.Namespace, Name: c.Name}})
	}
	return out
}
