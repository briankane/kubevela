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
	"io"
	"os"

	"github.com/kubevela/pkg/cue/cuex"
	"github.com/spf13/cobra"

	pkgaddon "github.com/oam-dev/kubevela/pkg/addon"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewCrateAddonCommand returns the vela crate addon command.
func NewCrateAddonCommand(_ common.Args, ioStreams cmdutil.IOStreams) *cobra.Command {
	return &cobra.Command{
		Use:   "addon <document> <dir>",
		Short: "Write the addon an SDK's addon document describes.",
		Long: "Write the addon an SDK's addon document describes into dir: metadata.yaml, parameter.cue from its " +
			"crates' install parameters, and each crate under crates/. The document is read from a file, or - for stdin.",
		Example: "  go run ./acme-web -addon | vela crate addon - ./addons/acme-web",
		Args:    cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			// The document is read offline: its packages are its own, never the cluster's.
			cuex.EnableExternalPackageForDefaultCompiler = false
			var data []byte
			var err error
			if args[0] == "-" {
				data, err = io.ReadAll(cmd.InOrStdin())
			} else {
				data, err = os.ReadFile(args[0])
			}
			if err != nil {
				return err
			}
			if err := pkgaddon.WriteDocumentDir(data, args[1]); err != nil {
				return err
			}
			ioStreams.Infof("wrote addon to %s\n", args[1])
			return nil
		},
	}
}
