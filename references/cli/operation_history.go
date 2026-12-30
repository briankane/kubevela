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
	"slices"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"k8s.io/apimachinery/pkg/api/equality"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/duration"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access/sessions"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
	"github.com/oam-dev/kubevela/pkg/utils/common"
	cmdutil "github.com/oam-dev/kubevela/pkg/utils/util"
)

const (
	// FlagRunStatus command flag for how the runs listed stand.
	FlagRunStatus = "status"
	// FlagStartedBy command flag for who or what started the runs listed.
	FlagStartedBy = "started-by"

	runWaits      = "Waiting for Approval"
	runUnfinished = "unfinished"
)

// operationRun is an Operation in a list. It leaves out the parameters, which may hold what only the run's own page should show.
type operationRun struct {
	Name      string                    `json:"name"`
	Namespace string                    `json:"namespace"`
	Template  string                    `json:"template"`
	Target    *v2alpha1.OperationTarget `json:"target,omitempty"`
	// Pool and Shared are the pool or shared infrastructure it was run on.
	Pool     string   `json:"pool,omitempty"`
	Shared   string   `json:"sharedInfrastructure,omitempty"`
	Clusters []string `json:"clusters,omitempty"`
	Phase    string   `json:"phase"`
	// AwaitsApproval is whether it is held until somebody approves it.
	AwaitsApproval bool   `json:"awaitsApproval,omitempty"`
	Message        string `json:"message,omitempty"`
	// StartedBy is a person, a role as <project>/<role>, a trigger, or the Operation that Parent names.
	StartedBy      string       `json:"startedBy,omitempty"`
	Trigger        string       `json:"trigger,omitempty"`
	Parent         string       `json:"parent,omitempty"`
	CreationTime   metav1.Time  `json:"creationTime"`
	StartTime      *metav1.Time `json:"startTime,omitempty"`
	CompletionTime *metav1.Time `json:"completionTime,omitempty"`
}

func runOf(op *v2alpha1.Operation) operationRun {
	r := operationRun{Name: op.Name, Namespace: op.Namespace, Template: op.Spec.Template, Target: op.Spec.Target, Clusters: op.Spec.Clusters,
		Pool: op.Labels[fleet.LabelOperationPool], Shared: op.Labels[fleet.LabelOperationInfrastructure],
		Phase: cmp.Or(string(op.Status.Phase), string(v2alpha1.OperationPhasePending)), AwaitsApproval: op.AwaitsApproval(), Message: op.Status.Message,
		CreationTime: op.CreationTimestamp, CompletionTime: op.Status.CompletionTime}
	if !op.Status.StartTime.IsZero() {
		r.StartTime = &op.Status.StartTime
	}
	if o := metav1.GetControllerOf(op); o != nil && o.Kind == v2alpha1.OperationKind {
		r.Parent = o.Name
	}
	user := ""
	if op.Spec.Invoker != nil {
		user = op.Spec.Invoker.User
	}
	account := strings.HasPrefix(user, "system:serviceaccount:")
	// A trigger acts as a ServiceAccount, so a label on what a person ran says nothing.
	if account {
		r.Trigger = op.Labels[fleet.LabelOperationTrigger]
	}
	ns, role, assumed := sessions.RoleOf(user)
	switch {
	case r.Parent != "":
		r.StartedBy = r.Parent
	case r.Trigger != "":
		r.StartedBy = r.Trigger
	case assumed:
		r.StartedBy = ns + "/" + role
	default:
		r.StartedBy = strings.TrimPrefix(user, "system:serviceaccount:")
	}
	return r
}

func (r *operationRun) over() bool {
	return (&v2alpha1.Operation{Status: v2alpha1.OperationStatus{Phase: v2alpha1.OperationPhase(r.Phase)}}).IsTerminal()
}

func (r *operationRun) state() string {
	if r.AwaitsApproval {
		return runWaits
	}
	return r.Phase
}

// on is what it was run on, in a few words.
func (r *operationRun) on() string {
	switch t := r.Target; {
	case t != nil && t.OfApplication() && t.Kind == v2alpha1.OperationTargetComponent:
		return t.Application + "/" + t.Name
	case t != nil && t.OfApplication():
		return t.Name
	case t != nil:
		return string(t.Kind) + " " + t.Name
	case r.Pool != "":
		return "pool " + r.Pool
	case r.Shared != "":
		return "shared " + r.Shared
	}
	return clustersOf(r.Clusters)
}

func clustersOf(names []string) string {
	const shown = 3
	if len(names) > shown {
		return fmt.Sprintf("%s and %d more", strings.Join(names[:shown], ", "), len(names)-shown)
	}
	return strings.Join(names, ", ")
}

func (r *operationRun) took() string {
	if r.StartTime == nil || r.over() && r.CompletionTime == nil {
		return ""
	}
	end := time.Now()
	if r.over() {
		end = r.CompletionTime.Time
	}
	return duration.HumanDuration(end.Sub(r.StartTime.Time))
}

var runStatuses = []string{string(v2alpha1.OperationPhasePending), string(v2alpha1.OperationPhaseRunning), string(v2alpha1.OperationPhaseSuspended),
	string(v2alpha1.OperationPhaseSucceeded), string(v2alpha1.OperationPhaseFailed), string(v2alpha1.OperationPhaseCancelled), runUnfinished}

// runsWanted is whether --status and --started-by ask for a run.
func runsWanted(cmd *cobra.Command) (func(*operationRun) bool, error) {
	for _, f := range []string{FlagRunStatus, FlagStartedBy} {
		if flag := cmd.Flags().Lookup(f); flag.Changed && flag.Value.String() == "" {
			return nil, ui.Usagef("--%s must not be empty", f)
		}
	}
	status, by := cmd.Flags().Lookup(FlagRunStatus).Value.String(), cmd.Flags().Lookup(FlagStartedBy).Value.String()
	if status != "" && !slices.ContainsFunc(runStatuses, func(s string) bool { return strings.EqualFold(s, status) }) {
		return nil, ui.Usagef("--%s %s is not one of %s", FlagRunStatus, status, strings.ToLower(strings.Join(runStatuses, ", ")))
	}
	return func(r *operationRun) bool {
		switch {
		case by != "" && r.StartedBy != by:
			return false
		case status == "":
			return true
		case strings.EqualFold(status, runUnfinished):
			return !r.over()
		}
		return strings.EqualFold(status, r.Phase)
	}, nil
}

// placeOrGone is the place that at names. One that is gone is still where its runs were.
func placeOrGone(ctx context.Context, hub client.Reader, at *fleet.Place, ns string) (place *fleet.Place, gone, err error) {
	place, err = fleet.FindPlace(ctx, hub, at.Kind, ns, at.Name)
	var missing *fleet.NotFoundError
	if !errors.As(err, &missing) {
		return place, nil, err
	}
	place = &fleet.Place{Kind: at.Kind, Namespace: ns, Name: at.Name}
	if at.Kind == fleet.KindCluster {
		place.Clusters = []string{at.Name}
	}
	return place, err, nil
}

// NewOperationHistoryCommand creates the `vela operation history` command.
func NewOperationHistoryCommand(c common.Args, streams cmdutil.IOStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "history",
		Short: "List the Operations that have run, and those running now.",
		Long: "List the Operations that have run and those running now, the newest first: against an Application and its components (--app), " +
			"against one component (--app with --component), on a cluster, a pool or shared infrastructure (--cluster-target, --pool, " +
			"--shared), or, with none of them, every one in the namespace. See one with `vela op status`.",
		Example: "vela op history --app payments\nvela op history --pool web --status failed\nvela op history --status unfinished -A\n" +
			"vela op history --cluster-target eu-1 -o json",
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, u := contextOf(cmd), NewUI(streams)
			output, err := cmd.Flags().GetString("output")
			if err != nil {
				return err
			}
			if !slices.Contains([]string{ui.FormatTable, ui.FormatJSON, ui.FormatYAML}, output) {
				return ui.Usagef("-o %s is not one of table, json, yaml", output)
			}
			wanted, err := runsWanted(cmd)
			if err != nil {
				return err
			}
			at, err := operationPlace(cmd)
			if err != nil {
				return err
			}
			target, err := operationTarget(cmd)
			if err != nil {
				return ui.Usagef("%w", err)
			}
			ns, all, err := historyNamespace(cmd, c, at)
			if err != nil {
				return err
			}
			hub, err := c.GetClient()
			if err != nil {
				return fmt.Errorf("failed to get k8s client: %w", err)
			}
			var gone error
			on := ""
			if at != nil {
				if at, gone, err = placeOrGone(ctx, hub, at, ns); err != nil {
					return fleetError(err)
				}
				on = fmt.Sprintf(" on %s %s", at.Kind, at.Name)
			}
			ops, err := operationsIn(ctx, hub, ns)
			if err != nil {
				return err
			}
			runs, ran := []operationRun{}, 0
			for i := range ops {
				op := &ops[i]
				if at != nil && !at.Has(op) || target != nil && !ranAgainst(op, target) {
					continue
				}
				ran++
				if r := runOf(op); wanted(&r) {
					runs = append(runs, r)
				}
			}
			if ran == 0 && target != nil {
				on = fmt.Sprintf(" against %s %s", target.Kind, target.Name)
				if !all {
					err := hub.Get(ctx, client.ObjectKey{Namespace: ns, Name: target.ApplicationName()}, &v1beta1.Application{})
					if kerrors.IsNotFound(err) {
						gone = fmt.Errorf("there is no Application %s in namespace %s", target.ApplicationName(), ns)
					}
				}
			}
			if ran == 0 && gone != nil {
				return gone
			}
			slices.SortStableFunc(runs, func(a, b operationRun) int {
				return cmp.Or(b.CreationTime.Compare(a.CreationTime.Time), strings.Compare(a.Namespace+"/"+a.Name, b.Namespace+"/"+b.Name))
			})
			if err := u.Print(output, runs, runTable(runs, all, noRuns(ns, on, ran))); err != nil {
				return err
			}
			if len(runs) > 0 && at != nil && u.Interactive() && output == ui.FormatTable {
				u.Notef("See one with: vela op status <name> -n %s", ns)
			}
			return nil
		},
	}
	addOperationTargetFlags(cmd)
	addOperationPlaceFlags(cmd)
	// These flags say what to run on elsewhere.
	for flag, usage := range map[string]string{App: "the Application whose runs to list, those of its components too", FlagComponent: "only the runs of this component of the Application",
		FlagClusterTarget: "the cluster whose runs to list", FlagPool: "the pool whose runs to list", FlagShared: "the shared infrastructure whose runs to list"} {
		cmd.Flags().Lookup(flag).Usage = usage
	}
	cmd.Flags().String(FlagRunStatus, "", "only those that are "+strings.ToLower(strings.Join(runStatuses, ", ")))
	cmd.Flags().String(FlagStartedBy, "", "only those started by this person, role or trigger, as STARTED BY has it")
	addFleetOutputFlag(cmd)
	addAllNamespacesFlag(cmd)
	addNamespaceAndEnvArg(cmd)
	return cmd
}

// historyNamespace is the namespace whose runs are asked for, "" with all for every one.
func historyNamespace(cmd *cobra.Command, c common.Args, at *fleet.Place) (ns string, all bool, err error) {
	if all, err = cmd.Flags().GetBool("all-namespaces"); err != nil {
		return "", false, err
	}
	switch {
	case all && cmd.Flags().Changed(Namespace):
		return "", false, ui.Usagef("--namespace and --all-namespaces can't be used together")
	case all && at != nil:
		return "", false, ui.Usagef("--all-namespaces can't be used with a cluster, a pool or shared infrastructure, which are in one")
	case all:
		return "", true, nil
	}
	ns, err = operationNamespaceAt(cmd, c, at)
	return ns, false, err
}

func operationsIn(ctx context.Context, hub client.Reader, ns string) ([]v2alpha1.Operation, error) {
	ops := &v2alpha1.OperationList{}
	switch err := hub.List(ctx, ops, client.InNamespace(ns)); {
	case meta.IsNoMatchError(err):
		return nil, errors.New("Operations are not installed on this hub: install or upgrade the vela-core chart, with the CRDs under its crds/")
	case kerrors.IsForbidden(err), kerrors.IsUnauthorized(err):
		return nil, ui.Exit(ui.CodeNotPermitted, "list operations: %w", err)
	case err != nil:
		return nil, fmt.Errorf("list operations: %w", err)
	}
	return ops.Items, nil
}

// ranAgainst is whether op ran against target, or, for an Application, against anything in it.
func ranAgainst(op *v2alpha1.Operation, target *v2alpha1.OperationTarget) bool {
	if target.Kind == v2alpha1.OperationTargetApplication {
		return op.Spec.Target.OfApplication() && op.Spec.Target.ApplicationName() == target.Name
	}
	return op.Spec.Target != nil && equality.Semantic.DeepEqual(op.Spec.Target, target)
}

func noRuns(ns, on string, ran int) string {
	in := ""
	if ns != "" {
		in = " in " + ns
	}
	if ran > 0 {
		return fmt.Sprintf("None of the %d Operations%s%s match.", ran, on, in)
	}
	return fmt.Sprintf("No Operation has run%s%s.", on, in)
}

// shortened is a message cut to fit a row; `vela op status` has the whole of it.
func shortened(message string) string {
	const fits = 80
	if r := []rune(message); len(r) > fits {
		return string(r[:fits-3]) + "..."
	}
	return message
}

func runTable(runs []operationRun, namespaces bool, empty string) ui.Table {
	t := ui.Table{Columns: []string{"NAME", "OPERATION", "ON", "STATUS", "STARTED BY", "AGE", "TOOK", "MESSAGE"}, Empty: empty}
	for i := range runs {
		r := &runs[i]
		t.Rows = append(t.Rows, []string{r.Name, r.Template, r.on(), r.state(), r.StartedBy, timeSince(&r.CreationTime), r.took(), shortened(r.Message)})
	}
	if namespaces {
		t.Columns = append([]string{"NAMESPACE"}, t.Columns...)
		for i := range t.Rows {
			t.Rows[i] = append([]string{runs[i].Namespace}, t.Rows[i]...)
		}
	}
	return t
}
