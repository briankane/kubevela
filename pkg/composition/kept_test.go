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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// keptDefs keeps every copy Get hands out, as the controller's tracker does.
type keptDefs struct {
	defs
	kept map[string]*Definition
}

func (k keptDefs) Get(ctx context.Context, typ string) (*Definition, error) {
	def, err := k.defs.Get(ctx, typ)
	if err == nil {
		k.kept[def.Namespace+"/"+def.Name+"@"+def.Revision] = def
	}
	return def, err
}

func (k keptDefs) Kept(definition, revision string) *Definition {
	return k.kept[definition+"@"+revision]
}

func TestADeleteRunsTheDefinitionThatMadeThePart(t *testing.T) {
	f := newFixture(t, "", "")
	f.e.Definitions = keptDefs{defs: f.defs, kept: map[string]*Definition{}}
	f.reconcile(t, "x", "thing", map[string]any{"base": f.base}, local)
	f.api.take()
	require.Equal(t, "1", f.store.Get("x", "local").DefinitionRevision)

	republished := *f.defs["thing"]
	republished.Revision = "2"
	i := strings.Index(republished.Template, "#delete")
	republished.Template = republished.Template[:i] + strings.ReplaceAll(republished.Template[i:], "/things/", "/elsewhere/")
	f.defs["thing"] = &republished

	_, err := f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Equal(t, []string{"DELETE x"}, f.api.take())
}

func TestADeleteWithNoKeptCopyRunsTheDefinitionAsItIs(t *testing.T) {
	f := newFixture(t, "", "")
	f.reconcile(t, "x", "thing", map[string]any{"base": f.base}, local)
	f.api.take()
	republished := *f.defs["thing"]
	i := strings.Index(republished.Template, "#delete")
	republished.Template = republished.Template[:i] + strings.ReplaceAll(republished.Template[i:], "/things/", "/elsewhere/")
	f.defs["thing"] = &republished

	_, err := f.e.Delete(context.Background(), "x", "local")
	require.NoError(t, err)
	require.Equal(t, []string{"DELETE /elsewhere/x"}, f.api.take())
}
