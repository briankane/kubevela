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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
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

// SharedInfrastructurePlane is the name that the plane of a SharedInfrastructure goes by where a cluster's planes have theirs.
const SharedInfrastructurePlane = "plane"

// SharedPlaneSpec is what a ClusterPlane has, apart from a parameter and a version. It is set up on the hub.
type SharedPlaneSpec struct {
	// Namespace is where what names no namespace goes. It is made on the hub if it is not there.
	// +optional
	// +kubebuilder:default=vela-system
	Namespace string `json:"namespace,omitempty"`
	// Sources are read with KubeVela's own access. Components read them as $(source.<name>.<field>).
	// +optional
	// +listType=map
	// +listMapKey=name
	Sources []ClusterPlaneSource `json:"sources,omitempty"`
	// Components are set up in dependsOn order. Their properties may read $(context.infrastructure.name),
	// $(context.infrastructure.labels.<label>) and $(context.shared.<name>.<output>), of what spec.shared names.
	// +kubebuilder:validation:MinItems=1
	Components []common.ApplicationComponent `json:"components"`
	// Policies are an Application's. A topology is refused: it is all on the hub.
	// +optional
	Policies []AppPolicy `json:"policies,omitempty"`
	// Workflow is an Application's, run when what is written here changes. Without one each component is set up as soon as
	// those it depends on are healthy.
	// +optional
	Workflow *Workflow `json:"workflow,omitempty"`
	// Outputs are what clusters read as $(context.shared.<name>.<output>). One that is read can't be taken away.
	// +optional
	// +listType=map
	// +listMapKey=name
	Outputs []ClusterPlaneOutput `json:"outputs,omitempty"`
	// Triggers start Operations on the hub.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=16
	Triggers []ClusterPlaneTrigger `json:"triggers,omitempty"`
}

// Plane is in as a ClusterPlane's spec.
func (in *SharedPlaneSpec) Plane() ClusterPlaneSpec {
	return ClusterPlaneSpec{Namespace: in.Namespace, Sources: in.Sources, Components: in.Components, Policies: in.Policies, Workflow: in.Workflow,
		Outputs: in.Outputs, Triggers: in.Triggers}
}

// SharedInfrastructureReference names a SharedInfrastructure in the same namespace.
type SharedInfrastructureReference struct {
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
}

// SharedInfrastructureUse is what one entry of spec.shared came to.
type SharedInfrastructureUse struct {
	// Name is the entry's.
	Name string `json:"name"`
	// Infrastructure is the SharedInfrastructure it names.
	Infrastructure string `json:"infrastructure"`
	// Ready is whether it has been healthy since it was named. What it gave then stays, whatever becomes of it.
	Ready bool `json:"ready"`
	// Outputs are as they were when it was last healthy.
	// +optional
	Outputs map[string]string `json:"outputs,omitempty"`
	// Message says what is wrong with it now.
	// +optional
	Message string `json:"message,omitempty"`
}

// SharedInfrastructureSpec is one piece of infrastructure that several clusters use.
type SharedInfrastructureSpec struct {
	// Plane is what it is made of. A change is applied at once, as to an Application.
	Plane SharedPlaneSpec `json:"plane"`
	// Shared is other shared infrastructure that this uses, by the name its plane reads it by.
	// +optional
	Shared map[string]SharedInfrastructureReference `json:"shared,omitempty"`
	// DeletionPolicy is delete unless it is set.
	// +optional
	// +kubebuilder:default=delete
	DeletionPolicy SharedDeletionPolicy `json:"deletionPolicy,omitempty"`
}

// SharedInfrastructureStatus is how the plane is, as status.planes[] of a SpokeCluster says it.
type SharedInfrastructureStatus struct {
	// +optional
	Health *SpokeClusterHealth `json:"health,omitempty"`
	// Phase is the plane's.
	// +optional
	Phase SpokePlanePhase `json:"phase,omitempty"`
	// Outputs are what clusters read, as they were when it was last healthy.
	// +optional
	Outputs map[string]string `json:"outputs,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=name
	Components []SpokeClusterPlaneComponent `json:"components,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=name
	Sources []SpokeClusterPlaneSource `json:"sources,omitempty"`
	// Run is how far the plane has got.
	// +optional
	Run *SpokeClusterPlaneRun `json:"run,omitempty"`
	// PlaneRequest is what somebody asked of a plane, which KubeVela clears once done.
	// +optional
	PlaneRequest *ClusterPlaneRequest `json:"planeRequest,omitempty"`
	// PlaneRequests are the last that were done, oldest first.
	// +optional
	PlaneRequests []ClusterPlaneRequest `json:"planeRequests,omitempty"`
	// Shared is what spec.shared came to.
	// +optional
	// +listType=map
	// +listMapKey=name
	Shared []SharedInfrastructureUse `json:"shared,omitempty"`
	// Triggers are the plane's, and when they fired last.
	// +optional
	// +listType=map
	// +listMapKey=plane
	// +listMapKey=name
	Triggers []SpokeClusterTrigger `json:"triggers,omitempty"`
}

// SharedInfrastructure is infrastructure that several clusters use and none of them owns, such as a region's VPC. Its plane is
// set up once, on the hub. Clusters and ClusterPools name it in spec.shared, and it can't be deleted while any does.
// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced,path=sharedinfrastructures,singular=sharedinfrastructure,categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="HEALTH",type=string,JSONPath=".status.health.status"
// +kubebuilder:printcolumn:name="MESSAGE",type=string,JSONPath=".status.health.message"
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
