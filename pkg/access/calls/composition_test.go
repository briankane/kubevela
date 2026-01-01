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

package calls_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kubevela/pkg/cue/cuex"

	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/calls"
	velacuex "github.com/oam-dev/kubevela/pkg/cue/cuex"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

// A composition makes calls outside the cluster, so each is checked as its definition's home, as a step's is.
func TestACompositionsCallsAreChecked(t *testing.T) {
	prev, external := access.AccessMode, cuex.EnableExternalPackageForDefaultCompiler
	access.AccessMode, cuex.EnableExternalPackageForDefaultCompiler = access.ModeEnforce, false
	c := hub()
	velacuex.SetCallCheck((&calls.Check{Reader: c, Decider: access.Local{Reader: c}}).Call)
	t.Cleanup(func() {
		access.AccessMode, cuex.EnableExternalPackageForDefaultCompiler = prev, external
		velacuex.SetCallCheck(nil)
	})
	var sent atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { sent.Add(1) }))
	t.Cleanup(srv.Close)
	in := func(home string) context.Context {
		ctx := renderscope.WithAppNamespace(context.Background(), "payments-api")
		return renderscope.WithDefinition(ctx, renderscope.DefinitionRef{Kind: "ComponentDefinition", Name: "storefront", Namespace: home})
	}
	get := "import \"vela/http\"\nout: http.#Do & {$params: {method: \"GET\", url: \"" + srv.URL + "\"}}\n"

	_, err := velacuex.CompositionCompiler.Get().CompileString(in("vela-tenant-payments"), get)
	require.ErrorContains(t, err, "ComponentDefinition vela-tenant-payments/storefront may not call vela/http.#Do")
	require.Zero(t, sent.Load(), "a refused call is never sent")

	_, err = velacuex.CompositionCompiler.Get().CompileString(in("vela-system"), get)
	require.NoError(t, err)
	require.Equal(t, int32(1), sent.Load())
}

// Keeping its own records and asking for its own parts reaches nothing the component does not already have, so a
// composition needs no grant for it. Writing a Secret does.
func TestACompositionsOwnFunctionsNeedNoGrant(t *testing.T) {
	effects := map[string]string{}
	for _, p := range calls.Builtins() {
		for _, fn := range p.Functions {
			effects[p.Path+"."+fn.Name] = fn.Effect
		}
	}
	for _, fn := range []string{"#Diff", "#Record", "#Forget", "#Claim", "#Component", "#Wait"} {
		require.Equal(t, "none", effects["vela/composition."+fn], fn)
	}
	require.NotEqual(t, "none", effects["vela/composition.#WriteSecret"])
}
