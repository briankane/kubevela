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
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	openapiv2 "github.com/google/gnostic-models/openapiv2"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	"k8s.io/client-go/rest"
	clienttesting "k8s.io/client-go/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	oamcommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/appfile/dryrun"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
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

// Reading a project's revisions as a member goes by the view, and what comes back is what the commands read.
func TestAMemberReadsRevisionsWithoutTheirCode(t *testing.T) {
	app := map[string]interface{}{"apiVersion": "core.oam.dev/v1beta1", "kind": "Application", "metadata": map[string]interface{}{"name": "shop"},
		"spec": map[string]interface{}{"components": []interface{}{map[string]interface{}{"name": "web", "type": "webservice"}}}}
	rev := func(name string, spec map[string]interface{}) *unstructured.Unstructured {
		u := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": viewsGroupVersion.String(), "kind": "Revision",
			"spec": spec, "status": map[string]interface{}{"succeeded": true, "workflow": map[string]interface{}{"finished": true}}}}
		u.SetName(name)
		u.SetNamespace("payments-api")
		u.SetLabels(map[string]string{"app.oam.dev/name": "shop"})
		return u
	}
	dc := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(),
		map[schema.GroupVersionResource]string{viewsGroupVersion.WithResource("revisions"): "RevisionList"},
		rev("shop-v1", map[string]interface{}{"application": app, "definitions": []interface{}{map[string]interface{}{"kind": "component", "name": "webservice"}}}),
		rev("shop-v2", map[string]interface{}{"application": map[string]interface{}{"spec": map[string]interface{}{"components": []interface{}{}}}, "undecoded": "corrupt"}))
	args := asMember(t, "payments-api")
	openViews = func(common.Args) (dynamic.Interface, error) { return dc, nil }
	raw, err := args.GetClient()
	require.NoError(t, err)
	cli := &revisionReader{Client: raw, args: args}
	ctx := context.Background()

	var one v1beta1.ApplicationRevision
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: "shop-v1"}, &one))
	require.Equal(t, "webservice", one.Spec.Application.Spec.Components[0].Type)
	require.True(t, one.Status.Workflow.Finished)
	require.True(t, cli.withoutCode)

	revs, err := application.GetSortedAppRevisions(ctx, cli, "shop", "payments-api")
	require.NoError(t, err)
	require.Len(t, revs, 2)
	require.NoError(t, revs[0].Spec.DecodeError())
	require.ErrorContains(t, revs[1].Spec.DecodeError(), "corrupt")

	require.True(t, apierrors.IsNotFound(cli.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: "shop-v9"}, &one)))
	require.True(t, apierrors.IsForbidden(cli.Get(ctx, client.ObjectKey{Namespace: "payments-api", Name: "x"}, &v1beta1.ComponentDefinition{})))

	out := &bytes.Buffer{}
	require.NoError(t, getRevision(ctx, args, "", out, "shop-v1", "payments-api", ""))
	require.Contains(t, out.String(), "shop-v1")
	require.ErrorContains(t, getRevision(ctx, args, "", out, "shop-v1", "payments-api", "webservice"), "code")
}

func TestAMembersLiveDiffComparesTheApplications(t *testing.T) {
	app := func(image string) *v1beta1.Application {
		return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Namespace: "payments-api", Name: "shop"}, Spec: v1beta1.ApplicationSpec{
			Components: []oamcommon.ApplicationComponent{{Name: "web", Type: "webservice", Properties: &runtime.RawExtension{Raw: []byte(`{"image":"` + image + `"}`)}}}}}
	}
	rev := &v1beta1.ApplicationRevision{}
	rev.Spec.Application = *app("one")
	o := &LiveDiffCmdOptions{Context: -1}
	out, err := o.applicationDiff(dryrun.NewLiveDiffOption(fake.NewClientBuilder().WithScheme(common.Scheme).Build(), nil, nil),
		dryrun.LiveDiffObject{Application: app("two")}, dryrun.LiveDiffObject{ApplicationRevision: rev})
	require.NoError(t, err)
	require.Contains(t, out.String(), "image: one")
	require.Contains(t, out.String(), "image: two")
	require.NotContains(t, out.String(), "Error")
}

// A member reads neither Namespaces nor vela-core's settings, and the hub that renders needs neither from them.
func TestAMembersDryRunIsTheirProjects(t *testing.T) {
	args := asMember(t, "payments-api")
	dc := dynamicfake.NewSimpleDynamicClient(runtime.NewScheme())
	var renderedIn, validatedIn string
	dc.PrependReactor("create", "renders", func(a clienttesting.Action) (bool, runtime.Object, error) {
		renderedIn = a.GetNamespace()
		return true, &unstructured.Unstructured{Object: map[string]interface{}{"status": map[string]interface{}{"objects": []interface{}{
			map[string]interface{}{"component": "web", "from": "output", "object": map[string]interface{}{"kind": "Deployment"}},
			map[string]interface{}{"component": "web", "from": "output", "topology": "prod", "destinations": []interface{}{"eu/shop", "us/shop"}, "object": map[string]interface{}{"kind": "StatefulSet"}},
			map[string]interface{}{"component": "web", "from": "output", "topology": "test", "destinations": []interface{}{"local/shop"}, "object": map[string]interface{}{"kind": "DaemonSet"}}}}}}, nil
	})
	openViews = func(common.Args) (dynamic.Interface, error) { return dc, nil }
	raw, err := args.GetClient()
	require.NoError(t, err)
	args.SetClient(interceptor.NewClient(raw.(client.WithWatch), interceptor.Funcs{
		Create: func(_ context.Context, _ client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
			validatedIn = obj.GetNamespace()
			require.Contains(t, opts, client.DryRunAll)
			return nil
		}}))
	// The file is checked against the hub's schema, which anyone signed in reads.
	doc, err := openapiv2.ParseDocument([]byte(`{"swagger":"2.0","info":{"title":"hub","version":"1"},"paths":{}}`))
	require.NoError(t, err)
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		b, _ := proto.Marshal(doc)
		_, _ = w.Write(b)
	}))
	defer hub.Close()
	require.NoError(t, args.SetConfig(&rest.Config{Host: hub.URL}))
	file := filepath.Join(t.TempDir(), "app.yaml")
	require.NoError(t, os.WriteFile(file, []byte("apiVersion: core.oam.dev/v1beta1\nkind: Application\nmetadata: {name: shop}\nspec: {components: [{name: web, type: webservice}]}\n"), 0600))
	o := &DryRunCmdOptions{ApplicationFiles: []string{file}}
	out, err := DryRunApplication(o, args, "", "payments-api")
	require.NoError(t, err)
	require.Contains(t, out.String(), "# Application(shop) -- Component(web)\n---\n\nkind: Deployment")
	require.Contains(t, out.String(), "# Application(shop with topology prod) -- Component(web)\n# Deploys to eu/shop, us/shop\n---\n\nkind: StatefulSet")
	require.Contains(t, out.String(), "# Application(shop with topology test) -- Component(web)\n# Deploys to local/shop\n---\n\nkind: DaemonSet")
	require.Equal(t, "payments-api", renderedIn)
	require.Equal(t, "payments-api", validatedIn)
	require.True(t, o.rendersOnHub(args), "so no settings are read")
}
