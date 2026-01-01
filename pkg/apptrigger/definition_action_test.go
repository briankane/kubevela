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

package apptrigger

import (
	"context"
	"testing"

	triggerv1alpha1 "github.com/kubevela/kube-trigger/api/core/v1alpha1"
	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/util/validation/field"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
)

func actionDefinition(name, template string) *triggerv1alpha1.ActionDefinition {
	return &triggerv1alpha1.ActionDefinition{
		ObjectMeta: metav1.ObjectMeta{Namespace: DefinitionNamespace, Name: name},
		Spec:       triggerv1alpha1.ActionDefinitionSpec{Templates: map[string]string{"main.cue": template}},
	}
}

func newConfigMap(namespace, name string) *corev1.ConfigMap {
	return &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name}}
}

func actionClient(t *testing.T, funcs interceptor.Funcs, objs ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, triggerv1alpha1.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))
	mapper := meta.NewDefaultRESTMapper(nil)
	mapper.Add(corev1.SchemeGroupVersion.WithKind("ConfigMap"), meta.RESTScopeNamespace)
	mapper.Add(corev1.SchemeGroupVersion.WithKind("Namespace"), meta.RESTScopeRoot)
	mapper.Add(triggerv1alpha1.GroupVersion.WithKind("ActionDefinition"), meta.RESTScopeNamespace)
	mapper.Add(triggerv1alpha1.GroupVersion.WithKind("TriggerDefinition"), meta.RESTScopeNamespace)
	mapper.Add(v1beta1.SchemeGroupVersion.WithKind("Application"), meta.RESTScopeNamespace)
	mapper.Add(schema.GroupVersionKind{Group: "core.oam.dev", Version: "v1alpha1", Kind: "WorkflowRun"}, meta.RESTScopeNamespace)
	return fake.NewClientBuilder().WithScheme(scheme).WithRESTMapper(mapper).WithObjects(objs...).WithInterceptorFuncs(funcs).Build()
}

func act(t *testing.T, cli client.Client, typ, props string) error {
	t.Helper()
	a := v1beta1.ApplicationTriggerAction{Type: typ}
	if props != "" {
		a.Properties = &runtime.RawExtension{Raw: []byte(props)}
	}
	run, err := NewDefinitionAction(cli, nil, a)
	require.NoError(t, err)
	return run.Run(context.Background(), engine.Event{Owner: Owner(app()), Trigger: "x", Context: map[string]interface{}{
		"event": "update", "data": map[string]interface{}{"release": "v2"}}})
}

const stamp = `
import "vela/kube"

patch: kube.#Patch & {
	$params: {
		resource: {apiVersion: "v1", kind: "ConfigMap", metadata: name: parameter.name}
		patch: {type: "merge", data: data: {release: parameter.release, by: context.appName, on: context.event}}
	}
}
parameter: {
	name:    string
	release: string
}
`

func TestADefinitionActionRunsWithTheEvent(t *testing.T) {
	cli := actionClient(t, interceptor.Funcs{}, app(), actionDefinition("stamp", stamp), newConfigMap("shop", "release"))
	require.NoError(t, act(t, cli, "stamp", `{"name":"release","release":"$(context.data.release)"}`))
	cm := &corev1.ConfigMap{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKey{Namespace: "shop", Name: "release"}, cm))
	require.Equal(t, map[string]string{"release": "v2", "by": "shop", "on": "update"}, cm.Data)
}

func TestADefinitionActionAppliesGetsAndLists(t *testing.T) {
	cli := actionClient(t, interceptor.Funcs{}, app(), newConfigMap("shop", "a"), newConfigMap("shop", "b"), newConfigMap("billing", "c"), actionDefinition("copy", `
import "vela/kube"

all: kube.#List & {$params: resource: {apiVersion: "v1", kind: "ConfigMap"}}
one: kube.#Get & {$params: resource: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "a"}}
out: kube.#Apply & {
	$params: resource: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "out", data: {
		seen: "\(len(all.$returns.items))"
		from: one.$returns.metadata.namespace
	}}
}
`))
	require.NoError(t, act(t, cli, "copy", ""))
	cm := &corev1.ConfigMap{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKey{Namespace: "shop", Name: "out"}, cm))
	require.Equal(t, map[string]string{"seen": "2", "from": "shop"}, cm.Data, "a list covers the Application's namespace")
}

// Whatever a template asks for, it stays in the Application's namespace on the hub.
func TestADefinitionActionIsHeldToTheApplicationsNamespace(t *testing.T) {
	cases := map[string]struct{ call, want string }{
		"patch another namespace": {`kube.#Patch & {$params: {resource: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "c", namespace: "billing"}}, patch: {type: "merge", data: data: x: "y"}}}`, "own namespace (shop) only"},
		"apply to another":        {`kube.#Apply & {$params: resource: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "c", namespace: "billing"}}}`, "own namespace (shop) only"},
		"get from another":        {`kube.#Get & {$params: resource: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "c", namespace: "billing"}}}`, "own namespace (shop) only"},
		"list another":            {`kube.#List & {$params: {resource: {apiVersion: "v1", kind: "ConfigMap"}, filter: namespace: "billing"}}`, "own namespace (shop) only"},
		"a cluster-scoped object": {`kube.#Apply & {$params: resource: {apiVersion: "v1", kind: "Namespace", metadata: name: "new"}}`, "cluster-scoped"},
		"another cluster":         {`kube.#Get & {$params: {cluster: "prod", resource: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "a"}}}`, "the hub only"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			cli := actionClient(t, interceptor.Funcs{}, app(), newConfigMap("billing", "c"), actionDefinition("x", "import \"vela/kube\"\n\ncall: "+c.call+"\n"))
			require.ErrorContains(t, act(t, cli, "x", ""), c.want)
			cm := &corev1.ConfigMap{}
			require.NoError(t, cli.Get(context.Background(), client.ObjectKey{Namespace: "billing", Name: "c"}, cm))
			require.Empty(t, cm.Data)
		})
	}
}

// The template's calls carry the Application's user; reading the definition
// and the Application is the controller's own.
func TestADefinitionActionRunsAsTheApplication(t *testing.T) {
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.AuthenticateApplication, true)
	withUser := auth.AuthenticationWithUser
	auth.AuthenticationWithUser = true
	t.Cleanup(func() { auth.AuthenticationWithUser = withUser })

	a := app()
	a.Annotations = map[string]string{oam.AnnotationApplicationUsername: "aoife"}
	who := map[string]string{}
	cli := actionClient(t, interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
			u, named := auth.NamedUserFrom(ctx)
			require.False(t, named, "%T read as %v", obj, u)
			return c.Get(ctx, key, obj, opts...)
		},
		Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, p client.Patch, opts ...client.PatchOption) error {
			if u, named := auth.NamedUserFrom(ctx); named {
				who[obj.GetName()] = u.GetName()
			}
			return c.Patch(ctx, obj, p, opts...)
		},
	}, a, actionDefinition("stamp", stamp), newConfigMap("shop", "release"))
	require.NoError(t, act(t, cli, "stamp", `{"name":"release","release":"v2"}`))
	require.Equal(t, map[string]string{"release": "aoife"}, who)
}

func TestADefinitionActionFails(t *testing.T) {
	remade := app()
	remade.UID = "uid-2"
	cases := map[string]struct {
		app        *v1beta1.Application
		typ, props string
		want       string
	}{
		"no such definition":        {app(), "missing", "", "no ActionDefinition missing"},
		"a parameter left out":      {app(), "stamp", `{"name":"release"}`, "release"},
		"a parameter of wrong type": {app(), "stamp", `{"name":"release","release":2}`, "release"},
		"an Application made again": {remade, "stamp", `{"name":"release","release":"v2"}`, "deleted and made again"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			cli := actionClient(t, interceptor.Funcs{}, c.app, actionDefinition("stamp", stamp), newConfigMap("shop", "release"))
			require.ErrorContains(t, act(t, cli, c.typ, c.props), c.want)
		})
	}
}

func TestADefinitionActionTakesAWholeNumber(t *testing.T) {
	cli := actionClient(t, interceptor.Funcs{}, app(), actionDefinition("counted", "parameter: n: int\n"))
	require.NoError(t, act(t, cli, "counted", `{"n":3}`))
	require.Nil(t, CheckDefinition(context.Background(), cli, v1beta1.ApplicationTriggerAction{Type: "counted",
		Properties: &runtime.RawExtension{Raw: []byte(`{"n":3}`)}}, field.NewPath("action")))
}

func TestCheckDefinition(t *testing.T) {
	usesEvent := actionDefinition("uses-event", "x: context.data.release\nparameter: name: string\n")
	cli := actionClient(t, interceptor.Funcs{}, actionDefinition("stamp", stamp), usesEvent)
	cases := map[string]struct{ typ, props, want string }{
		"good":                         {"stamp", `{"name":"release","release":"v2"}`, ""},
		"reads the event":              {"stamp", `{"name":"release","release":"$(context.data.release)"}`, ""},
		"its template reads the event": {"uses-event", `{"name":"a"}`, ""},
		"a parameter left out":         {"stamp", `{"name":"release"}`, "action.properties"},
		"a type with no definition":    {"restart-workflw", "", "no ActionDefinition restart-workflw in vela-system"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			a := v1beta1.ApplicationTriggerAction{Type: c.typ}
			if c.props != "" {
				a.Properties = &runtime.RawExtension{Raw: []byte(c.props)}
			}
			err := CheckDefinition(context.Background(), cli, a, field.NewPath("action"))
			if c.want == "" {
				require.Nil(t, err)
				return
			}
			require.NotNil(t, err)
			require.Contains(t, err.Error(), c.want)
		})
	}
}

// Adding a package widens what every action can do for an Application.
func TestActionPackagesAreDeliberate(t *testing.T) {
	var names []string
	for _, p := range ActionPackages() {
		names = append(names, p.GetName())
	}
	require.ElementsMatch(t, []string{"kube", "application", "notify", "http", "base64", "cue", "util"}, names)
}
