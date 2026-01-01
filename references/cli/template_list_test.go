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
	"encoding/json"
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// runTemplate runs `vela template args`, and gives what it answered on stdout and what else it said on stderr.
func runTemplate(t *testing.T, f velacmd.Factory, args ...string) (answer, said string, err error) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := NewTemplateCommandGroup(f, "", util.IOStreams{In: &bytes.Buffer{}, Out: &out, ErrOut: &errOut})
	cmd.SetArgs(args)
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func twoTemplates() client.Client {
	web := publishedTemplate("web", "1.0.0", "A front end").(*v1alpha1.ApplicationTemplateRevision)
	web.Spec.Template.Title, web.Spec.Template.Category, web.Spec.Template.Tags = "Web site", "web", []string{"nginx"}
	return fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(web, publishedTemplate("redis", "1.9.0", "A cache"),
		publishedTemplate("redis", "1.10.0", "A cache")).Build()
}

func TestTemplateListFilters(t *testing.T) {
	f := as(twoTemplates())
	for name, c := range map[string]struct{ args, want []string }{
		"all":                    {nil, []string{"redis", "web"}},
		"by name":                {[]string{"RED"}, []string{"redis"}},
		"by title":               {[]string{"site"}, []string{"web"}},
		"by description":         {[]string{"front"}, []string{"web"}},
		"by tag":                 {[]string{"nginx"}, []string{"web"}},
		"by category":            {[]string{"--category", "Database"}, []string{"redis"}},
		"by both, of which none": {[]string{"nginx", "--category", "database"}, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			for _, format := range []string{"json", "yaml"} {
				out, _, err := runTemplate(t, f, append([]string{"ls", "-o", format}, c.args...)...)
				require.NoError(t, err)
				var listed []listedTemplate
				require.NoError(t, yaml.Unmarshal([]byte(out), &listed))
				require.NotNil(t, listed, "nothing found is an empty list, not null")
				names := []string{}
				for _, l := range listed {
					names = append(names, l.Name)
				}
				require.Equal(t, c.want, names)
			}
		})
	}
	out, said, err := runTemplate(t, f, "list", "mysql")
	require.NoError(t, err)
	require.Empty(t, out)
	require.Contains(t, said, "No template")
}

func TestTemplateListAndShowAnswerAsData(t *testing.T) {
	f := as(twoTemplates())
	out, _, err := runTemplate(t, f, "list", "redis", "-o", "json")
	require.NoError(t, err)
	require.JSONEq(t, `[{"name":"redis","version":"1.10.0","versions":["1.10.0","1.9.0"],"category":"database","description":"A cache"}]`, out)

	out, _, err = runTemplate(t, f, "show", "redis", "--version", "1.9.0", "-o", "json")
	require.NoError(t, err)
	var shown struct {
		Name, Version, From string
		Definitions         []v1alpha1.PinnedDefinition
		Schema              struct{ Required []string }
	}
	require.NoError(t, json.Unmarshal([]byte(out), &shown))
	require.Equal(t, "1.9.0", shown.Version)
	require.Equal(t, "the hub", shown.From)
	require.Equal(t, "webservice@v3", shown.Definitions[0].Type)
	require.Contains(t, shown.Schema.Required, "owner")
	require.NotContains(t, out, "template.cue", "its code is vela template package's to give")
}

func TestTemplateExitCodes(t *testing.T) {
	member, _ := templateDeveloper(t)
	hub := as(twoTemplates())
	for name, c := range map[string]struct {
		f    velacmd.Factory
		args []string
		want int
	}{
		"a format there is not":   {hub, []string{"list", "-o", "xml"}, ui.CodeUsage},
		"and for show":            {hub, []string{"show", "redis", "-o", "xml"}, ui.CodeUsage},
		"too many arguments":      {hub, []string{"list", "a", "b"}, ui.CodeUsage},
		"too few":                 {hub, []string{"show"}, ui.CodeUsage},
		"flags that do not mix":   {hub, []string{"list", "--registry", "a", "--project", "b"}, ui.CodeUsage},
		"a category it can't see": {hub, []string{"list", "--registry", "a", "--category", "b"}, ui.CodeUsage},
		"no such template":        {hub, []string{"show", "mysql"}, ui.CodeFailed},
		"no role there":           {member, []string{"list", "--project", "elsewhere"}, ui.CodeNotPermitted},
	} {
		t.Run(name, func(t *testing.T) {
			out, _, err := runTemplate(t, c.f, c.args...)
			require.Equal(t, c.want, ui.ExitCode(err), "%v", err)
			require.Empty(t, out)
		})
	}
}

func TestShowSaysNothingOfWhatItCannotTell(t *testing.T) {
	member, _ := templateDeveloper(t)
	out, _, err := runTemplate(t, member, "show", "redis", "-o", "json")
	require.NoError(t, err)
	require.NotContains(t, out, `"requires"`, "a project is not told what a template requires, which is not that it requires nothing")

	out, _, err = runTemplate(t, as(twoTemplates()), "show", "redis", "-o", "json")
	require.NoError(t, err)
	require.Contains(t, out, `"requires"`)
}

func TestTemplateErrorIsInTheHubsWords(t *testing.T) {
	const denied = `admission webhook "validating.core.oam.dev.v1beta1.applications" denied the request: `
	for says, want := range map[string]string{
		denied + "\n  1) \"spec.policies[0]\": there is no cluster nowhere. (requestUID=d19a4bca-d38f)":            "there is no cluster nowhere",
		denied + "\n  1) \"spec\": no step deploy\n  2) \"spec.policies[0]\": no cluster x. (requestUID=d19a4bca)": "\n  1) \"spec\": no step deploy\n  2) \"spec.policies[0]\": no cluster x",
		denied + "not today": "not today",
		"something else":     "something else",
	} {
		require.EqualError(t, templateError(errors.New(says)), want)
	}
	for says, want := range map[string]string{
		`"spec.template": project risk/web may not use template store: no role it holds grants use of it`: "project risk/web may not use template store: no role it holds grants use of it",
		`"spec.template": user "dev" cannot get template store`:                                           `user "dev" cannot get template store`,
	} {
		err := templateError(errors.New(denied + "\n  1) " + says + ". (requestUID=d19a4bca)"))
		require.EqualError(t, err, want)
		require.Equal(t, ui.CodeNotPermitted, ui.ExitCode(err))
	}
}
