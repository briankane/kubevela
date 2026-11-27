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

// Command acme-web is the acme-web crate written with the Go SDK. It prints
// the crate document, or with -addon the addon that installs it. It reads
// the crate's package from naming.cue in the working directory.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/oam-dev/kubevela/pkg/definition/sdk"
	"github.com/oam-dev/kubevela/pkg/definition/sdk/crates/acme-web/go/naming"
	"github.com/oam-dev/kubevela/pkg/definition/sdk/source"
)

// install is what an install of acme-web sets: the settings its workloads read.
func install() ([]byte, error) {
	return sdk.ComponentDefinition{
		Name:        "install",
		Description: "The settings every acme-web workload reads.",
		Params: sdk.Decl(sdk.Obj{
			{"team", sdk.String().Describe("The team that owns the platform").Default("platform")},
			{"tier", sdk.String().Describe("The service tier").Default("standard")},
		}),
		Workload: sdk.Obj{
			{"type", "autodetects.core.oam.dev"},
			{"resource", sdk.NewConfigMap(sdk.Obj{
				{"metadata", sdk.Obj{{"name", "acme-web-settings"}}},
				{"data", sdk.Obj{{"team", sdk.P("team")}, {"tier", sdk.P("tier")}}},
			})},
		},
	}.Publish()
}

// webService is a Deployment labelled with its owner's name, from the
// crate's own naming package. line is the API line it is a member of.
func webService(line string) ([]byte, error) {
	ctx := sdk.Ctx()
	owner := naming.NamingName.Hidden("owner")
	labels := sdk.Obj{{"app.oam.dev/component", ctx.Get("name")}}
	params := sdk.Obj{
		{"image", sdk.String().Describe("Image to run")},
		{"team", sdk.String().Describe("The team that owns it").Default("platform")},
	}
	spec := sdk.Obj{
		{"selector", sdk.Obj{{"matchLabels", labels}}},
		{"template", sdk.Obj{
			{"metadata", sdk.Obj{{"labels", labels}}},
			{"spec", sdk.Obj{{"containers", sdk.Arr{sdk.Obj{
				{"name", ctx.Get("name")},
				{"image", sdk.P("image")},
			}}}}},
		}},
	}
	if line == "v2" {
		params = append(params, sdk.KV{"replicas", sdk.Int().Describe("How many to run").Default(1)})
		spec = append(spec, sdk.KV{"replicas", sdk.P("replicas")})
	}
	return sdk.ComponentDefinition{
		Name:        "web-service",
		Imports:     []string{"acme-web/v1/naming"},
		Description: "A web service, named for the team that owns it.",
		Params:      sdk.Decl(params),
		More: sdk.Obj{
			{owner, sdk.Call(naming.NamingName, naming.NamingNameParams{
				Team: sdk.As[string](sdk.P("team")),
				App:  sdk.As[string](ctx.Get("name")),
			})},
		},
		Workload: sdk.Obj{
			{"type", "deployments.apps"},
			{"resource", sdk.Obj{
				{"apiVersion", "apps/v1"},
				{"kind", "Deployment"},
				{"metadata", sdk.Obj{{"labels", sdk.Obj{
					{"acme.com/owner", owner.Returns().Name()},
					{"acme.com/line", line},
				}}}},
				{"spec", spec},
			}},
		},
	}.Publish()
}

// scaler sets how many a workload runs.
func scaler() ([]byte, error) {
	return sdk.TraitDefinition{
		Name:        "scaler",
		Description: "Sets how many replicas a web service runs.",
		AppliesTo:   sdk.Arr{"deployments.apps"},
		Params: sdk.Decl(sdk.Obj{
			{"replicas", sdk.Int().Describe("How many to run").Default(1)},
		}),
		Patch: sdk.Obj{{"spec", sdk.Obj{{"replicas", sdk.P("replicas")}}}},
	}.Publish()
}

// v2Enabled holds while a ConfigMap in the crate's namespace switches v2 on.
func v2Enabled() ([]byte, error) {
	ctx := sdk.Ctx()
	flags := source.KubeList.Hidden("flags")
	items := sdk.Hidden("items")
	return sdk.SourceDefinition{
		Name:        "enabled",
		Imports:     []string{"vela/kube"},
		Description: "Whether acme-web's v2 line is switched on.",
		Schema:      sdk.Obj{{"enabled", sdk.BoolType}},
		Storage:     sdk.Obj{{"storageTTL", "30s"}, {"onStaleFailure", "use-stale"}},
		Run: sdk.Obj{
			{flags, sdk.Call(source.KubeList, source.KubeListParams{
				Resource: sdk.As[source.KubeListParamsResource](sdk.Obj{{"apiVersion", "v1"}, {"kind", "ConfigMap"}}),
				Filter: source.KubeListParamsFilter{
					Namespace:      sdk.As[string](ctx.Get("namespace")),
					MatchingLabels: sdk.As[map[string]any](sdk.Obj{{"acme.com/flags", "acme-web"}, {"acme.com/enable-v2", "true"}}),
				},
			})},
			// A list matching nothing may hold no items at all.
			{items, sdk.OneOf(sdk.Arr{}).Default(flags.Returns().Get("items"))},
			{"output", sdk.Obj{{"enabled", sdk.Gt(sdk.Len(items), 0)}}},
		},
	}.Publish()
}

func acmeWeb() (*sdk.Crate, error) {
	pkg, err := os.ReadFile("naming.cue")
	if err != nil {
		return nil, err
	}
	c := &sdk.Crate{Name: "acme-web", Version: "0.1.0", Description: "Web services for Acme, named by team."}
	c.Install(install())
	c.Line("v1").
		Package("naming", map[string]string{"naming.cue": string(pkg)}).
		Definition(webService("v1")).
		Definition(scaler()).
		Resource(map[string]any{
			"apiVersion": "v1", "kind": "ConfigMap",
			"metadata": map[string]any{"name": "acme-web-v1-info"},
			"data":     map[string]any{"line": "v1"},
		})
	c.Line("v2").
		EnabledWhen(v2Enabled()).
		Definition(webService("v2"))
	return c, nil
}

func main() {
	addon := flag.Bool("addon", false, "print the addon that installs the crate")
	flag.Parse()
	c, err := acmeWeb()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var doc []byte
	if *addon {
		doc, err = sdk.Addon{Name: "acme-web", Version: "0.1.0", Description: "Installs the acme-web crate.", Crates: []*sdk.Crate{c}}.Publish()
	} else {
		doc, err = c.Publish()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(string(doc))
}
