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

// Package clusterhealth is vela/cluster: each cluster's health as vela-core's
// cluster metrics manager probes it.
package clusterhealth

import (
	"context"
	_ "embed"
	"sort"
	"time"

	"github.com/kubevela/pkg/cue/cuex/providers"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	velaruntime "github.com/kubevela/pkg/util/runtime"

	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// Cluster is one cluster's health.
type Cluster struct {
	Name    string            `json:"name"`
	Healthy bool              `json:"healthy"`
	Since   string            `json:"since"`
	Seconds int64             `json:"seconds"`
	Labels  map[string]string `json:"labels"`
}

// HealthResult is every cluster's health.
type HealthResult struct {
	Probing  bool      `json:"probing"`
	Clusters []Cluster `json:"clusters"`
}

// Read is what the provider reads; tests replace it.
var Read = multicluster.ClustersHealth

// Now is the time the provider measures from; tests replace it.
var Now = time.Now

// Health returns each cluster's health, sorted by name.
func Health(_ context.Context, _ *providers.Params[struct{}]) (*providers.Returns[HealthResult], error) {
	clusters, probing := Read()
	out := HealthResult{Probing: probing, Clusters: []Cluster{}}
	now := Now()
	for _, c := range clusters {
		labels := c.Labels
		if labels == nil {
			labels = map[string]string{}
		}
		out.Clusters = append(out.Clusters, Cluster{Name: c.Name, Healthy: c.Healthy, Labels: labels,
			Since: c.Since.UTC().Format(time.RFC3339), Seconds: int64(now.Sub(c.Since) / time.Second)})
	}
	sort.Slice(out.Clusters, func(i, j int) bool { return out.Clusters[i].Name < out.Clusters[j].Name })
	return &providers.Returns[HealthResult]{Returns: out}, nil
}

//go:embed cluster.cue
var template string

// Package is vela/cluster.
var Package = velaruntime.Must(cuexruntime.NewInternalPackage("cluster", template, map[string]cuexruntime.ProviderFn{
	"health": cuexruntime.GenericProviderFn[providers.Params[struct{}], providers.Returns[HealthResult]](Health),
}))
