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
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	jsonpatch "github.com/evanphx/json-patch/v5"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/tenancy"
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
	if !clusterrequires.IsShared(sc) && lost(sc) {
		// There is nobody to ask, and the cluster goes with all that is on it.
		for _, p := range slices.Clone(sc.Status.Planes) {
			if p.Stage != v1beta1.ClusterPlaneProvision {
				if err := pass.Forget(ctx, p.Name); err != nil {
					return false, err
				}
			}
		}
	}
	next := sc.Status.DeepCopy()
	if next.Planes = r.remove(ctx, sc, pass, nil, func(v1beta1.ClusterPlaneStage) bool { return true }); len(next.Planes) == 0 {
		return false, nil
	}
	stays(sc, next, v1beta1.SpokeProgressing, "deleting: plane "+next.Planes[0].Name)
	return true, r.write(ctx, sc, next)
}

// wanted says why sc, which is being deleted, has to stay: others require it, or use it.
func (r *Reconciler) wanted(ctx context.Context, sc *v1beta1.SpokeCluster, fleet clusterrequires.Fleet) (string, error) {
	if !clusterrequires.IsShared(sc) {
		if why := r.inUse(sc, fleet, "", ""); why != "" || !sc.TakesDown() || sc.Annotations[v1beta1.AnnotationPoolMemberDrained] != "" {
			// A pool has had Applications leave its member, or has waited for them long enough.
			return why, nil
		}
		return r.occupied(ctx, sc)
	}
	// A pool may have named it a moment ago.
	fleet, err := clusterrequires.Load(ctx, r.uncached(), sc.Namespace)
	if err != nil {
		return "", err
	}
	by := strings.Join(fleet.UsedBy(sc.Name), ", ")
	if by == "" {
		return "", nil
	}
	if clusterrequires.MayBreak(sc) {
		if r.Recorder != nil {
			r.Recorder.Eventf(self(sc), corev1.EventTypeWarning, reasonBroken, "deleted while it is used by %s", by)
		}
		return "", nil
	}
	return fmt.Sprintf("used by %s: the annotation %s: \"true\" overrides this", by, v1beta1.AnnotationBreakRequirements), nil
}

// setUp brings the plane of shared infrastructure to what it is written as.
func (r *Reconciler) setUp(ctx context.Context, sc *v1beta1.SpokeCluster, shared *v1beta1.SharedInfrastructure, fleet clusterrequires.Fleet, next *v1beta1.SpokeClusterStatus) (reconcile.Result, error) {
	spec := shared.Spec.Plane.Plane()
	next.Shared = fleet.Uses(sc.Spec.Shared, sc.Status.Shared)
	if err := SharedPlaneProblem(shared); err != nil {
		stays(sc, next, v1beta1.SpokeDegraded, "spec.plane: "+err.Error())
		return r.unmoved(ctx, sc, next, 0)
	}
	if held := clusterrequires.Unready(next.Shared, planeStatus(sc.Status.Planes, v1beta1.SharedInfrastructurePlane).Run != nil); held != "" {
		stays(sc, next, v1beta1.SpokeProgressing, "waiting: "+held)
		return r.unmoved(ctx, sc, next, retry)
	}
	pass, err := r.Deliverer.Open(ctx, sc)
	if err != nil {
		return reconcile.Result{}, err
	}
	rev := &v1beta1.ClusterPlaneRevision{Spec: v1beta1.ClusterPlaneRevisionSpec{Plane: spec}}
	rev.Namespace = sc.Namespace
	statuses, err := r.deliver(ctx, sc, func(v1beta1.ClusterBlueprintPlane) (*v1beta1.ClusterPlaneRevision, error) { return rev, nil }, pass,
		[]v1beta1.ClusterBlueprintPlane{{Name: v1beta1.SharedInfrastructurePlane}}, others{shared: clusterrequires.SharedValues(next.Shared)})
	if err != nil {
		return reconcile.Result{}, err
	}
	healthy := 0
	again := retry
	if statuses[0].Phase == v1beta1.SpokePlaneHealthy {
		healthy, again = 1, resync
	}
	now := metav1.Now()
	next.Planes, next.Health = statuses, health(statuses, healthy)
	next.Health.Message, next.Health.LastPulledAt = statuses[0].Message, &now
	if err := r.write(ctx, sc, next); err != nil {
		return reconcile.Result{}, err
	}
	return reconcile.Result{RequeueAfter: sooner(again, pass.Next())}, nil
}

// SharedPlaneProblem says what is wrong with the plane of shared infrastructure as written.
func SharedPlaneProblem(si *v1beta1.SharedInfrastructure) error {
	spec := si.Spec.Plane.Plane()
	if err := planeProblem(spec); err != nil {
		return err
	}
	tenantPlanes, _, err := carried(spec.Components)
	if err != nil {
		return err
	}
	if len(tenantPlanes) > 0 {
		return fmt.Errorf("TenantPlane %s: only a ClusterPlane can deliver one", tenantPlanes[0].Name)
	}
	if err := sourcesProblem(spec); err != nil {
		return err
	}
	if err := triggersProblem(spec); err != nil {
		return err
	}
	read, err := clusterrequires.SharedReads(spec)
	if err != nil {
		return err
	}
	if why := clusterrequires.Missing(read, si.Spec.Shared); why != "" {
		return errors.New(why)
	}
	return nil
}

// MissingShared says what a cluster of spec reads, in its own properties or in those of rev, that it does not name in shared.
func MissingShared(spec v1beta1.SpokeClusterSpec, rev *v1beta1.ClusterBlueprintRevision) (string, error) {
	read, err := clusterrequires.SharedReads(spec.Properties)
	if err != nil {
		return "", err
	}
	if why := clusterrequires.Missing(read, spec.Shared); why != "" {
		return "spec.properties: " + why, nil
	}
	if read, err = clusterrequires.SharedReads(rev.Spec.Blueprint.Planes); err != nil {
		return "", err
	}
	if why := clusterrequires.Missing(read, spec.Shared); why != "" {
		return rev.Name + ": " + why, nil
	}
	return "", nil
}

// valued is planes with the properties of sc over the blueprint's, and what those read worked out.
func valued(sc *v1beta1.SpokeCluster, planes []v1beta1.ClusterBlueprintPlane, shared []v1beta1.SharedInfrastructureUse) ([]v1beta1.ClusterBlueprintPlane, error) {
	planes, err := withProperties(planes, sc.Spec.Properties)
	if err != nil {
		return nil, err
	}
	vars := map[string]any{"context": map[string]any{
		"cluster": map[string]any{"name": sc.Name, "labels": asAny(sc.Labels)}, "shared": clusterrequires.SharedValues(shared)}}
	out := slices.Clone(planes)
	for i := range out {
		if out[i].Properties == nil {
			continue
		}
		if out[i].Properties, err = tenancy.ResolvePlane(out[i].Properties, vars); err != nil {
			return nil, fmt.Errorf("properties of plane %s: %w", out[i].Name, err)
		}
	}
	return out, nil
}

// propertiesProblem says what the properties of a blueprint's planes read that there is not to be read.
func propertiesProblem(spec v1beta1.ClusterBlueprintSpec) error {
	for _, p := range spec.Planes {
		paths, err := tenancy.Expressions(p.Properties)
		if err != nil {
			return err
		}
		for _, path := range paths {
			parts := strings.Split(path, ".")
			if len(parts) == 4 && parts[0] == "context" && parts[1] == "shared" || strings.HasPrefix(path, "context.cluster.") {
				continue
			}
			return fmt.Errorf("plane %s: properties can read $(context.shared.<name>.<output>) and $(context.cluster...), not $(%s)", p.Name, path)
		}
	}
	return nil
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
