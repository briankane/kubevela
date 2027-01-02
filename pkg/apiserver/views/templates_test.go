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

package views_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	apicommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	api "github.com/oam-dev/kubevela/pkg/apiserver/apis/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/apiserver/views"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

func templateVersion(name, version string) client.Object {
	return &v1alpha1.ApplicationTemplateRevision{
		ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: tenancy.RevisionName(name, version), Labels: map[string]string{oam.LabelTemplateName: name}},
		Spec: v1alpha1.ApplicationTemplateRevisionSpec{Version: version, Hash: "SECRETSAUCE",
			Definitions: []v1alpha1.PinnedDefinition{{Kind: "component", Name: "SECRETSAUCE", Type: "SECRETSAUCE@v1"}},
			Template: v1alpha1.ApplicationTemplateSpec{Description: "version " + version, Category: "database",
				Requires: v1alpha1.TemplateRequires{Definitions: []v1alpha1.RequiredDefinition{{Kind: "component", Name: "webservice"}}},
				Files: map[string]string{"README.md": "read " + version, "parameter.cue": "parameter: {\n\t// +usage=How big\n\tsize: int\n}",
					"template.cue": `output: components: [{name: "SECRETSAUCE", type: "webservice", properties: image: "\(parameter.size)"}]`}}}}
}

// withAppTemplates: payments-api may install redis and redis-v2, and not mysql.
func withAppTemplates(t *testing.T) client.Client {
	t.Helper()
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	access.AccessMode = access.ModeEnforce
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableApplicationTemplates, true)
	c := hub()
	for _, o := range []client.Object{
		templateVersion("redis", "1.9.0"), templateVersion("redis", "1.10.0"), templateVersion("redis", "2.0.0-rc.1"), templateVersion("redis-v2", "1.0.0"),
		templateVersion("mysql", "1.0.0"),
		use("redis", "applicationtemplates", "vela-system.redis", "vela-system.redis-v2"), bind("payments-api", "redis"),
	} {
		require.NoError(t, c.Create(context.Background(), o))
	}
	return c
}

func TestTemplatesAreThoseTheProjectMayInstall(t *testing.T) {
	c := withAppTemplates(t)
	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
	of := func(ns string) []api.Template {
		all, err := v.Templates(context.Background(), ns)
		require.NoError(t, err)
		b, err := json.Marshal(all)
		require.NoError(t, err)
		for _, no := range []string{"SECRETSAUCE", `"schema"`, `"uiSchema"`, `"readme"`} {
			require.NotContains(t, string(b), no)
		}
		return all
	}
	name := func(t api.Template) string { return t.Name }
	mine := of("payments-api")
	require.Equal(t, []string{"vela-system.redis", "vela-system.redis-v2"}, names(mine, name))
	require.Equal(t, "1.10.0", mine[0].Spec.Version, "the newest release")
	require.Equal(t, []string{"2.0.0-rc.1", "1.10.0", "1.9.0"}, mine[0].Spec.Versions)
	require.Equal(t, "version 1.10.0", mine[0].Spec.Description)
	require.Contains(t, mine[0].Spec.Granted, "binds redis")
	require.Equal(t, []string{"vela-system.mysql", "vela-system.redis", "vela-system.redis-v2"}, names(of("plain"), name), "outside a project: all of them")
	require.Empty(t, of("payments-new"), "a project's namespace the project does not hold yet")
}

func TestATemplateSaysWhatToFillInAndNeverItsCode(t *testing.T) {
	c := withAppTemplates(t)
	v := &views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}
	ctx := context.Background()
	for name, version := range map[string]string{"vela-system.redis": "1.10.0", "vela-system.redis-v1.9.0": "1.9.0",
		"vela-system.redis-v2.0.0-rc.1": "2.0.0-rc.1", "vela-system.redis-v2": "1.0.0", "vela-system.redis-v2-v1.0.0": "1.0.0"} {
		got, err := v.Template(ctx, "payments-api", name)
		require.NoError(t, err, name)
		require.Equal(t, version, got.Spec.Version, name)
		require.Equal(t, "read "+version, got.Spec.Readme)
		require.Contains(t, string(got.Spec.Schema.Raw), "How big")
		require.Contains(t, string(got.Spec.UISchema.Raw), "\"jsonKey\":\"size\"")
		b, err := json.Marshal(got)
		require.NoError(t, err)
		require.NotContains(t, string(b), "SECRETSAUCE")
	}
	for _, name := range []string{"vela-system.mysql", "vela-system.mysql-v1.0.0", "vela-system.redis-v3.0.0", "vela-system.nginx", "payments-api.redis", "redis", "vela-system.a b"} {
		_, err := v.Template(ctx, "payments-api", name)
		require.True(t, apierrors.IsNotFound(err), "%s: %v", name, err)
	}
}

func TestAHubWithoutTemplatesHasNone(t *testing.T) {
	c := interceptor.NewClient(withAppTemplates(t).(client.WithWatch), interceptor.Funcs{
		List: func(ctx context.Context, c client.WithWatch, l client.ObjectList, opts ...client.ListOption) error {
			if _, ok := l.(*v1alpha1.ApplicationTemplateRevisionList); ok {
				return &meta.NoKindMatchError{}
			}
			return c.List(ctx, l, opts...)
		}})
	all, err := (&views.Views{Client: c, Decider: access.Local{Reader: c}, Packages: pkgs}).Templates(context.Background(), "payments-api")
	require.NoError(t, err)
	require.Empty(t, all)
}

func TestARenderExpandsATemplateTheProjectMayInstall(t *testing.T) {
	c := withAppTemplates(t)
	featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultFeatureGate, features.EnableTenants, true)
	rr := &views.Renderer{Client: c}
	render := func(spec string) (*api.Render, error) {
		return rr.Render(context.Background(), "payments-api", &api.Render{ObjectMeta: metav1.ObjectMeta{Name: "cache"}, Spec: runtime.RawExtension{Raw: []byte(spec)}})
	}
	_, err := render(`{"template":{"name":"mysql","version":"1.0.0"},"parameters":{"size":1}}`)
	require.True(t, apierrors.IsForbidden(err), "%v", err)
	require.NotContains(t, err.Error(), "SECRETSAUCE")
	_, err = render(`{"template":{"name":"redis","version":"1.9.0"},"parameters":{"size":"big"}}`)
	require.ErrorContains(t, err, "size")
	_, err = render(`{"template":{"name":"redis","version":"1.9.0"},"components":[{"name":"a","type":"webservice"}]}`)
	require.ErrorContains(t, err, "the template's")

	var web v1beta1.ComponentDefinition
	require.NoError(t, c.Get(context.Background(), client.ObjectKey{Namespace: "vela-system", Name: "webservice"}, &web))
	web.Spec.Workload.Definition = apicommon.WorkloadGVK{APIVersion: "v1", Kind: "ConfigMap"}
	web.Spec.Schematic = &apicommon.Schematic{CUE: &apicommon.CUE{Template: "parameter: image: string\noutput: {apiVersion: \"v1\", kind: \"ConfigMap\", data: image: parameter.image}"}}
	require.NoError(t, c.Update(context.Background(), &web))
	out, err := render(`{"template":{"name":"redis","version":"1.9.0"},"parameters":{"size":3}}`)
	require.NoError(t, err)
	require.Len(t, out.Status.Objects, 1)
	image, _, _ := unstructured.NestedString(out.Status.Objects[0].Object.Object.(*unstructured.Unstructured).Object, "data", "image")
	require.Equal(t, "3", image)
}
