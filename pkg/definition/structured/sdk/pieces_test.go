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

package sdk_test

import (
	"context"
	"maps"
	"os"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	. "github.com/oam-dev/kubevela/pkg/definition/structured/sdk"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// In Go a piece is a value, a piece with arguments is a function, and a mixin
// is a function returning a partial definition: all checked by the compiler.

var webParams = Params{
	"image": {Type: Expr("string"), Required: true, Description: "Image to run"},
	"port":  {Type: Expr("int & >0 & <65536"), Default: 8080, Description: "Port to serve on"},
}

var replicas = Parameter{Type: Expr("int & >=0"), Default: 1, Description: "Pods to run"}

func service(name, port Expr) Output {
	return Output{Resource: Resource{
		"apiVersion": "v1",
		"kind":       "Service",
		"metadata":   Struct{Field{"name", name}},
		"spec": Struct{
			Field{"selector", Struct{Field{"app.oam.dev/component", name}}},
			Field{"ports", []any{Struct{Field{"port", port}}}},
		},
	}}
}

var deploymentHealth = Status{
	Healthy: Expr("(*context.output.status.readyReplicas | 0) == context.output.spec.replicas"),
	Message: Expr(`"Ready: \(*context.output.status.readyReplicas | 0)/\(context.output.spec.replicas)"`),
}

// web is the mixin: what extends it passes what it varies.
func web(description string, extra Params, podMetadata Struct) Component {
	params := Params{"replicas": replicas}
	maps.Copy(params, webParams)
	maps.Copy(params, extra)
	template := Struct{Field{"spec", Struct{Field{"containers", []any{Struct{
		Field{"name", Expr("context.name")},
		Field{"image", Param("image")},
		Field{"ports", []any{Struct{Field{"containerPort", Param("port")}}}},
	}}}}}}
	if podMetadata != nil {
		template = append(Struct{Field{"metadata", podMetadata}}, template...)
	}
	return Component{
		Description: description,
		Params:      params,
		Workload: Workload{Resource: Resource{
			"apiVersion": "apps/v1",
			"kind":       "Deployment",
			"spec": Struct{
				Field{"replicas", Param("replicas")},
				Field{"selector", Struct{Field{"matchLabels", Struct{Field{"app.oam.dev/component", Expr("context.name")}}}}},
				Field{"template", template},
			},
		}},
		Outputs: Outputs{"service": service(Expr("context.name"), Param("port"))},
		Status:  deploymentHealth,
	}
}

func TestGoPieces(t *testing.T) {
	internal := web("A web app with no Service and an extra parameter.",
		Params{"logLevel": {Type: Expr(`"debug" | "info"`), Default: "info"}},
		Struct{Field{"annotations", Struct{Field{"log-level", Param("logLevel")}}}})
	svc := internal.Outputs["service"]
	svc.When = false
	internal.Outputs["service"] = svc

	src, err := EmitFile(File{},
		Def{"web", web("A web app.", nil, nil)},
		Def{"web-internal", internal},
		Def{"web-replicas", Trait{
			Description: "Set the replica count.",
			Params:      Params{"replicas": replicas},
			Patch:       Struct{Field{"spec", Struct{Field{"replicas", Param("replicas")}}}},
		}},
	)
	require.NoError(t, err)
	if os.Getenv("SHOW") != "" {
		t.Log(src)
	}
	files, ok, err := structured.Split(src)
	require.NoError(t, err)
	require.True(t, ok)
	require.Len(t, files, 3)

	renders := map[string]map[string]any{
		"web": {
			"output.spec.replicas":               1,
			"outputs.service.spec.ports[0].port": 8080,
		},
		"web-internal": {
			`output.spec.template.metadata.annotations."log-level"`: "info",
		},
	}
	for name, f := range files {
		t.Run(name, func(t *testing.T) {
			def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
			require.NoError(t, def.FromCUEString(f, nil))
			want, ok := renders[name]
			if !ok {
				return
			}
			tmpl, _, _ := unstructured.NestedString(def.Object, "spec", "schematic", "cue", "template")
			v, err := providers.DefaultCompiler.Get().CompileString(context.Background(),
				tmpl+"\nparameter: image: \"nginx\"\ncontext: name: \"shop\"\n")
			require.NoError(t, err)
			for path, val := range want {
				var got any
				require.NoError(t, v.LookupPath(cue.ParsePath(path)).Decode(&got), path)
				require.EqualValues(t, val, got, path)
			}
			require.Equal(t, name == "web", v.LookupPath(cue.ParsePath("outputs.service")).Exists())
		})
	}
}
