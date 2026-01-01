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
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	configv1alpha1 "github.com/oam-dev/kubevela/apis/config.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/config"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
)

const loginTemplate = "\t// +ui:optionsFrom=configs:db-login\n\tlogin: string\n\t// +ui:optionsFrom=configs:registry;scope=shared\n\tregistry?: string"

func configIn(ns, name, template string) client.Object {
	return &configv1alpha1.Config{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: name},
		Spec: configv1alpha1.ConfigSpec{Alias: "The " + name, TemplateRef: &configv1alpha1.ConfigTemplateReference{Name: template}}}
}

// loginHub is asker with a template that takes a Config, and some to choose from.
func loginHub(t *testing.T, objects ...client.Object) client.Client {
	return asker(t, true, nil, append(objects, smallTemplate("3.0.0", loginTemplate), configIn("demo", "orders", "db-login"),
		configIn("demo", "stock", "db-login"), configIn("demo", "mail", "smtp"), configIn("vela-system", "hub", "registry"))...)
}

// sentTo is where the Config name of demo is distributed to.
func sentTo(t *testing.T, c client.Client, name string) (out []string) {
	t.Helper()
	all, err := config.NewConfigFactory(c).ListDistributions(context.Background(), "demo")
	require.NoError(t, err)
	for _, d := range all {
		if d.Name == config.DefaultDistributionName(name) {
			for _, at := range d.Targets {
				out = append(out, at.ClusterName+"/"+at.Namespace)
			}
		}
	}
	return out
}

func TestConfigSource(t *testing.T) {
	for from, want := range map[string]*configSource{
		"configs:db-login":                      {templates: []string{"db-login"}, sent: true},
		"configs: a , b ;scope=shared":          {templates: []string{"a", "b"}, shared: true},
		"configs:a;scope=project":               {templates: []string{"a"}},
		"configs:":                              {templates: []string{""}, sent: true},
		"configs:a;scope=somewhere-we-know-not": {templates: []string{"a"}, sent: true},
		"clusters":                              nil,
		"":                                      nil,
	} {
		require.Equal(t, want, configSourceOf(&schema.UIParameter{Style: &schema.Style{OptionsFrom: from}}), from)
	}
	require.Nil(t, configSourceOf(&schema.UIParameter{}))
	require.Nil(t, configSourceOf(nil))
}

func TestInstallOffersConfigsAndSendsTheOnePicked(t *testing.T) {
	ctx, c := context.Background(), loginHub(t)
	o := templateInstall{namespace: "demo", to: []string{"local", "prod-eu"}, wait: templateWait{never: true}}
	// The name, the second login, the registry after "Not set", and yes.
	u, _, said := typed("shop", "2", "2", "y")
	require.NoError(t, o.install(ctx, as(c), "db", "", u), said.String())
	require.Equal(t, map[string]any{"login": "stock", "registry": "hub"}, valuesIn(t, c, "shop"), said.String())
	require.Contains(t, said.String(), "The orders")
	require.NotContains(t, said.String(), "mail", "it is made from another template")
	require.Equal(t, []string{"prod-eu/demo"}, sentTo(t, c, "stock"), "it is in demo on the hub already")
	require.Empty(t, sentTo(t, c, "hub"), "a shared one is read where it is")
	require.Contains(t, said.String(), "Sent the Config stock to prod-eu/demo")
}

func TestAScriptSendsItsConfigToo(t *testing.T) {
	ctx, c := context.Background(), loginHub(t)
	_, said, err := runTemplate(t, as(c), "install", "db", "-n", "demo", "--name", "one", "--to", "prod-eu", "--set", "login=orders", "--dry-run")
	require.NoError(t, err, said)
	require.Empty(t, sentTo(t, c, "orders"), "a dry run writes nothing")

	_, said, err = runTemplate(t, as(c), "install", "db", "-n", "demo", "--name", "one", "--to", "prod-eu", "--set", "login=orders")
	require.NoError(t, err, said)
	require.Equal(t, []string{"prod-eu/demo"}, sentTo(t, c, "orders"))

	_, said, err = runTemplate(t, as(c), "install", "db", "-n", "demo", "--name", "two", "--to", "prod-eu/other", "--set", "login=orders")
	require.NoError(t, err, said)
	require.ElementsMatch(t, []string{"prod-eu/demo", "prod-eu/other"}, sentTo(t, c, "orders"), "where it goes already is kept")

	_, said, err = runTemplate(t, as(c), "install", "db", "-n", "demo", "--name", "three", "--to", "prod-eu", "--set", "login=orders")
	require.NoError(t, err, said)
	require.NotContains(t, said, "Sent the Config", "it is there")

	_, said, err = runTemplate(t, as(c), "install", "db", "-n", "demo", "--name", "four", "--to", "prod-eu", "--set", "login=a-secret")
	require.NoError(t, err, said)
	require.Empty(t, sentTo(t, c, "a-secret"), "a Secret somebody named is theirs to put there")

	app := &v1beta1.Application{}
	require.NoError(t, c.Get(ctx, client.ObjectKey{Namespace: "demo", Name: "four"}, app))
}

func TestUpgradeSendsOnlyANewConfig(t *testing.T) {
	ctx := context.Background()
	app := dbApp("3.0.0", `{"login":"orders"}`)
	c := loginHub(t)
	policies, err := goTo(ctx, as(c), "demo", []string{"prod-eu"})
	require.NoError(t, err)
	app.Spec.Policies = policies
	require.NoError(t, c.Create(ctx, app))

	o := templateInstall{namespace: "demo", Flags: params.Flags{Sets: []string{"registry=hub"}}, wait: templateWait{never: true}}
	u, _, said := typed("y")
	require.NoError(t, o.upgrade(ctx, as(c), "cache", u), said.String())
	require.Empty(t, sentTo(t, c, "orders"), "it was named before")

	// The login, the second one, done, and yes.
	o = templateInstall{namespace: "demo", wait: templateWait{never: true}}
	u, _, said = typed("2", "2", "1", "y")
	require.NoError(t, o.upgrade(ctx, as(c), "cache", u), said.String())
	require.Equal(t, "stock", valuesIn(t, c, "cache")["login"], said.String())
	require.Equal(t, []string{"prod-eu/demo"}, sentTo(t, c, "stock"))
}

func TestAConfigThatCannotBeSentIsSaid(t *testing.T) {
	hub := loginHub(t).(client.WithWatch)
	c := interceptor.NewClient(hub, interceptor.Funcs{Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
		if o.GetName() == "distribute-orders" {
			return errors.New("the type ref-objects is restricted")
		}
		return c.Create(ctx, o, opts...)
	}})
	_, said, err := runTemplate(t, as(c), "install", "db", "-n", "demo", "--to", "prod-eu", "--set", "login=orders")
	require.NoError(t, err, "the Application is installed")
	require.Contains(t, said, "ref-objects is restricted")
	require.Contains(t, said, "vela config distribute orders -n demo -t prod-eu/demo")
}

func TestAConfigOfATemplateThatCannotBeReadIsSaid(t *testing.T) {
	c := loginHub(t)
	u, _, said := typed()
	o := templateInstall{namespace: "demo"}
	policies, err := goTo(context.Background(), as(c), "demo", []string{"prod-eu"})
	require.NoError(t, err)
	app := dbApp("3.0.0", "{}")
	app.Spec.Policies = policies
	o.sendConfigs(context.Background(), as(c), u, nil, app, nil, map[string]any{"login": "orders", "size": "small"})
	require.Empty(t, sentTo(t, c, "orders"), "it may be some other thing of that name")
	require.Contains(t, said.String(), "vela config distribute orders -n demo -t prod-eu/demo")
	require.NotContains(t, said.String(), "small")
}
