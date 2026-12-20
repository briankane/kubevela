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
	"fmt"
	"github.com/kubevela/pkg/cue/cuex/externalserver"
	"reflect"
	"sort"
)

// The builders a crate and an addon are written with are generated, in
// builders_gen.go; what follows is what they share.

// cratePackage is a CueX package member: its CUE files by name, or the
// functions its server answers.
type cratePackage struct {
	Name      string            `json:"name"`
	Templates map[string]string `json:"templates,omitempty"`
	Functions []Function        `json:"functions,omitempty"`
	Server    *Server           `json:"server,omitempty"`
}

// Server is the server that answers a package's functions: an image the
// author builds, listening on Port (8080 unless set), which it reads from
// PORT. The crate installs it on the hub, Replicas of it (1 unless set).
type Server struct {
	Image    string `json:"image"`
	Port     int32  `json:"port,omitempty"`
	Replicas int32  `json:"replicas,omitempty"`
}

// Function is a function a package's server answers: Params what a call
// passes and Returns what the server replies with, each declared with Decl
// as a definition's params are.
type Function struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Params      Obj    `json:"params,omitempty"`
	Returns     Obj    `json:"returns,omitempty"`
	// call answers the function's calls, for a function declared with Func.
	call externalserver.ServerProviderFn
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

// addonPackage is a CUE package: its imports and its fields as data.
func addonPackage(imports []string, fields any) map[string]any {
	p := map[string]any{"fields": publish(reflect.ValueOf(fields))}
	if len(imports) > 0 {
		p["imports"] = imports
	}
	return p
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
