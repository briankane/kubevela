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

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/controller/tenancy"
)

func TestReadBlueprints(t *testing.T) {
	file := filepath.Join(t.TempDir(), "b.yaml")
	require.NoError(t, os.WriteFile(file, []byte(`---
kind: TenantPlane
metadata: {name: quotas}
---
kind: TenantBlueprint
metadata: {name: one}
---
kind: ConfigMap
metadata: {name: other}
---
kind: TenantBlueprint
metadata: {name: two}
`), 0o600))
	o := tenancy.CheckOptions{}
	require.ErrorContains(t, readBlueprints(file, "", &o), "one and two: name the one to check")
	o = tenancy.CheckOptions{}
	require.NoError(t, readBlueprints(file, "two", &o))
	require.Equal(t, "two", o.Blueprint.Name)
	require.Len(t, o.Planes, 1)
	require.NoError(t, os.WriteFile(file, []byte("kind: TenantPlane\nspec: {scope: {}}\n"), 0o600))
	require.ErrorContains(t, readBlueprints(file, "", &o), `unknown field`)
}

func TestPrintReport(t *testing.T) {
	var out bytes.Buffer
	printReport(&out, &tenancy.Report{Blueprint: "vela-system/std-v1.0.0", Tenants: []string{"payments"}, Planes: 2, Places: 5, Findings: []tenancy.Finding{
		{Tenant: "payments", Plane: "b", Problem: true, Message: "plane a makes it too", Places: []string{"local/1", "local/2", "local/3", "local/4"}},
		{Tenant: "payments", Message: "values for x"}}})
	require.Equal(t, `Problems
  payments
    b: plane a makes it too (local/1, local/2, local/3 and 1 more)
Warnings
  payments
    values for x
vela-system/std-v1.0.0: 2 planes in 5 places for 1 Tenant. 1 problem, 1 warning.
`, out.String())
}
