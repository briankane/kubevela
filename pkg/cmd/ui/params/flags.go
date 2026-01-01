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
package params

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
	"helm.sh/helm/v3/pkg/strvals"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

// Flags are how every command takes parameters without asking.
type Flags struct {
	Files []string
	Sets  []string
}

// AddTo adds --set and --values.
func (f *Flags) AddTo(fs *pflag.FlagSet) {
	fs.StringArrayVar(&f.Sets, "set", nil, "a parameter as name=value, may be repeated; names may be nested, as in resources.cpu=1")
	fs.StringArrayVar(&f.Files, "values", nil, "a YAML file of parameters, or - for stdin; may be repeated, --set goes over them")
}

// Read gives the values of the files, each over the one before, then those of --set. s says what kind each --set value is,
// so a string parameter keeps 1.10 and 07 as they are written.
func (f *Flags) Read(s schema.UISchema, stdin io.Reader) (form.Values, error) {
	values := form.Values{}
	for _, name := range f.Files {
		b, err := read(name, stdin)
		if err != nil {
			return nil, err
		}
		j, err := yaml.YAMLToJSON(b)
		if err != nil {
			return nil, ui.Usagef("%s is not YAML: %w", name, err)
		}
		v, err := decode(j)
		if err != nil {
			return nil, ui.Usagef("%s: %w", name, err)
		}
		switch t := v.(type) {
		case nil:
		case map[string]any:
			merge(values, t)
		default:
			return nil, ui.Usagef("%s must be a map of parameters", name)
		}
	}
	before := clone(values)
	for _, set := range f.Sets {
		if !strings.Contains(set, "=") {
			// What was typed can be a password, so it is not repeated.
			return nil, ui.Usagef("--set takes name=value")
		}
		if err := strvals.ParseIntoString(set, values); err != nil {
			name, _, _ := strings.Cut(set, "=")
			return nil, ui.Usagef("--set %s: %w", name, err)
		}
	}
	if err := typed(s, before, values, ""); err != nil {
		return nil, err
	}
	return values, nil
}

func read(name string, stdin io.Reader) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(stdin)
	}
	return os.ReadFile(filepath.Clean(name))
}

// typed gives each value --set changed the kind its parameter has.
func typed(s schema.UISchema, before, values form.Values, path string) error {
	for key, v := range values {
		if reflect.DeepEqual(before[key], v) {
			continue
		}
		var p *schema.UIParameter
		for _, of := range s {
			if of.JSONKey == key {
				p = of
			}
		}
		out, err := typedValue(p, before[key], v, path+key)
		if err != nil {
			return err
		}
		values[key] = out
	}
	return nil
}

func typedValue(p *schema.UIParameter, before, v any, name string) (any, error) {
	if reflect.DeepEqual(before, v) {
		return v, nil
	}
	switch t := v.(type) {
	case map[string]any:
		was, _ := before.(map[string]any)
		if p != nil && p.UIType != "StructMap" && len(p.SubParameters) > 0 {
			return t, typed(p.SubParameters, was, t, name+".")
		}
		for key, item := range t {
			out, err := typedValue(each(p), was[key], item, name+"."+key)
			if err != nil {
				return nil, err
			}
			t[key] = out
		}
		return t, nil
	case []any:
		if len(t) == 1 && t[0] == "" {
			// Helm reads name={} as a list of one empty string.
			return []any{}, nil
		}
		was, _ := before.([]any)
		for i, item := range t {
			var had any
			if i < len(was) {
				had = was[i]
			}
			out, err := typedValue(each(p), had, item, fmt.Sprintf("%s[%d]", name, i))
			if err != nil {
				return nil, err
			}
			t[i] = out
		}
		return t, nil
	case string:
		if p == nil {
			return guess(t), nil
		}
		if t == "" || expression(p, t) {
			return t, nil
		}
		kind, items := kindOf(p)
		out, err := ui.Field{Name: name, Kind: kind, Items: items}.Parse(t)
		if err != nil {
			return nil, ui.Usagef("%w", err)
		}
		return out, nil
	}
	return v, nil
}

// each is the parameter one item of p is, nil when its kind is not known.
func each(p *schema.UIParameter) *schema.UIParameter {
	switch {
	case p == nil:
		return nil
	case p.UIType == "Structs" || p.UIType == "StructMap":
		return &schema.UIParameter{UIType: "Group", SubParameters: p.SubParameters}
	case p.AdditionalParameter != nil:
		return p.AdditionalParameter
	case p.UIType == "Strings" || p.UIType == "PolicySelect":
		return &schema.UIParameter{UIType: "Input"}
	case p.UIType == "Numbers":
		return &schema.UIParameter{UIType: "Number"}
	}
	return nil
}

// guess reads a value nothing describes as Helm's --set does.
func guess(s string) any {
	switch s {
	case "true":
		return true
	case "false":
		return false
	case "null":
		return nil
	}
	if s == "0" || !strings.HasPrefix(s, "0") {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return n
		}
	}
	return s
}
