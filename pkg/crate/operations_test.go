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

package crate

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const backupTemplate = `apiVersion: core.oam.dev/v2alpha1
kind: OperationTemplate
metadata: {name: backup}
spec:
  workflow:
    steps: [{name: dump, type: pg/v1/dump}]
`

// operationsFS is crate pg, whose line v1 has a database, a dump step and
// what files adds.
func operationsFS(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{
		"_crate.cue":                   {Data: []byte("crate: \"pg\"\nversion: \"1.0.0\"\n")},
		"v1/_version.cue":              {Data: []byte("apiVersion: \"v1\"\n")},
		"v1/definitions/database.yaml": {Data: []byte("apiVersion: core.oam.dev/v1beta1\nkind: ComponentDefinition\nmetadata: {name: database}\n")},
		"v1/definitions/dump.yaml":     {Data: []byte("apiVersion: core.oam.dev/v1beta1\nkind: WorkflowStepDefinition\nmetadata: {name: dump}\n")},
	}
	for p, content := range files {
		fsys[p] = &fstest.MapFile{Data: []byte(content)}
	}
	return fsys
}

func operationNames(l Line) []string {
	var out []string
	for _, o := range l.Operations {
		out = append(out, memberName(o))
	}
	return out
}

func TestParseCrateReadsALinesOperations(t *testing.T) {
	parsed, err := ParseCrate(operationsFS(map[string]string{
		"v1/operations/backup.yaml": backupTemplate + "---\n" + `{apiVersion: core.oam.dev/v2alpha1, kind: OperationTemplate, metadata: {name: restore}}`,
		"v1/operations/audit.cue":   `{apiVersion: "core.oam.dev/v2alpha1", kind: "OperationTemplate", metadata: name: "audit"}`,
		"v1/operations/old/x.yaml":  backupTemplate,
	}))
	require.NoError(t, err)
	line := parsed.Lines["v1"]
	assert.Equal(t, []string{"audit", "backup", "restore"}, operationNames(line))
	assert.Len(t, line.Definitions, 2, "a template is not one of the line's definitions")
	assert.Equal(t, []string{"v1/operations/old is not read; operations/ does not recurse into sub-folders"}, parsed.Warnings)

	parsed, err = ParseCrate(operationsFS(nil))
	require.NoError(t, err)
	assert.Empty(t, parsed.Lines["v1"].Operations)
}

func TestParseCrateRefusesATemplateInTheWrongPlace(t *testing.T) {
	const where = "an OperationTemplate goes in its line's operations/ folder, such as v1/operations/"
	for name, tc := range map[string]struct {
		path, content, want string
	}{
		"the line's definitions":     {"v1/definitions/backup.yaml", backupTemplate, "v1/definitions/backup.yaml: " + where},
		"the line's auxiliary":       {"v1/auxiliary/backup.yaml", backupTemplate, "v1/auxiliary/backup.yaml: " + where},
		"the line's hub auxiliary":   {"v1/auxiliary/hub/backup.yaml", backupTemplate, "v1/auxiliary/hub/backup.yaml: " + where},
		"the crate's auxiliary":      {"auxiliary/backup.yaml", backupTemplate, "auxiliary/backup.yaml: " + where},
		"a definition in operations": {"v1/operations/x.yaml", "{apiVersion: core.oam.dev/v1beta1, kind: TraitDefinition, metadata: {name: x}}", "v1/operations/x.yaml holds a TraitDefinition; operations/ takes OperationTemplates only"},
		"a template with no name":    {"v1/operations/x.yaml", "{apiVersion: core.oam.dev/v2alpha1, kind: OperationTemplate}", "operation template in v1/operations/x.yaml has an empty metadata.name"},
		"another file type":          {"v1/operations/x.txt", "x", "v1/operations/x.txt"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ParseCrate(operationsFS(map[string]string{tc.path: tc.content}))
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}

	_, err := ParseCrate(operationsFS(map[string]string{"v1/operations/a.yaml": backupTemplate, "v1/operations/b.yaml": backupTemplate}))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "v1/operations/b.yaml: the line already has an operation backup")
}

// An operation is selected as any member of its line is.
func TestDecideNarrowsOperations(t *testing.T) {
	parsed, err := ParseCrate(operationsFS(map[string]string{"v1/operations/backup.yaml": backupTemplate}))
	require.NoError(t, err)
	for _, key := range []string{"v1/backup", "*/backup"} {
		decided, err := Decide(context.Background(), parsed, Install{Definitions: map[string]bool{key: false}}, nil)
		require.NoError(t, err)
		assert.Empty(t, decided.Lines["v1"].Operations, key)
		assert.Len(t, decided.Lines["v1"].Definitions, 2, key)
	}
	assert.Len(t, parsed.Lines["v1"].Operations, 1, "the parsed crate is left as it was")

	_, err = Decide(context.Background(), parsed, Install{Definitions: map[string]bool{"v1/restore": false}}, nil)
	require.Error(t, err)
	assert.Equal(t, "crate pg line v1 has no member restore; it has backup, database, dump", err.Error())
}

// A line the crate dropped that Applications still use keeps its operations
// beside its definitions.
func TestKeepInstalledKeepsADroppedLinesOperations(t *testing.T) {
	decided := &Crate{Name: "kit", Version: "2.0.0", Lines: map[string]Line{
		"v2": {APIVersion: "v2", Enabled: true, Definitions: []map[string]interface{}{keepDef("a")}},
	}}
	backup := installedDef("kit", "v1", "backup", nil)
	backup["kind"] = "OperationTemplate"
	installed := []Installed{
		{Line: "v1", Member: "a", Used: true, Object: installedDef("kit", "v1", "a", nil)},
		{Line: "v1", Member: "backup", Operation: true, Object: backup},
	}
	v1 := KeepInstalled(decided, installed, "kit@2.0.0").Lines["v1"]
	assert.Equal(t, []string{"a"}, members(v1))
	require.Equal(t, []string{"backup"}, operationNames(v1))
	label, _ := deprecatedMark(v1.Operations[0])
	assert.Empty(t, label, "a template has no lifecycle to mark")

	installed[0].Used = false
	assert.NotContains(t, KeepInstalled(decided, installed, "kit@2.0.0").Lines, "v1")
}
