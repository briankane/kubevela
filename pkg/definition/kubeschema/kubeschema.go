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

// Package kubeschema is the Kubernetes API as a CUE package, vela/k8s: closed
// definitions a definition builds its resources against.
package kubeschema

import (
	_ "embed"

	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/kubevela/pkg/util/runtime"
)

// Source is the vela/k8s package, generated from the Kubernetes API types.
//
//go:embed k8s.cue
var Source string

// Package is vela/k8s, for the compilers a definition is read and rendered with.
var Package = runtime.Must(cuexruntime.NewInternalPackage("k8s", Source, nil))
