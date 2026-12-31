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
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// reasonWaitingForCluster is the reason of a Project's Ready condition while it is removed and its own cluster is still there.
const reasonWaitingForCluster = "WaitingForCluster"

func isSpokeCluster(mr v1beta1.ManagedResource) bool {
	return mr.GroupVersionKind().GroupKind() == spokeClusterGVK.GroupKind()
}

// clustersFirst are what a tracker has with the SpokeClusters ahead of the rest, which may be what they run on.
func clustersFirst(all []v1beta1.ManagedResource) []v1beta1.ManagedResource {
	out := slices.Clone(all)
	slices.SortStableFunc(out, func(a, b v1beta1.ManagedResource) int {
		switch x, y := isSpokeCluster(a), isSpokeCluster(b); {
		case x == y:
			return 0
		case x:
			return -1
		}
		return 1
	})
	return out
}

// waitsForCluster reports whether a cluster made for p, which is being removed, is still there, and says so on p. One that
// is let go of is no longer p's.
func (r *Reconciler) waitsForCluster(ctx context.Context, p *v1alpha1.Project) (bool, error) {
	spokes, err := tenancy.SpokeClusters(ctx, r.Client)
	if err != nil {
		return false, err
	}
	var names []string
	for i := range spokes {
		if tenancy.ClusterProject(&spokes[i]) == tenancy.ProjectNamespace(p) {
			names = append(names, spokes[i].GetName())
		}
	}
	if len(names) == 0 {
		return false, nil
	}
	slices.Sort(names)
	was := p.Status.DeepCopy()
	meta.SetStatusCondition(&p.Status.Conditions, metav1.Condition{Type: "Ready", Status: metav1.ConditionFalse, Reason: reasonWaitingForCluster, ObservedGeneration: p.Generation,
		Message: "waiting for " + strings.Join(names, ", ") + " to be removed"})
	if equality.Semantic.DeepEqual(was, &p.Status) {
		return true, nil
	}
	return true, client.IgnoreNotFound(r.Client.Status().Update(ctx, p))
}
