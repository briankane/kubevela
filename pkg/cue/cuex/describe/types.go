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

// Package describe says what a CueX package offers a definition: its functions, with their parameters and results,
// and its types, read from the package's CUE. VelaUX and the vela CLI both show packages through it.
package describe

import "time"

// Summary is a CUE package a definition can import: a Package resource in the cluster, or one built into KubeVela.
type Summary struct {
	Name      string `json:"name"`
	Namespace string `json:"namespace,omitempty"`
	// Path is what a definition imports it as.
	Path    string `json:"path"`
	Builtin bool   `json:"builtin,omitempty"`
	// UsedBy names what can import a built-in package: components (with traits
	// and sources) or workflow steps.
	UsedBy []string `json:"usedBy,omitempty"`
	// Variant tells apart the built-in packages sharing a path: the one
	// components import and the one workflow steps do, where they differ.
	Variant    string     `json:"variant,omitempty"`
	Provider   *Provider  `json:"provider,omitempty"`
	Functions  int        `json:"functions"`
	Files      int        `json:"files"`
	CreateTime *time.Time `json:"createTime,omitempty"`
}

// Provider is the external server that runs a package's functions.
// Header values are left out: they often carry credentials.
type Provider struct {
	Protocol string   `json:"protocol"`
	Endpoint string   `json:"endpoint"`
	Headers  []string `json:"headers,omitempty"`
}

// Field is one field of a function's parameters or results, or of a type, with its type as declared.
type Field struct {
	Name        string   `json:"name"`
	Type        string   `json:"type,omitempty"`
	Optional    bool     `json:"optional,omitempty"`
	Description string   `json:"description,omitempty"`
	Fields      []*Field `json:"fields,omitempty"`
}

// Function is a definition a package's provider runs: #do names the operation, $params what it takes and $returns
// what it gives back. Where one of those is not a struct, its type stands in the Type field instead.
type Function struct {
	Name        string   `json:"name"`
	Do          string   `json:"do"`
	Provider    string   `json:"provider,omitempty"`
	Description string   `json:"description,omitempty"`
	Params      []*Field `json:"params,omitempty"`
	ParamsType  string   `json:"paramsType,omitempty"`
	Returns     []*Field `json:"returns,omitempty"`
	ReturnsType string   `json:"returnsType,omitempty"`
	// Usage is how a definition calls it, with its required parameters.
	Usage string `json:"usage"`
}

// Type is a definition in a package that is not a function.
type Type struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Type        string   `json:"type,omitempty"`
	Fields      []*Field `json:"fields,omitempty"`
}

// File is one of a package's CUE files.
type File struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// Detail is a package with what it offers.
type Detail struct {
	Summary
	// PackageName is the name its files declare, which a definition writes
	// before a function: mysql.#ListTables.
	PackageName string      `json:"packageName,omitempty"`
	Functions   []*Function `json:"functionList"`
	Types       []*Type     `json:"types"`
	FileList    []*File     `json:"fileList"`
	// Issue is why the package's files could not be read, where they could not.
	Issue string `json:"issue,omitempty"`
}
