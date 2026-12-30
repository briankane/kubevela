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
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	dynamicfake "k8s.io/client-go/dynamic/fake"
	clienttesting "k8s.io/client-go/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func viewedAppTemplate(name, version string) *unstructured.Unstructured {
	u := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": viewsGroupVersion.String(), "kind": "Template",
		"spec": map[string]interface{}{"home": "vela-system", "name": "redis", "version": version, "versions": []interface{}{"2.0.0-rc.1", "1.10.0", "1.9.0"},
			"category": "database", "description": "A cache", "readme": "Read me at " + version,
			"schema": map[string]interface{}{"type": "object", "required": []interface{}{"size"},
				"properties": map[string]interface{}{"size": map[string]interface{}{"type": "string", "description": "How big it is"}}}}}}
	u.SetName(name)
	u.SetNamespace("demo")
	return u
}

// templateDeveloper is someone of the project in demo: they write its Applications, read nothing outside it, and have its views.
func templateDeveloper(t *testing.T, apps ...client.Object) (velacmd.Factory, client.Client) {
	t.Helper()
	dc := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(), map[schema.GroupVersionResource]string{
		viewsGroupVersion.WithResource("templates"): "TemplateList"},
		viewedAppTemplate("vela-system.redis", "1.10.0"), viewedAppTemplate("vela-system.redis-v1.10.0", "1.10.0"), viewedAppTemplate("vela-system.redis-v1.9.0", "1.9.0"))
	dc.PrependReactor("list", "templates", func(a clienttesting.Action) (bool, runtime.Object, error) {
		if a.GetNamespace() != "demo" {
			return true, nil, apierrors.NewForbidden(a.GetResource().GroupResource(), "", nil)
		}
		return true, &unstructured.UnstructuredList{Object: map[string]interface{}{"apiVersion": viewsGroupVersion.String(), "kind": "TemplateList"},
			Items: []unstructured.Unstructured{*viewedAppTemplate("vela-system.redis", "1.10.0")}}, nil
	})
	dc.PrependReactor("create", "renders", func(a clienttesting.Action) (bool, runtime.Object, error) {
		in := a.(clienttesting.CreateAction).GetObject().(*unstructured.Unstructured).DeepCopy()
		version, _, _ := unstructured.NestedString(in.Object, "spec", "template", "version")
		in.Object["status"] = map[string]interface{}{"objects": []interface{}{map[string]interface{}{"component": "cache", "from": "output",
			"object": map[string]interface{}{"kind": "Deployment", "image": "redis:" + version}}}}
		return true, in, nil
	})
	was, wasNS := openViews, workingNamespace
	openViews = func(common.Args) (dynamic.Interface, error) { return dc, nil }
	workingNamespace = func(common.Args) string { return "demo" }
	t.Cleanup(func() { openViews, workingNamespace = was, wasNS })

	hub := installHub(apps...)
	no := apierrors.NewForbidden(schema.GroupResource{Resource: "things"}, "", nil)
	return as(interceptor.NewClient(hub.(client.WithWatch), interceptor.Funcs{
		List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error { return no },
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
			if key.Namespace != "demo" {
				return no
			}
			return c.Get(ctx, key, o, opts...)
		}})), hub
}

func TestADeveloperFindsAndInstallsATemplate(t *testing.T) {
	f, hub := templateDeveloper(t)
	var out bytes.Buffer
	streams := util.IOStreams{Out: &out, ErrOut: io.Discard}
	run := func(args ...string) error {
		out.Reset()
		cmd := NewTemplateCommandGroup(f, "", streams)
		cmd.SetArgs(args)
		cmd.SetOut(io.Discard)
		cmd.SetErr(io.Discard)
		return cmd.Execute()
	}
	for _, args := range [][]string{{"list"}, {"list", "--project", "demo"}} {
		require.NoError(t, run(args...))
		require.Regexp(t, `redis\s+1\.10\.0\s+2\.0\.0-rc\.1, 1\.9\.0\s+database\s+A cache`, out.String())
	}
	require.ErrorContains(t, run("list", "--project", "elsewhere"), "you have no role in elsewhere")
	require.ErrorContains(t, run("list", "--project", "payments/api"), "by its namespace")

	require.NoError(t, run("show", "redis", "--version", "1.9.0"))
	require.Regexp(t, `size\s+string\s+\(required\)\s+How big it is`, out.String())
	require.Contains(t, out.String(), "Read me at 1.9.0")
	require.ErrorContains(t, run("show", "mysql"), "no template mysql")
	require.ErrorContains(t, run("show", "redis", "--version", "3.0.0"), "2.0.0-rc.1, 1.10.0, 1.9.0")

	require.NoError(t, run("install", "redis", "--project", "demo", "--name", "cache", "--set", "size=big"))
	require.Equal(t, "1.10.0", appIn(t, hub, "cache").Spec.Template.Version, "the newest release")
}

func TestADeveloperSeesWhatAnUpgradeMakes(t *testing.T) {
	f, hub := templateDeveloper(t, madeFrom("1.9.0", `{"size":"a"}`))
	var out bytes.Buffer
	o := templateInstall{namespace: "demo", dryRun: true}
	require.NoError(t, o.upgrade(context.Background(), f, "cache", NewUI(util.IOStreams{Out: &out, ErrOut: io.Discard})))
	require.Contains(t, out.String(), "redis 1.9.0 to redis 1.10.0")
	require.Regexp(t, `(?s)-\s+- image: redis:1\.9\.0.*\+\s+- image: redis:1\.10\.0`, out.String())
	require.Equal(t, &v1beta1.ApplicationTemplateRef{Name: "redis", Version: "1.9.0"}, appIn(t, hub, "cache").Spec.Template)
}
