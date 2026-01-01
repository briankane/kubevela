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

package multicluster

import (
	"maps"
	"sync"
	"time"
)

// ClusterHealth is whether a cluster answered the latest probe, and since
// when its answer has been the same.
type ClusterHealth struct {
	Name    string
	Healthy bool
	Since   time.Time
	Labels  map[string]string
}

// healthRecord is what the cluster metrics manager last found of each
// cluster.
type healthRecord struct {
	mu       sync.RWMutex
	probed   bool
	clusters map[string]ClusterHealth
}

var health = &healthRecord{}

// observe records one round of probes taken at now.
func (h *healthRecord) observe(clusters []VirtualCluster, connected map[string]bool, now time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	next := make(map[string]ClusterHealth, len(clusters))
	for _, c := range clusters {
		ok := connected[c.Name]
		since := now
		if was, seen := h.clusters[c.Name]; seen && was.Healthy == ok {
			since = was.Since
		}
		next[c.Name] = ClusterHealth{Name: c.Name, Healthy: ok, Since: since, Labels: maps.Clone(c.Labels)}
	}
	h.clusters, h.probed = next, true
}

func (h *healthRecord) snapshot() (map[string]ClusterHealth, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return maps.Clone(h.clusters), h.probed
}

// ClustersHealth is each cluster's health as the cluster metrics manager
// last probed it, and false while it has not probed: it runs only with
// --enable-cluster-metrics.
func ClustersHealth() (map[string]ClusterHealth, bool) {
	return health.snapshot()
}
