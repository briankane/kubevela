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

// Package clusterpool has what says that a member of a ClusterPool is on its way out.
package clusterpool

import (
	"context"
	"strconv"
	"strings"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// Leaving says whether the member is on its way out.
func Leaving(sc *v1beta1.SpokeCluster) bool {
	return sc.DeletionTimestamp != nil || sc.Annotations[v1beta1.AnnotationPoolMemberLeaving] != ""
}

// Leave marks a member to go.
func Leave(ctx context.Context, cli client.Client, sc *v1beta1.SpokeCluster) error {
	return Annotate(ctx, cli, sc, v1beta1.AnnotationPoolMemberLeaving, metav1.Now().UTC().Format(time.RFC3339))
}

// Annotate sets one annotation of o, and writes nothing else.
func Annotate(ctx context.Context, cli client.Client, o client.Object, key, value string) error {
	was := o.DeepCopyObject().(client.Object)
	a := o.GetAnnotations()
	if a == nil {
		a = map[string]string{}
	}
	a[key] = value
	o.SetAnnotations(a)
	return cli.Patch(ctx, o, client.MergeFrom(was))
}

// Index is the number of the member that o is of, or nil.
func Index(o client.Object) *int32 {
	i, err := strconv.ParseInt(o.GetLabels()[v1beta1.LabelClusterPoolIndex], 10, 32)
	if err != nil || i < 0 {
		return nil
	}
	return ptr.To(int32(i))
}

// WaitsFor is the Operation of its pool that a member waits for, or nil. One that failed for a change that was called off, or
// that the pool has another in place of, is not waited for.
func WaitsFor(sc *v1beta1.SpokeCluster) *v1beta1.SpokeClusterPoolOperation {
	if Leaving(sc) {
		return nil
	}
	updating, _, _ := strings.Cut(sc.Annotations[v1beta1.AnnotationPoolMemberUpdating], " ")
	change := map[v1beta1.ClusterPoolOperationWhen]string{v1beta1.PoolBeforeUpdate: updating,
		v1beta1.PoolAfterUpdate: sc.Annotations[v1beta1.AnnotationPoolMemberUpdated], v1beta1.PoolBeforeRemove: sc.Annotations[v1beta1.AnnotationPoolMemberGoing]}
	if sc.Annotations[v1beta1.AnnotationPoolMemberPlaced] == "" {
		change[v1beta1.PoolJoin] = string(v1beta1.PoolJoin)
	}
	seen := map[v1beta1.ClusterPoolOperationWhen]bool{}
	for i := len(sc.Status.PoolOperations) - 1; i >= 0; i-- {
		o := &sc.Status.PoolOperations[i]
		// Those of one point run one after another, so only the last can be waited for.
		if seen[o.When] {
			continue
		}
		seen[o.When] = true
		if o.Result != v1beta1.PoolOperationSucceeded && o.Result != v1beta1.PoolOperationSkipped && o.For != "" && o.For == change[o.When] {
			return o
		}
	}
	return nil
}
