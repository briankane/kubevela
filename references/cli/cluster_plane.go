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
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	corecommon "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/clusterrequires"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	"github.com/oam-dev/kubevela/pkg/utils/util"
)

// NewClusterPlaneCommand groups the commands for the planes that are on a cluster.
func NewClusterPlaneCommand(c common.Args, ioStreams util.IOStreams) *cobra.Command {
	p := clusterPlaneCommands{fleetCommands{args: c, streams: ioStreams}}
	cmd := &cobra.Command{
		Use:   "plane",
		Short: "Show and act on the planes of a cluster.",
		Long: "Show how a plane was set up on a cluster, approve a step of it that waits, run its workflow again or end it. " +
			"With --shared, the name is that of shared infrastructure, which has one plane.",
		Example: "vela cluster plane show data-eu postgres\nvela cluster plane approve data-eu postgres\nvela cluster plane restart vpc-eu --shared",
		Args:    usageArgs(cobra.NoArgs),
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
		// These go to the hub alone, so they do without the cluster gateway that `vela cluster` looks for.
		PersistentPreRunE: func(*cobra.Command, []string) error { return nil },
	}
	cmd.AddCommand(p.show(), p.approve(), p.restart(), p.terminate())
	return cmd
}

type clusterPlaneCommands struct{ fleetCommands }

// onPlane is one plane of one cluster, or of shared infrastructure.
type onPlane struct {
	*fleetRun

	sc    *v1beta1.SpokeCluster
	plane *v1beta1.SpokeClusterPlane
}

// flags are what the command to run next needs to be about the same plane.
func (p *onPlane) flags() string {
	name := p.sc.Name
	if clusterrequires.IsShared(p.sc) {
		return name + " --shared" + p.inNamespace()
	}
	return name + " " + p.plane.Name + p.inNamespace()
}

func (p *onPlane) String() string {
	if clusterrequires.IsShared(p.sc) {
		return "shared infrastructure " + p.sc.Name
	}
	return "plane " + p.plane.Name + " on " + p.sc.Name
}

// workflow is its workflow at the version it was last sent, or nil before that has started.
func workflowOf(p *v1beta1.SpokeClusterPlane) *corecommon.WorkflowStatus {
	if p.Run == nil || p.Run.Status.Workflow == nil || p.Run.Status.Workflow.AppRevision != p.Run.Version {
		return nil
	}
	return p.Run.Status.Workflow
}

func waitsForApproval(p *v1beta1.SpokeClusterPlane) bool {
	ws := workflowOf(p)
	return ws != nil && ws.Suspend && !ws.Terminated
}

func suspendedIn(ws *corecommon.WorkflowStatus) []string {
	var out []string
	add := func(s workflowv1alpha1.StepStatus) {
		if s.Phase == workflowv1alpha1.WorkflowStepPhaseSuspending {
			out = append(out, s.Name)
		}
	}
	for _, s := range ws.Steps {
		if len(s.SubStepsStatus) == 0 {
			add(s.StepStatus)
		}
		for _, sub := range s.SubStepsStatus {
			add(sub)
		}
	}
	return out
}

// ready has cmd do run on the plane that its arguments name, or that is picked of those that fit.
func (c clusterPlaneCommands) ready(cmd *cobra.Command, verb string, fits func(*v1beta1.SpokeClusterPlane) bool, run func(context.Context, *onPlane) error, checks ...func([]string) error) *cobra.Command {
	cmd.Use = verb + " [cluster] [plane]"
	cmd.Args = usageArgs(cobra.MaximumNArgs(2))
	shared := cmd.Flags().Bool("shared", false, "the name is that of shared infrastructure")
	usage := func() string {
		if *shared {
			return "vela cluster plane " + verb + " <name> --shared"
		}
		return "vela cluster plane " + verb + " <cluster> <plane>"
	}
	checks = append(checks, func(args []string) error {
		if *shared && len(args) > 1 {
			return ui.Usagef("shared infrastructure has one plane: %s", usage())
		}
		if len(args) == 1 && !*shared {
			return c.needs("plane", usage())(nil)
		}
		return c.needs("cluster", usage())(args)
	})
	return c.fleetCommands.ready(cmd, func(ctx context.Context, r *fleetRun, args []string) error {
		p, err := r.planeNamed(ctx, args, *shared, verb, usage(), fits)
		if err == nil {
			err = run(ctx, p)
		}
		if meta.IsNoMatchError(err) {
			return errors.New("clusters are not managed by this hub: install or upgrade the vela-core chart with enableClusterInfrastructure, and the CRDs under its crds/")
		}
		return err
	}, checks...)
}

func (r *fleetRun) planeNamed(ctx context.Context, args []string, shared bool, verb, usage string, fits func(*v1beta1.SpokeClusterPlane) bool) (*onPlane, error) {
	kind := "cluster"
	if shared {
		kind = "shared infrastructure"
	}
	some := func(sc *v1beta1.SpokeCluster) bool {
		for i := range sc.Status.Planes {
			if fits(&sc.Status.Planes[i]) {
				return true
			}
		}
		return false
	}
	name := ""
	if len(args) > 0 {
		name = args[0]
	} else {
		all, err := clusterrequires.List(ctx, r.hub, r.ns)
		if err != nil {
			return nil, err
		}
		var of []ui.Option
		for i := range all {
			if sc := &all[i]; clusterrequires.IsShared(sc) == shared && some(sc) {
				of = append(of, ui.Option{Value: sc.Name, Note: fleet.On(sc)})
			}
		}
		if len(of) == 0 {
			return nil, fmt.Errorf("there is no %s with a plane to %s in %s", kind, verb, r.ns)
		}
		if name, err = r.Pick(ctx, kind, usage, of); err != nil {
			return nil, err
		}
	}
	sc, err := r.clusterNamed(ctx, name, shared)
	if apierrors.IsNotFound(err) {
		return nil, fmt.Errorf("there is no %s %s in namespace %s", kind, name, r.ns)
	}
	if err != nil {
		return nil, err
	}
	plane := v1beta1.SharedInfrastructurePlane
	switch {
	case shared:
	case len(args) > 1:
		plane = args[1]
	default:
		var of []ui.Option
		for i := range sc.Status.Planes {
			if p := &sc.Status.Planes[i]; fits(p) {
				of = append(of, ui.Option{Value: p.Name, Note: string(p.Phase)})
			}
		}
		if len(of) == 0 {
			return nil, fmt.Errorf("there is no plane to %s on %s", verb, name)
		}
		if plane, err = r.Pick(ctx, "plane", usage, of); err != nil {
			return nil, err
		}
	}
	for i := range sc.Status.Planes {
		if p := &sc.Status.Planes[i]; p.Name == plane {
			return &onPlane{fleetRun: r, sc: sc, plane: p}, nil
		}
	}
	return nil, fmt.Errorf("plane %s is not on %s", plane, name)
}

func (r *fleetRun) clusterNamed(ctx context.Context, name string, shared bool) (*v1beta1.SpokeCluster, error) {
	key := types.NamespacedName{Namespace: r.ns, Name: name}
	if shared {
		si := &v1beta1.SharedInfrastructure{}
		if err := r.hub.Get(ctx, key, si); err != nil {
			return nil, err
		}
		return clusterrequires.Shared(si), nil
	}
	sc := &v1beta1.SpokeCluster{}
	return sc, r.hub.Get(ctx, key, sc)
}

func (p *onPlane) request(action v1beta1.ClusterPlaneAction, step string) v1beta1.ClusterPlaneRequest {
	return v1beta1.ClusterPlaneRequest{Action: action, Plane: p.plane.Name, Step: step}
}

// may has the rest of the command act as whoever may do action to the plane, where that can be done to it.
func (p *onPlane) may(action v1beta1.ClusterPlaneAction, step string) error {
	if err := fleet.CheckPlane(p.sc, p.request(action, step)); err != nil {
		return err
	}
	on := "spokeclusters/status"
	if clusterrequires.IsShared(p.sc) {
		on = "sharedinfrastructures/status"
	}
	return p.fleetRun.may(fleetNeed("patch", on, p.sc.Namespace, p.sc.Name))
}

func (p *onPlane) ask(ctx context.Context, action v1beta1.ClusterPlaneAction, step string) error {
	return fleet.ActOnPlane(ctx, p.hub, p.sc, p.request(action, step))
}

func (c clusterPlaneCommands) approve() *cobra.Command {
	c.writing("patch", "spokeclusters/status")
	cmd := &cobra.Command{
		Short:   "Approve a step of a plane that waits for it.",
		Long:    "Let a plane go on past a step that waits for approval. Where several wait, --step says which.",
		Example: "vela cluster plane approve data-eu postgres\nvela cluster plane approve data-eu postgres --step check",
	}
	step := cmd.Flags().String(FlagStep, "", "the step to approve")
	return c.ready(cmd, "approve", waitsForApproval, func(ctx context.Context, p *onPlane) error {
		chosen := *step
		if waiting := waitsForApproval(p.plane); waiting && chosen == "" {
			steps := suspendedIn(workflowOf(p.plane))
			switch len(steps) {
			case 0:
			case 1:
				chosen = steps[0]
			default:
				of := make([]ui.Option, len(steps))
				for i, s := range steps {
					of[i].Value = s
				}
				var err error
				if chosen, err = p.Pick(ctx, "step", "several wait for approval, name one with --step: "+strings.Join(steps, ", "), of); err != nil {
					return err
				}
			}
		}
		if err := p.may(v1beta1.ClusterPlaneResume, chosen); err != nil {
			return err
		}
		if err := p.ask(ctx, v1beta1.ClusterPlaneResume, chosen); err != nil {
			return err
		}
		what := "The workflow"
		if chosen != "" {
			what = "Step " + chosen
		}
		_, _ = fmt.Fprintf(p.Out, "%s of %s approved.\n", what, p)
		return nil
	}, notEmpty(cmd, FlagStep))
}

func (c clusterPlaneCommands) restart() *cobra.Command {
	c.writing("patch", "spokeclusters/status")
	cmd := &cobra.Command{
		Short:   "Run the workflow of a plane again.",
		Long:    "Run the workflow of a plane again from its first step.",
		Example: "vela cluster plane restart data-eu postgres --yes",
	}
	return c.ready(cmd, "restart", func(p *v1beta1.SpokeClusterPlane) bool { return workflowOf(p) != nil }, func(ctx context.Context, p *onPlane) error {
		return p.confirmed(ctx, v1beta1.ClusterPlaneRestart, "Restart", "Every step runs again.", "is to restart")
	})
}

func (c clusterPlaneCommands) terminate() *cobra.Command {
	c.writing("patch", "spokeclusters/status")
	cmd := &cobra.Command{
		Short:   "End the workflow of a plane.",
		Long:    "End the workflow of a plane where it stands. What it has applied stays, and the steps that remain are skipped.",
		Example: "vela cluster plane terminate data-eu postgres --yes",
	}
	return c.ready(cmd, "terminate", func(p *v1beta1.SpokeClusterPlane) bool {
		ws := workflowOf(p)
		return ws != nil && !ws.Finished && !ws.Terminated
	}, func(ctx context.Context, p *onPlane) error {
		return p.confirmed(ctx, v1beta1.ClusterPlaneTerminate, "Terminate", "Remaining steps are skipped.", "is to end")
	})
}

func (p *onPlane) confirmed(ctx context.Context, action v1beta1.ClusterPlaneAction, verb, means, done string) error {
	if err := p.may(action, ""); err != nil {
		return err
	}
	if err := p.Confirm(ctx, fmt.Sprintf("%s the workflow of %s? %s", verb, p, means), ""); err != nil {
		return err
	}
	if err := p.ask(ctx, action, ""); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(p.Out, "The workflow of %s %s.\n", p, done)
	return nil
}

// planeShown is what is shown of a plane on a cluster. What it is given is left out, since that can be a password.
type planeShown struct {
	Cluster    string                               `json:"cluster,omitempty"`
	Shared     string                               `json:"sharedInfrastructure,omitempty"`
	Name       string                               `json:"name"`
	Revision   string                               `json:"revision,omitempty"`
	Phase      v1beta1.SpokePlanePhase              `json:"phase"`
	Message    string                               `json:"message,omitempty"`
	Components []v1beta1.SpokeClusterPlaneComponent `json:"components,omitempty"`
	Workflow   *planeWorkflowShown                  `json:"workflow,omitempty"`
	Requested  *v1beta1.ClusterPlaneRequest         `json:"requested,omitempty"`
}

type planeWorkflowShown struct {
	Phase   workflowv1alpha1.WorkflowRunPhase     `json:"phase,omitempty"`
	Message string                                `json:"message,omitempty"`
	Suspend bool                                  `json:"suspend"`
	Steps   []workflowv1alpha1.WorkflowStepStatus `json:"steps"`
}

func (c clusterPlaneCommands) show() *cobra.Command {
	cmd := &cobra.Command{
		Short:   "Show how a plane stands on a cluster, with its steps and components.",
		Example: "vela cluster plane show data-eu postgres",
	}
	addFleetOutputFlag(cmd)
	return c.ready(cmd, "show", func(*v1beta1.SpokeClusterPlane) bool { return true }, func(_ context.Context, p *onPlane) error {
		shown := planeShown{Cluster: p.sc.Name, Name: p.plane.Name, Revision: p.plane.Revision, Phase: p.plane.Phase, Message: p.plane.Message, Components: p.plane.Components}
		of := [2]string{"Cluster", p.sc.Name}
		if clusterrequires.IsShared(p.sc) {
			shown.Cluster, shown.Shared = "", p.sc.Name
			of[0] = "Shared infrastructure"
		}
		ws := workflowOf(p.plane)
		if ws != nil {
			shown.Workflow = &planeWorkflowShown{Phase: ws.Phase, Message: ws.Message, Suspend: ws.Suspend, Steps: ws.Steps}
		}
		requested := ""
		if asked := p.sc.Status.PlaneRequest; asked != nil && (asked.Plane == p.plane.Name || clusterrequires.IsShared(p.sc)) {
			shown.Requested = asked
			requested = strings.TrimSpace(string(asked.Action)+" "+asked.Step) + " by " + cmp.Or(asked.Person, asked.By)
		}
		if p.output != ui.FormatTable {
			return p.Print(p.output, shown, ui.Table{})
		}
		facts := [][2]string{of, {"Plane", p.plane.Name}, {"Version", p.plane.Revision}, {"Status", string(p.plane.Phase)}, {"Message", p.plane.Message}, {"Requested", requested}}
		if ws == nil {
			facts = append(facts, [2]string{"Workflow", "waiting to start"})
		} else {
			facts = append(facts, [2]string{"Workflow", string(ws.Phase)})
			if waitsForApproval(p.plane) && shown.Requested == nil {
				facts = append(facts, [2]string{"Waits for approval", strings.Join(suspendedIn(ws), ", ")}, [2]string{"To approve", "vela cluster plane approve " + p.flags()})
			}
		}
		p.facts(facts)
		steps := ui.Table{Columns: []string{"STEP", "TYPE", "STATUS", "MESSAGE"}}
		if ws != nil {
			for _, s := range ws.Steps {
				steps.Rows = append(steps.Rows, []string{s.Name, s.Type, string(s.Phase), s.Message})
				for _, sub := range s.SubStepsStatus {
					steps.Rows = append(steps.Rows, []string{"  " + sub.Name, sub.Type, string(sub.Phase), sub.Message})
				}
			}
		}
		if err := p.section("Steps", steps); err != nil {
			return err
		}
		components := ui.Table{Columns: []string{"COMPONENT", "STATUS", "MESSAGE"}}
		for _, x := range p.plane.Components {
			components.Rows = append(components.Rows, []string{x.Name, string(x.Phase), x.Message})
		}
		return p.section("Components", components)
	})
}

// planesHeld is an error where a plane that ro sent to a cluster waits for approval. What can't be read is left to the rollout.
func (r *fleetRun) planesHeld(ctx context.Context, ro *fleet.Rollout) error {
	for _, one := range append([]*fleet.Rollout{ro}, ro.Children...) {
		if one.Over() || one.Status.Request != nil {
			continue
		}
		for _, c := range one.Status.Clusters {
			if c.Status != v1beta1.RolloutClusterMoving {
				continue
			}
			sc := &v1beta1.SpokeCluster{}
			if err := r.hub.Get(ctx, client.ObjectKey{Namespace: one.Metadata.Namespace, Name: c.Name}, sc); err != nil || sc.Status.DispatchedRevision != c.To || sc.Status.PlaneRequest != nil {
				continue
			}
			for i := range sc.Status.Planes {
				if p := &sc.Status.Planes[i]; waitsForApproval(p) {
					on := &onPlane{fleetRun: r, sc: sc, plane: p}
					return ui.Exit(ui.CodeSuspended, "rollout %s waits for approval of %s: `vela cluster plane approve %s`", one.Metadata.Name, on, on.flags())
				}
			}
		}
	}
	return nil
}
