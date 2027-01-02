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

package policy

import (
	"context"
	"fmt"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/utils"
)

// NamedWithoutPlanes refuses the clusters that a topology in policies names for component, or the hub with none, which lack a
// plane in needs. A topology that comes to nothing is the deploy's to report.
func NamedWithoutPlanes(ctx context.Context, cli client.Client, appNs string, policies []v1beta1.AppPolicy, component string, needs []planeneeds.Need) error {
	named, err := namedClusters(ctx, cli, appNs, policies, component)
	if err != nil {
		return nil //nolint:nilerr // see above
	}
	if named == nil {
		named = []string{multicluster.ClusterLocalName}
	}
	clusters, err := planeneeds.Load(ctx, cli)
	if err != nil {
		return err
	}
	for _, c := range named {
		if missing := clusters.Missing(c, needs); len(missing) > 0 {
			return fmt.Errorf("%s, which cluster %s doesn't have", planeneeds.Says(missing), c)
		}
	}
	return nil
}

// namedClusters are the clusters that a topology in policies names for component, rather than picks by labels or by an
// environment. It is nil with no topology at all, which leaves the hub.
func namedClusters(ctx context.Context, cli client.Client, appNs string, policies []v1beta1.AppPolicy, component string) (named []string, err error) {
	for _, p := range policies {
		if p.Type != v1alpha1.TopologyPolicyType || p.Properties == nil {
			continue
		}
		if named == nil {
			named = []string{}
		}
		t := &topology{name: p.Name}
		if err := utils.StrictUnmarshal(p.Properties.Raw, &t.spec); err != nil {
			return nil, fmt.Errorf("failed to parse topology policy %s: %w", p.Name, err)
		}
		if !t.named(t.leader(component)) {
			continue
		}
		at, err := GetPlacementsFromTopologyPolicies(ctx, cli, appNs, []v1beta1.AppPolicy{p}, true)
		if err != nil {
			return nil, err
		}
		for _, d := range at {
			named = append(named, d.Cluster)
		}
	}
	return named, nil
}
