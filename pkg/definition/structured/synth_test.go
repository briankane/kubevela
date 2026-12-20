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
	"encoding/json"
	"testing"

	"cuelang.org/go/cue"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// The failure classes the comprehension-built parameter had, each through the
// synthesizer.
const classes = `
import (
	"vela/definition"
	"encoding/json"
)

c: definition.#Component & {
	description: "c"
	params: {
		image: {type: string, required: true, description: "line one\nline two"}
		msg: {type: {title: string, text: string}, required: true}
		data: {type: {}, required: true}
		ns: {type: string, default: context.namespace, description: "namespace"}
		cpu: {type: number | string, default: 1, optional: true}
		port: {type: int, default: 80, hidden: true, description: "hidden port"}
	}
	workload: resource: {
		apiVersion: "v1"
		kind:       "ConfigMap"
		metadata: namespace: params.ns.value
		data: {
			image: params.image.value
			body:  json.Marshal(params.msg.value)
			if params.cpu.value != _|_ {cpu: "\(params.cpu.value)"}
		}
	}
}
`

func synthesized(t *testing.T) (*definition.Definition, string) {
	def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.NoError(t, def.FromCUEString(classes, nil))
	tmpl, _, err := unstructured.NestedString(def.Object, "spec", "schematic", "cue", "template")
	require.NoError(t, err)
	return def, tmpl
}

func render(t *testing.T, tmpl, parameter string) (cue.Value, error) {
	v, err := providers.DefaultCompiler.Get().CompileString(context.Background(),
		tmpl+"\nparameter: "+parameter+"\ncontext: {name: \"shop\", namespace: \"prod\"}\n")
	if err != nil {
		return v, err
	}
	return v, v.LookupPath(cue.ParsePath("output")).Validate(cue.Concrete(true))
}

func TestSynthesizedClasses(t *testing.T) {
	_, tmpl := synthesized(t)

	t.Run("a value keeps its type's field order", func(t *testing.T) {
		// The engine hands properties over sorted; the type's order wins.
		v, err := render(t, tmpl, `{image: "nginx", msg: {text: "hi", title: "T"}, data: {x: 1}}`)
		require.NoError(t, err)
		body, err := v.LookupPath(cue.ParsePath("output.data.body")).String()
		require.NoError(t, err)
		require.Equal(t, `{"title":"T","text":"hi"}`, body)
	})

	t.Run("an empty struct type stays open", func(t *testing.T) {
		_, err := render(t, tmpl, `{image: "nginx", msg: {text: "", title: ""}, data: {anything: 1}}`)
		require.NoError(t, err)
	})

	t.Run("an optional parameter with a default is absent until set", func(t *testing.T) {
		v, err := render(t, tmpl, `{image: "nginx", msg: {text: "", title: ""}, data: {}}`)
		require.NoError(t, err)
		require.False(t, v.LookupPath(cue.ParsePath("output.data.cpu")).Exists())
		v, err = render(t, tmpl, `{image: "nginx", msg: {text: "", title: ""}, data: {}, cpu: 2}`)
		require.NoError(t, err)
		cpu, _ := v.LookupPath(cue.ParsePath("output.data.cpu")).String()
		require.Equal(t, "2", cpu)
	})

	t.Run("a default read from the context applies", func(t *testing.T) {
		v, err := render(t, tmpl, `{image: "nginx", msg: {text: "", title: ""}, data: {}}`)
		require.NoError(t, err)
		ns, _ := v.LookupPath(cue.ParsePath("output.metadata.namespace")).String()
		require.Equal(t, "prod", ns)
	})

	t.Run("an unset required parameter is its type, as today", func(t *testing.T) {
		_, err := render(t, tmpl, `{msg: {text: "", title: ""}, data: {}}`)
		require.ErrorContains(t, err, "incomplete value string")
	})

	t.Run("the published schema", func(t *testing.T) {
		s, err := schema.ParsePropertiesToSchema(context.Background(), tmpl)
		require.NoError(t, err)
		bs, _ := json.Marshal(s)
		var got struct {
			Required   []string `json:"required"`
			Properties map[string]struct {
				Description string `json:"description"`
				Default     any    `json:"default"`
			} `json:"properties"`
		}
		require.NoError(t, json.Unmarshal(bs, &got))
		require.Equal(t, "line one\nline two", got.Properties["image"].Description, "multi-line description kept")
		require.Equal(t, "hidden port", got.Properties["port"].Description, "+ignore does not leak")
		require.ElementsMatch(t, []string{"image", "msg", "data", "ns", "port"}, got.Required, "context default stays required; optional stays optional")
		require.EqualValues(t, 1, got.Properties["cpu"].Default)
	})
}
