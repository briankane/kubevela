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
	"context"
	"fmt"
	"io"
	"strings"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/cue/cuex/providers/guardedhttp"
	velaconfigreader "github.com/oam-dev/kubevela/pkg/cue/cuex/providers/velaconfig/reader"
	"github.com/oam-dev/kubevela/pkg/registry"
)

// planCompositions is dry-run's hook for compositions: each is planned
// against what the cluster recorded for it, sending reads and showing, not
// sending, what would change. With asJSON the plans are written as
// terraform show -json's resource_changes and nothing else.
func planCompositions(ctx context.Context, cli client.Client, asJSON bool) func(io.Writer, *v1beta1.Application, []string) error {
	return func(w io.Writer, app *v1beta1.Application, names []string) error {
		// A request naming a Config for its credentials reads it from the cluster.
		registry.RegisterAs[guardedhttp.CredentialResolver](velaconfigreader.Credentials{Client: cli})
		plans, err := application.PlanApplication(ctx, cli, app, nil)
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
			_, err = fmt.Fprintln(w, string(b))
			return err
		}
		writeCompositionPlans(w, app.Name, names, plans)
		return nil
	}
}

var planSigns = map[string]string{
	composition.ActionCreate: "+", composition.ActionUpdate: "~",
	composition.ActionDelete: "-", composition.ActionForget: "!",
}

// writeCompositionPlans writes the plans as YAML comments, one section per
// composition in names, so the output still applies as manifests: one line
// per change with its calls, the annotation pinning the composition to it,
// then a section for compositions no longer asked for and a summary.
func writeCompositionPlans(w io.Writer, app string, names []string, plans []application.ComponentPlan) {
	byComponent := map[string][]application.ComponentPlan{}
	for _, p := range plans {
		byComponent[p.Component] = append(byComponent[p.Component], p)
	}
	counts := map[string]int{}
	// comp names the composition a section pins; empty for those no longer asked for.
	section := func(title, comp string, plans []application.ComponentPlan) {
		_, _ = fmt.Fprintf(w, "---\n# Application(%s) -- %s\n---\n\n", app, title)
		pins := map[string]*composition.PlanResult{}
		for _, p := range plans {
			writeChanges(w, "# ", app, p.Plan, counts)
			if len(p.Plan.Changes) > 0 {
				pins[p.Cluster] = p.Plan
			}
		}
		if len(pins) == 0 {
			_, _ = fmt.Fprintln(w, "#   No changes.")
		} else if comp != "" {
			_, _ = fmt.Fprintf(w, "# To pin %s to this plan, annotate the application:\n#   %s%s: %q\n", comp, composition.AnnotationPlanPrefix, comp, composition.PlanAnnotation(pins))
		}
		_, _ = fmt.Fprintln(w)
	}
	for _, name := range names {
		section(fmt.Sprintf("Composition(%s)", name), name, byComponent[name])
	}
	if gone := byComponent[""]; len(gone) > 0 {
		section("Compositions no longer asked for", "", gone)
	}
	_, _ = fmt.Fprintf(w, "# Compositions: %d to create, %d to update, %d to delete, %d to forget.\n",
		counts[composition.ActionCreate], counts[composition.ActionUpdate], counts[composition.ActionDelete], counts[composition.ActionForget])
}

// writeChanges writes one plan's changes, its calls under each, and what it
// cannot know until after apply, each line after prefix.
func writeChanges(w io.Writer, prefix, app string, plan *composition.PlanResult, counts map[string]int) {
	for _, c := range plan.Changes {
		counts[c.Action]++
		line := fmt.Sprintf("%s  %s %s (%s)", prefix, planSigns[c.Action], composition.Address(app, c), c.Type)
		if len(c.Fields) > 0 {
			line += ": " + strings.Join(c.Fields, ", ")
		}
		if c.Action == composition.ActionForget {
			line += ": the drift policy keeps it, only its record goes"
		}
		_, _ = fmt.Fprintln(w, line)
		for _, call := range c.Calls {
			_, _ = fmt.Fprintf(w, "%s      %s %s\n", prefix, call.Method, call.URL)
		}
	}
	for _, wait := range plan.Waiting {
		path, why, _ := strings.Cut(wait, ": ")
		_, _ = fmt.Fprintf(w, "%s  ? %s.%s: %s\n", prefix, app, strings.ReplaceAll(path, "/", "."), why)
	}
}
