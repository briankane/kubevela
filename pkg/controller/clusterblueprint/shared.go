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
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	jsonpatch "github.com/evanphx/json-patch/v5"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// get reads what r reconciles: a cluster, or shared infrastructure in the shape of one and as it is.
func (r *Reconciler) get(ctx context.Context, key client.ObjectKey) (*v1beta1.SpokeCluster, *v1beta1.SharedInfrastructure, error) {
	if !r.Shared {
		sc := &v1beta1.SpokeCluster{}
		return sc, nil, r.Client.Get(ctx, key, sc)
	}
	si := &v1beta1.SharedInfrastructure{}
	if err := r.Client.Get(ctx, key, si); err != nil {
		return nil, nil, err
	}
	return clusterrequires.Shared(si), si, nil
}

// mine are those in namespace that r reconciles.
func (r *Reconciler) mine(ctx context.Context, namespace string) ([]v1beta1.SpokeCluster, error) {
	all, err := clusterrequires.List(ctx, r.Client, namespace)
	return slices.DeleteFunc(all, func(sc v1beta1.SpokeCluster) bool { return clusterrequires.IsShared(&sc) != r.Shared }), err
}

// self is the object that sc is, for an event.
func self(sc *v1beta1.SpokeCluster) client.Object {
	if clusterrequires.IsShared(sc) {
		return &v1beta1.SharedInfrastructure{TypeMeta: sc.TypeMeta, ObjectMeta: sc.ObjectMeta}
	}
	return sc
}

// finalizer changes sc's finalizers and nothing else of it.
func (r *Reconciler) finalizer(ctx context.Context, sc *v1beta1.SpokeCluster, change func(o client.Object, finalizer string) bool) error {
	was, status := sc.DeepCopy(), sc.Status.DeepCopy()
	change(sc, Finalizer)
	err := clusterrequires.Patch(ctx, r.Client, sc, was, true)
	sc.Status = *status
	return err
}

// takeDown deletes what the planes of sc, which is going, made, the last first, and reports whether any is left.
func (r *Reconciler) takeDown(ctx context.Context, sc *v1beta1.SpokeCluster) (bool, error) {
	pass, err := r.Deliverer.Open(ctx, sc)
	if err != nil {
		return false, err
	}
	next := sc.Status.DeepCopy()
	if next.Planes = r.remove(ctx, sc, pass, nil, true); len(next.Planes) == 0 {
		return false, nil
	}
	stays(sc, next, v1beta1.SpokeProgressing, "deleting: plane "+next.Planes[0].Name)
	return true, r.write(ctx, sc, next)
}

// withProperties is planes with properties, which are by the name of the plane, over the blueprint's own.
func withProperties(planes []v1beta1.ClusterBlueprintPlane, values *runtime.RawExtension) ([]v1beta1.ClusterBlueprintPlane, error) {
	if values == nil || len(values.Raw) == 0 {
		return planes, nil
	}
	var of map[string]json.RawMessage
	if err := json.Unmarshal(values.Raw, &of); err != nil {
		return nil, fmt.Errorf("spec.properties: %w", err)
	}
	out := slices.Clone(planes)
	for i := range out {
		over, ok := of[out[i].Name]
		if !ok {
			continue
		}
		delete(of, out[i].Name)
		if was := out[i].Properties; was != nil && len(was.Raw) > 0 {
			var err error
			if over, err = jsonpatch.MergePatch(was.Raw, over); err != nil {
				return nil, fmt.Errorf("spec.properties.%s: %w", out[i].Name, err)
			}
		}
		out[i].Properties = &runtime.RawExtension{Raw: over}
	}
	if len(of) > 0 {
		return nil, fmt.Errorf("spec.properties names planes the blueprint does not have: %s", strings.Join(slices.Sorted(maps.Keys(of)), ", "))
	}
	return out, nil
}
