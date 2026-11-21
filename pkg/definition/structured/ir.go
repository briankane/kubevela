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

import "github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"

// The definition as data is the Definition CR's spec: what every authoring
// language produces and the synthesizer reads.
type (
	// Definition is a definition as data.
	Definition = v2alpha1.DefinitionSpec
	// Workload is a component's workload header.
	Workload = v2alpha1.DefinitionWorkload
	// GVK is an apiVersion and kind.
	GVK = v2alpha1.DefinitionGVK
	// Param is one parameter, in declared order.
	Param = v2alpha1.DefinitionParam
)
