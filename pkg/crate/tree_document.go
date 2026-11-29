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
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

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
	warnings := c.Warnings
	doc := Document{Crate: c.Name, Version: c.Version, Description: c.Description, Placement: c.Placement, Auxiliary: c.Auxiliary}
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
		src, err := legacySource(path.Join(dir, n), data, warnings)
		if err != nil {
			return nil, fmt.Errorf("definition %s: %w", n, err)
		}
		v2, err := structured.FromLegacy(src)
		if err != nil {
			return nil, fmt.Errorf("definition %s: %w", n, err)
		}
		raw, err := json.Marshal(v2)
		if err != nil {
			return nil, err
		}
		out = append(out, raw)
	}
	return out, nil
}

// legacySource is a definition file as legacy CUE: a .cue file as it is, a
// YAML object as CUE writes it.
func legacySource(file string, data []byte, warnings *[]string) (string, error) {
	if strings.HasSuffix(file, ".cue") {
		return string(data), nil
	}
	obj, err := unmarshalYAML(data)
	if err != nil {
		return "", err
	}
	def := &definition.Definition{Unstructured: unstructured.Unstructured{Object: obj}}
	carried := func(what string, kv map[string]string) map[string]string {
		out := map[string]string{}
		for _, k := range sortedKeys(kv) {
			switch {
			case k == definition.DescriptionKey || k == definition.AliasKey || strings.HasPrefix(k, definition.UserPrefix):
				out[k] = kv[k]
			case strings.Contains(k, "oam.dev"):
				// The legacy header holds a key naming oam.dev as it is, and
				// ToCUEString writes a user key into it without its prefix.
				out[definition.UserPrefix+k] = kv[k]
			default:
				*warnings = append(*warnings, fmt.Sprintf("%s: %s %s is not carried: a definition carries its description, alias, %s keys and keys naming oam.dev", file, what, k, definition.UserPrefix))
			}
		}
		return out
	}
	def.SetAnnotations(carried("annotation", def.GetAnnotations()))
	def.SetLabels(carried("label", def.GetLabels()))
	return def.ToCUEString()
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
