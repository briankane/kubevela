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

package structured_test

import (
	"context"
	"os"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// Each piece of a definition as a named, typed value of its own.
const pieces = `
import "vela/definition"

// A parameter set.
#WebParams: definition.#Params & {
	image: {type: string, required: true, description: "Image to run"}
	port: {type: int & >0 & <65536, default: 8080, description: "Port to serve on"}
}

// One parameter.
#Replicas: definition.#Parameter & {type: int & >=0, default: 1, description: "Pods to run"}

// An output that takes its inputs as arguments.
#Service: definition.#Output & {
	#name: string
	#port: int
	resource: {
		apiVersion: "v1"
		kind:       "Service"
		metadata: name: #name
		spec: {
			selector: "app.oam.dev/component": #name
			ports: [{port: #port}]
		}
	}
}

// A status that reads only the context.
#DeploymentHealth: definition.#Status & {
	let s = context.output.status
	let ready = *s.readyReplicas | 0
	healthy: ready == context.output.spec.replicas
	message: "Ready: \(ready)/\(context.output.spec.replicas)"
}

// A partial definition: inside it params, context and the role's fields are in
// scope. A let, not a #definition, so what extends it can add to its resource.
let Web = definition.#Component & {
	params: #WebParams
	params: replicas: #Replicas
	workload: resource: {
		apiVersion: "apps/v1"
		kind:       "Deployment"
		spec: {
			replicas: params.replicas.value
			selector: matchLabels: "app.oam.dev/component": context.name
			template: spec: containers: [{
				name:  context.name
				image: params.image.value
				ports: [{containerPort: params.port.value}]
			}]
		}
	}
	outputs: service: #Service & {#name: context.name, #port: params.port.value}
	status: #DeploymentHealth
}

// Definitions built from the pieces.
web: Web & {description: "A web app."}

"web-internal": Web & {
	description: "A web app with no Service and an extra parameter."
	params: logLevel: {type: "debug" | "info", default: "info"}
	outputs: service: when: false
	workload: resource: spec: template: metadata: annotations: "log-level": params.logLevel.value
}

"web-replicas": definition.#Trait & {
	description: "Set the replica count."
	params: replicas: #Replicas
	patch: spec: replicas: params.replicas.value
}
`

func TestPieces(t *testing.T) {
	structured.Mode = structured.Conversion
	defer func() { structured.Mode = structured.Lowering }()
	files, ok, err := structured.Split(pieces)
	require.NoError(t, err)
	require.True(t, ok)
	require.Len(t, files, 3)

	renders := map[string]map[string]any{
		"web": {
			"output.spec.replicas":                          int64(1),
			"output.spec.template.spec.containers[0].image": "nginx",
			"outputs.service.spec.ports[0].port":            int64(8080),
			"outputs.service.metadata.name":                 "shop",
		},
		"web-internal": {
			"output.spec.template.metadata.annotations.\"log-level\"":        "info",
			"output.spec.template.spec.containers[0].ports[0].containerPort": int64(8080),
		},
	}
	for name, src := range files {
		t.Run(name, func(t *testing.T) {
			def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
			require.NoError(t, def.FromCUEString(src, nil))
			tmpl, _, _ := unstructured.NestedString(def.Object, "spec", "schematic", "cue", "template")
			if os.Getenv("SHOW") != "" {
				t.Logf("%s\n--- stored header ---\n%v", src, def.Object["spec"])
			}
			want, ok := renders[name]
			if !ok {
				return
			}
			v, err := providers.DefaultCompiler.Get().CompileString(context.Background(),
				tmpl+"\nparameter: image: \"nginx\"\ncontext: name: \"shop\"\n")
			require.NoError(t, err)
			for path, val := range want {
				var got any
				require.NoError(t, v.LookupPath(cue.ParsePath(path)).Decode(&got), path)
				if i, ok := got.(int); ok {
					got = int64(i)
				}
				require.EqualValues(t, val, got, path)
			}
			if name == "web-internal" {
				require.False(t, v.LookupPath(cue.ParsePath("outputs.service")).Exists())
			}
			// The shared status piece became the health policy.
			st, _, _ := unstructured.NestedMap(def.Object, "spec", "status")
			require.Contains(t, st, "healthPolicy")
			require.Contains(t, st, "customStatus")
			out := `context: {name: "shop", output: {spec: replicas: 2, status: readyReplicas: 2}}` + "\n"
			hv, err := providers.DefaultCompiler.Get().CompileString(context.Background(), st["healthPolicy"].(string)+out)
			require.NoError(t, err)
			healthy, err := hv.LookupPath(cue.ParsePath("isHealth")).Bool()
			require.NoError(t, err)
			require.True(t, healthy)
			mv, err := providers.DefaultCompiler.Get().CompileString(context.Background(), st["customStatus"].(string)+out)
			require.NoError(t, err)
			msg, err := mv.LookupPath(cue.ParsePath("message")).String()
			require.NoError(t, err)
			require.Equal(t, "Ready: 2/2", msg)
		})
	}
}

// A mistake inside a piece is refused, naming the piece.
func TestPieceMistakeRefused(t *testing.T) {
	structured.Mode = structured.Conversion
	defer func() { structured.Mode = structured.Lowering }()
	src := `
import "vela/definition"
#Bad: definition.#Output & {resouce: {apiVersion: "v1", kind: "Secret"}}
c: definition.#Component & {
	description: "c"
	params: {}
	workload: resource: {apiVersion: "v1", kind: "ConfigMap"}
	outputs: o: #Bad
}`
	def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.ErrorContains(t, def.FromCUEString(src, nil), "resouce")
}

// A #definition mixin closes everything in it, so extending its resource is refused.
func TestClosedMixin(t *testing.T) {
	structured.Mode = structured.Conversion
	defer func() { structured.Mode = structured.Lowering }()
	src := `
import "vela/definition"
#Base: definition.#Component & {
	params: {}
	workload: resource: {apiVersion: "v1", kind: "ConfigMap", data: a: "1"}
}
c: #Base & {
	description: "c"
	workload: resource: data: b: "2"
}`
	def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.ErrorContains(t, def.FromCUEString(src, nil), "field not allowed")
}
