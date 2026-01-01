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
	"strings"

	"github.com/spf13/cobra"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

type sharedCommands struct{ specCommands }

// NewClusterSharedCommand groups the commands for shared infrastructure.
func NewClusterSharedCommand(c common.Args, ioStreams util.IOStreams) *cobra.Command {
	s := sharedCommands{specCommands{fleetCommands{args: c, streams: ioStreams}, fleet.KindShared}}
	cmd := &cobra.Command{
		Use:   "shared",
		Short: "Manage infrastructure that several clusters use.",
		Long: "Manage shared infrastructure, such as a region's VPC. It is set up once, on the hub, and clusters and pools that name it read its outputs. " +
			"To approve, restart or end its workflow: vela cluster plane <verb> <name> --shared.",
		Example: "vela cluster shared ls\nvela cluster shared show vpc-eu\nvela cluster shared create -f vpc-eu.yaml",
		Args:    usageArgs(cobra.NoArgs),
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(s.list(), s.show(), s.create(), s.edit(), s.remove(), s.trigger())
	return cmd
}

func sharedHealth(s *fleet.Shared) string {
	if h := s.Status.Health; h != nil && h.Status != "" {
		return h.Status
	}
	if len(s.Status.Planes) > 0 && s.Status.Planes[0].Phase != "" {
		return string(s.Status.Planes[0].Phase)
	}
	return "Unknown"
}

func sharedMessage(s *fleet.Shared) string {
	if len(s.Status.Planes) > 0 && s.Status.Planes[0].Message != "" {
		return s.Status.Planes[0].Message
	}
	if h := s.Status.Health; h != nil {
		return h.Message
	}
	return ""
}

func usersText(all []fleet.SharedUser) string {
	out := make([]string, len(all))
	for i, u := range all {
		out[i] = u.String()
	}
	return strings.Join(out, ", ")
}

func (c sharedCommands) list() *cobra.Command {
	cmd := &cobra.Command{Use: "list", Aliases: []string{"ls"}, Short: "List shared infrastructure.", Example: "vela cluster shared list -A", Args: usageArgs(cobra.NoArgs)}
	addFleetOutputFlag(cmd)
	addAllNamespacesFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, _ []string) error {
		f, err := fleet.Load(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		all := f.ShowAllShared()
		empty := "There is no shared infrastructure."
		if r.ns != "" {
			empty = "There is no shared infrastructure in " + r.ns + "."
		}
		table := ui.Table{Columns: []string{"NAME", "STATUS", "USED BY", "AGE", "MESSAGE"}, Empty: empty}
		for _, s := range all {
			s.Cluster = s.WithoutOutputs()
			table.Rows = append(table.Rows, []string{s.Metadata.Name, sharedHealth(s), usersText(s.UsedBy), timeSince(s.Metadata.CreationTimestamp), sharedMessage(s)})
		}
		return r.Print(r.output, all, r.withNamespaces(table, func(i int) string { return all[i].Metadata.Namespace }))
	})
}

// sharedShown is shared infrastructure, with what was asked for of it. What was not asked for is nil, and left out.
type sharedShown struct {
	*fleet.Shared `json:",inline"`

	Resources []fleet.PlaneResource `json:"resources,omitzero"`
	Reads     []fleet.PlaneFlow     `json:"reads,omitzero"`
}

func (c sharedCommands) show() *cobra.Command {
	cmd := c.verb("show [name]", "Show shared infrastructure: its health, what it is made of and what uses it.",
		"Show how shared infrastructure is, what it sets up and what uses it. No value that it is given, or that it gives, is shown, since it can be a password.",
		"vela cluster shared show vpc-eu\nvela cluster shared show vpc-eu --resources\nvela cluster shared show vpc-eu --tree")
	resources := cmd.Flags().Bool("resources", false, "show what it made, read from the hub")
	tree := cmd.Flags().Bool("tree", false, "show what reads it")
	addFleetOutputFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		name, err := r.pickSpec(ctx, c.kind, args, "show")
		if err != nil {
			return err
		}
		f, err := fleet.Load(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		sc, err := f.FindShared(r.ns, name)
		if err != nil {
			return err
		}
		out := sharedShown{Shared: f.ShowShared(sc)}
		out.Cluster = out.WithoutOutputs()
		if *resources {
			if out.Resources, err = fleet.Resources(ctx, r.hub, sc); err != nil {
				return err
			}
		}
		if *tree {
			out.Reads = readsAround(f, sc)
		}
		if r.output != ui.FormatTable {
			return r.Print(r.output, out, ui.Table{})
		}
		if !*resources && !*tree {
			return r.showShared(out.Shared)
		}
		if *resources {
			if table := resourceRows(out.Resources); len(table.Rows) == 0 {
				r.Notef("It has made nothing.")
			} else if err := r.section("Resources", table); err != nil {
				return err
			}
		}
		if *tree {
			_, _ = fmt.Fprint(r.Out, "\n"+util.SanitizeTerminal(clusterTree(clusterShown{Cluster: out.Cluster, Reads: out.Reads})))
		}
		return nil
	}, c.needsName("show"))
}

func (r *fleetRun) showShared(s *fleet.Shared) error {
	deleting, deleted := "", "its resources are deleted"
	if s.Metadata.Deleting {
		deleting = "it is being deleted"
	}
	if s.DeletionPolicy == v1beta1.SharedDeletionPolicyOrphan {
		deleted = "its resources are kept"
	}
	r.facts([][2]string{{"Name", s.Metadata.Name}, {"Deleting", deleting}, {"Status", sharedHealth(s)}, {"Message", sharedMessage(s)}, {"Used by", usersText(s.UsedBy)},
		{"Namespace", s.Plane.Namespace}, {"When deleted", deleted}})
	status := ui.Table{Columns: []string{"COMPONENT", "STATUS", "MESSAGE"}}
	for _, p := range s.Status.Planes {
		for _, x := range p.Components {
			status.Rows = append(status.Rows, []string{x.Name, string(x.Phase), x.Message})
		}
	}
	return r.sections(append(append([]section{{"Status", status}}, planeSections(s.Plane)...), section{"Shared infrastructure", sharedRows(s.Spec.Shared, s.Status.Shared)}))
}

const newSharedFile = `apiVersion: core.oam.dev/v1beta1
kind: SharedInfrastructure
metadata:
  name: %s
  namespace: %s
spec:
  # What becomes of its resources once it is deleted: delete or orphan.
  deletionPolicy: delete
  plane:
    components:
    - name: network
      type: helmchart
      properties: {}
    # What clusters read as $(context.shared.<name>.<output>).
    outputs: []
`

func (c sharedCommands) create() *cobra.Command {
	c.writing("create", c.resource())
	cmd := c.verb("create [name]", "Create shared infrastructure.", "Create shared infrastructure, in $EDITOR or from a file. It is set up on the hub at once.",
		"vela cluster shared create vpc-eu\nvela cluster shared create -f vpc-eu.yaml --yes")
	file := addFileFlag(cmd, "the whole SharedInfrastructure")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		if *file != "" {
			return r.createFrom(ctx, c.kind, args, *file)
		}
		name, err := r.newName(ctx, args)
		if err != nil {
			return err
		}
		if err := r.may(fleetNeed("create", c.resource(), r.ns, "")); err != nil {
			return err
		}
		made, err := r.inEditor(ctx, name, fmt.Sprintf(newSharedFile, name, r.ns), func(raw []byte) error {
			to, err := r.readSpec(c.kind, name, raw)
			if err != nil {
				return err
			}
			return r.createSpec(ctx, c.kind, to.Metadata, to.is)
		})
		if err == nil && !made {
			r.Notef("Nothing is created.")
		}
		return err
	}, notEmpty(cmd, flagFile), c.needsFile("create", file))
}

func (c sharedCommands) edit() *cobra.Command {
	c.writing("update", c.resource())
	cmd := c.verb("edit [name]", "Change shared infrastructure.",
		"Change shared infrastructure, in $EDITOR, from a file or by a flag. A change applies at once. One that takes away an output which a cluster reads is refused.",
		"vela cluster shared edit vpc-eu\nvela cluster shared edit -f vpc-eu.yaml --yes\nvela cluster shared edit vpc-eu --deletion-policy orphan --yes")
	file := addFileFlag(cmd, "the whole SharedInfrastructure")
	policy := cmd.Flags().String("deletion-policy", "", "what becomes of its resources once it is deleted: delete or orphan")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		if *file != "" {
			raw, err := r.readFile(*file)
			if err != nil {
				return err
			}
			to, err := r.readSpec(c.kind, strings.Join(args, ""), raw)
			if err != nil {
				return err
			}
			was, err := r.toChange(ctx, c.kind, to.Metadata.Name)
			if err != nil {
				return err
			}
			r.onlySpec(to)
			return r.changeShared(ctx, to.Metadata.Name, was, to.is)
		}
		name, err := r.pickSpec(ctx, c.kind, args, "edit")
		if err != nil {
			return err
		}
		was, err := r.toChange(ctx, c.kind, name)
		if err != nil {
			return err
		}
		if *policy != "" {
			to := was.Spec.(v1beta1.SharedInfrastructureSpec)
			to.DeletionPolicy = v1beta1.SharedDeletionPolicy(*policy)
			return r.changeShared(ctx, name, was, to)
		}
		start, err := r.asFile(c.kind, name, was.Spec)
		if err != nil {
			return err
		}
		saved, err := r.inEditor(ctx, name, start, func(raw []byte) error {
			to, err := r.readSpec(c.kind, name, raw)
			if err != nil {
				return err
			}
			r.onlySpec(to)
			return r.changeShared(ctx, name, was, to.is)
		})
		if err == nil && !saved {
			r.Notef("Nothing to change.")
		}
		return err
	}, notEmpty(cmd, flagFile), notEmpty(cmd, "deletion-policy"), func(args []string) error {
		switch {
		case *file != "" && *policy != "":
			return ui.Usagef("-f is the whole of it: leave out --deletion-policy")
		case *file != "":
			return nil
		case *policy != "" && *policy != string(v1beta1.SharedDeletionPolicyDelete) && *policy != string(v1beta1.SharedDeletionPolicyOrphan):
			return ui.Usagef("--deletion-policy is delete or orphan, not %q", *policy)
		case *policy != "":
			return c.needsName("edit")(args)
		}
		return c.needsFile("edit", file)(args)
	})
}

// changeShared saves to, once KubeVela would take it, whom it reaches is said and that is agreed to.
func (r *fleetRun) changeShared(ctx context.Context, name string, was *fleet.Spec, to any) error {
	// What KubeVela refuses is said before anything else.
	if _, err := fleet.SetSpec(ctx, r.hub, fleet.KindShared, r.ns, name, was.State, to, client.DryRunAll); err != nil {
		return err
	}
	f, err := fleet.Load(ctx, r.hub, r.ns)
	if err != nil {
		return err
	}
	if by := f.SharedUsers(r.ns, name); len(by) > 0 {
		r.Notef("It is used by %s.", usersText(by))
	}
	from, next := was.Spec.(v1beta1.SharedInfrastructureSpec), to.(v1beta1.SharedInfrastructureSpec)
	from.DeletionPolicy = next.DeletionPolicy
	onlyPolicy := (&fleet.Spec{Spec: next, Published: from}).AsPublished()
	var replaced []string
	for _, x := range f.SharedReaders(r.ns, name) {
		if !x.Waits && !onlyPolicy {
			replaced = append(replaced, fmt.Sprintf("%s (%s)", x.Pool, strings.Join(x.Reads, ", ")))
		}
	}
	if len(replaced) > 0 {
		r.Notef("Another value of an output that these pools read replaces their clusters: %s", strings.Join(replaced, "; "))
	}
	return r.askToSave(ctx, fleet.KindShared, name, was, to, fmt.Sprintf("Change shared infrastructure %s? It applies at once.", name), title(fleet.KindShared, name)+" changed.")
}

func (c sharedCommands) remove() *cobra.Command {
	c.writing("delete", c.resource())
	cmd := c.verb("delete [name]", "Delete shared infrastructure.",
		"Delete shared infrastructure, and what it set up unless its deletion policy is orphan. It is refused while a cluster, a pool or other shared infrastructure uses it.",
		"vela cluster shared delete vpc-eu --yes")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		name, err := r.pickSpec(ctx, c.kind, args, "delete")
		if err != nil {
			return err
		}
		gone, err := fleet.Removing(ctx, r.hub, c.kind, r.ns, name)
		if err != nil {
			return err
		}
		if err := r.may(fleetNeed("delete", c.resource(), r.ns, name)); err != nil {
			return err
		}
		if gone.Keeps() {
			r.Notef("Its resources will be kept.")
		} else {
			r.Notef("Its resources will be deleted.")
		}
		if err := r.Confirm(ctx, "Delete shared infrastructure "+name+"?", ""); err != nil {
			return err
		}
		if err := gone.Remove(ctx, r.hub); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(r.Out, "%s is being deleted.\n", title(c.kind, name))
		r.repeat(c.kind, "delete", ui.Arg{Value: name})
		return nil
	}, c.needsName("delete"))
}
