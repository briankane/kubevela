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

	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewPlaneCommand groups the commands for the planes that cluster blueprints are made of.
func NewPlaneCommand(c common.Args, order string, ioStreams util.IOStreams) *cobra.Command {
	p := planeCommands{specCommands{fleetCommands{args: c, streams: ioStreams}, fleet.KindPlane}}
	return p.group(order, "Manage the planes that cluster blueprints are made of.",
		"Manage planes: what one team sets up on clusters, such as their network or monitoring. A plane is changed first and then "+
			"published as a version, which a blueprint takes.",
		"vela plane list\nvela plane edit net\nvela plane publish net --version 1.2.0",
		p.list(), p.show(), p.versionList(), p.create(), p.edit(), p.diff(), p.discard(), p.publish(), p.remove(), p.trigger())
}

type planeCommands struct{ specCommands }

func (c planeCommands) list() *cobra.Command {
	cmd := &cobra.Command{Use: "list", Aliases: []string{"ls"}, Short: "List planes.", Example: "vela plane list -A", Args: usageArgs(cobra.NoArgs)}
	addFleetOutputFlag(cmd)
	addAllNamespacesFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, _ []string) error {
		all, err := fleet.ListPlanes(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		table := ui.Table{Columns: []string{"NAME", "VERSION", "STAGE", "BLUEPRINTS", "CLUSTERS", "UNPUBLISHED", "AGE", "DESCRIPTION"}, Empty: r.none("planes")}
		for _, p := range all {
			// One that only older versions of a blueprint have is not counted.
			of := map[string]bool{}
			for _, u := range p.UsedBy {
				if u.Newest {
					of[u.Blueprint] = true
				}
			}
			table.Rows = append(table.Rows, []string{p.Metadata.Name, p.Version, string(p.Stage), fmt.Sprint(len(of)), fmt.Sprint(len(p.Clusters)),
				standing(p.Unpublished, p.Version), timeSince(p.Metadata.CreationTimestamp), p.Description})
		}
		return r.Print(r.output, all, r.withNamespaces(table, func(i int) string { return all[i].Metadata.Namespace }))
	})
}

func (c planeCommands) show() *cobra.Command {
	cmd := c.verb("show [name[@version]]", "Show a plane: what it sets up, and where.",
		"Show a version of a plane, the newest unless one is named, with the blueprints and clusters that have it. No value is shown, since it can be a password.",
		"vela plane show net\nvela plane show net@1.0.0 -o yaml")
	addFleetOutputFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		arg, err := r.pickSpec(ctx, c.kind, args, "show")
		if err != nil {
			return err
		}
		name, version, err := atVersion(c.kind, arg)
		if err != nil {
			return err
		}
		p, err := fleet.GetPlane(ctx, r.hub, r.ns, name, version)
		if err != nil {
			return err
		}
		if r.output != ui.FormatTable {
			return r.Print(r.output, p, ui.Table{})
		}
		return r.showPlane(p)
	}, c.needsName("show"), c.checkVersioned)
}

// checkVersioned is an error where the argument is not a name, or a name@version.
func (c specCommands) checkVersioned(args []string) error {
	if len(args) == 0 || !fleet.Versioned(c.kind) {
		return nil
	}
	_, _, err := atVersion(c.kind, args[0])
	return err
}

func (r *fleetRun) showPlane(p *fleet.Plane) error {
	is, name := p.Spec, p.Metadata.Name
	inPlace := ""
	if is.InPlace != nil {
		inPlace = strings.Join(append(strings.Fields(is.InPlace.From), is.InPlace.Parameters...), ", ")
	}
	r.facts(append([][2]string{{"Name", name}, {"Version", orUnpublished(is.Version)}, {"Description", is.Description}, {"Stage", string(is.Stage)}, {"Kubernetes", is.Kubernetes},
		{"Namespace", is.Namespace}, {"Changes in place", inPlace}}, r.standsAt(fleet.KindPlane, name, p.Version, p.Unpublished)...))
	used := ui.Table{Columns: []string{"BLUEPRINT", "VERSION", "PLANE VERSION"}}
	for _, u := range p.UsedBy {
		used.Rows = append(used.Rows, []string{u.Blueprint, versionOf(u.Blueprint, u.Revision), versionOf(name, u.Plane)})
	}
	clusters := ui.Table{Columns: []string{"CLUSTER", "VERSION"}}
	for _, x := range p.Clusters {
		clusters.Rows = append(clusters.Rows, []string{x.Name, versionOf(name, x.Revision)})
	}
	return r.sections(append(planeSections(is), section{"Blueprints", used}, section{"Clusters", clusters}))
}

// planeSections are the tables of what a plane is made of.
func planeSections(is *fleet.PlaneSpec) []section {
	params := ui.Table{Columns: []string{"PARAMETER", "TYPE", "REQUIRED", "DESCRIPTION"}}
	for _, x := range is.Parameters {
		required := ""
		if x.Required {
			required = "yes"
		}
		params.Rows = append(params.Rows, []string{x.Name, x.Type, required, x.Description})
	}
	components := ui.Table{Columns: []string{"COMPONENT", "TYPE", "TRAITS", "AFTER"}}
	for _, x := range is.Components {
		components.Rows = append(components.Rows, []string{x.Name, x.Type, strings.Join(x.Traits, ", "), strings.Join(x.DependsOn, ", ")})
	}
	parts := func(column string, all []fleet.PlanePart) ui.Table {
		out := ui.Table{Columns: []string{column, "TYPE"}}
		for _, x := range all {
			out.Rows = append(out.Rows, []string{x.Name, x.Type})
		}
		return out
	}
	outputs := ui.Table{Columns: []string{"OUTPUT", "OF"}}
	for _, x := range is.Outputs {
		outputs.Rows = append(outputs.Rows, []string{x.Name, x.Component})
	}
	return []section{{"Parameters", params}, {"Components", components}, {"Sources", parts("SOURCE", is.Sources)}, {"Policies", parts("POLICY", is.Policies)},
		{"Steps", specSteps(is.Steps)}, {"Outputs", outputs}, {"Triggers", triggerTable(is.Triggers)}}
}

type section struct {
	title string
	table ui.Table
}

func (r *fleetRun) sections(all []section) error {
	for _, s := range all {
		if err := r.section(s.title, s.table); err != nil {
			return err
		}
	}
	return nil
}

func specSteps(all []fleet.Step) ui.Table {
	out := ui.Table{Columns: []string{"STEP", "TYPE", "AFTER"}}
	for _, s := range all {
		out.Rows = append(out.Rows, []string{s.Name, s.Type, strings.Join(s.DependsOn, ", ")})
		for _, sub := range s.SubSteps {
			out.Rows = append(out.Rows, []string{"  " + sub.Name, sub.Type, strings.Join(sub.DependsOn, ", ")})
		}
	}
	return out
}

func orUnpublished(version string) string {
	if version == "" {
		return "never published"
	}
	return version
}

// standsAt are the facts of what is written and not published.
func (r *fleetRun) standsAt(of fleet.Kind, name, newest string, p fleet.Publication) [][2]string {
	out := [][2]string{{"Newest version", newest}, {"Problem", p.Problem}}
	if newest != "" {
		out = append(out, [2]string{"Unpublished", standing(p, newest)})
	}
	if newest != "" && len(p.Changes) > 0 {
		out = append(out, [2]string{"To see changes", fmt.Sprintf("vela %s diff %s%s", of, name, r.inNamespace())})
	}
	return out
}

func (c planeCommands) versionList() *cobra.Command {
	return c.versions(func(ctx context.Context, r *fleetRun, name string) (any, ui.Table, error) {
		p, err := fleet.GetPlane(ctx, r.hub, r.ns, name, "")
		if err != nil {
			return nil, ui.Table{}, err
		}
		table := ui.Table{Columns: []string{"VERSION", "PUBLISHED", "CLUSTERS"}}
		for _, v := range p.Versions {
			table.Rows = append(table.Rows, []string{v.Version, timeSince(&v.Created), fmt.Sprint(v.Clusters)})
		}
		return p.Versions, table, nil
	})
}

// newPlane is what somebody who makes a plane in an editor starts with.
const newPlane = `apiVersion: core.oam.dev/v1beta1
kind: ClusterPlane
metadata:
  name: %s
  namespace: %s
spec:
  description: ""
  # What a blueprint can set, as CUE. $(parameter.<name>) reads it.
  parameter: |
    // +usage=Where it answers
    domain: string
  components:
  - name: web
    type: helmchart
    properties: {}
`

func (c planeCommands) create() *cobra.Command {
	c.writing("create", "clusterplanes")
	cmd := c.verb("create [name]", "Create a plane.", "Create a plane, in $EDITOR or from a file. It is not published, so no blueprint can take it yet.",
		"vela plane create net\nvela plane create -f net.yaml --yes")
	file := addFileFlag(cmd, "the whole plane")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		if *file != "" {
			return r.createFrom(ctx, c.kind, args, *file)
		}
		name, err := r.newName(ctx, args)
		if err != nil {
			return err
		}
		if err := r.may(fleetNeed("create", "clusterplanes", r.ns, "")); err != nil {
			return err
		}
		made, err := r.inEditor(ctx, name, fmt.Sprintf(newPlane, name, r.ns), func(raw []byte) error {
			to, err := r.readSpec(c.kind, name, raw)
			if err != nil {
				return err
			}
			return r.newSpec(ctx, c.kind, to.Metadata, to.is)
		})
		if err == nil && !made {
			r.Notef("Nothing is created.")
		}
		return err
	}, notEmpty(cmd, flagFile), c.needsFile("create", file))
}

// newName is the name that args give, or that is asked for.
func (r *fleetRun) newName(ctx context.Context, args []string) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	said, err := r.Fill(ctx, []ui.Field{{Name: "name", Title: "Name", Kind: ui.KindString, Required: true}}, nil)
	if err != nil {
		return "", err
	}
	name, _ := said["name"].(string)
	return name, nil
}
