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
	"bytes"
	"fmt"
	"go/format"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/parser"
	"sigs.k8s.io/yaml"
)

// sdkImport is the Go SDK, which code generated outside it imports.
const sdkImport = "github.com/oam-dev/kubevela/pkg/definition/sdk"

// sdkNames are the SDK's identifiers that generated code uses.
var sdkNames = map[string]bool{"IntOrString": true, "Val": true, "Ref": true, "Child": true, "Action": true, "NewAction": true, "NewPackageSchema": true,
	"ValOf": true, "Cue": true, "CueOf": true, "V": true, "List": true, "Map": true,
	"ObjectMeta": true, "ObjectMetaRef": true, "ObjectMetaAt": true}

// qualifySDK is generated Go for a package other than the SDK: the SDK's
// identifiers it uses, qualified, and the SDK imported.
func qualifySDK(src string) (string, error) {
	fset := token.NewFileSet()
	f, err := goparser.ParseFile(fset, "gen.go", src, goparser.ParseComments)
	if err != nil {
		return src, err
	}
	for _, id := range f.Unresolved {
		if sdkNames[id.Name] {
			id.Name = "sdk." + id.Name
		}
	}
	var b bytes.Buffer
	if err := format.Node(&b, fset, f); err != nil {
		return src, err
	}
	// The import goes in as text after the package clause: an import added
	// to the tree has no position, so the printer puts the first
	// declaration's comment inside it.
	s := b.String()
	end := strings.Index(s, "\npackage ") + 1
	end += strings.IndexByte(s[end:], '\n') + 1
	out, err := format.Source([]byte(s[:end] + "\nimport " + strconv.Quote(sdkImport) + "\n" + s[end:]))
	if err != nil {
		return b.String(), err
	}
	return string(out), nil
}

// ReadPackage reads a CueX package as its import path and CUE: from a
// Package object's YAML, or from .cue files, a directory of them, whose
// path is given.
func ReadPackage(file, path string) (string, string, error) {
	info, err := os.Stat(file)
	if err != nil {
		return "", "", err
	}
	if !info.IsDir() && (strings.HasSuffix(file, ".yaml") || strings.HasSuffix(file, ".yml")) {
		data, err := os.ReadFile(file)
		if err != nil {
			return "", "", err
		}
		var pkg struct {
			Kind string `json:"kind"`
			Spec struct {
				Path      string            `json:"path"`
				Templates map[string]string `json:"templates"`
			} `json:"spec"`
		}
		if err := yaml.Unmarshal(data, &pkg); err != nil {
			return "", "", err
		}
		if pkg.Kind != "Package" || pkg.Spec.Path == "" {
			return "", "", fmt.Errorf("%s: not a Package with a spec.path", file)
		}
		srcs := make([]string, 0, len(pkg.Spec.Templates))
		for _, k := range sortedKeys(pkg.Spec.Templates) {
			srcs = append(srcs, pkg.Spec.Templates[k])
		}
		src, err := joinCUE(srcs)
		return pkg.Spec.Path, src, err
	}
	if path == "" {
		return "", "", fmt.Errorf("%s: the package's import path is needed for .cue files", file)
	}
	files := []string{file}
	if info.IsDir() {
		if files, err = filepath.Glob(filepath.Join(file, "*.cue")); err != nil {
			return "", "", err
		}
		sort.Strings(files)
	}
	var srcs []string
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return "", "", err
		}
		srcs = append(srcs, string(data))
	}
	src, err := joinCUE(srcs)
	return path, src, err
}

// joinCUE is the files of one CUE package as one, without their package
// clauses.
func joinCUE(srcs []string) (string, error) {
	var decls []ast.Decl
	for i, s := range srcs {
		f, err := parser.ParseFile(fmt.Sprintf("template-%d.cue", i), s, parser.ParseComments)
		if err != nil {
			return "", err
		}
		for _, d := range f.Decls {
			if _, ok := d.(*ast.Package); !ok {
				decls = append(decls, d)
			}
		}
	}
	return nodeText(&ast.File{Decls: decls})
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// PackageSDK is how a package's bindings are written for a project of its
// own: Go's package name, and where TypeScript imports the SDK from.
type PackageSDK struct {
	// GoPackage and KtPackage name the package the bindings are written in.
	GoPackage, KtPackage string
	TSImport             string
}

// GeneratePackageSDK writes the bindings of the package at path, whose CUE
// is src, in lang (ts, go, py, kt or rs): each function's $params and $returns as
// types, and the action a definition calls.
func GeneratePackageSDK(lang, path, src string, o PackageSDK) (string, error) {
	pkgs := map[string]string{path: src}
	switch lang {
	case "go":
		name := o.GoPackage
		if name == "" {
			name = path[strings.LastIndex(path, "/")+1:]
		}
		return GenerateGoProviders(name, pkgs)
	case "ts":
		out, err := GenerateTSProviders(pkgs)
		if err != nil {
			return "", err
		}
		sdk := strings.TrimSuffix(o.TSImport, "/")
		if sdk == "" {
			return "", fmt.Errorf("where TypeScript imports the SDK from is needed")
		}
		out = strings.ReplaceAll(out, `from "./types"`, `from "`+sdk+`/types"`)
		return strings.ReplaceAll(out, `from "./typed"`, `from "`+sdk+`/typed"`), nil
	case "py":
		out, err := GeneratePyProviders(pkgs)
		if err != nil {
			return "", err
		}
		return strings.ReplaceAll(out, "from .core import", "from vela_definitions.core import"), nil
	case "kt":
		if o.KtPackage == "" {
			return "", fmt.Errorf("the Kotlin package to write the bindings in is needed")
		}
		return GenerateKtProviders(o.KtPackage, pkgs)
	case "rs":
		return GenerateRsProviders(RustCrate, pkgs)
	}
	return "", fmt.Errorf("no SDK for %q: ts, go, py, kt or rs", lang)
}
