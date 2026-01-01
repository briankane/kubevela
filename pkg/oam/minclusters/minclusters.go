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

// Package minclusters says which components keep a cluster, as they need as many clusters as they have.
package minclusters

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/clusterpool"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
)

// Need is that a component needs Clusters clusters.
type Need struct {
	App       types.NamespacedName
	Component string
	Clusters  int
}

func (n Need) String() string {
	return fmt.Sprintf("component %s of %s needs %d cluster%s", n.Component, n.App, n.Clusters, map[bool]string{false: "s"}[n.Clusters == 1])
}

// Says is all of needs.
func Says(needs []Need) string {
	out := make([]string, len(needs))
	for i, n := range needs {
		out[i] = n.String()
	}
	return strings.Join(out, ", ")
}

// Fleet is where components can be that need a number of clusters, and the clusters that don't count towards it.
type Fleet struct {
	placements []placement
	out        map[string]bool
}

type placement struct {
	app types.NamespacedName
	common.ComponentPlacement
}

// Load reads the Applications from apps, and the clusters from clusters. Two that remove clusters at once each count the
// other's, unless clusters is uncached.
func Load(ctx context.Context, apps, clusters client.Reader) (*Fleet, error) {
	f := &Fleet{out: map[string]bool{}}
	var all v1beta1.ApplicationList
	if err := apps.List(ctx, &all); err != nil {
		return nil, fmt.Errorf("failed to list how many clusters Applications need: %w", err)
	}
	for i := range all.Items {
		app := &all.Items[i]
		if app.DeletionTimestamp != nil {
			continue
		}
		for _, p := range app.Status.Placements {
			if p.MinClusters > 0 {
				if len(p.Suitable) > 0 {
					p.Clusters = p.Suitable
				}
				f.placements = append(f.placements, placement{client.ObjectKeyFromObject(app), p})
			}
		}
	}
	if len(f.placements) == 0 {
		return f, nil
	}
	var spokes v1beta1.SpokeClusterList
	if err := clusters.List(ctx, &spokes); err != nil {
		return nil, fmt.Errorf("failed to list which clusters are ready: %w", err)
	}
	known := map[string]bool{multicluster.ClusterLocalName: true}
	for i := range spokes.Items {
		sc := &spokes.Items[i]
		known[sc.Name] = true
		if !Ready(sc) {
			f.out[sc.Name] = true
		}
	}
	// The others were joined without a SpokeCluster, or are gone since the Application was placed there.
	for _, p := range f.placements {
		for _, c := range p.Clusters {
			if known[c] {
				continue
			}
			known[c] = true
			if _, err := multicluster.GetVirtualCluster(ctx, clusters, c); err != nil {
				if !multicluster.IsClusterNotExists(err) {
					return nil, fmt.Errorf("failed to read whether cluster %s is still there: %w", c, err)
				}
				f.out[c] = true
			}
		}
	}
	return f, nil
}

// Ready is whether sc counts as a cluster to run on: it is connected, and healthy where it has a blueprint to be healthy by.
func Ready(sc *v1beta1.SpokeCluster) bool {
	if clusterpool.Leaving(sc) || sc.Status.Connection != v1beta1.ConnectionStateConnected {
		return false
	}
	if h := sc.Status.Health; h != nil {
		return h.Status == v1beta1.SpokeHealthy
	}
	return sc.Spec.BlueprintRef == nil && sc.Status.AssignedBlueprint == nil
}

// Gone counts cluster no more.
func (f *Fleet) Gone(cluster string) { f.out[cluster] = true }

// Keep are the needs that would not be met with cluster gone. One that isn't ready is nobody's to keep.
func (f *Fleet) Keep(cluster string) []Need {
	if f.out[cluster] {
		return nil
	}
	var needs []Need
	for _, p := range f.placements {
		if !slices.Contains(p.Clusters, cluster) {
			continue
		}
		left := 0
		for _, c := range p.Clusters {
			if c != cluster && !f.out[c] {
				left++
			}
		}
		if left < p.MinClusters {
			needs = append(needs, Need{App: p.app, Component: p.Component, Clusters: p.MinClusters})
		}
	}
	slices.SortFunc(needs, func(a, b Need) int { return strings.Compare(a.String(), b.String()) })
	return slices.Compact(needs)
}

// AdmitDelete refuses to delete sc while a component needs it. Where the one who asks does that on purpose, it warns of it
// instead.
func AdmitDelete(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) ([]string, error) {
	f, err := Load(ctx, cli, cli)
	if err != nil {
		return nil, err
	}
	needs := f.Keep(sc.Name)
	if len(needs) == 0 {
		return nil, nil
	}
	if clusterrequires.MayBreak(sc) {
		return []string{fmt.Sprintf("deleting SpokeCluster %s leaves too few clusters: %s", client.ObjectKeyFromObject(sc), Says(needs))}, nil
	}
	return nil, fmt.Errorf("deleting SpokeCluster %s leaves too few clusters: %s. Annotate it with %s: \"true\" to override",
		sc.Name, Says(needs), v1beta1.AnnotationBreakRequirements)
}
