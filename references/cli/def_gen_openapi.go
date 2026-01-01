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
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/definition/openapigen"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewDefinitionGenOpenAPICommand creates `vela def gen-openapi`, which writes
// composition ComponentDefinitions for the resources of an OpenAPI document.
func NewDefinitionGenOpenAPICommand(_ common.Args, streams util.IOStreams) *cobra.Command {
	var (
		configPath string
		outDir     string
		suggest    bool
		api        string
		namespace  string
	)
	cmd := &cobra.Command{
		Use:   "gen-openapi --spec SPEC (--config CONFIG | --suggest)",
		Args:  cobra.NoArgs,
		Short: "Generate composition definitions from an OpenAPI document.",
		Long: "Generate a CueX Package with one typed function per operation of an OpenAPI 3 document, and one\n" +
			"composition ComponentDefinition per resource and one SourceDefinition per source, calling it.\n" +
			"The config names the create, read, update and delete operations of each resource, how it is\n" +
			"found by name, and what identifies it once created. --suggest proposes a config from the\n" +
			"document's RESTful paths, to edit before generating.",
		Example: "# Propose a config, edit it, then generate\n" +
			"> vela def gen-openapi --spec github.json --suggest --api github > github.yaml\n" +
			"> vela def gen-openapi --spec github.json --config github.yaml -o definitions/",
		Annotations: map[string]string{
			types.TagCommandType:  types.TypeDefGeneration,
			types.TagCommandOrder: "4",
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			specPath, _ := cmd.Flags().GetString("spec")
			doc, err := openapigen.LoadSpec(specPath)
			if err != nil {
				return err
			}
			if suggest {
				if api == "" {
					api = doc.Info.Title
				}
				b, err := yaml.Marshal(openapigen.Suggest(doc, api))
				if err != nil {
					return err
				}
				_, err = streams.Out.Write(b)
				return err
			}
			if configPath == "" {
				return fmt.Errorf("one of --config or --suggest is required")
			}
			cfg, err := openapigen.LoadConfig(configPath)
			if err != nil {
				return err
			}
			defs, err := openapigen.Generate(doc, cfg)
			if err != nil {
				return err
			}
			pkgSrc, err := openapigen.GeneratePackage(doc, cfg)
			if err != nil {
				return err
			}
			pkgObj, err := openapigen.PackageObject(cfg, pkgSrc, namespace)
			if err != nil {
				return err
			}
			tests, err := openapigen.GenerateTests(doc, cfg)
			if err != nil {
				return err
			}
			if err := os.MkdirAll(outDir, 0o750); err != nil {
				return err
			}
			for name, src := range defs {
				if err := os.WriteFile(filepath.Join(outDir, name+".cue"), src, 0o600); err != nil {
					return err
				}
			}
			for name, src := range tests {
				if err := os.WriteFile(filepath.Join(outDir, name+"_test.cue"), src, 0o600); err != nil {
					return err
				}
			}
			if err := os.WriteFile(filepath.Join(outDir, openapigen.PackageFileName(cfg)), pkgObj, 0o600); err != nil {
				return err
			}
			for _, w := range openapigen.Warnings(doc, cfg) {
				streams.Infof("warning: %s\n", w)
			}
			streams.Info(genOpenAPISummary(len(defs), len(tests), cfg.Package.Path, outDir))
			return nil
		},
	}
	cmd.Flags().String("spec", "", "Path to the OpenAPI 3 document (JSON or YAML)")
	cmd.Flags().StringVar(&configPath, "config", "", "Path to the generator config naming each resource's operations")
	cmd.Flags().StringVarP(&outDir, "output", "o", ".", "Directory to write the definitions to")
	cmd.Flags().BoolVar(&suggest, "suggest", false, "Print a proposed config instead of generating")
	cmd.Flags().StringVar(&api, "api", "", "API name for --suggest; the document's title by default")
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "vela-system", "Namespace of the generated Package object")
	_ = cmd.MarkFlagRequired("spec")
	return cmd
}

// genOpenAPISummary reports what gen-openapi wrote, each count with its noun in the right number.
func genOpenAPISummary(defs, tests int, pkg, dir string) string {
	return fmt.Sprintf("wrote %s (components and sources), %s and the %s Package to %s; run vela def test %s\n",
		counted(defs, "definition"), counted(tests, "test"), pkg, dir, dir)
}

func counted(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
