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

// AnnotationTemplateVersion publishes an ApplicationTemplate as it is. Without it the template is a draft, which nothing can
// install.
const AnnotationTemplateVersion = "template.oam.dev/publishVersion"

// DefinitionKind is a kind of definition, as a template names it. trigger is a TriggerDefinition and action an
// ActionDefinition, which have no versions.
// +kubebuilder:validation:Enum=component;trait;policy;workflowstep;source;trigger;action
type DefinitionKind string

// The kinds of definition.
const (
	DefinitionKindComponent    DefinitionKind = "component"
	DefinitionKindTrait        DefinitionKind = "trait"
	DefinitionKindPolicy       DefinitionKind = "policy"
	DefinitionKindWorkflowStep DefinitionKind = "workflowstep"
	DefinitionKindSource       DefinitionKind = "source"
	DefinitionKindTrigger      DefinitionKind = "trigger"
	DefinitionKindAction       DefinitionKind = "action"
)

// RequiredAddon is an addon a template needs enabled.
type RequiredAddon struct {
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Version is a semver range, such as ">=2.0". Any version does where it is empty.
	// +optional
	Version string `json:"version,omitempty"`
}

// RequiredDefinition is a definition a template uses.
type RequiredDefinition struct {
	Kind DefinitionKind `json:"kind"`
	// Name is the type as the template writes it.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// Version is a semver range the definition's own version is in. Any does where it is empty.
	// +optional
	Version string `json:"version,omitempty"`
}

// TemplateRequires is what has to be on the hub before a template is published there.
type TemplateRequires struct {
	// Vela is a semver range of KubeVela.
	// +optional
	Vela string `json:"vela,omitempty"`
	// +optional
	// +kubebuilder:validation:MaxItems=64
	Addons []RequiredAddon `json:"addons,omitempty"`
	// Definitions are all that the template uses. A type that is not here is refused when the template is rendered.
	// +optional
	// +kubebuilder:validation:MaxItems=256
	Definitions []RequiredDefinition `json:"definitions,omitempty"`
}

// ApplicationTemplateSpec is a ready-made Application behind a form.
type ApplicationTemplateSpec struct {
	// +optional
	Title string `json:"title,omitempty"`
	// +optional
	Description string `json:"description,omitempty"`
	// +optional
	Category string `json:"category,omitempty"`
	// +optional
	Tags []string `json:"tags,omitempty"`
	// Icon is a URL.
	// +optional
	Icon string `json:"icon,omitempty"`
	// +optional
	Requires TemplateRequires `json:"requires,omitempty"`
	// Files are the template's own, by name: its CUE and its readme.
	// +kubebuilder:validation:MinProperties=1
	// +kubebuilder:validation:MaxProperties=64
	Files map[string]string `json:"files"`
}

// ApplicationTemplate is a ready-made Application that a project installs with a few parameters (KEP-2.9).
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam},shortName=apptemplate
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="TITLE",type=string,JSONPath=".spec.title"
// +kubebuilder:printcolumn:name="LATEST",type=string,JSONPath=".status.latestRevision"
// +kubebuilder:printcolumn:name="PUBLISHED",type=string,JSONPath=".status.conditions[?(@.type=='Published')].status"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type ApplicationTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ApplicationTemplateSpec `json:"spec,omitempty"`
	Status PublishedStatus         `json:"status,omitempty"`
}

// ApplicationTemplateList is a list of ApplicationTemplates.
// +kubebuilder:object:root=true
type ApplicationTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ApplicationTemplate `json:"items"`
}

// PinnedDefinition is what this hub resolved a required definition to.
type PinnedDefinition struct {
	Kind DefinitionKind `json:"kind"`
	// Name is the type as the template writes it.
	Name string `json:"name"`
	// Type is the type an install uses, at the revision the definition had when the template was published.
	Type string `json:"type"`
	// Version is the definition's own, where it has one.
	// +optional
	Version string `json:"version,omitempty"`
	// RevisionHash is of the revision the definition had, where Type does not hold an install to it.
	// +optional
	RevisionHash string `json:"revisionHash,omitempty"`
}

// ApplicationTemplateRevisionSpec is a template as published.
type ApplicationTemplateRevisionSpec struct {
	Version string `json:"version"`
	// Hash is of the template as it was written, to tell other content under the same version.
	Hash     string                  `json:"hash"`
	Template ApplicationTemplateSpec `json:"template"`
	// +optional
	Definitions []PinnedDefinition `json:"definitions,omitempty"`
}

// ApplicationTemplateRevision is a published version of an ApplicationTemplate, which never changes.
// +kubebuilder:object:root=true
// +kubebuilder:resource:categories={oam},shortName=apptemplaterev
// +kubebuilder:printcolumn:name="VERSION",type=string,JSONPath=".spec.version"
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=".metadata.creationTimestamp"
type ApplicationTemplateRevision struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="a published version never changes: publish a new one"
	Spec ApplicationTemplateRevisionSpec `json:"spec"`
}

// ApplicationTemplateRevisionList is a list of ApplicationTemplateRevisions.
// +kubebuilder:object:root=true
type ApplicationTemplateRevisionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ApplicationTemplateRevision `json:"items"`
}
