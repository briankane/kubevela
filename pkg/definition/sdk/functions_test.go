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
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"cuelang.org/go/cue"
	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/definition/sdk"
)

type greetParams struct {
	Name  string   `json:"name" usage:"Who to greet"`
	Times int      `json:"times" default:"1"`
	Tags  []string `json:"tags,omitempty"`
}

type greetReply struct {
	Message string `json:"message"`
}

// helloCrate is a crate whose v1 line has a package of functions, hello, and
// a component calling its greet.
func helloCrate() *sdk.Crate {
	c := &sdk.Crate{Name: "hello-kit", Version: "1.0.0"}
	c.Line("v1").Definition([]byte(`{"kind": "component", "name": "greeter", "imports": ["hello-kit/v1/hello"], "spec": {
		"description": "A ConfigMap holding a greeting.",
		"$let call": {"$cue": "hello.#Greet & {$params: name: context.name}"},
		"workload": {"type": "autodetects.core.oam.dev", "resource": {"apiVersion": "v1", "kind": "ConfigMap", "data": {"greeting": {"$cue": "call.$returns.message"}}}}
	}}`), nil).Functions("hello", sdk.Server{Image: "example.com/hello:1.0.0"},
		sdk.Func("greet", "Greet says hello.", func(_ context.Context, p greetParams) (greetReply, error) {
			return greetReply{Message: fmt.Sprintf("hello %s x%d", p.Name, p.Times)}, nil
		}),
	)
	return c
}

// A function declared from Go types publishes the params and returns its
// structs declare, and the crate writes them as the package's CUE.
func TestFuncDeclaresItsTypes(t *testing.T) {
	doc, err := helloCrate().Publish()
	require.NoError(t, err)
	var d struct {
		Lines []struct {
			Packages []crate.PackageDocument `json:"packages"`
		} `json:"lines"`
	}
	require.NoError(t, json.Unmarshal(doc, &d))
	fn := d.Lines[0].Packages[0].Functions[0]
	require.JSONEq(t, `{
		"name": {"description": "Who to greet", "required": true, "type": {"$cue": "string"}},
		"times": {"default": 1, "type": {"$cue": "int"}},
		"tags": {"type": {"$cue": "[...string]"}}
	}`, string(fn.Params))
	require.JSONEq(t, `{"message": {"required": true, "type": {"$cue": "string"}}}`, string(fn.Returns))

	c, err := crate.ReadDocument(doc)
	require.NoError(t, err)
	var functionsCUE string
	for _, obj := range c.Lines["v1"].Auxiliary {
		if obj["kind"] == "Package" {
			functionsCUE = obj["spec"].(map[string]any)["templates"].(map[string]any)[crate.FunctionsFileName].(string)
		}
	}
	require.Contains(t, functionsCUE, "times: *1 | int")
}

// The crate program serves its functions as CueX's external provider calls
// them: a definition's call of greet is answered by the Go function.
func TestServedFunctionsAnswerCueXCalls(t *testing.T) {
	c := helloCrate()
	h, err := c.Handler("v1/hello")
	require.NoError(t, err)
	srv := httptest.NewServer(h)
	defer srv.Close()

	doc, err := c.Publish()
	require.NoError(t, err)
	parsed, err := crate.ReadDocument(doc)
	require.NoError(t, err)
	var templates map[string]any
	for _, obj := range parsed.Lines["v1"].Auxiliary {
		if obj["kind"] == "Package" {
			templates = obj["spec"].(map[string]any)["templates"].(map[string]any)
		}
	}
	pkg, err := cuexruntime.NewExternalPackage(&cuev1alpha1.Package{
		ObjectMeta: metav1.ObjectMeta{Name: crate.PackageName("hello-kit", "v1", "hello")},
		Spec: cuev1alpha1.PackageSpec{
			Path:      crate.PackagePath("hello-kit", "v1", "hello"),
			Provider:  &cuev1alpha1.Provider{Protocol: cuev1alpha1.ProtocolHTTP, Endpoint: srv.URL},
			Templates: map[string]string{crate.FunctionsFileName: templates[crate.FunctionsFileName].(string)},
		},
	})
	require.NoError(t, err)
	v, err := cuex.NewCompilerWithInternalPackages(pkg).CompileString(context.Background(),
		"import \"hello-kit/v1/hello\"\n\ncall: hello.#Greet & {$params: {name: \"web\", times: 2}}\nout: call.$returns.message\n")
	require.NoError(t, err)
	out, err := v.LookupPath(cue.ParsePath("out")).String()
	require.NoError(t, err)
	require.Equal(t, "hello web x2", out)

	_, err = c.Handler("v1/nope")
	require.ErrorContains(t, err, "no package of functions v1/nope")
}
