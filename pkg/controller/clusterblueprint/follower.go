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
	"maps"
	"time"

	clustercommon "github.com/oam-dev/cluster-gateway/pkg/common"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/util/workqueue"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	"github.com/oam-dev/kubevela/pkg/oam/minclusters"
	"github.com/oam-dev/kubevela/pkg/oam/placeagain"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
)

const (
	// settles is how long a change is left for others that come with it, such as a second label.
	settles = 2 * time.Second
	// stillRuns is how soon an Application is looked at again that has to finish its workflow first.
	stillRuns = 30 * time.Second
)

// Follower has Applications placed again once their topologies come to other clusters than they were deployed by: one joined,
// left or changed its labels, or their project's environments or targets did.
type Follower struct{ client.Client }

// Reconcile implements reconcile.Reconciler. There is one request, for all Applications.
func (r *Follower) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	members, err := planeneeds.Load(ctx, r.Client)
	if err != nil {
		return reconcile.Result{}, err
	}
	// A pool opens its members to Applications itself, and has them leave, where they go by labels.
	poolSees := func(cluster string, byProject bool) bool {
		sc := members[cluster]
		return !byProject && sc != nil && sc.Labels[v1beta1.LabelClusterPool] != "" &&
			(sc.Annotations[v1beta1.AnnotationPoolMemberPlaced] == "" || clusterpool.Leaving(sc))
	}
	joins := func(cluster string, byProject bool) bool {
		sc := members[cluster]
		return (sc == nil || minclusters.Ready(sc)) && !poolSees(cluster, byProject)
	}
	leaves := func(cluster string, byProject bool) bool { return !poolSees(cluster, byProject) }

	wait := time.Duration(0)
	err = placeagain.Run(ctx, r.Client, time.Now(), func(app *v1beta1.Application) bool {
		if app.Status.Workflow == nil || !placeagain.Changed(ctx, r.Client, app, joins, leaves) {
			return false
		}
		if !app.Status.Workflow.Finished {
			// What it still deploys may be by the clusters as they are now.
			wait = stillRuns
			return false
		}
		return true
	})
	return reconcile.Result{RequeueAfter: wait}, err
}

// SetupWithManager watches for clusters that come, go, get ready or change their labels, and for projects whose environments
// or targets come to others.
func (r *Follower) SetupWithManager(mgr ctrl.Manager) error {
	type queue = workqueue.TypedRateLimitingInterface[reconcile.Request]
	look := func(q queue) { q.AddAfter(reconcile.Request{NamespacedName: client.ObjectKey{Name: "all"}}, settles) }
	all := handler.Funcs{
		CreateFunc: func(_ context.Context, _ event.CreateEvent, q queue) { look(q) },
		UpdateFunc: func(_ context.Context, _ event.UpdateEvent, q queue) { look(q) },
		DeleteFunc: func(_ context.Context, _ event.DeleteEvent, q queue) { look(q) },
	}
	b := ctrl.NewControllerManagedBy(mgr).Named("placeagain").
		Watches(&corev1.Secret{}, all, builder.WithPredicates(clusterChanges)).
		Watches(&v1beta1.SpokeCluster{}, all, builder.WithPredicates(getsReady))
	if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
		// Its CRD may be missing otherwise.
		b = b.Watches(&v1alpha1.Project{}, all, builder.WithPredicates(projectChanges))
	}
	return b.Complete(r)
}

func isCluster(o client.Object) bool {
	return o.GetNamespace() == multicluster.ClusterGatewaySecretNamespace && o.GetLabels()[clustercommon.LabelKeyClusterCredentialType] != ""
}

var clusterChanges = predicate.Funcs{
	CreateFunc: func(e event.CreateEvent) bool { return isCluster(e.Object) },
	UpdateFunc: func(e event.UpdateEvent) bool {
		return (isCluster(e.ObjectOld) || isCluster(e.ObjectNew)) && !maps.Equal(e.ObjectOld.GetLabels(), e.ObjectNew.GetLabels())
	},
	DeleteFunc:  func(e event.DeleteEvent) bool { return isCluster(e.Object) },
	GenericFunc: func(event.GenericEvent) bool { return false },
}

var getsReady = predicate.Funcs{
	CreateFunc: func(event.CreateEvent) bool { return false },
	UpdateFunc: func(e event.UpdateEvent) bool {
		was, is := e.ObjectOld.(*v1beta1.SpokeCluster)
		now, also := e.ObjectNew.(*v1beta1.SpokeCluster)
		return is && also && !minclusters.Ready(was) && minclusters.Ready(now)
	},
	DeleteFunc:  func(event.DeleteEvent) bool { return false },
	GenericFunc: func(event.GenericEvent) bool { return false },
}

var projectChanges = predicate.Funcs{
	UpdateFunc: func(e event.UpdateEvent) bool {
		was, is := e.ObjectOld.(*v1alpha1.Project)
		now, also := e.ObjectNew.(*v1alpha1.Project)
		return is && also && (!equality.Semantic.DeepEqual(was.Status.Environments, now.Status.Environments) || !equality.Semantic.DeepEqual(was.Status.Targets, now.Status.Targets))
	},
	DeleteFunc:  func(event.DeleteEvent) bool { return false },
	GenericFunc: func(event.GenericEvent) bool { return false },
}
