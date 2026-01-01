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

package inherit

import (
	"context"
	"strings"
	"sync"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

func TestEachLevelCompilesAsItsOwnDefinition(t *testing.T) {
	var mu sync.Mutex
	homes := map[string][]string{}
	compile := func(ctx context.Context, src string) (cue.Value, error) {
		s, _ := renderscope.From(ctx)
		level := "child"
		if strings.Contains(src, "kind:       \"Deployment\"") {
			level = "parent"
		}
		mu.Lock()
		homes[level] = append(homes[level], s.Definition.Namespace)
		mu.Unlock()
		return testCompile()(ctx, src)
	}
	child := `
$super: properties: {image: parameter.image}
parameter: {image: string}
`
	ctx := renderscope.WithDefinition(context.Background(), renderscope.DefinitionRef{Kind: "ComponentDefinition", Name: "tenant-webservice", Namespace: "payments-api"})
	_, err := Render(ctx, []Level{
		{Name: "tenant-webservice", Template: child},
		{Name: "webservice", Template: parentTemplate, Definition: renderscope.DefinitionRef{Kind: "ComponentDefinition", Name: "webservice", Namespace: "vela-system"}},
	}, `parameter: {image: "NGINX"}`, contextFile, ComponentSurface, SameCompiler(compile))
	require.NoError(t, err)
	require.NotEmpty(t, homes["parent"])
	for _, h := range homes["parent"] {
		require.Equal(t, "vela-system", h, "the parent's calls are its own home's")
	}
	require.NotEmpty(t, homes["child"])
	for _, h := range homes["child"] {
		require.Equal(t, "payments-api", h, "the child's calls are the project's")
	}
}
