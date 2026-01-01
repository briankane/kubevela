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

package calls

import (
	"sort"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"

	"github.com/oam-dev/kubevela/pkg/access/roles"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// Where builtinSets has the sets a kind of definition is read with. The first is components' and traits'.
const (
	sourceSet       = 1
	tenantPolicySet = 5
	workflowSet     = 6
	compositionSet  = 7
)

// builtinSets are the packages each of vela-core's compilers carries.
func builtinSets() [][]cuexruntime.Package {
	return [][]cuexruntime.Package{
		velacuex.WorkloadPackages(), velacuex.SourcePackages(), velacuex.ConditionPackages(), velacuex.DefaultPackages(),
		velacuex.PlatformPolicyPackages(), velacuex.TenantPolicyPackages(), providers.WorkflowPackages(),
		velacuex.CompositionPackages(),
	}
}

// Builtins are the packages vela-core's compilers carry, each once, with every function any of them declares.
func Builtins() []roles.Package {
	byPath := map[string]map[string]cuexruntime.Function{}
	for _, set := range builtinSets() {
		for _, p := range set {
			if byPath[p.GetPath()] == nil {
				byPath[p.GetPath()] = map[string]cuexruntime.Function{}
			}
			for _, fn := range cuexruntime.FunctionsOf(p) {
				byPath[p.GetPath()][fn.Name] = declared(p.GetPath(), fn)
			}
		}
	}
	out := make([]roles.Package, 0, len(byPath))
	for path, fns := range byPath {
		p := rolePackage(path, fns)
		p.Catalog, p.Deprecated = true, deprecatedPackages[path]
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// deprecatedPackages are the built-in packages kept for the definitions that import them, and what replaces each.
var deprecatedPackages = map[string]string{
	"vela/op": "Use the package each function came from, such as vela/kube or vela/http",
	"vela/ql": "Use vela/query",
}

// FromPackage is a Package object's functions, or false when its templates do not build.
func FromPackage(src *cuev1alpha1.Package) (roles.Package, bool) {
	p, err := cuexruntime.NewExternalPackage(src)
	if err != nil {
		return roles.Package{}, false
	}
	fns := map[string]cuexruntime.Function{}
	for _, fn := range cuexruntime.FunctionsOf(p) {
		fns[fn.Name] = fn
	}
	return rolePackage(p.GetPath(), fns), true
}

func rolePackage(path string, fns map[string]cuexruntime.Function) roles.Package {
	p := roles.Package{Path: path}
	for _, fn := range fns {
		p.Functions = append(p.Functions, roles.Function{Name: fn.Name, Effect: fn.Effect, Groups: fn.Groups})
	}
	sort.Slice(p.Functions, func(i, j int) bool { return p.Functions[i].Name < p.Functions[j].Name })
	return p
}
