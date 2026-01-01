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

package appedit

import (
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
)

func shop(t *testing.T) *v1beta1.ApplicationSpec {
	t.Helper()
	spec := &v1beta1.ApplicationSpec{}
	require.NoError(t, yaml.Unmarshal([]byte(`
components:
- name: db
  type: postgres
  outputs: [{name: host, valueFrom: output.host}]
- name: api
  type: webservice@v3
  dependsOn: [db]
  traits: [{type: scaler@v1, properties: {replicas: 1}}, {type: kit/v1/route}]
- name: web
  type: webservice
  properties: {env: [{name: API, value: "http://$(component.api.output.name)"}]}
- name: api-docs
  type: webservice
  inputs: [{from: host, parameterKey: host}]
- name: spare
  type: worker
policies:
- {name: eu, type: topology, properties: {clusters: [eu]}}
- {name: small, type: override, properties: {components: [{name: web}]}}
- {type: garbage-collect}
- {name: unused, type: topology}
workflow:
  steps:
  - {name: deploy, type: deploy, properties: {policies: [eu, small]}}
  - name: group
    type: step-group
    subSteps: [{name: docs, type: apply-component, properties: {component: api-docs}}]
`), spec))
	return spec
}

func TestAComponentIsAdded(t *testing.T) {
	spec := shop(t)
	require.NoError(t, AddComponent(spec, common.ApplicationComponent{Name: "cache", Type: "worker", DependsOn: []string{"db"}}))
	require.Equal(t, common.ApplicationComponent{Name: "cache", Type: "worker", DependsOn: []string{"db"}}, spec.Components[5])
	for name, says := range map[string]string{
		"api": "there is a component api already", "": "must be lower case", "Api": "must be lower case", "a.b": "must be lower case",
	} {
		require.ErrorContains(t, AddComponent(spec, common.ApplicationComponent{Name: name, Type: "worker"}), says)
	}
	require.ErrorContains(t, AddComponent(shop(t), common.ApplicationComponent{Name: "x", Type: "worker", DependsOn: []string{"nope"}}),
		"component x can't depend on nope: there is no component nope: it has db, api, web, api-docs, spare, x")
}

func TestComponentsDoNotWaitForEachOther(t *testing.T) {
	spec := shop(t)
	require.ErrorContains(t, DependOn(spec, "db", []string{"api"}), "can't depend on api, which waits for it")
	require.NoError(t, DependOn(spec, "web", []string{"api"}))
	require.ErrorContains(t, DependOn(spec, "db", []string{"spare", "web"}), "can't depend on web, which waits for it")
	require.ErrorContains(t, DependOn(spec, "db", []string{"db"}), "can't depend on db")
	require.ErrorContains(t, DependOn(spec, "web", []string{"db", "db"}), "twice")
	require.NoError(t, DependOn(spec, "api", nil))
	require.Nil(t, spec.Components[1].DependsOn)
	require.NoError(t, DependOn(spec, "db", []string{"api"}))
}

func TestAComponentThatIsUsedIsNotRemoved(t *testing.T) {
	for name, by := range map[string][]string{
		"db":       {"component api", "component api-docs"}, // waited for, and an output of it is taken
		"api":      {"component web"},                       // read by an expression; api-docs is another component
		"web":      {"policy small"},
		"api-docs": {"step docs"},
	} {
		spec := shop(t)
		var used *InUseError
		require.ErrorAs(t, RemoveComponent(spec, name), &used, name)
		require.Equal(t, by, used.By, name)
		require.Equal(t, shop(t), spec)
	}
	spec := shop(t)
	require.NoError(t, RemoveComponent(spec, "spare"))
	require.Len(t, spec.Components, 4)
	require.ErrorContains(t, RemoveComponent(spec, "spare"), "there is no component spare")
	require.ErrorContains(t, RemoveComponent(&v1beta1.ApplicationSpec{Components: spec.Components[:1]}, "db"), "only component")
}

func TestAnIndexedReadOfAComponentCounts(t *testing.T) {
	spec := &v1beta1.ApplicationSpec{}
	require.NoError(t, yaml.Unmarshal([]byte(`components: [{name: my-db, type: x}, {name: a, type: x, properties: {v: '$(component["my-db"].output.host)'}}]`), spec))
	require.ErrorContains(t, RemoveComponent(spec, "my-db"), "used by component a")
}

func TestATraitIsKnownByItsType(t *testing.T) {
	spec := shop(t)
	api, err := Component(spec, "api")
	require.NoError(t, err)
	got, err := Trait(api, "scaler")
	require.NoError(t, err)
	require.Equal(t, "scaler@v1", got.Type)
	_, err = Trait(api, "kit-v1-route")
	require.NoError(t, err)
	_, err = Trait(api, "gateway")
	require.EqualError(t, err, "component api has no trait gateway: it has scaler@v1, kit/v1/route")

	require.ErrorContains(t, AddTrait(spec, "api", common.ApplicationTrait{Type: "scaler"}), "has the trait scaler already")
	require.NoError(t, AddTrait(spec, "api", common.ApplicationTrait{Type: "gateway"}))
	require.NoError(t, RemoveTrait(spec, "api", "scaler"))
	require.Equal(t, "kit/v1/route", api.Traits[0].Type)
	require.ErrorContains(t, RemoveTrait(spec, "api", "scaler"), "no trait scaler")

	api.Traits = append(api.Traits, common.ApplicationTrait{Type: "gateway@v2"})
	require.ErrorContains(t, RemoveTrait(spec, "api", "gateway"), "several gateway traits")
}

func TestAPolicyThatAStepNamesIsNotRemoved(t *testing.T) {
	spec := shop(t)
	require.EqualError(t, RemovePolicy(spec, "eu"), "policy eu is used by step deploy: change that first")
	require.NoError(t, RemovePolicy(spec, "garbage-collect"))
	require.NoError(t, RemovePolicy(spec, "unused"))
	require.ErrorContains(t, RemovePolicy(spec, "unused"), "there is no policy unused: it has eu, small")
	require.NoError(t, AddPolicy(spec, v1beta1.AppPolicy{Name: "unused", Type: "topology"}))
	require.ErrorContains(t, AddPolicy(spec, v1beta1.AppPolicy{Name: "eu", Type: "topology"}), "already")
	require.True(t, NeedsStep(spec, "topology"))
	require.False(t, NeedsStep(spec, "garbage-collect"))
	spec.Workflow = nil
	require.False(t, NeedsStep(spec, "topology"))
}

func TestAnApplicationThatIsKeptByAnotherIsNotChanged(t *testing.T) {
	app := func(change func(*v1beta1.Application)) *v1beta1.Application {
		a := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "prod"}}
		change(a)
		return a
	}
	controlled, now := true, metav1.Now()
	require.NoError(t, Refuse(app(func(*v1beta1.Application) {}), "config"))
	for says, change := range map[string]func(*v1beta1.Application){
		"managed in VelaUX":         func(a *v1beta1.Application) { a.Labels = map[string]string{types.LabelSourceOfTruth: types.FromUX} },
		"belongs to the addon flux": func(a *v1beta1.Application) { a.Labels = map[string]string{"addons.oam.dev/name": "flux"} },
		"belongs to the ClusterPlane x": func(a *v1beta1.Application) {
			a.OwnerReferences = []metav1.OwnerReference{{Kind: "ClusterPlane", Name: "x", Controller: &controlled}}
		},
		"is being deleted": func(a *v1beta1.Application) { a.DeletionTimestamp = &now },
	} {
		require.ErrorContains(t, Refuse(app(change), "config"), says)
	}
}
