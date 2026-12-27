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

package structured_test

import (
	"context"
	"os"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// compileUnresolved compiles a definition against the workflow packages
// without calling them.
func compileUnresolved(s string) (cue.Value, error) {
	return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
}

// roundTrip converts a legacy definition to a member and synthesizes it back:
// the member's source, and the legacy definition it comes to.
func roundTrip(t *testing.T, legacy string) (member, synthesized string) {
	t.Helper()
	member, err := structured.FromLegacy(legacy)
	require.NoError(t, err)
	d, ok, err := structured.Read(member, compileUnresolved)
	require.NoError(t, err)
	require.True(t, ok)
	synthesized, err = structured.Synthesize(d)
	require.NoError(t, err)
	return member, synthesized
}

// A step that is safe to run again says so as idempotent, which an Operation
// reads from its WorkflowStepDefinition's attributes.
func TestStepIdempotentRoundTrips(t *testing.T) {
	member, legacy := roundTrip(t, `
"x": {type: "workflow-step", description: "x", attributes: idempotent: true}
template: {
	parameter: {}
}`)
	require.Regexp(t, `\n\tidempotent:\s+true\n`, member)
	require.Contains(t, legacy, `"idempotent":true`)
}

// The planes a component or trait needs of a cluster are its requirements.
func TestRequirementsRoundTrip(t *testing.T) {
	for _, typ := range []string{"component", "trait"} {
		t.Run(typ, func(t *testing.T) {
			body := `output: {apiVersion: "v1", kind: "ConfigMap"}`
			attrs := `workload: definition: {apiVersion: "v1", kind: "ConfigMap"}, `
			if typ == "trait" {
				body, attrs = `patch: metadata: labels: x: "y"`, `appliesToWorkloads: ["*"], `
			}
			member, legacy := roundTrip(t, `
"x": {type: "`+typ+`", description: "x", attributes: {`+attrs+`requirements: planes: ["serving"]}}
template: {
	`+body+`
	parameter: {}
}`)
			require.Contains(t, member, `requirements: {"planes": ["serving"]}`)
			require.Contains(t, legacy, `"requirements":{"planes":["serving"]}`)
		})
	}
}

func lookupString(t *testing.T, v cue.Value, path string) string {
	t.Helper()
	s, err := v.LookupPath(cue.ParsePath(path)).String()
	require.NoError(t, err, path)
	return s
}

// A composition component keeps its type and its #apply, #read and #delete
// through conversion: the member declares them as definitions, and the legacy
// form it synthesizes has them as the definitions the composition engine runs.
func TestCompositionRoundTrips(t *testing.T) {
	src, err := os.ReadFile("../cuetest/testdata/compositions/thing.cue")
	require.NoError(t, err)
	member, legacy := roundTrip(t, string(src))
	require.Regexp(t, `\n\ttype:\s+"composition"\n`, member)
	require.Contains(t, legacy, `"type":"composition"`)
	for _, d := range []string{"#apply", "#read", "#delete"} {
		require.Regexp(t, `\n\t`+d+`: `, member)
		require.Regexp(t, `\n`+d+`: _def\.`+d+`\n`, legacy)
	}
}

// A composition decompiles to code in every SDK, and each publishes what Go
// does: a member that synthesizes the #apply, #read and #delete it was.
func TestCompositionDecompiles(t *testing.T) {
	src, err := os.ReadFile("../cuetest/testdata/compositions/thing.cue")
	require.NoError(t, err)
	code, err := structured.DecompileLegacy(string(src), packageBindings(t))
	require.NoError(t, err)
	require.Empty(t, code.Raw, "decompiles through the raw escape")
	docs := publishedDocs(t, map[string]*structured.SDKCode{"thing": code})

	member, err := structured.FromJSON(docs["go"]["thing"])
	require.NoError(t, err)
	d, ok, err := structured.Read(member, compileUnresolved)
	require.NoError(t, err)
	require.True(t, ok)
	legacy, err := structured.Synthesize(d)
	require.NoError(t, err)
	for _, def := range []string{"#apply", "#read", "#delete"} {
		require.Regexp(t, `\n`+def+`: _def\.`+def+`\n`, legacy)
	}
	for _, lang := range sdkLanguages[1:] {
		doc, ok := docs[lang]["thing"]
		require.True(t, ok, "%s published nothing", lang)
		require.True(t, sameDefinition(t, lang, docs["go"]["thing"], doc), "%s published a different definition from Go", lang)
	}
}
