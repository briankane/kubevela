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
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/spf13/cobra"

	pkgaddon "github.com/oam-dev/kubevela/pkg/addon"
	"github.com/oam-dev/kubevela/pkg/definition/structured"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// addonLangDirs are the directories an addon's code is written to, by --lang.
var addonLangDirs = map[string]string{"go": "go", "typescript": "ts", "python": "py", "kotlin": "kt", "rust": "rs"}

// NewCrateDecompileCommand returns the vela crate decompile command.
func NewCrateDecompileCommand(_ common.Args, ioStreams cmdutil.IOStreams) *cobra.Command {
	var langs []string
	var tsSDK, ktPackage string
	cmd := &cobra.Command{
		Use:   "decompile <addon dir> <out dir>",
		Short: "Write an addon as a program in each SDK.",
		Long: "Write the addon in addon dir as a program in each SDK, under out dir by language: go/, ts/, py/, " +
			"kt/ and rs/. Each program prints the addon's document, which vela crate addon writes back as an addon.",
		Example: "  vela crate decompile ./addons/cert-manager ./cert-manager-code\n" +
			"  vela crate decompile ./addons/fluxcd ./fluxcd-code --lang go,python",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			// The addon is read offline: its packages are its own, never the cluster's.
			cuex.EnableExternalPackageForDefaultCompiler = false
			dirs := map[string]bool{}
			for _, l := range langs {
				d, ok := addonLangDirs[l]
				if !ok {
					return fmt.Errorf("--lang %s: want one of go, typescript, python, kotlin, rust", l)
				}
				dirs[d] = true
			}
			doc, warnings, err := pkgaddon.ReadDocumentDir(os.DirFS(args[0]))
			if err != nil {
				return err
			}
			for _, w := range warnings {
				ioStreams.Infof("warning: %s\n", w)
			}
			bindings, err := packageBindings()
			if err != nil {
				return err
			}
			if ktPackage == "" {
				ktPackage = "addon" + regexp.MustCompile(`[^a-z0-9]`).ReplaceAllString(strings.ToLower(filepath.Base(filepath.Clean(args[0]))), "")
			}
			code, err := structured.DecompileAddon(doc, bindings, structured.CrateLayout{Package: ktPackage, TSRoot: strings.TrimSuffix(tsSDK, "/")})
			if err != nil {
				return err
			}
			paths := make([]string, 0, len(code.Files))
			for p := range code.Files {
				if lang, _, _ := strings.Cut(p, "/"); len(dirs) == 0 || dirs[lang] {
					paths = append(paths, p)
				}
			}
			sort.Strings(paths)
			for _, p := range paths {
				src := []byte(code.Files[p])
				if strings.HasSuffix(p, ".go") {
					if src, err = format.Source(src); err != nil {
						return fmt.Errorf("%s: %w", p, err)
					}
				}
				out := filepath.Join(args[1], p)
				if err := os.MkdirAll(filepath.Dir(out), 0o750); err != nil {
					return err
				}
				if err := os.WriteFile(out, src, 0o600); err != nil {
					return err
				}
			}
			ioStreams.Infof("wrote %d files to %s", len(paths), args[1])
			if n := len(code.Raw); n > 0 {
				ioStreams.Infof(", %d parts as CUE through the raw escape", n)
			}
			ioStreams.Infof("\n")
			return nil
		},
	}
	cmd.Flags().StringSliceVar(&langs, "lang", nil, "languages to write: go, typescript, python, kotlin, rust (default all)")
	cmd.Flags().StringVar(&tsSDK, "ts-sdk", "../../ts", "the TypeScript SDK's directory, relative to the written ts/")
	cmd.Flags().StringVar(&ktPackage, "kt-package", "", "the Kotlin package (default addon<name>)")
	return cmd
}
