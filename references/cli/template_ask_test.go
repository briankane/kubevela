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
	"encoding/json"
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	authzv1 "k8s.io/api/authorization/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// typed is somebody at a terminal, each of whose lines answers one question. A secret is only read from a real terminal, so it
// is asked for and left empty.
func typed(lines ...string) (u *ui.UI, answer, said *bytes.Buffer) {
	answer, said = &bytes.Buffer{}, &bytes.Buffer{}
	return ui.Answering(util.IOStreams{In: &lineReader{lines}, Out: answer, ErrOut: said}), answer, said
}

type lineReader struct{ lines []string }

func (r *lineReader) Read(p []byte) (int, error) {
	if len(r.lines) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.lines[0]+"\n")
	r.lines = r.lines[1:]
	return n, nil
}

func smallTemplate(version, parameter string) client.Object {
	t := publishedTemplate("db", version, "A database").(*v1alpha1.ApplicationTemplateRevision)
	t.Spec.Template.Files = map[string]string{"template.cue": `output: components: [{name: "db", type: "webservice", properties: parameter}]`,
		"parameter.cue": "parameter: {\n" + parameter + "\n}"}
	return t
}

const (
	dbOne = "\tsize: string\n\t// +ui:type=Password\n\tpassword?: string"
	dbTwo = dbOne + "\n\tzone: string"
)

// asker is a hub with the template db, where whoever asks may write Applications, or may not. The first of refuse is what the
// hub answers the first write with, and so on; nil accepts it.
func asker(t *testing.T, may bool, refuse []error, apps ...client.Object) client.Client {
	t.Helper()
	destinations(t, [3]string{"local", "demo", ""}, [3]string{"prod-eu", "demo", "Europe"})
	every := followEvery
	followEvery = 1
	t.Cleanup(func() { followEvery = every })
	hub := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(append(apps, smallTemplate("1.0.0", dbOne), smallTemplate("2.0.0", dbTwo))...).Build()
	answer := func() error {
		if len(refuse) == 0 {
			return nil
		}
		err := refuse[0]
		refuse = refuse[1:]
		return err
	}
	return interceptor.NewClient(hub, interceptor.Funcs{
		Create: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.CreateOption) error {
			if review, ok := o.(*authzv1.SelfSubjectAccessReview); ok {
				review.Status.Allowed = may
				return nil
			}
			if err := answer(); err != nil {
				return err
			}
			return c.Create(ctx, o, opts...)
		},
		Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			if err := answer(); err != nil {
				return err
			}
			return c.Update(ctx, o, opts...)
		},
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
			err := c.Get(ctx, key, o, opts...)
			if app, ok := o.(*v1beta1.Application); ok {
				app.Status.Phase = "running"
			}
			return err
		}})
}

func dbApp(version, parameters string) *v1beta1.Application {
	app := madeFrom(version, parameters)
	app.Spec.Template.Name = "db"
	return app
}

func TestInstallAsks(t *testing.T) {
	ctx, c := context.Background(), asker(t, true, nil)
	o := templateInstall{namespace: "demo", project: "acme/demo", wait: templateWait{timeout: followTimeout}}
	// The template, a name, a destination and no other, the form, and yes.
	u, out, said := typed("1", "cache", "2", "n", "big", "zone-a", "y")
	require.NoError(t, o.install(ctx, as(c), "", "", u), said.String())
	app := appIn(t, c, "cache")
	require.Equal(t, "2.0.0", app.Spec.Template.Version)
	require.JSONEq(t, `{"size":"big","zone":"zone-a"}`, string(app.Spec.Parameters.Raw), said.String())
	require.JSONEq(t, `{"clusters":["prod-eu"]}`, string(app.Spec.Policies[0].Properties.Raw))
	require.Contains(t, said.String(), "Installs db 2.0.0 as cache in acme/demo, to prod-eu.demo.\nMakes 1 component.")
	require.Contains(t, said.String(), "vela template install db --project acme/demo --name cache --version 2.0.0 --to prod-eu.demo --set size=big --set zone=zone-a\n")
	require.Empty(t, out.String())
}

func TestInstallAsksOnlyForWhatIsMissing(t *testing.T) {
	ctx, c := context.Background(), asker(t, true, nil)
	o := templateInstall{namespace: "demo", Flags: params.Flags{Sets: []string{"size=big", "password=s3cret"}}, wait: templateWait{never: true}}
	u, _, said := typed("zone-a", "y")
	require.NoError(t, o.install(ctx, as(c), "db", "", u), said.String())
	require.JSONEq(t, `{"size":"big","password":"s3cret","zone":"zone-a"}`, string(appIn(t, c, "db").Spec.Parameters.Raw))
	require.Contains(t, said.String(), " --set password=... --set size=big --set zone=zone-a\n")
	require.NotContains(t, said.String(), "s3cret")

	o.Sets = append(o.Sets, "zone=b")
	u, _, said = typed()
	require.NoError(t, o.install(ctx, as(c), "db", "all", u), "with everything given nothing is asked: %s", said)

	u, _, _ = typed("other", "1", "n", "big", "zone-a", "n")
	require.ErrorIs(t, (&templateInstall{namespace: "demo"}).install(ctx, as(c), "db", "", u), ui.ErrCancelled)
	require.Error(t, c.Get(ctx, client.ObjectKey{Namespace: "demo", Name: "other"}, &v1beta1.Application{}), "nothing is written before the last question")
}

func TestInstallIsRefusedBeforeItAsks(t *testing.T) {
	u, _, said := typed("1")
	err := (&templateInstall{namespace: "demo"}).install(context.Background(), as(asker(t, false, nil)), "db", "", u)
	require.Equal(t, ui.CodeNotPermitted, ui.ExitCode(err))
	require.ErrorContains(t, err, "you may not create Applications in namespace demo")
	require.Empty(t, said.String())
}

func TestARefusedParameterIsAskedForAgain(t *testing.T) {
	refused := errors.New(`admission webhook "x" denied the request: spec.parameters: Invalid value: "db": the parameters do not fit the template: zone: no such zone`)
	c := asker(t, true, []error{refused})
	o := templateInstall{namespace: "demo", to: []string{"local"}, wait: templateWait{never: true}}
	u, _, said := typed("db", "big", "nowhere", "4", "zone-a", "1", "y")
	require.NoError(t, o.install(context.Background(), as(c), "db", "", u), said.String())
	require.Contains(t, said.String(), "no such zone")
	require.JSONEq(t, `{"size":"big","zone":"zone-a"}`, string(appIn(t, c, "db").Spec.Parameters.Raw), said.String())

	u, _, said = typed("db2", "big", "nowhere", "1")
	require.ErrorContains(t, o.install(context.Background(), as(asker(t, true, []error{refused})), "db", "", u), "no such zone", "left as it was: %s", said)
}

func TestANotGrantedTemplateExitsAsNotPermitted(t *testing.T) {
	refused := errors.New(`admission webhook "x" denied the request: ` + "\n  1) \"spec.template\": project acme/demo may not use template db: nothing grants it. (requestUID=1)")
	_, _, err := runTemplate(t, as(asker(t, true, []error{refused})), "install", "db", "-n", "demo", "--set", "size=a", "--set", "zone=b")
	require.Equal(t, ui.CodeNotPermitted, ui.ExitCode(err))
	require.EqualError(t, err, "project acme/demo may not use template db: nothing grants it")
}

func TestUpgradeAsks(t *testing.T) {
	app := dbApp("1.0.0", `{"size":"big","password":"old-s3cret","gone":1}`)
	oam.SetPublishVersion(app, "one")
	c := asker(t, true, nil, app)
	o := templateInstall{namespace: "demo", wait: templateWait{never: true}}
	// The Application, dropping what is gone, what is new and needed, another size, done, the publish version, and yes.
	u, out, said := typed("1", "y", "zone-a", "2", "small", "1", "two", "y")
	require.NoError(t, o.upgrade(context.Background(), as(c), "", u), said.String())
	now := appIn(t, c, "cache")
	require.Equal(t, "2.0.0", now.Spec.Template.Version)
	require.JSONEq(t, `{"size":"small","password":"old-s3cret","zone":"zone-a"}`, string(now.Spec.Parameters.Raw), said.String())
	require.Equal(t, "two", oam.GetPublishVersion(now))
	require.Contains(t, said.String(), "New in db 2.0.0: zone")
	require.NotContains(t, said.String(), "gone is not a parameter")
	require.Contains(t, said.String(), "cache would go from db 1.0.0 to db 2.0.0")
	require.NotContains(t, said.String(), "s3cret")
	require.Contains(t, said.String(), "vela template upgrade cache -n demo --version 2.0.0 --publish-version two --set size=small --set zone=zone-a --set gone=null\n")
	require.Empty(t, out.String())
}

func TestUpgradeShowsNoSecret(t *testing.T) {
	c := asker(t, true, nil, dbApp("2.0.0", `{"size":"big","zone":"a","password":"old-s3cret"}`))
	o := templateInstall{namespace: "demo", Flags: params.Flags{Sets: []string{"password=new-s3cret"}}, wait: templateWait{never: true}}
	u, _, said := typed("y")
	require.NoError(t, o.upgrade(context.Background(), as(c), "cache", u), said.String())
	require.Equal(t, "new-s3cret", valuesIn(t, c, "cache")["password"])
	require.Regexp(t, `(?s)Parameters.*- password: '?\.\.\.'?\n.*\+ password: '?\.\.\. \(changed\).*What it makes.*- +password: '?\.\.\.'?\n.*\+ +password: '?\.\.\. \(changed\)`, said.String())
	require.Contains(t, said.String(), " --set password=...\n")
	require.NotContains(t, said.String(), "s3cret")
}

func valuesIn(t *testing.T, c client.Client, name string) map[string]any {
	t.Helper()
	values, err := decodeParameters(appIn(t, c, name).Spec.Parameters)
	require.NoError(t, err)
	return values
}

func TestUpgradeOverSomebodyElse(t *testing.T) {
	c := asker(t, true, nil, dbApp("2.0.0", `{"size":"big","zone":"a"}`))
	o := templateInstall{namespace: "demo", version: "2.0.0", chosen: map[string]any{"size": "small", "zone": "a"}, base: map[string]any{"size": "medium", "zone": "a"}}
	_, _, _, err := o.change(context.Background(), as(c), "cache", false, NewUI(util.IOStreams{Out: io.Discard, ErrOut: io.Discard}))
	require.ErrorContains(t, err, "were changed while")
}

func TestAScriptIsNeverAsked(t *testing.T) {
	c := asker(t, true, nil, dbApp("1.0.0", `{"size":"big"}`))
	for want, args := range map[string][]string{
		"a template is required":     {"install"},
		"missing size, zone":         {"install", "db", "-n", "demo"},
		"an Application is required": {"upgrade"},
		"missing zone":               {"upgrade", "cache", "-n", "demo"},
	} {
		_, _, err := runTemplate(t, as(c), args...)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
		require.ErrorContains(t, err, want)
	}
	_, said, err := runTemplate(t, as(c), "upgrade", "cache", "-n", "demo", "--set", "zone=a")
	require.NoError(t, err, "an upgrade needs no --yes")
	require.NotContains(t, said, "do this again")
}

func TestRepeatedParametersReadBack(t *testing.T) {
	schemas, err := schema.GenerateParameterSchemas(context.Background(), `parameter: {
	text?: string
	ratio?: number
	on?: bool
	list?: [...string]
	numbers?: [...int]
	labels?: [string]: string
	group?: {text?: string, deep?: {n?: int}}
	users?: [...{name: string, age?: int, admin?: bool}]
}`)
	require.NoError(t, err)
	for name, values := range map[string]string{
		"text that looks like something else": `{"text":"07","labels":{"a":"true","b":"1.10","c":"null"}}`,
		"what --set gives a meaning":          `{"text":"{a},b=c\\d","labels":{"app.oam.dev/x":"a,b","k=v":"[0]"}}`,
		"null as text":                        `{"text":"null"}`,
		"numbers and switches":                `{"ratio":1.5,"on":false,"numbers":[1,2]}`,
		"lists":                               `{"list":["a","b,c","{d}"]}`,
		"groups":                              `{"group":{"text":"x","deep":{"n":3}}}`,
		"lists of groups":                     `{"users":[{"name":"5","age":7},{"name":"b","admin":true}]}`,
		"unknown to the schema":               `{"other":"5","more":{"n":5}}`,
	} {
		t.Run(name, func(t *testing.T) {
			var want map[string]any
			require.NoError(t, json.Unmarshal([]byte(values), &want))
			var o templateInstall
			for _, a := range repeatParameters(schemas.UI, nil, want) {
				switch a.Flag {
				case "--set":
					o.Sets = append(o.Sets, a.Value)
				case "--set-string":
					o.setString = append(o.setString, a.Value)
				default:
					t.Fatalf("%s %s", a.Flag, a.Value)
				}
			}
			got, _, err := o.values(schemas.UI, nil, nil)
			require.NoError(t, err)
			b, err := json.Marshal(got)
			require.NoError(t, err)
			require.JSONEq(t, values, string(b), "%v %v", o.Sets, o.setString)
		})
	}
	for name, values := range map[string]string{"an empty text": `{"text":""}`, "an empty list": `{"list":[]}`, "a list in a list": `{"users":[{"tags":["a"]}]}`} {
		var is map[string]any
		require.NoError(t, json.Unmarshal([]byte(values), &is))
		require.Equal(t, []ui.Arg{{Flag: "--values", Value: "<file>"}}, repeatParameters(schemas.UI, nil, is), name)
	}
}
