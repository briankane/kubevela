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

package ui

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// answering is a UI in a terminal where somebody types in.
func answering(in string) (*UI, *bytes.Buffer, *bytes.Buffer) {
	u, out, errOut := scripted()
	u.In, u.interactive, u.accessible = strings.NewReader(in), true, true
	return u, out, errOut
}

func scripted() (*UI, *bytes.Buffer, *bytes.Buffer) {
	out, errOut := &bytes.Buffer{}, &bytes.Buffer{}
	return New(util.IOStreams{In: strings.NewReader(""), Out: out, ErrOut: errOut}, Options{}), out, errOut
}

func TestAScriptIsNeverAsked(t *testing.T) {
	ctx := context.Background()
	u, _, _ := scripted()
	require.False(t, u.Interactive())

	_, err := u.Pick(ctx, "cluster", "vela cluster show <name>", []Option{{Value: "eu"}})
	require.EqualError(t, err, "a cluster is required: vela cluster show <name>")
	require.Equal(t, CodeUsage, ExitCode(err))

	err = u.Confirm(ctx, "Delete cluster eu?", "")
	require.EqualError(t, err, "this needs --yes: Delete cluster eu?")
	require.Equal(t, CodeUsage, ExitCode(err))

	fields := []Field{{Name: "region", Required: true}, {Name: "size", Required: true, Default: 3}, {Name: "note"}}
	_, err = u.Fill(ctx, fields, nil)
	require.EqualError(t, err, "missing region: set with --set <name>=<value> or --values <file>")
	got, err := u.Fill(ctx, fields, map[string]any{"region": "eu"})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"region": "eu"}, got)
}

func TestYesAgreesWithoutAsking(t *testing.T) {
	u, _, _ := scripted()
	u.yes = true
	require.NoError(t, u.Confirm(context.Background(), "Delete cluster eu?", ""))
}

func TestPromptsStayOffStdout(t *testing.T) {
	u, out, errOut := answering("2\n")
	got, err := u.Pick(context.Background(), "cluster", "", []Option{{Value: "eu"}, {Value: "us", Note: "Disconnected"}})
	require.NoError(t, err)
	require.Equal(t, "us", got)
	require.Empty(t, out.String())
	require.Contains(t, errOut.String(), "Cluster")
	require.Contains(t, errOut.String(), "us  Disconnected")
}

func TestARefusalToConfirmIsCancelled(t *testing.T) {
	u, _, _ := answering("n\n")
	require.ErrorIs(t, u.Confirm(context.Background(), "Delete cluster eu?", ""), ErrCancelled)
	u, _, _ = answering("y\n")
	require.NoError(t, u.Confirm(context.Background(), "Delete cluster eu?", ""))
}

func TestAnOptionCannotDriveTheTerminal(t *testing.T) {
	require.NotContains(t, options([]Option{{Value: "x", Label: "a\x1b[2Jb", Note: "c\x1b]0;d\a"}})[0].Key, "\x1b")
}

func TestParse(t *testing.T) {
	for name, tt := range map[string]struct {
		field Field
		in    string
		want  any
		err   string
	}{
		"a string keeps its zero": {Field{Name: "days", Kind: KindString}, "07", "07", ""},
		"a whole number":          {Field{Name: "size", Kind: KindInteger}, "3", int64(3), ""},
		"not a whole number":      {Field{Name: "size", Kind: KindInteger}, "3.5", nil, "size must be a whole number"},
		"not a number":            {Field{Name: "size", Kind: KindInteger}, "three", nil, "size must be a whole number"},
		"a quoted number":         {Field{Name: "size", Kind: KindInteger}, `"3"`, nil, "size must be a whole number"},
		"a number":                {Field{Name: "ratio", Kind: KindNumber}, "0.5", 0.5, ""},
		"a whole one stays exact": {Field{Name: "ratio", Kind: KindNumber}, "9007199254740993", int64(9007199254740993), ""},
		"a bool":                  {Field{Name: "on", Kind: KindBool}, "false", false, ""},
		"not a bool":              {Field{Name: "on", Kind: KindBool}, "yes", nil, "on must be true or false"},
		"a list":                  {Field{Name: "zones", Kind: KindObject}, "- a\n- b", []any{"a", "b"}, ""},
		"not a map or a list":     {Field{Name: "zones", Kind: KindObject}, "a", nil, "zones must be a map or a list"},
		"one of":                  {Field{Name: "env", Options: []Option{{Value: "dev"}, {Value: "prod"}}}, "test", nil, "env must be one of dev, prod"},
		"a pattern":               {Field{Name: "name", Pattern: "^[a-z]+$"}, "A", nil, "name must match ^[a-z]+$"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := tt.field.Parse(tt.in)
			if tt.err != "" {
				require.EqualError(t, err, tt.err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestFillAsksOnlyForWhatIsNotGiven(t *testing.T) {
	fields := []Field{
		{Name: "region", Required: true},
		{Name: "size", Kind: KindInteger, Default: 3},
		{Name: "token", Secret: true, Advanced: true},
	}
	u, _, errOut := answering("5\nn\n")
	got, err := u.Fill(context.Background(), fields, map[string]any{"region": "eu"})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"region": "eu", "size": int64(5)}, got)
	require.NotContains(t, errOut.String(), "region")
	require.Contains(t, errOut.String(), "Change 1 advanced setting?")
}

func TestAnswersAreLeftOnScreenWithoutSecrets(t *testing.T) {
	require.Equal(t, "eu", Field{}.shown("eu"))
	require.Equal(t, "...", Field{Secret: true}.shown("hunter2"))
	require.Equal(t, "set", Field{Kind: KindObject}.shown("a: b"))

	u, _, errOut := answering("eu\n")
	_, err := u.Fill(context.Background(), []Field{{Name: "region", Title: "Region"}}, nil)
	require.NoError(t, err)
	require.Contains(t, errOut.String(), "Region: eu\n")
}

func TestAFormThatEndsEarlyLeavesNothingRequiredOut(t *testing.T) {
	u, _, _ := answering("")
	_, err := u.Fill(context.Background(), []Field{{Name: "region", Required: true}}, nil)
	require.ErrorIs(t, err, ErrCancelled)
}

func TestPrint(t *testing.T) {
	table := Table{Columns: []string{"NAME", "STATE"}, Rows: [][]string{{"eu", ""}, {"us-east", "Ready\x1b[2J"}}, Empty: "No clusters."}
	data := []map[string]string{{"name": "eu"}}
	for format, want := range map[string]string{
		"":     "NAME      STATE\neu        -\nus-east   Ready",
		"json": "[\n  {\n    \"name\": \"eu\"\n  }\n]\n",
		"yaml": "- name: eu\n",
	} {
		u, out, _ := scripted()
		require.NoError(t, u.Print(format, data, table))
		require.True(t, strings.HasPrefix(out.String(), want), "%s:\n%s", format, out.String())
		require.NotContains(t, out.String(), "\x1b")
	}
	u, out, errOut := scripted()
	require.NoError(t, u.Print("table", nil, Table{Empty: "No clusters."}))
	require.Empty(t, out.String())
	require.Equal(t, "No clusters.\n", errOut.String())
	require.Equal(t, CodeUsage, ExitCode(u.Print("xml", nil, table)))
}

func TestRepeatKeepsSecretsOut(t *testing.T) {
	args := []Arg{{Value: "redis"}, {Flag: "--set", Value: "note=it's on"}, {Flag: "--set", Value: "password", Secret: true}, {Flag: "--wait"}}
	u, _, errOut := answering("")
	u.Repeat("vela template install", args...)
	require.Equal(t, "To do this again:\n  vela template install redis --set 'note=it'\\''s on' --set password=... --wait\n", errOut.String())
	u, _, errOut = scripted()
	u.Repeat("vela template install", args...)
	require.Empty(t, errOut.String())
}

func TestWatchSaysEachChangeOnceInAScript(t *testing.T) {
	u, out, errOut := scripted()
	steps := []string{"Running", "Running", "Ready"}
	at := 0
	require.NoError(t, u.Watch(context.Background(), time.Millisecond, func(context.Context) ([]Line, bool, error) {
		at++
		return []Line{{Name: "eu", State: steps[at-1]}}, at == len(steps), nil
	}))
	require.Equal(t, "eu Running\neu Ready\n", errOut.String())
	require.Empty(t, out.String())
}

func TestExitCode(t *testing.T) {
	require.Equal(t, CodeNotPermitted, ExitCode(fmt.Errorf("saving: %w", apierrors.NewForbidden(schema.GroupResource{Resource: "tenants"}, "acme", nil))))
	require.Equal(t, 0, ExitCode(nil))
	require.Equal(t, CodeFailed, ExitCode(errors.New("x")))
	require.Equal(t, CodeNotPermitted, ExitCode(fmt.Errorf("saving: %w", Exit(CodeNotPermitted, "no"))))
	require.Equal(t, CodeNotPermitted, ExitCode(fmt.Errorf("saving: %w", apierrors.NewForbidden(schema.GroupResource{Resource: "tenants"}, "acme", nil))))
}

func TestAskIsNotAnsweredByYes(t *testing.T) {
	u, _, _ := scripted()
	u.yes = true
	got, err := u.Ask(context.Background(), "Add another port?")
	require.NoError(t, err)
	require.False(t, got)
	u, _, _ = answering("y\n")
	got, err = u.Ask(context.Background(), "Add another port?")
	require.NoError(t, err)
	require.True(t, got)
}

func TestPickAndFillAreNotAnsweredByYes(t *testing.T) {
	ctx := context.Background()
	roles := []Option{{Value: "deployer"}, {Value: "admin"}}
	fields := []Field{{Name: "reason", Required: true}, {Name: "length", Default: "1h"}}

	u, _, _ := scripted()
	u.yes = true
	_, err := u.Pick(ctx, "role", "vela role assume <name>", roles)
	require.Equal(t, CodeUsage, ExitCode(err))
	_, err = u.Fill(ctx, fields, nil)
	require.ErrorContains(t, err, "missing reason")

	u, _, _ = answering("2\n")
	u.yes = true
	role, err := u.Pick(ctx, "role", "vela role assume <name>", roles)
	require.NoError(t, err)
	require.Equal(t, "admin", role)

	u, _, _ = answering("fixing prod\n30m\n")
	u.yes = true
	got, err := u.Fill(ctx, fields, nil)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"reason": "fixing prod", "length": "30m"}, got)
}

func TestEachPromptReadsOnlyItsOwnAnswer(t *testing.T) {
	ctx := context.Background()
	in := strings.NewReader("a\nb\ny\n")
	u := Answering(util.IOStreams{In: in, Out: &bytes.Buffer{}, ErrOut: &bytes.Buffer{}}, Options{Yes: true})
	got, err := u.Fill(ctx, []Field{{Name: "x", Required: true}}, nil)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"x": "a"}, got)
	got, err = u.Fill(ctx, []Field{{Name: "y", Required: true}}, nil)
	require.NoError(t, err)
	require.Equal(t, map[string]any{"y": "b"}, got)
	require.NoError(t, u.Confirm(ctx, "Create it?", ""))
	agreed, err := u.Ask(ctx, "Another?")
	require.NoError(t, err)
	require.True(t, agreed, "Confirm must not have read the answer")
}

func TestEndOfInputCancels(t *testing.T) {
	ctx := context.Background()
	u, _, _ := answering("")
	_, err := u.Pick(ctx, "role", "vela role assume <name>", []Option{{Value: "deployer"}, {Value: "admin"}})
	require.ErrorIs(t, err, ErrCancelled)
	_, err = u.Fill(ctx, []Field{{Name: "reason", Required: true}}, nil)
	require.ErrorIs(t, err, ErrCancelled)
	_, err = u.Ask(ctx, "Another?")
	require.ErrorIs(t, err, ErrCancelled)

	u, _, _ = answering("2")
	role, err := u.Pick(ctx, "role", "vela role assume <name>", []Option{{Value: "deployer"}, {Value: "admin"}})
	require.NoError(t, err, "an answer needs no newline")
	require.Equal(t, "admin", role)
}

func TestAListIsOneItemALine(t *testing.T) {
	args := Field{Name: "args", Kind: KindList, Items: KindString}
	got, err := args.Parse("--a=1,2\n\n 07 \n")
	require.NoError(t, err)
	require.Equal(t, []any{"--a=1,2", "07"}, got)
	require.Equal(t, "--a=1,2\n07", args.text(got))

	ports := Field{Name: "ports", Kind: KindList, Items: KindInteger}
	got, err = ports.Parse("80\n443")
	require.NoError(t, err)
	require.Equal(t, []any{int64(80), int64(443)}, got)
	_, err = ports.Parse("80\nhttp")
	require.EqualError(t, err, "ports must be a whole number")
}

func TestAFieldHasItsOwnCheck(t *testing.T) {
	f := Field{Name: "replicas", Kind: KindInteger, Check: func(v any) error {
		if v.(int64) > 5 {
			return errors.New("no more than 5")
		}
		return nil
	}}
	_, err := f.Parse("6")
	require.EqualError(t, err, "no more than 5")
	_, err = f.Parse("5")
	require.NoError(t, err)
}

func TestAnEditKeepsChangesAndClears(t *testing.T) {
	image := Field{Name: "image", Kind: KindString, Default: "nginx", Current: "redis"}
	got := map[string]any{}
	require.NoError(t, image.answer("redis", got))
	require.Empty(t, got, "left as it is")
	require.NoError(t, image.answer("nginx", got))
	require.Equal(t, map[string]any{"image": "nginx"}, got, "back to the default is a change")
	require.NoError(t, image.answer("", got))
	require.Equal(t, map[string]any{"image": nil}, got, "emptied")
}

func TestALongListKeepsItsTitle(t *testing.T) {
	var of []Option
	for i := range filterFrom {
		of = append(of, Option{Value: fmt.Sprint(i)})
	}
	for _, n := range []int{2, filterFrom} {
		var picked string
		f := list("package", of[:n], &picked)
		f.Init()
		require.Contains(t, f.View(), "Package", "%d options", n)
	}
}

func TestAConfirmationSaysWhatChangesWithPlainPrompts(t *testing.T) {
	u, _, said := answering("y\n")
	require.NoError(t, u.Confirm(context.Background(), "Delete cluster eu?", "Its data will be lost."))
	require.Contains(t, said.String(), "Its data will be lost.")
}

func TestATableWithNoColumnsHasNoHeading(t *testing.T) {
	u, out, _ := scripted()
	require.NoError(t, u.Print("", nil, Table{Rows: [][]string{{"Status", "Ready"}}}))
	require.Equal(t, "Status   Ready", strings.TrimSpace(out.String()))
}
