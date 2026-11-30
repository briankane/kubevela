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
	"github.com/oam-dev/kubevela/pkg/definition"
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
			require.NoError(t, err)
			require.Equal(t, want.Warnings, warnings[:len(want.Warnings)])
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
			"condition": l.Condition, "definitions": defs}
	}
	return map[string]any{"name": c.Name, "version": c.Version, "description": c.Description,
		"placement": c.Placement, "auxiliary": c.Auxiliary, "lines": lines}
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

// memberMeta is a definition's description, alias and user labels and
// annotations, from a legacy object's metadata or a v2 one's header.
func memberMeta(obj map[string]interface{}) map[string]any {
	out := map[string]any{}
	if obj["kind"] == "Definition" {
		spec, _ := obj["spec"].(map[string]interface{})
		bs, _ := json.Marshal(spec["header"])
		var h struct {
			Description, Alias  string
			Labels, Annotations map[string]string
		}
		_ = json.Unmarshal(bs, &h)
		bare := func(m map[string]string) map[string]string {
			got := map[string]string{}
			for k, v := range m {
				got[strings.TrimPrefix(k, definition.UserPrefix)] = v
			}
			return nonEmpty(got)
		}
		out["description"], out["alias"] = h.Description, h.Alias
		out["labels"], out["annotations"] = bare(h.Labels), bare(h.Annotations)
		return out
	}
	u := unstructured.Unstructured{Object: obj}
	// A legacy header carries a user key without its prefix, and any other
	// key naming oam.dev as it is.
	user := func(m map[string]string) map[string]string {
		got := map[string]string{}
		for k, v := range m {
			switch {
			case k == definition.DescriptionKey || k == definition.AliasKey:
			case strings.HasPrefix(k, definition.UserPrefix):
				got[strings.TrimPrefix(k, definition.UserPrefix)] = v
			case strings.Contains(k, "oam.dev"):
				got[k] = v
			}
		}
		return nonEmpty(got)
	}
	out["description"], out["alias"] = u.GetAnnotations()[definition.DescriptionKey], u.GetAnnotations()[definition.AliasKey]
	out["labels"], out["annotations"] = user(u.GetLabels()), user(u.GetAnnotations())
	return out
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

// A YAML definition carries the metadata a CUE one can: its description,
// alias, user keys, and any key naming oam.dev. Only the rest is dropped,
// with a warning.
func TestYAMLDefinitionCarriesOAMMetadata(t *testing.T) {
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
	require.Len(t, warnings, 2)
	require.Contains(t, warnings[0], "annotation cloud-resource/identifier is not carried")
	require.Contains(t, warnings[1], "label type is not carried")
	c, err := ReadDocument(doc)
	require.NoError(t, err)
	meta := memberMeta(c.Lines["v1"].Definitions[0])
	require.Equal(t, map[string]string{"definition.oam.dev/redispatch-on-workflow-run": "true"}, meta["annotations"])
	require.Equal(t, map[string]string{"ui-hidden": "true"}, meta["labels"])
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
