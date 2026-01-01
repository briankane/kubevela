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
	"github.com/spf13/pflag"
	"k8s.io/apiserver/pkg/server"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/kubernetes"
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
	set := newRenderSettings()
	cmd := &cobra.Command{
		Use:          "apiserver",
		Short:        "Serve vela.oam.dev, what each project may use and renders as the project, as an aggregated API",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := server.SetupSignalContext()
			set.apply(ctx)
			restCfg, err := ctrl.GetConfig()
			if err != nil {
				return err
			}
			cli, err := client.New(restCfg, client.Options{Scheme: common.Scheme})
			if err != nil {
				return err
			}
			if err := guardOutboundHTTP(ctx, cli, set.workflow.HTTPDenyConfigTemplateName, resolveControllerNamespace(""), 30*time.Second); err != nil {
				return err
			}
			cs, err := kubernetes.NewForConfig(restCfg)
			if err != nil {
				return err
			}
			registerRendering(ctx, cs)
			return apiserver.Run(ctx, o)
		},
	}
	o.AddFlags(cmd.Flags())
	set.addFlags(cmd.Flags())
	return cmd
}

// renderSettings are the controller's flags that decide what an Application renders to, and whether it is admitted.
type renderSettings struct {
	workflow    *config.WorkflowConfig
	cue         *config.CUEConfig
	helm        *config.HelmConfig
	application *config.ApplicationConfig
	oam         *config.OAMConfig
	resource    *config.ResourceConfig
	webhook     *config.WebhookConfig
}

func newRenderSettings() *renderSettings {
	return &renderSettings{workflow: config.NewWorkflowConfig(), cue: config.NewCUEConfig(), helm: config.NewHelmConfig(),
		application: config.NewApplicationConfig(), oam: config.NewOAMConfig(), resource: config.NewResourceConfig(), webhook: config.NewWebhookConfig()}
}

func (s *renderSettings) addFlags(fs *pflag.FlagSet) {
	s.workflow.AddFlags(fs)
	s.cue.AddFlags(fs)
	s.helm.AddFlags(fs)
	s.application.AddFlags(fs)
	s.oam.AddFlags(fs)
	s.resource.AddFlags(fs)
	s.webhook.AddEvalFlags(fs)
	controller.AddAdmissionFlags(fs)
	utilfeature.DefaultMutableFeatureGate.AddFlag(fs)
}

// apply sets what the flags say, before anything reads it: a CUE compiler is made once, with the settings of its first use.
func (s *renderSettings) apply(ctx context.Context) {
	s.workflow.SyncToWorkflowGlobals()
	s.cue.SyncToCUEGlobals(ctx)
	s.helm.SyncToHelmGlobals(ctx)
	s.application.SyncToApplicationGlobals()
	s.oam.SyncToOAMGlobals()
	s.resource.SyncToResourceGlobals()
	s.webhook.SyncToAdmissionEvalGlobals()
}

// registerRendering wires up what definitions render with, and the readers they read registries and Configs through.
func registerRendering(ctx context.Context, cs kubernetes.Interface) {
	registerRenderers(ctx, cs)
	bootstrapProviderRegistry()
}
