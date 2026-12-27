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

package crate

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/oam-dev/kubevela/apis/types"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// TreeDocument is a crate tree as a crate document, and the tree's warnings.
// Each definition is written against vela/definition, and each object is as
// the tree parses it, so a hub/ folder is the placement annotation it stamps.
// A definition carries the metadata a definition in CUE does; anything else
// on a YAML one is a warning. A tree holding crate.json or crate.cue is that
// document already.
func TreeDocument(fsys fs.FS) ([]byte, []string, error) {
	if bs, err := fs.ReadFile(fsys, DocumentFileName); err == nil {
		return bs, nil, nil
	}
	if _, err := fs.Stat(fsys, CUEFileName); err == nil {
		bs, err := CUEDocument(fsys)
		return bs, nil, err
	}
	c, err := ParseCrate(fsys)
	if err != nil {
		return nil, nil, err
	}
	if c.DefKit != nil {
		return nil, nil, fmt.Errorf("crate %s is a DefKit crate: its lines are Go packages, which a crate document holds only once compiled", c.Name)
	}
	warnings := c.Warnings
	doc := Document{Crate: c.Name, Version: c.Version, Description: c.Description, Placement: c.Placement, Auxiliary: c.Auxiliary}
	if c.Condition != nil {
		doc.Condition = c.Condition.Source()
	}
	if doc.Parameter, err = parameterSource(fsys, "_crate.cue"); err != nil {
		return nil, nil, err
	}
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "v") {
			continue
		}
		apiVersion, err := readCUEStringField(fsys, path.Join(entry.Name(), "_version.cue"), "apiVersion")
		if err != nil {
			return nil, nil, err
		}
		l := c.Lines[apiVersion]
		line := LineDocument{APIVersion: apiVersion, Placement: l.Placement, Resources: l.Auxiliary}
		if !l.Enabled {
			line.Enabled = &l.Enabled
		}
		if l.Condition != nil {
			line.Condition = l.Condition.Source()
		}
		line.Source = l.Source
		if line.Definitions, err = treeDefinitions(fsys, path.Join(entry.Name(), "definitions"), &warnings); err != nil {
			return nil, nil, fmt.Errorf("line %s: %w", apiVersion, err)
		}
		doc.Lines = append(doc.Lines, line)
	}
	bs, err := json.Marshal(doc)
	return bs, warnings, err
}

// treeDefinitions are the definitions under dir, in the parser's order, each
// written against vela/definition.
func treeDefinitions(fsys fs.FS, dir string, warnings *[]string) ([]json.RawMessage, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		// A line's definitions can come from its module source or its Go
		// package instead.
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	out := make([]json.RawMessage, 0, len(names))
	for _, n := range names {
		data, err := fs.ReadFile(fsys, path.Join(dir, n))
		if err != nil {
			return nil, err
		}
		raw, err := LegacyMember(path.Join(dir, n), data)
		if err != nil {
			return nil, fmt.Errorf("definition %s: %w", n, err)
		}
		out = append(out, raw)
	}
	return out, nil
}

// LegacyMember is a legacy definition file, .cue or .yaml, converted to the
// definition member it is in a document.
func LegacyMember(file string, data []byte) (json.RawMessage, error) {
	src, meta, err := legacySource(file, data)
	if err != nil {
		return nil, err
	}
	var v2 string
	if meta != nil {
		v2, err = structured.FromLegacyObject(src, *meta)
	} else {
		v2, err = structured.FromLegacy(src)
	}
	if err != nil {
		return nil, err
	}
	return json.Marshal(v2)
}

// legacySource is a definition file as legacy CUE: a .cue file as it is, a
// YAML object as CUE writes it, with the object's own metadata beside it.
// templatesKinds are the definition kinds kube-trigger keeps as templates,
// by the type their header is.
var templatesKinds = map[string]string{"TriggerDefinition": "trigger", "ActionDefinition": "action"}

// templatesSource is a TriggerDefinition or ActionDefinition object as legacy
// CUE: its main.cue, and a header of its description and attributes.
func templatesSource(file, typ string, obj map[string]interface{}) (string, *structured.ObjectMeta, error) {
	u := unstructured.Unstructured{Object: obj}
	main, _, _ := unstructured.NestedString(obj, "spec", "templates", "main.cue")
	if main == "" {
		return "", nil, fmt.Errorf("%s has no spec.templates main.cue", file)
	}
	attributes, _, _ := unstructured.NestedMap(obj, "spec", "attributes")
	annotations := u.GetAnnotations()
	description := annotations[types.AnnoDefinitionDescription]
	delete(annotations, types.AnnoDefinitionDescription)
	src, err := structured.TemplatesSource(typ, u.GetName(), description, attributes, main)
	return src, &structured.ObjectMeta{Labels: u.GetLabels(), Annotations: annotations}, err
}

func legacySource(file string, data []byte) (string, *structured.ObjectMeta, error) {
	if strings.HasSuffix(file, ".cue") {
		return string(data), nil, nil
	}
	obj, err := unmarshalYAML(data)
	if err != nil {
		return "", nil, err
	}
	if _, ok := obj["spec"].(map[string]interface{}); !ok {
		return "", nil, fmt.Errorf("%s has no spec", file)
	}
	if typ, ok := templatesKinds[fmt.Sprint(obj["kind"])]; ok {
		return templatesSource(file, typ, obj)
	}
	if schematic, ok, _ := unstructured.NestedMap(obj, "spec", "schematic"); ok {
		if err := structured.CUESchematic(schematic); err != nil {
			return "", nil, err
		}
	}
	def := &definition.Definition{Unstructured: unstructured.Unstructured{Object: obj}}
	meta := &structured.ObjectMeta{Labels: def.GetLabels(), Annotations: def.GetAnnotations()}
	def.SetLabels(nil)
	def.SetAnnotations(nil)
	src, err := def.ToCUEString()
	return src, meta, err
}
