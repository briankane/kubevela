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
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	querytypes "github.com/oam-dev/kubevela/pkg/utils/types"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// managedClusterCommands builds the commands of one cluster, whether KubeVela made it or only connects to it.
type managedClusterCommands struct{ fleetCommands }

// NewManagedClusterCommands are show, create, edit and delete of `vela cluster`.
func NewManagedClusterCommands(c common.Args, ioStreams util.IOStreams) []*cobra.Command {
	m := managedClusterCommands{fleetCommands{args: c, streams: ioStreams}}
	return []*cobra.Command{m.show(), m.create(), m.edit(), m.remove()}
}

// ready has cmd, which is of one cluster, do run on the hub.
func (c managedClusterCommands) ready(cmd *cobra.Command, run func(context.Context, *fleetRun, []string) error, checks ...func([]string) error) *cobra.Command {
	cmd.Args = usageArgs(cobra.MaximumNArgs(1))
	return c.managing(cmd, run, checks...)
}

// managing has cmd do run on the hub. It does without a cluster gateway, where `vela cluster` otherwise insists on one.
func (c managedClusterCommands) managing(cmd *cobra.Command, run func(context.Context, *fleetRun, []string) error, checks ...func([]string) error) *cobra.Command {
	cmd.PersistentPreRunE = func(cmd *cobra.Command, _ []string) error {
		cli, err := c.args.GetClient()
		if err != nil {
			return errors.Wrap(err, "failed to get k8s client")
		}
		if svc, err := multicluster.GetClusterGatewayService(cmd.Context(), cli); err == nil {
			multicluster.ClusterGatewaySecretNamespace = svc.Namespace
		}
		return nil
	}
	return c.fleetCommands.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		err := run(ctx, r, args)
		if meta.IsNoMatchError(err) {
			return errors.New("clusters are not managed by this hub: install or upgrade the vela-core chart with enableClusterInfrastructure, and the CRDs under its crds/")
		}
		return err
	}, checks...)
}

func (r *fleetRun) pickCluster(ctx context.Context, args []string, verb string, of []*fleet.Cluster) (string, error) {
	if len(args) > 0 {
		return args[0], nil
	}
	options := make([]ui.Option, 0, len(of))
	for _, c := range of {
		note := c.Status.DispatchedRevision
		if ref := c.Spec.BlueprintRef; ref != nil && c.Blueprint != nil {
			note = ref.Name + " " + c.Blueprint.Version
		}
		options = append(options, ui.Option{Value: c.Metadata.Name, Note: strings.TrimSpace(c.Alias + "  " + note)})
	}
	return r.Pick(ctx, "cluster", usageOf(fleet.KindCluster, verb), options)
}

// clusterOf is the cluster that KubeVela manages by a name in the namespace.
func (r *fleetRun) clusterOf(ctx context.Context, f *fleet.Fleet, name string) (*v1beta1.SpokeCluster, error) {
	sc, err := fleet.FindCluster(f.Spokes, name)
	var gone *fleet.NotFoundError
	if !errors.As(err, &gone) {
		return sc, err
	}
	// Whoever may not look further is told of the namespace they asked for.
	if all, elsewhere := clusterrequires.List(ctx, r.hub, ""); elsewhere == nil {
		if at, found := fleet.FindCluster(all, name); found == nil {
			return nil, errors.Errorf("cluster %s is in the namespace %s: add -n %s", name, at.Namespace, at.Namespace)
		}
	}
	return nil, &fleet.NotFoundError{Kind: fleet.KindCluster, Namespace: r.ns, Name: name}
}

// joinedOnly is the cluster of a name that the hub can reach and KubeVela does not manage, or nil.
func (r *fleetRun) joinedOnly(ctx context.Context, name string) *fleet.Joined {
	vc, err := multicluster.GetVirtualCluster(ctx, r.hub, name)
	if err != nil {
		return nil
	}
	return joinedAs(*vc)
}

func joinedAs(vc multicluster.VirtualCluster) *fleet.Joined {
	out := &fleet.Joined{Name: vc.Name, Alias: vc.Alias}
	if vc.Object != nil && vc.Name != multicluster.ClusterLocalName {
		at := vc.Object.GetCreationTimestamp()
		out.Created = &at
	}
	return out
}

// clusterShown is a cluster, with what was asked for of it. What was not asked for is nil, and left out.
type clusterShown struct {
	*fleet.Cluster `json:",inline"`

	Applications []fleet.ClusterApplication `json:"applications,omitzero"`
	History      []fleet.HistoryEntry       `json:"history,omitzero"`
	Resources    []fleet.PlaneResource      `json:"resources,omitzero"`
	// Reads is what planes read of each other, in this cluster and between it and others.
	Reads []fleet.PlaneFlow `json:"reads,omitzero"`
}

// clusterParts are the flags that choose what is shown.
type clusterParts struct{ planes, apps, history, resources, tree bool }

func (p clusterParts) any() bool { return p != clusterParts{} }

func (c managedClusterCommands) show() *cobra.Command {
	cmd := &cobra.Command{
		Use: "show [cluster]", Short: "Show a cluster: its health, its blueprint and its planes.",
		Long: "Show how a cluster is, the version of the blueprint it is on, and its planes. The flags show more of it, one part each. " +
			"No value that is set on a plane, or that one gives, is shown, since it can be a password.",
		Example: "vela cluster show data-eu\nvela cluster show data-eu --apps --history\nvela cluster show data-eu --tree\nvela cluster show data-eu -o yaml",
	}
	want := &clusterParts{}
	cmd.Flags().BoolVar(&want.planes, "planes", false, "show its planes, with their components")
	cmd.Flags().BoolVar(&want.apps, "apps", false, "show the applications on it")
	cmd.Flags().BoolVar(&want.history, "history", false, "show what rollouts did to it")
	cmd.Flags().BoolVar(&want.resources, "resources", false, "show what its planes made, read from the cluster")
	cmd.Flags().BoolVar(&want.tree, "tree", false, "show what its planes read of each other, and of other clusters")
	addFleetOutputFlag(cmd)
	return c.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		f, err := fleet.Load(ctx, r.hub, r.ns)
		if meta.IsNoMatchError(err) {
			f, err = &fleet.Fleet{}, nil
		}
		if err != nil {
			return err
		}
		var joined []fleet.Joined
		if len(args) == 0 {
			if all, err := multicluster.ListVirtualClusters(ctx, r.hub); err == nil {
				for _, vc := range all {
					joined = append(joined, *joinedAs(vc))
				}
			}
		}
		name, err := r.pickCluster(ctx, args, "show", f.Clusters(joined))
		if err != nil {
			return err
		}
		return r.showCluster(ctx, f, name, *want)
	}, c.needs("cluster", usageOf(fleet.KindCluster, "show")))
}

func (r *fleetRun) showCluster(ctx context.Context, f *fleet.Fleet, name string, want clusterParts) error {
	sc, err := r.clusterOf(ctx, f, name)
	var gone *fleet.NotFoundError
	if err != nil && !errors.As(err, &gone) {
		return err
	}
	at := r.joinedOnly(ctx, name)
	out := clusterShown{}
	switch {
	case sc != nil:
		alias := ""
		if at != nil {
			alias = at.Alias
		}
		out.Cluster = f.ShowCluster(sc, alias).WithoutOutputs()
	case at != nil:
		out.Cluster = at.Unmanaged()
	default:
		return err
	}
	if want.apps {
		if out.Applications, err = fleet.ApplicationsOn(ctx, r.hub, name); err != nil {
			return err
		}
	}
	if sc != nil {
		if want.history {
			out.History = f.History(sc)
		}
		if want.resources {
			if out.Resources, err = fleet.Resources(ctx, r.hub, sc); err != nil {
				return err
			}
		}
		if want.tree {
			out.Reads = readsAround(f, sc)
		}
	}
	if r.output != ui.FormatTable {
		return r.Print(r.output, out, ui.Table{})
	}
	return r.printCluster(sc, out, want)
}

// readsAround is what the planes of sc read, and what those of other clusters read of it, without the values.
func readsAround(f *fleet.Fleet, sc *v1beta1.SpokeCluster) []fleet.PlaneFlow {
	out := append([]fleet.PlaneFlow{}, f.Flows(sc)...)
	for i := range f.Spokes {
		if o := &f.Spokes[i]; o.UID != sc.UID && fleet.Near(sc, o) {
			for _, flow := range f.Flows(o) {
				if flow.From.Of == sc.Name {
					out = append(out, flow)
				}
			}
		}
	}
	for i := range out {
		for j := range out[i].Items {
			out[i].Items[j].Value = ""
		}
	}
	return out
}

func (r *fleetRun) printCluster(sc *v1beta1.SpokeCluster, c clusterShown, want clusterParts) error {
	if !want.any() {
		if err := r.clusterFacts(sc, c.Cluster); err != nil {
			return err
		}
	}
	all := []struct {
		shown bool
		title string
		table ui.Table
		none  string
	}{
		{want.planes, "Planes", planeParts(c.Cluster), "It has no planes."},
		{want.apps, "Applications", applicationRows(c.Applications), "There are no applications on it."},
		{want.history, "History", historyRows(c.History), "No rollout has had it."},
		{want.resources, "Resources", resourceRows(c.Resources), "Its planes have made nothing."},
	}
	for _, s := range all {
		if !s.shown {
			continue
		}
		if len(s.table.Rows) == 0 {
			r.Notef("%s", s.none)
		} else if err := r.section(s.title, s.table); err != nil {
			return err
		}
	}
	if want.tree {
		if c.Unmanaged || len(c.Status.Planes) == 0 {
			r.Notef("It has no planes.")
			return nil
		}
		_, _ = fmt.Fprint(r.Out, "\n"+util.SanitizeTerminal(clusterTree(c)))
	}
	return nil
}

func (r *fleetRun) clusterFacts(sc *v1beta1.SpokeCluster, c *fleet.Cluster) error {
	if c.Unmanaged {
		r.facts([][2]string{{"Name", c.Metadata.Name}, {"Alias", c.Alias}, {"Joined", timeSince(c.Metadata.CreationTimestamp)}, {"Blueprint", "none"}})
		r.Notef("It is only joined: KubeVela deploys to it, and does not manage it.")
		return nil
	}
	st := c.Status
	info := st.ClusterInfo
	if info == nil {
		info = &fleet.ClusterInfo{}
	}
	nodes := ""
	if n := info.Nodes; n != nil {
		nodes = fmt.Sprintf("%d of %d ready", n.Ready, n.Total)
	}
	health := fleet.HealthOf(sc)
	if string(st.Connection) == health {
		health = ""
	}
	waits := func(of string) string {
		if held := meta.FindStatusCondition(st.Conditions, of); held != nil && held.Status == metav1.ConditionTrue {
			return held.Message
		}
		return ""
	}
	deleting, upgrade := "", waits(tenancy.ConditionUpgradeHeld)
	if c.Metadata.Deleting {
		deleting = cmp.Or(waits(tenancy.ConditionRemovalHeld), "it is being deleted")
	}
	pool, rollout := "", ""
	if c.Pool != nil {
		pool = c.Pool.Name
	}
	if c.Rolling {
		rollout = st.Rollout.Name
	}
	r.facts([][2]string{{"Name", c.Metadata.Name}, {"Alias", c.Alias}, {"Deleting", deleting}, {"Mode", string(c.Spec.Mode)}, {"Pool", pool},
		{"Connection", connectionString(sc)}, {"Health", health}, {"Blueprint", standsOn(c)}, {"Upgrade", upgrade}, {"Rollout", rollout},
		{"Kubernetes", info.KubernetesVersion}, {"Platform", info.Platform}, {"Region", info.Region}, {"Nodes", nodes},
		{"Needs a new cluster", st.NeedsReplacement}, {"When deleted", whenDeleted(sc)}})
	planes := ui.Table{Columns: []string{"PLANE", "STAGE", "VERSION", "STATUS", "SETS", "MESSAGE"}}
	for _, p := range st.Planes {
		planes.Rows = append(planes.Rows, []string{p.Name, string(p.Stage), planeVersionOf(c, p), string(p.Phase), strings.Join(c.Spec.Properties[p.Name], ", "), p.Message})
	}
	wrong := ui.Table{Columns: []string{"CONDITION", "REASON", "MESSAGE"}}
	for _, x := range st.Conditions {
		// Health says what holds a removal.
		if x.Status != "True" && x.Type != tenancy.ConditionRemovalHeld {
			wrong.Rows = append(wrong.Rows, []string{x.Type, x.Reason, x.Message})
		}
	}
	runs, failed := poolRuns(map[string][]fleet.PoolRun{c.Metadata.Name: st.PoolOperations}, false)
	if err := r.sections([]section{{"Planes", planes}, {"What its pool ran", runs}, {"Requires", requirementRows(st.Requirements)}, {"Shared infrastructure", sharedRows(c.Spec.Shared, st.Shared)}, {"Not met", wrong}}); err != nil {
		return err
	}
	r.sayFailed(failed)
	return nil
}

func requirementRows(all []v1beta1.SpokeClusterRequirement) ui.Table {
	out := ui.Table{Columns: []string{"REQUIRES", "BLUEPRINT", "VERSION", "CLUSTERS", "MET", "MESSAGE"}}
	for _, q := range all {
		var on []string
		for _, x := range q.Clusters {
			on = append(on, x.Name)
		}
		met := "no"
		if q.Met {
			met = "yes"
		}
		out.Rows = append(out.Rows, []string{q.Name, q.Blueprint, q.Version, strings.Join(on, ", "), met, q.Message})
	}
	return out
}

func sharedRows(named map[string]v1beta1.SharedInfrastructureReference, uses []v1beta1.SharedInfrastructureUse) ui.Table {
	out := ui.Table{Columns: []string{"NAME", "SHARED INFRASTRUCTURE", "READY"}}
	for _, name := range slices.Sorted(maps.Keys(named)) {
		ready := "no"
		if slices.ContainsFunc(uses, func(u v1beta1.SharedInfrastructureUse) bool { return u.Name == name && u.Ready }) {
			ready = "yes"
		}
		out.Rows = append(out.Rows, []string{name, named[name].Name, ready})
	}
	return out
}

// standsOn is the blueprint that c follows and the version it is on.
func standsOn(c *fleet.Cluster) string {
	ref := c.Spec.BlueprintRef
	if ref == nil {
		if was := c.Status.AssignedBlueprint; was != nil {
			return "none, while what " + stringOf(was) + " installed is being removed"
		}
		return "none"
	}
	on := versionOf(ref.Name, cmp.Or(c.Status.DispatchedRevision, ref.Revision))
	out := strings.TrimSpace(ref.Name + " " + on)
	newest := versionOf(ref.Name, c.Newest)
	switch {
	case ref.Revision != "":
		out += ", pinned"
	case on == "":
		return out + ", not set up yet"
	}
	if newest != "" && newest != on {
		out += " (the newest is " + newest + ")"
	}
	return out
}

func stringOf(at *v1beta1.BlueprintReference) string {
	return strings.TrimSpace(at.Name + " " + versionOf(at.Name, at.Revision))
}

// whenDeleted says what becomes of the cluster itself.
func whenDeleted(sc *v1beta1.SpokeCluster) string {
	switch {
	case sc.TakesDown():
		return "the cluster is destroyed"
	case sc.Spec.Mode == v1beta1.SpokeClusterModeProvision, sc.Spec.DeletionPolicy == v1beta1.SpokeDeletionPolicyOrphan:
		return "the cluster keeps running"
	}
	return "the cluster keeps running, and leaves the hub"
}

func planeVersionOf(c *fleet.Cluster, p v1beta1.SpokeClusterPlane) string {
	if c.Blueprint != nil {
		for _, of := range c.Blueprint.Planes {
			if of.Name == p.Name {
				return versionOf(of.Plane, p.Revision)
			}
		}
	}
	return p.Revision
}

func planeParts(c *fleet.Cluster) ui.Table {
	out := ui.Table{Columns: []string{"PLANE", "COMPONENT", "VERSION", "STATUS", "MESSAGE"}}
	for _, p := range c.Status.Planes {
		out.Rows = append(out.Rows, []string{p.Name, "", planeVersionOf(c, p), string(p.Phase), p.Message})
		for _, x := range p.Components {
			out.Rows = append(out.Rows, []string{p.Name, x.Name, "", string(x.Phase), x.Message})
		}
	}
	return out
}

func applicationRows(all []fleet.ClusterApplication) ui.Table {
	out := ui.Table{Columns: []string{"NAMESPACE", "APPLICATION", "HEALTH", "COMPONENTS", "ALSO ON", "DEPLOYED", "MESSAGE"}}
	for _, a := range all {
		var names, says []string
		for _, x := range a.Components {
			names = append(names, x.Name)
			if x.Message != "" {
				says = append(says, x.Name+": "+x.Message)
			}
		}
		out.Rows = append(out.Rows, []string{a.Namespace, a.Name, string(a.Health), strings.Join(names, ", "), strings.Join(a.AlsoOn, ", "), timeSince(a.DeployedAt), strings.Join(says, "; ")})
	}
	return out
}

func historyRows(all []fleet.HistoryEntry) ui.Table {
	out := ui.Table{Columns: []string{"ROLLOUT", "FROM", "TO", "MOVED", "STATUS", "BY"}}
	for _, h := range all {
		phase := string(h.Rollout.Phase)
		if h.PutBack {
			phase = strings.TrimSpace(phase + ", put back")
		}
		out.Rows = append(out.Rows, []string{h.Rollout.Name, revisionVersion(h.From), revisionVersion(h.To), timeSince(h.MovedAt), phase, h.Rollout.By})
	}
	return out
}

// revisionVersion is a revision with its version set apart, as in gpu 1.4.0. The blueprint can be another than the one it follows now.
func revisionVersion(revision string) string {
	if i := strings.LastIndex(revision, "-v"); i > 0 {
		return revision[:i] + " " + revision[i+len("-v"):]
	}
	return revision
}

func resourceRows(all []fleet.PlaneResource) ui.Table {
	out := ui.Table{Columns: []string{"PLANE", "COMPONENT", "CLUSTER", "KIND", "NAMESPACE", "NAME", "STATUS"}}
	for _, x := range all {
		status := ""
		switch {
		case x.Missing:
			status = "missing"
		case x.Unread:
			status = "could not be read"
		case x.ResourceTree != nil:
			status = string(x.ResourceTree.HealthStatus.Status)
		}
		out.Rows = append(out.Rows, []string{x.Plane, x.Component, x.Cluster, x.Kind, x.Namespace, x.Name, status})
		if x.ResourceTree != nil {
			out.Rows = append(out.Rows, below(x, x.ResourceTree.LeafNodes, "  ")...)
		}
	}
	return out
}

func below(of fleet.PlaneResource, nodes []*querytypes.ResourceTreeNode, indent string) [][]string {
	var out [][]string
	for _, n := range nodes {
		out = append(out, []string{of.Plane, of.Component, of.Cluster, n.Kind, n.Namespace, indent + n.Name, string(n.HealthStatus.Status)})
		out = append(out, below(of, n.LeafNodes, indent+"  ")...)
	}
	return out
}

type branch struct {
	text string
	sub  []branch
}

func (b branch) write(to *strings.Builder, indent string) {
	for i, s := range b.sub {
		mark, next := "├─ ", "│  "
		if i == len(b.sub)-1 {
			mark, next = "└─ ", "   "
		}
		to.WriteString(indent + mark + util.SanitizeTerminalLine(s.text) + "\n")
		s.write(to, indent+next)
	}
}

// clusterTree is each plane with what it reads, and then what of other clusters reads it.
func clusterTree(c clusterShown) string {
	name := c.Metadata.Name
	own, others := branch{}, branch{}
	for _, p := range c.Status.Planes {
		b := branch{text: p.Name + "  " + string(p.Phase)}
		for _, flow := range c.Reads {
			if flow.To.Of != name || flow.To.Plane != p.Name {
				continue
			}
			from := flow.From.Plane
			if flow.From.Of != name {
				from = strings.TrimSpace(flow.From.Of + " " + from)
			}
			b.sub = append(b.sub, branch{text: "reads " + from + ": " + outputsOf(flow)})
		}
		own.sub = append(own.sub, b)
	}
	for _, flow := range c.Reads {
		if flow.To.Of != name {
			others.sub = append(others.sub, branch{text: fmt.Sprintf("%s %s reads %s: %s", flow.To.Of, flow.To.Plane, flow.From.Plane, outputsOf(flow))})
		}
	}
	var out strings.Builder
	out.WriteString(name + "\n")
	own.write(&out, "")
	if len(others.sub) > 0 {
		out.WriteString("\nUsed by\n")
		others.write(&out, "")
	}
	return out.String()
}

func outputsOf(flow fleet.PlaneFlow) string {
	var out []string
	for _, i := range flow.Items {
		if name := i.Read[strings.LastIndex(i.Read, ".")+1:]; !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return strings.Join(out, ", ")
}
