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

package component

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestARegistryWithNoGrantIsForTheSystemNamespaceOnly(t *testing.T) {
	r := Registry{Name: "catalog"}
	require.True(t, r.UsableFrom("vela-system"))
	require.False(t, r.UsableFrom("shop"))
	require.ErrorContains(t, r.CheckUsableFrom("shop"), `registry "catalog" does not grant namespace "shop"`)
}

func TestARegistryGrantsNamedNamespacesOrAll(t *testing.T) {
	r := Registry{Name: "charts", Namespaces: []string{"shop", "billing"}}
	require.True(t, r.UsableFrom("shop"))
	require.False(t, r.UsableFrom("other"))
	require.True(t, r.UsableFrom("vela-system"), "the system namespace may always use a registry")
	require.True(t, Registry{Namespaces: []string{"*"}}.UsableFrom("anything"))
}

func TestTheGrantIsStoredWithTheRegistry(t *testing.T) {
	raw, err := json.Marshal(Registry{Name: "charts", Namespaces: []string{"shop"}})
	require.NoError(t, err)
	require.Contains(t, string(raw), `"namespaces":["shop"]`)
	raw, err = json.Marshal(Registry{Name: "charts"})
	require.NoError(t, err)
	require.NotContains(t, string(raw), "namespaces", "an existing registry is stored as it was")
}
