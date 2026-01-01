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

// DefinitionRequirements are what a cluster has to have before anything that uses the definition is deployed to it. What a
// definition extends adds its own.
type DefinitionRequirements struct {
	// Planes are planes of the cluster's blueprint, by the name each has there. Clusters without one are left out where a
	// topology picks clusters by labels, and refused where it names them.
	// +optional
	// +listType=set
	// +kubebuilder:validation:MaxItems=16
	Planes []string `json:"planes,omitempty"`
}

// ClusterPlaneRequirements are what a cluster has to be for a plane or a blueprint. For a Provision plane that is the hub.
type ClusterPlaneRequirements struct {
	// +optional
	Kubernetes *KubernetesRequirement `json:"kubernetes,omitempty"`
}

// KubernetesRequirement is the Kubernetes that is needed.
type KubernetesRequirement struct {
	// MinVersion is the lowest that will do, such as 1.33.
	// +kubebuilder:validation:Pattern=`^v?\d+\.\d+(\.\d+)?$`
	MinVersion string `json:"minVersion"`
}
