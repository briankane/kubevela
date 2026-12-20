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
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
	velaconfigreader "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig/reader"
	"github.com/oam-dev/kubevela/pkg/registry"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewPlanCommand creates the `plan` command.
func NewPlanCommand(c common.Args, order string, ioStreams cmdutil.IOStreams) *cobra.Command {
	var file string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "plan -f APP",
		Short: "Show what applying an application would change through its compositions.",
		Long: "Plan each composition component of an application against what the cluster has recorded for it:\n" +
			"what it would create, update (and which fields) and delete, by part, changing nothing. Reads are\n" +
			"sent; a call that would change something is shown, not sent. A plain part is shown when its\n" +
			"inputs change. --json writes terraform show -json's resource_changes shape.\n\n" +
			"Each component's plan has a hash. Setting the annotation the plan prints pins the component to\n" +
			"that plan: the controller then holds it, changing nothing, while what it would change differs.",
		Example: "> vela plan -f app.yaml\n> vela plan -f app.yaml --json | conftest test -",
		Annotations: map[string]string{
			types.TagCommandType:  types.TypeApp,
			types.TagCommandOrder: order,
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if file == "" {
				return fmt.Errorf("-f names the application file")
			}
			app, err := readApplicationFromFile(file)
			if err != nil {
				return err
			}
			if app.Namespace == "" {
				if app.Namespace, err = GetFlagNamespace(cmd, c); err != nil {
					return err
				}
			}
			cli, err := c.GetClient()
			if err != nil {
				return err
			}
			// A request naming a Config for its credentials reads it from the cluster.
			registry.RegisterAs[guardedhttp.CredentialResolver](velaconfigreader.Credentials{Client: cli})
			plans, err := application.PlanApplication(cmd.Context(), cli, app, nil)
			if err != nil {
				return err
			}
			if asJSON {
				results := make([]*composition.PlanResult, 0, len(plans))
				for _, p := range plans {
					results = append(results, p.Plan)
				}
				b, err := composition.TerraformJSON(app.Name, results...)
				if err != nil {
					return err
				}
				_, err = fmt.Fprintln(ioStreams.Out, string(b))
				return err
			}
			writePlan(ioStreams.Out, app.Name, plans)
			return nil
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "The application file to plan.")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Write the plan as terraform show -json's resource_changes.")
	addNamespaceAndEnvArg(cmd)
	return cmd
}

var planSigns = map[string]string{
	composition.ActionCreate: "+", composition.ActionUpdate: "~",
	composition.ActionDelete: "-", composition.ActionForget: "!",
}

// writePlan writes the plans for a reader: one line per change, the
// calls under it, then a summary and the annotations approving them.
func writePlan(w io.Writer, app string, plans []application.ComponentPlan) {
	counts := map[string]int{}
	approvals := map[string]map[string]*composition.PlanResult{}
	for _, p := range plans {
		for _, c := range p.Plan.Changes {
			counts[c.Action]++
			line := fmt.Sprintf("  %s %s (%s)", planSigns[c.Action], composition.Address(app, c), c.Type)
			if len(c.Fields) > 0 {
				line += ": " + strings.Join(c.Fields, ", ")
			}
			if c.Action == composition.ActionForget {
				line += ": the drift policy keeps it, only its record goes"
			}
			_, _ = fmt.Fprintln(w, line)
			for _, call := range c.Calls {
				_, _ = fmt.Fprintf(w, "      %s %s\n", call.Method, call.URL)
			}
		}
		for _, wait := range p.Plan.Waiting {
			path, why, _ := strings.Cut(wait, ": ")
			_, _ = fmt.Fprintf(w, "  ? %s.%s: %s\n", app, strings.ReplaceAll(path, "/", "."), why)
		}
		if p.Component != "" && len(p.Plan.Changes) > 0 {
			if approvals[p.Component] == nil {
				approvals[p.Component] = map[string]*composition.PlanResult{}
			}
			approvals[p.Component][p.Cluster] = p.Plan
		}
	}
	_, _ = fmt.Fprintf(w, "Plan: %d to create, %d to update, %d to delete, %d to forget.\n",
		counts[composition.ActionCreate], counts[composition.ActionUpdate], counts[composition.ActionDelete], counts[composition.ActionForget])
	if len(approvals) == 0 {
		return
	}
	comps := make([]string, 0, len(approvals))
	for c := range approvals {
		comps = append(comps, c)
	}
	sort.Strings(comps)
	_, _ = fmt.Fprintln(w, "\nTo apply only this plan, annotate the application:")
	for _, c := range comps {
		_, _ = fmt.Fprintf(w, "  %s%s: %q\n", composition.AnnotationPlanPrefix, c, composition.PlanAnnotation(approvals[c]))
	}
}
