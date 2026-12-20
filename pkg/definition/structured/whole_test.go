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
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/definition"
)

// A definition whose parameter is one type stores it as the legacy
// parameter, as written, with its description as the doc comment, and reads
// what a user sets as parameter.value.
func TestWholeParameter(t *testing.T) {
	def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.NoError(t, def.FromCUEString(`
import "vela/definition"
labels: definition.#Trait & {
	description: "x"
	parameter: {
		type:        [string]: string | null
		description: "the labels to set; null removes one"
	}
	patch: metadata: labels: {for k, v in parameter.value {(k): v}}
}`, nil))
	tmpl, _, err := unstructured.NestedString(def.Object, "spec", "schematic", "cue", "template")
	require.NoError(t, err)
	require.Contains(t, tmpl, "// the labels to set; null removes one\nparameter: {\n\t[string]: string | null\n}\n")

	v := cuecontext.New().CompileString(tmpl + "\nparameter: {app: \"web\", gone: null}\ncontext: {...}\n")
	require.NoError(t, v.Err())
	var labels map[string]any
	require.NoError(t, v.LookupPath(cue.ParsePath("patch.metadata.labels")).Decode(&labels))
	require.Equal(t, map[string]any{"app": "web", "gone": nil}, labels)
}

// A definition's parameter is named fields or one type, not both.
func TestWholeParameterWithParams(t *testing.T) {
	def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	err := def.FromCUEString(`
import "vela/definition"
d: definition.#Trait & {
	description: "x"
	params: replicas: {type: int, default: 1}
	parameter: type: {...}
	patch: spec: replicas: params.replicas.value
}`, nil)
	require.ErrorContains(t, err, "params and parameter are both set")
}

// A let nothing reads is refused by name, in every role; CUE would report it
// for most, and panic validating a policy.
func TestUnreadLetRefused(t *testing.T) {
	for role, body := range map[string]string{
		"#Policy":    `output: {apiVersion: "v1", kind: "ConfigMap"}`,
		"#Trait":     `appliesTo: ["*"], patch: metadata: annotations: a: "b"`,
		"#Component": `workload: {definition: {apiVersion: "v1", kind: "ConfigMap"}, resource: {apiVersion: "v1", kind: "ConfigMap"}}`,
	} {
		for _, at := range []string{"\tlet outputs = {for comp, a in context.artifacts {(comp): a}}\n", "\tmeta: {let unused = 1}\n"} {
			def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
			err := def.FromCUEString("import \"vela/definition\"\np: definition."+role+" & {\n\tdescription: \"x\"\n"+at+"\t"+body+"\n}", nil)
			require.ErrorContains(t, err, "is never read", role)
		}
	}
}
