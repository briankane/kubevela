/*
 Copyright 2021. The KubeVela Authors.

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
	"testing"

	"github.com/stretchr/testify/require"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"
	upstreamcuex "github.com/kubevela/pkg/cue/cuex"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/definition/inherit"
)

// A template naming what its package does not have makes no call where it reads as one, so each kind refuses it.
func TestATemplateNamingWhatItsPackageHasNot(t *testing.T) {
	step, source, component := ValidateWorkflowStepCuexTemplate, ValidateSourceTemplate, ValidateCuexTemplate
	policy := func(scope v1beta1.PolicyScope) func(context.Context, string) error {
		return func(ctx context.Context, template string) error {
			_, err := CompilePolicyTemplate(ctx, scope, "vela-system", template)
			return err
		}
	}
	extending := func(ctx context.Context, template string) error {
		_, err := ValidateInheritedTemplate(ctx, "child", template+"\n$super: {}\n", []inherit.Level{{Name: "parent", Template: "parameter: {}\noutput: {}\n"}}, inherit.Surface{Kind: "ComponentDefinition"})
		return err
	}
	for name, tc := range map[string]struct {
		validate func(context.Context, string) error
		template string
		refused  string
	}{
		"a step's":                {step, "import \"vela/http\"\nx: http.#Get & {$params: url: \"u\"}", "vela/http has no #Get (this kind of definition can use "},
		"with what it has":        {step, "import \"vela/http\"\nx: http.#Get & {$params: url: \"u\"}", "#HTTPDo, #HTTPGet"},
		"a source's":              {source, "import \"vela/kube\"\nx: kube.#Read & {$params: {}}", "vela/kube has no #Read "},
		"a component's":           {component, "import \"vela/kube\"\nx: kube.#Read & {$params: {}}", "vela/kube has no #Read "},
		"a policy's":              {policy(v1beta1.ApplicationScope), "import \"vela/kube\"\nx: kube.#Read & {$params: {}}", "vela/kube has no #Read "},
		"one extending another's": {extending, "import \"vela/kube\"\nx: kube.#Read & {$params: {}}", "vela/kube has no #Read "},
		"one a render may reach":  {component, "import \"vela/kube\"\nparameter: on: bool\nif parameter.on {x: kube.#Nope & {}}", "vela/kube has no #Nope "},
		"under an alias":          {step, "import h \"vela/http\"\nx: h.#Get", "vela/http has no #Get "},
		"only a part of it":       {step, "import \"vela/http\"\nx: http.#Get.$returns", "vela/http has no #Get "},
		"every one of them":       {step, "import (\"vela/http\"\n\"vela/kube\")\nx: http.#Get\ny: kube.#Nope\nz: http.#Get", "vela/kube has no #Nope "},
		"a step's, spelt right":   {step, "import \"vela/http\"\nx: http.#HTTPGet & {$params: url: \"u\"}", ""},
		"a source's, spelt right": {source, "import \"vela/http\"\nx: http.#Get & {$params: url: \"u\"}", ""},
		"CUE's own package":       {step, "import \"strings\"\nx: strings.ToUpper(\"a\")", ""},
		"a field named like one":  {step, "import \"vela/http\"\ny: http.#HTTPGet\nx: {http: {#Get: 1}, z: http.#Get}", ""},
	} {
		t.Run(name, func(t *testing.T) {
			err := tc.validate(context.Background(), tc.template)
			if tc.refused == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.refused)
		})
	}
}

// The template already stored is warned of rather than refused, also where the definition extends another.
func TestAStoredTemplateNamingWhatItsPackageHasNot(t *testing.T) {
	schematic := func(template string) *common.Schematic {
		return &common.Schematic{CUE: &common.CUE{Template: template}}
	}
	template := "import \"vela/kube\"\nx: kube.#Nope & {$params: {}}\n$super: properties: {}\nparameter: {}\n"
	validate := func(stored *common.Schematic) ([]string, error) {
		var warnings []string
		ctx := WithStoredTemplate(context.Background(), stored, schematic(template), &warnings)
		_, err := ValidateInheritedTemplate(ctx, "child", template, []inherit.Level{{Name: "parent", Template: "parameter: {}\noutput: {}\n"}}, inherit.Surface{Kind: "ComponentDefinition"})
		return warnings, err
	}
	for name, stored := range map[string]*common.Schematic{"none": nil, "no CUE": {}, "another": schematic("output: {}")} {
		warnings, err := validate(stored)
		require.ErrorContains(t, err, "vela/kube has no #Nope", name)
		require.Empty(t, warnings, name)
	}
	warnings, err := validate(schematic(template))
	require.NoError(t, err)
	require.Len(t, warnings, 1)
	require.Contains(t, warnings[0], "vela/kube has no #Nope")
}

// A Package's names count as a built-in one's do, in every file it has. One whose names cannot be listed is not judged.
func TestATemplateNamingWhatAnAddedPackageHasNot(t *testing.T) {
	added := func(path string, templates map[string]string) cuexruntime.Package {
		p, err := cuexruntime.NewExternalPackage(&cuev1alpha1.Package{Spec: cuev1alpha1.PackageSpec{Path: path,
			Provider: &cuev1alpha1.Provider{Endpoint: "https://example.com", Protocol: "http"}, Templates: templates}})
		require.NoError(t, err)
		return p
	}
	compiler := upstreamcuex.NewCompilerWithInternalPackages(
		added("example.com/github", map[string]string{"a.cue": "package github\n#Repos: {}\n", "b.cue": "package github\n#Users: {}\n"}),
	)
	compiler.LoadInternalPackages(named{added("example.com/open", map[string]string{"a.cue": "package open\n{#Inner: {}}\n"}), "open"})
	compile := func(template string) error {
		_, err := compileForValidation(context.Background(), compiler, template)
		return err
	}
	require.NoError(t, compile("import \"example.com/github\"\nx: github.#Repos\ny: github.#Users"))
	require.ErrorContains(t, compile("import \"example.com/github\"\nx: github.#Issues"), "example.com/github has no #Issues (this kind of definition can use #Repos, #Users)")
	require.NoError(t, compile("import \"example.com/open\"\nx: open.#Inner"))
}

// named is a package under a name of its own, packages being kept by name.
type named struct {
	cuexruntime.Package
	name string
}

func (n named) GetName() string { return n.name }
