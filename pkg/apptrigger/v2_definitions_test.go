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
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"cuelang.org/go/cue"
	triggerv1alpha1 "github.com/kubevela/kube-trigger/api/core/v1alpha1"
	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	v2engine "github.com/oam-dev/kubevela/pkg/definition/structured/engine"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// topFields are the regular fields a template declares at the top, but its
// parameter: what the trigger engine or an action reads from it.
func topFields(t *testing.T, compiler *cuex.Compiler, template string) []string {
	t.Helper()
	v, err := compiler.CompileStringWithOptions(context.Background(), template+"\nparameter: _\ncontext: _\n", cuex.DisableResolveProviderFunctions{})
	require.NoError(t, err)
	it, err := v.Fields(cue.Optional(true))
	require.NoError(t, err)
	var out []string
	for it.Next() {
		if s := it.Selector().String(); s != "parameter" && s != "context" {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// Every shipped trigger and action converts to a v2 Definition whose program
// declares what its template does, compiled as the trigger engine and an
// action compile it.
func TestShippedTriggersAndActionsAsDefinitions(t *testing.T) {
	for dir, compiler := range map[string]*cuex.Compiler{"triggers": TriggerCompiler.Get(), "actions": ActionCompiler.Get()} {
		files, err := filepath.Glob(filepath.Join("../../vela-templates/definitions", dir, "*.yaml"))
		require.NoError(t, err)
		require.NotEmpty(t, files)
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".yaml")
			t.Run(dir+"/"+name, func(t *testing.T) {
				data, err := os.ReadFile(f)
				require.NoError(t, err)
				raw, err := crate.LegacyMember(f, data)
				require.NoError(t, err)
				var member string
				require.NoError(t, json.Unmarshal(raw, &member))
				spec, ok, err := structured.Read(member, func(s string) (cue.Value, error) {
					return compiler.CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
				})
				require.NoError(t, err)
				require.True(t, ok)
				program, err := v2engine.Program(spec)
				require.NoError(t, err)

				legacy, err := legacyTemplate(data)
				require.NoError(t, err)
				require.Equal(t, topFields(t, compiler, legacy), topFields(t, compiler, program))
			})
		}
	}
}

// legacyTemplate is a shipped object's main.cue.
func legacyTemplate(data []byte) (string, error) {
	var obj struct {
		Spec struct {
			Templates map[string]string `json:"templates"`
		} `json:"spec"`
	}
	if err := yaml.Unmarshal(data, &obj); err != nil {
		return "", err
	}
	return obj.Spec.Templates["main.cue"], nil
}

// v2Definition is main, a trigger's or action's template, as the Definition
// it converts to.
func v2Definition(t *testing.T, typ, name, main string) *v2alpha1.Definition {
	t.Helper()
	src, err := structured.TemplatesSource(typ, name, "A test "+typ+".", nil, main)
	require.NoError(t, err)
	member, err := structured.FromLegacyObject(src, structured.ObjectMeta{})
	require.NoError(t, err)
	compiler := map[string]*cuex.Compiler{"trigger": TriggerCompiler.Get(), "action": ActionCompiler.Get()}[typ]
	spec, ok, err := structured.Read(member, func(s string) (cue.Value, error) {
		return compiler.CompileStringWithOptions(context.Background(), s, cuex.DisableResolveProviderFunctions{})
	})
	require.NoError(t, err)
	require.True(t, ok)
	return &v2alpha1.Definition{ObjectMeta: metav1.ObjectMeta{Namespace: DefinitionNamespace, Name: name}, Spec: *spec}
}

// v2Client is actionClient with Definitions known to the client, and
// installed when crd is: the controller's scheme always has them.
func v2Client(t *testing.T, crd bool, objs ...client.Object) client.Client {
	t.Helper()
	scheme := runtime.NewScheme()
	require.NoError(t, v1beta1.AddToScheme(scheme))
	require.NoError(t, triggerv1alpha1.AddToScheme(scheme))
	require.NoError(t, corev1.AddToScheme(scheme))
	require.NoError(t, v2alpha1.AddToScheme(scheme))
	mapper := meta.NewDefaultRESTMapper(nil)
	mapper.Add(corev1.SchemeGroupVersion.WithKind("ConfigMap"), meta.RESTScopeNamespace)
	mapper.Add(triggerv1alpha1.GroupVersion.WithKind("ActionDefinition"), meta.RESTScopeNamespace)
	mapper.Add(triggerv1alpha1.GroupVersion.WithKind("TriggerDefinition"), meta.RESTScopeNamespace)
	if crd {
		mapper.Add(v2alpha1.DefinitionGroupVersionKind, meta.RESTScopeNamespace)
	}
	mapper.Add(v1beta1.SchemeGroupVersion.WithKind("Application"), meta.RESTScopeNamespace)
	mapper.Add(v1beta1.SchemeGroupVersion.WithKind(v1beta1.DefinitionRevisionKind), meta.RESTScopeNamespace)
	return fake.NewClientBuilder().WithScheme(scheme).WithRESTMapper(mapper).WithObjects(objs...).Build()
}

// An action stored as a Definition runs as its ActionDefinition does.
func TestAV2ActionRunsWithTheEvent(t *testing.T) {
	cli := v2Client(t, true, app(), v2Definition(t, "action", "stamp", stamp), newConfigMap("shop", "release"))
	require.NoError(t, act(t, cli, "stamp", `{"name":"release","release":"$(context.data.release)"}`))
	cm := &corev1.ConfigMap{}
	require.NoError(t, cli.Get(context.Background(), client.ObjectKey{Namespace: "shop", Name: "release"}, cm))
	require.Equal(t, map[string]string{"release": "v2", "by": "shop", "on": "update"}, cm.Data)
}

// A trigger is read from a Definition of it before its TriggerDefinition; a
// Definition of another role by the same name is not it.
func TestATriggerIsReadFromItsDefinitionFirst(t *testing.T) {
	const main = `parameter: {name: string}
watch: {apiVersion: "v1", kind: "ConfigMap", name: parameter.name}
schema: {name: string}
output: {name: context.data.metadata.name}
`
	legacy := &triggerv1alpha1.TriggerDefinition{
		ObjectMeta: metav1.ObjectMeta{Namespace: DefinitionNamespace, Name: "cm"},
		Spec:       triggerv1alpha1.TriggerDefinitionSpec{Templates: map[string]string{"main.cue": main}},
	}
	template, err := LoadTrigger(context.Background(), v2Client(t, true, legacy, v2Definition(t, "trigger", "cm", main)), "cm")
	require.NoError(t, err)
	require.Contains(t, template, "\nwatch: _def.watch\n")

	action := v2Definition(t, "action", "cm", stamp)
	template, err = LoadTrigger(context.Background(), v2Client(t, true, legacy, action), "cm")
	require.NoError(t, err)
	require.Equal(t, main, template)

	// Without the Definition CRD, the TriggerDefinition is read.
	template, err = LoadTrigger(context.Background(), v2Client(t, false, legacy), "cm")
	require.NoError(t, err)
	require.Equal(t, main, template)
}

// A trigger or an action stored as a Definition is pinned with @v<n> to
// the Definition that revision holds; a pin with no such revision, or of a
// legacy kind, which has none, is refused.
func TestAV2TriggerOrActionIsPinnedByRevision(t *testing.T) {
	const then = `parameter: {name: string}
watch: {apiVersion: "v1", kind: "ConfigMap", name: parameter.name}
schema: {name: string}
output: {name: context.data.metadata.name}
`
	now := strings.Replace(then, `kind: "ConfigMap"`, `kind: "Secret"`, 1)
	live, old := v2Definition(t, "trigger", "cm", now), v2Definition(t, "trigger", "cm", then)
	rev := &v1beta1.DefinitionRevision{
		ObjectMeta: metav1.ObjectMeta{Namespace: DefinitionNamespace, Name: "cm-v1", Labels: map[string]string{oam.LabelV2DefinitionName: "cm"}},
		Spec:       v1beta1.DefinitionRevisionSpec{Revision: 1, DefinitionType: common.DefinitionV2Type, Definition: old},
	}
	legacy := &triggerv1alpha1.ActionDefinition{
		ObjectMeta: metav1.ObjectMeta{Namespace: DefinitionNamespace, Name: "old-stamp"},
		Spec:       triggerv1alpha1.ActionDefinitionSpec{Templates: map[string]string{"main.cue": stamp}},
	}
	cli := v2Client(t, true, live, rev, legacy)
	ctx := context.Background()

	pinned, err := LoadTrigger(ctx, cli, "cm@v1")
	require.NoError(t, err)
	want, err := v2engine.Program(&old.Spec)
	require.NoError(t, err)
	require.Equal(t, want, pinned)

	current, err := LoadTrigger(ctx, cli, "cm")
	require.NoError(t, err)
	require.NotEqual(t, pinned, current)

	_, err = LoadTrigger(ctx, cli, "cm@v2")
	require.ErrorContains(t, err, "no revision 2 of trigger cm")
	_, err = LoadAction(ctx, cli, "cm@v1")
	require.ErrorContains(t, err, "revision 1 of cm is no action")
	_, err = LoadAction(ctx, cli, "old-stamp@v1")
	require.ErrorContains(t, err, "no revision 1 of action old-stamp")
}

// A crate carries the shipped triggers and actions as its members, as YAML,
// each read with the packages its engine compiles it with.
func TestTreeTriggersAndActions(t *testing.T) {
	dir := t.TempDir()
	for p, s := range map[string]string{
		"_crate.cue":      "crate: \"kit\"\nversion: \"1.0.0\"\n",
		"v1/_version.cue": "apiVersion: \"v1\"\n",
	} {
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o750))
		require.NoError(t, os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "v1/definitions"), 0o750))
	var want []string
	for _, kind := range []string{"triggers", "actions"} {
		files, err := filepath.Glob(filepath.Join("../../vela-templates/definitions", kind, "*.yaml"))
		require.NoError(t, err)
		for _, f := range files {
			data, err := os.ReadFile(f)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(filepath.Join(dir, "v1/definitions", filepath.Base(f)), data, 0o600))
			want = append(want, strings.TrimSuffix(filepath.Base(f), ".yaml"))
		}
	}
	doc, warnings, err := crate.TreeDocument(os.DirFS(dir))
	require.NoError(t, err)
	require.Empty(t, warnings)
	c, err := crate.ReadDocument(doc)
	require.NoError(t, err)
	var got []string
	for _, d := range c.Lines["v1"].Definitions {
		require.Contains(t, []string{"trigger", "action"}, headerType(t, d), u(d).GetName())
		got = append(got, u(d).GetName())
	}
	require.ElementsMatch(t, want, got)
}

func headerType(t *testing.T, obj map[string]interface{}) string {
	t.Helper()
	typ, _, err := unstructured.NestedString(obj, "spec", "header", "type")
	require.NoError(t, err)
	return typ
}

func u(obj map[string]interface{}) *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: obj}
}
