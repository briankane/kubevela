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

// ProjectSpec is one hub namespace's people and grants. Everything but Description and Members is written by
// its Tenant's admins; Namespace by hub admins and moves.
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
	// Targets pin an env to clusters: a pinned env is allowed on those clusters only.
	// +optional
	Targets []TargetSelector `json:"targets,omitempty"`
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
// unless listed, so a tool that owns the namespace can be told to ignore exactly these.
type AdoptionWrite struct {
	// +optional
	// +kubebuilder:validation:items:Pattern=`^tenant\.oam\.dev/`
	Labels []string `json:"labels,omitempty"`
	// +optional
	// +kubebuilder:validation:items:Pattern=`^tenant\.oam\.dev/`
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

// ProjectStatus is what the Tenant controller observed for a project.
type ProjectStatus struct {
	// Namespace is the project's hub namespace, fixed when it is first made.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// +optional
	Phase NamespacePhase `json:"phase,omitempty"`
	// Targets are <cluster>/<env> pairs the grants allow now, selectors resolved.
	// +optional
	Targets []string `json:"targets,omitempty"`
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
