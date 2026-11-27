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

package sdk_test

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oam-dev/kubevela/pkg/crate"
	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// tracedLine is the line of this file marked "// traced: name".
func tracedLine(t *testing.T, name string) string {
	bs, err := os.ReadFile("origins_test.go")
	require.NoError(t, err)
	for i, line := range strings.Split(string(bs), "\n") {
		if strings.HasSuffix(line, "// traced: "+name) {
			return fmt.Sprintf("origins_test.go:%d", i+1)
		}
	}
	t.Fatalf("no line marked %q", name)
	return ""
}

// With origins on, a refusal names the line of the author's code that made
// what it refuses: a parameter, a read, the value a read conflicts with.
func TestRefusalsTraceToTheirLine(t *testing.T) {
	t.Setenv(sdk.OriginsEnv, "1")
	applies := sdk.Arr{"deployments.apps"}
	trait := func(params, patch sdk.Obj) ([]byte, error) {
		return sdk.TraitDefinition{Name: "scaler", Description: "x", AppliesTo: applies,
			Params: sdk.Decl(params), Patch: patch}.Publish() // traced: definition
	}
	cases := map[string]func() ([]byte, error){
		"a default outside its bound": func() ([]byte, error) {
			return trait(sdk.Obj{
				{"replicas", sdk.Int().Min(1).Default(0)}, // traced: a default outside its bound
			}, sdk.Obj{{"spec", sdk.Obj{{"replicas", sdk.P("replicas")}}}})
		},
		"a read of no parameter": func() ([]byte, error) {
			return trait(sdk.Obj{{"replicas", sdk.Int().Default(1)}}, sdk.Obj{{"spec", sdk.Obj{
				{"replicas", sdk.P("replica")}, // traced: a read of no parameter
			}}})
		},
		"a value a read conflicts with": func() ([]byte, error) {
			return trait(sdk.Obj{{"replicas", sdk.Int().Default(1)}}, sdk.Obj{{"spec", sdk.Obj{
				{"replicas", sdk.P("replicas")}, // traced: a value a read conflicts with
				{"replicas", "two"},
			}}})
		},
		// A literal has no origin of its own: its definition's is the nearest.
		"a literal of the wrong type": func() ([]byte, error) {
			applies = sdk.Arr{1}
			defer func() { applies = sdk.Arr{"deployments.apps"} }()
			return trait(sdk.Obj{{"replicas", sdk.Int().Default(1)}}, sdk.Obj{{"spec", sdk.Obj{{"replicas", sdk.P("replicas")}}}})
		},
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			doc, err := build()
			require.NoError(t, err)
			c := &sdk.Crate{Name: "t", Version: "0.1.0"}
			c.Line("v1").Definition(doc, nil)
			cd, err := c.Publish()
			require.NoError(t, err)
			_, err = crate.ReadDocument(cd)
			require.Error(t, err)
			want := name
			if name == "a literal of the wrong type" {
				want = "definition"
			}
			require.Equal(t, tracedLine(t, want), structured.AtOf(err), err.Error())
		})
	}
}

// Off, a document carries no origins: it is the same from every language.
func TestNoOriginsByDefault(t *testing.T) {
	t.Setenv(sdk.OriginsEnv, "")
	doc, err := sdk.TraitDefinition{Name: "scaler", Description: "x",
		Params: sdk.Decl(sdk.Obj{{"replicas", sdk.Int().Default(1)}}),
		Patch:  sdk.Obj{{"spec", sdk.Obj{{"replicas", sdk.P("replicas")}}}}}.Publish()
	require.NoError(t, err)
	require.NotContains(t, string(doc), "$at")
}
