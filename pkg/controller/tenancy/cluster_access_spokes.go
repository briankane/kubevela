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

package tenancy

import (
	"context"
	"errors"
	"fmt"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/util/retry"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	"github.com/oam-dev/kubevela/pkg/access/onclusters"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// A hub may have no SpokeClusters, so they are read without their Go type.
var spokeClusterGVK = schema.GroupVersionKind{Group: "core.oam.dev", Version: "v1beta1", Kind: "SpokeCluster"}

const (
	// finalizerClusterAccess is on a SpokeCluster while there is access on its cluster to take off again.
	finalizerClusterAccess = "access.oam.dev/cluster-access"
	// conditionPlatformAccess says whether the Platform's people have on the cluster what the hub gives them.
	conditionPlatformAccess = "PlatformAccessReady"
	// annotationSpokeOwner, on a credential Secret, is the <namespace>/<name> of the SpokeCluster that registered it.
	annotationSpokeOwner = "spokecluster.core.oam.dev/owner"

	spokeGoingRetry = 10 * time.Second
)

// spokeGoing is how long after its deletion a SpokeCluster is held for a cluster that cannot be reached. Its own controller
// detaches the cluster after a minute whatever is on it.
var spokeGoing = 20 * time.Second

func newSpokeCluster() *unstructured.Unstructured {
	sc := &unstructured.Unstructured{}
	sc.SetGroupVersionKind(spokeClusterGVK)
	return sc
}

// spokeClusters are the SpokeClusters by <namespace>/<name>.
func (a *ClusterAccess) spokeClusters(ctx context.Context) (map[string]*unstructured.Unstructured, error) {
	out := map[string]*unstructured.Unstructured{}
	if !a.SpokeClusters {
		return out, nil
	}
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(spokeClusterGVK.GroupVersion().WithKind("SpokeClusterList"))
	if err := a.Client.List(ctx, list); err != nil {
		return nil, err
	}
	for i := range list.Items {
		out[client.ObjectKeyFromObject(&list.Items[i]).String()] = &list.Items[i]
	}
	return out, nil
}

// leaves reports whether sc is being deleted, and its cluster detached with it.
func leaves(sc *unstructured.Unstructured) bool {
	policy, _, _ := unstructured.NestedString(sc.Object, "spec", "deletionPolicy")
	return sc.GetDeletionTimestamp() != nil && policy != "orphan"
}

// letGo takes access off the clusters whose SpokeClusters are being deleted, and lets go of those. owners are the
// SpokeClusters that registered each cluster. It reports whether one has to be tried again.
func (a *ClusterAccess) letGo(ctx context.Context, spokes map[string]*unstructured.Unstructured, owners map[string]string) (again bool, err error) {
	var errs []error
	for ref, sc := range spokes {
		if sc.GetDeletionTimestamp() == nil || !controllerutil.ContainsFinalizer(sc, finalizerClusterAccess) {
			continue
		}
		// One that is not the cluster's own leaves it to the one that is, and one with no registration cannot reach it.
		if leaves(sc) && owners[sc.GetName()] == ref {
			if err := a.clear(ctx, sc.GetName()); err != nil {
				if time.Since(sc.GetDeletionTimestamp().Time) < spokeGoing {
					klog.InfoS("Cluster access: a cluster being detached still has access on it", "cluster", sc.GetName(), "err", err)
					again = true
					continue
				}
				klog.ErrorS(err, "Cluster access: access is left on a cluster being detached", "cluster", sc.GetName())
			}
		}
		if err := a.hold(ctx, sc, false); err != nil {
			errs = append(errs, err)
		}
	}
	return again, errors.Join(errs...)
}

func (a *ClusterAccess) clear(ctx context.Context, cluster string) error {
	ctx, cancel := context.WithTimeout(multicluster.ContextWithClusterName(ctx, cluster), spokeGoing+clusterAnswer)
	defer cancel()
	if err := a.Clusters.answers(ctx, cluster); err != nil {
		return err
	}
	return a.sync(ctx, onclusters.OnCluster, onclusters.Objects{})
}

// hold puts the finalizer on sc, or takes it off.
func (a *ClusterAccess) hold(ctx context.Context, sc *unstructured.Unstructured, held bool) error {
	if controllerutil.ContainsFinalizer(sc, finalizerClusterAccess) == held {
		return nil
	}
	return a.change(ctx, sc, func(cur *unstructured.Unstructured) error {
		if held {
			if cur.GetDeletionTimestamp() != nil {
				return errors.New("the cluster is being detached")
			}
			controllerutil.AddFinalizer(cur, finalizerClusterAccess)
		} else {
			controllerutil.RemoveFinalizer(cur, finalizerClusterAccess)
		}
		return a.Client.Update(ctx, cur)
	})
}

// change has f write sc as it is now, again if somebody else wrote it meanwhile. One that has gone needs nothing.
func (a *ClusterAccess) change(ctx context.Context, sc *unstructured.Unstructured, f func(cur *unstructured.Unstructured) error) error {
	return client.IgnoreNotFound(retry.RetryOnConflict(retry.DefaultRetry, func() error {
		cur := newSpokeCluster()
		if err := a.Client.Get(ctx, client.ObjectKeyFromObject(sc), cur); err != nil {
			return err
		}
		return f(cur)
	}))
}

// say records on sc whether access is in step on its cluster. With nothing given there and nothing wrong, it says nothing.
func (a *ClusterAccess) say(ctx context.Context, sc *unstructured.Unstructured, given bool, failed error) error {
	return a.change(ctx, sc, func(cur *unstructured.Unstructured) error {
		conds, err := spokeConditions(cur)
		if err != nil {
			return err
		}
		before := append([]metav1.Condition{}, conds...)
		c := metav1.Condition{Type: conditionPlatformAccess, Status: metav1.ConditionTrue, Reason: "InStep",
			Message: "The platform's people have the access that the hub gives them on this cluster"}
		if failed != nil {
			c.Status, c.Reason = metav1.ConditionFalse, "NotSetUp"
			c.Message = fmt.Sprintf("The platform's people may not have the access that the hub gives them on this cluster. KubeVela is trying again: %v", failed)
		}
		if given || failed != nil {
			meta.SetStatusCondition(&conds, c)
		} else {
			meta.RemoveStatusCondition(&conds, conditionPlatformAccess)
		}
		if equality.Semantic.DeepEqual(before, append([]metav1.Condition{}, conds...)) {
			return nil
		}
		out := make([]any, len(conds))
		for i := range conds {
			if out[i], err = runtime.DefaultUnstructuredConverter.ToUnstructured(&conds[i]); err != nil {
				return err
			}
		}
		if cur.Object["status"] == nil {
			cur.Object["status"] = map[string]any{}
		}
		if err := unstructured.SetNestedSlice(cur.Object, out, "status", "conditions"); err != nil {
			return err
		}
		return a.Client.Status().Update(ctx, cur)
	})
}

func spokeConditions(sc *unstructured.Unstructured) ([]metav1.Condition, error) {
	raw, _, err := unstructured.NestedSlice(sc.Object, "status", "conditions")
	if err != nil {
		return nil, err
	}
	out := make([]metav1.Condition, len(raw))
	for i := range raw {
		m, ok := raw[i].(map[string]any)
		if !ok {
			return nil, fmt.Errorf("SpokeCluster %s has a condition that is not an object", sc.GetName())
		}
		if err := runtime.DefaultUnstructuredConverter.FromUnstructured(m, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}
