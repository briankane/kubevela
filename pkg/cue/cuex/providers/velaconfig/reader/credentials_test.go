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

package reader

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/kubevela/pkg/util/httpauth"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/pkg/config"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

const bearerTemplate = `
metadata: {name: "http-bearer", sensitive: true}
template: parameter: token: string
`

func crConfig(t *testing.T, namespace, name, template string, props map[string]interface{}) []client.Object {
	t.Helper()
	cfg, secret, err := config.BuildConfigCR(config.ConfigCRSpec{
		Name: name, Namespace: namespace, Template: &config.NamespacedName{Name: template, Namespace: "vela-system"},
		Sensitive: true, Properties: props,
	})
	require.NoError(t, err)
	cfg.UID, cfg.ResourceVersion = "uid-1", "7"
	secret.ResourceVersion = "3"
	return []client.Object{cfg, secret}
}

func TestCredentialsFromAConfigCR(t *testing.T) {
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).
		WithObjects(crConfig(t, "team-a", "github", "http-bearer", map[string]interface{}{"token": "t0k"})...).Build()
	ctx := velaconfig.WithConsumerNamespace(context.Background(), "team-a")
	creds, err := Credentials{Client: cli}.Resolve(ctx, "github")
	require.NoError(t, err)
	require.Equal(t, httpauth.Bearer, creds.Scheme)
	require.Equal(t, "t0k", creds.Values["token"])
	require.NotEmpty(t, creds.Identity)
}

func TestCredentialsFromALegacyConfigSecret(t *testing.T) {
	cli := withConfig(t, bearerTemplate, "github", map[string]interface{}{"token": "t0k"})
	creds, err := Credentials{Client: cli}.Resolve(velaconfig.WithConsumerNamespace(context.Background(), "default"), "github")
	require.NoError(t, err)
	require.Equal(t, httpauth.Bearer, creds.Scheme)
	require.Equal(t, "t0k", creds.Values["token"])
}

func TestCredentialsAreReadOnlyFromTheApplicationsNamespace(t *testing.T) {
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).
		WithObjects(crConfig(t, "team-a", "github", "http-bearer", map[string]interface{}{"token": "t0k"})...).Build()

	_, err := Credentials{Client: cli}.Resolve(context.Background(), "github")
	require.ErrorContains(t, err, "only for an Application")

	_, err = Credentials{Client: cli}.Resolve(velaconfig.WithConsumerNamespace(context.Background(), "team-b"), "github")
	require.ErrorContains(t, err, `no Config "github" in namespace team-b`)
}

func TestCredentialsNeedAnAuthTemplate(t *testing.T) {
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).
		WithObjects(crConfig(t, "team-a", "db", "database", map[string]interface{}{"host": "h"})...).Build()
	_, err := Credentials{Client: cli}.Resolve(velaconfig.WithConsumerNamespace(context.Background(), "team-a"), "db")
	require.ErrorContains(t, err, `Config "db" is made from "database", not one of the credentials templates`)
}

func TestCredentialsIdentityFollowsThePropertiesSecret(t *testing.T) {
	objs := crConfig(t, "team-a", "github", "http-bearer", map[string]interface{}{"token": "t0k"})
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).Build()
	ctx := velaconfig.WithConsumerNamespace(context.Background(), "team-a")
	before, err := Credentials{Client: cli}.Resolve(ctx, "github")
	require.NoError(t, err)

	secret := &corev1.Secret{}
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "team-a", Name: config.PropertiesSecretName("github")}, secret))
	secret.Data[config.DefaultPropertiesSecretKey] = []byte(`{"token":"new"}`)
	require.NoError(t, cli.Update(ctx, secret))

	after, err := Credentials{Client: cli}.Resolve(ctx, "github")
	require.NoError(t, err)
	require.Equal(t, "new", after.Values["token"])
	require.NotEqual(t, before.Identity, after.Identity, "a rotated secret never reuses what the old one minted")
}

// Every scheme has a sensitive, system-scoped ConfigTemplate in the chart,
// named after it, that takes the values the scheme reads.
func TestEveryCredentialsSchemeHasAChartTemplate(t *testing.T) {
	valid := map[string]map[string]interface{}{
		httpauth.Bearer: {"token": "t"},
		httpauth.Basic:  {"username": "u", "password": "p"},
		httpauth.OAuth2ClientCredentials: {"tokenURL": "https://idp.example.com/token", "clientID": "id",
			"clientSecret": "s", "scopes": []interface{}{"read"}},
		httpauth.AWSSigV4: {"region": "eu-west-1", "service": "s3", "accessKeyID": "AKID", "secretAccessKey": "s",
			"roleARN": "arn:aws:iam::123456789012:role/vela"},
		httpauth.GCPServiceAccount: {"key": `{"client_email":"a@b","private_key":"k","token_uri":"https://oauth2.googleapis.com/token"}`},
		httpauth.Header:            {"header": "X-API-Key", "value": "k3y"},
	}
	invalid := map[string]map[string]interface{}{
		httpauth.Bearer:                  {"token": ""},
		httpauth.Basic:                   {"password": "p"},
		httpauth.OAuth2ClientCredentials: {"tokenURL": "idp.example.com", "clientID": "id", "clientSecret": "s"},
		httpauth.AWSSigV4:                {"region": "eu-west-1", "service": "s3", "accessKeyID": "AKID", "secretAccessKey": "s", "roleARN": "vela"},
		httpauth.GCPServiceAccount:       {"key": "not json"},
		httpauth.Header:                  {"header": "X API Key", "value": "k3y"},
	}
	ctx := context.Background()
	factory := config.NewConfigFactory(fake.NewClientBuilder().WithScheme(common.Scheme).Build())
	for _, scheme := range httpauth.Schemes {
		body, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "..", "charts", "vela-core", "config-templates", scheme+".cue"))
		require.NoError(t, err, scheme)
		tmpl, err := factory.ParseTemplate(ctx, "", body)
		require.NoError(t, err, scheme)
		require.Equal(t, scheme, tmpl.Name)
		require.True(t, tmpl.Sensitive, "%s must be sensitive, so its values are never read back", scheme)
		require.Equal(t, "system", tmpl.Scope, "%s must be system-scoped, so every namespace may make Configs from it", scheme)
		require.NoError(t, factory.CreateOrUpdateConfigTemplate(ctx, "vela-system", tmpl))

		_, err = factory.ParseConfig(ctx, config.NamespacedName{Name: scheme, Namespace: "vela-system"},
			config.Metadata{NamespacedName: config.NamespacedName{Name: "c", Namespace: "default"}, Properties: valid[scheme]})
		require.NoError(t, err, scheme)
		_, err = factory.ParseConfig(ctx, config.NamespacedName{Name: scheme, Namespace: "vela-system"},
			config.Metadata{NamespacedName: config.NamespacedName{Name: "c", Namespace: "default"}, Properties: invalid[scheme]})
		require.Error(t, err, scheme)
	}
}
