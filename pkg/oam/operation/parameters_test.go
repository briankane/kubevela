/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
)

func TestResolveParameters(t *testing.T) {
	const schema = `import "strings"

parameter: {
	// +usage=How long to keep it
	days:    *30 | int & >0
	bucket:  string & strings.MinRunes(3)
	verify?: bool
	nested?: {level: int}
	labels?: [string]: string
	extra?: {...}
}`
	for name, tc := range map[string]struct {
		cue, given string
		want       map[string]interface{}
		refused    string
	}{
		"defaults are filled in":                    {cue: schema, given: `{"bucket":"backups"}`, want: map[string]interface{}{"days": int64(30), "bucket": "backups"}},
		"a value replaces its default":              {cue: schema, given: `{"bucket":"backups","days":7}`, want: map[string]interface{}{"days": int64(7), "bucket": "backups"}},
		"a required one left out":                   {cue: schema, given: `{}`, refused: "bucket: "},
		"no parameters at all, one required":        {cue: schema, refused: "bucket: "},
		"the wrong type":                            {cue: schema, given: `{"bucket":"backups","days":"7"}`, refused: `days: "7" is not allowed: it takes *30 | int & >0`},
		"out of bounds":                             {cue: schema, given: `{"bucket":"backups","days":0}`, refused: `days: 0 is not allowed: it takes *30 | int & >0`},
		"none of the choices":                       {cue: `parameter: at: {to: *"eu" | "us"}`, given: `{"at":{"to":"mars"}}`, refused: `at.to: "mars" is not allowed: it takes *"eu" | "us"`},
		"a key that is not declared":                {cue: schema, given: `{"bucket":"backups","dayz":7}`, refused: "dayz: field not allowed"},
		"a nested key that is not declared":         {cue: schema, given: `{"bucket":"backups","nested":{"level":1,"lvl":2}}`, refused: "nested.lvl: field not allowed"},
		"an open struct and a map take any key":     {cue: schema, given: `{"bucket":"backups","labels":{"a":"b"},"extra":{"z":1}}`, want: map[string]interface{}{"days": int64(30), "bucket": "backups", "labels": map[string]interface{}{"a": "b"}, "extra": map[string]interface{}{"z": int64(1)}}},
		"no schema and nothing given":               {},
		"no schema takes no parameters":             {given: `{"days":7}`, refused: "the template takes no parameters, but was given days"},
		"not an object":                             {cue: schema, given: `[1]`, refused: "parameters are not an object"},
		"a value is data, never CUE":                {cue: `parameter: {a: string}`, given: `{"a":"\"} , b: {"}`, want: map[string]interface{}{"a": `"} , b: {`}},
		"a schema that takes no parameters is fine": {cue: `parameter: {}`, given: `{}`, want: map[string]interface{}{}},
	} {
		t.Run(name, func(t *testing.T) {
			var declared *v2alpha1.OperationTemplateParameters
			if tc.cue != "" {
				declared = &v2alpha1.OperationTemplateParameters{CUE: tc.cue}
			}
			var given *runtime.RawExtension
			if tc.given != "" {
				given = &runtime.RawExtension{Raw: []byte(tc.given)}
			}
			got, err := ResolveParameters(declared, given)
			if tc.refused != "" {
				require.ErrorContains(t, err, tc.refused)
				require.NotContains(t, err.Error(), closedParameter)
				require.NotContains(t, err.Error(), "disjunction")
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestCheckParameters(t *testing.T) {
	require.NoError(t, CheckParameters(nil))
	require.NoError(t, CheckParameters(&v2alpha1.OperationTemplateParameters{CUE: "parameter: {a: string}"}))
	for cue, why := range map[string]string{
		"parameter: {a: strin}": "does not compile",
		"parameter: {":          "does not compile",
		"params: {a: string}":   "declares no parameter block",
		"parameter: string":     "as a struct",
		"import \"vela/kube\"\nparameter: {a: kube.#Get}": "does not compile",
	} {
		require.ErrorContains(t, CheckParameters(&v2alpha1.OperationTemplateParameters{CUE: cue}), why, cue)
	}
}

func TestCheckTargetKind(t *testing.T) {
	app := &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: "app"}
	web := &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetComponent, Application: "app", Name: "web"}
	require.NoError(t, CheckTargetKind(v2alpha1.OperationAttachScopeNone, nil))
	require.NoError(t, CheckTargetKind(v2alpha1.OperationAttachScopeApplication, app))
	require.NoError(t, CheckTargetKind(v2alpha1.OperationAttachScopeComponent, web))
	require.ErrorContains(t, CheckTargetKind(v2alpha1.OperationAttachScopeNone, app), "must be omitted")
	require.ErrorContains(t, CheckTargetKind(v2alpha1.OperationAttachScopeComponent, nil), "is required")
	require.ErrorContains(t, CheckTargetKind(v2alpha1.OperationAttachScopeComponent, app), "cannot be invoked against a target of kind")
	require.ErrorContains(t, CheckTargetKind(v2alpha1.OperationAttachScopeApplication, web), "cannot be invoked against a target of kind")
}

func TestMatchComponent(t *testing.T) {
	components := []common.ApplicationComponent{{Name: "web", Type: "webservice"}, {Name: "db", Type: "postgres"}}
	c, err := MatchComponent("app", components, "db", &v2alpha1.OperationAttach{})
	require.NoError(t, err)
	require.Equal(t, "postgres", c.Type)
	_, err = MatchComponent("app", components, "db", &v2alpha1.OperationAttach{AllowedComponentTypes: []string{"postgres"}})
	require.NoError(t, err)
	_, err = MatchComponent("app", components, "web", &v2alpha1.OperationAttach{AllowedComponentTypes: []string{"postgres"}})
	require.ErrorContains(t, err, `does not allow component type "webservice"`)
	_, err = MatchComponent("app", components, "cache", &v2alpha1.OperationAttach{})
	require.ErrorContains(t, err, `component "cache" not found in application "app"`)
}
