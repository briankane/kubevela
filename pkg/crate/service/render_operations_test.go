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
		[]interface{}{"deploy-crate-hub", "deploy-crate-runtime", "deploy-crate-v1-hub", "deploy-crate-v1-runtime", "deploy-crate-v1-definitions"}})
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
