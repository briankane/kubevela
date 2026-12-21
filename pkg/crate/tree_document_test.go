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

package crate

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/crate/crategen"
	"github.com/oam-dev/kubevela/pkg/cue/condition"
)

// crateTrees are the crate trees in this repo, by path from here.
func crateTrees(t *testing.T) []string {
	var dirs []string
	for _, root := range []string{"../../test", "../../docs/examples"} {
		require.NoError(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && d.Name() == "_crate.cue" {
				dirs = append(dirs, filepath.Dir(p))
			}
			return err
		}))
	}
	require.NotEmpty(t, dirs)
	return dirs
}

// Every crate tree is a crate document that reads as the crate the tree
// parses to; a tree that does not parse is refused with the parser's error.
func TestTreeDocument(t *testing.T) {
	for _, dir := range crateTrees(t) {
		t.Run(strings.TrimPrefix(dir, "../../"), func(t *testing.T) {
			fsys := os.DirFS(dir)
			want, wantErr := ParseCrate(fsys)
			doc, warnings, err := TreeDocument(fsys)
			if wantErr != nil {
				require.EqualError(t, err, wantErr.Error())
				return
			}
			if want.DefKit != nil {
				require.ErrorContains(t, err, "is a DefKit crate")
				return
			}
			require.NoError(t, err)
			require.Equal(t, len(want.Warnings), len(warnings[:len(want.Warnings)]))
			for i, w := range want.Warnings {
				require.Equal(t, w, warnings[i])
			}
			for _, w := range warnings[len(want.Warnings):] {
				require.Contains(t, w, "is not carried")
			}
			got, err := ReadDocument(doc)
			require.NoError(t, err, string(doc))
			require.Equal(t, crateShape(want), crateShape(got))
		})
	}
}

// crateShape is what a crate installs, its definitions by name, type and
// the metadata a definition carries: a tree's are legacy X-Definitions and a
// document's v2 ones.
func crateShape(c *Crate) map[string]any {
	lines := map[string]any{}
	for v, l := range c.Lines {
		defs := make([]any, 0, len(l.Definitions))
		for _, d := range l.Definitions {
			defs = append(defs, map[string]any{"name": nameOf(d), "type": memberType(d), "metadata": memberMeta(d)})
		}
		lines[v] = map[string]any{"enabled": l.Enabled, "placement": l.Placement, "auxiliary": l.Auxiliary,
			"condition": conditionText(l.Condition), "definitions": defs}
	}
	return map[string]any{"name": c.Name, "version": c.Version, "description": c.Description,
		"placement": c.Placement, "auxiliary": c.Auxiliary, "condition": conditionText(c.Condition), "lines": lines}
}

// conditionText is what a condition says, empty for none.
func conditionText(c *condition.File) string {
	if c == nil {
		return ""
	}
	return c.Source()
}

// memberType is a definition's type, component, trait and so on, whether it
// is a legacy X-Definition or a v2 one.
func memberType(obj map[string]interface{}) string {
	if obj["kind"] == "Definition" {
		spec, _ := obj["spec"].(map[string]interface{})
		role, _ := spec["role"].(string)
		return roleKind(role)
	}
	kind, _ := obj["kind"].(string)
	return map[string]string{"ComponentDefinition": "component", "TraitDefinition": "trait",
		"PolicyDefinition": "policy", "WorkflowStepDefinition": "workflow-step"}[kind]
}

// memberMeta is the labels and annotations a definition installs with,
// legacy or v2.
func memberMeta(obj map[string]interface{}) map[string]any {
	u := unstructured.Unstructured{Object: obj}
	return map[string]any{"labels": nonEmpty(u.GetLabels()), "annotations": nonEmpty(u.GetAnnotations())}
}

func nonEmpty(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	return m
}

// A definition with no parameters is stored with an empty params list: the
// Definition CRD requires the field, and refuses it null.
func TestParamlessDefinitionStoresEmptyParams(t *testing.T) {
	src := "import \"vela/definition\"\n\n\"labeler\": definition.#Trait & {\n\tpatch: metadata: labels: tier: \"gold\"\n}\n"
	raw, err := json.Marshal(src)
	require.NoError(t, err)
	doc, err := json.Marshal(Document{Crate: "kit", Version: "1.0.0", Lines: []LineDocument{{APIVersion: "v1", Definitions: []json.RawMessage{raw}}}})
	require.NoError(t, err)
	c, err := ReadDocument(doc)
	require.NoError(t, err)
	spec := c.Lines["v1"].Definitions[0]["spec"].(map[string]interface{})
	require.Equal(t, []interface{}{}, spec["params"])
}

// shippedMembers are the shipped definitions, to draw generated crates from.
func shippedMembers(t *testing.T) []crategen.Member {
	files, err := filepath.Glob("../../vela-templates/definitions/internal/*/*.cue")
	require.NoError(t, err)
	var out []crategen.Member
	for _, f := range files {
		if strings.HasSuffix(f, "_test.cue") {
			continue
		}
		bs, err := os.ReadFile(f)
		require.NoError(t, err)
		out = append(out, crategen.Member{Name: strings.TrimSuffix(filepath.Base(f), ".cue"), CUE: string(bs)})
	}
	require.NotEmpty(t, out)
	return out
}

// Generated trees convert as the written ones do: VELA_CRATE_GENERATED=<n>
// writes n trees from shipped definitions, each read as the same crate from
// its document as from the tree, or refused the same way.
func TestGeneratedTreeDocuments(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("VELA_CRATE_GENERATED"))
	if n == 0 {
		t.Skip("set VELA_CRATE_GENERATED=<count>")
	}
	pool := shippedMembers(t)
	refused := map[string]int{}
	for i := 0; i < n; i++ {
		seed := int64(i)
		t.Run(fmt.Sprintf("seed-%d", seed), func(t *testing.T) {
			dir := t.TempDir()
			_, err := crategen.Write(rand.New(rand.NewSource(seed)), dir, fmt.Sprintf("gen%d", seed), pool, crategen.Options{MaxLines: 4, MaxDefinitions: 4, MaxObjects: 3})
			require.NoError(t, err)
			fsys := os.DirFS(dir)
			want, wantErr := ParseCrate(fsys)
			doc, warnings, err := TreeDocument(fsys)
			if wantErr != nil {
				require.EqualError(t, err, wantErr.Error())
				refused[firstLine(wantErr.Error())]++
				return
			}
			require.NoError(t, err)
			require.Equal(t, len(want.Warnings), len(warnings[:len(want.Warnings)]))
			require.Subset(t, warnings, want.Warnings)
			got, err := ReadDocument(doc)
			require.NoError(t, err, string(doc))
			require.Equal(t, crateShape(want), crateShape(got))
		})
	}
	for why, k := range refused {
		t.Logf("%d refused by the tree parser: %s", k, why)
	}
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	return regexp.MustCompile(`gen\d+|v\d\w*|\d+`).ReplaceAllString(s, "#")
}

// A YAML definition carries its metadata whole: the labels and annotations
// are the object's, whatever their keys.
func TestYAMLDefinitionCarriesItsMetadata(t *testing.T) {
	dir := t.TempDir()
	for p, s := range map[string]string{
		"_crate.cue":      "crate: \"kit\"\nversion: \"1.0.0\"\n",
		"v1/_version.cue": "apiVersion: \"v1\"\n",
		"v1/definitions/w.yaml": `apiVersion: core.oam.dev/v1beta1
kind: ComponentDefinition
metadata:
  name: w
  annotations:
    definition.oam.dev/description: A w.
    definition.oam.dev/alias: W
    definition.oam.dev/redispatch-on-workflow-run: "true"
    cloud-resource/identifier: id
  labels:
    custom.definition.oam.dev/ui-hidden: "true"
    type: terraform
spec:
  workload:
    type: autodetects.core.oam.dev
  schematic:
    cue:
      template: |
        output: {apiVersion: "v1", kind: "ConfigMap"}
        parameter: {}
`,
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600))
	}
	doc, warnings, err := TreeDocument(os.DirFS(dir))
	require.NoError(t, err)
	require.Empty(t, warnings)
	c, err := ReadDocument(doc)
	require.NoError(t, err)
	meta := memberMeta(c.Lines["v1"].Definitions[0])
	require.Equal(t, map[string]string{
		"definition.oam.dev/description":                "A w.",
		"definition.oam.dev/alias":                      "W",
		"definition.oam.dev/redispatch-on-workflow-run": "true",
		"cloud-resource/identifier":                     "id",
	}, meta["annotations"])
	require.Equal(t, map[string]string{"custom.definition.oam.dev/ui-hidden": "true", "type": "terraform"}, meta["labels"])
	header, _, _ := unstructured.NestedMap(c.Lines["v1"].Definitions[0], "spec", "header")
	require.Equal(t, "W", header["alias"], "the alias annotation is the header's alias, as a CUE definition's alias is")
	require.NotContains(t, header["annotations"], "definition.oam.dev/alias")
}

// An object's numbers are kept as written: an integer past what a float
// holds stays that integer.
func TestTreeObjectsKeepTheirNumbers(t *testing.T) {
	dir := t.TempDir()
	for p, s := range map[string]string{
		"_crate.cue":           "crate: \"kit\"\nversion: \"1.0.0\"\n",
		"auxiliary/n.yaml":     "apiVersion: v1\nkind: ConfigMap\nmetadata:\n  name: num\nspec:\n  big: 9007199254740993\n  max: 9223372036854775807\n  half: 0.5\n",
		"v1/_version.cue":      "apiVersion: \"v1\"\n",
		"v1/definitions/w.cue": "\"w\": {\n\ttype: \"component\"\n\tattributes: workload: type: \"autodetects.core.oam.dev\"\n}\ntemplate: output: {apiVersion: \"v1\", kind: \"ConfigMap\"}\n",
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600))
	}
	c, err := ParseCrate(os.DirFS(dir))
	require.NoError(t, err)
	doc, _, err := TreeDocument(os.DirFS(dir))
	require.NoError(t, err)
	fromDoc, err := ReadDocument(doc)
	require.NoError(t, err)
	for _, c := range []*Crate{c, fromDoc} {
		spec := c.Auxiliary[0]["spec"].(map[string]interface{})
		require.Equal(t, int64(9007199254740993), spec["big"])
		require.Equal(t, int64(9223372036854775807), spec["max"])
		require.Equal(t, 0.5, spec["half"])
	}
}

// A tree's definitions install with the same labels and annotations from its
// document as from the tree: a CUE header's own keys under the user prefix, as
// the legacy reader puts them, and a YAML definition's verbatim, since they
// are the object's.
func TestTreeDocumentDefinitionsKeepTheTreesMetadata(t *testing.T) {
	dir := t.TempDir()
	for p, s := range map[string]string{
		"_crate.cue":      "crate: \"m\"\nversion: \"1.0.0\"\n",
		"v1/_version.cue": "apiVersion: \"v1\"\n",
		"v1/definitions/thing.cue": `"thing": {
	type: "component"
	description: "A thing."
	labels: {"ui-hidden": "true", "custom.definition.oam.dev/team": "a"}
	annotations: {"addon.oam.dev/ignore-without-component": "x", "plain": "y"}
	attributes: workload: type: "autodetects.core.oam.dev"
}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: x: parameter.x}
	parameter: x: *"d" | string
}
`,
		"v1/definitions/tf.yaml": "apiVersion: core.oam.dev/v1beta1\nkind: ComponentDefinition\nmetadata:\n  name: tf\n  annotations:\n    definition.oam.dev/description: Terraform.\n    cloud-resource/identifier: database_id\n    definition.oam.dev/verified: \"true\"\n  labels:\n    type: terraform\nspec:\n  workload:\n    type: autodetects.core.oam.dev\n  schematic:\n    cue:\n      template: |\n        output: {apiVersion: \"v1\", kind: \"ConfigMap\", data: x: parameter.x}\n        parameter: x: *\"d\" | string\n",
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600))
	}
	meta := func(defs []map[string]interface{}) map[string]interface{} {
		out := map[string]interface{}{}
		for _, d := range defs {
			m := d["metadata"].(map[string]interface{})
			out[m["name"].(string)] = map[string]interface{}{"labels": m["labels"], "annotations": m["annotations"]}
		}
		return out
	}
	tree, err := ParseCrateDir(dir)
	require.NoError(t, err)
	doc, warnings, err := TreeDocument(os.DirFS(dir))
	require.NoError(t, err)
	require.Empty(t, warnings)
	fromDoc, err := ReadDocument(doc)
	require.NoError(t, err)
	want := meta(tree.Lines["v1"].Definitions)
	require.Equal(t, map[string]interface{}{"type": "terraform"}, want["tf"].(map[string]interface{})["labels"], "the tree keeps a YAML definition's labels")
	require.Equal(t, want, meta(fromDoc.Lines["v1"].Definitions))
}

// A definition whose schematic is not CUE has no Definitions 2.0 form: the
// conversion refuses it, whether written as YAML or as CUE.
func TestNonCUESchematicHasNoV2Form(t *testing.T) {
	yamlDef := `apiVersion: core.oam.dev/v1beta1
kind: ComponentDefinition
metadata:
  name: aws-acm
  labels:
    type: terraform
spec:
  schematic:
    terraform:
      configuration: https://github.com/terraform-aws-modules/terraform-aws-acm.git
      type: remote
  workload:
    definition:
      apiVersion: terraform.core.oam.dev/v1beta1
      kind: Configuration
`
	_, err := LegacyMember("definitions/aws-acm.yaml", []byte(yamlDef))
	require.ErrorContains(t, err, "terraform")
	cueDef := `"aws-acm": {
	type: "component"
	attributes: {
		workload: definition: {apiVersion: "terraform.core.oam.dev/v1beta1", kind: "Configuration"}
		schematic: terraform: {configuration: "https://github.com/terraform-aws-modules/terraform-aws-acm.git", type: "remote"}
	}
}
template: {}
`
	_, err = LegacyMember("definitions/aws-acm.cue", []byte(cueDef))
	require.ErrorContains(t, err, "terraform")
}
