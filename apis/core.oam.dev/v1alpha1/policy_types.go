/*
Copyright 2021 The KubeVela Authors.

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

package v1alpha1

const (
	// TopologyPolicyType refers to the type of topology policy
	TopologyPolicyType = "topology"
	// OverridePolicyType refers to the type of override policy
	OverridePolicyType = "override"
	// DebugPolicyType refers to the type of debug policy
	DebugPolicyType = "debug"
	// ReplicationPolicyType refers to the type of replication policy
	ReplicationPolicyType = "replication"
)

// TopologyPolicySpec defines the spec of topology policy
type TopologyPolicySpec struct {
	// Placement embeds the selectors for choosing cluster
	Placement `json:",inline"`
	// Environment is the project's environment to deploy to, on all its clusters or those Clusters or
	// ClusterLabelSelector pick among them. Exclusive to Namespace.
	// +optional
	Environment string `json:"environment,omitempty"`
	// Targets are targets of the project, or of a Tenant above it. Exclusive to every other choice.
	// +optional
	Targets []string `json:"targets,omitempty"`
	// Namespace is the target namespace to deploy in the selected clusters.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// MinClusters is how many clusters each component needs. With fewer it runs where it can, and the
	// Application's status says so. Exclusive to Clusters.
	// +optional
	MinClusters *int `json:"minClusters,omitempty"`
	// MaxClusters is how many clusters each component may be on, which KubeVela then chooses. Exclusive to Clusters.
	// +optional
	MaxClusters *int `json:"maxClusters,omitempty"`
	// StartElsewhereAfter is how long one of the clusters it is on may not answer before a component with maxClusters starts on
	// another, such as 10m, or never. One that may have data there stays. It is on more than maxClusters if the cluster was up
	// all along, until that answers. 5m by default.
	// +optional
	StartElsewhereAfter string `json:"startElsewhereAfter,omitempty"`
	// Components are those whose clusters differ from the others'. Exclusive to Clusters.
	// +optional
	Components []ComponentClusters `json:"components,omitempty"`
}

// ComponentClusters is which clusters of a topology one component goes to, and how many.
type ComponentClusters struct {
	// Name is the component's.
	Name string `json:"name"`
	// MinClusters takes the place of the topology's.
	// +optional
	MinClusters *int `json:"minClusters,omitempty"`
	// MaxClusters takes the place of the topology's.
	// +optional
	MaxClusters *int `json:"maxClusters,omitempty"`
	// StartElsewhereAfter takes the place of the topology's.
	// +optional
	StartElsewhereAfter string `json:"startElsewhereAfter,omitempty"`
	// ClusterLabelSelector are labels a cluster needs for this component, besides what the topology asks.
	// +optional
	ClusterLabelSelector map[string]string `json:"clusterLabelSelector,omitempty"`
	// With is the component whose clusters it shares. Exclusive to every other choice.
	// +optional
	With string `json:"with,omitempty"`
}

// Placement describes which clusters to be selected in this topology
type Placement struct {
	// Clusters is the names of the clusters to select.
	Clusters []string `json:"clusters,omitempty"`

	// ClusterLabelSelector is the label selector for clusters.
	// Exclusive to "clusters"
	ClusterLabelSelector map[string]string `json:"clusterLabelSelector,omitempty"`

	// AllowEmpty ignore empty cluster error when no cluster returned for label
	// selector
	AllowEmpty bool `json:"allowEmpty,omitempty"`

	// DeprecatedClusterSelector is a depreciated alias for ClusterLabelSelector.
	// Deprecated: Use clusterLabelSelector instead.
	DeprecatedClusterSelector map[string]string `json:"clusterSelector,omitempty"`
}

// OverridePolicySpec defines the spec of override policy
type OverridePolicySpec struct {
	Components []EnvComponentPatch `json:"components,omitempty"`
	Selector   []string            `json:"selector,omitempty"`
}

// ReplicationPolicySpec defines the spec of replication policy
// Override policy should be used together with replication policy to select the deployment target components
type ReplicationPolicySpec struct {
	Keys []string `json:"keys,omitempty"`
	// Selector is the subset of selected components which will be replicated.
	Selector []string `json:"selector,omitempty"`
}
