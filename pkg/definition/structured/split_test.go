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

// One file, three definitions sharing a parameter set, a schema and a helper.
const family = `
import (
	"vela/definition"
	"strings"
)

// #Probe is shared by every definition in the file.
#Probe: {
	path: string
	port: int & >0 & <65536
}

// Parameters every web workload takes.
let webParams = {
	image: {type: string, required: true, description: "Image to run"}
	port: {type: int & >0 & <65536, default: 8080, description: "Port to serve on"}
	probe: {type: #Probe, description: "Readiness probe"}
}

let labelsFor = {
	#name: string
	out: {"app.oam.dev/component": #name, "app.oam.dev/tier": strings.ToLower("Web")}
}

"web-deploy": definition.#Component & {
	description: "A web app as a Deployment."
	params: webParams
	workload: resource: {
		apiVersion: "apps/v1"
		kind:       "Deployment"
		spec: {
			selector: matchLabels: (labelsFor & {#name: context.name}).out
			template: spec: containers: [{
				name:  context.name
				image: params.image.value
				ports: [{containerPort: params.port.value}]
				if params.probe.value != _|_ {
					readinessProbe: httpGet: params.probe.value
				}
			}]
		}
	}
}

"web-stateful": definition.#Component & {
	description: "A web app as a StatefulSet, with storage."
	params: webParams & {
		storage: {type: string, default: "1Gi", description: "Volume size"}
	}
	workload: resource: {
		apiVersion: "apps/v1"
		kind:       "StatefulSet"
		spec: {
			selector: matchLabels: (labelsFor & {#name: context.name}).out
			template: spec: containers: [{name: context.name, image: params.image.value}]
			volumeClaimTemplates: [{spec: resources: requests: storage: params.storage.value}]
		}
	}
}

"web-probe": definition.#Trait & {
	description: "Override the readiness probe."
	params: probe: {type: #Probe, required: true}
	patch: spec: template: spec: containers: [...{readinessProbe: httpGet: params.probe.value}]
}
`

// What each component renders with only image set.
var renders = map[string]map[string]string{
	"web-deploy": {
		"output.kind": "Deployment",
		`output.spec.selector.matchLabels."app.oam.dev/tier"`: "web",
	},
	"web-stateful": {
		"output.kind": "StatefulSet",
		`output.spec.selector.matchLabels."app.oam.dev/component"`:            "shop",
		"output.spec.volumeClaimTemplates[0].spec.resources.requests.storage": "1Gi",
	},
}

func TestManyDefinitionsInOneFile(t *testing.T) {
	files, ok, err := structured.Split(family)
	require.NoError(t, err)
	require.True(t, ok)
	require.Len(t, files, 3)
	// Conversion only: syntax lowering needs params written out as a struct.
	structured.Mode = structured.Conversion
	defer func() { structured.Mode = structured.Lowering }()
	{
		for name, src := range files {
			t.Run(name, func(t *testing.T) {
				def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
				require.NoError(t, def.FromCUEString(src, nil))
				require.Equal(t, name, def.GetName())
				tmpl, _, _ := unstructured.NestedString(def.Object, "spec", "schematic", "cue", "template")
				if want, ok := renders[name]; ok {
					v, err := providers.DefaultCompiler.Get().CompileString(context.Background(),
						tmpl+"\nparameter: image: \"nginx\"\ncontext: name: \"shop\"\n")
					require.NoError(t, err)
					for path, val := range want {
						got, err := v.LookupPath(cue.ParsePath(path)).String()
						require.NoError(t, err, path)
						require.Equal(t, val, got, path)
					}
				}
				if os.Getenv("SHOW") != "" {
					t.Logf("%s: %s\n%s", def.GetKind(), name, src)
				}
			})
		}
	}
}

// A mistake in a shared parameter set is refused in every definition using it.
func TestSharedMistakeRefused(t *testing.T) {
	src := `
import "vela/definition"
let common = {replicas: {type: int & >0, default: 0}}
a: definition.#Trait & {description: "a", params: common, patch: spec: replicas: params.replicas.value}
b: definition.#Trait & {description: "b", params: common}
`
	structured.Mode = structured.Conversion
	defer func() { structured.Mode = structured.Lowering }()
	files, _, err := structured.Split(src)
	require.NoError(t, err)
	for name, f := range files {
		def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
		require.ErrorContains(t, def.FromCUEString(f, nil), "out of bound", name)
	}
}
