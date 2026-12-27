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

// Package v2alpha1 is Definitions 2.0: one Definition kind for every role,
// holding the definition as data. Its group is its own: core.oam.dev's
// Definition is kubevela/pkg's internal definition storage, and
// controller-gen merges the versions of one group and kind across every
// package it loads.
// +groupName=definition.oam.dev
// +kubebuilder:object:generate=true
package v2alpha1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

var (
	// SchemeGroupVersion is definition.oam.dev/v2alpha1.
	SchemeGroupVersion = schema.GroupVersion{Group: "definition.oam.dev", Version: "v2alpha1"}
	// SchemeBuilder registers this package's types.
	SchemeBuilder = &scheme.Builder{GroupVersion: SchemeGroupVersion}
	// AddToScheme registers this package's types to a scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)
