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

package definition

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/types"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/cue/process"
)

// A provider call a template holds in a let is resolved as one held in a
// field is: the let's readers see the provider's reply.
func TestCompleteResolvesACallHeldInALet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Name string `json:"name"`
		}
		bs, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(bs, &p)
		_, _ = w.Write([]byte(`{"message": "hello ` + p.Name + `"}`))
	}))
	defer srv.Close()
	pkg, err := cuexruntime.NewExternalPackage(&cuev1alpha1.Package{
		ObjectMeta: metav1.ObjectMeta{Name: "hello"},
		Spec: cuev1alpha1.PackageSpec{
			Path:     "test/hello",
			Provider: &cuev1alpha1.Provider{Protocol: cuev1alpha1.ProtocolHTTP, Endpoint: srv.URL},
			Templates: map[string]string{"hello.cue": `package hello
#Greet: {
	#do:       "greet"
	#provider: "hello"
	$params: name: string
	$returns: {...}
}
`},
		},
	})
	require.NoError(t, err)
	velacuex.WorkloadCompiler.Set(cuex.NewCompilerWithInternalPackages(pkg))
	t.Cleanup(velacuex.WorkloadCompiler.Reload)

	for name, template := range map[string]string{
		"top level": `import "test/hello"
let call = hello.#Greet & {$params: name: context.name}
output: {
	apiVersion: "v1"
	kind:       "ConfigMap"
	data: greeting: call.$returns.message
}
`,
		"nested": `import "test/hello"
output: {
	let call = hello.#Greet & {$params: name: context.name}
	apiVersion: "v1"
	kind:       "ConfigMap"
	data: greeting: call.$returns.message
}
`,
	} {
		t.Run(name, func(t *testing.T) {
			ctx := process.NewContext(process.ContextData{AppName: "app", CompName: "web", Namespace: "default", ClusterVersion: types.ClusterVersion{Minor: "19+"}})
			require.NoError(t, NewWorkloadAbstractEngine("greeter").Complete(ctx, template, map[string]interface{}{}))
			base, _ := ctx.Output()
			obj, err := base.Unstructured()
			require.NoError(t, err)
			require.Equal(t, map[string]interface{}{"greeting": "hello web"}, obj.Object["data"])
		})
	}
}

// Only a let reading an imported package can hold a call; every other let is
// left as written, as a patch trait's lets must be.
func TestCallableLetsHoldsOnlyLetsReadingAPackage(t *testing.T) {
	src := `import "test/hello"

let call = hello.#Greet & {$params: name: "web"}
let TYPE = "RollingUpdate"
patch: {
	let local = TYPE
	spec: strategy: type: local
}
`
	out := callableLets(src)
	require.Contains(t, out, "let call = _vela_let_call")
	require.Contains(t, out, "_vela_let_call: hello.#Greet")
	require.Contains(t, out, `let TYPE = "RollingUpdate"`)
	require.Contains(t, out, "let local = TYPE")
	require.NotContains(t, out, "_vela_let_TYPE")
	require.Equal(t, "let x = 1\nout: x\n", callableLets("let x = 1\nout: x\n"), "a template with no package read is left as it was")
}
