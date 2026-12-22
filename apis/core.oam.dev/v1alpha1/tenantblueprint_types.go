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
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
)

// BlueprintScopeName is where a blueprint scope is stamped.
type BlueprintScopeName string

// The blueprint scopes.
const (
	BlueprintScopeTenant      BlueprintScopeName = "tenant"
	BlueprintScopeProject     BlueprintScopeName = "project"
	BlueprintScopeDestination BlueprintScopeName = "destination"
)

// BlueprintPolicy is an Application policy in a blueprint scope.
type BlueprintPolicy struct {
	Name string `json:"name"`
	Type string `json:"type"`
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Properties *runtime.RawExtension `json:"properties,omitempty"`
}

// BlueprintScope is the Application stamped for one scope.
type BlueprintScope struct {
	Components []common.ApplicationComponent `json:"components"`
	// +optional
	Policies []BlueprintPolicy `json:"policies,omitempty"`
	// Workflow is an Application workflow, kept as written.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Workflow *runtime.RawExtension `json:"workflow,omitempty"`
}

// BlueprintScopes are a blueprint's three scopes: once for the tenant naming it, per project and per env below.
type BlueprintScopes struct {
	// +optional
	Tenant *BlueprintScope `json:"tenant,omitempty"`
	// +optional
	Project *BlueprintScope `json:"project,omitempty"`
	// +optional
	Destination *BlueprintScope `json:"destination,omitempty"`
}

// TenantBlueprintSpec is what a tenant gets set up for it.
type TenantBlueprintSpec struct {
	// +kubebuilder:validation:Pattern=`^v?[0-9]+\.[0-9]+\.[0-9]+([-+].*)?$`
	Version string `json:"version"`
	// Parameter is CUE, as a definition's parameter.
	// +optional
	Parameter string          `json:"parameter,omitempty"`
	Scopes    BlueprintScopes `json:"scopes"`
}

// BlueprintRevision is a published version of a blueprint.
type BlueprintRevision struct {
	Version   string      `json:"version"`
	Hash      string      `json:"hash"`
	CreatedAt metav1.Time `json:"createdAt"`
	// Spec is the blueprint as published at this version.
	Spec TenantBlueprintSpec `json:"spec"`
}

// TenantBlueprintStatus keeps the published revisions.
type TenantBlueprintStatus struct {
	// +optional
	Revisions []BlueprintRevision `json:"revisions,omitempty"`
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// TenantBlueprint is what a tenant, its projects and its envs get set up for them (KEP-2.36).
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="VERSION",type=string,JSONPath=".spec.version"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type TenantBlueprint struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TenantBlueprintSpec   `json:"spec,omitempty"`
	Status TenantBlueprintStatus `json:"status,omitempty"`
}

// TenantBlueprintList is a list of TenantBlueprints.
// +kubebuilder:object:root=true
type TenantBlueprintList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TenantBlueprint `json:"items"`
}
