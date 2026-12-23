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

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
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

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

func viewedTemplate(home, name string, legacy, sensitive bool) *unstructured.Unstructured {
	u := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": viewsGroupVersion.String(), "kind": "ConfigTemplate",
		"spec": map[string]interface{}{"home": home, "name": name, "scope": "system", "legacy": legacy, "sensitive": sensitive,
			"schema": map[string]interface{}{"type": "object", "required": []interface{}{"host"},
				"properties": map[string]interface{}{"host": map[string]interface{}{"type": "string", "title": "host", "description": "Where it is"}}}}}}
	u.SetName(home + "." + name)
	u.SetNamespace("payments-api")
	return u
}

// templatesAsMember is someone of payments-api: they write Configs there, read no template or cluster anywhere, and
// have the project's views.
func templatesAsMember(t *testing.T) (cmd.Factory, client.Client) {
	t.Helper()
	destination := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": viewsGroupVersion.String(), "kind": "Destination",
		"spec": map[string]interface{}{"cluster": "spoke", "env": "prod", "alias": "Spoke one"}}}
	destination.SetName("spoke.prod")
	destination.SetNamespace("payments-api")
	dc := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(runtime.NewScheme(), map[schema.GroupVersionResource]string{
		viewsGroupVersion.WithResource("configtemplates"): "ConfigTemplateList", viewsGroupVersion.WithResource("destinations"): "DestinationList",
		viewsGroupVersion.WithResource("configs"): "ConfigList"},
		viewedTemplate("vela-system", "registry", false, false), viewedTemplate("vela-tenant-payments", "db", true, true), destination)
	dc.PrependReactor("*", "*", func(a clienttesting.Action) (bool, runtime.Object, error) {
		if a.GetNamespace() != "payments-api" {
			return true, nil, apierrors.NewForbidden(a.GetResource().GroupResource(), "", nil)
		}
		return false, nil, nil
	})
	was, wasNS := openViews, workingNamespace
	openViews = func(common.Args) (dynamic.Interface, error) { return dc, nil }
	workingNamespace = func(common.Args) string { return "payments-api" }
	t.Cleanup(func() { openViews, workingNamespace = was, wasNS })

	no := apierrors.NewForbidden(schema.GroupResource{Resource: "things"}, "", nil)
	isSecret := func(o runtime.Object) bool { _, ok := o.(*corev1.Secret); return ok }
	mapper := meta.NewDefaultRESTMapper(nil)
	mapper.Add(configv1alpha1.ConfigGroupVersionKind, meta.RESTScopeNamespace)
	mapper.Add(configv1alpha1.ConfigTemplateGroupVersionKind, meta.RESTScopeNamespace)
	hub := fake.NewClientBuilder().WithScheme(common.Scheme).WithRESTMapper(mapper).Build()
	return cmd.NewTestFactory(&rest.Config{}, interceptor.NewClient(hub, interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
			if _, ok := l.(*configv1alpha1.ConfigList); ok {
				return c.List(ctx, l, opts...)
			}
			return no
		},
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
			if key.Namespace != "payments-api" || isSecret(o) {
				return no
			}
			return c.Get(ctx, key, o, opts...)
		},
	})), hub
}

func runConfig(t *testing.T, group func(cmd.Factory, string, cmdutil.IOStreams) *cobra.Command, f cmd.Factory, args ...string) (string, error) {
	t.Helper()
	out := &bytes.Buffer{}
	c := group(f, "", cmdutil.IOStreams{Out: out, ErrOut: out})
	c.SetOut(out)
	c.SetErr(out)
	c.SetArgs(args)
	err := c.Execute()
	return out.String(), err
}

func TestAMemberListsAndShowsTheTemplatesTheirProjectMayUse(t *testing.T) {
	f, _ := templatesAsMember(t)
	out, err := runConfig(t, TemplateCommandGroup, f, "list")
	require.NoError(t, err)
	require.Regexp(t, `vela-system\s+registry\s`, out)
	require.Regexp(t, `vela-tenant-payments\s+db\s`, out)
	out, err = runConfig(t, TemplateCommandGroup, f, "list", "--config-mode", "crd")
	require.NoError(t, err)
	require.NotContains(t, out, "db")

	for _, name := range []string{"registry", "db"} {
		out, err = runConfig(t, TemplateCommandGroup, f, "show", name)
		require.NoError(t, err)
		require.Contains(t, out, "Where it is")
	}
	_, err = runConfig(t, TemplateCommandGroup, f, "show", "nothing")
	require.ErrorContains(t, err, "does not exist")
	_, err = runConfig(t, TemplateCommandGroup, f, "show", "db", "-n", "vela-system")
	require.ErrorContains(t, err, "does not exist")
	_, err = runConfig(t, TemplateCommandGroup, f, "list", "-n", "elsewhere")
	require.ErrorContains(t, err, "you have no role in elsewhere")
}

func TestAMemberMakesAConfigFromATemplateTheyMayNotRead(t *testing.T) {
	f, hub := templatesAsMember(t)
	made := func() []configv1alpha1.Config {
		var l configv1alpha1.ConfigList
		require.NoError(t, hub.List(context.Background(), &l))
		return l.Items
	}
	_, err := runConfig(t, ConfigCommandGroup, f, "create", "mine", "-t", "registry", "-n", "payments-api", "host=x", "--dry-run")
	require.ErrorContains(t, err, "without --dry-run")
	_, err = runConfig(t, ConfigCommandGroup, f, "create", "mine", "-t", "registry", "-n", "payments-api")
	require.EqualError(t, err, `the properties do not fit the template vela-system/registry: property "host" is missing`)
	_, err = runConfig(t, ConfigCommandGroup, f, "create", "mine", "-t", "registry", "-n", "payments-api", "host.port=1")
	require.ErrorContains(t, err, "/host: value must be a string")
	require.NotContains(t, err.Error(), "Schema:")
	_, err = runConfig(t, ConfigCommandGroup, f, "create", "mine", "-t", "hidden", "-n", "payments-api", "host=x")
	require.ErrorContains(t, err, "does not exist")
	require.Empty(t, made())

	out, err := runConfig(t, ConfigCommandGroup, f, "create", "mine", "-t", "registry", "-n", "payments-api", "host=x")
	require.NoError(t, err)
	require.Contains(t, out, "applied successfully")
	require.Len(t, made(), 1)
	require.Equal(t, "registry", made()[0].Spec.TemplateRef.Name)

	// Theirs are listed though the Secrets of legacy ones are not theirs to read.
	out, err = runConfig(t, ConfigCommandGroup, f, "list", "-n", "payments-api")
	require.NoError(t, err)
	require.Contains(t, out, "mine")
	require.Contains(t, out, "legacy configs are not listed")
	_, err = runConfig(t, ConfigCommandGroup, f, "list", "-n", "payments-api", "--config-mode", "legacy")
	require.True(t, apierrors.IsForbidden(err))

	// One from a sensitive template goes to the hub, which writes the Secret they may not.
	_, err = runConfig(t, ConfigCommandGroup, f, "create", "hush", "-t", "vela-tenant-payments/db", "-n", "payments-api", "host=x")
	require.NoError(t, err)
	require.Len(t, made(), 1)
	dc, err := openViews(common.Args{})
	require.NoError(t, err)
	sent, err := dc.Resource(viewsGroupVersion.WithResource("configs")).Namespace("payments-api").Get(context.Background(), "hush", metav1.GetOptions{})
	require.NoError(t, err)
	require.Equal(t, map[string]interface{}{"template": "vela-tenant-payments.db", "properties": map[string]interface{}{"host": "x"}}, sent.Object["spec"])

	openViews = func(common.Args) (dynamic.Interface, error) { return nil, errViewsNotServed }
	_, err = runConfig(t, ConfigCommandGroup, f, "create", "mine", "-t", "registry", "-n", "payments-api", "host=x")
	require.True(t, apierrors.IsForbidden(err), "a hub without views")
}

func TestAMembersClustersAreNamedByTheirDestinations(t *testing.T) {
	f, _ := templatesAsMember(t)
	m, err := clusterNames(context.Background(), common.Args{}, f.Client(), "payments-api")
	require.NoError(t, err)
	require.Equal(t, "spoke (Spoke one)", m.GetClusterName("spoke"))
	require.Equal(t, "local", m.GetClusterName("local"))
}

func TestWithoutViewsTheRefusalStands(t *testing.T) {
	f, _ := templatesAsMember(t)
	openViews = func(common.Args) (dynamic.Interface, error) { return nil, errViewsNotServed }
	_, err := runConfig(t, TemplateCommandGroup, f, "list")
	require.True(t, apierrors.IsForbidden(err))
}
