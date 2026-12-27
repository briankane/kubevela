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

package clusterplane

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/util/version"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// Kubernetes is the lowest version of it that will do, and who asks for that.
type Kubernetes struct {
	Needs, By string
}

func (k Kubernetes) with(r *v1beta1.ClusterPlaneRequirements, by string) Kubernetes {
	if r == nil || r.Kubernetes == nil {
		return k
	}
	next, err := version.ParseGeneric(r.Kubernetes.MinVersion)
	if err != nil {
		return k
	}
	if was, err := version.ParseGeneric(k.Needs); err == nil && !was.LessThan(next) {
		return k
	}
	return Kubernetes{Needs: r.Kubernetes.MinVersion, By: by}
}

// Problem says why has, the version of where, will not do, or "". One that is not known will not.
func (k Kubernetes) Problem(has, where string) string {
	if k.Needs == "" {
		return ""
	}
	is, err := version.ParseGeneric(has)
	if err != nil {
		return fmt.Sprintf("%s needs Kubernetes %s, and the version of %s isn't known yet", k.By, k.Needs, where)
	}
	if is.LessThan(version.MustParseGeneric(k.Needs)) {
		return fmt.Sprintf("%s needs Kubernetes %s, and %s has %s", k.By, k.Needs, where, has)
	}
	return ""
}

// NeedsKubernetes is what blueprint needs of the cluster, for itself and its Deploy planes, and of the hub, for its Provision
// planes. find reads what a plane is.
func NeedsKubernetes(blueprint v1beta1.ClusterBlueprintSpec, find func(p v1beta1.ClusterBlueprintPlane) (*v1beta1.ClusterPlaneRevision, error)) (cluster, hub Kubernetes) {
	cluster = cluster.with(blueprint.Requirements, "the blueprint")
	for _, p := range blueprint.Planes {
		rev, err := find(p)
		if err != nil {
			continue
		}
		if rev.Spec.Plane.StageOf() == v1beta1.ClusterPlaneProvision {
			hub = hub.with(rev.Spec.Plane.Requirements, "plane "+p.Name)
		} else {
			cluster = cluster.with(rev.Spec.Plane.Requirements, "plane "+p.Name)
		}
	}
	return cluster, hub
}

// VersionOf is the Kubernetes of sc, or "" where it is not known.
func VersionOf(sc *v1beta1.SpokeCluster) string {
	if sc.Status.ClusterInfo == nil {
		return ""
	}
	return sc.Status.ClusterInfo.KubernetesVersion
}

// TooOldFor says why the Kubernetes of sc is too old for the revision called name of a blueprint, or "". It says nothing where
// either is not known.
func TooOldFor(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, name string) (string, error) {
	has := VersionOf(sc)
	if has == "" {
		return "", nil
	}
	rev := &v1beta1.ClusterBlueprintRevision{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: name}, rev); err != nil {
		return "", client.IgnoreNotFound(err)
	}
	var failed error
	needs, _ := NeedsKubernetes(rev.Spec.Blueprint, func(p v1beta1.ClusterBlueprintPlane) (*v1beta1.ClusterPlaneRevision, error) {
		plane := &v1beta1.ClusterPlaneRevision{}
		err := cli.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: p.Ref.Revision}, plane)
		if client.IgnoreNotFound(err) != nil {
			failed = err
		}
		return plane, err
	})
	return needs.Problem(has, "the cluster"), failed
}
