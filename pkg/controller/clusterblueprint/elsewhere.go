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
	"time"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/placeagain"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	pkgpolicy "github.com/oam-dev/kubevela/pkg/policy"
)

// lookAgain is how soon a cluster that still doesn't answer is looked at again, as others may have come up to take what is on it.
const lookAgain = time.Minute

// Elsewhere has the Applications on a cluster that doesn't answer placed again, once they have waited for it as long as they do.
type Elsewhere struct{ client.Client }

// Reconcile implements reconcile.Reconciler.
func (r *Elsewhere) Reconcile(ctx context.Context, req reconcile.Request) (reconcile.Result, error) {
	members, err := planeneeds.Load(ctx, r.Client)
	if err != nil {
		return reconcile.Result{}, err
	}
	sc := members[req.Name]
	if sc == nil || sc.Namespace != req.Namespace || sc.Status.UnansweredSince == nil {
		return reconcile.Result{}, nil
	}
	var apps v1beta1.ApplicationList
	if err := r.List(ctx, &apps); err != nil {
		return reconcile.Result{}, err
	}
	now, next := time.Now(), lookAgain
	due := map[client.ObjectKey]time.Time{}
	for i := range apps.Items {
		app := &apps.Items[i]
		at, is := pkgpolicy.StartsElsewhere(app, sc.Name, members)
		switch {
		case !is:
		case at.After(now):
			next = min(next, at.Sub(now))
		default:
			due[client.ObjectKeyFromObject(app)] = at
		}
	}
	for key, at := range due {
		if err := placeagain.Run(ctx, r.Client, at, func(app *v1beta1.Application) bool { return client.ObjectKeyFromObject(app) == key }); err != nil {
			return reconcile.Result{}, err
		}
	}
	return reconcile.Result{RequeueAfter: max(next, time.Second)}, nil
}

// SetupWithManager watches for clusters that stop answering.
func (r *Elsewhere) SetupWithManager(mgr ctrl.Manager) error {
	quiet := func(o client.Object) bool {
		sc, is := o.(*v1beta1.SpokeCluster)
		return is && sc.Status.UnansweredSince != nil
	}
	return ctrl.NewControllerManagedBy(mgr).Named("startelsewhere").
		For(&v1beta1.SpokeCluster{}, builder.WithPredicates(predicate.Funcs{
			CreateFunc:  func(e event.CreateEvent) bool { return quiet(e.Object) },
			UpdateFunc:  func(e event.UpdateEvent) bool { return quiet(e.ObjectNew) && !quiet(e.ObjectOld) },
			DeleteFunc:  func(event.DeleteEvent) bool { return false },
			GenericFunc: func(event.GenericEvent) bool { return false },
		})).Complete(r)
}
