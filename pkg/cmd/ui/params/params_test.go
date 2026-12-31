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

package params

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/schema/form"
	"github.com/oam-dev/kubevela/pkg/utils/schema"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

const cluster = `[
 {"jsonKey":"region","label":"Region","uiType":"Select","validate":{"required":true,"options":[{"label":"Ireland","value":"eu-west-1"},{"label":"Ohio","value":"us-east-2"}]}},
 {"jsonKey":"version","label":"Version","uiType":"Input","validate":{"defaultValue":"1.33","pattern":"^1\\.[0-9]+$","message":"Write it as 1.33."}},
 {"jsonKey":"expose","label":"Expose","uiType":"Select","validate":{"defaultValue":"none","options":[{"label":"none","value":"none"},{"label":"ingress","value":"ingress"}]},"style":{"colSpan":0,"optionsRequireAddon":{"ingress":"ingress-nginx"}}},
 {"jsonKey":"host","label":"Host","uiType":"Input","validate":{"required":true},"conditions":[{"jsonKey":"expose","value":"ingress"}]},
 {"jsonKey":"nodes","label":"Nodes","uiType":"Group","validate":{"required":true},"subParameters":[
   {"jsonKey":"count","label":"Count","uiType":"Number","validate":{"required":true,"min":1,"max":10}},
   {"jsonKey":"spot","label":"Spot","uiType":"Switch"},
   {"jsonKey":"tls","label":"TLS","uiType":"Switch","conditions":[{"jsonKey":"../expose","value":"ingress"}]}]},
 {"jsonKey":"ports","label":"Ports","uiType":"Structs","subParameters":[
   {"jsonKey":"port","label":"Port","uiType":"Number","validate":{"required":true}},
   {"jsonKey":"name","label":"Name","uiType":"Input"}]},
 {"jsonKey":"source","label":"Source","uiType":"Group","subParameters":[
   {"jsonKey":"image","label":"Image","uiType":"Input"},{"jsonKey":"repo","label":"Repo","uiType":"Input"},{"jsonKey":"tag","label":"Tag","uiType":"Input"}],
   "subParameterGroupOption":[{"label":"Git","keys":["repo","tag"]},{"label":"Image","keys":["image","tag"]}]},
 {"jsonKey":"args","label":"Args","uiType":"Strings"},
 {"jsonKey":"labels","label":"Labels","uiType":"KV","additionalParameter":{"jsonKey":"","uiType":"Input"}},
 {"jsonKey":"password","label":"Password","uiType":"Password"},
 {"jsonKey":"replicas","label":"Replicas","uiType":"Number","style":{"colSpan":0,"advanced":true}},
 {"jsonKey":"network","label":"Network","uiType":"Input","validate":{"immutable":true}},
 {"jsonKey":"certs","label":"Certs","uiType":"Switch","style":{"colSpan":0,"requiresAddon":"cert-manager"}}
]`

func parse(t *testing.T, s string) schema.UISchema {
	t.Helper()
	var out schema.UISchema
	require.NoError(t, json.Unmarshal([]byte(s), &out))
	return out
}

func script() (*ui.UI, *bytes.Buffer) {
	said := &bytes.Buffer{}
	return ui.New(util.IOStreams{In: strings.NewReader(""), Out: &bytes.Buffer{}, ErrOut: said}, ui.Options{}), said
}

func noAddons(string) bool { return false }

func TestReadTypesWhatSetGives(t *testing.T) {
	file := filepath.Join(t.TempDir(), "values.yaml")
	require.NoError(t, os.WriteFile(file, []byte("version: '1.32'\nnodes: {count: 2}\nports: [{port: 80, name: '1'}]\n"), 0o600))
	f := Flags{Files: []string{file}, Sets: []string{
		"version=1.10", "nodes.spot=true", "ports[0].port=8080", "args={07,true}", "labels.rev=12", "labels.on=true", "nodes.count=$(source.x.n)", "other.n=3",
	}}
	got, err := f.Read(parse(t, cluster), nil)
	require.NoError(t, err)
	require.Equal(t, form.Values{
		"version": "1.10",
		"nodes":   map[string]any{"count": "$(source.x.n)", "spot": true},
		"ports":   []any{map[string]any{"port": int64(8080), "name": "1"}},
		"args":    []any{"07", "true"},
		"labels":  map[string]any{"rev": "12", "on": "true"},
		"other":   map[string]any{"n": int64(3)},
	}, got)

	for set, want := range map[string]string{
		"nodes.count=three": "nodes.count must be a number",
		"nodes.spot=yes":    "nodes.spot must be true or false",
		"region":            `--set takes name=value`,
	} {
		_, err := (&Flags{Sets: []string{set}}).Read(parse(t, cluster), nil)
		require.EqualError(t, err, want)
		require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
	}
	got, err = (&Flags{Sets: []string{"args={}", "ports={}", "other={}"}}).Read(parse(t, cluster), nil)
	require.NoError(t, err)
	require.Equal(t, form.Values{"args": []any{}, "ports": []any{}, "other": []any{}}, got)
	got, err = (&Flags{Files: []string{"-"}}).Read(nil, strings.NewReader("a: 1"))
	require.NoError(t, err)
	require.Equal(t, form.Values{"a": int64(1)}, got)
}

func TestAScriptIsHeldToTheForm(t *testing.T) {
	ok := func(more form.Values) form.Values {
		return merge(form.Values{"region": "eu-west-1", "nodes": map[string]any{"count": int64(1)}}, more)
	}
	for name, tt := range map[string]struct {
		given form.Values
		want  form.Values
		err   string
		says  string
	}{
		"nothing given":                 {given: form.Values{}, err: "missing region, nodes.count: set with --set <name>=<value> or --values <file>"},
		"enough":                        {given: ok(nil), want: ok(nil)},
		"not an option":                 {given: ok(form.Values{"region": "mars"}), err: "region must be one of eu-west-1, us-east-2"},
		"the definition's words":        {given: ok(form.Values{"version": "one"}), err: "version: Write it as 1.33."},
		"inside a group":                {given: ok(form.Values{"nodes": map[string]any{"count": int64(11)}}), err: "nodes.count: Enter a number less than 10"},
		"inside a list":                 {given: ok(form.Values{"ports": []any{map[string]any{"name": "x"}}}), err: "missing ports[0].port: set with --set <name>=<value> or --values <file>"},
		"a choice brings a field":       {given: ok(form.Values{"expose": "ingress"}), err: "missing host: set with --set <name>=<value> or --values <file>"},
		"a value that is hidden":        {given: ok(form.Values{"host": "a.b"}), want: ok(nil), says: "host does not apply with the other values, so it is left out"},
		"hidden inside a group":         {given: ok(form.Values{"nodes": map[string]any{"tls": true}}), want: ok(nil), says: "nodes.tls does not apply"},
		"a name nothing has":            {given: ok(form.Values{"regoin": "x"}), want: ok(form.Values{"regoin": "x"}), says: "regoin is not one of its parameters"},
		"a name nothing has, taken out": {given: ok(form.Values{"gone": nil}), want: ok(form.Values{"gone": nil})},
		"an expression":                 {given: ok(form.Values{"version": "$(source.v.x)"}), want: ok(form.Values{"version": "$(source.v.x)"})},
		"the other shape":               {given: ok(form.Values{"source": map[string]any{"image": "x"}}), want: ok(form.Values{"source": map[string]any{"image": "x"}})},
		"neither shape":                 {given: ok(form.Values{"source": map[string]any{"tag": "x"}}), err: "missing source.repo: set with --set <name>=<value> or --values <file>"},
	} {
		t.Run(name, func(t *testing.T) {
			u, said := script()
			got, err := Form{Schema: parse(t, cluster)}.Fill(context.Background(), u, tt.given)
			if tt.err != "" {
				require.EqualError(t, err, tt.err)
				require.Equal(t, ui.CodeUsage, ui.ExitCode(err))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
			if tt.says == "" {
				require.Empty(t, said.String())
			}
			require.Contains(t, said.String(), tt.says)
		})
	}
}

func TestAPrefixIsPartOfEachName(t *testing.T) {
	f := Form{Schema: parse(t, cluster), Prefix: "source."}
	u, _ := script()
	_, err := f.Fill(context.Background(), u, nil)
	require.EqualError(t, err, "missing source.region, source.nodes.count: set with --set <name>=<value> or --values <file>")
	_, err = f.Fill(context.Background(), u, form.Values{"region": "mars", "nodes": map[string]any{"count": int64(1)}})
	require.EqualError(t, err, "source.region must be one of eu-west-1, us-east-2")

	f.Schema = parse(t, `[{"jsonKey":"kind","uiType":"Input","validate":{"required":true}},{"jsonKey":"of","uiType":"Group","validate":{"required":true},"subParameters":[{"jsonKey":"n","uiType":"Number","validate":{"required":true}}]}]`)
	u, said := typing("Pod", "3")
	got, err := f.Fill(context.Background(), u, nil)
	require.NoError(t, err, said.String())
	require.Equal(t, form.Values{"kind": "Pod", "of": map[string]any{"n": int64(3)}}, got, "the values themselves have no prefix")
}

func TestAnAddonThatIsNotEnabled(t *testing.T) {
	f := Form{Schema: parse(t, cluster), Enabled: noAddons}
	u, _ := script()
	given := form.Values{"region": "eu-west-1", "nodes": map[string]any{"count": int64(1)}, "certs": true, "expose": "ingress", "host": "a.b"}
	_, err := f.Fill(context.Background(), u, given)
	require.EqualError(t, err, "expose ingress needs the ingress-nginx addon: vela addon enable ingress-nginx\ncerts needs the cert-manager addon: vela addon enable cert-manager")
}

func TestAnEditKeepsWhatItIsNotGiven(t *testing.T) {
	stored := form.Values{"region": "eu-west-1", "nodes": map[string]any{"count": 1.0, "spot": true}, "network": "a"}
	f := Form{Schema: parse(t, cluster), Mode: form.ModeEdit, Stored: stored}
	u, _ := script()
	got, err := f.Fill(context.Background(), u, form.Values{"nodes": map[string]any{"count": int64(3)}, "network": "a"})
	require.NoError(t, err)
	require.Equal(t, form.Values{"region": "eu-west-1", "nodes": map[string]any{"count": int64(3), "spot": true}, "network": "a"}, got)
	require.Equal(t, 1.0, stored["nodes"].(map[string]any)["count"], "what is stored is left alone")

	_, err = f.Fill(context.Background(), u, form.Values{"network": "b"})
	require.EqualError(t, err, "network cannot be changed once it is deployed")
	no := false
	f.Deployed = &no
	_, err = f.Fill(context.Background(), u, form.Values{"network": "b"})
	require.NoError(t, err)
}

func TestChoicesThatCannotBeReadAreTyped(t *testing.T) {
	p := &schema.UIParameter{JSONKey: "cluster", UIType: "ClusterSelect"}
	l := &level{Form: Form{Choices: func(context.Context, *schema.UIParameter) ([]ui.Option, error) {
		return []ui.Option{{Value: "eu"}}, nil
	}}, values: form.Values{"cluster": "gone"}}
	require.Equal(t, []ui.Option{{Value: "eu"}, {Value: "gone"}}, l.field(context.Background(), p).Options)
	l.Choices = func(context.Context, *schema.UIParameter) ([]ui.Option, error) { return nil, errors.New("forbidden") }
	require.Empty(t, l.field(context.Background(), p).Options)
}

// VelaUX's cases for a form decide what is submitted here too.
func TestVelaUXFixtures(t *testing.T) {
	files, err := filepath.Glob("../../../schema/form/testdata/fixtures/*.json")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, file := range files {
		b, err := os.ReadFile(file)
		require.NoError(t, err)
		var fx struct {
			Schema schema.UISchema
			Cases  []struct {
				Name   string
				Parent *form.Scope
				Input  form.Input
				Expect struct {
					Values form.Values
					Fields []form.Field
				}
			}
		}
		require.NoError(t, json.Unmarshal(b, &fx), file)
		for _, c := range fx.Cases {
			t.Run(filepath.Base(file)+"/"+c.Name, func(t *testing.T) {
				l := &level{Form: Form{Mode: c.Input.Mode, Deployed: c.Input.Deployed}, schema: fx.Schema, values: c.Input.Values, stored: c.Input.Stored, parent: c.Parent}
				var found problems
				got := l.submit(&found)
				require.Equal(t, len(c.Expect.Values), len(got))
				for k, v := range c.Expect.Values {
					require.Equal(t, plain(v), plain(got[k]), k)
				}
				all := strings.Join(append(found.refused, found.missing...), "\n")
				for _, fd := range c.Expect.Fields {
					if len(fd.Errors) > 0 {
						require.Contains(t, all, fd.JSONKey)
					}
				}
			})
		}
	}
}

// typing is a UI where each line answers one prompt.
func typing(lines ...string) (*ui.UI, *bytes.Buffer) {
	said := &bytes.Buffer{}
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	return ui.Answering(util.IOStreams{In: in, Out: &bytes.Buffer{}, ErrOut: said}), said
}

func TestTheFormFollowsTheAnswers(t *testing.T) {
	small := `[
 {"jsonKey":"expose","uiType":"Select","validate":{"defaultValue":"none","options":[{"value":"none"},{"value":"ingress"}]}},
 {"jsonKey":"host","uiType":"Input","validate":{"required":true},"conditions":[{"jsonKey":"expose","value":"ingress"}]},
 {"jsonKey":"nodes","label":"Nodes","uiType":"Group","validate":{"required":true},"subParameters":[{"jsonKey":"count","uiType":"Number","validate":{"required":true}}]},
 {"jsonKey":"ports","label":"Ports","uiType":"Structs","subParameters":[{"jsonKey":"port","uiType":"Number","validate":{"required":true}}]}]`
	f := Form{Schema: parse(t, small)}

	u, said := typing("2", "a.b", "3", "y", "80", "y", "443", "n")
	got, err := f.Fill(context.Background(), u, nil)
	require.NoError(t, err, said.String())
	require.Equal(t, form.Values{
		"expose": "ingress", "host": "a.b", "nodes": map[string]any{"count": int64(3)},
		"ports": []any{map[string]any{"port": int64(80)}, map[string]any{"port": int64(443)}},
	}, got)

	u, said = typing("1", "3", "n")
	got, err = f.Fill(context.Background(), u, nil)
	require.NoError(t, err)
	require.Equal(t, form.Values{"nodes": map[string]any{"count": int64(3)}}, got)
	require.NotContains(t, said.String(), "host")

	u, said = typing("4")
	got, err = f.Fill(context.Background(), u, form.Values{"expose": "none"})
	require.NoError(t, err)
	require.Equal(t, form.Values{"expose": "none", "nodes": map[string]any{"count": int64(4)}}, got)
	require.NotContains(t, said.String(), "Ports", "with some values given, only what is missing is asked for")
}

func TestAnEditIsAMenu(t *testing.T) {
	small := `[
 {"jsonKey":"image","label":"Image","uiType":"Input","validate":{"required":true}},
 {"jsonKey":"note","label":"Note","uiType":"Input"},
 {"jsonKey":"token","label":"Token","uiType":"Password"},
 {"jsonKey":"network","label":"Network","uiType":"Input","validate":{"immutable":true}},
 {"jsonKey":"nodes","label":"Nodes","uiType":"Group","subParameters":[{"jsonKey":"count","label":"Count","uiType":"Number"}]}]`
	f := Form{Schema: parse(t, small), Mode: form.ModeEdit, Stored: form.Values{"image": "a", "network": "n", "token": "s3cret", "nodes": map[string]any{"count": 1.0}}}
	u, said := typing("2", "b", "5", "2", "4", "1", "1")
	got, err := f.Fill(context.Background(), u, nil)
	require.NoError(t, err, said.String())
	require.Equal(t, form.Values{"image": "b", "network": "n", "token": "s3cret", "nodes": map[string]any{"count": int64(4)}}, got)
	require.Contains(t, said.String(), "Cannot change once deployed: Network")
	require.NotContains(t, said.String(), "s3cret")
}

func TestAdvancedSettingsAreOffered(t *testing.T) {
	small := `[{"jsonKey":"name","uiType":"Input"},{"jsonKey":"size","label":"Size","uiType":"Number","style":{"colSpan":0,"advanced":true}}]`
	u, said := typing("x", "y", "2", "5", "1")
	got, err := Form{Schema: parse(t, small)}.Fill(context.Background(), u, nil)
	require.NoError(t, err, said.String())
	require.Equal(t, form.Values{"name": "x", "size": int64(5)}, got)
}
