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
	"context"
	"time"

	"github.com/spf13/cobra"
	"k8s.io/apiserver/pkg/server"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/cmd/core/app/config"
	"github.com/oam-dev/kubevela/pkg/apiserver"
	"github.com/oam-dev/kubevela/pkg/controller"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// newAPIServerCommand is `vela-core apiserver`: vela.oam.dev, in its own Deployment, so the API's availability does
// not follow the controller's restarts or leader changes (KEP-2.38).
func newAPIServerCommand() *cobra.Command {
	o := apiserver.NewOptions()
	workflow, cue := config.NewWorkflowConfig(), config.NewCUEConfig()
	cmd := &cobra.Command{
		Use:          "apiserver",
		Short:        "Serve vela.oam.dev, what each project may use and renders as the project, as an aggregated API",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := server.SetupSignalContext()
			workflow.SyncToWorkflowGlobals()
			cue.SyncToCUEGlobals(ctx)
			restCfg, err := ctrl.GetConfig()
			if err != nil {
				return err
			}
			cli, err := client.New(restCfg, client.Options{Scheme: common.Scheme})
			if err != nil {
				return err
			}
			if err := prepareRenders(ctx, cli, workflow.HTTPDenyConfigTemplateName); err != nil {
				return err
			}
			return apiserver.Run(ctx, o)
		},
	}
	o.AddFlags(cmd.Flags())
	// A render makes the calls a reconcile would, within the same bounds.
	workflow.AddFlags(cmd.Flags())
	cue.AddFlags(cmd.Flags())
	controller.AddAdmissionFlags(cmd.Flags())
	utilfeature.DefaultMutableFeatureGate.AddFlag(cmd.Flags())
	return cmd
}

// prepareRenders gives a render what a reconcile has: what reads Configs and registries for a definition, and the bounds
// on what it may call.
func prepareRenders(ctx context.Context, cli client.Reader, denyTemplate string) error {
	bootstrapProviderRegistry()
	return guardOutboundHTTP(ctx, cli, denyTemplate, resolveControllerNamespace(""), 30*time.Second)
}
