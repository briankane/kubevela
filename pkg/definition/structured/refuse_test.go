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
	"github.com/oam-dev/kubevela/pkg/definition/structured"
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
	}
	for _, mode := range []structured.Strategy{structured.Lowering, structured.Conversion} {
		structured.Mode = mode
		for name, c := range cases {
			t.Run(name, func(t *testing.T) {
				def := &definition.Definition{Unstructured: unstructured.Unstructured{}}
				require.ErrorContains(t, def.FromCUEString(c.src, nil), c.want)
			})
		}
	}
	structured.Mode = structured.Lowering
}
