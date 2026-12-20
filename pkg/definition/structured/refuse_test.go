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

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/definition"
)

// Mistakes today's format accepts in silence are refused.
func TestRefused(t *testing.T) {
	cases := map[string]struct{ src, want string }{
		"a misspelt header field": {`
import "vela/definition"
d: definition.#Trait & {
	descripton: "x"
	params: {}
}`, "descripton"},
		"a misspelt parameter field": {`
import "vela/definition"
d: definition.#Trait & {
	description: "x"
	params: n: {type: int, desription: "x"}
}`, "desription"},
		"a default outside its type": {`
import "vela/definition"
d: definition.#Trait & {
	description: "x"
	params: n: {type: int & >0, default: 0}
}`, "out of bound"},
		"a misspelt output field": {`
import "vela/definition"
d: definition.#Component & {
	description: "x"
	params: {}
	workload: resource: {apiVersion: "v1", kind: "ConfigMap"}
	outputs: o: {resouce: {apiVersion: "v1", kind: "Secret"}}
}`, "resouce"},
		"a parameter read that nothing declares": {`
import "vela/definition"
d: definition.#Trait & {
	description: "x"
	params: replicas: {type: int}
	patch: spec: replicas: params.replcas.value
}`, `params.replcas: read, but no parameter is declared by that name`},
	}
	{
		for name, c := range cases {
			t.Run(name, func(t *testing.T) {
				def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
				require.ErrorContains(t, def.FromCUEString(c.src, nil), c.want)
			})
		}
	}
}

// Reads of params that are not the definition's own parameters are left to CUE.
func TestParamReadsAccepted(t *testing.T) {
	cases := map[string]string{
		"a nested field named params": `
import "vela/definition"
d: definition.#Trait & {
	description: "x"
	params: n: {type: int}
	patch: spec: {params: other: 1, v: params.other}
}`,
		"a loop variable named params": `
import "vela/definition"
d: definition.#Trait & {
	description: "x"
	params: n: {type: int}
	patch: spec: list: [for params in [{a: 1}] {params.a}]
}`,
		"a definition that extends another, whose parameters it may read": `
import "vela/definition"
d: definition.#Trait & {
	description: "x"
	extends: "base"
	params: n: {type: int}
	patch: spec: v: params.fromBase.value
}`,
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
			require.NoError(t, def.FromCUEString(src, nil))
		})
	}
}

// A parameter typed _ takes a value of any type, set or read.
func TestAnyTypedParam(t *testing.T) {
	def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.NoError(t, def.FromCUEString(`
import "vela/definition"
d: definition.#Trait & {
	description: "x"
	params: extra: {type: _, optional: true}
	patch: spec: {if params.extra.value != _|_ {extra: params.extra.value}}
}`, nil))
}
