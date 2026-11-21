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

package structured

// Definition is a definition as data: what every authoring language produces
// and the synthesizer reads. Types, defaults and the body are CUE source.
type Definition struct {
	Role          string            `json:"role"`
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	Alias         string            `json:"alias,omitempty"`
	Labels        map[string]string `json:"labels,omitempty"`
	Annotations   map[string]string `json:"annotations,omitempty"`
	Attributes    map[string]any    `json:"attributes,omitempty"`
	PodDisruptive *bool             `json:"podDisruptive,omitempty"`
	Workload      *Workload         `json:"workload,omitempty"`
	Params        []Param           `json:"params"`
	// Status names the status fields the body sets: healthy, message, details.
	Status  []string `json:"status,omitempty"`
	Imports []string `json:"imports,omitempty"`
	// Prelude is the lets and #definitions the body reads.
	Prelude string `json:"prelude,omitempty"`
	// Body is the definition itself, read against the role's schema type.
	Body string `json:"body"`
}

// Workload is a component's workload header.
type Workload struct {
	Definition *GVK   `json:"definition,omitempty"`
	Type       string `json:"type,omitempty"`
}

// GVK is an apiVersion and kind.
type GVK struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
}

// Param is one parameter, in declared order.
type Param struct {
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
