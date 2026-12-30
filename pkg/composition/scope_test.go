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

package composition

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEveryRunIsScopedToItsDefinition(t *testing.T) {
	f := newFixture(t, "", "")
	var scoped []string
	f.e.RunScope = func(ctx context.Context, def *Definition) context.Context {
		scoped = append(scoped, def.Namespace+"/"+def.Name)
		return ctx
	}
	props := map[string]any{"base": f.base}

	f.reconcile(t, "p", "pair", props, local)
	require.Equal(t, []string{"vela-system/pair", "vela-system/thing", "vela-system/thing", "vela-system/thing", "vela-system/thing"}, scoped,
		"the composition's #apply, then each part's #apply and #read")

	scoped = nil
	_, err := f.e.Delete(context.Background(), "p", "local")
	require.NoError(t, err)
	require.Equal(t, []string{"vela-system/thing", "vela-system/thing"}, scoped, "each part's #delete")

	scoped = nil
	f.e.Store = NewMemoryStore()
	_, err = f.e.Plan(context.Background(), "p", "pair", props, local)
	require.NoError(t, err)
	require.NotEmpty(t, scoped, "a plan runs scoped too")
	require.Equal(t, "vela-system/pair", scoped[0])
}
