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

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// Misfit says why a cluster in mode can't follow blueprint, of whose planes any or none are for the Provision stage, or "".
func Misfit(mode v1beta1.SpokeClusterMode, blueprint string, provisions bool) string {
	switch {
	case mode == v1beta1.SpokeClusterModeProvision && !provisions:
		return fmt.Sprintf("%s has no Provision plane, so nothing would make the cluster", blueprint)
	case mode != v1beta1.SpokeClusterModeProvision && provisions:
		return fmt.Sprintf("%s has Provision planes, which would make a cluster, and this one is there already", blueprint)
	}
	return ""
}

// newest is the newest revision of a blueprint, or "" where none is published.
func newest(ctx context.Context, cli client.Reader, namespace, blueprint string) (string, error) {
	var all v1beta1.ClusterBlueprintRevisionList
	if err := cli.List(ctx, &all, client.InNamespace(namespace)); err != nil {
		return "", fmt.Errorf("failed to list the revisions of ClusterBlueprint %s: %w", blueprint, err)
	}
	var versions []string
	for i := range all.Items {
		if v := clusterrequires.VersionOf(blueprint, all.Items[i].Name); v != "" && v == all.Items[i].Spec.Version {
			versions = append(versions, v)
		}
	}
	version := tenancy.Newest(versions)
	if version == "" {
		return "", nil
	}
	return tenancy.RevisionName(blueprint, version), nil
}

// AdmitBlueprint refuses to have sc, which was was before or is new, follow a blueprint that does not fit its mode. One that is
// not published yet is let through.
func AdmitBlueprint(ctx context.Context, cli client.Reader, was, sc *v1beta1.SpokeCluster) error {
	ref := sc.Spec.BlueprintRef
	if ref == nil || (was != nil && was.Spec.BlueprintRef != nil && (*was.Spec.BlueprintRef == *ref || (ref.Revision == "" && ref.Name == was.Spec.BlueprintRef.Name))) {
		return nil
	}
	name := ref.Revision
	if name == "" {
		var err error
		if name, err = newest(ctx, cli, sc.Namespace, ref.Name); err != nil || name == "" {
			return err
		}
	}
	why, err := MisfitAt(ctx, cli, sc, name)
	if err != nil {
		return err
	}
	if why == "" {
		why, err = TooOldFor(ctx, cli, sc, name)
	}
	if err != nil {
		return err
	}
	if why != "" {
		return fmt.Errorf("spec.blueprintRef: %s", why)
	}
	return nil
}

// MisfitAt says why sc can't follow the revision called name of a blueprint, or "". It says nothing of one that is not published.
func MisfitAt(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster, name string) (string, error) {
	rev := &v1beta1.ClusterBlueprintRevision{}
	if err := cli.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: name}, rev); err != nil {
		if apierrors.IsNotFound(err) {
			return "", nil
		}
		return "", fmt.Errorf("failed to read ClusterBlueprintRevision %s: %w", name, err)
	}
	provisions := false
	for _, p := range rev.Spec.Blueprint.Planes {
		plane := &v1beta1.ClusterPlaneRevision{}
		if err := cli.Get(ctx, client.ObjectKey{Namespace: sc.Namespace, Name: p.Ref.Revision}, plane); err != nil {
			if apierrors.IsNotFound(err) {
				return "", nil
			}
			return "", fmt.Errorf("failed to read ClusterPlaneRevision %s: %w", p.Ref.Revision, err)
		}
		provisions = provisions || plane.Spec.Plane.StageOf() == v1beta1.ClusterPlaneProvision
	}
	return Misfit(sc.Spec.Mode, name, provisions), nil
}
