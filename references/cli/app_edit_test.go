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

package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
	velaargs "github.com/oam-dev/kubevela/pkg/utils/common"
)

const webserviceForm = `[{"jsonKey":"image","label":"Image","uiType":"Input","validate":{"required":true}},
{"jsonKey":"port","label":"Port","uiType":"Number"},
{"jsonKey":"token","label":"Token","uiType":"Password"},
{"jsonKey":"disk","label":"Disk","uiType":"Input","validate":{"immutable":true}}]`

const webserviceSchema = `{"type":"object","required":["image"],"properties":{"image":{"type":"string"},"port":{"type":"integer"},"token":{"type":"string"},"disk":{"type":"string"}}}`

// editHub has the application shop in prod, and a few definitions.
func editHub(t *testing.T, change func(*v1beta1.Application)) *placesHub {
	t.Helper()
	h := newPlacesHub(t)
	app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "prod", Annotations: map[string]string{}, Labels: map[string]string{}}}
	require.NoError(t, yaml.Unmarshal([]byte(`
components:
- {name: db, type: worker}
- {name: api, type: webservice, properties: {image: "api:1", disk: "10Gi", token: hunter2}, dependsOn: [db], traits: [{type: scaler, properties: {replicas: 1}}]}
policies: [{name: eu, type: topology, properties: {clusters: [eu]}}]
workflow: {steps: [{name: deploy, type: deploy, properties: {policies: [eu]}}]}
`), &app.Spec))
	if change != nil {
		change(app)
	}
	in := func(name string, labels map[string]string) metav1.ObjectMeta {
		return metav1.ObjectMeta{Namespace: "vela-system", Name: name, Labels: labels, Annotations: map[string]string{types.AnnoDefinitionDescription: "A " + name}}
	}
	schemas := func(name, form, api string) *corev1.ConfigMap {
		return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name}, Data: map[string]string{types.DefaultUISchema: form, types.OpenapiV3JSONSchema: api}}
	}
	replicas := `{"type":"object","properties":{"replicas":{"type":"integer"}}}`
	pinned := &v1beta1.DefinitionRevision{ObjectMeta: in("webservice-v1", map[string]string{oam.LabelComponentDefinitionName: "webservice"})}
	pinned.Spec.DefinitionType = "Component"
	pinned.Spec.ComponentDefinition.ObjectMeta = in("webservice", nil)
	for _, o := range []client.Object{app, pinned,
		&v1beta1.ComponentDefinition{ObjectMeta: in("webservice", nil)},
		&v1beta1.ComponentDefinition{ObjectMeta: in("worker", nil)},
		&v1beta1.ComponentDefinition{ObjectMeta: in("oldtask", map[string]string{oam.LabelDefinitionDeprecated: "true"})},
		&v1beta1.ComponentDefinition{ObjectMeta: in("gone", map[string]string{oam.LabelDefinitionRetired: "true"})},
		&v1beta1.ComponentDefinition{ObjectMeta: in("coming", map[string]string{oam.LabelAddonPending: "addon-kit"})},
		&v1beta1.TraitDefinition{ObjectMeta: in("scaler", nil)},
		&v1beta1.TraitDefinition{ObjectMeta: in("only-worker", nil), Spec: v1beta1.TraitDefinitionSpec{AppliesToComponents: []string{"worker"}}},
		&v1beta1.TraitDefinition{ObjectMeta: in("labels", nil)},
		&v1beta1.PolicyDefinition{ObjectMeta: in("topology", nil)},
		schemas("component-schema-webservice", webserviceForm, webserviceSchema),
		schemas("component-schema-webservice-v1", `[{"jsonKey":"img","label":"Img","uiType":"Input","validate":{"required":true}}]`, `{"type":"object","properties":{"img":{"type":"string"}}}`),
		schemas("trait-schema-scaler", `[{"jsonKey":"replicas","label":"Replicas","uiType":"Number","validate":{"required":true}}]`, replicas),
	} {
		require.NoError(t, h.Client.Create(context.Background(), o))
	}
	return h
}

func (h *placesHub) edit(t *testing.T, make newCommand, line string) (out, errOut string, err error) {
	t.Helper()
	return asScript(t, h.rolloutHub, make, "", append(strings.Fields(line), "-n", "prod")...)
}

func propertiesOf(t *testing.T, raw *runtime.RawExtension) string {
	t.Helper()
	b, err := json.Marshal(propsOf(raw))
	require.NoError(t, err)
	return string(b)
}

func agreeing(t *testing.T) { t.Helper(); setGlobal(t, &assumeYes, true) }

func TestAComponentIsAddedByAScript(t *testing.T) {
	h := editHub(t, nil)
	const line = "add shop web --type webservice --set image=web:1.10 --set port=8080 --depends-on api,db"
	_, _, err := h.edit(t, NewComponentsCommand, line)
	exits(t, ui.CodeUsage, err, "this needs --yes: Add component web to shop?")
	require.Len(t, h.shop(t).Spec.Components, 2)

	agreeing(t)
	out, errOut, err := h.edit(t, NewComponentsCommand, line)
	require.NoError(t, err, errOut)
	require.Equal(t, "Component web is added to shop.\n", out)
	require.Contains(t, errOut, "It deploys at once.")
	require.Contains(t, errOut, "vela status shop -n prod")
	require.NotContains(t, errOut, "do this again")
	web := h.shop(t).Spec.Components[2]
	require.Equal(t, "webservice", web.Type)
	require.Equal(t, []string{"api", "db"}, web.DependsOn)
	require.JSONEq(t, `{"image":"web:1.10","port":8080}`, propertiesOf(t, web.Properties))
	require.Equal(t, 2, h.dryRuns)
}

func TestAComponentIsAddedByAPerson(t *testing.T) {
	h := editHub(t, nil)
	// The name, the type (coming, gone and oldtask are not offered), image, port, token, disk, then yes.
	_, screen, err := asPerson(t, h.rolloutHub, NewComponentsCommand, []string{"web", "1", "web:1", "80", "hunter3", "", "y"}, "add", "shop", "-n", "prod")
	require.NoError(t, err, screen)
	require.Contains(t, screen, "A webservice")
	for _, not := range []string{"oldtask", "gone", "coming"} {
		require.NotContains(t, screen, not)
	}
	require.JSONEq(t, `{"image":"web:1","port":80,"token":"hunter3"}`, propertiesOf(t, h.shop(t).Spec.Components[2].Properties))
	last := screen[strings.LastIndex(screen, "component add shop web"):]
	for _, has := range []string{"--type webservice", "--set image=web:1", "--set port=80", "--yes"} {
		require.Contains(t, last, has)
	}
	require.NotContains(t, last, "hunter3")
}

func TestWhatCanNotBeAddedIsRefusedBeforeItsForm(t *testing.T) {
	agreeing(t)
	for line, want := range map[string]struct {
		code int
		says string
	}{
		"add":                              {ui.CodeUsage, "say which application: component add <app> <component>"},
		"add shop":                         {ui.CodeUsage, "say which component"},
		"add shop web":                     {ui.CodeUsage, "--type"},
		"add shop api --type webservice":   {ui.CodeUsage, "there is a component api already"},
		"add shop Web --type webservice":   {ui.CodeUsage, "lower case"},
		"add shop web --type webservce":    {ui.CodeUsage, "there is no component type webservce that prod may use"},
		"add shop web --type web":          {ui.CodeUsage, "did you mean webservice?"},
		"add shop web --type gone":         {ui.CodeFailed, "the component type gone is retired"},
		"add shop web --type coming":       {ui.CodeFailed, "comes with the addon kit, which is still being enabled"},
		"add shop web --type webservice":   {ui.CodeUsage, "missing image"},
		"add nowhere web --type worker":    {ui.CodeFailed, "there is no application nowhere in prod"},
		"edit shop api":                    {ui.CodeUsage, "nothing to change"},
		"edit shop nope --set image=x":     {ui.CodeFailed, "there is no component nope: it has db, api"},
		"edit shop api --set disk=20Gi":    {ui.CodeUsage, "disk cannot be changed once it is deployed"},
		"edit shop db --depends-on api":    {ui.CodeUsage, "which waits for it"},
		"delete shop db":                   {ui.CodeFailed, "component db is used by component api: change that first"},
		"add shop web --type worker extra": {ui.CodeUsage, ""},
	} {
		h := editHub(t, nil)
		_, _, err := h.edit(t, NewComponentsCommand, line)
		if want.says == "" {
			require.Equal(t, want.code, ui.ExitCode(err), line)
			continue
		}
		require.Error(t, err, line)
		require.Contains(t, err.Error(), want.says, line)
		require.Equal(t, want.code, ui.ExitCode(err), line)
		require.Len(t, h.shop(t).Spec.Components, 2, line)
	}
}

func TestAComponentIsEdited(t *testing.T) {
	agreeing(t)
	h := editHub(t, nil)
	_, errOut, err := h.edit(t, NewComponentsCommand, "edit shop api --set image=api:2")
	require.NoError(t, err, errOut)
	api := h.shop(t).Spec.Components[1]
	require.JSONEq(t, `{"image":"api:2","disk":"10Gi","token":"hunter2"}`, propertiesOf(t, api.Properties))
	require.Equal(t, []string{"db"}, api.DependsOn)
	require.Len(t, api.Traits, 1)
	require.Contains(t, errOut, "properties.image")
	require.NotContains(t, errOut, "properties.disk")
	require.NotContains(t, errOut, "hunter2")

	_, errOut, err = h.edit(t, NewComponentsCommand, "edit shop api --set image=api:2")
	require.NoError(t, err)
	require.Contains(t, errOut, "Nothing to change.")

	_, _, err = asScript(t, h.rolloutHub, NewComponentsCommand, "", "edit", "shop", "api", "--depends-on", "", "-n", "prod")
	require.NoError(t, err)
	require.Empty(t, h.shop(t).Spec.Components[1].DependsOn)
	_, _, err = h.edit(t, NewComponentsCommand, "delete shop db")
	require.NoError(t, err)
	require.Len(t, h.shop(t).Spec.Components, 1)
	_, _, err = h.edit(t, NewComponentsCommand, "delete shop api")
	exits(t, ui.CodeFailed, err, "api is the only component there is")
}

func TestAPinnedComponentIsAskedForAsItsVersionIs(t *testing.T) {
	agreeing(t)
	h := editHub(t, nil)
	_, _, err := h.edit(t, NewComponentsCommand, "add shop web --type webservice@v1")
	exits(t, ui.CodeUsage, err, "missing img")
	_, errOut, err := h.edit(t, NewComponentsCommand, "add shop web --type webservice@v1 --set img=x")
	require.NoError(t, err, errOut)
	require.Equal(t, "webservice@v1", h.shop(t).Spec.Components[2].Type)
}

func TestATypeThatNothingDescribesTakesWhatItIsGiven(t *testing.T) {
	agreeing(t)
	h := editHub(t, nil)
	_, errOut, err := h.edit(t, NewComponentsCommand, "add shop job --type worker --set a.b=1 --set c=x")
	require.NoError(t, err, errOut)
	_, errOut, err = h.edit(t, NewComponentsCommand, "edit shop job --set a.d=2")
	require.NoError(t, err, errOut)
	got := propsOf(h.shop(t).Spec.Components[2].Properties)
	require.Len(t, got["a"], 2)
	require.Equal(t, "x", got["c"])
}

func TestTraits(t *testing.T) {
	h := editHub(t, nil)
	_, screen, err := asPerson(t, h.rolloutHub, NewTraitCommand, []string{"2", "1", "y"}, "add", "shop", "-n", "prod")
	require.NoError(t, err, screen)
	require.NotContains(t, screen, "only-worker")
	require.Contains(t, screen, "trait add shop api labels")
	require.Equal(t, "labels", h.shop(t).Spec.Components[1].Traits[1].Type)

	agreeing(t)
	_, _, err = h.edit(t, NewTraitCommand, "add shop api scaler --set replicas=2")
	exits(t, ui.CodeFailed, err, "component api has the trait scaler already")
	_, errOut, err := h.edit(t, NewTraitCommand, "edit shop api scaler --set replicas=4")
	require.NoError(t, err, errOut)
	require.Contains(t, errOut, "traits.scaler.properties.replicas")
	require.JSONEq(t, `{"replicas":4}`, propertiesOf(t, h.shop(t).Spec.Components[1].Traits[0].Properties))
	_, _, err = h.edit(t, NewTraitCommand, "delete shop api scaler")
	require.NoError(t, err)
	_, _, err = h.edit(t, NewTraitCommand, "delete shop api scaler")
	exits(t, ui.CodeFailed, err, "component api has no trait scaler: it has labels")
	_, _, err = h.edit(t, NewTraitCommand, "delete shop db labels")
	exits(t, ui.CodeFailed, err, "component db has no traits")
}

func TestPolicies(t *testing.T) {
	agreeing(t)
	h := editHub(t, nil)
	_, errOut, err := h.edit(t, PolicyCommandGroup, "add shop us --type topology --set clusters[0]=us")
	require.NoError(t, err, errOut)
	require.Contains(t, errOut, "No step of the workflow uses us yet")
	_, _, err = h.edit(t, PolicyCommandGroup, "edit shop us --set clusters[0]=us-2")
	require.NoError(t, err)
	require.JSONEq(t, `{"clusters":["us-2"]}`, propertiesOf(t, h.shop(t).Spec.Policies[1].Properties))
	_, _, err = h.edit(t, PolicyCommandGroup, "delete shop eu")
	exits(t, ui.CodeFailed, err, "policy eu is used by step deploy")
	_, _, err = h.edit(t, PolicyCommandGroup, "delete shop us")
	require.NoError(t, err)
	require.Len(t, h.shop(t).Spec.Policies, 1)
}

func TestAnApplicationThatIsPublishedKeepsAChangeUntilThen(t *testing.T) {
	agreeing(t)
	h := editHub(t, func(a *v1beta1.Application) { oam.SetPublishVersion(a, "one") })
	_, errOut, err := h.edit(t, NewComponentsCommand, "edit shop api --set image=api:2")
	require.NoError(t, err)
	require.Contains(t, errOut, "It is saved, and deploys once shop is next published.")
	require.Contains(t, errOut, "vela up shop -n prod --publish-version <version>")
	require.Equal(t, "one", oam.GetPublishVersion(h.shop(t)))

	_, _, err = h.edit(t, NewComponentsCommand, "edit shop api --set image=api:3 --publish-version one")
	exits(t, ui.CodeUsage, err, "published as one already")
	_, errOut, err = h.edit(t, NewComponentsCommand, "edit shop api --set image=api:3 --publish-version two")
	require.NoError(t, err)
	require.Contains(t, errOut, "It deploys at once, as version two.")
	require.Equal(t, "two", oam.GetPublishVersion(h.shop(t)))
}

func TestAChangeIsSavedOverTheControllersWritesButNotAnyoneElses(t *testing.T) {
	agreeing(t)
	// meanwhile makes a change of its own ahead of each of the first few updates.
	meanwhile := func(h *placesHub, times int, change func(*v1beta1.Application)) {
		h.Client = interceptor.NewClient(h.Client.(client.WithWatch), interceptor.Funcs{
			Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
				if times > 0 {
					times--
					now := &v1beta1.Application{}
					require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(o), now))
					change(now)
					require.NoError(t, c.Update(ctx, now))
				}
				return c.Update(ctx, o, opts...)
			}})
	}
	h := editHub(t, nil)
	meanwhile(h, 3, func(a *v1beta1.Application) {
		metav1.SetMetaDataAnnotation(&a.ObjectMeta, "seen", a.Annotations["seen"]+"x")
	})
	_, errOut, err := h.edit(t, NewComponentsCommand, "edit shop api --set image=api:2")
	require.NoError(t, err, errOut)
	shop := h.shop(t)
	require.Contains(t, propertiesOf(t, shop.Spec.Components[1].Properties), `"image":"api:2"`)
	require.Equal(t, "xxx", shop.Annotations["seen"], "what the controller wrote stays")

	for what, change := range map[string]func(*v1beta1.Application){
		"spec":    func(a *v1beta1.Application) { a.Spec.Components[0].Type = "webservice" },
		"version": func(a *v1beta1.Application) { oam.SetPublishVersion(a, "theirs") },
	} {
		h = editHub(t, nil)
		meanwhile(h, 1, change)
		_, _, err = h.edit(t, NewComponentsCommand, "edit shop api --set image=api:2")
		require.ErrorContains(t, err, "changed meanwhile", what)
		require.Contains(t, propertiesOf(t, h.shop(t).Spec.Components[1].Properties), `"image":"api:1"`, what)
	}
}

func TestAnApplicationThatVelaUXKeepsIsNotEdited(t *testing.T) {
	agreeing(t)
	t.Setenv("VELAUX_URL", "https://velaux.example.com")
	h := editHub(t, func(a *v1beta1.Application) { a.Annotations[oam.AnnotationAppName] = "shop" })
	_, _, err := h.edit(t, NewComponentsCommand, "delete shop api")
	exits(t, ui.CodeFailed, err, "Edit it at https://velaux.example.com/applications/shop/config")
	require.Len(t, h.shop(t).Spec.Components, 2)
}

func TestAnApplicationIsEditedInARole(t *testing.T) {
	agreeing(t)
	h := editHub(t, nil)
	lends(t, h.rolloutHub, "", clusterAdmin)
	h.mayNot = func(a *authorizationv1.ResourceAttributes) bool { return !h.role && a.Verb == "update" }
	const line = "edit shop api --set token=hunter9"
	_, _, err := h.edit(t, NewComponentsCommand, line)
	exits(t, ui.CodeNotPermitted, err, "you may not change applications shop in prod. This would work:\n")
	require.Contains(t, err.Error(), "component edit shop api --namespace prod --set token=... --as-role vela-system/cluster-admin --reason ...")
	require.NotContains(t, err.Error(), "hunter9")

	_, errOut, err := h.edit(t, NewComponentsCommand, line+" --as-role vela-system/cluster-admin --reason INC-1")
	require.NoError(t, err, errOut)
	require.Contains(t, errOut, "Using cluster-admin in vela-system until ")
	require.NotContains(t, errOut, "hunter9")
	require.Contains(t, propertiesOf(t, h.shop(t).Spec.Components[1].Properties), "hunter9")
}

func TestARefusalByTheHubIsNotAboutWhoAsks(t *testing.T) {
	agreeing(t)
	h := editHub(t, nil)
	h.fail = func(verb string, _ any) error {
		if verb == "update" {
			return apierrors.NewForbidden(schema.GroupResource{Group: "core.oam.dev", Resource: "applications"}, "shop", nil)
		}
		return nil
	}
	_, _, err := h.edit(t, NewComponentsCommand, "edit shop api --set image=api:2")
	exits(t, ui.CodeNotPermitted, err, "forbidden")
	require.NotContains(t, err.Error(), "role")
}

// toldOfWebservice has the hub tell of webservice alone, to somebody who may read no definition.
func toldOfWebservice(t *testing.T, h *placesHub, spec map[string]any) {
	t.Helper()
	scheme := runtime.NewScheme()
	view := &unstructured.Unstructured{Object: map[string]any{"apiVersion": viewsGroupVersion.String(), "kind": "Definition",
		"metadata": map[string]any{"name": "vela-system.webservice", "namespace": "prod"},
		"spec":     map[string]any{"kind": "component", "home": "vela-system", "name": "webservice"}}}
	for k, v := range spec {
		view.Object["spec"].(map[string]any)[k] = v
	}
	views := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(scheme, map[schema.GroupVersionResource]string{viewsGroupVersion.WithResource("definitions"): "DefinitionList"}, view)
	openViews = func(velaargs.Args) (dynamic.Interface, error) { return views, nil }
	h.fail = func(_ string, o any) error {
		switch o.(type) {
		case *v1beta1.ComponentDefinition, *v1beta1.ComponentDefinitionList, *corev1.ConfigMap, *unstructured.UnstructuredList, *metav1.PartialObjectMetadataList, *v1beta1.DefinitionRevision:
			return apierrors.NewForbidden(schema.GroupResource{Group: "core.oam.dev", Resource: "componentdefinitions"}, "", nil)
		}
		return nil
	}
}

func TestSomebodyWhoMayNotReadDefinitionsHasTheSameForm(t *testing.T) {
	agreeing(t)
	parameters := []any{}
	require.NoError(t, json.Unmarshal([]byte(webserviceForm), &parameters))
	api := map[string]any{}
	require.NoError(t, json.Unmarshal([]byte(webserviceSchema), &api))
	for name, spec := range map[string]map[string]any{
		"the form":                       {"form": map[string]any{"parameters": parameters}, "schema": api},
		"the schema, on an older server": {"schema": api},
	} {
		t.Run(name, func(t *testing.T) {
			h := editHub(t, nil)
			toldOfWebservice(t, h, spec)
			_, _, err := h.edit(t, NewComponentsCommand, "add shop web --type webservice")
			exits(t, ui.CodeUsage, err, "missing image")
			_, _, err = h.edit(t, NewComponentsCommand, "add shop web --type worker")
			exits(t, ui.CodeUsage, err, "there is no component type worker that prod may use")
			_, errOut, err := h.edit(t, NewComponentsCommand, "add shop web --type webservice --set image=web:1")
			require.NoError(t, err, errOut)
			require.Len(t, h.shop(t).Spec.Components, 3)
		})
	}
}
