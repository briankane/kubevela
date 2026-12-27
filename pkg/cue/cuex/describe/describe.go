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

package describe

import (
	"fmt"
	"sort"
	"strings"

	cuexv1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"k8s.io/klog/v2"

	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// Builtin is a package built into this KubeVela, with what imports it.
type Builtin struct {
	Package cuexruntime.Package
	UsedBy  []string
}

// Builtins are the packages built into this binary's KubeVela: those components, traits and sources compile with,
// and those workflow steps do. A path both import is one package where its templates are the same and two where they
// differ, each with what imports it. A running controller of another version may differ.
func Builtins() []Builtin {
	var out []Builtin
	add := func(pkgs []cuexruntime.Package, usedBy string) {
		for _, p := range pkgs {
			merged := false
			for i := range out {
				if out[i].Package.GetPath() == p.GetPath() && sameTemplates(out[i].Package, p) {
					out[i].UsedBy = append(out[i].UsedBy, usedBy)
					merged = true
				}
			}
			if !merged {
				out = append(out, Builtin{Package: p, UsedBy: []string{usedBy}})
			}
		}
	}
	add(velacuex.WorkloadPackages(), "components")
	add(providers.WorkflowPackages(), "workflow steps")
	sort.SliceStable(out, func(i, j int) bool { return out[i].Package.GetPath() < out[j].Package.GetPath() })
	return out
}

func sameTemplates(a, b cuexruntime.Package) bool {
	return strings.Join(a.GetTemplates(), "\x00") == strings.Join(b.GetTemplates(), "\x00")
}

// Variant names what imports a built-in package, to tell apart two sharing a path.
func (b Builtin) Variant() string {
	return strings.ReplaceAll(strings.Join(b.UsedBy, ","), " ", "-")
}

// Files names a built-in package's templates, which carry no file names.
func (b Builtin) Files() map[string]string {
	files := map[string]string{}
	for i, t := range b.Package.GetTemplates() {
		name := b.Package.GetName() + ".cue"
		if i > 0 {
			name = fmt.Sprintf("%s-%d.cue", b.Package.GetName(), i+1)
		}
		files[name] = t
	}
	return files
}

// Summary is the built-in package as a list shows it.
func (b Builtin) Summary() *Summary {
	files := b.Files()
	return &Summary{
		Name:      b.Package.GetName(),
		Path:      b.Package.GetPath(),
		Builtin:   true,
		UsedBy:    b.UsedBy,
		Variant:   b.Variant(),
		Files:     len(files),
		Functions: countFunctions(files),
	}
}

// Detail is everything the built-in package offers.
func (b Builtin) Detail() *Detail {
	return detail(b.Summary(), b.Files())
}

// Summarize is a Package resource as a list shows it.
func Summarize(pkg *cuexv1alpha1.Package) *Summary {
	s := &Summary{
		Name:       pkg.Name,
		Namespace:  pkg.Namespace,
		Path:       pkg.Spec.Path,
		Files:      len(pkg.Spec.Templates),
		CreateTime: &pkg.CreationTimestamp.Time,
	}
	if p := pkg.Spec.Provider; p != nil {
		s.Provider = &Provider{Protocol: string(p.Protocol), Endpoint: p.Endpoint}
		for k := range p.Header {
			s.Provider.Headers = append(s.Provider.Headers, k)
		}
		sort.Strings(s.Provider.Headers)
	}
	s.Functions = countFunctions(pkg.Spec.Templates)
	return s
}

// Describe is everything a Package resource offers.
func Describe(pkg *cuexv1alpha1.Package) *Detail {
	return detail(Summarize(pkg), pkg.Spec.Templates)
}

// Sort orders Package resources by path, then namespace and name.
func Sort(items []cuexv1alpha1.Package) {
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		return a.Spec.Path < b.Spec.Path || (a.Spec.Path == b.Spec.Path && a.Namespace+"/"+a.Name < b.Namespace+"/"+b.Name)
	})
}

func countFunctions(files map[string]string) int {
	parsed, err := Parse(files)
	if err != nil {
		return 0
	}
	return len(parsed.Functions)
}

// detail reads what a package's files offer; files that do not parse are still listed, with why.
func detail(s *Summary, files map[string]string) *Detail {
	d := &Detail{Summary: *s, Functions: []*Function{}, Types: []*Type{}}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		d.FileList = append(d.FileList, &File{Name: name, Content: files[name]})
	}
	parsed, err := Parse(files)
	if err != nil {
		klog.V(4).Infof("package %s does not parse: %v", s.Path, err)
		d.Issue = err.Error()
		return d
	}
	d.PackageName = parsed.Name
	d.Functions = append(d.Functions, parsed.Functions...)
	d.Types = append(d.Types, parsed.Types...)
	return d
}
