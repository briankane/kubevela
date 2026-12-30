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

package fleet

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

const (
	changeAdded   = "added"
	changeRemoved = "removed"
	changeChanged = "changed"
	changeMoved   = "moved"

	sectionDetails    = "details"
	sectionParameters = "parameters"
	sectionPolicies   = "policies"
	sectionWorkflow   = "workflow"

	// shortValue is the longest text that is shown of a value that changed.
	shortValue = 60
)

// sections are what the changes to a plane or a blueprint are told by, in this order.
var sections = []string{"planes", "requires", "components", "sources", sectionPolicies, sectionWorkflow, "triggers", "operations", sectionParameters, "outputs", sectionDetails}

// SpecChange is a component, a source or another part of a plane or a blueprint that was added, removed or changed.
type SpecChange struct {
	// Section is the field of the spec that it is in, or details for what is about the whole.
	Section string `json:"section"`
	Name    string `json:"name,omitempty"`
	// Kind is added, removed, changed or, for steps in another order, moved.
	Kind string `json:"kind"`
	// Fields are what differs in one that is changed.
	Fields []FieldChange `json:"fields,omitempty"`
}

// FieldChange is a field that differs. From and To are left out where they are not a short value, or may not be shown.
type FieldChange struct {
	Path string `json:"path"`
	Kind string `json:"kind"`
	From any    `json:"from,omitempty"`
	To   any    `json:"to,omitempty"`
}

// SpecChanges is what differs between two versions of a plane or a blueprint, or two states of a pool or shared infrastructure. values is whether to say what each is set to.
func SpecChanges(was, is any, values bool) []SpecChange {
	var out []SpecChange
	from, to := specSections(was), specSections(is)
	for _, section := range sections {
		a, b := from[section], to[section]
		var same []string
		for _, name := range b.names {
			old, ok := a.items[name]
			if !ok {
				out = append(out, SpecChange{Section: section, Name: name, Kind: changeAdded})
				continue
			}
			same = append(same, name)
			if fields := fieldChanges(nil, old, b.items[name], values, section == sectionPolicies); len(fields) > 0 {
				out = append(out, SpecChange{Section: section, Name: name, Kind: changeChanged, Fields: fields})
			}
		}
		var before []string
		for _, name := range a.names {
			if _, ok := b.items[name]; !ok {
				out = append(out, SpecChange{Section: section, Name: name, Kind: changeRemoved})
				continue
			}
			before = append(before, name)
		}
		if section == sectionWorkflow && !slices.Equal(before, same) {
			out = append(out, SpecChange{Section: section, Kind: changeMoved})
		}
	}
	return out
}

// specItems is the parts of a section by name, in the order they are written.
type specItems struct {
	names []string
	items map[string]any
}

func (i *specItems) add(name string, v any) {
	if i.items == nil {
		i.items = map[string]any{}
	}
	if _, ok := i.items[name]; !ok {
		i.names = append(i.names, name)
	}
	i.items[name] = v
}

func specSections(spec any) map[string]*specItems {
	raw, _ := json.Marshal(spec)
	fields, _ := decoded(raw).(map[string]any)
	if _, shared := spec.(v1beta1.SharedInfrastructureSpec); shared {
		// Its parts are told as those of any other plane.
		plane, _ := fields["plane"].(map[string]any)
		delete(fields, "plane")
		maps.Copy(fields, plane)
	}
	out := map[string]*specItems{}
	in := func(section string) *specItems {
		if out[section] == nil {
			out[section] = &specItems{}
		}
		return out[section]
	}
	for _, section := range sections {
		in(section)
	}
	named := func(section string, list any) {
		all, _ := list.([]any)
		for i, v := range all {
			name := nameOf(v)
			if name == "" {
				name = strconv.Itoa(i + 1)
			}
			in(section).add(name, v)
		}
	}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		switch v := fields[key].(type) {
		case nil:
		case []any:
			named(key, v)
		case map[string]any:
			if key != sectionWorkflow {
				in(sectionDetails).add(key, map[string]any{key: v})
				continue
			}
			named(sectionWorkflow, v["steps"])
			for _, k := range slices.Sorted(maps.Keys(v)) {
				if k != "steps" {
					in(sectionDetails).add(k, map[string]any{k: v[k]})
				}
			}
		case string:
			if key != "parameter" {
				in(sectionDetails).add(key, map[string]any{key: v})
				continue
			}
			params, plain := PlaneParameters(v)
			if !plain {
				in(sectionParameters).add("", map[string]any{"cue": v})
			}
			for _, p := range params {
				if plain {
					raw, _ := json.Marshal(p)
					in(sectionParameters).add(p.Name, decoded(raw))
				}
			}
		default:
			in(sectionDetails).add(key, map[string]any{key: v})
		}
	}
	return out
}

// nameOf is what tells v from the others of its list. A trait has a type and no name.
func nameOf(v any) string {
	m, _ := v.(map[string]any)
	if name, _ := m["name"].(string); name != "" {
		return name
	}
	if typ, _ := m["type"].(string); typ != "" {
		return unpinned(typ)
	}
	// What a pool runs is told by when it runs, and what.
	when, _ := m["when"].(string)
	if template, _ := m["template"].(string); when != "" && template != "" {
		return when + "/" + template
	}
	// A Kubernetes object has its name in its metadata.
	kind, _ := m["kind"].(string)
	meta, _ := m["metadata"].(map[string]any)
	if name, _ := meta["name"].(string); kind != "" && name != "" {
		return kind + "/" + name
	}
	return ""
}

// inNames is a list as an object, where each of it has a name of its own.
func inNames(v any) (map[string]any, bool) {
	if m, ok := v.(map[string]any); ok {
		return m, true
	}
	list, ok := v.([]any)
	if !ok || len(list) == 0 {
		return nil, false
	}
	out := map[string]any{}
	for _, x := range list {
		name := nameOf(x)
		if _, twice := out[name]; name == "" || twice {
			return nil, false
		}
		out[name] = x
	}
	return out, true
}

// openFields are those whose value is never a password, so that it can be shown to anybody.
var openFields = map[string]bool{"type": true, "ref.revision": true, "ref.name": true, "version": true, "autoUpdate": true, "use": true, "blueprint": true,
	"stage": true, "serviceAccountName": true, "timeout": true, "inPlace.from": true, "requirements.kubernetes.minVersion": true}

func fieldChanges(path []string, was, is any, values, override bool) []FieldChange {
	if reflect.DeepEqual(was, is) {
		return nil
	}
	a, okA := inNames(was)
	b, okB := inNames(is)
	at := strings.Join(path, ".")
	show := func(v any) any {
		if !values && !openFields[at] {
			return nil
		}
		switch v := v.(type) {
		case string:
			if len(v) > shortValue || strings.Contains(v, "\n") {
				return nil
			}
			return v
		case bool, float64:
			return v
		case []any, map[string]any:
			if raw, err := json.Marshal(v); err == nil && len(raw) <= shortValue {
				return string(raw)
			}
		}
		return nil
	}
	if len(path) == 0 || okA && okB {
		var out []FieldChange
		keys := map[string]bool{}
		for k := range a {
			keys[k] = true
		}
		for k := range b {
			keys[k] = true
		}
		for _, k := range slices.Sorted(maps.Keys(keys)) {
			out = append(out, fieldChanges(append(slices.Clone(path), k), a[k], b[k], values, override)...)
		}
		return out
	}
	if from, to, ok := inPlaces(was, is); ok {
		var out []FieldChange
		for i := range max(len(from), len(to)) {
			var a, b any
			if i < len(from) {
				a = from[i]
			}
			if i < len(to) {
				b = to[i]
			}
			out = append(out, fieldChanges(append(slices.Clone(path), strconv.Itoa(i)), a, b, values, override)...)
		}
		return out
	}
	from, _ := was.(string)
	to, _ := is.(string)
	// Publishing puts the version on a type that was written without one.
	if path[len(path)-1] == "type" && to != "" && !strings.Contains(to, "@") && unpinned(from) == to && (override || !slices.Contains(path, "properties")) {
		return nil
	}
	change := FieldChange{Path: at, Kind: changeChanged, From: show(was), To: show(is)}
	// A list that is gone, or that is new, is said for each it has.
	switch {
	case was == nil && okB && isList(is):
		return eachOf(path, b, changeAdded)
	case is == nil && okA && isList(was):
		return eachOf(path, a, changeRemoved)
	case was == nil:
		change.Kind = changeAdded
	case is == nil:
		change.Kind = changeRemoved
	}
	return []FieldChange{change}
}

// inPlaces is two lists of objects, to compare one by one where they have no names. A list of plain values is a value itself.
func inPlaces(was, is any) (from, to []any, ok bool) {
	from, okA := was.([]any)
	to, okB := is.([]any)
	return from, to, okA && okB && slices.ContainsFunc(slices.Concat(from, to), func(v any) bool {
		_, object := v.(map[string]any)
		return object
	})
}

func isList(v any) bool { _, ok := v.([]any); return ok }

func eachOf(path []string, all map[string]any, kind string) []FieldChange {
	var out []FieldChange
	for _, k := range slices.Sorted(maps.Keys(all)) {
		out = append(out, FieldChange{Path: strings.Join(append(slices.Clone(path), k), "."), Kind: kind})
	}
	return out
}

func decoded(raw []byte) any {
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return nil
	}
	return v
}

// unpinned is typ without the version that publishing pinned it to.
func unpinned(typ string) string {
	name, _, _ := strings.Cut(typ, "@")
	return name
}
