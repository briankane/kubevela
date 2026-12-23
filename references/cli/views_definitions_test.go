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
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	clienttesting "k8s.io/client-go/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// Tests run against no hub's views unless they serve some.
func init() {
	openViews = func(common.Args) (dynamic.Interface, error) { return nil, errViewsNotServed }
}

func viewed(home, name, kind string, spec map[string]interface{}, annotations map[string]string) *unstructured.Unstructured {
	s := map[string]interface{}{"kind": kind, "home": home, "name": name}
	for k, v := range spec {
		s[k] = v
	}
	u := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": viewsGroupVersion.String(), "kind": "Definition", "spec": s}}
	u.SetName(home + "." + name)
	u.SetNamespace("payments-api")
	u.SetLabels(map[string]string{"vela.oam.dev/kind": kind})
	u.SetAnnotations(annotations)
	return u
}

// asMember is someone of payments-api: no raw read of any definition, and the project's views. A read of the hub's
// own list is counted as a failure by whoever asks for it, since it is Forbidden.
func asMember(t *testing.T, project string) common.Args {
	t.Helper()
	paramSchema := map[string]interface{}{"type": "object", "required": []interface{}{"image"},
		"properties": map[string]interface{}{"image": map[string]interface{}{"type": "string", "description": "Which image"}}}
	dc := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{viewsGroupVersion.WithResource("definitions"): "DefinitionList"},
		viewed("vela-system", "webservice", "component", map[string]interface{}{"description": "a web service", "schema": paramSchema,
			"workload": map[string]interface{}{"type": "deployments.apps"}}, map[string]string{"definition.oam.dev/description": "a web service"}),
		viewed("vela-system", "scaler", "trait", map[string]interface{}{"appliesTo": []interface{}{"deployments.apps"}}, map[string]string{"definition.oam.dev/deprecated-by": "addon/x@2.0.0"}),
		viewed("payments-api", "checkout", "component", map[string]interface{}{"workload": map[string]interface{}{"type": "jobs.batch"}}, nil),
		viewed("vela-system", "base", "component", map[string]interface{}{"abstract": true}, nil),
	)
	dc.PrependReactor("*", "definitions", func(a clienttesting.Action) (bool, runtime.Object, error) {
		if a.GetNamespace() != "payments-api" {
			return true, nil, apierrors.NewForbidden(schema.GroupResource{Group: "vela.oam.dev", Resource: "definitions"}, "", nil)
		}
		return false, nil, nil
	})
	was, wasNS := openViews, workingNamespace
	openViews = func(common.Args) (dynamic.Interface, error) { return dc, nil }
	workingNamespace = func(common.Args) string { return project }
	t.Cleanup(func() { openViews, workingNamespace = was, wasNS })

	forbidden := func(what string) error {
		return apierrors.NewForbidden(schema.GroupResource{Group: "core.oam.dev", Resource: what}, "", nil)
	}
	args := common.Args{}
	args.SetClient(interceptor.NewClient(fake.NewClientBuilder().WithScheme(common.Scheme).Build(), interceptor.Funcs{
		List: func(_ context.Context, _ client.WithWatch, _ client.ObjectList, _ ...client.ListOption) error {
			return forbidden("definitions")
		},
		Get: func(_ context.Context, _ client.WithWatch, _ client.ObjectKey, _ client.Object, _ ...client.GetOption) error {
			return forbidden("definitions")
		},
	}))
	return args
}

func runDef(t *testing.T, c common.Args, args ...string) (string, error) {
	t.Helper()
	out := &bytes.Buffer{}
	cmd := NewDefinitionListCommand(c)
	switch args[0] {
	case "get":
		cmd = NewDefinitionGetCommand(c)
	case "list-deprecated":
		cmd = NewDefinitionListDeprecatedCommand(c)
	case "definitions":
		cmd = newProjectViewCommands(c, cmdutil.IOStreams{Out: out, ErrOut: out})[0]
	}
	initCommand(cmd)
	cmd.SetOut(out)
	cmd.SetErr(out)
	cmd.SetArgs(args[1:])
	err := cmd.Execute()
	return out.String(), err
}

func TestAMemberListsWhatTheirProjectMayUse(t *testing.T) {
	c := asMember(t, "payments-api")
	out, err := runDef(t, c, "list")
	require.NoError(t, err)
	require.Regexp(t, `webservice\s+ComponentDefinition\s+vela-system\s+a web service`, out)
	require.Regexp(t, `checkout\s+ComponentDefinition\s+payments-api`, out)
	require.Contains(t, out, "scaler")
	require.NotContains(t, out, "base", "an abstract definition is listed only when asked for")

	out, err = runDef(t, c, "list", "-t", "trait")
	require.NoError(t, err)
	require.Contains(t, out, "scaler")
	require.NotContains(t, out, "webservice")

	out, err = runDef(t, c, "list", "-n", "payments-api")
	require.NoError(t, err)
	require.Contains(t, out, "checkout")
	require.NotContains(t, out, "webservice")

	_, err = runDef(t, c, "list", "--all")
	require.ErrorContains(t, err, "--all")

	out, err = runDef(t, c, "list-deprecated")
	require.NoError(t, err)
	require.Regexp(t, `scaler\s+TraitDefinition\s+vela-system\s+deprecated`, out)
	require.NotContains(t, out, "webservice")

	out, err = runDef(t, c, "definitions")
	require.NoError(t, err, "the current project needs no -n")
	require.Contains(t, out, "webservice")

	b := &bytes.Buffer{}
	require.NoError(t, PrintInstalledCompDef(c, cmdutil.IOStreams{Out: b, ErrOut: b}, nil))
	require.Regexp(t, `webservice\s+deployments.apps\s+a web service`, b.String())
	require.NotContains(t, b.String(), "scaler")
	b.Reset()
	require.NoError(t, PrintInstalledTraitDef(c, cmdutil.IOStreams{Out: b, ErrOut: b}, nil))
	require.Regexp(t, `scaler\s+\[deployments.apps\]`, b.String())
	require.NotContains(t, b.String(), "webservice")
}

func TestAMemberWithNoRoleInTheNamespaceIsToldToChooseAProject(t *testing.T) {
	c := asMember(t, "default")
	_, err := runDef(t, c, "list")
	require.ErrorContains(t, err, "vela project use")
}

func TestAMemberGetsADefinitionWithoutItsCode(t *testing.T) {
	c := asMember(t, "payments-api")
	out, err := runDef(t, c, "get", "webservice")
	require.NoError(t, err)
	require.Contains(t, out, "name: webservice")
	require.Contains(t, out, "description: Which image")

	_, err = runDef(t, c, "get", "k8s-objects")
	require.EqualError(t, err, "definition not found")
	_, err = runDef(t, c, "get", "webservice", "--revisions")
	require.ErrorContains(t, err, "revisions")
}

func TestAMembersDocsComeFromTheView(t *testing.T) {
	c := asMember(t, "payments-api")
	caps, err := givenCapabilities(context.Background(), c, "payments-api", "webservice", 0, "")
	require.NoError(t, err)
	require.Len(t, caps, 1)
	require.Contains(t, caps[0].CueTemplate, `"image": string`)

	// A definition kept from the project is answered as one that does not exist is.
	_, hidden := givenCapabilities(context.Background(), c, "payments-api", "k8s-objects", 0, "")
	require.EqualError(t, hidden, "could not find k8s-objects in namespace payments-api, or vela-system")

	_, err = givenCapabilities(context.Background(), c, "payments-api", "webservice", 2, "")
	require.ErrorContains(t, err, "revision")
}

// Whoever may read the hub's own definitions keeps the docs made from the code, and --all.
func TestAnAuthorKeepsTheHubsOwnDefinitions(t *testing.T) {
	asMember(t, "payments-api")
	args := common.Args{}
	args.SetClient(fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(
		&v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "webservice"}},
		&v1beta1.WorkloadDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "jobs.batch"}},
		&v1beta1.ComponentDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: "k8s-objects"}}).Build())
	caps, err := givenCapabilities(context.Background(), args, "payments-api", "webservice", 0, "")
	require.NoError(t, err)
	require.Nil(t, caps)
	require.False(t, keptFrom(context.Background(), args, "payments-api", "webservice"))
	require.True(t, keptFrom(context.Background(), args, "payments-api", "k8s-objects"))

	out, err := runDef(t, args, "list")
	require.NoError(t, err)
	require.NotContains(t, out, "k8s-objects", "a listing is the project's, whoever reads it")
	out, err = runDef(t, args, "list", "--all")
	require.NoError(t, err)
	require.Regexp(t, `webservice\s+ComponentDefinition\s+vela-system\s+yes`, out)
	require.Regexp(t, `k8s-objects\s+ComponentDefinition\s+vela-system\s+no`, out)
	require.NotRegexp(t, `jobs.batch.*(yes|no)`, out, "an Application names no workload definition, so nothing decides it")
}
