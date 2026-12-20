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
	"encoding/json"
	"testing"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

var greet = structured.Function{
	Name:        "greet",
	Description: "Greet says hello.",
	Params: json.RawMessage(`{"name":{"description":"Who to greet","required":true,"type":{"$cue":"string"}},` +
		`"times":{"default":1,"description":"How often","type":{"$cue":"int"}},` +
		`"tags":{"optional":true,"type":{"$cue":"[...string]"}}}`),
	Returns: json.RawMessage(`{"message":{"description":"The greeting","required":true,"type":{"$cue":"string"}}}`),
}

// A package of functions is a definition per function, each calling the
// Package that serves it, with its params and returns typed as declared.
func TestFunctionsCUE(t *testing.T) {
	src, err := structured.FunctionsCUE("hello", "acme-web-v1alpha1-hello", []structured.Function{greet, {Name: "ping"}})
	require.NoError(t, err)
	require.Equal(t, `package hello

// Greet says hello.
#Greet: {
	#do:       "greet"
	#provider: "acme-web-v1alpha1-hello"
	$params: {
		// +usage=Who to greet
		name: string
		// +usage=How often
		times: *1 | int
		tags?: [...string]
	}
	$returns: {
		// +usage=The greeting
		message: string
	}
}

#Ping: {
	#do:       "ping"
	#provider: "acme-web-v1alpha1-hello"
	$params: {}
	$returns: {
		...
	}
}
`, src)
}

// A call is checked against the function's params when the caller is
// compiled, before any server is asked: publish never calls one.
func TestFunctionCallsTypeCheck(t *testing.T) {
	src, err := structured.FunctionsCUE("hello", "acme-web-v1alpha1-hello", []structured.Function{greet})
	require.NoError(t, err)
	pkg, err := cuexruntime.NewExternalPackage(&cuev1alpha1.Package{
		ObjectMeta: metav1.ObjectMeta{Name: "acme-web-v1alpha1-hello"},
		Spec:       cuev1alpha1.PackageSpec{Path: "acme-web/v1alpha1/hello", Templates: map[string]string{"functions.cue": src}},
	})
	require.NoError(t, err)
	c := cuex.NewCompilerWithInternalPackages(pkg)
	compile := func(call string) error {
		v, err := c.CompileStringWithOptions(context.Background(), "import \"acme-web/v1alpha1/hello\"\n\nout: hello.#Greet & {$params: "+call+"}\n", cuex.DisableResolveProviderFunctions{})
		if err != nil {
			return err
		}
		return v.Validate()
	}
	require.NoError(t, compile(`{name: "web"}`))
	require.Error(t, compile(`{name: 3}`), "a param of the wrong type")
	require.Error(t, compile(`{name: "web", colour: "red"}`), "a param the function does not declare")
}

// A function's name is its URL's last segment and a CUE identifier.
func TestFunctionsCUERefusesBadNames(t *testing.T) {
	for _, name := range []string{"", "Greet", "say-hello", "greet/x"} {
		_, err := structured.FunctionsCUE("hello", "p", []structured.Function{{Name: name}})
		require.Error(t, err, name)
	}
	_, err := structured.FunctionsCUE("hello", "p", []structured.Function{{Name: "greet"}, {Name: "greet"}})
	require.Error(t, err, "declared twice")
}
