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
	src := tmpl + "\n" + ctx
	if p != "" {
		src += "parameter: " + p + "\n"
	}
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

