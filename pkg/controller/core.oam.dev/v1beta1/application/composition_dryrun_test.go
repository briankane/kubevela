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
package application

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/callmode"
)

func TestWriteCompositionPlans(t *testing.T) {
	db := &composition.PlanResult{Changes: []composition.Change{
		{Path: "db", Cluster: "local", Type: "dbaas-database", Action: composition.ActionUpdate, Fields: []string{"size"},
			Calls: []callmode.Call{{Method: "PATCH", URL: "https://api.example.com/databases/db"}}},
		{Path: "db/user", Cluster: "local", Type: "dbaas-user", Action: composition.ActionCreate,
			Calls: []callmode.Call{{Method: "POST", URL: "https://api.example.com/users"}}},
	}}
	db.Migrations = []composition.PlannedMigration{{Path: "db/user", Cluster: "local", From: "aws-user", To: "dbaas-user", Template: "aws-to-dbaas"},
		{Path: "db/user", Cluster: "east", From: "aws-user", To: "dbaas-user"}}
	db.Waiting = []string{"db/user: waiting for https://api.example.com/databases/db"}
	gone := &composition.PlanResult{Changes: []composition.Change{
		{Path: "old", Cluster: "local", Type: "dbaas-database", Action: composition.ActionForget},
	}}
	var b bytes.Buffer
	WriteCompositionPlans(&b, "shop", []string{"db", "web"},
		[]ComponentPlan{{Component: "db", Cluster: "local", Plan: db}, {Component: "web", Cluster: "local", Plan: &composition.PlanResult{}}, {Plan: gone}})
	require.Equal(t, `---
# Application(shop) -- Composition(db)
---

#   > shop.db.user is migrated from aws-user to dbaas-user first, by an Operation of aws-to-dbaas
#   > shop.db.user["east"] is migrated from aws-user to dbaas-user first, by an Operation
#   ~ shop.db (dbaas-database): size
#       PATCH https://api.example.com/databases/db
#   + shop.db.user (dbaas-user)
#       POST https://api.example.com/users
#   ? shop.db.user: waiting for https://api.example.com/databases/db

---
# Application(shop) -- Composition(web)
---

#   No changes.

---
# Application(shop) -- Compositions no longer asked for
---

#   ! shop.old (dbaas-database): the drift policy keeps it, only its record goes

# Compositions: 1 to create, 1 to update, 0 to delete, 1 to forget.
# Incomplete: 1 part could not be previewed, so more may change.
`, b.String())

	b.Reset()
	WriteCompositionPlans(&b, "shop", []string{"db"}, []ComponentPlan{{Component: "db", Cluster: "local",
		Plan: &composition.PlanResult{Waiting: []string{"db: the API did not answer", "db/user: waiting for db"}}}})
	require.NotContains(t, b.String(), "No changes", "a plan that could not be worked out does not read as safe")
	require.Contains(t, b.String(), "# Incomplete: 2 parts could not be previewed, so more may change.")
}
