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
	"testing"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/stretchr/testify/require"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	featuregatetesting "k8s.io/component-base/featuregate/testing"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/features"
)

func compositionDef(typ v1beta1.ComponentType, tmpl, health string) *v1beta1.ComponentDefinition {
	cd := &v1beta1.ComponentDefinition{Spec: v1beta1.ComponentDefinitionSpec{
		Type:      typ,
		Schematic: &common.Schematic{CUE: &common.CUE{Template: tmpl}},
	}}
	if health != "" {
		cd.Spec.Status = &common.Status{HealthPolicy: health}
	}
	return cd
}

const okComposition = `import "vela/composition"

parameter: {name: string}
#apply: {
	d: composition.#Diff & {$params: {desired: {n: parameter.name}, live: {}}}
	outputs: {}
	errs: []
}
#read: {interval: "5m", keep: {}, outputs: {}, exists: true, drift: []}
#delete: {errs: []}
`

func TestValidateComposition(t *testing.T) {
	previous := cuex.EnableExternalPackageForDefaultCompiler
	cuex.EnableExternalPackageForDefaultCompiler = false
	t.Cleanup(func() { cuex.EnableExternalPackageForDefaultCompiler = previous })

	cases := map[string]struct {
		gate   bool
		def    *v1beta1.ComponentDefinition
		refuse string
	}{
		"a composition":                  {gate: true, def: compositionDef(v1beta1.ComponentTypeComposition, okComposition, "isHealth: context.observed.exists\nfailed: false")},
		"gate off":                       {gate: false, def: compositionDef(v1beta1.ComponentTypeComposition, okComposition, ""), refuse: "compositions need the EnableCompositions feature gate"},
		"no #apply":                      {gate: true, def: compositionDef(v1beta1.ComponentTypeComposition, "parameter: {}\n#read: {}", ""), refuse: "a composition needs #apply"},
		"output beside #apply":           {gate: true, def: compositionDef(v1beta1.ComponentTypeComposition, "parameter: {}\n#apply: {errs: []}\noutput: {kind: \"x\"}", ""), refuse: "a composition has #apply instead of output; remove output"},
		"outputs beside #apply":          {gate: true, def: compositionDef(v1beta1.ComponentTypeComposition, "parameter: {}\n#apply: {errs: []}\noutputs: {}", ""), refuse: "a composition has #apply instead of outputs; remove outputs"},
		"#read not a struct":             {gate: true, def: compositionDef(v1beta1.ComponentTypeComposition, "parameter: {}\n#apply: {errs: []}\n#read: \"x\"", ""), refuse: "#read must be a struct"},
		"#delete not a struct":           {gate: true, def: compositionDef(v1beta1.ComponentTypeComposition, "parameter: {}\n#apply: {errs: []}\n#delete: 3", ""), refuse: "#delete must be a struct"},
		"failed not a bool":              {gate: true, def: compositionDef(v1beta1.ComponentTypeComposition, okComposition, "isHealth: true\nfailed: \"no\""), refuse: "healthPolicy's failed must be a bool"},
		"an unknown import":              {gate: true, def: compositionDef(v1beta1.ComponentTypeComposition, "import \"vela/nope\"\nparameter: {}\n#apply: {x: nope.#X, errs: []}", ""), refuse: "vela/nope"},
		"untyped #apply":                 {gate: true, def: compositionDef("", "parameter: {}\n#apply: {errs: []}", ""), refuse: `#apply makes this a composition; set attributes: type: "composition"`},
		"untyped #delete":                {gate: false, def: compositionDef("", "parameter: {}\noutput: {}\n#delete: {}", ""), refuse: `#delete makes this a composition; set attributes: type: "composition"`},
		"an ordinary component":          {gate: false, def: compositionDef("", "parameter: {}\noutput: {kind: \"x\"}", "")},
		"a composition with no template": {gate: true, def: &v1beta1.ComponentDefinition{Spec: v1beta1.ComponentDefinitionSpec{Type: v1beta1.ComponentTypeComposition}}, refuse: "a composition needs a CUE template"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			featuregatetesting.SetFeatureGateDuringTest(t, utilfeature.DefaultMutableFeatureGate, features.EnableCompositions, tc.gate)
			err := ValidateComposition(context.Background(), tc.def)
			if tc.refuse == "" {
				require.NoError(t, err)
				return
			}
			require.ErrorContains(t, err, tc.refuse)
		})
	}
}
