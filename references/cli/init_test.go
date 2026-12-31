/*
Copyright 2021 The KubeVela Authors.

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
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// initHub is editHub with the namespace prod, from a folder of its own.
func initHub(t *testing.T) *placesHub {
	t.Helper()
	t.Chdir(t.TempDir())
	h := editHub(t, nil)
	require.NoError(t, h.Client.Create(context.Background(), &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "prod"}}))
	return h
}

func appOf(t *testing.T, h *placesHub, ns, name string) *v1beta1.Application {
	t.Helper()
	app := &v1beta1.Application{}
	err := h.Client.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: name}, app)
	if apierrors.IsNotFound(err) {
		return nil
	}
	require.NoError(t, err)
	return app
}

func TestAnApplicationIsStartedByAScript(t *testing.T) {
	h := initHub(t)
	const line = "web --type webservice --set image=web:1.10 --set port=8080"
	_, _, err := h.edit(t, NewInitCommand, line)
	exits(t, ui.CodeUsage, err, "this needs --yes: Create application web in prod?")
	require.Nil(t, appOf(t, h, "prod", "web"))

	agreeing(t)
	out, errOut, err := h.edit(t, NewInitCommand, line)
	require.NoError(t, err, errOut)
	require.Equal(t, "Application web is created in prod.\n", out)
	require.Contains(t, errOut, "vela status web -n prod")
	app := appOf(t, h, "prod", "web")
	require.Equal(t, "web", app.Spec.Components[0].Name)
	require.Equal(t, "webservice", app.Spec.Components[0].Type)
	require.JSONEq(t, `{"image":"web:1.10","port":8080}`, propertiesOf(t, app.Spec.Components[0].Properties))
	require.NoFileExists(t, initFile, "a script asks for the file with --render-only")

	_, _, err = h.edit(t, NewInitCommand, "two --type webservice --set image=b --component api --publish-version v1")
	require.NoError(t, err)
	require.Equal(t, "api", appOf(t, h, "prod", "two").Spec.Components[0].Name)
	require.Equal(t, "v1", oam.GetPublishVersion(appOf(t, h, "prod", "two")))
}

func TestWhatCanNotBeStarted(t *testing.T) {
	agreeing(t)
	h := initHub(t)
	for line, says := range map[string]string{
		"":                                "say which application",
		"web":                             "--type <type>",
		"web --type=":                     "type",
		"web --type webservice":           "image",
		"web --type gone":                 "is retired",
		"web --type no-such":              "there is no component type no-such that prod may use",
		"shop --type worker":              "there is an application shop in prod already: vela component add shop adds to it",
		"Web --type worker":               "lower case letters",
		"web --type worker --component A": "lower case letters",
	} {
		_, _, err := h.edit(t, NewInitCommand, line)
		require.ErrorContains(t, err, says, line)
	}
	require.Nil(t, appOf(t, h, "prod", "web"))
}

func TestAnApplicationIsStartedByAPerson(t *testing.T) {
	h := initHub(t)
	// The name, the type, image, port, token, disk, then yes.
	out, screen, err := asPerson(t, h.rolloutHub, NewInitCommand, []string{"web", "1", "web:1", "80", "hunter3", "", "y"}, "-n", "prod", "--wait=false")
	require.NoError(t, err, screen)
	require.Equal(t, "Application web is created in prod.\n", out)
	last := screen[strings.LastIndex(screen, "init web"):]
	for _, has := range []string{"--type webservice", "--set image=web:1", "--set port=80", "--wait=false", "--yes"} {
		require.Contains(t, last, has)
	}
	require.NotContains(t, last, "hunter3")

	raw, err := os.ReadFile(initFile)
	require.NoError(t, err)
	kept := &v1beta1.Application{}
	require.NoError(t, yaml.UnmarshalStrict(raw, kept))
	require.Equal(t, appOf(t, h, "prod", "web").Spec.Components[0].Name, kept.Spec.Components[0].Name)
	require.Empty(t, kept.ResourceVersion)
	is, err := os.Stat(initFile)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0600), is.Mode().Perm())

	_, screen, err = asPerson(t, h.rolloutHub, NewInitCommand, []string{"y"}, "two", "--type", "worker", "-n", "prod", "--wait=false")
	require.NoError(t, err, screen)
	require.Contains(t, screen, "There is a vela.yaml here already, which is left as it is.")
	now, err := os.ReadFile(initFile)
	require.NoError(t, err)
	require.Equal(t, string(raw), string(now))
}

func TestAnApplicationIsOnlyWritten(t *testing.T) {
	h := initHub(t)
	h.mayNot = func(a *authorizationv1.ResourceAttributes) bool { return a.Verb == "create" }
	const line = "shop --type webservice --set image=web:2 --render-only"
	_, errOut, err := h.edit(t, NewInitCommand, line)
	require.NoError(t, err)
	require.Contains(t, errOut, "vela up -f vela.yaml -n prod")
	require.Len(t, h.shop(t).Spec.Components, 2, "the one on the hub is not touched")

	_, _, err = h.edit(t, NewInitCommand, strings.Replace(line, "web:2", "web:3", 1))
	exits(t, ui.CodeUsage, err, "this needs --yes: Replace vela.yaml")
	raw, err := os.ReadFile(initFile)
	require.NoError(t, err)
	require.Contains(t, string(raw), "web:2")
}

func TestAnApplicationIsStartedInANewNamespace(t *testing.T) {
	h := initHub(t)
	args := []string{"web", "--type", "worker", "-n", "fresh"}
	_, _, err := asScript(t, h.rolloutHub, NewInitCommand, "", args...)
	exits(t, ui.CodeUsage, err, "in fresh, a new namespace?")
	there := func() error {
		return h.Client.Get(context.Background(), client.ObjectKey{Name: "fresh"}, &corev1.Namespace{})
	}
	require.True(t, apierrors.IsNotFound(there()))
	agreeing(t)
	_, _, err = asScript(t, h.rolloutHub, NewInitCommand, "", args...)
	require.NoError(t, err)
	require.NoError(t, there())
	require.NotNil(t, appOf(t, h, "fresh", "web"))
}

func TestAnApplicationIsStartedInARole(t *testing.T) {
	agreeing(t)
	h := initHub(t)
	lends(t, h.rolloutHub, "", clusterAdmin)
	h.mayNot = func(a *authorizationv1.ResourceAttributes) bool { return !h.role && a.Verb == "create" }
	const line = "web --type webservice --set image=web:1 --set token=hunter9"
	_, _, err := h.edit(t, NewInitCommand, line)
	exits(t, ui.CodeNotPermitted, err, "init web --namespace prod --set image=... --set token=... --type webservice --as-role vela-system/cluster-admin --reason ...")
	require.NotContains(t, err.Error(), "hunter9")
	_, errOut, err := h.edit(t, NewInitCommand, line+" --as-role vela-system/cluster-admin --reason INC-1")
	require.NoError(t, err, errOut)
	require.NotNil(t, appOf(t, h, "prod", "web"))
}
