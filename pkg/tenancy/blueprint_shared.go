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
	"fmt"
	"regexp"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
)

// PlaneParameter evaluates a plane's CUE parameter with values, a JSON object, over its defaults.
func PlaneParameter(parameter string, values []byte) (map[string]any, error) {
	return planeParameter(parameter, values)
}

// ParameterNames are the parameters that a plane's CUE parameter declares, whether they have to be given or not.
func ParameterNames(parameter string) ([]string, error) {
	v := cuecontext.New().CompileString("parameter: {\n" + parameter + "\n}")
	if v.Err() != nil {
		return nil, fmt.Errorf("parameter: %w", v.Err())
	}
	fields, err := v.LookupPath(cue.ParsePath("parameter")).Fields(cue.Optional(true))
	if err != nil {
		return nil, fmt.Errorf("parameter: %w", err)
	}
	var out []string
	for fields.Next() {
		out = append(out, fields.Selector().Unquoted())
	}
	return out, nil
}

// planeExpr is what a ClusterPlane may read: what a TenantPlane may, and its sources.
var planeExpr = regexp.MustCompile(`\$\(((?:context|parameter|source)(?:\.[A-Za-z0-9_-]+)+)\)`)

// ResolvePlane is a copy of v, a part of a ClusterPlane, with its $(context.*), $(parameter.*) and $(source.*) looked up in
// vars. A string that is one expression takes the value as it is, one with text around it the value as a string.
func ResolvePlane[T any](v T, vars map[string]any) (T, error) {
	return resolvePlane(planeExpr, v, vars)
}

// beforeSources is planeExpr without its sources.
var beforeSources = regexp.MustCompile(`\$\(((?:context|parameter)(?:\.[A-Za-z0-9_-]+)+)\)`)

// ResolvePlaneBeforeSources is ResolvePlane with every $(source.*) left as it is.
func ResolvePlaneBeforeSources[T any](v T, vars map[string]any) (T, error) {
	return resolvePlane(beforeSources, v, vars)
}

func resolvePlane[T any](re *regexp.Regexp, v T, vars map[string]any) (T, error) {
	var out T
	raw, err := json.Marshal(v)
	if err != nil {
		return out, err
	}
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		return out, err
	}
	resolved, err := resolveExpr(re, tree, vars)
	if err != nil {
		return out, err
	}
	if raw, err = json.Marshal(resolved); err != nil {
		return out, err
	}
	return out, json.Unmarshal(raw, &out)
}

// Expressions are the paths that the $(context.*), $(parameter.*) and $(source.*) in v, a part of a ClusterPlane, read.
func Expressions(v any) ([]string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, m := range planeExpr.FindAllStringSubmatch(string(raw), -1) {
		out = append(out, m[1])
	}
	return out, nil
}
