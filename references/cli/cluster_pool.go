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
	"maps"
	"slices"
	"strings"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	authorizationv1 "k8s.io/api/authorization/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/validation"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access/assume"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/clusterdata"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/oam/minclusters"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

type poolCommands struct{ specCommands }

// NewClusterPoolCommand groups the commands for pools of clusters.
func NewClusterPoolCommand(c common.Args, ioStreams util.IOStreams) *cobra.Command {
	p := poolCommands{specCommands{fleetCommands{args: c, streams: ioStreams}, fleet.KindPool}}
	cmd := &cobra.Command{
		Use: "pool", Aliases: []string{"pools"},
		Short: "Manage pools of clusters.",
		Long: "Manage pools, each of which keeps a number of clusters that one blueprint makes. The number is fixed, or goes by how busy they are. " +
			"A cluster that goes is replaced.",
		Example: "vela cluster pool ls\nvela cluster pool create gpus\nvela cluster pool scale gpus --replicas 5",
		Args:    usageArgs(cobra.NoArgs),
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(p.list(), p.show(), p.create(), p.edit(), p.scale(), p.operation(), p.remove())
	return cmd
}

func clusters(n int) string {
	if n == 1 {
		return "1 cluster"
	}
	return fmt.Sprintf("%d clusters", n)
}

// followed is the blueprint of ref, and the version it is pinned to.
func followed(ref *v1beta1.BlueprintReference) string {
	switch {
	case ref == nil:
		return ""
	case ref.Revision != "":
		return ref.Name + " " + versionOf(ref.Name, ref.Revision) + ", pinned"
	}
	return ref.Name
}

func (c poolCommands) list() *cobra.Command {
	cmd := &cobra.Command{Use: "list", Aliases: []string{"ls"}, Short: "List pools.", Example: "vela cluster pool list -A", Args: usageArgs(cobra.NoArgs)}
	addFleetOutputFlag(cmd)
	addAllNamespacesFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, _ []string) error {
		f, err := fleet.Load(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		all := f.ShowPools()
		table := ui.Table{Columns: []string{"NAME", "SIZE", "READY", "OUTDATED", "BLUEPRINT", "AGE", "MESSAGE"}, Empty: r.none("pools")}
		for i, p := range all {
			all[i] = p.WithoutOutputs()
			outdated := ""
			if n := p.Status.OutdatedReplicas; n > 0 {
				outdated = fmt.Sprint(n)
			}
			table.Rows = append(table.Rows, []string{p.Metadata.Name, poolSizeOf(p.Spec.Replicas, p.Spec.Autoscaling), fmt.Sprintf("%d/%d", p.Status.ReadyReplicas, p.Status.DesiredReplicas),
				outdated, followed(p.Spec.Template.Spec.BlueprintRef), timeSince(p.Metadata.CreationTimestamp), p.Status.Message})
		}
		return r.Print(r.output, all, r.withNamespaces(table, func(i int) string { return all[i].Metadata.Namespace }))
	})
}

func (c poolCommands) show() *cobra.Command {
	cmd := c.verb("show [name]", "Show a pool: its size, its blueprint and its clusters.",
		"Show how a pool is, what sizes it, and each of its clusters. No value that it sets is shown, since it can be a password.",
		"vela cluster pool show gpus\nvela cluster pool show gpus -o yaml")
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
		pool, err := f.FindPool(r.ns, name)
		if err != nil {
			return err
		}
		p := f.ShowPool(pool).WithoutOutputs()
		if r.output != ui.FormatTable {
			return r.Print(r.output, p, ui.Table{})
		}
		return r.showPool(p)
	}, c.needsName("show"))
}

func (r *fleetRun) showPool(p *fleet.Pool) error {
	size := clusters(int(p.Status.DesiredReplicas))
	by, upAfter, after := "", "", ""
	if a := p.Spec.Autoscaling; a != nil {
		size += fmt.Sprintf(", from %d to %d", a.MinReplicas, a.MaxReplicas)
		var each []string
		for _, m := range a.Metrics {
			is := fmt.Sprintf("%s at %d%%", m.Resource, m.Target)
			if i := slices.IndexFunc(p.Status.Metrics, func(s v1beta1.ClusterPoolMetricStatus) bool { return s.Resource == m.Resource }); i >= 0 {
				is += fmt.Sprintf(" (now %d%%)", p.Status.Metrics[i].Average)
			}
			each = append(each, is)
		}
		by = strings.Join(each, ", ")
		if a.ScaleUpAfter != nil {
			upAfter = shortTime(a.ScaleUpAfter)
		}
		if a.ScaleDownAfter != nil {
			after = shortTime(a.ScaleDownAfter)
		}
	}
	blueprint := followed(p.Spec.Template.Spec.BlueprintRef)
	if ref := p.Spec.Template.Spec.BlueprintRef; ref != nil && ref.Revision == "" && p.Blueprint != nil {
		blueprint += ", new clusters start on " + p.Blueprint.Version
	}
	updates, drain := "replaces its clusters", ""
	if u := p.Spec.UpdateStrategy; u != nil && u.Type == v1beta1.PoolOnDelete {
		updates = "leaves its clusters until they go for another reason"
	}
	if p.Spec.DrainTimeout != nil {
		drain = shortTime(p.Spec.DrainTimeout)
	}
	held := ""
	if n := p.Spec.MaxHeldReplicas; n != nil {
		held = "at most " + clusters(int(*n))
	}
	data := "stay"
	if p.Spec.DeleteData {
		data = "are deleted with it"
	}
	deleting := ""
	if p.Metadata.Deleting {
		deleting = "it is being deleted"
	}
	t := p.Spec.Template
	r.facts([][2]string{{"Name", p.Metadata.Name}, {"Deleting", deleting}, {"Size", size}, {"Ready", fmt.Sprintf("%d of %d", p.Status.ReadyReplicas, p.Status.DesiredReplicas)}, {"Kept in use", by},
		{"Adds more after", upAfter}, {"Removes one after", after}, {"Blueprint", blueprint}, {"A changed template", updates}, {"Waits to drain", drain}, {"Held by applications", held}, {"Clusters with data", data}, {"Name prefix", t.NamePrefix}, {"Labels", labelText(t.Labels)},
		{"Placement labels", labelText(t.PlacementLabels)}, {"Message", p.Status.Message}})
	members := ui.Table{Columns: []string{"CLUSTER", "STATUS", "VERSION", "TEMPLATE", "MESSAGE"}}
	ran := map[string][]v1beta1.SpokeClusterPoolOperation{}
	for _, m := range p.Status.Members {
		template := "current"
		if m.Outdated {
			template = "outdated"
		}
		version := m.Revision
		if ref := t.Spec.BlueprintRef; ref != nil {
			version = versionOf(ref.Name, m.Revision)
		}
		ran[m.Name] = m.Operations
		members.Rows = append(members.Rows, []string{m.Name, string(m.Phase), version, template, m.Message})
	}
	sets := ui.Table{Columns: []string{"PLANE", "SETS"}}
	for _, plane := range slices.Sorted(maps.Keys(t.Spec.Properties)) {
		sets.Rows = append(sets.Rows, []string{plane, strings.Join(t.Spec.Properties[plane], ", ")})
	}
	runs, failed := poolRuns(ran, true)
	if err := r.sections([]section{{"Clusters", members}, {"Operations", poolOperationTable(p.Spec.Operations)}, {"What they came to", runs}, {"Sets", sets}, {"Requires", requirementRows(p.Status.Requirements)}, {"Shared infrastructure", sharedRows(t.Spec.Shared, p.Shared)}}); err != nil {
		return err
	}
	r.sayFailed(failed)
	return nil
}

func labelText(of map[string]string) string {
	var out []string
	for _, k := range slices.Sorted(maps.Keys(of)) {
		out = append(out, k+"="+of[k])
	}
	return strings.Join(out, ", ")
}

// labelsOf reads --label and --placement-label. A label's value may be an expression, so only its key is checked.
func labelsOf(flag string, pairs []string) (map[string]string, error) {
	var out map[string]string
	for _, pair := range pairs {
		k, v, ok := strings.Cut(pair, "=")
		if !ok || len(validation.IsQualifiedName(k)) > 0 {
			return nil, ui.Usagef("--%s takes key=value, not %q", flag, pair)
		}
		if out == nil {
			out = map[string]string{}
		}
		out[k] = v
	}
	return out, nil
}

// newPool is what the flags of `vela cluster pool create` say.
type newPool struct {
	file, prefix              string
	operations                []string
	runs                      []v1beta1.ClusterPoolOperation
	labels, placementLabels   []string
	size                      poolFlags
	of                        newCluster
	template, templatePlacing map[string]string
}

func (c poolCommands) create() *cobra.Command {
	c.writing("create", "clusterpools")
	cmd := c.verb("create [name]", "Create a pool of clusters.",
		"Have a blueprint make a number of clusters, fixed with --replicas or by how busy they are with --min, --max and --cpu or --memory. "+
			"--set names the plane first, as in eks.region=eu-west-1. What is set may read $(context.cluster.name), so that it differs from one cluster to the next.",
		"vela cluster pool create\n"+
			"vela cluster pool create gpus --replicas 3 --blueprint gpu --set eks.region=eu-west-1 --provider aws \\\n"+
			"  --config 'clusterName=$(context.planes.eks.clusterName)' --placement-label pool=gpus --yes\n"+
			"vela cluster pool create web --min 2 --max 6 --cpu 70 --blueprint web --secret '$(context.cluster.name)-kubeconfig' --yes\n"+
			"vela cluster pool create -f gpus.yaml --yes")
	n := &newPool{}
	own := pflag.NewFlagSet("", pflag.ContinueOnError)
	n.of.addMaking(own, "the Secret that a plane writes a cluster's kubeconfig to, such as $(context.cluster.name)-kubeconfig")
	n.size.addAll(own)
	own.StringVar(&n.prefix, "name-prefix", "", "what the name of each cluster starts with; the pool's name if left out")
	own.StringArrayVar(&n.labels, "label", nil, "a label of each cluster as key=value; may be repeated")
	own.StringArrayVar(&n.placementLabels, "placement-label", nil, "a label that each cluster has only while applications may be placed on it, as key=value; may be repeated")
	own.StringArrayVar(&n.operations, "operation", nil, "an Operation to run on each cluster, as when=join,template=smoke-test,service-account=ops,timeout=10m; may be repeated. Its parameters take -f")
	file := addFileFlag(cmd, "the whole ClusterPool")
	cmd.Flags().AddFlagSet(own)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		if n.file = *file; n.file != "" {
			raw, err := r.readFile(n.file)
			if err != nil {
				return err
			}
			made, err := r.readSpec(c.kind, strings.Join(args, ""), raw)
			if err != nil {
				return err
			}
			return r.makePool(ctx, made.Metadata, made.is.(v1beta1.ClusterPoolSpec), nil)
		}
		return r.createPool(ctx, args, n)
	}, notEmpty(cmd, flagFile), notEmpty(cmd, "blueprint"), notEmpty(cmd, "secret"), notEmpty(cmd, "provider"), notEmpty(cmd, "config-file"), notEmpty(cmd, "name-prefix"), func(args []string) error {
		if *file == "" {
			return n.check(args, NewUI(c.streams).Interactive())
		}
		var also error
		own.VisitAll(func(f *pflag.Flag) {
			if f.Changed && also == nil {
				also = ui.Usagef("-f is the whole pool: leave out --%s", f.Name)
			}
		})
		return also
	})
}

func (n *newPool) check(args []string, interactive bool) error {
	if err := n.size.into(&v1beta1.ClusterPoolSpec{}); err != nil {
		return err
	}
	var err error
	if n.template, err = labelsOf("label", n.labels); err != nil {
		return err
	}
	if n.templatePlacing, err = labelsOf("placement-label", n.placementLabels); err != nil {
		return err
	}
	if n.runs, err = operationsOf(n.operations); err != nil {
		return err
	}
	if !interactive {
		switch {
		case len(args) == 0:
			return ui.Usagef("a name is required: vela cluster pool create <name>")
		case !n.size.sized():
			return ui.Usagef("how many clusters is required: %s", poolSizeFlags)
		case n.of.blueprint == "":
			return ui.Usagef("--blueprint is required: its planes make the clusters")
		}
	}
	// A pool has its clusters deleted, whatever it is told.
	n.of.mode, n.of.policy = modeProvision, string(v1beta1.ProvisionDeletionPolicyDelete)
	return n.of.check(args, interactive)
}

func (r *fleetRun) createPool(ctx context.Context, args []string, n *newPool) error {
	f, err := fleet.Load(ctx, r.hub, r.ns)
	if err != nil {
		return err
	}
	name, err := r.newName(ctx, args)
	if err != nil {
		return err
	}
	if _, err := f.FindPool(r.ns, name); err == nil {
		return errors.Errorf("there is a pool %s in %s already: vela cluster pool edit %s%s", name, r.ns, name, r.inNamespace())
	}
	all := r.Interactive() && !assumeYes
	spec := v1beta1.ClusterPoolSpec{}
	if err := n.size.into(&spec); err != nil {
		return err
	}
	if !n.size.sized() {
		if err := r.askSize(ctx, &spec, false); err != nil {
			return err
		}
	}
	// What a pool's clusters are made from is asked for as that of one cluster, called as the pool is.
	sc := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: r.ns, Name: name}, Spec: v1beta1.SpokeClusterSpec{Mode: v1beta1.SpokeClusterModeProvision}}
	again := append([]ui.Arg{{Value: name}}, sizeArgs(&spec)...)
	rev, flags, err := r.newBlueprint(ctx, f, sc, &n.of, all)
	if err != nil {
		return err
	}
	again = append(again, flags...)
	if flags, err = r.newSignIn(ctx, f, sc, rev, &n.of); err != nil {
		return err
	}
	again = append(again, flags...)
	if flags, err = r.newShared(ctx, f, sc, rev, &n.of); err != nil {
		return err
	}
	again = append(append(again, flags...), updateArgs(&spec)...)
	if n.prefix != "" {
		again = append(again, ui.Arg{Flag: "--name-prefix", Value: n.prefix})
	}
	for _, of := range []struct {
		flag string
		all  []string
	}{{"--label", n.labels}, {"--placement-label", n.placementLabels}, {"--operation", n.operations}} {
		for _, pair := range of.all {
			again = append(again, ui.Arg{Flag: of.flag, Value: pair})
		}
	}
	spec.Template = v1beta1.ClusterPoolTemplate{NamePrefix: n.prefix, Labels: n.template, PlacementLabels: n.templatePlacing, Spec: sc.Spec}
	spec.Operations = n.runs
	return r.makePool(ctx, metav1.ObjectMeta{Name: name}, spec, again)
}

// makePool creates a pool once the hub would take it and that is agreed to.
func (r *fleetRun) makePool(ctx context.Context, at metav1.ObjectMeta, spec v1beta1.ClusterPoolSpec, again []ui.Arg) error {
	if err := r.may(fleetNeed("create", "clusterpools", r.ns, "")); err != nil {
		return err
	}
	if err := r.newSpec(ctx, fleet.KindPool, at, spec, client.DryRunAll); err != nil {
		return err
	}
	of := clusters(1)
	if spec.Autoscaling != nil {
		of = fmt.Sprintf("%d to %s", spec.Autoscaling.MinReplicas, clusters(int(spec.Autoscaling.MaxReplicas)))
	} else if spec.Replicas != nil {
		of = clusters(int(*spec.Replicas))
	}
	if err := r.Confirm(ctx, fmt.Sprintf("Create pool %s of %s with blueprint %s?", at.Name, of, strings.Replace(followed(spec.Template.Spec.BlueprintRef), ", pinned", "", 1)), ""); err != nil {
		return err
	}
	if err := r.newSpec(ctx, fleet.KindPool, at, spec); err != nil {
		return err
	}
	if len(again) > 0 {
		r.repeat(fleet.KindPool, "create", again...)
	}
	return nil
}

// poolChange is a pool, with what is changed of it as it was read.
type poolChange struct {
	f    *fleet.Fleet
	pool *v1beta1.ClusterPool
	is   *fleet.Spec
	spec v1beta1.ClusterPoolSpec
	// replace is whether --yes takes clusters being replaced too.
	replace bool
}

func (r *fleetRun) poolToChange(ctx context.Context, args []string, verb string) (*poolChange, error) {
	name, err := r.pickSpec(ctx, fleet.KindPool, args, verb)
	if err != nil {
		return nil, err
	}
	is, err := r.toChange(ctx, fleet.KindPool, name)
	if err != nil {
		return nil, err
	}
	f, err := fleet.Load(ctx, r.hub, r.ns)
	if err != nil {
		return nil, err
	}
	pool, err := f.FindPool(r.ns, name)
	if err != nil {
		return nil, err
	}
	if pool.DeletionTimestamp != nil {
		return nil, errors.Errorf("pool %s is being deleted already", name)
	}
	was := is.Spec.(v1beta1.ClusterPoolSpec)
	return &poolChange{f: f, pool: pool, is: is, spec: *was.DeepCopy()}, nil
}

// changePool saves what c says, once KubeVela would take it, what it does to the clusters is said and that is agreed to. It is
// false where there is nothing to change.
func (r *fleetRun) changePool(ctx context.Context, c *poolChange, question string) (bool, error) {
	name := c.pool.Name
	got, err := fleet.SetSpec(ctx, r.hub, fleet.KindPool, r.ns, name, c.is.State, c.spec, client.DryRunAll)
	if apierrors.IsForbidden(err) {
		// The hub refuses what deletes clusters to whoever may not. A role that may is offered, and it is tried again in that.
		if err := r.mayDeleteClusters(ctx); err != nil {
			return false, err
		}
		got, err = fleet.SetSpec(ctx, r.hub, fleet.KindPool, r.ns, name, c.is.State, c.spec, client.DryRunAll)
	}
	if err != nil {
		return false, err
	}
	kept := got.(v1beta1.ClusterPoolSpec)
	if (&fleet.Spec{Spec: kept, Published: c.is.Spec}).AsPublished() {
		r.Notef("Nothing to change.")
		return false, nil
	}
	does := c.f.EffectOf(c.pool, &kept)
	if does.Deletes {
		if err := r.mayDeleteClusters(ctx); err != nil {
			return false, err
		}
	}
	if err := r.showChanges("It changes", fleet.SpecChanges(c.is.Spec, kept, false)); err != nil {
		return false, err
	}
	switch {
	case does.Fewer > 0:
		r.Notef("%s will be deleted.", clusters(does.Fewer))
	case does.Deletes && len(does.Replaced) == 0 && kept.Autoscaling != nil:
		r.Notef("Clusters that are not needed can then be deleted.")
	}
	if n := len(does.Replaced); n > 0 {
		names := strings.Join(does.Replaced, ", ")
		if does.Kept {
			r.Notef("The clusters there are stay as they are until they go for another reason: %s", names)
		} else {
			r.Notef("%s will be replaced, and everything on them deleted: %s", clusters(n), names)
			if assumeYes && !c.replace {
				return false, ui.Usagef("--yes does not agree to replacing clusters: add --replace-clusters")
			}
		}
	}
	switch {
	case does.Deletes && kept.DeleteData:
		r.Notef("Those that are deleted go with the data on them.")
	case does.Deletes:
		r.Notef("Those with data on them stay.")
	}
	if err := r.Confirm(ctx, question, ""); err != nil {
		return false, err
	}
	if _, err := fleet.SetSpec(ctx, r.hub, fleet.KindPool, r.ns, name, c.is.State, c.spec); err != nil {
		return false, err
	}
	_, _ = fmt.Fprintf(r.Out, "Pool %s changed.\n", name)
	r.Notef("To see how it stands: vela cluster pool show %s%s", name, r.inNamespace())
	return true, nil
}

// mayDeleteClusters is an error where whoever changes a pool may not delete clusters, or a role that may is taken.
func (r *fleetRun) mayDeleteClusters(ctx context.Context) error {
	if r.who.in == "" {
		return r.may(fleetNeed("patch", "clusterpools", r.ns, ""), fleetNeed("update", "clusterpools", r.ns, ""), fleetNeed("delete", "spokeclusters", r.ns, ""))
	}
	review := &authorizationv1.SelfSubjectAccessReview{Spec: authorizationv1.SelfSubjectAccessReviewSpec{
		ResourceAttributes: &authorizationv1.ResourceAttributes{Verb: "delete", Group: v1beta1.Group, Resource: "spokeclusters", Namespace: r.ns}}}
	if err := r.hub.Create(ctx, review); err != nil {
		return err
	}
	if !review.Status.Allowed {
		return ui.Exit(ui.CodeNotPermitted, "this deletes clusters, which the role %s may not do in %s", r.who.in, r.ns)
	}
	return nil
}

func (c poolCommands) scale() *cobra.Command {
	c.writing("update", "clusterpools")
	cmd := c.verb("scale [name]", "Change how many clusters a pool has.",
		"Change how many clusters a pool has or, for one that is sized by use, the fewest and the most. A cluster with data on it stays, unless the pool has it deleted (--delete-data of vela cluster pool edit). Fewer clusters take leave to delete them.",
		"vela cluster pool scale gpus --replicas 5\nvela cluster pool scale web --min 2 --max 10 --yes")
	size := &poolFlags{}
	size.addScale(cmd.Flags())
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		p, err := r.poolToChange(ctx, args, "scale")
		if err != nil {
			return err
		}
		name, auto := p.pool.Name, p.spec.Autoscaling != nil
		switch {
		case auto && size.changed("replicas"):
			return ui.Usagef("pool %s is sized by use: change --min and --max, or give it a fixed size with vela cluster pool edit %s --replicas %d", name, name, size.replicas)
		case !auto && size.changed("min", "max"):
			return ui.Usagef("pool %s has a fixed size: change --replicas, or have it sized by use with vela cluster pool edit %s --min %d --max %d --cpu <percentage>", name, name, size.least, max(size.most, size.least))
		case size.sized():
			err = size.into(&p.spec)
		default:
			err = r.askSize(ctx, &p.spec, true)
		}
		if err != nil {
			return err
		}
		question := fmt.Sprintf("Scale pool %s from %s to %s?", name, poolSizeOf(p.pool.Spec.Replicas, p.pool.Spec.Autoscaling), poolSizeOf(p.spec.Replicas, p.spec.Autoscaling))
		if changed, err := r.changePool(ctx, p, question); err != nil || !changed {
			return err
		}
		verb := "scale"
		again := sizeArgs(&p.spec)
		if auto != (p.spec.Autoscaling != nil) {
			verb = "edit"
		} else if auto {
			again = again[:2]
		}
		r.repeat(c.kind, verb, append([]ui.Arg{{Value: name}}, again...)...)
		return nil
	}, c.needsName("scale"), func([]string) error {
		if !size.sized() && !NewUI(c.streams).Interactive() {
			return ui.Usagef("how many clusters is required: %s", poolSizeFlags)
		}
		if size.changed("replicas") {
			return size.into(&v1beta1.ClusterPoolSpec{})
		}
		return nil
	})
}

const (
	editSize      = "size"
	editUpdates   = "updates"
	editBlueprint = "blueprint"
	editAll       = "all"
)

func (c poolCommands) edit() *cobra.Command {
	c.writing("update", "clusterpools")
	cmd := c.verb("edit [name]", "Change a pool.",
		"Change the size of a pool, how its clusters are replaced or the blueprint they follow or, from a file or in $EDITOR, anything of it. A change applies at once. "+
			"Which clusters it deletes or replaces is said first. --yes does not agree to replacing them: that takes --replace-clusters.",
		"vela cluster pool edit gpus\nvela cluster pool edit web --min 2 --max 6 --cpu 70 --yes\nvela cluster pool edit gpus --blueprint gpu@1.5.0 --replace-clusters --yes\nvela cluster pool edit -f gpus.yaml")
	file := addFileFlag(cmd, "the whole ClusterPool")
	size := &poolFlags{}
	size.addAll(cmd.Flags())
	blueprint := cmd.Flags().String("blueprint", "", "the blueprint its clusters follow; with a version, as in gpu@1.4.0, they are pinned to that")
	replace := cmd.Flags().Bool("replace-clusters", false, "with --yes, go ahead though clusters are replaced and everything on them deleted")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		var raw []byte
		if *file != "" {
			var err error
			if raw, err = r.readFile(*file); err != nil {
				return err
			}
			to, err := r.readSpec(c.kind, strings.Join(args, ""), raw)
			if err != nil {
				return err
			}
			args = []string{to.Metadata.Name}
		}
		p, err := r.poolToChange(ctx, args, "edit")
		if err != nil {
			return err
		}
		p.replace = *replace
		name := p.pool.Name
		if raw != nil {
			to, err := r.readSpec(c.kind, name, raw)
			if err != nil {
				return err
			}
			r.onlySpec(to)
			p.spec = to.is.(v1beta1.ClusterPoolSpec)
			_, err = r.changePool(ctx, p, "Change pool "+name+"?")
			return err
		}
		var again []ui.Arg
		if size.sized() || size.updated() || *blueprint != "" {
			if err := size.into(&p.spec); err != nil {
				return err
			}
			if *blueprint != "" {
				if err := r.poolBlueprint(ctx, p, *blueprint); err != nil {
					return err
				}
			}
		} else {
			what, err := r.Pick(ctx, "what to change", "", []ui.Option{{Value: editSize, Label: "Size", Note: poolSizeOf(p.spec.Replicas, p.spec.Autoscaling)}, {Value: editUpdates, Label: "How its clusters are replaced"},
				{Value: editBlueprint, Label: "Blueprint", Note: followed(p.spec.Template.Spec.BlueprintRef)}, {Value: editAll, Label: "Anything, in an editor"}})
			if err != nil {
				return err
			}
			switch what {
			case editSize:
				err = r.askSize(ctx, &p.spec, true)
				again = sizeArgs(&p.spec)
			case editUpdates:
				err = r.askUpdates(ctx, &p.spec)
				again = updateArgs(&p.spec)
				if p.pool.Spec.DeleteData && !p.spec.DeleteData {
					again = append(again, ui.Arg{Flag: "--delete-data=false"})
				}
			case editBlueprint:
				at := ""
				if at, err = r.askBlueprint(ctx, p.member(), nil); err == nil {
					again = []ui.Arg{{Flag: "--blueprint", Value: at}}
					err = r.poolBlueprint(ctx, p, at)
				}
			case editAll:
				return r.poolInEditor(ctx, p)
			}
			if err != nil {
				return err
			}
		}
		does := p.f.EffectOf(p.pool, &p.spec)
		if changed, err := r.changePool(ctx, p, "Change pool "+name+"?"); err != nil || !changed || len(again) == 0 {
			return err
		}
		if len(does.Replaced) > 0 && !does.Kept {
			again = append(again, ui.Arg{Flag: "--replace-clusters"})
		}
		r.repeat(c.kind, "edit", append([]ui.Arg{{Value: name}}, again...)...)
		return nil
	}, notEmpty(cmd, flagFile), notEmpty(cmd, "blueprint"), func(args []string) error {
		flags := size.sized() || size.updated() || *blueprint != ""
		if *file != "" {
			if flags {
				return ui.Usagef("-f is the whole pool: leave out the flags that say parts of it")
			}
			return nil
		}
		if err := c.needsName("edit")(args); err != nil {
			return err
		}
		if !flags && !NewUI(c.streams).Interactive() {
			return ui.Usagef("nothing to change: name it with a flag such as --replicas or --blueprint, or -f <file>")
		}
		if *blueprint != "" {
			_, _, err := atVersion(fleet.KindBlueprint, *blueprint)
			return err
		}
		return nil
	})
}

// member is a cluster that the pool would make now.
func (p *poolChange) member() *v1beta1.SpokeCluster {
	out := &v1beta1.SpokeCluster{ObjectMeta: metav1.ObjectMeta{Namespace: p.pool.Namespace, Name: p.pool.Name}, Spec: *p.spec.Template.Spec.DeepCopy()}
	if rev := p.f.StartsOn(p.pool); rev != nil {
		out.Status.DispatchedRevision = rev.Name
	}
	return out
}

func (r *fleetRun) poolBlueprint(ctx context.Context, p *poolChange, at string) error {
	ref, _, err := r.blueprintAt(ctx, p.f, p.member(), at)
	p.spec.Template.Spec.BlueprintRef = ref
	return err
}

func (r *fleetRun) poolInEditor(ctx context.Context, p *poolChange) error {
	name := p.pool.Name
	start, err := r.asFile(fleet.KindPool, name, p.is.Spec)
	if err != nil {
		return err
	}
	saved, err := r.inEditor(ctx, name, start, func(raw []byte) error {
		to, err := r.readSpec(fleet.KindPool, name, raw)
		if err != nil {
			return err
		}
		r.onlySpec(to)
		p.spec = to.is.(v1beta1.ClusterPoolSpec)
		_, err = r.changePool(ctx, p, "Change pool "+name+"?")
		return err
	})
	if err == nil && !saved {
		r.Notef("Nothing to change.")
	}
	return err
}

func (c poolCommands) remove() *cobra.Command {
	c.writing("delete", "clusterpools")
	cmd := c.verb("delete [name]", "Delete a pool and its clusters.", "Delete a pool. Its clusters and everything on them are deleted with it. One whose clusters have data on them is not deleted: --yes does not agree to that, and takes --delete-data.", "vela cluster pool delete gpus --yes\nvela cluster pool delete gpus --delete-data --yes")
	withData := cmd.Flags().Bool("delete-data", false, "delete the pool though there is data on its clusters")
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		name, err := r.pickSpec(ctx, c.kind, args, "delete")
		if err != nil {
			return err
		}
		f, err := fleet.Load(ctx, r.hub, r.ns)
		if err != nil {
			return err
		}
		pool, err := f.FindPool(r.ns, name)
		if err != nil {
			return err
		}
		if pool.DeletionTimestamp != nil {
			return errors.Errorf("pool %s is being deleted already", name)
		}
		needs := []assume.Need{fleetNeed("delete", "spokeclusters", r.ns, ""), fleetNeed("delete", "clusterpools", r.ns, name)}
		if *withData {
			needs = append(needs, fleetNeed("patch", "clusterpools", r.ns, name))
		}
		if err := r.may(needs...); err != nil {
			return err
		}
		if err := r.mayDeleteClusters(ctx); err != nil {
			return err
		}
		gone, err := fleet.Removing(ctx, r.hub, c.kind, r.ns, name)
		if err != nil {
			return err
		}
		data := f.DataOf(ctx, r.hub, pool)
		if err := r.loses(clusterdata.Says(data), *withData, "pool "+name); err != nil {
			return err
		}
		members := f.Members(pool)
		question := "Delete pool " + name + "?"
		if len(members) > 0 {
			names := make([]string, len(members))
			for i, sc := range members {
				names[i] = sc.Name
			}
			r.Notef("Its clusters and everything on them will be deleted: %s", strings.Join(names, ", "))
			if on := r.applicationsOn(ctx, names); len(on) > 0 {
				r.Notef("Applications are still on them: %s", strings.Join(on, ", "))
			}
			switch short, err := r.shortWithout(ctx, names); {
			case err != nil:
				r.Notef("Can't tell whether applications need them: %s", err)
			case short != "":
				r.Notef("That leaves too few clusters: %s", short)
			}
			question = fmt.Sprintf("Delete pool %s, with its %s?", name, clusters(len(members)))
		}
		if err := r.Confirm(ctx, question, ""); err != nil {
			return err
		}
		again := []ui.Arg{{Value: name}}
		if *withData || len(data) > 0 {
			was := pool.DeepCopy()
			pool.Spec.DeleteData = true
			if err := r.hub.Patch(ctx, pool, client.MergeFrom(was)); err != nil {
				return err
			}
			again = append(again, ui.Arg{Flag: "--delete-data"})
		}
		if err := gone.Remove(ctx, r.hub); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(r.Out, "Pool %s is being deleted.\n", name)
		r.repeat(c.kind, "delete", again...)
		return nil
	}, c.needsName("delete"))
}

// applicationsOn are the Applications with something on any of these clusters, or none where they can't be read.
func (r *fleetRun) applicationsOn(ctx context.Context, clusters []string) []string {
	var all v1beta1.ApplicationList
	if err := r.hub.List(ctx, &all); err != nil {
		return nil
	}
	var out []string
	for i := range all.Items {
		app := &all.Items[i]
		if slices.ContainsFunc(clusters, func(c string) bool { return fleet.OnCluster(app, c) != nil }) {
			out = append(out, app.Namespace+"/"+app.Name)
		}
	}
	return out
}

// shortWithout says which components need more clusters than are left without these, or that it can't be read.
func (r *fleetRun) shortWithout(ctx context.Context, clusters []string) (string, error) {
	f, err := minclusters.Load(ctx, r.hub, r.hub)
	if err != nil {
		return "", err
	}
	var short []minclusters.Need
	for _, c := range clusters {
		for _, n := range f.Keep(c) {
			if !slices.Contains(short, n) {
				short = append(short, n)
			}
		}
		f.Gone(c)
	}
	return minclusters.Says(short), nil
}
