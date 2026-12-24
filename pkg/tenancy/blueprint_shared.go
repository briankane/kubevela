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

package tenancy

import (
	"encoding/json"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
)

// PlaneParameter evaluates a plane's CUE parameter with values, a JSON object, over its defaults.
func PlaneParameter(parameter string, values []byte) (map[string]any, error) {
	return planeParameter(parameter, values)
}

// ResolveComponents is a copy of components with their $(context.*) and $(parameter.*) looked up in vars. A string that is
// one expression takes the value as it is, one with text around it the value as a string.
func ResolveComponents(components []common.ApplicationComponent, vars map[string]any) ([]common.ApplicationComponent, error) {
	raw, err := json.Marshal(components)
	if err != nil {
		return nil, err
	}
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return nil, err
	}
	resolved, err := resolve(tree, vars)
	if err != nil {
		return nil, err
	}
	if raw, err = json.Marshal(resolved); err != nil {
		return nil, err
	}
	var out []common.ApplicationComponent
	return out, json.Unmarshal(raw, &out)
}

// Expressions are the paths that the $(context.*) and $(parameter.*) in v read.
func Expressions(v any) ([]string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range expr.FindAllStringSubmatch(string(raw), -1) {
		out = append(out, m[1])
	}
	return out, nil
}
