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

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// Shared is si in the shape of a SpokeCluster with one plane, which is what delivery works on. Its kind tells it from a
// cluster, and Patch and PatchStatus write it back as what it is. The hub is always connected to itself.
func Shared(si *v1beta1.SharedInfrastructure) *v1beta1.SpokeCluster {
	si = si.DeepCopy()
	out := &v1beta1.SpokeCluster{ObjectMeta: si.ObjectMeta}
	out.SetGroupVersionKind(v1beta1.SchemeGroupVersion.WithKind(v1beta1.SharedInfrastructureKind))
	out.Spec.Shared = si.Spec.Shared
	s := &si.Status
	out.Status = v1beta1.SpokeClusterStatus{Connection: v1beta1.ConnectionStateConnected, Health: s.Health, Shared: s.Shared, Triggers: s.Triggers,
		PlaneRequest: s.PlaneRequest, PlaneRequests: s.PlaneRequests}
	if s.Phase != "" || s.Run != nil {
		out.Status.Planes = []v1beta1.SpokeClusterPlane{{Name: v1beta1.SharedInfrastructurePlane, Phase: s.Phase, Outputs: s.Outputs, Components: s.Components, Sources: s.Sources, Run: s.Run}}
	}
	return out
}

// written is sc as the SharedInfrastructure it is, with what Patch and PatchStatus write of it.
func written(sc *v1beta1.SpokeCluster) *v1beta1.SharedInfrastructure {
	out := v1beta1.SharedInfrastructureStatus{Health: sc.Status.Health, Shared: sc.Status.Shared, Triggers: sc.Status.Triggers,
		PlaneRequest: sc.Status.PlaneRequest, PlaneRequests: sc.Status.PlaneRequests}
	for _, p := range sc.Status.Planes {
		out.Phase, out.Outputs, out.Components, out.Sources, out.Run = p.Phase, p.Outputs, p.Components, p.Sources, p.Run
	}
	return (&v1beta1.SharedInfrastructure{ObjectMeta: sc.ObjectMeta, Status: out}).DeepCopy()
}

// IsShared reports whether sc is shared infrastructure.
func IsShared(sc *v1beta1.SpokeCluster) bool { return sc.Kind == v1beta1.SharedInfrastructureKind }

// As is o in the shape of a SpokeCluster, where it is one or shared infrastructure.
func As(o client.Object) (*v1beta1.SpokeCluster, bool) {
	switch is := o.(type) {
	case *v1beta1.SpokeCluster:
		return is, is != nil
	case *v1beta1.SharedInfrastructure:
		if is != nil {
			return Shared(is), true
		}
	}
	return nil, false
}

// List reads the clusters and the shared infrastructure of namespace.
func List(ctx context.Context, cli client.Reader, namespace string) ([]v1beta1.SpokeCluster, error) {
	var clusters v1beta1.SpokeClusterList
	if err := cli.List(ctx, &clusters, client.InNamespace(namespace)); err != nil {
		return nil, err
	}
	var shared v1beta1.SharedInfrastructureList
	if err := cli.List(ctx, &shared, client.InNamespace(namespace)); err != nil {
		return nil, err
	}
	out := clusters.Items
	for i := range shared.Items {
		out = append(out, *Shared(&shared.Items[i]))
	}
	return out, nil
}

// patchFrom is the patch from was, refused where locked and it has changed since it was read.
func patchFrom(was client.Object, locked bool) client.Patch {
	if locked {
		return client.MergeFromWithOptions(was, client.MergeFromWithOptimisticLock{})
	}
	return client.MergeFrom(was)
}

// Patch writes the metadata of sc where it differs from was.
func Patch(ctx context.Context, cli client.Client, sc, was *v1beta1.SpokeCluster, locked bool) error {
	if !IsShared(sc) {
		return cli.Patch(ctx, sc, patchFrom(was, locked))
	}
	next := written(sc)
	if err := cli.Patch(ctx, next, patchFrom(written(was), locked)); err != nil {
		return err
	}
	sc.ObjectMeta = next.ObjectMeta
	return nil
}

// PatchStatus writes the status of sc where it differs from was.
func PatchStatus(ctx context.Context, cli client.Client, sc, was *v1beta1.SpokeCluster, locked bool) error {
	if !IsShared(sc) {
		return cli.Status().Patch(ctx, sc, patchFrom(was, locked))
	}
	next := written(sc)
	if err := cli.Status().Patch(ctx, next, patchFrom(written(was), locked)); err != nil {
		return err
	}
	sc.ObjectMeta = next.ObjectMeta
	return nil
}
