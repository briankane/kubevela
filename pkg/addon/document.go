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

package addon

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"regexp"
	"strconv"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// Document is an addon as the SDKs publish it. Every part is optional but
// its name and version:
//
//   - metadata: metadata.yaml's other keys, written as they are
//   - application: the addon's CUE package, its parameter and its output
//     Application, as fields written as a definition document writes a spec;
//     parameter goes to parameter.cue and the rest to template.cue
//   - definitions: definition documents, each written as the object it
//     installs as, definitions/<name>.yaml
//   - resources: objects by name, resources/<name>.yaml
//   - schemas: UI schemas by file name, schemas/<file>
//   - files: any other file by its path in the addon, as written
//   - crates: crate documents, installed beside the application, their
//     install parameters the addon's when the application has none
type Document struct {
	Addon       string                     `json:"addon"`
	Version     string                     `json:"version"`
	Description string                     `json:"description,omitempty"`
	Metadata    map[string]interface{}     `json:"metadata,omitempty"`
	Application *Application               `json:"application,omitempty"`
	Definitions []json.RawMessage          `json:"definitions,omitempty"`
	Resources   map[string]json.RawMessage `json:"resources,omitempty"`
	Schemas     map[string]string          `json:"schemas,omitempty"`
	Files       map[string]string          `json:"files,omitempty"`
	Crates      []json.RawMessage          `json:"crates,omitempty"`
}

// Application is an addon's CUE package: the packages it imports and its
// fields.
type Application struct {
	Imports []string        `json:"imports,omitempty"`
	Fields  json.RawMessage `json:"fields"`
}

// AddonCUEFileName is an addon document written in CUE: the same fields as
// the SDKs publish, with each crate named by its directory, a crate tree
// holding crate.cue.
const AddonCUEFileName = "addon.cue"

// ReadCUEAddonFS reads an addon tree holding addon.cue: the addon document it
// describes, each crate read from its tree in fsys.
func ReadCUEAddonFS(fsys fs.FS) ([]byte, error) {
	src, err := fs.ReadFile(fsys, AddonCUEFileName)
	if err != nil {
		return nil, err
	}
	v := cuecontext.New().CompileBytes(src, cue.Filename(AddonCUEFileName))
	if err := v.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("read %s: %w", AddonCUEFileName, err)
	}
	var in struct {
		Addon       string   `json:"addon"`
		Version     string   `json:"version"`
		Description string   `json:"description,omitempty"`
		Crates      []string `json:"crates"`
	}
	if err := v.Decode(&in); err != nil {
		return nil, fmt.Errorf("read %s: %w", AddonCUEFileName, err)
	}
	doc := Document{Addon: in.Addon, Version: in.Version, Description: in.Description}
	for _, dir := range in.Crates {
		sub, err := fs.Sub(fsys, dir)
		if err != nil {
			return nil, fmt.Errorf("%s: crate %q: %w", AddonCUEFileName, dir, err)
		}
		raw, err := crate.CUEDocument(sub)
		if err != nil {
			return nil, fmt.Errorf("%s: crate %q: %w", AddonCUEFileName, dir, err)
		}
		doc.Crates = append(doc.Crates, raw)
	}
	return json.Marshal(doc)
}

// WriteDocumentDir writes the addon an addon document describes into dir.
// Every part is read first, so a document that would not install, or would
// write outside dir or one file twice, writes nothing.
func WriteDocumentDir(data []byte, dir string) error {
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("read addon document: %w", err)
	}
	if doc.Addon == "" || doc.Version == "" {
		return fmt.Errorf("addon document: addon and version are required")
	}
	files, err := documentFiles(&doc)
	if err != nil {
		return fmt.Errorf("addon %q: %w", doc.Addon, err)
	}
	for name, bs := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			return err
		}
		if err := os.WriteFile(path, bs, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// documentFiles is every file of the addon doc describes, by its path in
// the addon.
func documentFiles(doc *Document) (map[string][]byte, error) {
	files := map[string][]byte{}
	add := func(path string, bs []byte) error {
		if !filepath.IsLocal(path) {
			return fmt.Errorf("%s is not a path in the addon", path)
		}
		path = filepath.ToSlash(filepath.Clean(path))
		if _, ok := files[path]; ok {
			return fmt.Errorf("%s is written twice", path)
		}
		files[path] = bs
		return nil
	}

	meta, err := documentMetadata(doc)
	if err != nil {
		return nil, err
	}
	if err := add(MetadataFileName, meta); err != nil {
		return nil, err
	}

	params := map[string]v2alpha1.DefinitionParam{}
	for i, raw := range doc.Crates {
		c, err := crate.ReadDocument(raw)
		if err != nil {
			return nil, fmt.Errorf("crate %d: %w", i, err)
		}
		if err := add(filepath.Join(CratesDirName, c.Name, crate.DocumentFileName), raw); err != nil {
			return nil, err
		}
		for _, p := range installParams(c) {
			if prev, ok := params[p.Name]; ok && prev.Type != p.Type {
				return nil, fmt.Errorf("install parameter %q is %s in one crate and %s in another", p.Name, prev.Type, p.Type)
			}
			params[p.Name] = p
		}
	}

	template, parameter := documentTemplate, ""
	if doc.Application != nil {
		if template, parameter, err = applicationCUE(doc.Application); err != nil {
			return nil, fmt.Errorf("application: %w", err)
		}
	}
	switch {
	case parameter != "" && len(params) > 0:
		return nil, fmt.Errorf("its parameters come from its application or its crates' install parameters, not both")
	case parameter == "" && (len(params) > 0 || doc.Application == nil):
		parameter = parameterCUE(params)
	}
	if err := add(AppTemplateCueFileName, []byte(template)); err != nil {
		return nil, err
	}
	if parameter != "" {
		if err := add(GlobalParameterFileName, []byte(parameter)); err != nil {
			return nil, err
		}
	}

	for i, raw := range doc.Definitions {
		obj, err := crate.DefinitionObject(raw)
		if err != nil {
			return nil, fmt.Errorf("definition %d: %w", i, err)
		}
		name, _, _ := unstructured.NestedString(obj, "metadata", "name")
		bs, err := yaml.Marshal(obj)
		if err != nil {
			return nil, err
		}
		if err := add(filepath.Join(DefinitionsDirName, name+".yaml"), bs); err != nil {
			return nil, err
		}
	}
	for _, name := range sortedKeys(doc.Resources) {
		bs, err := yaml.JSONToYAML(doc.Resources[name])
		if err != nil {
			return nil, fmt.Errorf("resource %s: %w", name, err)
		}
		if err := add(filepath.Join(ResourcesDirName, name+".yaml"), bs); err != nil {
			return nil, err
		}
	}
	for _, name := range sortedKeys(doc.Schemas) {
		if err := add(filepath.Join(DefSchemaName, name), []byte(doc.Schemas[name])); err != nil {
			return nil, err
		}
	}
	for _, name := range sortedKeys(doc.Files) {
		if err := add(name, []byte(doc.Files[name])); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// documentMetadata is metadata.yaml: the document's metadata, with its
// name, version and description.
func documentMetadata(doc *Document) ([]byte, error) {
	meta := map[string]interface{}{}
	for k, v := range doc.Metadata {
		meta[k] = v
	}
	for k, v := range map[string]string{"name": doc.Addon, "version": doc.Version, "description": doc.Description} {
		if prev, ok := meta[k]; ok && prev != v {
			return nil, fmt.Errorf("metadata %s is %v, the document's is %q", k, prev, v)
		}
		if v != "" || k != "description" {
			meta[k] = v
		}
	}
	return yaml.Marshal(meta)
}

// applicationCUE is an addon's package as template.cue and parameter.cue,
// each importing only what it reads, since the addon loader refuses an
// unused import.
func applicationCUE(app *Application) (template, parameter string, err error) {
	src, err := structured.FieldsCUE(app.Fields)
	if err != nil {
		return "", "", err
	}
	f, err := parser.ParseFile(AppTemplateCueFileName, src, parser.ParseComments)
	if err != nil {
		return "", "", err
	}
	var params, rest []ast.Decl
	for _, d := range f.Decls {
		if fld, ok := d.(*ast.Field); ok {
			if l, _, _ := ast.LabelName(fld.Label); l == "parameter" {
				params = append(params, d)
				continue
			}
		}
		rest = append(rest, d)
	}
	file := func(decls []ast.Decl) (string, error) {
		body, err := format.Node(&ast.File{Decls: decls})
		if err != nil {
			return "", err
		}
		var imports []string
		for _, path := range app.Imports {
			if regexp.MustCompile(`\b` + regexp.QuoteMeta(pathBase(path)) + `\.`).Match(body) {
				imports = append(imports, strconv.Quote(path))
			}
		}
		head := "package main\n\n"
		if len(imports) > 0 {
			head += "import (\n\t" + strings.Join(imports, "\n\t") + "\n)\n\n"
		}
		return head + string(body), nil
	}
	if template, err = file(rest); err != nil {
		return "", "", err
	}
	if len(params) > 0 {
		if parameter, err = file(params); err != nil {
			return "", "", err
		}
	}
	return template, parameter, nil
}

func pathBase(importPath string) string {
	return importPath[strings.LastIndex(importPath, "/")+1:]
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// documentTemplate is the addon's own Application: its crates are its only
// members, and install as components beside whatever this holds.
const documentTemplate = `package main

output: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
	spec: components: []
}
`

// installParams are a crate's install parameters, from its install component.
func installParams(c *crate.Crate) []v2alpha1.DefinitionParam {
	if c.Install == nil {
		return nil
	}
	for _, obj := range c.Bootstrap {
		d := &v2alpha1.Definition{}
		if runtime.DefaultUnstructuredConverter.FromUnstructured(obj, d) != nil || d.Name != c.Install.Definition {
			continue
		}
		return d.Spec.Params
	}
	return nil
}

// parameterCUE is the addon's parameter.cue: each install parameter with its
// type, default and description.
func parameterCUE(params map[string]v2alpha1.DefinitionParam) string {
	names := make([]string, 0, len(params))
	for n := range params {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString("parameter: {\n")
	for _, n := range names {
		p := params[n]
		if p.Description != "" {
			fmt.Fprintf(&b, "\t// +usage=%s\n", p.Description)
		}
		switch {
		case p.Default != "":
			fmt.Fprintf(&b, "\t%s: *%s | %s\n", n, p.Default, p.Type)
		case p.Required:
			fmt.Fprintf(&b, "\t%s: %s\n", n, p.Type)
		default:
			fmt.Fprintf(&b, "\t%s?: %s\n", n, p.Type)
		}
	}
	b.WriteString("}\n")
	return b.String()
}
