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

package sdk

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
)

// Crate is a crate as it is published: its install parameters and its API
// lines, each holding definitions, packages and resources. Every member is
// a document of its own; Publish is the crate document vela crate publish
// reads. Placement is where its objects install by default, hub or runtime.
type Crate struct {
	Name, Version, Description, Placement string

	install   json.RawMessage
	auxiliary []any
	lines     []*Line
	errs      []error
}

// Line is one API line of a crate.
type Line struct {
	apiVersion  string
	placement   string
	enabled     *bool
	when        json.RawMessage
	packages    []cratePackage
	definitions []json.RawMessage
	resources   []any
	crate       *Crate
}

type cratePackage struct {
	Name      string            `json:"name"`
	Templates map[string]string `json:"templates"`
}

// Install sets the crate's install parameters: a component whose params are
// what an install sets and whose outputs are the objects built from them.
// It takes a component's Publish result as it is.
func (c *Crate) Install(doc []byte, err error) *Crate {
	c.install = c.keep("install", doc, err)
	return c
}

// Resource adds a crate-wide object. A resource is data: one built from
// install parameters belongs in Install.
func (c *Crate) Resource(obj any) *Crate {
	if r, err := resource(obj); err != nil {
		c.errs = append(c.errs, err)
	} else {
		c.auxiliary = append(c.auxiliary, r)
	}
	return c
}

// Line is the crate's API line apiVersion, added the first time it is named.
func (c *Crate) Line(apiVersion string) *Line {
	for _, l := range c.lines {
		if l.apiVersion == apiVersion {
			return l
		}
	}
	l := &Line{apiVersion: apiVersion, crate: c}
	c.lines = append(c.lines, l)
	return l
}

// Definition adds a component, trait, policy or workflow step: its Publish
// result as it is.
func (l *Line) Definition(doc []byte, err error) *Line {
	if d := l.crate.keep(l.apiVersion+": definition", doc, err); d != nil {
		l.definitions = append(l.definitions, d)
	}
	return l
}

// Package adds a CueX package: its CUE files by name. Members import it as
// <crate>/<apiVersion>/<name>.
func (l *Line) Package(name string, templates map[string]string) *Line {
	l.packages = append(l.packages, cratePackage{name, templates})
	return l
}

// Placement is where the line's objects install by default, hub or runtime.
func (l *Line) Placement(p string) *Line {
	l.placement = p
	return l
}

// Enabled is the author's switch for the line: a line not enabled is left
// out of every install.
func (l *Line) Enabled(on bool) *Line {
	l.enabled = &on
	return l
}

// Resource adds an object the line installs before its definitions.
func (l *Line) Resource(obj any) *Line {
	if r, err := resource(obj); err != nil {
		l.crate.errs = append(l.crate.errs, fmt.Errorf("%s: %w", l.apiVersion, err))
	} else {
		l.resources = append(l.resources, r)
	}
	return l
}

// EnabledWhen installs the line while a source's output holds enabled: true,
// read live. Once it stops holding, an installed line stays, deprecated.
func (l *Line) EnabledWhen(doc []byte, err error) *Line {
	l.when = l.crate.keep(l.apiVersion+": when", doc, err)
	return l
}

func (c *Crate) keep(what string, doc []byte, err error) json.RawMessage {
	if err != nil {
		c.errs = append(c.errs, fmt.Errorf("%s: %w", what, err))
		return nil
	}
	return doc
}

// resource is an object as data, its fields in the order written: a value
// holding an expression is refused.
func resource(obj any) (any, error) {
	v := publish(reflect.ValueOf(obj))
	bs, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var plain any
	if err := json.Unmarshal(bs, &plain); err != nil {
		return nil, err
	}
	if hasExpr(plain) {
		return nil, fmt.Errorf("a resource is data; one built from install parameters belongs in Install")
	}
	return json.RawMessage(bs), nil
}

func hasExpr(v any) bool {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			if len(k) > 0 && k[0] == '$' || hasExpr(e) {
				return true
			}
		}
	case []any:
		for _, e := range x {
			if hasExpr(e) {
				return true
			}
		}
	}
	return false
}

// Document is the crate document.
func (c *Crate) Document() (map[string]any, error) {
	if len(c.errs) > 0 {
		return nil, errors.Join(c.errs...)
	}
	lines := make([]any, 0, len(c.lines))
	for _, l := range c.lines {
		line := map[string]any{"apiVersion": l.apiVersion, "definitions": l.definitions}
		if l.placement != "" {
			line["placement"] = l.placement
		}
		if l.enabled != nil {
			line["enabled"] = *l.enabled
		}
		if l.when != nil {
			line["when"] = l.when
		}
		if len(l.packages) > 0 {
			line["packages"] = l.packages
		}
		if len(l.resources) > 0 {
			line["resources"] = l.resources
		}
		lines = append(lines, line)
	}
	doc := map[string]any{"crate": c.Name, "version": c.Version, "lines": lines}
	if c.Description != "" {
		doc["description"] = c.Description
	}
	if c.Placement != "" {
		doc["placement"] = c.Placement
	}
	if c.install != nil {
		doc["install"] = c.install
	}
	if len(c.auxiliary) > 0 {
		doc["auxiliary"] = c.auxiliary
	}
	return doc, nil
}

// Publish is the crate document as JSON.
func (c *Crate) Publish() ([]byte, error) {
	doc, err := c.Document()
	if err != nil {
		return nil, err
	}
	return json.Marshal(doc)
}

// Addon is an addon: its metadata, its CUE package, and the definitions,
// objects and files it installs, and any crates, whose install parameters
// are its args where it has no package of its own. vela crate addon writes
// it as an addon directory.
type Addon struct {
	Name, Version, Description string
	Crates                     []*Crate

	metadata    any
	application map[string]any
	components  map[string]any
	definitions []json.RawMessage
	resources   map[string]json.RawMessage
	schemas     map[string]string
	files       map[string]string
	binaries    map[string]string
	errs        []error
}

// Metadata sets metadata.yaml's keys other than name, version and
// description, as data.
func (a *Addon) Metadata(obj any) *Addon {
	if m, err := resource(obj); err != nil {
		a.errs = append(a.errs, fmt.Errorf("metadata: %w", err))
	} else {
		a.metadata = m
	}
	return a
}

// Application sets the addon's CUE package, imports and fields: parameter,
// output, and what they read.
func (a *Addon) Application(imports []string, fields any) *Addon {
	a.application = addonPackage(imports, fields)
	return a
}

// YAMLApplication is Application for an addon whose output, concrete, is
// written as template.yaml.
func (a *Addon) YAMLApplication(imports []string, fields any) *Addon {
	a.application = addonPackage(imports, fields)
	a.application["yaml"] = true
	return a
}

// Component adds a component template the addon renders on its own,
// resources/<name>.cue.
func (a *Addon) Component(name string, imports []string, fields any) *Addon {
	if a.components == nil {
		a.components = map[string]any{}
	}
	a.components[name] = addonPackage(imports, fields)
	return a
}

// Definition adds a definition the addon installs, as its define result.
func (a *Addon) Definition(doc []byte, err error) *Addon {
	if err != nil {
		a.errs = append(a.errs, fmt.Errorf("definition: %w", err))
		return a
	}
	a.definitions = append(a.definitions, doc)
	return a
}

// Resource adds an object, resources/<name>.yaml. A resource is data.
func (a *Addon) Resource(name string, obj any) *Addon {
	r, err := resource(obj)
	if err != nil {
		a.errs = append(a.errs, fmt.Errorf("resource %s: %w", name, err))
		return a
	}
	if a.resources == nil {
		a.resources = map[string]json.RawMessage{}
	}
	a.resources[name] = r.(json.RawMessage)
	return a
}

// Schema adds a UI schema by its file name, schemas/<file>.
func (a *Addon) Schema(file, text string) *Addon {
	if a.schemas == nil {
		a.schemas = map[string]string{}
	}
	a.schemas[file] = text
	return a
}

// File adds any other file by its path in the addon, as written.
func (a *Addon) File(path, text string) *Addon {
	if a.files == nil {
		a.files = map[string]string{}
	}
	a.files[path] = text
	return a
}

// BinaryFile adds a file that is not text, by its path, as base64.
func (a *Addon) BinaryFile(path, base64 string) *Addon {
	if a.binaries == nil {
		a.binaries = map[string]string{}
	}
	a.binaries[path] = base64
	return a
}

func addonPackage(imports []string, fields any) map[string]any {
	p := map[string]any{"fields": publish(reflect.ValueOf(fields))}
	if len(imports) > 0 {
		p["imports"] = imports
	}
	return p
}

// Publish is the addon document as JSON.
func (a Addon) Publish() ([]byte, error) {
	if err := errors.Join(a.errs...); err != nil {
		return nil, err
	}
	crates := make([]any, 0, len(a.Crates))
	for _, c := range a.Crates {
		doc, err := c.Document()
		if err != nil {
			return nil, fmt.Errorf("crate %s: %w", c.Name, err)
		}
		crates = append(crates, doc)
	}
	doc := Obj{{"addon", a.Name}, {"version", a.Version}, {"description", a.Description}}
	for _, kv := range []KV{
		{"metadata", a.metadata}, {"application", addonObj(a.application)}, {"components", sortedObj(a.components)},
		{"definitions", a.definitions}, {"resources", sortedObj(a.resources)}, {"schemas", sortedObj(a.schemas)},
		{"files", sortedObj(a.files)}, {"binaryFiles", sortedObj(a.binaries)},
	} {
		if v := reflect.ValueOf(kv[1]); kv[1] != nil && !(v.Kind() == reflect.Slice && v.Len() == 0) {
			doc = append(doc, kv)
		}
	}
	doc = append(doc, KV{"crates", crates})
	return json.Marshal(doc)
}

// addonObj is a package as the document writes it: imports, fields, yaml.
func addonObj(p map[string]any) any {
	if p == nil {
		return nil
	}
	o := Obj{}
	for _, k := range []string{"imports", "fields", "yaml"} {
		if v, ok := p[k]; ok {
			o = append(o, KV{k, v})
		}
	}
	return o
}

// sortedObj is m with its keys in order, or nil where it is empty.
func sortedObj[V any](m map[string]V) any {
	if len(m) == 0 {
		return nil
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	o := make(Obj, 0, len(keys))
	for _, k := range keys {
		var v any = m[k]
		if p, ok := v.(map[string]any); ok {
			v = addonObj(p)
		}
		o = append(o, KV{k, v})
	}
	return o
}
