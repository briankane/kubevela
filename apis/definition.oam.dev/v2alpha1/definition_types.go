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

package v2alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"k8s.io/apimachinery/pkg/runtime"
)

// Definition is a definition as data: written in any language against the
// vela/definition schema and rendered by the Definitions 2.0 engine.
// +kubebuilder:object:root=true
// +kubebuilder:resource:shortName=def2,categories=oam
// +kubebuilder:printcolumn:name="KIND",type=string,JSONPath=".spec.header.type"
// +kubebuilder:printcolumn:name="DESCRIPTION",type=string,JSONPath=".spec.header.description"
// +kubebuilder:subresource:status
type Definition struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              DefinitionSpec   `json:"spec"`
	Status            DefinitionStatus `json:"status,omitempty"`
}

// DefinitionStatus is what the controller observed of a Definition.
type DefinitionStatus struct {
	condition.ConditionedStatus `json:",inline"`
	// LatestRevision is the DefinitionRevision of the Definition as it is.
	// +optional
	LatestRevision *common.Revision `json:"latestRevision,omitempty"`
}

// SetConditions sets the Definition's conditions.
func (d *Definition) SetConditions(c ...condition.Condition) {
	d.Status.SetConditions(c...)
}

// GetCondition is the Definition's condition of a type.
func (d *Definition) GetCondition(conditionType condition.ConditionType) condition.Condition {
	return d.Status.GetCondition(conditionType)
}

// DefinitionList is a list of Definition.
// +kubebuilder:object:root=true
type DefinitionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Definition `json:"items"`
}

// DefinitionSpec is the definition as data: its header, parameters in
// declared order, the runtime slots it feeds, and its logic as CUE source.
// Types and defaults are CUE source as written.
type DefinitionSpec struct {
	// Role is the schema type the definition is written against, such as #Component.
	Role string `json:"role"`
	Name string `json:"name"`
	// Crate is the crate the definition is a member of. Empty for a
	// definition applied on its own.
	Crate string `json:"crate,omitempty"`
	// APIVersion is the crate's API line the definition is a member of.
	APIVersion string `json:"apiVersion,omitempty"`
	// Header is the definition's header, from the schema's +header markers.
	Header *runtime.RawExtension `json:"header"`
	Params []DefinitionParam     `json:"params"`
	// Parameter is the definition's parameter as one type, set in place of
	// Params where it is not named fields.
	Parameter *DefinitionParameter `json:"parameter,omitempty"`
	// Slots maps each runtime slot the definition feeds to its field's path.
	Slots   map[string]string `json:"slots,omitempty"`
	Imports []string          `json:"imports,omitempty"`
	// Helpers are the lets, #definitions and hidden fields the body reads.
	Helpers string `json:"helpers,omitempty"`
	// Body is the definition itself, read against the role's schema type.
	Body string `json:"body"`
	// Run is a program, as CUE: lifted to the template's top level, where the
	// workflow engine runs its tasks and they read each other's results.
	Run string `json:"run,omitempty"`
}

// DefinitionParameter is a definition's parameter as one type.
type DefinitionParameter struct {
	// Type is the parameter's CUE type, such as *#A | #B.
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// DefinitionParam is one parameter.
type DefinitionParam struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Default     string `json:"default,omitempty"`
	Required    bool   `json:"required,omitempty"`
	Optional    bool   `json:"optional,omitempty"`
	Description string `json:"description,omitempty"`
	Short       string `json:"short,omitempty"`
	Hidden      bool   `json:"hidden,omitempty"`
	Immutable   bool   `json:"immutable,omitempty"`
	Final       bool   `json:"final,omitempty"`
	// UI are the parameter's +ui: hints, each as written after the prefix
	// (advanced, requiresAddon=fluxcd), for the forms VelaUX draws.
	UI []string `json:"ui,omitempty"`
	// Removed is why the parameter is no longer accepted: it is not
	// published, and setting it fails with this message.
	Removed string `json:"removed,omitempty"`
}

var (
	// DefinitionKind is the kind of a Definition.
	DefinitionKind = "Definition"
	// DefinitionGroupVersionKind is its GroupVersionKind.
	DefinitionGroupVersionKind = SchemeGroupVersion.WithKind(DefinitionKind)
)

func init() {
	SchemeBuilder.Register(&Definition{}, &DefinitionList{})
}
