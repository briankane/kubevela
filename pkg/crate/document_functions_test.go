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
	"testing"

	"github.com/stretchr/testify/require"
)

// functionsCrate is refuseBase with a package of functions, hello, and a
// definition calling its greet with params in a let, as the SDKs write a
// call, and reading its result.
func functionsCrate(t *testing.T, params string) []byte {
	d := refuseBase(t)
	l := d["lines"].([]any)[0].(map[string]any)
	l["packages"] = []any{map[string]any{"name": "hello", "server": map[string]any{"image": "example.com/hello:1.0.0"}, "functions": []any{map[string]any{
		"name": "greet", "description": "Greet says hello.",
		"params":  map[string]any{"name": map[string]any{"required": true, "type": map[string]any{"$cue": "string"}}},
		"returns": map[string]any{"message": map[string]any{"required": true, "type": map[string]any{"$cue": "string"}}},
	}}}}
	l["definitions"] = append(l["definitions"].([]any), map[string]any{
		"kind": "component", "name": "caller", "imports": []any{"refuse/v1/hello"},
		"spec": map[string]any{
			"description": "",
			"$let call":   map[string]any{"$cue": "hello.#Greet & {$params: " + params + "}"},
			"workload": map[string]any{
				"type": "autodetects.core.oam.dev",
				"resource": map[string]any{"apiVersion": "v1", "kind": "ConfigMap", "data": map[string]any{
					"greeting": map[string]any{"$cue": "call.$returns.message"},
				}},
			},
		},
	})
	bs, err := json.Marshal(d)
	require.NoError(t, err)
	return bs
}

// A package of functions installs as a Package whose functions.cue calls
// it by name, and a definition's call is checked against the functions'
// params when the crate is read, with no server asked.
func TestReadDocumentPackageFunctions(t *testing.T) {
	c, err := ReadDocument(functionsCrate(t, `{name: "web"}`))
	require.NoError(t, err)
	var pkg map[string]any
	for _, obj := range c.Lines["v1"].Auxiliary {
		if obj["kind"] == "Package" {
			pkg = obj
		}
	}
	require.NotNil(t, pkg, "the package installs as a Package")
	require.Equal(t, "refuse-v1-hello", pkg["metadata"].(map[string]any)["name"])
	spec := pkg["spec"].(map[string]any)
	require.Equal(t, "refuse/v1/hello", spec["path"])
	require.Contains(t, spec["templates"].(map[string]any)[FunctionsFileName], `#provider: "refuse-v1-hello"`)

	_, err = ReadDocument(functionsCrate(t, `{name: 3}`))
	require.ErrorContains(t, err, "let call.$params.name: conflicting values", "a call of the wrong type is refused at publish")
	_, err = ReadDocument(functionsCrate(t, `{who: "web"}`))
	require.ErrorContains(t, err, "let call.$params.who: field not allowed", "a call with an undeclared param is refused at publish")
}

// A package of functions installs its server on the hub, where the
// controller calls it: a Deployment of the image and a Service in front of
// it, both named as the Package, whose provider names the Service.
func TestReadDocumentPackageServer(t *testing.T) {
	c, err := ReadDocument(functionsCrate(t, `{name: "web"}`))
	require.NoError(t, err)
	objs := map[string]map[string]any{}
	for _, obj := range c.Lines["v1"].Auxiliary {
		objs[obj["kind"].(string)] = obj
	}
	for _, kind := range []string{"Package", "Deployment", "Service"} {
		require.Contains(t, objs, kind)
		meta := objs[kind]["metadata"].(map[string]any)
		require.Equal(t, "refuse-v1-hello", meta["name"], kind)
		require.Equal(t, "hub", meta["annotations"].(map[string]any)["resource.oam.dev/placement"], kind)
	}
	provider := objs["Package"]["spec"].(map[string]any)["provider"].(map[string]any)
	require.Equal(t, "http", provider["protocol"])
	require.Equal(t, "refuse-v1-hello:8080", objs["Package"]["metadata"].(map[string]any)["annotations"].(map[string]any)[AnnotationPackageServer],
		"the render names the Service's namespace in the endpoint")
	pod := objs["Deployment"]["spec"].(map[string]any)["template"].(map[string]any)["spec"].(map[string]any)
	container := pod["containers"].([]any)[0].(map[string]any)
	require.Equal(t, "example.com/hello:1.0.0", container["image"])
	require.Equal(t, []any{map[string]any{"name": "PORT", "value": "8080"}, map[string]any{"name": "VELA_PACKAGE", "value": "v1/hello"}}, container["env"])
	require.EqualValues(t, 1, objs["Deployment"]["spec"].(map[string]any)["replicas"])
	ports := objs["Service"]["spec"].(map[string]any)["ports"].([]any)
	require.EqualValues(t, 8080, ports[0].(map[string]any)["port"])

	d := map[string]any{}
	require.NoError(t, json.Unmarshal(functionsCrate(t, `{name: "web"}`), &d))
	delete(d["lines"].([]any)[0].(map[string]any)["packages"].([]any)[0].(map[string]any), "server")
	bs, err := json.Marshal(d)
	require.NoError(t, err)
	_, err = ReadDocument(bs)
	require.ErrorContains(t, err, "names the image that serves them", "functions with no server")
}
