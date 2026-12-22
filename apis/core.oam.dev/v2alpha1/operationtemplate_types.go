/*
 Copyright 2026. The KubeVela Authors.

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

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
)

// OperationAttachScope is the kind of target an OperationTemplate can be
// invoked against.
type OperationAttachScope string

const (
	// OperationAttachScopeComponent means the template is invoked against a
	// single Component.
	OperationAttachScopeComponent OperationAttachScope = "Component"
	// OperationAttachScopeApplication means the template is invoked against
	// an Application as a whole, selected by label.
	OperationAttachScopeApplication OperationAttachScope = "Application"
	// OperationAttachScopeNone means the template has no OAM target at
	// all -- no placement resolution, no OAM context. Parity with
	// WorkflowRun inside the Operation primitive.
	OperationAttachScopeNone OperationAttachScope = "None"
)

// LabelOperationScope carries an OperationTemplate's attach.scope, so that templates can be listed by it. The webhook
// writes it.
const LabelOperationScope = "operation.oam.dev/scope"

// OperationAttach describes what an OperationTemplate can be invoked against.
// +kubebuilder:validation:XValidation:rule="self.scope == 'Component' || !has(self.allowedComponentTypes)",message="allowedComponentTypes applies to scope Component only"
// +kubebuilder:validation:XValidation:rule="self.scope == 'Application' || (!has(self.selector) && !has(self.annotations) && !has(self.requiredComponentTypes))",message="selector, annotations and requiredComponentTypes apply to scope Application only"
type OperationAttach struct {
	// Scope is the kind of target this template attaches to.
	// +kubebuilder:validation:Enum=Component;Application;None
	// +kubebuilder:default=Component
	Scope OperationAttachScope `json:"scope,omitempty"`

	// AllowedComponentTypes are the component types this template may be invoked against. Component scope
	// only; empty allows any.
	// +optional
	// +kubebuilder:validation:MinItems=1
	AllowedComponentTypes []string `json:"allowedComponentTypes,omitempty"`

	// Selector is matched against the target Application's labels. Application scope only.
	// +optional
	Selector *metav1.LabelSelector `json:"selector,omitempty"`

	// Annotations the target Application must carry, with these values. Application scope only.
	// +optional
	Annotations map[string]string `json:"annotations,omitempty"`

	// RequiredComponentTypes must each be among the target Application's components. Application scope only.
	// +optional
	RequiredComponentTypes []string `json:"requiredComponentTypes,omitempty"`
}

// OperationWorkflow is the workflow a template runs: a workflow's steps, and how they execute.
type OperationWorkflow struct {
	// Mode of execution. Unset runs steps in order and sub-steps together.
	// +optional
	Mode *wfv1alpha1.WorkflowExecuteMode `json:"mode,omitempty"`

	wfv1alpha1.WorkflowSpec `json:",inline"`
}

// OperationTemplateParameters declares the input parameters an Operation may
// supply via spec.parameters, as a `parameter: {...}` CUE definition -- the
// same shape used by ComponentDefinition/WorkflowStepDefinition schematics
// (see common.Schematic). The OpenAPI schema shown by `vela operation list`
// is derived from this via pkg/utils/common.GenOpenAPI; there is no separate
// schema format to author.
type OperationTemplateParameters struct {
	// CUE is a `parameter: {...}` definition.
	// +kubebuilder:validation:MinLength=1
	CUE string `json:"cue"`
}

// OperationTemplateSpec is the spec of OperationTemplate.
type OperationTemplateSpec struct {
	// Description is a human-readable summary shown by `vela operation list`.
	// +optional
	Description string `json:"description,omitempty"`

	// Attach describes what this template can be invoked against.
	Attach OperationAttach `json:"attach"`

	// Parameters declares the parameters accepted by this template.
	// +optional
	Parameters *OperationTemplateParameters `json:"parameters,omitempty"`

	// Workflow is the set of steps run when this template is invoked.
	Workflow OperationWorkflow `json:"workflow"`
}

// +kubebuilder:object:root=true

// OperationTemplate is the Schema for the OperationTemplate API.
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories={oam},shortName={opt,optemplate}
// +kubebuilder:printcolumn:name="SCOPE",type=string,JSONPath=`.spec.attach.scope`
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
// +genclient
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
type OperationTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec OperationTemplateSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true

// OperationTemplateList contains a list of OperationTemplate.
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
type OperationTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []OperationTemplate `json:"items"`
}
