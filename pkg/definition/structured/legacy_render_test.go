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
	"fmt"
	"sort"
	"testing"

	"cuelang.org/go/cue"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	"github.com/oam-dev/kubevela/pkg/cue/upgrade"
	"github.com/oam-dev/kubevela/pkg/definition"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
)

// A legacy definition may import a package it never uses, which no
// compile accepts: the converted one leaves the import out.
func TestLegacyUnusedImport(t *testing.T) {
	converted, err := structured.FromLegacy(`
import (
	"encoding/yaml"
	"strings"
)

"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: name: strings.ToUpper(context.name)}
	parameter: {}
}`)
	require.NoError(t, err)
	require.NotContains(t, converted, "encoding/yaml")
	got, err := templateOf(converted)
	require.NoError(t, err, converted)
	require.Equal(t, `{"apiVersion":"v1","data":{"name":"WEB"},"kind":"ConfigMap"}`, corpusRender(got, `{}`, compCtx)["output"])
}

// A status program has no context.parameter, so a block it guards never
// runs, as in the template.
func TestLegacyStatusUnofferedGuard(t *testing.T) {
	converted, err := structured.FromLegacy(`
"x": {type: "trait", attributes: {appliesToWorkloads: ["*"], status: customStatus: #"""
	message: *"" | string
	if context.parameter.weight != _|_ {message: "weight \(context.parameter.weight)"}
	"""#}}
template: {
	patch: metadata: annotations: a: "b"
	parameter: {}
}`)
	require.NoError(t, err)
	require.NotContains(t, converted, "context.parameter")
	_, err = templateOf(converted)
	require.NoError(t, err, converted)
}

// An Application-scoped policy's enabled is the controller's, whether
// written as config.enabled or, as it still accepts, at the top level.
func TestLegacyPolicyEnabled(t *testing.T) {
	for _, field := range []string{"enabled", "config: enabled"} {
		converted, err := structured.FromLegacy(`
"x": {type: "policy", attributes: scope: "Application"}
template: {
	parameter: {}
	` + field + `: context.appAnnotations["opt-out"] == _|_
	output: annotations: a: "b"
}`)
		require.NoError(t, err)
		require.Contains(t, converted, "enabled: context.appAnnotations", field)
		require.NotContains(t, converted, "let enabled", field)
		got, err := templateOf(converted)
		require.NoError(t, err, converted)
		require.Contains(t, got, "enabled: context.appAnnotations", field)
	}
}

// A status's details convert with its health and message, each field a
// detail, and are stored back as a details program.
func TestLegacyStatusDetails(t *testing.T) {
	converted, err := structured.FromLegacy(`
"x": {type: "component", attributes: {workload: definition: {apiVersion: "v1", kind: "ConfigMap"}, status: {
	customStatus: #"""
		message: "ok"
		"""#
	details: #"""
		image: parameter.image
		"""#
}}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: image: parameter.image}
	parameter: image: string
}`)
	require.NoError(t, err)
	d := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	require.NoError(t, d.FromCUEString(converted, nil), converted)
	details, _, err := unstructured.NestedString(d.Object, "spec", "status", "details")
	require.NoError(t, err)
	v, err := corpusCompile(details + "\nparameter: image: \"nginx\"\n" + compCtx)
	require.NoError(t, err, details)
	// The controller takes each top-level field as a detail.
	image, err := v.LookupPath(cue.ParsePath("image")).String()
	require.NoError(t, err, details)
	require.Equal(t, "nginx", image)
}

// A required parameter users leave unset fails a render as it did: the value
// is the parameter's type, not missing.
func TestLegacyUnsetRequiredParameter(t *testing.T) {
	src := `
"x": {type: "policy"}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: {for comp, _ in context.artifacts {(comp): "from \(parameter.name)"}}}
	parameter: name: string
}`
	converted, err := structured.FromLegacy(src)
	require.NoError(t, err)
	for side, s := range map[string]string{"original": src, "converted": converted} {
		tmpl, err := templateOf(s)
		require.NoError(t, err)
		v, err := corpusCompile(tmpl + "\n" + policyCtx + "parameter: {}\n")
		require.NoError(t, err)
		_, err = v.LookupPath(cue.ParsePath("output")).MarshalJSON()
		require.ErrorContains(t, err, "non-concrete value string", side)
	}
}

// An output a definition takes from a shared piece, holding nothing but a
// condition, is still its output.
func TestSharedConditionalOutput(t *testing.T) {
	defs, ok, err := structured.Split(`
import "vela/definition"

let Objects = definition.#Component & {
	params: objects: {}
	workload: type: "autodetects.core.oam.dev"
	workload: resource: {
		if params.objects.value != _|_ if len(params.objects.value) > 0 {params.objects.value[0]}
		...
	}
}

"x": Objects & {params: objects: {type: [...{}], required: true}}
`)
	require.NoError(t, err)
	require.True(t, ok)
	tmpl, err := templateOf(defs["x"])
	require.NoError(t, err)
	got := corpusRender(tmpl, `{objects: [{a: 1}]}`, compCtx)
	require.JSONEq(t, `{"a": 1}`, got["output"], tmpl)
}

// A helper that calls a provider stays a field, hidden, where the provider
// resolver runs it; a let it would never run.
func TestLegacyProviderCallHelper(t *testing.T) {
	converted, err := structured.FromLegacy(`
import "vela/kube"

"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	settings: kube.#Get & {$params: resource: {apiVersion: "v1", kind: "ConfigMap", metadata: name: parameter.config}}
	plain: {a: settings.$returns.data.a}
	output: {apiVersion: "v1", kind: "ConfigMap", data: {a: plain.a, b: settings.$returns.data.b}}
	parameter: config: string
}`)
	require.NoError(t, err)
	require.Contains(t, converted, "_settings: kube.#Get")
	require.Contains(t, converted, "b: _settings.$returns.data.b")
	require.Contains(t, converted, "let plain = {a: _settings.$returns.data.a}")
	_, err = templateOf(converted)
	require.NoError(t, err, converted)
}

// Each legacy definition renders the same once converted: the same slots,
// or a failure on both sides, for each parameter given.
func TestLegacyRendersAsBefore(t *testing.T) {
	for name, c := range map[string]struct {
		kind, src string
		params    []string
	}{
		// The controller renders an outputs' regular fields; a hidden one is
		// a helper the others read.
		"a hidden field in outputs": {kind: "trait", params: []string{`{}`}, src: `
"x": {type: "trait", attributes: appliesToWorkloads: ["*"]}
template: {
	outputs: {
		_name: context.name + "-svc"
		svc: {apiVersion: "v1", kind: "Service", metadata: name: _name}
	}
	parameter: {}
}`},
		"a component's errs": {kind: "component", params: []string{`{port: 80}`, `{port: 70000}`}, src: `
"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: port: "\(parameter.port)"}
	errs: [if parameter.port > 65535 {"port \(parameter.port) is out of range"}]
	parameter: port: int
}`},
		// The default is one of the shapes the type allows, which the other
		// shapes need not include.
		"a struct default among struct shapes": {kind: "component", params: []string{`{}`, `{mode: {mode: "b", n: 2}}`}, src: `
"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: mode: parameter.mode.mode}
	parameter: mode: *{mode: "a"} | {mode: "b", n: int}
}`},
		// A #definition declared among the parameters is a type they share.
		"a definition inside parameter": {kind: "component", params: []string{`{cfg: {user: "u"}}`}, src: `
"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: user: parameter.cfg.user}
	parameter: {
		#Config: {user: string, pass?: string}
		cfg: #Config
	}
}`},
		// A helper declared twice is the two unified.
		"a helper declared twice": {kind: "trait", params: []string{`{}`}, src: `
"x": {type: "trait", attributes: appliesToWorkloads: ["*"]}
template: {
	app: component: {...}
	app: {component: name: context.name}
	patch: metadata: annotations: owner: app.component.name
	parameter: {}
}`},
		// A parameter's default may read another parameter.
		"a default reading another parameter": {kind: "component", params: []string{`{}`, `{min: 4}`, `{min: 4, fallback: replicas: 9}`}, src: `
"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: replicas: "\(parameter.fallback.replicas)"}
	parameter: {
		min: *1 | int
		fallback: {
			// a field of the same name inside a type is its own
			inner: {min: *"own" | string, echo: min}
			replicas: *min | int
		}
	}
}`},
		// A parameter read whole and never declared is what users set.
		"an undeclared parameter read whole": {kind: "component", params: []string{`{name: "a"}`}, src: `
"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	#parameter: {name: string, size: *1 | int}
	_params: #parameter & parameter
	output: {apiVersion: "v1", kind: "ConfigMap", data: {name: _params.name, size: "\(_params.size)"}}
}`},
		// A package imported under another name, here because a field shadows its own.
		"a named import": {kind: "component", params: []string{`{}`}, src: `
import cuelist "list"

"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", spec: list: cuelist.Concat([[1], [2]])}
	parameter: {}
}`},
		// A parameter given as one type may read itself, as users set it.
		"a whole parameter reading itself": {kind: "component", params: []string{`{name: "a", gov: tenant: "t"}`, `{name: "a", strict: false, gov: tenant: "tttttttttt"}`}, src: `
"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", data: name: parameter.gov.tenant + "-" + parameter.name}
	parameter: {
		strict: *true | bool
		name: string & {
			if strict && len(parameter.gov.tenant + parameter.name) > 10 {_|_}
		}
		gov: tenant: string
		if strict {gov: tenant: !=""}
	}
}`},
		// The controller gives every component and trait render the
		// Application's components; a block guarded by a read of what is
		// never offered never renders, however deep the read.
		"a trait reading the components": {kind: "trait", params: []string{`{}`}, src: `
"x": {type: "trait", attributes: appliesToWorkloads: ["*"]}
template: {
	patch: metadata: annotations: {
		count: "\(len(context.components))"
		if context.parameter.weight != _|_ {weight: "\(context.parameter.weight)"}
	}
	parameter: {}
}`},
		// A helper may share its name with a parameter; as a let it may not
		// share one with any field under it.
		"a helper named as a parameter": {kind: "component", params: []string{`{secret: "s"}`}, src: `
"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	secret: {name: parameter.secret + "-x", inner: {secret: "own", echo: secret}}
	output: {apiVersion: "v1", kind: "ConfigMap", data: {name: secret.name, echo: secret.inner.echo}}
	parameter: secret: string
}`},
		// A component may render only outputs.
		"a component with no output": {kind: "component", params: []string{`{objects: [{a: 1}, {b: 2}]}`}, src: `
"x": {type: "component", attributes: workload: definition: {apiVersion: "v1", kind: "ConfigMap"}}
template: {
	outputs: {for i, v in parameter.objects if i > 0 {"o-\(i)": v}}
	parameter: objects: [...{...}]
}`},
		// An output that is the parameter as given, even an empty one.
		"an output that is the parameter": {kind: "component", params: []string{`{}`, `{kind: "ConfigMap"}`}, src: `
"x": {type: "component", attributes: workload: type: "autodetects.core.oam.dev"}
template: {
	output: parameter
	parameter: {}
}`},
		// An output with nothing but a condition in it is still the output.
		"an output set under a condition": {kind: "component", params: []string{`{objects: [{a: 1}, {b: 2}]}`}, src: `
"x": {type: "component", attributes: workload: type: "autodetects.core.oam.dev"}
template: {
	output: {
		if len(parameter.objects) > 0 {parameter.objects[0]}
		...
	}
	parameter: objects: [...{}]
}`},
		// A loop over an unset parameter fails a patch, as it did; only an
		// output it would generate is left out.
		"a patch looping over an unset parameter": {kind: "trait", params: []string{`{}`, `{labels: {a: "1"}}`}, src: `
"x": {type: "trait", attributes: appliesToWorkloads: ["*"]}
template: {
	patch: metadata: labels: {for k, v in parameter.labels {(k): v}}
	outputs: {for k, v in parameter.labels {(k): {apiVersion: "v1", kind: "ConfigMap", metadata: name: k}}}
	parameter: labels?: [string]: string
}`},
		"a policy's outputs": {kind: "policy", params: []string{`{allowFrom: "ops"}`}, src: `
"x": {type: "policy"}
template: {
	output: {apiVersion: "v1", kind: "ConfigMap", metadata: name: context.name}
	outputs: {
		for comp, a in context.artifacts {
			(comp): {apiVersion: "networking.k8s.io/v1", kind: "NetworkPolicy", metadata: name: "\(comp)-\(parameter.allowFrom)"}
		}
	}
	parameter: allowFrom: string
}`},
	} {
		t.Run(name, func(t *testing.T) {
			converted, err := structured.FromLegacy(c.src)
			require.NoError(t, err)
			orig, err := templateOf(c.src)
			require.NoError(t, err)
			got, err := templateOf(converted)
			require.NoError(t, err, converted)
			ctx := map[string]string{"component": compCtx, "trait": traitCtx, "policy": policyCtx}[c.kind]
			for _, p := range c.params {
				want := corpusRender(orig, p, ctx)
				require.NotEqual(t, "ERR", want["program"], "the original renders with %s", p)
				class, d := diffSlots(want, corpusRender(got, p, ctx))
				require.Empty(t, class, "parameter %s: %s\n%s", p, d, converted)
			}
		})
	}
}

const traitCtx = `context: {name: "web", appName: "app", namespace: "default", appRevision: "app-v1", appRevisionNum: 1, cluster: "local", publishVersion: "", components: [], output: {apiVersion: "apps/v1", kind: "Deployment", metadata: {name: "web", namespace: "default"}, spec: {selector: matchLabels: app: "web", template: {metadata: labels: app: "web", spec: containers: [{name: "web", image: "nginx", ports: [{containerPort: 80}], env: [{name: "A", value: "1"}]}]}}}, outputs: {}}
`
const policyCtx = `context: {name: "p", appName: "app", namespace: "default", artifacts: {web: {ready: true, workload: {apiVersion: "apps/v1", kind: "Deployment", metadata: name: "web"}}}}
`
const compCtx = `context: {name: "web", appName: "app", namespace: "default", appRevision: "app-v1", appRevisionNum: 1, cluster: "local", publishVersion: "", components: []}
`

func corpusCompile(src string) (cue.Value, error) {
	return providers.DefaultCompiler.Get().CompileStringWithOptions(context.Background(), src, cuex.DisableResolveProviderFunctions{})
}

// outputsJSON is outputs as the controller reads them: each regular field
// rendered on its own, and none at all the same as no outputs.
func outputsJSON(outputs cue.Value) string {
	iter, err := outputs.Fields(cue.Definitions(true), cue.Hidden(true), cue.All())
	if err != nil {
		return "ERR"
	}
	got := map[string]any{}
	for iter.Next() {
		if iter.Selector().IsDefinition() || iter.Selector().PkgPath() != "" || iter.IsOptional() {
			continue
		}
		bs, err := iter.Value().MarshalJSON()
		if err != nil {
			return "ERR"
		}
		var x any
		if err := json.Unmarshal(bs, &x); err != nil {
			return "BADJSON:" + string(bs)
		}
		got[iter.Selector().String()] = x
	}
	if len(got) == 0 {
		return "absent"
	}
	n, _ := json.Marshal(got)
	return string(n)
}

func templateOf(src string) (string, error) {
	d := &definition.Definition{Unstructured: unstructured.Unstructured{}}
	if err := d.FromCUEString(src, nil); err != nil {
		return "", err
	}
	t, _, err := unstructured.NestedString(d.Object, "spec", "schematic", "cue", "template")
	return t, err
}

// corpusRender is each slot of tmpl with parameter p, as sorted JSON, "absent" or
// "ERR"; the whole program failing is one "ERR".
func corpusRender(tmpl, p, ctx string) map[string]string {
	// The controller upgrades every template to the CUE it runs before
	// rendering it.
	tmpl, _ = upgrade.EnsureCueVersionCompatibility(tmpl, "x", upgrade.ComponentKind, upgrade.TemplateAreaMain)
	// The controller always supplies parameter, {} where users set nothing.
	if p == "" {
		p = "{}"
	}
	src := tmpl + "\n" + ctx + "parameter: " + p + "\n"
	v, err := corpusCompile(src)
	if err == nil {
		err = v.Err()
	}
	if err != nil {
		return map[string]string{"program": "ERR"}
	}
	out := map[string]string{}
	for _, s := range []string{"output", "outputs", "patch", "patchOutputs", "errs"} {
		f := v.LookupPath(cue.ParsePath(s))
		if !f.Exists() {
			out[s] = "absent"
			continue
		}
		if s == "outputs" {
			out[s] = outputsJSON(f)
			continue
		}
		bs, err := f.MarshalJSON()
		if err != nil {
			out[s] = "ERR"
			continue
		}
		var x any
		if err := json.Unmarshal(bs, &x); err != nil {
			out[s] = "BADJSON:" + string(bs)
			continue
		}
		n, _ := json.Marshal(x)
		out[s] = string(n)
		if s == "errs" && out[s] == "[]" {
			out[s] = "absent"
		}
	}
	return out
}

// diffSlots is how b differs from a, and its class: VALUE where both
// render, CONV-ERR or ORIG-ERR where one side fails.
func diffSlots(a, b map[string]string) (string, string) {
	if a["program"] == "ERR" || b["program"] == "ERR" {
		switch {
		case a["program"] == b["program"]:
			return "", ""
		case a["program"] == "ERR":
			return "ORIG-ERR", "program"
		default:
			return "CONV-ERR", "program"
		}
	}
	var ks []string
	for k := range a {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	for _, k := range ks {
		if a[k] == b[k] {
			continue
		}
		class := "VALUE"
		if a[k] == "ERR" {
			class = "ORIG-ERR"
		} else if b[k] == "ERR" {
			class = "CONV-ERR"
		}
		return class, fmt.Sprintf("%s: orig=%.300s conv=%.300s", k, a[k], b[k])
	}
	return "", ""
}
