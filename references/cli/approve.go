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
	"io"

	"github.com/spf13/cobra"
	ktypes "k8s.io/apimachinery/pkg/types"

	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewApproveCommand creates the `approve` command.
func NewApproveCommand(c common.Args, order string, ioStreams cmdutil.IOStreams) *cobra.Command {
	var cluster, planned string
	cmd := &cobra.Command{
		Use:   "approve APP COMPONENT",
		Short: "Approve the plan a composition component is held on.",
		Long: "A composition component pinned to an approved plan is held, changing nothing, while what it would\n" +
			"change differs from that plan; vela status shows what it would change. Approving pins it to that\n" +
			"plan, and the controller applies it on its next reconcile. --planned approves only if the held\n" +
			"plan's hash is still the one given, so what was read is what is approved.",
		Example: "> vela approve shop orders\n> vela approve shop orders --cluster east --planned ea6bc72b693bc54d",
		Args:    cobra.ExactArgs(2),
		Annotations: map[string]string{
			types.TagCommandType:  types.TypeApp,
			types.TagCommandOrder: order,
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			namespace, err := GetFlagNamespace(cmd, c)
			if err != nil {
				return err
			}
			if namespace == "" {
				if namespace, err = GetNamespaceFromEnv(cmd, c); err != nil {
					return err
				}
			}
			cli, err := c.GetClient()
			if err != nil {
				return err
			}
			held, err := application.ApproveHeldPlan(cmd.Context(), cli, ktypes.NamespacedName{Namespace: namespace, Name: args[0]}, args[1], cluster, planned)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintf(ioStreams.Out, "Approved %s at %s (%s): the controller applies it on its next reconcile.\n", held.Component, held.Cluster, held.Planned)
			application.WriteChanges(ioStreams.Out, "", args[0], &composition.PlanResult{Changes: held.Changes, Waiting: held.Waiting}, map[string]int{})
			return nil
		},
	}
	cmd.Flags().StringVar(&cluster, "cluster", "", "The cluster whose plan to approve, needed when the component is held on more than one.")
	cmd.Flags().StringVar(&planned, "planned", "", "Approve only if the held plan's hash is still this one.")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// printHeldPlans writes the plans the application's compositions are held on,
// with how to approve each; nothing when none are held.
func printHeldPlans(w io.Writer, plans []application.HeldPlan, app string) {
	if len(plans) == 0 {
		return
	}
	_, _ = fmt.Fprintf(w, "Waiting for approval:\n\n")
	for _, p := range plans {
		_, _ = fmt.Fprintf(w, "  %s at %s (planned %s, approved %s)\n", p.Component, p.Cluster, p.Planned, orNone(p.Approved))
		application.WriteChanges(w, "  ", app, &composition.PlanResult{Changes: p.Changes, Waiting: p.Waiting}, map[string]int{})
		_, _ = fmt.Fprintf(w, "    Approve with: vela approve %s %s --cluster %s --planned %s\n\n", app, p.Component, p.Cluster, p.Planned)
	}
}

func orNone(hash string) string {
	if hash == "" {
		return "no changes"
	}
	return hash
}
