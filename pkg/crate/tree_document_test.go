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
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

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
		out["description"], out["alias"] = h.Description, h.Alias
		out["labels"], out["annotations"] = nonEmpty(h.Labels), nonEmpty(h.Annotations)
		return out
	}
	u := unstructured.Unstructured{Object: obj}
	user := func(m map[string]string) map[string]string {
		got := map[string]string{}
		for k, v := range m {
			if strings.HasPrefix(k, definition.UserPrefix) {
				got[strings.TrimPrefix(k, definition.UserPrefix)] = v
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
