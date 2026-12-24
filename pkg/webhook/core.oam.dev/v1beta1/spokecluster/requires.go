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

package spokecluster

import (
	"context"
	"fmt"

	apiequality "k8s.io/apimachinery/pkg/api/equality"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// namespaceController is who deletes what is in a Namespace that goes. The clusters that rely on one another go together
// there, in no order.
const namespaceController = "system:serviceaccount:kube-system:namespace-controller"

// validateInUse refuses to take a cluster out of the range of versions that others require its blueprint in. next is nil
// where it is deleted. Where the one who asks breaks that on purpose, it warns of it instead.
func (h *ValidatingHandler) validateInUse(ctx context.Context, was, next *v1beta1.SpokeCluster) ([]string, error) {
	blueprint, revision, what, by := "", "", "deleting", was
	if next != nil {
		if was.Spec.BlueprintRef == nil || apiequality.Semantic.DeepEqual(was.Spec.BlueprintRef, next.Spec.BlueprintRef) {
			return nil, nil
		}
		what, by = "detaching its blueprint from", next
		if ref := next.Spec.BlueprintRef; ref != nil {
			blueprint, revision, what = ref.Name, ref.Revision, "changing the blueprint of"
			if revision == "" && blueprint == was.Spec.BlueprintRef.Name {
				// It stays on the revision that it is on.
				return nil, nil
			}
		}
	}
	if h.Client == nil {
		return nil, nil
	}
	fleet, err := clusterrequires.Load(ctx, h.Client, was.Namespace)
	if err != nil {
		return nil, fmt.Errorf("failed to list the SpokeClusters that may require this one: %w", err)
	}
	broken := fleet.Broken(was, blueprint, revision)
	if len(broken) == 0 {
		return nil, nil
	}
	who := clusterrequires.Says(broken)
	if clusterrequires.MayBreak(by) {
		return []string{fmt.Sprintf("%s %s breaks what others require: %s", what, client.ObjectKeyFromObject(was), who)}, nil
	}
	return nil, fmt.Errorf("%s SpokeCluster %s would break what others require: %s. Annotate it with %s: \"true\" to do so all the same",
		what, was.Name, who, v1beta1.AnnotationBreakRequirements)
}
