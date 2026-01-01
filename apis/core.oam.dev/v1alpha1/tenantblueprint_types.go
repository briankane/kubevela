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

// Publishing makes a revision of a plane or a blueprint as it is. Without it they are drafts, which nothing follows.
const (
	AnnotationPlaneVersion     = "plane.oam.dev/publishVersion"
	AnnotationBlueprintVersion = "blueprint.oam.dev/publishVersion"
)

// PlaneScopeName is where a plane's components are set up.
type PlaneScopeName string

// The scopes of a plane, widest first.
const (
	PlaneScopeTenant      PlaneScopeName = "tenant"
	PlaneScopeProject     PlaneScopeName = "project"
	PlaneScopeDestination PlaneScopeName = "destination"
)

// PlaneScope is what is set up in each place of a scope: components and their traits, in dependsOn order.
type PlaneScope struct {
	Components []common.ApplicationComponent `json:"components"`
}

// PlaneScopes are set up once for the Tenant the blueprint is set on, for each project, and for each destination.
type PlaneScopes struct {
	// +optional
	Tenant *PlaneScope `json:"tenant,omitempty"`
	// +optional
	Project *PlaneScope `json:"project,omitempty"`
	// +optional
	Destination *PlaneScope `json:"destination,omitempty"`
}

// Get is the named scope, or nil where the plane sets nothing up there.
func (s PlaneScopes) Get(name PlaneScopeName) *PlaneScope {
	switch name {
	case PlaneScopeTenant:
		return s.Tenant
	case PlaneScopeProject:
		return s.Project
	default:
		return s.Destination
	}
}

// PlaneExposure is how much of what a component makes the Tenant's own people are shown.
// +kubebuilder:validation:Enum=Hidden;Name;Detail
type PlaneExposure string

// How much is shown. Name is the default.
const (
	// PlaneHidden shows nothing of it.
	PlaneHidden PlaneExposure = "Hidden"
	// PlaneName shows its name, kind and health.
	PlaneName PlaneExposure = "Name"
	// PlaneDetail lets them read the objects themselves. A Secret is never read, whatever it is marked.
	PlaneDetail PlaneExposure = "Detail"
)

// TenantPlaneSpec is one team's piece of what Tenants get.
type TenantPlaneSpec struct {
	// +optional
	Description string `json:"description,omitempty"`
	// Parameter is CUE, as a definition's parameter, and all that a blueprint's or a Tenant's values may set.
	// +optional
	Parameter string      `json:"parameter,omitempty"`
	Scopes    PlaneScopes `json:"scopes"`
	// Expose says, by component name, how much the Tenant's own people are shown of what it makes. A parameter is
	// exposed by a +expose marker on it.
	// +optional
	Expose map[string]PlaneExposure `json:"expose,omitempty"`
}

// Exposure is how much is shown of what a component makes.
func (s TenantPlaneSpec) Exposure(component string) PlaneExposure {
	if e := s.Expose[component]; e != "" {
		return e
	}
	return PlaneName
}

// Shows reports whether the Tenant's own people are shown any of what the plane makes in scope.
func (s TenantPlaneSpec) Shows(scope PlaneScopeName) bool {
	at := s.Scopes.Get(scope)
	if at == nil {
		return false
	}
	for _, c := range at.Components {
		if s.Exposure(c.Name) != PlaneHidden {
			return true
		}
	}
	return false
}

// PublishedStatus is what is published of a plane or a blueprint.
type PublishedStatus struct {
	// LatestRevision is the newest published by semver, and for an Application template the newest release where it has one.
	// +optional
	LatestRevision string `json:"latestRevision,omitempty"`
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// TenantPlane is a template of what one team sets up for Tenants, as part of a TenantBlueprint (KEP-2.36).
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="LATEST",type=string,JSONPath=".status.latestRevision"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type TenantPlane struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TenantPlaneSpec `json:"spec,omitempty"`
	Status PublishedStatus `json:"status,omitempty"`
}

// TenantPlaneList is a list of TenantPlanes.
// +kubebuilder:object:root=true
type TenantPlaneList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TenantPlane `json:"items"`
}

// TenantPlaneRevisionSpec is a plane as published, each component and trait type at the version its
// definition had then, where it has one.
type TenantPlaneRevisionSpec struct {
	Version string `json:"version"`
	// Hash is of the plane as it was written, to tell another spec under the same version.
	Hash  string          `json:"hash"`
	Plane TenantPlaneSpec `json:"plane"`
}

// TenantPlaneRevision is a published version of a TenantPlane, which never changes.
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam}
// +kubebuilder:printcolumn:name="VERSION",type=string,JSONPath=".spec.version"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type TenantPlaneRevision struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec TenantPlaneRevisionSpec `json:"spec,omitempty"`
}

// TenantPlaneRevisionList is a list of TenantPlaneRevisions.
// +kubebuilder:object:root=true
type TenantPlaneRevisionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TenantPlaneRevision `json:"items"`
}

// PlaneRef names a published plane.
type PlaneRef struct {
	Name string `json:"name"`
	// Namespace is the plane's home, or the blueprint's own.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	// Revision is the TenantPlaneRevision, <name>-v<version>.
	// +kubebuilder:validation:MinLength=1
	Revision string `json:"revision"`
}

// BlueprintPlane is a plane in a blueprint.
type BlueprintPlane struct {
	// Name is what the blueprint and Tenants' values know the plane by.
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +kubebuilder:validation:MaxLength=63
	Name string   `json:"name"`
	Ref  PlaneRef `json:"ref"`
	// DependsOn names planes of this blueprint that are healthy in a place before this one is set up there.
	// +optional
	DependsOn []string `json:"dependsOn,omitempty"`
	// Values are for everyone following the blueprint, over the plane's own defaults.
	// +optional
	// +kubebuilder:pruning:PreserveUnknownFields
	Values *runtime.RawExtension `json:"values,omitempty"`
}

// TenantBlueprintSpec is the planes a Tenant gets.
type TenantBlueprintSpec struct {
	// +optional
	Description string `json:"description,omitempty"`
	// Planes with no order between them are set up at once. A blueprint with none sets nothing up.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=64
	Planes []BlueprintPlane `json:"planes,omitempty"`
}

// TenantBlueprint is what the Platform sets up for the Tenants that follow it (KEP-2.36).
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam}
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="LATEST",type=string,JSONPath=".status.latestRevision"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type TenantBlueprint struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TenantBlueprintSpec `json:"spec,omitempty"`
	Status PublishedStatus     `json:"status,omitempty"`
}

// TenantBlueprintList is a list of TenantBlueprints.
// +kubebuilder:object:root=true
type TenantBlueprintList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TenantBlueprint `json:"items"`
}

// TenantBlueprintRevisionSpec is a blueprint as published.
type TenantBlueprintRevisionSpec struct {
	Version   string              `json:"version"`
	Hash      string              `json:"hash"`
	Blueprint TenantBlueprintSpec `json:"blueprint"`
}

// TenantBlueprintRevision is a published version of a TenantBlueprint, which never changes.
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam}
// +kubebuilder:printcolumn:name="VERSION",type=string,JSONPath=".spec.version"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type TenantBlueprintRevision struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec TenantBlueprintRevisionSpec `json:"spec,omitempty"`
}

// TenantBlueprintRevisionList is a list of TenantBlueprintRevisions.
// +kubebuilder:object:root=true
type TenantBlueprintRevisionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TenantBlueprintRevision `json:"items"`
}
