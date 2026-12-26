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

package apptemplate

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	utiljson "k8s.io/apimachinery/pkg/util/json"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
)

const redisParameter = `package main

parameter: {
	// +usage=Memory for the cache
	memory: *"1Gi" | "2Gi" | "4Gi"
	persistent: *false | bool
	extra?: {note?: string}
}`

const redisTemplate = `package redis

import "strings"

output: components: [{
	name: "redis"
	type: "redis-cluster"
	properties: {
		memory: parameter.memory
		owner: strings.ToUpper(context.tenant.name) + "/" + context.install.name
		if parameter.persistent {storage: "10Gi"}
	}
}]`

func template(files map[string]string, defs ...v1alpha1.RequiredDefinition) v1alpha1.ApplicationTemplateSpec {
	return v1alpha1.ApplicationTemplateSpec{Files: files, Requires: v1alpha1.TemplateRequires{Definitions: defs}}
}

func component(name string) v1alpha1.RequiredDefinition {
	return v1alpha1.RequiredDefinition{Kind: v1alpha1.DefinitionKindComponent, Name: name}
}

func redis() v1alpha1.ApplicationTemplateSpec {
	return template(map[string]string{"parameter.cue": redisParameter, "template.cue": redisTemplate, "README.md": "# Redis",
		"redis_test.cue": "not cue {"}, component("redis-cluster"))
}

// nightly makes one trigger, on a schedule it takes, unless refresh is false.
func nightly() v1alpha1.ApplicationTemplateSpec {
	return template(map[string]string{"template.cue": `
parameter: {
	schedule: *"0 2 * * *" | string
	refresh: *true | bool
}
output: {
	components: [{name: "redis", type: "redis-cluster"}]
	if parameter.refresh {
		triggers: [{
			name: "nightly"
			source: {type: "cronjob", properties: schedule: parameter.schedule}
			action: type: "restart-workflow"
			cooldown: "1h"
		}]
	}
}`}, component("redis-cluster"), v1alpha1.RequiredDefinition{Kind: v1alpha1.DefinitionKindAction, Name: "restart-workflow"})
}

func TestRender(t *testing.T) {
	in := Install{Name: "cache", Info: tenancyctx.Info{Tenant: tenancyctx.Tenant{Name: "payments"}}}
	out, err := Render(redis(), in)
	require.NoError(t, err)
	require.JSONEq(t, `{"memory":"1Gi","owner":"PAYMENTS/cache"}`, string(out.Components[0].Properties.Raw))

	in.Parameters = []byte(`{"memory":"2Gi","persistent":true}`)
	out, err = Render(redis(), in)
	require.NoError(t, err)
	require.JSONEq(t, `{"memory":"2Gi","owner":"PAYMENTS/cache","storage":"10Gi"}`, string(out.Components[0].Properties.Raw))
}

func TestRenderRefusesParameters(t *testing.T) {
	for name, given := range map[string]string{
		"not one of the choices": `{"memory":"3Gi"}`,
		"not declared":           `{"memroy":"2Gi"}`,
		"not declared, deeper":   `{"extra":{"nope":"x"}}`,
		"not an object":          `"2Gi"`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Render(redis(), Install{Name: "cache", Parameters: []byte(given)})
			require.ErrorIs(t, err, ErrParameters)
		})
	}
	needed := redis()
	needed.Files["parameter.cue"] = `parameter: {memory: string, persistent: bool}`
	_, err := Render(needed, Install{Name: "cache"})
	require.ErrorIs(t, err, ErrParameters)
	require.ErrorContains(t, err, "memory")

	none := template(map[string]string{"template.cue": `output: components: [{name: "a", type: "redis-cluster"}]`}, component("redis-cluster"))
	_, err = Render(none, Install{Name: "cache"})
	require.NoError(t, err)
	_, err = Render(none, Install{Name: "cache", Parameters: []byte(`{"x":1}`)})
	require.ErrorIs(t, err, ErrParameters)
}

// A parameter that sets a type chooses among those listed, and reaches nothing else.
func TestRenderHoldsTypesToTheList(t *testing.T) {
	spec := template(map[string]string{"template.cue": `
parameter: engine: *"redis-cluster" | string
output: components: [{name: "a", type: parameter.engine}]`}, component("redis-cluster"), component("valkey"))
	_, err := Render(spec, Install{Name: "cache", Parameters: []byte(`{"engine":"valkey"}`)})
	require.NoError(t, err)
	_, err = Render(spec, Install{Name: "cache", Parameters: []byte(`{"engine":"k8s-objects"}`)})
	require.ErrorContains(t, err, "requires.definitions does not list")
	_, err = Render(spec, Install{Name: "cache", Parameters: []byte(`{"engine":"valkey@v1"}`)})
	require.ErrorContains(t, err, "requires.definitions does not list", "nor another revision of one listed")
}

func TestRenderRefuses(t *testing.T) {
	const ok = `output: components: [{name: "a", type: "web"}]` + "\n"
	for name, c := range map[string]struct{ cue, want string }{
		"no output":           {`x: 1`, "no output"},
		"no components":       {`output: components: []`, "no components"},
		"an unknown field":    {ok + `output: plugins: []`, "plugins"},
		"an addon":            {`output: components: [{name: "a", type: "addon"}]`, "extends the Platform"},
		"a crate":             {`output: components: [{name: "a", type: "crate"}]`, "extends the Platform"},
		"a topology":          {ok + `output: policies: [{name: "p", type: "topology", properties: clusters: ["prod"]}]`, "whoever installs it"},
		"an env-binding":      {ok + `output: policies: [{name: "p", type: "env-binding", properties: {}}]`, "whoever installs it"},
		"an override's type":  {ok + `output: policies: [{name: "p", type: "override", properties: components: [{name: "a", type: "k8s-objects"}]}]`, "overrides a type"},
		"an override's trait": {ok + `output: policies: [{name: "p", type: "override", properties: components: [{name: "a", traits: [{type: "x"}]}]}]`, "overrides a type"},
		"a trait not listed":  {`output: components: [{name: "a", type: "web", traits: [{type: "scaler"}]}]`, "with kind trait"},
		"a sub-step":          {ok + `output: workflow: steps: [{name: "g", type: "step-group", subSteps: [{name: "s", type: "request"}]}]`, "step s is of type request"},
		"a source":            {ok + `output: sources: [{name: "s", type: "http"}]`, "with kind source"},
		"a trigger's action":  {ok + `output: triggers: [{name: "t", source: type: "cronjob", action: type: "page-us"}]`, "the action of trigger t is of type page-us"},
		"a trigger's source":  {ok + `output: triggers: [{name: "t", source: type: "helm-chart", action: type: "x"}]`, "with kind trigger"},
		"another's workflow":  {ok + `output: workflow: ref: "shared"`, "workflow.ref"},
		"a provider":          {`import "vela/kube"` + "\n" + ok, "standard packages only"},
		"a module":            {`import "example.com/x"` + "\n" + ok, "standard packages only"},
		"its own context":     {ok + `context: tenant: name: "other"`, "KubeVela's to set"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Render(template(map[string]string{"template.cue": c.cue}, component("web")), Install{Name: "x"})
			require.ErrorContains(t, err, c.want)
		})
	}
}

func TestRenderMakesTriggers(t *testing.T) {
	out, err := Render(nightly(), Install{Name: "cache", Parameters: []byte(`{"schedule":"0 5 * * *"}`)})
	require.NoError(t, err)
	require.Len(t, out.Triggers, 1)
	require.JSONEq(t, `{"schedule":"0 5 * * *"}`, string(out.Triggers[0].Source.Properties.Raw))
	require.Equal(t, time.Hour, out.Triggers[0].Cooldown.Duration)

	out, err = Render(nightly(), Install{Name: "cache", Parameters: []byte(`{"refresh":false}`)})
	require.NoError(t, err)
	require.Empty(t, out.Triggers, "a parameter of the template's turns it off")
}

func TestTriggerDefinitionsHaveNoVersions(t *testing.T) {
	require.ErrorContains(t, CheckRanges(v1alpha1.TemplateRequires{Definitions: []v1alpha1.RequiredDefinition{
		{Kind: v1alpha1.DefinitionKindAction, Name: "restart-workflow", Version: ">=1"}}}), "has no version")
}

func TestPin(t *testing.T) {
	spec := template(map[string]string{"template.cue": `
output: {
	components: [{name: "a", type: "web", traits: [{type: "web"}]}]
	policies: [{name: "g", type: "garbage-collect", properties: {}}]
}`}, component("web"), v1alpha1.RequiredDefinition{Kind: v1alpha1.DefinitionKindTrait, Name: "web"})
	out, err := Render(spec, Install{Name: "x"})
	require.NoError(t, err)
	out.Pin([]v1alpha1.PinnedDefinition{{Kind: v1alpha1.DefinitionKindComponent, Name: "web", Type: "web@v3"}, {Kind: v1alpha1.DefinitionKindTrait, Name: "web", Type: "web@v7"}})
	require.Equal(t, "web@v3", out.Components[0].Type)
	require.Equal(t, "web@v7", out.Components[0].Traits[0].Type, "a trait of the same name has its own")
	require.Equal(t, "garbage-collect", out.Policies[0].Type)
}

// An Application is compared with its last revision by its bytes, and the revision has been through the API server.
func TestRenderWritesPropertiesAsTheAPIServerDoes(t *testing.T) {
	out, err := Render(template(map[string]string{"template.cue": `output: components: [{name: "a", type: "web",
	properties: {image: "nginx", cpu: 0.5, args: ["a<b"], ratio: 1.0, big: 12345678901, env: {z: 1, a: null}}}]`}, component("web")), Install{Name: "x"})
	require.NoError(t, err)
	made := out.Components[0].Properties.Raw
	stored := &unstructured.Unstructured{}
	require.NoError(t, stored.UnmarshalJSON([]byte(`{"apiVersion":"v1","kind":"X","properties":`+string(made)+`}`)))
	read, err := utiljson.Marshal(stored.Object["properties"])
	require.NoError(t, err)
	require.Equal(t, string(read), string(made))
}
