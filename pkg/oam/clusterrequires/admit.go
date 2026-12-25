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

package clusterrequires

import (
	"context"
	"fmt"

	apiequality "k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// NamespaceController is who deletes what is in a Namespace that goes. The clusters that rely on one another go together
// there, in no order.
const NamespaceController = "system:serviceaccount:kube-system:namespace-controller"

// AdmitChange refuses to take was out of the range of versions that others require its blueprint in. next is nil where it is
// deleted. Where the one who asks breaks that on purpose, it warns of it instead.
func AdmitChange(ctx context.Context, cli client.Reader, was, next *v1beta1.SpokeCluster) ([]string, error) {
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
	fleet, err := Load(ctx, cli, was.Namespace)
	if err != nil {
		return nil, fmt.Errorf("failed to list what may require this: %w", err)
	}
	broken := fleet.Broken(was, blueprint, revision)
	if len(broken) == 0 {
		return nil, nil
	}
	who := Says(broken)
	if MayBreak(by) {
		return []string{fmt.Sprintf("%s %s breaks what requires it: %s", what, client.ObjectKeyFromObject(was), who)}, nil
	}
	return nil, fmt.Errorf("%s %s %s breaks what requires it: %s. Annotate it with %s: \"true\" to override",
		what, kind(was), was.Name, who, v1beta1.AnnotationBreakRequirements)
}

// kind is the kind of sc as people write it.
func kind(sc *v1beta1.SpokeCluster) string {
	if IsShared(sc) {
		return v1beta1.SharedInfrastructureKind
	}
	return v1beta1.SpokeClusterKind
}

// AdmitName refuses sc where the other kind has one of its name: requirements and rollouts know both by name.
func AdmitName(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) error {
	var other client.Object = &v1beta1.SharedInfrastructure{}
	what := v1beta1.SharedInfrastructureKind
	if IsShared(sc) {
		other, what = &v1beta1.SpokeCluster{}, v1beta1.SpokeClusterKind
	}
	err := cli.Get(ctx, client.ObjectKeyFromObject(sc), other)
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to look for a %s of the same name: %w", what, err)
	}
	return fmt.Errorf("a %s in this namespace has the name %s: use another", what, sc.Name)
}
