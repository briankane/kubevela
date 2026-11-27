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

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate"
)

// Document is an addon as the SDKs publish it: its metadata and the crates
// it installs, each a crate document. Its parameters are the crates'
// install parameters, and an install's values are its args.
type Document struct {
	Addon       string            `json:"addon"`
	Version     string            `json:"version"`
	Description string            `json:"description,omitempty"`
	Crates      []json.RawMessage `json:"crates"`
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

// WriteDocumentDir writes the addon an addon document describes into dir:
// metadata.yaml, parameter.cue from the crates' install parameters, a
// template.cue whose Application holds nothing of its own, and each crate as
// crates/<name>/crate.json. Every crate is read first, so a
// document that would not install writes nothing.
func WriteDocumentDir(data []byte, dir string) error {
	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("read addon document: %w", err)
	}
	if doc.Addon == "" || doc.Version == "" {
		return fmt.Errorf("addon document: addon and version are required")
	}
	files := map[string][]byte{}
	params := map[string]v2alpha1.DefinitionParam{}
	for i, raw := range doc.Crates {
		c, err := crate.ReadDocument(raw)
		if err != nil {
			return fmt.Errorf("addon %q: crate %d: %w", doc.Addon, i, err)
		}
		files[filepath.Join(CratesDirName, c.Name, crate.DocumentFileName)] = raw
		for _, p := range installParams(c) {
			if prev, ok := params[p.Name]; ok && prev.Type != p.Type {
				return fmt.Errorf("addon %q: install parameter %q is %s in one crate and %s in another", doc.Addon, p.Name, prev.Type, p.Type)
			}
			params[p.Name] = p
		}
	}
	meta, err := yaml.Marshal(map[string]interface{}{"name": doc.Addon, "version": doc.Version, "description": doc.Description})
	if err != nil {
		return err
	}
	files[MetadataFileName] = meta
	files[GlobalParameterFileName] = []byte(parameterCUE(params))
	files[AppTemplateCueFileName] = []byte(documentTemplate)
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
