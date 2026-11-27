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
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// Each legacy definition decompiles with every part written as an SDK term,
// and what each SDK publishes from that code renders as the original does.
func TestLegacyDecompilesToTerms(t *testing.T) {
	cases := map[string]struct {
		kind, src string
		params    []string
		// contains is text the stored template keeps, where nothing renders.
		contains []string
	}{
		"negative-numbers": {kind: "component", params: []string{`{}`}, src: `
"negative-numbers": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", spec: {factor: -1, bracketed: (-1), ratio: -0.5}}
	parameter: {}
}`},
		// The type may come after the bounds on it.
		"type-after-bounds": {kind: "component", params: []string{`{}`, `{port: 2000}`, `{port: 80}`}, src: `
"type-after-bounds": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: port: "\(parameter.port)"}
	parameter: port: *0 | >=1024 & <=65535 & int
}`},
		"not-equal": {kind: "component", params: []string{`{name: "a"}`, `{name: ""}`}, src: `
"not-equal": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: name: parameter.name}
	parameter: name: string & !=""
}`},
		"sized-numbers": {kind: "component", params: []string{`{m: 1}`, `{m: 1, n: null}`, `{m: 1, n: 7, b: 255, f: 1.5}`, `{m: 1, b: 256}`}, src: `
"sized-numbers": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", spec: {m: parameter.m, if parameter.n != _|_ {n: parameter.n}}}
	parameter: {
		m:  int64
		n?: null | int64
		b?: uint8
		f?: float32
	}
}`},
		"path-and-time": {kind: "component", params: []string{`{file: "/var/log/app.log", from: "2026-01-02", to: "2026-03-04"}`}, src: `
import (
	"path"
	"time"
)

"path-and-time": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: {
		dir:  path.Dir(parameter.file)
		base: path.Base(parameter.file)
		if time.Parse("2006-01-02", parameter.to) > time.Parse("2006-01-02", parameter.from) {
			ordered: "yes"
		}
	}}
	parameter: {file: string, from: string, to: string}
}`},
		"value-of-a-type": {kind: "component", params: []string{`{n: 3}`, `{n: 0}`, `{}`}, src: `
"value-of-a-type": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: {
		if (parameter.n & >0) != _|_ {positive: "yes"}
	}}
	parameter: n?: int
}`},
		// The workflow engine runs a step's tasks in the order @step gives.
		"task-order": {kind: "workflow-step", contains: []string{"@step(1)", "@step(2)"}, src: `
import "vela/op"

"task-order": {type: "workflow-step"}
template: {
	apply: op.#Apply & {value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: parameter.name}} @step(1)
	again: op.#Apply & {value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: parameter.name + "-b"}} @step(2)
	parameter: name: string
}`},
	}
	bindings := packageBindings(t)
	codes := map[string]*structured.SDKCode{}
	for name, c := range cases {
		code, err := structured.DecompileLegacy(c.src, bindings)
		require.NoError(t, err, name)
		require.Empty(t, code.Raw, "%s decompiles through the raw escape", name)
		codes[name] = code
	}
	docs := publishedDocs(t, codes)
	for _, lang := range sdkLanguages {
		if len(docs[lang]) == 0 {
			continue
		}
		t.Run(lang, func(t *testing.T) {
			for name, c := range cases {
				src, err := structured.FromJSON(docs[lang][name])
				require.NoError(t, err, name)
				got, err := templateOf(src)
				require.NoError(t, err, "%s:\n%s", name, src)
				for _, s := range c.contains {
					require.True(t, strings.Contains(got, s), "%s keeps %s:\n%s", name, s, got)
				}
				if len(c.params) == 0 {
					continue
				}
				orig, err := templateOf(c.src)
				require.NoError(t, err, name)
				ctx := map[string]string{"component": compCtx, "trait": traitCtx}[c.kind]
				rendered := false
				for _, p := range c.params {
					want := corpusRender(orig, p, ctx)
					rendered = rendered || want["program"] != "ERR"
					class, d := diffSlots(want, corpusRender(got, p, ctx))
					require.Empty(t, class, "%s, parameter %s: %s\n%s", name, p, d, got)
				}
				require.True(t, rendered, "%s: the original renders with one of its parameters", name)
			}
		})
	}
}
