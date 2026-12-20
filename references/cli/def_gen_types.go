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
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	apiextv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"k8s.io/kubectl/pkg/util/i18n"
	"k8s.io/kubectl/pkg/util/templates"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// DefGenTypesOption writes typed kinds from CRDs.
type DefGenTypesOption struct {
	Files     []string
	CRDs      []string
	Version   string
	Lang      string
	Out       string
	GoPackage string
	KtPackage string
	TSImport  string
}

// genTypesExt is the file each language's types are written to, after the
// package name.
var genTypesExt = map[string]string{"go": "_types_gen.go", "ts": ".ts", "py": ".py", "kt": ".kt", "rs": ".rs", "cue": ".cue"}

// Run reads the CRDs, from files and the cluster, writes their kinds and
// names the file.
func (in *DefGenTypesOption) Run(cmd *cobra.Command, c common.Args) error {
	if len(in.Files)+len(in.CRDs) == 0 {
		return fmt.Errorf("no CRDs: name a file with -f or a CRD in the cluster with --crd")
	}
	ext, ok := genTypesExt[in.Lang]
	if !ok {
		return fmt.Errorf("no SDK for %q: go, ts, py, kt, rs or cue", in.Lang)
	}
	var src bytes.Buffer
	for _, f := range in.Files {
		b, err := os.ReadFile(filepath.Clean(f))
		if err != nil {
			return err
		}
		src.WriteString("\n---\n")
		src.Write(b)
	}
	if len(in.CRDs) > 0 {
		cli, err := c.GetClient()
		if err != nil {
			return err
		}
		for _, name := range in.CRDs {
			b, err := crdYAML(cmd.Context(), cli, name)
			if err != nil {
				return err
			}
			src.WriteString("\n---\n")
			src.Write(b)
		}
	}
	name, code, err := structured.GenerateCRDSDK(in.Lang, src.Bytes(), in.Version,
		structured.PackageSDK{GoPackage: in.GoPackage, KtPackage: in.KtPackage, TSImport: in.TSImport})
	if err != nil {
		return err
	}
	if in.GoPackage != "" {
		name = in.GoPackage
	}
	file := filepath.Join(in.Out, name+ext)
	if err := os.MkdirAll(in.Out, 0o750); err != nil {
		return err
	}
	if err := os.WriteFile(file, []byte(code), 0o600); err != nil {
		return err
	}
	cmd.Printf("wrote %s: %s\n", file, in.Lang)
	return nil
}

// crdYAML is the CRD the cluster has by name, as YAML.
func crdYAML(ctx context.Context, cli client.Client, name string) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var crd apiextv1.CustomResourceDefinition
	if err := cli.Get(ctx, client.ObjectKey{Name: name}, &crd); err != nil {
		return nil, fmt.Errorf("reading CRD %s: %w", name, err)
	}
	crd.APIVersion, crd.Kind = apiextv1.SchemeGroupVersion.String(), "CustomResourceDefinition"
	return yaml.Marshal(&crd)
}

var (
	defGenTypesLong = templates.LongDesc(i18n.T(`
		Generate typed kinds from CustomResourceDefinitions.

		Each kind a CRD declares becomes a type in TypeScript, Go, Python,
		Kotlin or Rust, typed as the SDKs' own Kubernetes types are, with a
		constructor that sets its apiVersion and kind; or a CUE package of
		closed definitions for definitions written in CUE. CRDs are read from
		YAML files, or from the cluster by name. Each is read at --version, or
		at the version it stores.`))

	defGenTypesExample = templates.Examples(i18n.T(`
		# Go types for cert-manager's Certificate, from the cluster
		vela def gen-types --crd certificates.cert-manager.io --lang go -o internal/certmanager

		# TypeScript types from a CRD file, importing the SDK from a path
		vela def gen-types -f widget-crd.yaml --lang ts --ts-import ../sdk/ts -o gen/

		# Python, at a version other than the stored one
		vela def gen-types -f widget-crd.yaml --version v1alpha1 --lang py -o gen/

		# Kotlin, also usable from Java
		vela def gen-types -f widget-crd.yaml --lang kt --kt-package com.acme.widgets -o src/com/acme/widgets

		# Rust, a module of a crate depending on vela-definitions
		vela def gen-types -f widget-crd.yaml --lang rs -o src/

		# A CUE package, for definitions written in CUE
		vela def gen-types -f widget-crd.yaml --lang cue -o widgets/`))
)

// NewDefinitionGenTypesCommand is the `vela def gen-types` command.
func NewDefinitionGenTypesCommand(c common.Args) *cobra.Command {
	opt := &DefGenTypesOption{Lang: "go", Out: "."}
	cmd := &cobra.Command{
		Use:     "gen-types",
		Short:   i18n.T("Generate typed kinds from CustomResourceDefinitions."),
		Long:    defGenTypesLong,
		Example: defGenTypesExample,
		Annotations: map[string]string{
			types.TagCommandType:  types.TypeDefGeneration,
			types.TagCommandOrder: "6",
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return opt.Run(cmd, c)
		},
	}
	cmd.Flags().StringSliceVarP(&opt.Files, "file", "f", nil, "a CRD's YAML file; a file may hold several")
	cmd.Flags().StringSliceVar(&opt.CRDs, "crd", nil, "a CRD in the cluster, by name (certificates.cert-manager.io)")
	cmd.Flags().StringVar(&opt.Version, "version", "", "the version to read each CRD at; the one it stores by default")
	cmd.Flags().StringVar(&opt.Lang, "lang", opt.Lang, "go, ts, py, kt, rs or cue")
	cmd.Flags().StringVarP(&opt.Out, "output", "o", opt.Out, "the directory to write to")
	cmd.Flags().StringVar(&opt.GoPackage, "go-package", "", "the Go or CUE package name; the group's first label by default")
	cmd.Flags().StringVar(&opt.KtPackage, "kt-package", "", "the Kotlin package to write the types in")
	cmd.Flags().StringVar(&opt.TSImport, "ts-import", "", "where TypeScript imports the SDK from")
	return cmd
}
