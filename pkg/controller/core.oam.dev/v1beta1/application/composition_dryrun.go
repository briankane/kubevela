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
package application

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/composition"
)

// DryRunCompositions is a dry-run's hook for compositions (dryrun.Option's
// Compositions): each is previewed against what the cluster recorded for it,
// sending reads and showing, not sending, what would change. With asJSON the
// changes are written as WriteCompositionChanges does and nothing else. The
// caller registers how a Config, and its credentials, are read.
func DryRunCompositions(ctx context.Context, cli client.Client, asJSON bool) func(io.Writer, *v1beta1.Application, []string) error {
	return func(w io.Writer, app *v1beta1.Application, names []string) error {
		plans, err := PlanApplication(ctx, cli, app, nil)
		if err != nil {
			return err
		}
		if asJSON {
			return WriteCompositionChanges(w, app.Name, plans)
		}
		WriteCompositionPlans(w, app.Name, names, plans)
		return nil
	}
}

// ErrPreviewIncomplete says a part failed, so what it would do is not known.
var ErrPreviewIncomplete = errors.New("the preview is incomplete")

// WriteCompositionChanges writes what plans would change as terraform show
// -json's resource_changes, for policy checks. It returns ErrPreviewIncomplete,
// having written what is known, where a part failed: a check that passed on the
// rest would pass on what nobody saw. A part waiting its turn is no failure.
func WriteCompositionChanges(w io.Writer, app string, plans []ComponentPlan) error {
	results := make([]*composition.PlanResult, 0, len(plans))
	var failed []string
	for _, p := range plans {
		results = append(results, p.Plan)
		failed = append(failed, p.Plan.Errors...)
	}
	b, err := composition.TerraformJSON(app, results...)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, string(b)); err != nil {
		return err
	}
	if len(failed) > 0 {
		return fmt.Errorf("%w: %s", ErrPreviewIncomplete, strings.Join(failed, "; "))
	}
	return nil
}

var planSigns = map[string]string{
	composition.ActionCreate: "+", composition.ActionUpdate: "~",
	composition.ActionDelete: "-", composition.ActionForget: "!",
}

// WriteCompositionPlans writes the plans as YAML comments, one section per
// composition in names, so the output still applies as manifests: one line
// per change with its calls, then a section for compositions no longer
// asked for and a summary.
func WriteCompositionPlans(w io.Writer, app string, names []string, plans []ComponentPlan) {
	byComponent := map[string][]ComponentPlan{}
	for _, p := range plans {
		byComponent[p.Component] = append(byComponent[p.Component], p)
	}
	counts, unplanned := map[string]int{}, 0
	section := func(title string, plans []ComponentPlan) {
		_, _ = fmt.Fprintf(w, "---\n# Application(%s) -- %s\n---\n\n", app, title)
		changed := false
		for _, p := range plans {
			WriteChanges(w, "# ", app, p.Plan, counts)
			unplanned += len(p.Plan.Unplanned())
			changed = changed || len(p.Plan.Changes) > 0 || len(p.Plan.Waiting) > 0 || len(p.Plan.Migrations) > 0 || len(p.Plan.Removals) > 0
		}
		if !changed {
			_, _ = fmt.Fprintln(w, "#   No changes.")
		}
		_, _ = fmt.Fprintln(w)
	}
	for _, name := range names {
		section(fmt.Sprintf("Composition(%s)", name), byComponent[name])
	}
	if gone := byComponent[""]; len(gone) > 0 {
		section("Compositions no longer asked for", gone)
	}
	_, _ = fmt.Fprintf(w, "# Compositions: %d to create, %d to update, %d to delete, %d to forget.\n",
		counts[composition.ActionCreate], counts[composition.ActionUpdate], counts[composition.ActionDelete], counts[composition.ActionForget])
	if unplanned > 0 {
		parts := "parts"
		if unplanned == 1 {
			parts = "part"
		}
		_, _ = fmt.Fprintf(w, "# Incomplete: %d %s could not be previewed, so more may change.\n", unplanned, parts)
	}
}

// WriteChanges writes one plan's changes, its calls under each, and what it
// cannot know until after apply, each line after prefix.
func WriteChanges(w io.Writer, prefix, app string, plan *composition.PlanResult, counts map[string]int) {
	for _, m := range plan.Migrations {
		by := "an Operation"
		if m.Template != "" {
			by += " of " + m.Template
		}
		_, _ = fmt.Fprintf(w, "%s  > %s is migrated from %s to %s first, by %s\n", prefix, composition.Address(app, composition.Change{Path: m.Path, Cluster: m.Cluster}), m.From, m.To, by)
	}
	for _, r := range plan.Removals {
		part := fmt.Sprintf("%s  > %s (%s)", prefix, composition.Address(app, composition.Change{Path: r.Path, Cluster: r.Cluster}), r.Type)
		if r.Refused != "" {
			_, _ = fmt.Fprintf(w, "%s stays: %s\n", part, r.Refused)
			continue
		}
		_, _ = fmt.Fprintf(w, "%s goes once an Operation of %s has run\n", part, r.Template)
	}
	for _, c := range plan.Changes {
		counts[c.Action]++
		line := fmt.Sprintf("%s  %s %s (%s)", prefix, planSigns[c.Action], composition.Address(app, c), c.Type)
		if len(c.Fields) > 0 {
			line += ": " + strings.Join(c.Fields, ", ")
		}
		if c.Action == composition.ActionForget {
			keeps := c.Reason
			if keeps == "" {
				keeps = "the drift policy keeps it"
			}
			line += ": " + keeps + ", only its record goes"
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
