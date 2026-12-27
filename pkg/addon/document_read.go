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
	"path"
	"sort"
	"strings"
	"unicode/utf8"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/literal"
	"cuelang.org/go/cue/parser"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate"
	craterender "github.com/oam-dev/kubevela/pkg/crate/service"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// ReadDocumentDir reads an addon directory as the addon document that
// writes it back: metadata.yaml, the CUE package (template.cue,
// resources/*.cue, parameter.cue) or template.yaml as the application,
// resources/*.yaml, each definition converted to Definitions 2.0, schemas,
// and every other file as written. A definition that does not convert is
// carried as its file, with a warning naming why.
func ReadDocumentDir(fsys fs.FS) ([]byte, []string, error) {
	files := map[string][]byte{}
	if err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		bs, err := fs.ReadFile(fsys, p)
		files[p] = bs
		return err
	}); err != nil {
		return nil, nil, err
	}
	doc := Document{}
	var warnings []string
	var err error
	taken := map[string]bool{}

	meta := map[string]interface{}{}
	if err := yaml.Unmarshal(files[MetadataFileName], &meta); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", MetadataFileName, err)
	}
	taken[MetadataFileName] = true
	doc.Addon, _ = meta["name"].(string)
	doc.Version, _ = meta["version"].(string)
	doc.Description, _ = meta["description"].(string)
	if doc.Addon == "" || doc.Version == "" {
		return nil, nil, fmt.Errorf("%s: name and version are required", MetadataFileName)
	}
	delete(meta, "name")
	delete(meta, "version")
	delete(meta, "description")
	if len(meta) > 0 {
		doc.Metadata = meta
	}

	if doc.Application, err = readApplication(files, taken); err != nil {
		return nil, nil, err
	}
	var crateWarnings []string
	doc.Crates, crateWarnings = readInlineCrates(files, taken)
	warnings = append(warnings, crateWarnings...)
	if isCratesParameter(doc.Application, doc.Crates) {
		doc.Application = nil
		// metadata.cue passing the crates their parameters is written with them.
		if bs, ok := files[MetadataCUEFileName]; ok && string(bs) == crateParametersCUE(crateParameterNames(doc.Crates)) {
			taken[MetadataCUEFileName] = true
		}
	}
	if doc.Components, err = readComponents(files, taken); err != nil {
		return nil, nil, err
	}

	type converted struct {
		file, name string
		member     json.RawMessage
	}
	var defs []converted
	for _, p := range sortedKeys(files) {
		dir, name := path.Split(p)
		switch {
		case taken[p]:
		case dir == ResourcesDirName+"/" && strings.HasSuffix(name, ".yaml"):
			obj, err := yaml.YAMLToJSON(files[p])
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", p, err)
			}
			if doc.Resources == nil {
				doc.Resources = map[string]json.RawMessage{}
			}
			doc.Resources[strings.TrimSuffix(name, ".yaml")] = obj
			taken[p] = true
		case dir == DefSchemaName+"/":
			if doc.Schemas == nil {
				doc.Schemas = map[string]string{}
			}
			doc.Schemas[name] = string(files[p])
			taken[p] = true
		case strings.HasPrefix(p, DefinitionsDirName+"/") && (strings.HasSuffix(p, ".cue") || strings.HasSuffix(p, ".yaml")):
			member, err := definitionFileMember(p, files[p])
			var obj map[string]interface{}
			if err == nil {
				obj, err = crate.DefinitionObject(member)
			}
			if err != nil {
				warnings = append(warnings, fmt.Sprintf("%s stays as written: %s", p, firstLineOf(err.Error())))
				continue
			}
			name, _, _ := unstructured.NestedString(obj, "metadata", "name")
			defs = append(defs, converted{p, name, member})
		}
	}
	// A Definition has one name across every role, where a legacy
	// definition's kind keeps a component and a trait of one name apart.
	byName := map[string][]string{}
	for _, d := range defs {
		byName[d.name] = append(byName[d.name], d.file)
	}
	for _, d := range defs {
		if others := byName[d.name]; len(others) > 1 {
			warnings = append(warnings, fmt.Sprintf("%s stays as written: %s are all named %s, which one Definition name cannot say", d.file, strings.Join(others, ", "), d.name))
			continue
		}
		doc.Definitions = append(doc.Definitions, d.member)
		taken[d.file] = true
	}
	for _, p := range sortedKeys(files) {
		if taken[p] {
			continue
		}
		if utf8.Valid(files[p]) {
			if doc.Files == nil {
				doc.Files = map[string]string{}
			}
			doc.Files[p] = string(files[p])
			continue
		}
		if doc.BinaryFiles == nil {
			doc.BinaryFiles = map[string][]byte{}
		}
		doc.BinaryFiles[p] = files[p]
	}
	bs, err := json.Marshal(doc)
	return bs, warnings, err
}

// readInlineCrates are the crates under crates/, each as its document, in
// name order, marking their files. A crate that does not read stays as
// written, with a warning naming why. crates/_imports.cue, which names
// crates from a registry, is a file of its own.
func readInlineCrates(files map[string][]byte, taken map[string]bool) ([]json.RawMessage, []string) {
	groups := map[string]craterender.MapFS{}
	for p, bs := range files {
		rel, ok := strings.CutPrefix(p, CratesDirName+"/")
		if !ok {
			continue
		}
		name, inner, ok := strings.Cut(rel, "/")
		if !ok {
			continue
		}
		if groups[name] == nil {
			groups[name] = craterender.MapFS{}
		}
		groups[name][inner] = bs
	}
	var crates []json.RawMessage
	var warnings []string
	for _, name := range sortedKeys(groups) {
		doc, _, err := crate.TreeDocument(groups[name])
		if err == nil {
			_, err = crate.ReadDocument(doc)
		}
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s/%s stays as written: %s", CratesDirName, name, firstLineOf(err.Error())))
			continue
		}
		crates = append(crates, doc)
		for inner := range groups[name] {
			taken[CratesDirName+"/"+name+"/"+inner] = true
		}
	}
	return crates, warnings
}

// isCratesParameter is whether app is what an addon with these crates and
// no application of its own is written with: the empty Application and its
// crates' install parameters.
func isCratesParameter(app *Application, crates []json.RawMessage) bool {
	if app == nil || app.YAML || len(crates) == 0 {
		return false
	}
	template, parameter, err := applicationCUE(app)
	if err != nil || template != documentTemplate {
		return false
	}
	params := map[string]v2alpha1.DefinitionParam{}
	for _, raw := range crates {
		c, err := crate.ReadDocument(raw)
		if err != nil {
			return false
		}
		for _, p := range installParams(c) {
			params[p.Name] = p
		}
	}
	return len(params) > 0 && strings.TrimPrefix(parameter, "package main\n\n") == parameterCUE(params)
}

// definitionFileMember is a definitions/ file as the member it is in a
// document: a Definition, as an addon written from a document holds it, is
// its CUE as written; any other file is a legacy definition, converted.
func definitionFileMember(file string, data []byte) (json.RawMessage, error) {
	if strings.HasSuffix(file, ".yaml") {
		var meta metav1.TypeMeta
		if err := yaml.Unmarshal(data, &meta); err == nil && meta.Kind == v2alpha1.DefinitionKind && meta.APIVersion == v2alpha1.SchemeGroupVersion.String() {
			d := &v2alpha1.Definition{}
			if err := yaml.Unmarshal(data, d); err != nil {
				return nil, err
			}
			src, err := structured.Join(&d.Spec)
			if err != nil {
				return nil, err
			}
			return json.Marshal(src)
		}
	}
	return crate.LegacyMember(file, data)
}

// readApplication is the addon's CUE package as one set of fields, marking
// the files it reads: template.cue with each resources/*.cue in package
// main, or template.yaml's output, and parameter.cue.
func readApplication(files map[string][]byte, taken map[string]bool) (*Application, error) {
	var sources []source
	yamlTemplate := false
	if bs, ok := files[AppTemplateCueFileName]; ok {
		sources = append(sources, source{AppTemplateCueFileName, bs})
		for _, p := range resourceCUE(files) {
			if main, err := inPackageMain(p, files[p]); err != nil {
				return nil, err
			} else if main {
				sources = append(sources, source{p, files[p]})
			}
		}
	} else if bs, ok := files[TemplateFileName]; ok {
		obj, err := yaml.YAMLToJSON(bs)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", TemplateFileName, err)
		}
		sources = append(sources, source{TemplateFileName, append([]byte("output: "), obj...)})
		yamlTemplate = true
	}
	if bs, ok := files[GlobalParameterFileName]; ok {
		sources = append(sources, source{GlobalParameterFileName, bs})
	}
	if len(sources) == 0 {
		return nil, nil
	}
	app, err := readPackage(sources, taken)
	if err != nil {
		return nil, err
	}
	app.YAML = yamlTemplate
	return app, nil
}

// readComponents is each resources/*.cue outside package main, a component
// template the loader renders on its own.
func readComponents(files map[string][]byte, taken map[string]bool) (map[string]*Application, error) {
	out := map[string]*Application{}
	for _, p := range resourceCUE(files) {
		if main, err := inPackageMain(p, files[p]); err != nil || main {
			if err != nil {
				return nil, err
			}
			continue
		}
		app, err := readPackage([]source{{p, files[p]}}, taken)
		if err != nil {
			return nil, err
		}
		out[strings.TrimSuffix(path.Base(p), ".cue")] = app
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

type source struct {
	name string
	src  []byte
}

func resourceCUE(files map[string][]byte) []string {
	var out []string
	for _, p := range sortedKeys(files) {
		if dir, name := path.Split(p); dir == ResourcesDirName+"/" && strings.HasSuffix(name, ".cue") {
			out = append(out, p)
		}
	}
	return out
}

func inPackageMain(name string, src []byte) (bool, error) {
	f, err := parser.ParseFile(name, src, parser.PackageClauseOnly)
	if err != nil {
		return false, err
	}
	return f.PackageName() == defaultCuePackageHeader, nil
}

// readPackage is sources, one CUE package, as its imports and fields.
func readPackage(sources []source, taken map[string]bool) (*Application, error) {
	imports := map[string]bool{}
	var decls []ast.Decl
	for _, s := range sources {
		f, err := parser.ParseFile(s.name, s.src, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.Package:
			case *ast.ImportDecl:
				for _, spec := range x.Specs {
					p, err := literal.Unquote(spec.Path.Value)
					if err != nil {
						return nil, fmt.Errorf("%s: %w", s.name, err)
					}
					imports[p] = true
				}
			default:
				decls = append(decls, d)
			}
		}
		taken[s.name] = true
	}
	src, err := format.Node(&ast.File{Decls: decls})
	if err != nil {
		return nil, err
	}
	fields, _, err := structured.CUEFields(string(src))
	if err != nil {
		return nil, err
	}
	app := &Application{Fields: fields}
	for p := range imports {
		app.Imports = append(app.Imports, p)
	}
	sort.Strings(app.Imports)
	return app, nil
}

func firstLineOf(s string) string {
	first, _, _ := strings.Cut(s, "\n")
	return first
}

// crateParameterNames are each crate's install parameter names, by crate.
func crateParameterNames(crates []json.RawMessage) map[string][]string {
	out := map[string][]string{}
	for _, raw := range crates {
		c, err := crate.ReadDocument(raw)
		if err != nil {
			continue
		}
		for _, p := range installParams(c) {
			out[c.Name] = append(out[c.Name], p.Name)
		}
	}
	return out
}
