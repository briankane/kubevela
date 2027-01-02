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
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/application"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewRevisionDiffCommand says what differs between two revisions of an application.
func NewRevisionDiffCommand(c common.Args) *cobra.Command {
	cmd := &cobra.Command{Use: "diff [app] [from] [to]", Short: "Show what differs between two revisions of an application.",
		Long: "Show what differs between two revisions of an application, each given as its number or the version it was published as. With one " +
			"it is compared with the application as it is now, and with none the one that runs is compared with the newest other one. Two revisions can also differ in the " +
			"definitions they were deployed with. What a value was and is now is left out: --values shows them, but for those whose name says " +
			"that they are secret, and with (long) for one that does not fit a line.",
		Example: "vela revision diff shop\nvela revision diff shop v2\nvela revision diff shop v2 v3 --values",
		Args:    usageArgs(cobra.MaximumNArgs(3)),
	}
	addNamespaceAndEnvArg(cmd)
	addFleetOutputFlag(cmd)
	values := cmd.Flags().Bool("values", false, "show what each value was and is")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		r := NewUI(util.IOStreams{In: cmd.InOrStdin(), Out: cmd.OutOrStdout(), ErrOut: cmd.ErrOrStderr()})
		if len(args) == 0 && !r.Interactive() || slices.Contains(args, "") {
			return ui.Usagef("say which application: %s <app> [from] [to]", cmd.CommandPath())
		}
		return diffRevisions(contextOf(cmd), r, cmd, c, args, *values)
	}
	return cmd
}

func diffRevisions(ctx context.Context, r *ui.UI, cmd *cobra.Command, c common.Args, args []string, values bool) error {
	hub, err := c.GetClient()
	if err != nil {
		return err
	}
	ns, err := operationNamespace(cmd, c)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		list := &v1beta1.ApplicationList{}
		if err := hub.List(ctx, list, client.InNamespace(ns)); err != nil {
			return notPermitted(err)
		}
		of := make([]ui.Option, len(list.Items))
		for i, app := range list.Items {
			of[i] = ui.Option{Value: app.Name}
		}
		name, err := r.Pick(ctx, "application", "", of)
		if err != nil {
			return err
		}
		args = []string{name}
	}
	name := args[0]
	reader := newRevisionReader(c, hub)
	revs, err := application.GetSortedAppRevisions(ctx, reader, name, ns)
	if err != nil {
		return notPermitted(err)
	}
	if len(revs) == 0 {
		return fmt.Errorf("application %s in %s has no revisions", name, ns)
	}
	var from, to *v1beta1.ApplicationRevision
	switch {
	case len(args) > 1:
		if from, err = revisionOf(name, revs, args[1]); err != nil {
			return err
		}
	case len(revs) == 1:
		return fmt.Errorf("application %s has one revision, %s: %s %s %s compares it with the application as it is now", name, revs[0].Name, cmd.CommandPath(), name, shortRevision(name, revs[0].Name))
	default:
		var again bool
		if from, to, again, err = lastTwo(ctx, hub, client.ObjectKey{Namespace: ns, Name: name}, revs); err != nil {
			return err
		}
		if again {
			r.Notef("%s runs %s again, an earlier revision.", name, calledRevision(to))
		}
	}
	if len(args) > 2 {
		if to, err = revisionOf(name, revs, args[2]); err != nil {
			return err
		}
	}
	for _, rev := range []*v1beta1.ApplicationRevision{from, to} {
		if rev != nil && rev.Spec.DecodeError() != nil {
			return rev.Spec.DecodeError()
		}
	}
	h := &hiding{as: map[string]string{}}
	changes, with := []fleet.SpecChange{}, "the application as it is now"
	if to != nil {
		with = calledRevision(to)
		changes = append(changes, h.changes(from.Spec.Application.Spec, to.Spec.Application.Spec, values)...)
		changes = append(changes, besides(from, to)...)
	} else {
		app := &v1beta1.Application{}
		err := hub.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, app)
		if kerrors.IsNotFound(err) {
			return fmt.Errorf("there is no application %s in %s now: give two of its revisions", name, ns)
		}
		if err != nil {
			return notPermitted(err)
		}
		changes = append(changes, h.changes(from.Spec.Application.Spec, app.Spec, values)...)
	}
	r.Notef("From %s to %s", calledRevision(from), with)
	if to != nil && reader.withoutCode {
		r.Notef("Changes to definitions are left out: you may not read their code.")
	}
	table := changeTable(changes, values)
	table.Empty = "Nothing differs."
	return r.Print(cmd.Flag("output").Value.String(), changes, table)
}

// lastTwo are the newest of revs, which has two at least, and the one that runs. again is whether the one that runs is an
// earlier one: an application that goes back to what it was gets no new revision.
func lastTwo(ctx context.Context, hub client.Reader, app client.ObjectKey, revs []v1beta1.ApplicationRevision) (from, to *v1beta1.ApplicationRevision, again bool, err error) {
	from, to = &revs[len(revs)-2], &revs[len(revs)-1]
	is := &v1beta1.Application{}
	if err := hub.Get(ctx, app, is); err != nil {
		if kerrors.IsNotFound(err) {
			return from, to, false, nil
		}
		return nil, nil, false, notPermitted(err)
	}
	if is.Status.LatestRevision == nil || is.Status.LatestRevision.Name == to.Name {
		return from, to, false, nil
	}
	i := slices.IndexFunc(revs, func(r v1beta1.ApplicationRevision) bool { return r.Name == is.Status.LatestRevision.Name })
	if i < 0 {
		return from, to, false, nil
	}
	return to, &revs[i], true, nil
}

func shortRevision(app, name string) string { return strings.TrimPrefix(name, app+"-") }

func calledRevision(rev *v1beta1.ApplicationRevision) string {
	if version := oam.GetPublishVersion(rev); version != "" {
		return fmt.Sprintf("%s (%s)", rev.Name, version)
	}
	return rev.Name
}

// revisionOf is the revision of app that given names: v2, 2, shop-v2, or the version it was published as.
func revisionOf(app string, revs []v1beta1.ApplicationRevision, given string) (*v1beta1.ApplicationRevision, error) {
	for i := range revs {
		short := shortRevision(app, revs[i].Name)
		if given == revs[i].Name || given == short || "v"+given == short {
			return &revs[i], nil
		}
	}
	// The newest, where a version was published more than once.
	for i := range slices.Backward(revs) {
		if oam.GetPublishVersion(&revs[i]) == given {
			return &revs[i], nil
		}
	}
	return nil, fmt.Errorf("application %s has no revision %s: see vela revision list %s", app, given, app)
}

// besides is what differs between two revisions other than their Applications: the policies and workflow of their own that
// those name, and the definitions they were deployed with.
func besides(from, to *v1beta1.ApplicationRevision) []fleet.SpecChange {
	var out []fleet.SpecChange
	a, b := from.Spec, to.Spec
	out = append(out, differing("shared policies", "", a.Policies, b.Policies)...)
	if !sameJSON(a.Workflow, b.Workflow) {
		out = append(out, fleet.SpecChange{Section: "shared workflow", Kind: "changed"})
	}
	out = append(out, differing("definitions", "component", specsOf(a.ComponentDefinitions), specsOf(b.ComponentDefinitions))...)
	out = append(out, differing("definitions", "trait", specsOf(a.TraitDefinitions), specsOf(b.TraitDefinitions))...)
	out = append(out, differing("definitions", "policy", specsOf(a.PolicyDefinitions), specsOf(b.PolicyDefinitions))...)
	out = append(out, differing("definitions", "workflow step", specsOf(a.WorkflowStepDefinitions), specsOf(b.WorkflowStepDefinitions))...)
	return append(out, differing("definitions", "source", specsOf(a.SourceDefinitions), specsOf(b.SourceDefinitions))...)
}

// specsOf are the specs of definitions, since their metadata changes with no change to what they do.
func specsOf[T any](defs map[string]T) map[string]any {
	out := map[string]any{}
	for name, d := range defs {
		var of struct {
			Spec any `json:"spec"`
		}
		if raw, err := json.Marshal(d); err == nil && json.Unmarshal(raw, &of) == nil {
			out[name] = of.Spec
		}
	}
	return out
}

func differing[T any](section, what string, a, b map[string]T) []fleet.SpecChange {
	all := maps.Clone(a)
	if all == nil {
		all = map[string]T{}
	}
	maps.Copy(all, b)
	var out []fleet.SpecChange
	for _, name := range slices.Sorted(maps.Keys(all)) {
		was, had := a[name]
		is, has := b[name]
		change := fleet.SpecChange{Section: section, Name: strings.TrimSpace(what + " " + name), Kind: "changed"}
		switch {
		case !had:
			change.Kind = "added"
		case !has:
			change.Kind = "removed"
		case sameJSON(was, is):
			continue
		}
		out = append(out, change)
	}
	return out
}

// hiding keeps the values whose names say that they are secret out of what is shown. Each is told apart from the others
// until then, so that one that changed is still said to have.
type hiding struct{ as map[string]string }

var hiddenValue = regexp.MustCompile(`\(hidden #\d+\)`)

func (h *hiding) changes(was, is any, values bool) []fleet.SpecChange {
	out := fleet.SpecChanges(h.hide(was), h.hide(is), values)
	for i := range out {
		for j := range out[i].Fields {
			f := &out[i].Fields[j]
			f.From, f.To = shownHidden(f.From), shownHidden(f.To)
		}
	}
	return out
}

func shownHidden(v any) any {
	if s, ok := v.(string); ok {
		return hiddenValue.ReplaceAllString(s, "(hidden)")
	}
	return v
}

func (h *hiding) hide(spec any) any {
	raw, _ := json.Marshal(spec)
	var out any
	_ = json.Unmarshal(raw, &out)
	return h.in(out, false)
}

func (h *hiding) in(v any, secret bool) any {
	switch v := v.(type) {
	case map[string]any:
		// An environment variable and its like have the name beside the value.
		called, _ := v["name"].(string)
		for k, x := range v {
			v[k] = h.in(x, secretFlag.MatchString(k) || k == "value" && secretFlag.MatchString(called))
		}
	case []any:
		for i, x := range v {
			v[i] = h.in(x, secret)
		}
	case nil:
	default:
		if secret {
			key := fmt.Sprintf("%T %v", v, v)
			if h.as[key] == "" {
				h.as[key] = fmt.Sprintf("(hidden #%d)", len(h.as)+1)
			}
			return h.as[key]
		}
	}
	return v
}
