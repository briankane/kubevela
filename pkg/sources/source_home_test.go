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

package sources

import (
	"context"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	upstreamcuex "github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/cue/process"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

type homeCompiler struct{ homes []string }

func (h *homeCompiler) CompileString(ctx context.Context, src string) (cue.Value, error) {
	s, _ := renderscope.From(ctx)
	h.homes = append(h.homes, s.Reader.Namespace+"/"+s.Reader.Name)
	return cuecontext.New().CompileString(src), nil
}

func (h *homeCompiler) CompileStringWithOptions(ctx context.Context, src string, _ ...upstreamcuex.CompileOption) (cue.Value, error) {
	return h.CompileString(ctx, src)
}

// A source's calls are checked as the definition's home, the namespace it is installed in, not the Application's.
func TestASourceIsReadAsWhereItsDefinitionIs(t *testing.T) {
	forgetRefreshBackoffs()
	t.Cleanup(forgetRefreshBackoffs)
	pCtx := process.NewContext(process.ContextData{Namespace: "payments-api", CompName: "web", AppName: "app",
		Sources: map[string]map[string]interface{}{"region": {}}, SourceTypes: map[string]string{"region": "where"},
		SourceTemplates:  map[string]string{"where": "schema: {v: string}\n$internal: {key: \"k\", keyInputs: []}\nparameter: {}\noutput: v: \"eu\"\n"},
		SourceNamespaces: map[string]string{"where": "vela-system"}})
	pCtx.SetCtx(renderscope.WithAppNamespace(pCtx.GetCtx(), "payments-api"))
	in := sourceInputsFromContext(pCtx)
	c := &homeCompiler{}
	in.Compiler, in.Store = c, nil
	r := newSourceResolver(pCtx.GetCtx(), contextValuesFor(pCtx), SurfaceComponent, in)
	_, err := r.resolve("region")
	require.NoError(t, err)
	require.Contains(t, c.homes, "vela-system/where")
	require.NotContains(t, c.homes, "/where")
	require.Equal(t, in.Namespaces, r.inputs().Namespaces, "a source fetched ahead is read the same way")
}
