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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DefaultEnvironment is the environment every project has: its own namespace.
const DefaultEnvironment = "default"

// ProjectEnvironment is a namespace a project may deploy to without a grant, on one cluster or several.
// +kubebuilder:validation:XValidation:rule="self.name != 'default' || !has(self.__namespace__)",message="the default environment is the project's own namespace: spec.namespace adopts an existing one"
type ProjectEnvironment struct {
	// Name is unique in the project. Absent, it is default: the project's own namespace.
	// +optional
	// +kubebuilder:default=default
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	Name string `json:"name,omitempty"`
	// Clusters narrow it: a cluster name, or set:<name>. Absent, it is every cluster the project may use.
	// +optional
	Clusters []string `json:"clusters,omitempty"`
	// Namespace is an existing namespace it adopts; a hub admin sets it. Absent, it is <tenant>-<project>-<name>.
	// +optional
	// +kubebuilder:validation:MaxLength=63
	Namespace string `json:"namespace,omitempty"`
	// AllowedDestinations are where Applications in an adopted hub namespace run, when not in Namespace itself; a hub admin
	// sets them.
	// +optional
	AllowedDestinations []DestinationSelector `json:"allowedDestinations,omitempty"`
	// Adoption is what the controller may write on Namespace, on each cluster; a hub admin sets it.
	// +optional
	Adoption *Adoption `json:"adoption,omitempty"`
}

// ProjectSpec is a project's people, environments and grants. Description, Members and the Environments under its
// own name are its project admins' to write, Namespace a hub admin's or a move's, and the rest its Tenant admins'.
type ProjectSpec struct {
	// Namespace is an existing hub namespace the project adopts. Absent, it is <tenant>-<project>.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// Adoption is what the controller may write on an adopted namespace (spec.namespace); a hub admin sets it.
	// +optional
	Adoption *Adoption `json:"adoption,omitempty"`
	// +optional
	Description string `json:"description,omitempty"`
	// +optional
	Members []Member `json:"members,omitempty"`
	// Environments are the project's own, deployable without a grant. The default one exists even when unlisted.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=64
	Environments []ProjectEnvironment `json:"environments,omitempty"`
	// Targets are the project's reusable choices for topology, beside those of the Tenants above. They grant nothing.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=128
	Targets []Target `json:"targets,omitempty"`
	// Attributes become context.project.attributes.
	// +optional
	// +kubebuilder:validation:MaxProperties=32
	Attributes map[string]string `json:"attributes,omitempty"`
	// +optional
	LocalDefinitions []LocalDefinitionKind `json:"localDefinitions,omitempty"`
	// Clusters granted: a cluster name, or set:<name> for a named set.
	// +optional
	Clusters []string `json:"clusters,omitempty"`
	// Envs granted on any of its clusters.
	// +optional
	Envs []string `json:"envs,omitempty"`
	// AllowedDestinations pin an env to clusters: a pinned env is allowed on those clusters only.
	// +optional
	AllowedDestinations []DestinationSelector `json:"allowedDestinations,omitempty"`
	// +optional
	Grants []string `json:"grants,omitempty"`
	// Reads and Uses reach projects of the same Tenant, by name.
	// +optional
	Reads []string `json:"reads,omitempty"`
	// +optional
	Uses []string `json:"uses,omitempty"`
	// SharingRules share this project's objects with projects in other Tenants, inside a connection.
	// +optional
	SharingRules []SharingRule `json:"sharingRules,omitempty"`
	// ClusterScopedRules take up Tenant-wide rules of the Platform's cluster-scoped-access Config, by name.
	// +optional
	ClusterScopedRules []string `json:"clusterScopedRules,omitempty"`
	// PlatformNamespaceRules take up Tenant-wide rules of the Platform's platform-namespace-access Config, by name.
	// +optional
	PlatformNamespaceRules []string `json:"platformNamespaceRules,omitempty"`
	// +optional
	Operations []string `json:"operations,omitempty"`
	// OperateClusters narrows cluster operate to the roles listed for each cluster.
	// +optional
	OperateClusters map[ProjectRole][]string `json:"operateClusters,omitempty"`
}

// NamespacePhase is the state of a project's hub namespace.
type NamespacePhase string

// The namespace phases.
const (
	NamespacePending NamespacePhase = "Pending"
	NamespaceReady   NamespacePhase = "Ready"
	NamespaceRetired NamespacePhase = "Retired"
	// NamespaceConflict is a Project naming a namespace an older Project holds.
	NamespaceConflict NamespacePhase = "Conflict"
)

// Adoption is what the Tenant controller may write on a namespace it did not make.
type Adoption struct {
	// +optional
	Write AdoptionWrite `json:"write,omitempty"`
}

// AdoptionWrite lists KubeVela's own keys the controller may set on an adopted namespace; it writes none
// unless listed, so a tool that owns the namespace can be told to ignore exactly these. A key may end in *:
// tenant.oam.dev/* and project.tenant.oam.dev/* are all of them.
type AdoptionWrite struct {
	// +optional
	// +kubebuilder:validation:items:Pattern=`^(project\.)?tenant\.oam\.dev/[-A-Za-z0-9_.]*\*?$`
	Labels []string `json:"labels,omitempty"`
	// +optional
	// +kubebuilder:validation:items:Pattern=`^(project\.)?tenant\.oam\.dev/[-A-Za-z0-9_.]*\*?$`
	Annotations []string `json:"annotations,omitempty"`
}

// ObjectRef names an object on a cluster.
type ObjectRef struct {
	Cluster    string `json:"cluster,omitempty"`
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Namespace  string `json:"namespace,omitempty"`
	Name       string `json:"name"`
}

// EnvironmentStatus is the namespace one of a project's environments holds.
type EnvironmentStatus struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	// Destinations are the <cluster>/<env> pairs it is now, one per cluster.
	// +optional
	Destinations []string `json:"destinations,omitempty"`
	// Phase is Ready, or Conflict when another project or Tenant holds the namespace.
	Phase NamespacePhase `json:"phase"`
	// +optional
	Message string `json:"message,omitempty"`
}

// Target is a named choice of an environment and some of its clusters, for topology to use. It grants nothing.
type Target struct {
	// +kubebuilder:validation:MaxLength=63
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	Name string `json:"name"`
	// Environment is one of the project's own, or <tenant>/<project>/<name> for another's it is granted. Absent, it is
	// default. On a Tenant it is that of each project using the target.
	// +optional
	Environment string `json:"environment,omitempty"`
	// Clusters are cluster names, or set:<name>. With ClusterSelector, either takes a cluster in; with neither, it is
	// every cluster of the environment.
	// +optional
	Clusters []string `json:"clusters,omitempty"`
	// +optional
	ClusterSelector *metav1.LabelSelector `json:"clusterSelector,omitempty"`
}

// TargetStatus is where a target the project may name points now.
type TargetStatus struct {
	Name string `json:"name"`
	// Tenant is the Tenant it is shared by; empty for the project's own.
	// +optional
	Tenant string `json:"tenant,omitempty"`
	// +optional
	Environment string `json:"environment,omitempty"`
	// +optional
	Destinations []string `json:"destinations,omitempty"`
	// Message says why it cannot be used.
	// +optional
	Message string `json:"message,omitempty"`
}

// ProjectStatus is what the Tenant controller observed for a project.
type ProjectStatus struct {
	// Namespace is the project's hub namespace, fixed when it is first made.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// +optional
	Phase NamespacePhase `json:"phase,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=name
	Environments []EnvironmentStatus `json:"environments,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=name
	Targets []TargetStatus `json:"targets,omitempty"`
	// Destinations are <cluster>/<env> pairs the grants allow now, selectors resolved.
	// +optional
	Destinations []string `json:"destinations,omitempty"`
	// SetUp are the destinations its blueprint has had ready once, which Applications may be dispatched to. One stays
	// when a plane there degrades or is added.
	// +optional
	SetUp []string `json:"setUp,omitempty"`
	// +optional
	LeftByMove []ObjectRef `json:"leftByMove,omitempty"`
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

// Project is a hub namespace that belongs to the Tenant whose namespace holds it (KEP-2.36), with its grants (KEP-2.37).
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="NAMESPACE",type=string,JSONPath=".status.namespace"
// +kubebuilder:printcolumn:name="PHASE",type=string,JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
// +kubebuilder:validation:XValidation:rule="self.metadata.name.matches('^[a-z0-9]([-a-z0-9]*[a-z0-9])?$') && size(self.metadata.name) <= 63",message="a project name is a DNS label"
type Project struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ProjectSpec   `json:"spec,omitempty"`
	Status ProjectStatus `json:"status,omitempty"`
}

// ProjectList is a list of Projects.
// +kubebuilder:object:root=true
type ProjectList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Project `json:"items"`
}
