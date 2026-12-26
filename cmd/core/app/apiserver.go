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

package app

import (
	"github.com/spf13/cobra"
	"k8s.io/apiserver/pkg/server"
	utilfeature "k8s.io/apiserver/pkg/util/feature"

	"github.com/oam-dev/kubevela/pkg/apiserver"
	"github.com/oam-dev/kubevela/pkg/controller"
)

// newAPIServerCommand is `vela-core apiserver`: vela.oam.dev, in its own Deployment, so the API's availability does
// not follow the controller's restarts or leader changes (KEP-2.38).
func newAPIServerCommand() *cobra.Command {
	o := apiserver.NewOptions()
	cmd := &cobra.Command{
		Use:          "apiserver",
		Short:        "Serve vela.oam.dev, what each project may use and renders as the project, as an aggregated API",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return apiserver.Run(server.SetupSignalContext(), o)
		},
	}
	o.AddFlags(cmd.Flags())
	controller.AddAdmissionFlags(cmd.Flags())
	utilfeature.DefaultMutableFeatureGate.AddFlag(cmd.Flags())
	return cmd
}
