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
	"slices"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/planeneeds"
	"github.com/oam-dev/kubevela/pkg/utils"
)

// WithPlanes leaves out of placements, which policies come to, the clusters that lack a plane in needs. One that a topology
// names is refused instead, and so is having none left.
func WithPlanes(ctx context.Context, cli client.Client, appNs string, policies []v1beta1.AppPolicy, placements []v1alpha1.PlacementDecision, needs []planeneeds.Need) ([]v1alpha1.PlacementDecision, error) {
	if len(needs) == 0 || len(placements) == 0 {
		return placements, nil
	}
	clusters, err := planeneeds.Load(ctx, cli)
	if err != nil {
		return nil, err
	}
	named, mayBeEmpty, err := namedClusters(ctx, cli, appNs, policies)
	if err != nil {
		return nil, err
	}
	var out []v1alpha1.PlacementDecision
	for _, p := range placements {
		missing := clusters.Missing(p.Cluster, needs)
		switch {
		case len(missing) == 0:
			out = append(out, p)
		case named == nil || slices.Contains(named, p.Cluster):
			return nil, fmt.Errorf("%s, which cluster %s doesn't have", planeneeds.Says(missing), p.Cluster)
		}
	}
	if len(out) == 0 && !mayBeEmpty {
		return nil, fmt.Errorf("%s, which no cluster the topology picks has", planeneeds.Says(needs))
	}
	return out, nil
}

// NamedWithoutPlanes refuses the clusters that a topology in policies names, or the hub with none, which lack a plane in needs.
// A topology that comes to nothing is the deploy's to report.
func NamedWithoutPlanes(ctx context.Context, cli client.Client, appNs string, policies []v1beta1.AppPolicy, needs []planeneeds.Need) error {
	named, _, err := namedClusters(ctx, cli, appNs, policies)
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

// namedClusters are the clusters that a topology in policies names, rather than picks by labels or by an environment. It is
// nil with no topology at all, which leaves the hub.
func namedClusters(ctx context.Context, cli client.Client, appNs string, policies []v1beta1.AppPolicy) (named []string, mayBeEmpty bool, err error) {
	for _, p := range policies {
		if p.Type != v1alpha1.TopologyPolicyType || p.Properties == nil {
			continue
		}
		if named == nil {
			named = []string{}
		}
		spec := &v1alpha1.TopologyPolicySpec{}
		if err := utils.StrictUnmarshal(p.Properties.Raw, spec); err != nil {
			return nil, false, fmt.Errorf("failed to parse topology policy %s: %w", p.Name, err)
		}
		if spec.Clusters == nil && spec.Targets == nil && (spec.Environment != "" || GetClusterLabelSelectorInTopology(spec) != nil) {
			mayBeEmpty = mayBeEmpty || spec.AllowEmpty
			continue
		}
		at, err := GetPlacementsFromTopologyPolicies(ctx, cli, appNs, []v1beta1.AppPolicy{p}, true)
		if err != nil {
			return nil, false, err
		}
		for _, d := range at {
			named = append(named, d.Cluster)
		}
	}
	return named, mayBeEmpty, nil
}
