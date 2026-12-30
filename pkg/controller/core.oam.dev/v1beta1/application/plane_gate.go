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

package application

import (
	"context"
	"fmt"
	"slices"

	utilfeature "k8s.io/apiserver/pkg/util/feature"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
)

// planesWaiting returns why wl may not go to cluster yet: a plane it needs is not healthy there. What the Application has
// there already goes on being applied. It is an error where the cluster has no such plane.
func (h *AppHandler) planesWaiting(ctx context.Context, wl *appfile.Component, cluster string) (string, error) {
	needs := wl.PlaneNeeds()
	if len(needs) == 0 {
		return "", nil
	}
	if cluster == "" {
		cluster = multicluster.ClusterLocalName
	}
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableClusterInfrastructure) {
		return "", fmt.Errorf("%s, and clusters have planes only with the feature gate %s", planeneeds.Says(needs), features.EnableClusterInfrastructure)
	}
	clusters, err := planeneeds.Load(ctx, h.Client)
	if err != nil {
		return "", err
	}
	if missing := clusters.Missing(cluster, needs); len(missing) > 0 {
		return "", fmt.Errorf("%s, which cluster %s doesn't have", planeneeds.Says(missing), cluster)
	}
	if slices.ContainsFunc(h.app.Status.AppliedResources, func(o common.ClusterObjectReference) bool { return o.Cluster == cluster }) {
		return "", nil
	}
	if unready := clusters.Unready(cluster, needs); len(unready) > 0 {
		return fmt.Sprintf("waiting: %s, which is not healthy on cluster %s", planeneeds.Says(unready), cluster), nil
	}
	return "", nil
}
