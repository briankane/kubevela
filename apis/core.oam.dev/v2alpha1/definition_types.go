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
	"encoding/json"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// Definition is a definition as data: written in any language against the
// vela/definition schema and rendered by the Definitions 2.0 engine.
// +kubebuilder:object:root=true
type Definition struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              DefinitionSpec `json:"spec"`
}

// DefinitionList is a list of Definition.
// +kubebuilder:object:root=true
type DefinitionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Definition `json:"items"`
}

// DefinitionSpec is the definition: header fields as data, parameters in
// declared order, and its logic as CUE source. Types and defaults are CUE
// source as written.
type DefinitionSpec struct {
	Role          string                `json:"role"`
	Name          string                `json:"name"`
	Description   string                `json:"description"`
	Alias         string                `json:"alias,omitempty"`
	Labels        map[string]string     `json:"labels,omitempty"`
	Annotations   map[string]string     `json:"annotations,omitempty"`
	Attributes    *runtime.RawExtension `json:"attributes,omitempty"`
	PodDisruptive *bool                 `json:"podDisruptive,omitempty"`
	Workload      *DefinitionWorkload   `json:"workload,omitempty"`
	Params        []DefinitionParam     `json:"params"`
	// Status names the status fields the body sets: healthy, message, details.
	Status  []string `json:"status,omitempty"`
	Imports []string `json:"imports,omitempty"`
	// Prelude is the lets, #definitions and hidden fields the body reads.
	Prelude string `json:"prelude,omitempty"`
	// Body is the definition itself, read against the role's schema type.
	Body string `json:"body"`
}

// DefinitionWorkload is a component's workload header.
type DefinitionWorkload struct {
	Definition *DefinitionGVK `json:"definition,omitempty"`
	Type       string         `json:"type,omitempty"`
}

// DefinitionGVK is an apiVersion and kind.
type DefinitionGVK struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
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

// The deep copies round-trip through JSON: the spec is plain data. A real API
// would generate them.

// DeepCopyObject copies d.
func (d *Definition) DeepCopyObject() runtime.Object { return jsonCopy(d, &Definition{}) }

// DeepCopyObject copies l.
func (l *DefinitionList) DeepCopyObject() runtime.Object { return jsonCopy(l, &DefinitionList{}) }

// DeepCopy copies d.
func (d *Definition) DeepCopy() *Definition { return jsonCopy(d, &Definition{}).(*Definition) }

func jsonCopy(from, to runtime.Object) runtime.Object {
	bs, err := json.Marshal(from)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(bs, to); err != nil {
		panic(err)
	}
	return to
}
