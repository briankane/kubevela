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

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/cmd/ui/params"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/schema"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	uischema "github.com/oam-dev/kubevela/pkg/utils/schema"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewBlueprintCommand groups the commands for what clusters are made of.
func NewBlueprintCommand(c common.Args, order string, ioStreams util.IOStreams) *cobra.Command {
	b := blueprintCommands{specCommands{fleetCommands{args: c, streams: ioStreams}, fleet.KindBlueprint}}
	return b.group(order, "Manage the blueprints that clusters follow.",
		"Manage blueprints: the planes that a kind of cluster is made of. A blueprint is changed first and then published as a version, "+
			"which `vela rollout` takes to the clusters that follow it.",
		"vela blueprint list\nvela blueprint create gpu --plane net@1.1.0\nvela blueprint publish gpu --version 1.4.0",
		b.list(), b.show(), b.versionList(), b.create(), b.edit(), b.diff(), b.discard(), b.publish(), b.remove())
}

type blueprintCommands struct{ specCommands }

func (c blueprintCommands) list() *cobra.Command {
	cmd := &cobra.Command{Use: "list", Aliases: []string{"ls"}, Short: "List blueprints.", Example: "vela blueprint list -A", Args: usageArgs(cobra.NoArgs)}
	addFleetOutputFlag(cmd)
	addAllNamespacesFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, _ []string) error {
		all, err := fleet.ListBlueprints(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		table := ui.Table{Columns: []string{"NAME", "VERSION", "CLUSTERS", "UNPUBLISHED", "ROLLOUT", "AGE", "DESCRIPTION"}, Empty: r.none("blueprints")}
		for _, b := range all {
			table.Rows = append(table.Rows, []string{b.Metadata.Name, b.Version, fmt.Sprint(len(b.Clusters)), standing(b.Unpublished, b.Version), b.Rollout,
				timeSince(b.Metadata.CreationTimestamp), b.Description})
		}
		return r.Print(r.output, all, r.withNamespaces(table, func(i int) string { return all[i].Metadata.Namespace }))
	})
}

func (c blueprintCommands) show() *cobra.Command {
	cmd := c.verb("show [name[@version]]", "Show a blueprint: its planes, and the clusters that follow it.",
		"Show a version of a blueprint, the newest unless one is named, with the clusters that follow it. No value is shown, since it can be a password.",
		"vela blueprint show gpu\nvela blueprint show gpu@1.3.0 -o yaml")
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
		b, err := fleet.GetBlueprint(ctx, r.hub, r.ns, name, version)
		if err != nil {
			return err
		}
		if r.output != ui.FormatTable {
			return r.Print(r.output, b, ui.Table{})
		}
		return r.showBlueprint(b)
	}, c.needsName("show"), c.checkVersioned)
}

func (r *fleetRun) showBlueprint(b *fleet.Blueprint) error {
	is, name := b.Spec, b.Metadata.Name
	r.facts(append([][2]string{{"Name", name}, {"Version", orUnpublished(is.Version)}, {"Description", is.Description}, {"Kubernetes", is.Kubernetes}, {"Rollout", b.Rollout}},
		r.standsAt(fleet.KindBlueprint, name, b.Version, b.Unpublished)...))
	planes := ui.Table{Columns: []string{"PLANE", "FROM", "VERSION", "STAGE", "AFTER", "SETS"}}
	for _, p := range is.Planes {
		version := p.Version
		if version == "" {
			version = "newest"
		}
		planes.Rows = append(planes.Rows, []string{p.Name, p.Plane, version, string(p.Stage), strings.Join(p.DependsOn, ", "), strings.Join(p.Sets, ", ")})
	}
	requires := ui.Table{Columns: []string{"REQUIRES", "BLUEPRINT", "VERSION", "USE"}}
	for _, q := range is.Requires {
		requires.Rows = append(requires.Rows, []string{q.Name, q.Blueprint, q.Version, string(q.Use)})
	}
	needed := ui.Table{Columns: []string{"BLUEPRINT", "REQUIRES VERSION", "CLUSTERS"}}
	for _, q := range b.RequiredBy {
		needed.Rows = append(needed.Rows, []string{q.Blueprint, q.Version, fmt.Sprint(q.Clusters)})
	}
	clusters := ui.Table{Columns: []string{"CLUSTER", "VERSION", "HEALTH", "PINNED"}}
	for _, x := range b.Clusters {
		pinned := ""
		if x.Pinned {
			pinned = "yes"
		}
		clusters.Rows = append(clusters.Rows, []string{x.Name, versionOf(name, x.Revision), x.Health, pinned})
	}
	return r.sections([]section{{"Planes", planes}, {"Requires", requires}, {"Required by", needed}, {"Clusters", clusters}})
}

func (c blueprintCommands) versionList() *cobra.Command {
	return c.versions(func(ctx context.Context, r *fleetRun, name string) (any, ui.Table, error) {
		b, err := fleet.GetBlueprint(ctx, r.hub, r.ns, name, "")
		if err != nil {
			return nil, ui.Table{}, err
		}
		table := ui.Table{Columns: []string{"VERSION", "PUBLISHED", "CLUSTERS", "WOULD BREAK"}}
		for _, v := range b.Versions {
			var breaks []string
			for _, x := range v.Breaks {
				if !slices.Contains(breaks, x.Cluster) {
					breaks = append(breaks, x.Cluster)
				}
			}
			table.Rows = append(table.Rows, []string{v.Version, timeSince(&v.Created), fmt.Sprint(v.Clusters), strings.Join(breaks, ", ")})
		}
		return b.Versions, table, nil
	})
}

// planePick is a plane for a new blueprint.
type planePick struct {
	name, plane, version string
}

// picksOf reads each --plane, which is a plane, with its version and a name of its own where it has them.
func picksOf(flags []string) ([]planePick, error) {
	var out []planePick
	for _, f := range flags {
		name, of, named := strings.Cut(f, "=")
		if !named {
			of = f
		}
		plane, version, err := atVersion(fleet.KindPlane, of)
		if err != nil {
			return nil, err
		}
		if !named {
			name = plane
		}
		if name == "" {
			return nil, ui.Usagef("--plane takes plane@version or name=plane@version, not %q", f)
		}
		if slices.ContainsFunc(out, func(p planePick) bool { return p.name == name }) {
			return nil, ui.Usagef("plane %s is there twice: give one another name, as in inner=%s", name, plane)
		}
		out = append(out, planePick{name: name, plane: plane, version: version})
	}
	return out, nil
}

func (c blueprintCommands) create() *cobra.Command {
	c.writing("create", "clusterblueprints")
	cmd := c.verb("create [name]", "Create a blueprint.",
		"Create a blueprint from planes, or from a file. It is not published, so no cluster can follow it yet. A plane without a version is at its "+
			"newest each time the blueprint is published. --set names the plane first, as in net.domain=shop.example. To put planes in order, or "+
			"require other blueprints, use `vela blueprint edit` afterwards or --file.",
		"vela blueprint create\nvela blueprint create gpu --plane net@1.1.0 --plane drivers --set net.domain=gpu.example --yes\nvela blueprint create -f gpu.yaml --yes")
	file := addFileFlag(cmd, "the whole blueprint")
	description := cmd.Flags().String("description", "", "what it is for")
	planes := cmd.Flags().StringArray("plane", nil, "a plane to have, as plane@version or name=plane@version; may be repeated")
	values := &params.Flags{}
	values.AddTo(cmd.Flags())
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		if *file != "" {
			return r.createFrom(ctx, c.kind, args, *file)
		}
		picks, err := picksOf(*planes)
		if err != nil {
			return err
		}
		return r.createBlueprint(ctx, args, *description, picks, values)
	}, notEmpty(cmd, flagFile), func(args []string) error {
		if *file != "" && (*description != "" || len(*planes)+len(values.Sets)+len(values.Files) > 0) {
			return ui.Usagef("-f is the whole blueprint: leave out --description, --plane, --set and --values")
		}
		if *file == "" && !NewUI(c.streams).Interactive() && (len(args) == 0 || len(*planes) == 0) {
			return ui.Usagef("a name and a plane are required: vela blueprint create <name> --plane <plane>@<version>, or -f <file>")
		}
		_, err := picksOf(*planes)
		return err
	})
}

func (r *fleetRun) createBlueprint(ctx context.Context, args []string, description string, picks []planePick, values *params.Flags) error {
	f, err := fleet.Load(ctx, r.hub, r.ns)
	if err != nil {
		return err
	}
	name, err := r.newName(ctx, args)
	if err != nil {
		return err
	}
	if len(picks) == 0 {
		if description == "" {
			said, err := r.Fill(ctx, []ui.Field{{Name: "description", Title: "Description", Kind: ui.KindString}}, nil)
			if err != nil {
				return err
			}
			description, _ = said["description"].(string)
		}
		if picks, err = r.pickPlanes(ctx, f); err != nil {
			return err
		}
	}
	spec, again, err := r.setPlanes(ctx, f, picks, values)
	if err != nil {
		return err
	}
	spec.Description = description
	if err := r.createSpec(ctx, fleet.KindBlueprint, metav1.ObjectMeta{Name: name}, *spec); err != nil {
		return err
	}
	begin := []ui.Arg{{Value: name}}
	if description != "" {
		begin = append(begin, ui.Arg{Flag: "--description", Value: description})
	}
	r.repeat(fleet.KindBlueprint, "create", append(begin, again...)...)
	return nil
}

// pickPlanes asks for planes until there are enough.
func (r *fleetRun) pickPlanes(ctx context.Context, f *fleet.Fleet) ([]planePick, error) {
	all, err := fleet.ListPlanes(ctx, r.hub, r.ns)
	if err != nil {
		return nil, err
	}
	var left []ui.Option
	for _, p := range all {
		left = append(left, ui.Option{Value: p.Metadata.Name, Note: strings.TrimSpace(orUnpublished(p.Version) + "  " + p.Description)})
	}
	var out []planePick
	for len(left) > 0 {
		name, err := r.Menu(ctx, "Add a plane", append(slices.Clone(left), ui.Option{Label: "No more"}))
		if err != nil || name == "" {
			return out, err
		}
		left = slices.DeleteFunc(left, func(o ui.Option) bool { return o.Value == name })
		pick := planePick{name: name, plane: name}
		r.Notef("Plane: %s", name)
		var versions []ui.Option
		for _, v := range f.PlaneVersionsOf(r.ns, name) {
			versions = append(versions, ui.Option{Value: v.Spec.Version})
		}
		if len(versions) > 0 {
			versions = append(versions, ui.Option{Value: "newest", Label: "The newest each time it is published"})
			if pick.version, err = r.Pick(ctx, "version", "", versions); err != nil {
				return nil, err
			}
			if pick.version == "newest" {
				pick.version = ""
			}
		}
		out = append(out, pick)
	}
	return out, nil
}

// setPlanes is the blueprint of picks, with the values given or asked for, and the flags that say the same.
func (r *fleetRun) setPlanes(ctx context.Context, f *fleet.Fleet, picks []planePick, values *params.Flags) (*v1beta1.ClusterBlueprintSpec, []ui.Arg, error) {
	spec := &v1beta1.ClusterBlueprintSpec{}
	var flags, sets []ui.Arg
	forms := make(uischema.UISchema, len(picks))
	for i, p := range picks {
		ref, err := r.planeRef(ctx, f, p)
		if err != nil {
			return nil, nil, err
		}
		text := p.plane
		if p.name != p.plane {
			text = p.name + "=" + text
		}
		if p.version != "" {
			text += "@" + versionOf(p.plane, ref.Revision)
		}
		flags = append(flags, ui.Arg{Flag: "--plane", Value: text})
		spec.Planes = append(spec.Planes, v1beta1.ClusterBlueprintPlane{Name: p.name, Ref: *ref})
		forms[i] = &uischema.UIParameter{JSONKey: p.name, UIType: "Group", SubParameters: r.planeForm(ctx, f, p, *ref, func(string) bool { return true })}
	}
	set, sets, err := r.fillPlanes(ctx, forms, values, true, "What the blueprint sets of %s. A cluster can set the rest.")
	if err != nil {
		return nil, nil, err
	}
	for i, p := range picks {
		if len(set[p.name]) == 0 {
			continue
		}
		raw, err := json.Marshal(set[p.name])
		if err != nil {
			return nil, nil, err
		}
		spec.Planes[i].Properties = &runtime.RawExtension{Raw: raw}
	}
	return spec, append(flags, sets...), nil
}

// fillPlanes is what is set of each plane, by its name, and the flags that say the same. forms has a group for each. Where the
// flags give nothing and ask is set, a person is asked, with heading over what each plane takes.
func (r *fleetRun) fillPlanes(ctx context.Context, forms uischema.UISchema, values *params.Flags, ask bool, heading string) (map[string]map[string]any, []ui.Arg, error) {
	given, err := values.Read(forms, r.In)
	if err != nil {
		return nil, nil, err
	}
	out := map[string]map[string]any{}
	for _, key := range slices.Sorted(maps.Keys(given)) {
		set, ok := given[key].(map[string]any)
		if !ok || !slices.ContainsFunc(forms, func(f *uischema.UIParameter) bool { return f.JSONKey == key }) {
			return nil, nil, ui.Usagef("%s is not one of the planes with what to set of it: write it as <plane>.<parameter>=<value>", key)
		}
		out[key] = set
	}
	on := r.UI
	if ask = ask && len(given) == 0 && r.Interactive(); !ask {
		on = ui.New(util.IOStreams{In: r.In, Out: r.Out, ErrOut: r.ErrOut}, ui.Options{NoInput: true})
	}
	var sets []ui.Arg
	for _, f := range forms {
		name := f.JSONKey
		if len(f.SubParameters) > 0 {
			if ask {
				r.Notef(heading, name)
			}
			if out[name], err = (params.Form{Schema: f.SubParameters, Prefix: name + "."}).Fill(ctx, on, out[name]); err != nil {
				return nil, nil, err
			}
		}
		sets = append(sets, setArgs(name+".", f.SubParameters, out[name])...)
	}
	return out, sets, nil
}

// planeRef is the version of a plane that a pick is of.
func (r *fleetRun) planeRef(ctx context.Context, f *fleet.Fleet, p planePick) (*v1beta1.BlueprintReference, error) {
	if _, err := fleet.GetPlane(ctx, r.hub, r.ns, p.plane, p.version); err != nil {
		return nil, err
	}
	ref := &v1beta1.BlueprintReference{Name: p.plane}
	if p.version == "" {
		r.Notef("%s takes the newest version of plane %s each time the blueprint is published.", p.name, p.plane)
		return ref, nil
	}
	for _, v := range f.PlaneVersionsOf(r.ns, p.plane) {
		if v.Spec.Version == strings.TrimPrefix(p.version, "v") {
			ref.Revision = v.Name
			return ref, nil
		}
	}
	return nil, errors.Errorf("plane %s has no version %s", p.plane, p.version)
}

// planeForm is what can be set of a plane. What is set elsewhere is not required here.
func (r *fleetRun) planeForm(ctx context.Context, f *fleet.Fleet, p planePick, ref v1beta1.BlueprintReference, elsewhere func(parameter string) bool) uischema.UISchema {
	at := f.PlaneAt(r.ns, ref)
	if at == nil || strings.TrimSpace(at.Spec.Plane.Parameter) == "" {
		return nil
	}
	of, err := schema.GenerateParameterSchemas(ctx, "parameter: {\n"+at.Spec.Plane.Parameter+"\n}")
	if err != nil {
		r.Notef("The parameters of plane %s can't be read, so what is set of it is not checked here: %s", p.plane, err)
		return nil
	}
	for _, x := range of.UI {
		if x.Validate != nil && elsewhere(x.JSONKey) {
			x.Validate.Required = false
		}
	}
	maskPasswords(of.UI)
	return of.UI
}

// passwordName is what a parameter is called where its value is one to keep out of sight. One that ends otherwise, such as
// secretName, only names it.
var passwordName = regexp.MustCompile(`(?i)(password|passwd|passphrase|secret|token|credentials?|(api|access|private)_?key)$`)

// maskPasswords has a password asked for and kept as one, where its plane does not say that it is.
func maskPasswords(of uischema.UISchema) {
	for _, p := range of {
		if p.UIType == "Input" && passwordName.MatchString(p.JSONKey) {
			p.UIType = "Password"
		}
		maskPasswords(p.SubParameters)
	}
}

// setArgs are the flags that give values. A password is not among them, and what is not one value goes in a file.
func setArgs(prefix string, of uischema.UISchema, values map[string]any) []ui.Arg {
	var out []ui.Arg
	filed := false
	for _, key := range slices.Sorted(maps.Keys(values)) {
		i := slices.IndexFunc(of, func(p *uischema.UIParameter) bool { return p.JSONKey == key })
		switch v := values[key].(type) {
		case map[string]any, []any:
			filed = true
		default:
			if i >= 0 && of[i].UIType == "Password" {
				out = append(out, ui.Arg{Flag: "--set", Value: prefix + key, Secret: true})
				continue
			}
			out = append(out, ui.Arg{Flag: "--set", Value: prefix + key + "=" + strings.ReplaceAll(fmt.Sprint(v), ",", `\,`)})
		}
	}
	if filed {
		out = append(out, ui.Arg{Flag: "--values", Secret: true})
	}
	return out
}
