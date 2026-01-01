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

package access

import (
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// WatchSpokeClusters has b look again when whose a cluster is may have changed, on a hub that has SpokeClusters.
func WatchSpokeClusters(mgr ctrl.Manager, b *builder.Builder, h handler.EventHandler) (*builder.Builder, error) {
	switch _, err := mgr.GetRESTMapper().RESTMapping(tenancy.SpokeClusterGVK.GroupKind(), tenancy.SpokeClusterGVK.Version); {
	case meta.IsNoMatchError(err):
		return b, nil
	case err != nil:
		return nil, err
	}
	sc := &unstructured.Unstructured{}
	sc.SetGroupVersionKind(tenancy.SpokeClusterGVK)
	return b.Watches(sc, h, builder.WithPredicates(predicate.Or(predicate.LabelChangedPredicate{}, predicate.AnnotationChangedPredicate{}))), nil
}
