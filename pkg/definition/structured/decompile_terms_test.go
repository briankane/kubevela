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
		// Every way CUE writes a number is a number.
		"number-forms": {kind: "component", params: []string{`{}`}, src: `
"number-forms": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", spec: {
		kibi: 1Ki, hex: 0x1f, sep: 1_000, oct: 0o17, bin: 0b101, mega: 1.5M, neg: -2Ki, exp: 1e3
	}}
	parameter: {}
}`},
		// and() and or() over a list are the bounds and choices they list.
		"and-or-lists": {kind: "component", params: []string{`{}`, `{n: 2}`, `{n: 5}`, `{n: 20}`}, src: `
"and-or-lists": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: n: "\(parameter.n)"}
	parameter: n: *1 | int & and([>0, <10]) & or([1, 2, 3, 5])
}`},
		"raw-strings": {kind: "component", params: []string{`{}`, `{s: "q"}`}, src: `
"raw-strings": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: {
		plain: #"back\slash "q" \(not)"#
		held:  #"back\slash "q" \#(parameter.s) \(not)"#
		two:   ##"a "#" \##(parameter.s)"##
	}}
	parameter: s: *"x" | string
}`},
		"key-pattern": {kind: "component", params: []string{`{}`, `{labels: {"x-a": "1"}}`, `{labels: {"y": "1"}}`}, src: `
"key-pattern": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: {
		if parameter.labels != _|_ for k, v in parameter.labels {(k): v}
	}}
	parameter: labels?: {[=~"^x-"]: string}
}`},
		// A map's value may read the name it is under.
		"key-alias": {kind: "component", params: []string{`{}`, `{ports: {web: {}}}`, `{ports: {web: {name: "w", port: 8080}}}`}, src: `
"key-alias": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: {
		if parameter.ports != _|_ for k, v in parameter.ports {(k): "\(v.name):\(v.port)"}
	}}
	parameter: ports?: [Name=string]: {name: *Name | string, port: *80 | int}
}`},
		// An alias of a field declared once is a let the field and its readers share.
		"field-alias": {kind: "component", params: []string{`{}`, `{name: "n"}`}, src: `
"field-alias": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: {
		S=src: "s-\(parameter.name)"
		copy:  S
		upper: "\(S)!"
	}}
	parameter: name: *"x" | string
}`},
		// A value alias read as V.field reads that field's let.
		"value-alias": {kind: "component", params: []string{`{}`, `{n: 4}`}, src: `
"value-alias": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", spec: V={x: parameter.n, y: V.x + 1, z: V.y * 2}}
	parameter: n: *1 | int
}`},
		// Each attribute of attributes.cue is its helper; any other stays as written.
		"field-attributes": {kind: "component", params: []string{`{}`},
			contains: []string{`@go(At)`, `@deprecated()`, `@deprecated("use b")`, `@pending("needs a fix")`,
				`@upgrade(generic-default-guard, reason="known gap")`, `@label(slow, env:prod)`, `@go(Two) @custom(a, b=1)`, `@protobuf(1,bytes,opt,name=x)`},
			src: `
"field-attributes": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: {
		a:   "a" @go(At)
		b:   "b" @deprecated()
		c:   "c" @deprecated("use b")
		d:   "d" @pending(needs a fix)
		e:   "e" @upgrade(generic-default-guard, reason="known gap")
		f:   "f" @label(slow, env:prod)
		g:   "g" @go(Two) @custom(a, b=1)
		h:   "h" @protobuf(1,bytes,opt,name=x)
	}}
	parameter: {}
}`},
		// A package imported under another name, here because a field shadows its own.
		"named-import": {kind: "component", params: []string{`{}`}, src: `
import cuelist "list"

"named-import": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", spec: list: cuelist.Concat([[1], [2]])}
	parameter: {}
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
