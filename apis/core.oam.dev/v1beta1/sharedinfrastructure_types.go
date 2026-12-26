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

package v1beta1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// SharedDeletionPolicy is what becomes of what a SharedInfrastructure made once it is deleted.
// +kubebuilder:validation:Enum=delete;orphan
type SharedDeletionPolicy string

const (
	// SharedDeletionPolicyDelete deletes it, before the SharedInfrastructure goes.
	SharedDeletionPolicyDelete SharedDeletionPolicy = "delete"
	// SharedDeletionPolicyOrphan leaves it as it is.
	SharedDeletionPolicyOrphan SharedDeletionPolicy = "orphan"
)

// SharedInfrastructureSpec is the blueprint that shared infrastructure follows.
type SharedInfrastructureSpec struct {
	// BlueprintRef names the ClusterBlueprint, in the same namespace. With no revision it starts on the newest published, and
	// rollouts move it from there. With a revision it is pinned to that, and rollouts pass it over.
	BlueprintRef BlueprintReference `json:"blueprintRef"`
	// Properties are for the planes' parameters, by the plane's name in the blueprint, over the blueprint's own. A change to them
	// is applied at once.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// +kubebuilder:validation:Type=object
	Properties *runtime.RawExtension `json:"properties,omitempty"`
	// DeletionPolicy is delete unless it is set.
	// +optional
	// +kubebuilder:default=delete
	DeletionPolicy SharedDeletionPolicy `json:"deletionPolicy,omitempty"`
}

// SharedInfrastructureStatus is what a SpokeCluster's status says of its blueprint, for shared infrastructure.
type SharedInfrastructureStatus struct {
	// AssignedBlueprint is the blueprint, and its revision, that it is to be on. A rollout changes the revision here.
	// +optional
	AssignedBlueprint *BlueprintReference `json:"assignedBlueprint,omitempty"`
	// DispatchedRevision is the blueprint revision last applied. Health and planes are of this revision.
	// +optional
	DispatchedRevision string `json:"dispatchedRevision,omitempty"`
	// +optional
	Health *SpokeClusterHealth `json:"health,omitempty"`
	// Planes are the blueprint's, each after those it depends on, then any that has still to go.
	// +optional
	// +listType=map
	// +listMapKey=name
	Planes []SpokeClusterPlane `json:"planes,omitempty"`
	// Rollout is the last ClusterRollout that had it.
	// +optional
	Rollout *SpokeClusterRollout `json:"rollout,omitempty"`
	// Requirements are what its own blueprint requires.
	// +optional
	// +listType=map
	// +listMapKey=revision
	// +listMapKey=name
	Requirements []SpokeClusterRequirement `json:"requirements,omitempty"`
	// Triggers are those of the planes it was sent, and when they fired last.
	// +optional
	// +listType=map
	// +listMapKey=plane
	// +listMapKey=name
	Triggers []SpokeClusterTrigger `json:"triggers,omitempty"`
}

// SharedInfrastructure is infrastructure that several clusters use and none of them owns, such as a region's VPC. It follows a
// ClusterBlueprint, whose planes are set up once, on the hub. Clusters and ClusterPools find it by their blueprints' requires.
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,path=sharedinfrastructures,singular=sharedinfrastructure,categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="BLUEPRINT",type=string,JSONPath=".spec.blueprintRef.name"
// +kubebuilder:printcolumn:name="REVISION",type=string,JSONPath=".status.dispatchedRevision"
// +kubebuilder:printcolumn:name="HEALTH",type=string,JSONPath=".status.health.status"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type SharedInfrastructure struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SharedInfrastructureSpec   `json:"spec,omitempty"`
	Status SharedInfrastructureStatus `json:"status,omitempty"`
}

// SharedInfrastructureList is a list of SharedInfrastructures.
// +kubebuilder:object:root=true
type SharedInfrastructureList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SharedInfrastructure `json:"items"`
}
