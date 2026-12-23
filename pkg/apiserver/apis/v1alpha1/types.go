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
	"encoding/json"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// Definition is a definition the namespace's project may use, named <home>.<name>.
type Definition struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              DefinitionSpec `json:"spec"`
}

// DefinitionSpec says what the definition is and what lets the project use it.
type DefinitionSpec struct {
	// Kind is component, trait, policy, workflowstep or source.
	Kind string `json:"kind"`
	// Home is the namespace it is installed in: vela-system or the project's own.
	Home        string `json:"home"`
	Name        string `json:"name"`
	Module      string `json:"module,omitempty"`
	Category    string `json:"category,omitempty"`
	Description string `json:"description,omitempty"`
	// APIVersion is the crate line, so with Module and Name it gives what an Application writes as the type.
	APIVersion string `json:"apiVersion,omitempty"`
	Version    string `json:"version,omitempty"`
	// Addon is the addon that installed it.
	Addon string `json:"addon,omitempty"`
	// Abstract definitions are only extended, never used by an Application.
	Abstract bool `json:"abstract,omitempty"`
	// Workload is what a component runs.
	Workload *Workload `json:"workload,omitempty"`
	// AppliesTo is what a trait may be put on.
	AppliesTo []string `json:"appliesTo,omitempty"`
	// Granted names what lets the project use it: the binding and role, or the project's own catalogue.
	Granted string `json:"granted,omitempty"`
	// Schema is the parameter schema as OpenAPI v3 JSON, on get only.
	Schema *runtime.RawExtension `json:"schema,omitempty"`
}

// Workload is what a component runs: a named type, or an API version and kind.
type Workload struct {
	Type       string `json:"type,omitempty"`
	APIVersion string `json:"apiVersion,omitempty"`
	Kind       string `json:"kind,omitempty"`
}

// DefinitionList is a list of Definitions.
type DefinitionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Definition `json:"items"`
}

// Package is a CueX package the project may call functions of, named by its path's role segment (kube-5a8b8be1).
type Package struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              PackageSpec `json:"spec"`
}

// PackageSpec is the package's path and the functions the project may call.
type PackageSpec struct {
	Path      string     `json:"path"`
	Functions []Function `json:"functions"`
}

// Function is one function the project may call: its definition, #effect and #groups.
type Function struct {
	Name   string   `json:"name"`
	Effect string   `json:"effect"`
	Groups []string `json:"groups,omitempty"`
}

// PackageList is a list of Packages.
type PackageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Package `json:"items"`
}

// Destination is a place the project may deploy to, named <cluster>.<env>.
type Destination struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              DestinationSpec `json:"spec"`
}

// DestinationSpec is the cluster and the env, and the cluster's alias.
type DestinationSpec struct {
	Cluster string `json:"cluster"`
	Env     string `json:"env"`
	Alias   string `json:"alias,omitempty"`
}

// DestinationList is a list of Destinations.
type DestinationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Destination `json:"items"`
}

// Revision is an ApplicationRevision without the code of the definitions it was rendered from.
type Revision struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              RevisionSpec   `json:"spec"`
	Status            RevisionStatus `json:"status,omitempty"`
}

// RevisionSpec is what was deployed.
type RevisionSpec struct {
	// Application is the Application as it was.
	Application runtime.RawExtension `json:"application"`
	// Policies are the Policy objects it used, by name.
	Policies map[string]runtime.RawExtension `json:"policies,omitempty"`
	// Workflow is the Workflow object it used.
	Workflow *runtime.RawExtension `json:"workflow,omitempty"`
	// Undecoded is why the stored revision could not be read, when it could not: the rest of the spec is then empty.
	Undecoded string `json:"undecoded,omitempty"`
	// Definitions are the definitions it used.
	Definitions []UsedDefinition `json:"definitions,omitempty"`
}

// UsedDefinition names a definition a revision was rendered from.
type UsedDefinition struct {
	// Kind is component, trait, policy, workflowstep or source.
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// RevisionStatus is how the revision's workflow went.
type RevisionStatus struct {
	Succeeded bool                  `json:"succeeded"`
	Workflow  *runtime.RawExtension `json:"workflow,omitempty"`
}

// RevisionList is a list of Revisions.
type RevisionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Revision `json:"items"`
}

// Render is an Application rendered as the project: what the controller would apply, nothing written. Its
// metadata names the Application and carries its labels and annotations.
type Render struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	// Spec is the Application's spec.
	Spec   runtime.RawExtension `json:"spec"`
	Status RenderStatus         `json:"status,omitempty"`
}

// RenderStatus is what the render produced.
type RenderStatus struct {
	Objects []RenderedObject `json:"objects,omitempty"`
	// Warnings are what --access-mode=enforce would refuse, under audit.
	Warnings []string `json:"warnings,omitempty"`
}

// RenderedObject is one object a component, trait or policy rendered.
type RenderedObject struct {
	Component string `json:"component,omitempty"`
	// From is output, outputs or a trait, or policy.
	From   string               `json:"from"`
	Object runtime.RawExtension `json:"object"`
}

func deepCopy[T any](in *T) *T {
	if in == nil {
		return nil
	}
	b, err := json.Marshal(in)
	if err != nil {
		panic(err)
	}
	out := new(T)
	if err := json.Unmarshal(b, out); err != nil {
		panic(err)
	}
	return out
}

// DeepCopyObject implements runtime.Object.
func (in *Definition) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *DefinitionList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *Package) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *PackageList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *Destination) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *DestinationList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *Revision) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *RevisionList) DeepCopyObject() runtime.Object { return deepCopy(in) }

// DeepCopyObject implements runtime.Object.
func (in *Render) DeepCopyObject() runtime.Object { return deepCopy(in) }
