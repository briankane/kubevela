/*
Copyright 2021 The KubeVela Authors.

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

package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/crate/service/api"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func operationTemplate(name string) map[string]interface{} {
	return map[string]interface{}{
		"apiVersion": "core.oam.dev/v2alpha1",
		"kind":       "OperationTemplate",
		"metadata":   map[string]interface{}{"name": name},
		"spec":       map[string]interface{}{"workflow": map[string]interface{}{}},
	}
}

func withOperation(c *crate.Crate, line string) *crate.Crate {
	l := c.Lines[line]
	l.Operations = []map[string]interface{}{operationTemplate("backup")}
	c.Lines[line] = l
	return c
}

func TestRenderApplicationInstallsOperationsAfterTheirDefinitions(t *testing.T) {
	c := withOperation(fixtureCrate(), "v1")
	c.Placement = oam.PlacementHub
	app, err := RenderApplication(c, "team-a", nil)
	require.NoError(t, err)

	ops := tier(t, app, "s3-v1-ops")
	require.NotNil(t, ops)
	assert.Equal(t, []interface{}{"s3-v1-defs"}, ops["dependsOn"])
	require.Len(t, tierObjects(ops), 1)
	got := tierObjects(ops)[0].(map[string]interface{})
	meta := got["metadata"].(map[string]interface{})
	assert.Equal(t, "s3-v1-backup", meta["name"])
	assert.Equal(t, "team-a", meta["namespace"])
	assert.Equal(t, map[string]interface{}{types.LabelDefinitionCrate: "s3", types.LabelDefinitionCrateAPIVersion: "v1",
		types.LabelDefinitionName: "backup", oam.LabelAddonName: "s3"}, meta["labels"])
	assert.Equal(t, "s3-v1-backup", meta["annotations"].(map[string]interface{})[types.AnnoDefinitionCrateFullName])
	assert.Equal(t, map[string]interface{}{"workflow": map[string]interface{}{}}, got["spec"], "a template has no field for its crate")

	assert.Equal(t, "backup", c.Lines["v1"].Operations[0]["metadata"].(map[string]interface{})["name"], "the fetched crate is left as it was")
}

func TestRenderApplicationWithNoOperationsHasNoSuchTier(t *testing.T) {
	app, err := RenderApplication(fixtureCrate(), "", nil)
	require.NoError(t, err)
	assert.Nil(t, tier(t, app, "s3-v1-ops"))
}

func TestRenderApplicationPutsOperationsOnTheHubWhenPartitioned(t *testing.T) {
	app, err := RenderApplication(withOperation(storeCrate(true), "v1"), "", nil)
	require.NoError(t, err)
	assert.Contains(t, stepPlan(t, app), plannedStep{"deploy-crate-v1-operations", "crate-hub", []interface{}{"store-v1-ops"},
		[]interface{}{"deploy-crate-v1-definitions"}})
	assert.NotContains(t, componentNames(t, app), "store-v2-ops")
}

// What an installed crate Application says of its operations renders again to
// the same tier while its line is used.
func TestRenderCrateKeepsADroppedLinesOperations(t *testing.T) {
	previous := fixtureCrate()
	previous.Lines = map[string]crate.Line{"v0": {APIVersion: "v0", Enabled: true, Definitions: []map[string]interface{}{definition("bucket")}}}
	last, err := RenderApplication(withOperation(previous, "v0"), "", nil)
	require.NoError(t, err)
	held := tierObjects(tier(t, last, "s3-v0-defs"))[0].(map[string]interface{})

	operations := InstalledOperations(last, "s3")
	require.Len(t, operations, 1)
	assert.Equal(t, "backup", operations[0].Member)
	assert.Equal(t, "v0", operations[0].Line)
	assert.Empty(t, InstalledOperations(map[string]interface{}{}, "s3"))

	r := &rendererImpl{clusterFn: hubCluster, fetchFn: func(context.Context, string, string, string) (*crate.Crate, error) { return fixtureCrate(), nil },
		installedFn: func(context.Context, string) ([]crate.Installed, error) {
			return append([]crate.Installed{{Line: "v0", Member: "bucket", Object: held, Used: true}}, operations...), nil
		}}
	res, err := r.RenderCrate(context.Background(), api.CrateRequest{Crate: "s3", Version: "1.0.0"})
	require.NoError(t, err)
	assert.Equal(t, tierObjects(tier(t, last, "s3-v0-ops")), tierObjects(tier(t, res.Application, "s3-v0-ops")))
}

// dispatching is a template with a step that dispatches template, and one of type typ where that is given.
func dispatching(name, template, typ string) map[string]interface{} {
	steps := []interface{}{map[string]interface{}{"name": "each", "type": "dispatch-operations", "properties": map[string]interface{}{"template": template}}}
	if typ != "" {
		steps = append(steps, map[string]interface{}{"name": "also", "type": typ})
	}
	t := operationTemplate(name)
	t["spec"] = map[string]interface{}{"workflow": map[string]interface{}{"steps": steps}}
	return t
}

func linesWithOperations(lines map[string][]map[string]interface{}) *crate.Crate {
	c := fixtureCrate()
	c.Placement = oam.PlacementHub
	c.Auxiliary = nil
	c.Lines = map[string]crate.Line{}
	for v, operations := range lines {
		c.Lines[v] = crate.Line{APIVersion: v, Enabled: true, Definitions: []map[string]interface{}{definition("bucket")}, Operations: operations}
	}
	return c
}

func tierNames(c map[string]interface{}) []string {
	var out []string
	for _, o := range tierObjects(c) {
		out = append(out, o.(map[string]interface{})["metadata"].(map[string]interface{})["name"].(string))
	}
	return out
}

// The webhook refuses a template that dispatches one that is not there yet.
func TestRenderApplicationInstallsADispatchedTemplateFirst(t *testing.T) {
	c := linesWithOperations(map[string][]map[string]interface{}{
		"v1": {dispatching("all", "s3/v1/backup", ""), operationTemplate("backup"), dispatching("every", "s3-v1-all", "")},
		"v2": {dispatching("move", "s3/v1/all", "s3/v1/bucket@v1"), operationTemplate("check")},
		"v3": {dispatching("elsewhere", "gcs/v1/backup", "s3/v9/copy")},
	})
	app, err := RenderApplication(c, "", nil)
	require.NoError(t, err)

	for name, want := range map[string]struct {
		operations []string
		after      []interface{}
	}{
		"s3-v1-ops":   {[]string{"s3-v1-backup"}, []interface{}{"s3-v1-defs"}},
		"s3-v1-ops-2": {[]string{"s3-v1-all"}, []interface{}{"s3-v1-defs", "s3-v1-ops"}},
		"s3-v1-ops-3": {[]string{"s3-v1-every"}, []interface{}{"s3-v1-defs", "s3-v1-ops-2"}},
		"s3-v2-ops":   {[]string{"s3-v2-check"}, []interface{}{"s3-v2-defs"}},
		"s3-v2-ops-2": {[]string{"s3-v2-move"}, []interface{}{"s3-v1-defs", "s3-v1-ops-2", "s3-v2-defs"}},
		"s3-v3-ops":   {[]string{"s3-v3-elsewhere"}, []interface{}{"s3-v3-defs"}},
	} {
		got := tier(t, app, name)
		require.NotNil(t, got, name)
		assert.Equal(t, want.operations, tierNames(got), name)
		assert.Equal(t, want.after, got["dependsOn"], name)
	}
	assert.Len(t, InstalledOperations(app, "s3"), 6, "each is read back, whichever tier it is in")

	c.Placement = oam.PlacementRuntime
	app, err = RenderApplication(c, "", nil)
	require.NoError(t, err)
	assert.Contains(t, stepPlan(t, app), plannedStep{"deploy-crate-v2-operations-2", "crate-hub", []interface{}{"s3-v2-ops-2"},
		[]interface{}{"deploy-crate-v1-definitions", "deploy-crate-v1-operations-2", "deploy-crate-v2-definitions"}})
	assert.Len(t, InstalledOperations(app, "s3"), 6)
}

func TestRenderApplicationRefusesOperationsThatDispatchEachOther(t *testing.T) {
	_, err := RenderApplication(linesWithOperations(map[string][]map[string]interface{}{
		"v1": {dispatching("one", "s3/v1/two", ""), dispatching("two", "s3/v1/one", "")},
	}), "", nil)
	assert.EqualError(t, err, "render crate s3: operation s3/v1/one dispatches s3/v1/two, which dispatches s3/v1/one again, which would never end")
}

func TestRenderApplicationNamesAnOperationItCannotRead(t *testing.T) {
	broken := operationTemplate("backup")
	broken["spec"] = map[string]interface{}{"workflow": "none"}
	_, err := RenderApplication(linesWithOperations(map[string][]map[string]interface{}{"v1": {broken}}), "", nil)
	assert.ErrorContains(t, err, "render crate s3: operation s3/v1/backup: ")
}
