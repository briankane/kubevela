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
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

func madeFrom(version, parameters string) *v1beta1.Application {
	return &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "cache", Namespace: "demo"}, Spec: v1beta1.ApplicationSpec{
		Template: &v1beta1.ApplicationTemplateRef{Name: "redis", Version: version}, Parameters: &runtime.RawExtension{Raw: []byte(parameters)}}}
}

func installHub(objects ...client.Object) client.Client {
	return fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(append(objects, publishedTemplate("redis", "1.9.0", ""),
		publishedTemplate("redis", "1.10.0", ""), publishedTemplate("redis", "2.0.0-rc.1", ""))...).Build()
}

func as(c client.Client) velacmd.Factory { return velacmd.NewTestFactory(&rest.Config{}, c) }

func appIn(t *testing.T, c client.Client, name string) *v1beta1.Application {
	t.Helper()
	app := &v1beta1.Application{}
	require.NoError(t, c.Get(context.Background(), client.ObjectKey{Namespace: "demo", Name: name}, app))
	return app
}

func TestInstallTemplate(t *testing.T) {
	ctx, c := context.Background(), installHub()
	var out bytes.Buffer
	u := NewUI(util.IOStreams{Out: &out, ErrOut: io.Discard})
	file := filepath.Join(t.TempDir(), "values.yaml")
	require.NoError(t, os.WriteFile(file, []byte("size: small\nowner: a\nratio: 0.5\nbackup: {days: 3, at: noon}\n"), 0o600))
	o := templateInstall{namespace: "demo", Flags: params.Flags{Files: []string{file}, Sets: []string{"backup.days=30", "size=null"}}, setString: []string{"owner=7"}}

	o.dryRun = true
	require.NoError(t, o.install(ctx, as(c), "redis", "cache", u))
	require.YAMLEq(t, `{apiVersion: core.oam.dev/v1beta1, kind: Application, metadata: {name: cache, namespace: demo}, spec: {template: {name: redis, version: 1.10.0},
  parameters: {owner: "7", ratio: 0.5, backup: {days: 30, at: noon}}}}`, out.String())
	require.True(t, kerrors.IsNotFound(c.Get(ctx, client.ObjectKey{Namespace: "demo", Name: "cache"}, &v1beta1.Application{})))

	o.dryRun = false
	require.NoError(t, o.install(ctx, as(c), "redis", "cache", u))
	app := appIn(t, c, "cache")
	require.Equal(t, &v1beta1.ApplicationTemplateRef{Name: "redis", Version: "1.10.0"}, app.Spec.Template)
	require.JSONEq(t, `{"owner":"7","ratio":0.5,"backup":{"days":30,"at":"noon"}}`, string(app.Spec.Parameters.Raw))

	require.ErrorContains(t, o.install(ctx, as(c), "redis", "cache", u), "vela template upgrade cache")
	require.ErrorContains(t, o.install(ctx, as(c), "catalog/redis", "other", u), "vela template publish catalog/redis")
	o.version = "3.0.0"
	require.ErrorContains(t, o.install(ctx, as(c), "redis", "other", u), "2.0.0-rc.1, 1.10.0, 1.9.0")
	plain := templateInstall{namespace: "demo", version: "v1.9.0"}
	require.ErrorContains(t, plain.install(ctx, as(c), "redis", "plain", u), "missing owner")
	plain.Sets = []string{"owner=07", "ratio=1.10"}
	require.NoError(t, plain.install(ctx, as(c), "redis", "plain", u))
	app = appIn(t, c, "plain")
	require.Equal(t, "1.9.0", app.Spec.Template.Version)
	require.JSONEq(t, `{"owner":"07","ratio":"1.10"}`, string(app.Spec.Parameters.Raw), "a string stays as it is typed")
}

func TestInstallTemplateUnread(t *testing.T) {
	was := openViews
	openViews = func(common.Args) (dynamic.Interface, error) { return nil, errViewsNotServed }
	t.Cleanup(func() { openViews = was })
	c := interceptor.NewClient(installHub().(client.WithWatch), interceptor.Funcs{List: func(context.Context, client.WithWatch, client.ObjectList, ...client.ListOption) error {
		return kerrors.NewForbidden(schema.GroupResource{Group: v1alpha1.Group, Resource: "applicationtemplaterevisions"}, "", nil)
	}})
	u := NewUI(util.IOStreams{Out: io.Discard, ErrOut: io.Discard})
	o := templateInstall{namespace: "demo"}
	require.ErrorContains(t, o.install(context.Background(), as(c), "redis", "cache", u), "--version")
	o.version = "1.9.0"
	require.NoError(t, o.install(context.Background(), as(c), "redis", "cache", u), "admission says whether they may use it")
}

func TestUpgradeTemplate(t *testing.T) {
	ctx := context.Background()
	c := installHub(madeFrom("1.9.0", `{"owner":"a","size":"large","backup":{"days":3}}`))
	var out bytes.Buffer
	u := NewUI(util.IOStreams{Out: &out, ErrOut: io.Discard})

	o := templateInstall{namespace: "demo", dryRun: true, Flags: params.Flags{Sets: []string{"backup.days=30", "size=null"}}}
	require.NoError(t, o.upgrade(ctx, as(c), "cache", u))
	require.Contains(t, out.String(), "redis 1.9.0 to redis 1.10.0")
	require.Regexp(t, `-\s+days: 3\n`, out.String())
	require.Regexp(t, `\+\s+days: 30\n`, out.String())
	require.Regexp(t, `(?s)What it makes.*-\s+size: large.*\+\s+size: small`, out.String(), "and what comes of it")
	require.Equal(t, "1.9.0", appIn(t, c, "cache").Spec.Template.Version)

	o.dryRun = false
	require.NoError(t, o.upgrade(ctx, as(c), "cache", u))
	app := appIn(t, c, "cache")
	require.Equal(t, "1.10.0", app.Spec.Template.Version)
	require.JSONEq(t, `{"owner":"a","backup":{"days":30}}`, string(app.Spec.Parameters.Raw), "what is not named stays")

	require.NoError(t, (&templateInstall{namespace: "demo"}).upgrade(ctx, as(c), "cache", u), "at the newest already")
	require.Equal(t, app.ResourceVersion, appIn(t, c, "cache").ResourceVersion)

	require.NoError(t, (&templateInstall{namespace: "demo", version: "1.9.0"}).upgrade(ctx, as(c), "cache", u), "an older one, when named")
	require.Equal(t, "1.9.0", appIn(t, c, "cache").Spec.Template.Version)
}

func TestUpgradeTemplateBesideTheController(t *testing.T) {
	hub, writes := installHub(madeFrom("1.9.0", `{"owner":"a"}`)), 0
	c := interceptor.NewClient(hub.(client.WithWatch), interceptor.Funcs{Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
		if writes++; writes == 1 { // the controller got there first
			require.NoError(t, hub.Update(ctx, func() client.Object {
				app := appIn(t, hub, "cache")
				app.Labels = map[string]string{"a": "b"}
				return app
			}()))
		}
		return c.Update(ctx, o, opts...)
	}})
	o := templateInstall{namespace: "demo", Flags: params.Flags{Sets: []string{"size=large"}}}
	require.NoError(t, o.upgrade(context.Background(), as(c), "cache", NewUI(util.IOStreams{Out: io.Discard, ErrOut: io.Discard})))
	app := appIn(t, hub, "cache")
	require.Equal(t, "1.10.0", app.Spec.Template.Version)
	require.JSONEq(t, `{"owner":"a","size":"large"}`, string(app.Spec.Parameters.Raw))
	require.Equal(t, "b", app.Labels["a"], "what the other write changed stays")
}

func TestUpgradeTemplateDryRun(t *testing.T) {
	c := installHub(madeFrom("1.10.0", `{"owner":"a"}`))
	var out bytes.Buffer
	u := NewUI(util.IOStreams{Out: &out, ErrOut: io.Discard})
	run := func(o templateInstall) string {
		out.Reset()
		o.namespace, o.dryRun = "demo", true
		require.NoError(t, o.upgrade(context.Background(), as(c), "cache", u))
		return out.String()
	}
	require.Contains(t, run(templateInstall{Flags: params.Flags{Sets: []string{"size=large"}}}), "cache would stay at redis 1.10.0\n\nParameters\n    owner: a\n  + size: large\n")
	require.Contains(t, run(templateInstall{version: "1.9.0"}), "Parameters\n  no change\n\nWhat it makes\n  no change\n")
	o := templateInstall{namespace: "demo", dryRun: true, Flags: params.Flags{Sets: []string{"owner=null"}}}
	require.ErrorContains(t, o.upgrade(context.Background(), as(c), "cache", u), "missing owner")
}

func TestUpgradeTemplateLimits(t *testing.T) {
	ctx, u := context.Background(), NewUI(util.IOStreams{Out: io.Discard, ErrOut: io.Discard})
	c := installHub(madeFrom("2.0.0-rc.1", `{"owner":"a"}`))
	require.NoError(t, (&templateInstall{namespace: "demo", Flags: params.Flags{Sets: []string{"owner=b"}}}).upgrade(ctx, as(c), "cache", u))
	require.Equal(t, "2.0.0-rc.1", appIn(t, c, "cache").Spec.Template.Version, "never down without being told")

	versioned := madeFrom("1.9.0", `{"owner":"a"}`)
	oam.SetPublishVersion(versioned, "one")
	c = installHub(versioned)
	o := templateInstall{namespace: "demo"}
	for _, v := range []string{"", "one"} {
		o.publishVersion = v
		require.ErrorContains(t, o.upgrade(ctx, as(c), "cache", u), "--publish-version")
	}
	o.publishVersion = "two"
	require.NoError(t, o.upgrade(ctx, as(c), "cache", u))
	require.Equal(t, "two", oam.GetPublishVersion(appIn(t, c, "cache")))

	written := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "cache", Namespace: "demo"}}
	require.ErrorContains(t, o.upgrade(ctx, as(installHub(written)), "cache", u), "not made from a template")
}
