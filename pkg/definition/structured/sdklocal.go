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

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// localSet holds a crate's own packages in Bindings. They are bound for
// every role, and code imports them from the program's own SDK of them, not
// an SDK module.
const localSet = "$local"

// WithLocal is b with pkgs bound too: a crate's own packages, their CUE by
// import path, <crate>/<apiVersion>/<name>.
func (b Bindings) WithLocal(pkgs map[string]string) (Bindings, error) {
	if len(pkgs) == 0 {
		return b, nil
	}
	own, err := NewBindings(map[string]map[string]string{localSet: pkgs})
	if err != nil {
		return nil, err
	}
	out := Bindings{}
	for set, paths := range b {
		out[set] = maps.Clone(paths)
	}
	for _, set := range []string{"workflow", "workload", "source", "composition", "trigger", "action", localSet} {
		if out[set] == nil {
			out[set] = map[string]map[string]*genType{}
		}
		maps.Copy(out[set], own[localSet])
	}
	return out, nil
}

// localModule is the module a program holds its SDK of the crate's own
// package at path in: the whole path, as two lines, or two crates of an
// addon, may each have a package of one name.
func localModule(path string) string {
	return strings.NewReplacer("/", "_", "-", "_", ".", "_").Replace(path)
}

// crateLocalPackages are a crate's own packages, their CUE by import path:
// a package's templates, or the CUE its functions declare.
func crateLocalPackages(d crateDoc) (map[string]string, error) {
	out := map[string]string{}
	for _, l := range d.Lines {
		for _, p := range l.Packages {
			path := d.Crate + "/" + l.APIVersion + "/" + p.Name
			if len(p.Functions) > 0 {
				fns := make([]Function, len(p.Functions))
				for i, raw := range p.Functions {
					if err := json.Unmarshal(raw, &fns[i]); err != nil {
						return nil, fmt.Errorf("package %s: %w", path, err)
					}
				}
				src, err := FunctionsCUE(p.Name, d.Crate+"-"+l.APIVersion+"-"+p.Name, fns)
				if err != nil {
					return nil, fmt.Errorf("package %s: %w", path, err)
				}
				out[path] = src
				continue
			}
			srcs := make([]string, 0, len(p.Templates))
			for _, f := range slices.Sorted(maps.Keys(p.Templates)) {
				srcs = append(srcs, p.Templates[f])
			}
			src, err := joinCUE(srcs)
			if err != nil {
				return nil, fmt.Errorf("package %s: %w", path, err)
			}
			out[path] = "package " + p.Name + "\n\n" + src
		}
	}
	return out, nil
}

// writeLocal adds the SDK of each of the crate's own packages its members
// call, in each language, beside the members.
func writeLocal(files map[string]string, local map[string]string, layout CrateLayout) error {
	for _, path := range slices.Sorted(maps.Keys(local)) {
		mod := localModule(path)
		for lang, file := range map[string]string{
			"go": "go/" + mod + "_gen.go", "ts": "ts/" + mod + ".ts", "py": "py/" + mod + ".py",
			"kt": "kt/" + goName(mod) + ".kt", "rs": "rs/" + mod + ".rs",
		} {
			code, err := GeneratePackageSDK(lang, path, local[path], PackageSDK{GoPackage: "main", KtPackage: layout.Package, TSImport: layout.TSRoot})
			if err != nil {
				return fmt.Errorf("package %s: %s: %w", path, lang, err)
			}
			files[file] = code
		}
	}
	return nil
}

// localNamespaces are the names TypeScript code imports the packages in
// local under.
func localNamespaces(local map[string]bool) map[string]bool {
	out := map[string]bool{}
	for path := range local {
		out[tsNamespace(path)] = true
	}
	return out
}

// localPyNames are the names Python code imports from the packages in local.
func localPyNames(local map[string]map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, names := range local {
		maps.Copy(out, names)
	}
	return out
}
