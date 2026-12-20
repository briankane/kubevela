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
	"strings"

	"github.com/spf13/cobra"
	"k8s.io/kubectl/pkg/util/i18n"
	"k8s.io/kubectl/pkg/util/templates"

	velacmd "github.com/oam-dev/kubevela/pkg/cmd"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
)

// CueXGenOption writes a package's SDK bindings.
type CueXGenOption struct {
	Package   string
	Path      string
	Lang      string
	Out       string
	GoPackage string
	KtPackage string
	TSImport  string
}

// Run writes the bindings and names the file.
func (in *CueXGenOption) Run(cmd *cobra.Command) error {
	path, src, err := structured.ReadPackage(in.Package, in.Path)
	if err != nil {
		return err
	}
	code, err := structured.GeneratePackageSDK(in.Lang, path, src, structured.PackageSDK{GoPackage: in.GoPackage, KtPackage: in.KtPackage, TSImport: in.TSImport})
	if err != nil {
		return err
	}
	name := path[strings.LastIndex(path, "/")+1:]
	file := filepath.Join(in.Out, name+map[string]string{"ts": ".ts", "go": "_gen.go", "py": ".py", "kt": ".kt", "rs": ".rs"}[in.Lang])
	if err := os.MkdirAll(in.Out, 0o750); err != nil {
		return err
	}
	if err := os.WriteFile(file, []byte(code), 0o600); err != nil {
		return err
	}
	cmd.Println(fmt.Sprintf("wrote %s: %s for %s", file, in.Lang, path))
	return nil
}

var (
	cuexGenLong = templates.LongDesc(i18n.T(`
		Generate typed SDK bindings for a CueX package.

		Each function of the package becomes a typed action: what its $params
		takes and its $returns gives, in TypeScript, Go, Python, Kotlin or Rust, for
		definitions written with the KubeVela SDKs. The package is read from a
		Package object's YAML, or from .cue files with --path naming the
		import path they are imported as.`))

	cuexGenExample = templates.Examples(i18n.T(`
		# TypeScript bindings for a Package, importing the SDK from a path
		vela cuex gen -f naming-package.yaml --lang ts --ts-import ../sdk/ts -o gen/

		# Go bindings for a directory of .cue files imported as acme.com/naming
		vela cuex gen -f ./naming --path acme.com/naming --lang go -o internal/naming

		# Python bindings
		vela cuex gen -f naming-package.yaml --lang py -o gen/

		# Kotlin bindings, also usable from Java
		vela cuex gen -f naming-package.yaml --lang kt --kt-package com.acme.naming -o src/com/acme/naming

		# Rust bindings, a module of a crate depending on vela-definitions
		vela cuex gen -f naming-package.yaml --lang rs -o src/`))
)

// NewCueXGenCommand `vela cuex gen` command
func NewCueXGenCommand(f velacmd.Factory) *cobra.Command {
	opt := &CueXGenOption{Lang: "ts", Out: "."}
	cmd := &cobra.Command{
		Use:     "gen",
		Short:   i18n.T("Generate typed SDK bindings for a CueX package."),
		Long:    cuexGenLong,
		Example: cuexGenExample,
		RunE: func(cmd *cobra.Command, args []string) error {
			return opt.Run(cmd)
		},
	}
	cmd.Flags().StringVarP(&opt.Package, "file", "f", "", "a Package object's YAML, a .cue file, or a directory of them")
	cmd.Flags().StringVar(&opt.Path, "path", "", "the import path, for .cue files")
	cmd.Flags().StringVar(&opt.Lang, "lang", opt.Lang, "ts, go, py, kt or rs")
	cmd.Flags().StringVarP(&opt.Out, "output", "o", opt.Out, "the directory to write to")
	cmd.Flags().StringVar(&opt.GoPackage, "go-package", "", "the Go package name; the import path's last segment by default")
	cmd.Flags().StringVar(&opt.KtPackage, "kt-package", "", "the Kotlin package to write the bindings in")
	cmd.Flags().StringVar(&opt.TSImport, "ts-import", "", "where TypeScript imports the SDK from")
	_ = cmd.MarkFlagRequired("file")
	return velacmd.NewCommandBuilder(f, cmd).
		WithResponsiveWriter().
		Build()
}
