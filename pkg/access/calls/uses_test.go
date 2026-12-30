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

package calls_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/calls"
)

func externalPackage(name, path string, templates map[string]string) cuev1alpha1.Package {
	return cuev1alpha1.Package{ObjectMeta: metav1.ObjectMeta{Namespace: "vela-system", Name: name},
		Spec: cuev1alpha1.PackageSpec{Path: path, Provider: &cuev1alpha1.Provider{Endpoint: "https://example.com", Protocol: "http"}, Templates: templates}}
}

// What a template uses is named as a render's check names it, so a save and a render never disagree.
func TestUses(t *testing.T) {
	lib := calls.NewLibrary([]cuev1alpha1.Package{
		externalPackage("github", "example.com/github", map[string]string{
			"repos.cue": "package github\n#Repos: {\n#do: \"repos\"\n#provider: \"github\"\n#effect: \"list\"\n$params: {}\n}\n#Mine: #Repos & {$params: {mine: true}}\n",
			"other.cue": "package github\n#Ours: #Mine\n",
		}),
		externalPackage("wrap", "example.com/wrap", map[string]string{
			"wrap.cue": "package wrap\nimport \"vela/kube\"\n#Save: kube.#Apply & {}\n#See: {keep?: _\nseen: kube.#Get\nif keep != _|_ {kept: kube.#Apply}}\n",
		}),
	})
	for name, tc := range map[string]struct {
		template string
		want     []string
	}{
		"none":                                    {`output: {kind: "ConfigMap"}`, nil},
		"one, as it is":                           {"import \"vela/kube\"\nx: kube.#Apply & {$params: {}}", []string{"vela/kube.#Apply"}},
		"one made of another":                     {"import \"vela/http\"\nx: http.#Get & {$params: {url: \"u\"}}", []string{"vela/http.#Do (through vela/http.#Get)"}},
		"under an alias":                          {"import h \"vela/http\"\nx: h.#Do", []string{"vela/http.#Do"}},
		"a named import":                          {"import \"vela/http:http\"\nx: http.#Do", []string{"vela/http.#Do"}},
		"twice is once":                           {"import \"vela/kube\"\nx: kube.#Apply\ny: kube.#Apply", []string{"vela/kube.#Apply"}},
		"in a branch":                             {"import \"vela/kube\"\nparameter: on: bool\nif parameter.on {x: kube.#Apply & {}}", []string{"vela/kube.#Apply"}},
		"in a loop":                               {"import \"vela/kube\"\nx: [for i in [1] {kube.#Apply & {}}]", []string{"vela/kube.#Apply"}},
		"pure computation":                        {"import \"vela/base64\"\nx: base64.#Encode & {$params: \"a\"}", nil},
		"what a call returns":                     {"import \"vela/http\"\nx: (http.#Do & {$params: {url: \"u\"}}).$returns", []string{"vela/http.#Do"}},
		"only the shape of its answer":            {"import \"vela/http\"\nx: http.#Do.$returns", nil},
		"a field called as a package":             {"import \"vela/kube\"\ny: kube.#Get\nx: {kube: {#Apply: 1}, z: kube.#Apply}", []string{"vela/kube.#Get"}},
		"no import, written out":                  {"x: {#do: \"apply\", #provider: \"kube\", $params: {}}", []string{"vela/kube.#Apply"}},
		"one its package has not":                 {"x: {#do: \"nuke\", #provider: \"kube\"}", []string{"vela/kube.#nuke"}},
		"CUE's own packages":                      {"import \"strings\"\nx: strings.ToUpper(\"a\")", nil},
		"an added package":                        {"import \"example.com/github\"\nx: github.#Repos", []string{"example.com/github.#Repos"}},
		"across its files":                        {"import \"example.com/github\"\nx: github.#Ours", []string{"example.com/github.#Repos (through example.com/github.#Ours)"}},
		"what an added package imports":           {"import \"example.com/wrap\"\nx: wrap.#Save", []string{"vela/kube.#Apply (through example.com/wrap.#Save)"}},
		"not what a package does only when asked": {"import \"example.com/wrap\"\nx: wrap.#See", []string{"vela/kube.#Get (through example.com/wrap.#See)"}},
		"does not parse":                          {"x: {", nil},
	} {
		t.Run(name, func(t *testing.T) {
			var got []string
			for _, u := range lib.Uses("trait", tc.template) {
				got = append(got, u.String())
			}
			require.Equal(t, tc.want, got)
		})
	}
}

func TestLacks(t *testing.T) {
	prev := access.AccessMode
	t.Cleanup(func() { access.AccessMode = prev })
	c := hub()
	check := &calls.Check{Reader: c, Decider: access.Local{Reader: c}}
	uses := []calls.Use{{Function: "vela/echo.#Get"}, {Function: "vela/echo.#Put", Through: "vela/echo.#Save"}, {Function: "vela/echo.#Wipe"}}
	for name, tc := range map[string]struct {
		ns   string
		mode access.Mode
		want string
	}{
		"a project's, all of them at once": {"payments-api", access.ModeEnforce, "project payments/api may not use vela/echo.#Put (through vela/echo.#Save), vela/echo.#Wipe: ask an admin of its Tenant for access"},
		"asked in audit too":               {"payments-api", access.ModeAudit, "project payments/api may not use vela/echo.#Put (through vela/echo.#Save), vela/echo.#Wipe: ask an admin of its Tenant for access"},
		"a Tenant's":                       {"vela-tenant-payments", access.ModeEnforce, "Tenant payments may not use vela/echo.#Put (through vela/echo.#Save), vela/echo.#Wipe: ask a hub admin for access"},
		"the hub's":                        {"vela-system", access.ModeEnforce, ""},
		"no project's":                     {"plain", access.ModeEnforce, ""},
		"off":                              {"payments-api", access.ModeOff, ""},
	} {
		t.Run(name, func(t *testing.T) {
			access.AccessMode = tc.mode
			got, err := check.Lacks(context.Background(), tc.ns, uses)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
	access.AccessMode = access.ModeEnforce
	got, err := check.Lacks(context.Background(), "payments-api", uses[:1])
	require.NoError(t, err)
	require.Empty(t, got, "it may use every one")
}

// vela/http is one package to a component and another to a workflow step, and each render's check says its own name.
func TestUsesAreNamedAsTheKindsCompilerNamesThem(t *testing.T) {
	lib := calls.NewLibrary(nil)
	get := "import \"vela/http\"\nx: http.#Get & {$params: {url: \"u\"}}"
	require.Equal(t, "[vela/http.#Do (through vela/http.#Get)]", fmt.Sprint(lib.Uses("source", get)))
	step := "import \"vela/http\"\nx: http.#HTTPGet & {$params: {url: \"u\"}}"
	require.Equal(t, "[vela/http.#HTTPDo (through vela/http.#HTTPGet)]", fmt.Sprint(lib.Uses("workflowstep", step)))
	require.Equal(t, "[vela/http.#Do (through vela/http.#Get)]", fmt.Sprint(lib.Uses("workflowstep", get)), "one its own package has not is named by the package that has it")
}

// A composition reads and writes with its own compiler's packages, not a rendered component's.
func TestACompositionsUses(t *testing.T) {
	template := `import (
	"vela/composition"
	"vela/config"
	"vela/http"
)
parameter: name: string
#read: seen: composition.#Observe & {#get: http.#Get & {$params: url: "u"}, desired: {}}
#apply: {
	creds: config.#ReadConfig & {$params: {name: "c", namespace: "n"}}
	made: http.#Post & {$params: url: "u"}
	kept: composition.#Record & {$params: {}}
}`
	require.Equal(t, "[vela/http.#Do (through vela/http.#Get) vela/config.#ReadConfig]", fmt.Sprint(calls.NewLibrary(nil).Uses(calls.KindOf("component", "composition"), template)))
	require.Equal(t, v1alpha1.LocalDefinitionKind("component"), calls.KindOf("component", ""))
}
