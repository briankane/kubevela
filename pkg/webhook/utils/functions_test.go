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

package utils

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"
)

func TestUndefinedFunctions(t *testing.T) {
	cases := map[string]struct {
		template     string
		step, source string
	}{
		"defined":               {"import \"vela/kube\"\na: kube.#List & {$params: _}", "", ""},
		"misspelt":              {"import \"vela/kube\"\nif true {a: b: kube.#Listt & {$params: _}}", "vela/kube has no #Listt", "vela/kube has no #Listt"},
		"renamed import":        {"import k \"vela/kube\"\na: k.#Listt", "vela/kube has no #Listt", "vela/kube has no #Listt"},
		"every one is named":    {"import (\n\"vela/kube\"\n\"vela/config\"\n)\na: kube.#B\nb: kube.#A\nc: config.#C", "vela/config has no #C, vela/kube has no #A, vela/kube has no #B", "vela/config has no #C, vela/kube has no #A, vela/kube has no #B"},
		"a write, in a source":  {"import \"vela/config\"\na: config.#CreateConfig", "", "vela/config has no #CreateConfig"},
		"completed at run time": {"import \"vela/kube\"\na: kube.#List & {}\nb: a.$returns.#x", "", ""},
		"a field of that name":  {"import \"vela/kube\"\na: kube.#List\nb: {kube: #Mine: 1, c: kube.#Mine}", "", ""},
		"standard library":      {"import \"strings\"\na: strings.ToUpper(\"a\")", "", ""},
		"no imports":            {"#A: 1\na: #A", "", ""},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			for want, check := range map[*string]func(context.Context, string) error{&tc.step: CheckWorkflowStepFunctions, &tc.source: CheckSourceFunctions} {
				err := check(context.Background(), tc.template)
				if *want == "" {
					require.NoError(t, err)
				} else {
					require.ErrorContains(t, err, "offer it: "+*want)
				}
			}
		})
	}
}

// The shipped definitions call only what exists.
func TestShippedDefinitionsUseDefinedFunctions(t *testing.T) {
	dir := "../../../charts/vela-core/definitions"
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	checked := map[string]int{}
	for _, e := range entries {
		b, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec
		require.NoError(t, err)
		var def struct {
			Kind string `json:"kind"`
			Spec struct {
				Schematic struct {
					CUE struct {
						Template string `json:"template"`
					} `json:"cue"`
				} `json:"schematic"`
			} `json:"spec"`
		}
		require.NoError(t, yaml.Unmarshal(helmTemplateExpr.ReplaceAll(b, []byte("placeholder")), &def), e.Name())
		check := map[string]func(context.Context, string) error{
			"WorkflowStepDefinition": CheckWorkflowStepFunctions, "SourceDefinition": CheckSourceFunctions}[def.Kind]
		if check == nil {
			continue
		}
		checked[def.Kind]++
		require.NoError(t, check(context.Background(), def.Spec.Schematic.CUE.Template), e.Name())
	}
	require.Positive(t, checked["WorkflowStepDefinition"])
	require.Positive(t, checked["SourceDefinition"])
}
