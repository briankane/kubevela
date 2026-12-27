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
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/pkg/errors"
	"github.com/spf13/cobra"
	apierrors "k8s.io/apimachinery/pkg/api/errors"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/oam/fleet"
)

var rolloutPollInterval = 2 * time.Second

const (
	// lostReads is how many reads in a row may fail before following a rollout does.
	lostReads = 5
	// clustersShown is how many clusters of a rollout are followed on screen.
	clustersShown = 15
)

type waitFlags struct {
	on      bool
	timeout time.Duration
}

func addWaitFlags(cmd *cobra.Command) *waitFlags {
	w := &waitFlags{}
	cmd.Flags().BoolVar(&w.on, "wait", false, "wait until the rollout is over; exits 5 where it waits for somebody first")
	cmd.Flags().DurationVar(&w.timeout, "timeout", 0, "how long to --wait, such as 30m; no limit if left out")
	return w
}

func (w *waitFlags) check([]string) error {
	switch {
	case w.timeout < 0:
		return ui.Usagef("--timeout must not be negative")
	case w.timeout > 0 && !w.on:
		return ui.Usagef("--timeout needs --wait")
	}
	return nil
}

func (c rolloutCommands) watch() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "watch [name]",
		Short: "Follow a rollout until it is over.",
		Long: "Follow a rollout until it is over, through whatever it waits for. To leave does not stop it. It exits 0 where the " +
			"rollout succeeded and 1 where it did not.",
		Example: "vela rollout watch gpu-v1-4-0-x7k2p --timeout 1h",
		Args:    usageArgs(cobra.MaximumNArgs(1)),
	}
	timeout := cmd.Flags().Duration("timeout", 0, "how long to follow it, such as 30m; no limit if left out")
	return c.ready(cmd, func(ctx context.Context, r *rollouts, args []string) error {
		name, err := r.pick(ctx, args, "watch", underWay)
		if err != nil {
			return err
		}
		return r.follow(ctx, name, *timeout, func(*fleet.Rollout) error { return nil }, false)
	}, c.needsRollout("watch"), func([]string) error {
		if *timeout < 0 {
			return ui.Usagef("--timeout must not be negative")
		}
		return nil
	})
}

// waitFor waits for a rollout where w says to. ending is that it was asked to end.
func (r *rollouts) waitFor(ctx context.Context, w *waitFlags, name string, ending bool) error {
	if !w.on {
		return nil
	}
	return r.follow(ctx, name, w.timeout, func(ro *fleet.Rollout) error {
		if err := r.held(ro); err != nil {
			return err
		}
		return r.planesHeld(ctx, ro)
	}, ending)
}

// follow shows how a rollout goes until it is over, or stop has an error for how it stands. With ending, being over is all that
// was asked of it.
func (r *rollouts) follow(ctx context.Context, name string, timeout time.Duration, stop func(*fleet.Rollout) error, ending bool) error {
	ctx, leave := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer leave()
	within := ctx
	if timeout > 0 {
		var cancel context.CancelFunc
		within, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	var ro *fleet.Rollout
	var stopped error
	lost := 0
	err := r.Watch(within, rolloutPollInterval, func(ctx context.Context) ([]ui.Line, bool, error) {
		now, err := fleet.GetRollout(ctx, r.hub, r.ns, name, false)
		if err != nil {
			if lost++; lost >= lostReads || ctx.Err() != nil || apierrors.IsNotFound(err) || apierrors.IsForbidden(err) || apierrors.IsUnauthorized(err) {
				return nil, false, err
			}
			if ro == nil {
				return nil, false, nil
			}
			return r.progress(ro), false, nil
		}
		ro, lost = now, 0
		if !ro.Over() {
			stopped = stop(ro)
		}
		return r.progress(ro), ro.Over() || stopped != nil, nil
	})
	again := fmt.Sprintf("vela rollout watch %s%s", name, r.inNamespace())
	switch {
	case ctx.Err() != nil:
		return errors.Errorf("stopped following rollout %s, which goes on: `%s`", name, again)
	case within.Err() != nil:
		return errors.Errorf("rollout %s is not over after %s, and goes on: `%s`", name, timeout, again)
	case err != nil:
		return err
	case stopped != nil:
		return stopped
	}
	return r.ended(ro, ending)
}

// ended says what a rollout came to.
func (r *rollouts) ended(ro *fleet.Rollout, ending bool) error {
	what := map[v1beta1.ClusterRolloutPhase]string{v1beta1.RolloutSucceeded: "succeeded", v1beta1.RolloutFailed: "failed", v1beta1.RolloutRolledBack: "was rolled back"}[ro.Status.Phase]
	if ending {
		what = "is over"
	}
	says := fmt.Sprintf("rollout %s %s", ro.Metadata.Name, what)
	if ro.Status.Message != "" {
		says += ": " + ro.Status.Message
	}
	if !ending && ro.Status.Phase != v1beta1.RolloutSucceeded {
		return errors.New(says)
	}
	// Where the answer was the rollout, stdout holds only that.
	out := r.Out
	if r.output != "" && r.output != ui.FormatTable {
		out = r.ErrOut
	}
	_, _ = fmt.Fprintln(out, "R"+says[1:])
	return nil
}

// held is an error where ro, or one it started, waits for somebody. What was asked and not yet done is on its way.
func (r *rollouts) held(ro *fleet.Rollout) error {
	for _, one := range append([]*fleet.Rollout{ro}, ro.Children...) {
		if one.Over() || one.Status.Request != nil {
			continue
		}
		name := one.Metadata.Name
		if one.Spec.Paused {
			return ui.Exit(ui.CodeSuspended, "rollout %s is paused: `vela rollout resume %s%s`", name, name, r.inNamespace())
		}
		if waiting := one.Waiting(); len(waiting) > 0 {
			return ui.Exit(ui.CodeSuspended, "rollout %s waits for approval of %s: `vela rollout approve %s%s`", name, strings.Join(waiting, ", "), name, r.inNamespace())
		}
	}
	return nil
}

// progress is a line for a rollout, and one for each of its steps, clusters and the rollouts it started.
func (r *rollouts) progress(ro *fleet.Rollout) []ui.Line {
	out := []ui.Line{rolloutLine(ro)}
	if ro.Status.Workflow != nil {
		for _, s := range ro.Status.Workflow.Steps {
			out = append(out, ui.Line{Name: "step " + s.Name, Mark: stepMark(s.Phase), State: string(s.Phase), Note: s.Message})
		}
	}
	for _, k := range ro.Children {
		out = append(out, rolloutLine(k))
	}
	clusters := slices.Clone(ro.Status.Clusters)
	more := 0
	// What is drawn over must fit the screen, so those that something is happening to come first.
	if r.Interactive() && len(clusters) > clustersShown {
		order := []v1beta1.ClusterRolloutClusterStatus{v1beta1.RolloutClusterFailed, v1beta1.RolloutClusterMoving}
		rank := func(c v1beta1.ClusterRolloutCluster) int {
			if i := slices.Index(order, c.Status); i >= 0 {
				return i
			}
			return len(order)
		}
		slices.SortStableFunc(clusters, func(a, b v1beta1.ClusterRolloutCluster) int { return rank(a) - rank(b) })
		clusters, more = clusters[:clustersShown], len(clusters)-clustersShown
	}
	for _, c := range clusters {
		out = append(out, ui.Line{Name: "cluster " + c.Name, Mark: clusterMark(c.Status), State: clusterStands(c), Note: c.Message})
	}
	if more > 0 {
		out = append(out, ui.Line{Name: "...", Mark: ui.MarkWaiting, State: fmt.Sprintf("and %d more clusters", more)})
	}
	return out
}

func rolloutLine(ro *fleet.Rollout) ui.Line {
	line := ui.Line{Name: "rollout " + ro.Metadata.Name, Mark: ui.MarkRunning, State: phaseOf(ro)}
	if n := countsOf(ro.Status.Counts); n != "" {
		line.State += ", " + n
	}
	line.Note = ro.Status.Message
	switch ro.Status.Phase {
	case v1beta1.RolloutSucceeded:
		line.Mark = ui.MarkDone
	case v1beta1.RolloutFailed, v1beta1.RolloutRolledBack:
		line.Mark = ui.MarkFailed
	case v1beta1.RolloutPaused, v1beta1.RolloutPending, "":
		line.Mark = ui.MarkWaiting
	case v1beta1.RolloutProgressing, v1beta1.RolloutRollingBack:
	}
	return line
}

func stepMark(phase workflowv1alpha1.WorkflowStepPhase) ui.Mark {
	switch phase {
	case workflowv1alpha1.WorkflowStepPhaseSucceeded, workflowv1alpha1.WorkflowStepPhaseSkipped:
		return ui.MarkDone
	case workflowv1alpha1.WorkflowStepPhaseFailed:
		return ui.MarkFailed
	case workflowv1alpha1.WorkflowStepPhaseRunning:
		return ui.MarkRunning
	default:
		return ui.MarkWaiting
	}
}

func clusterMark(status v1beta1.ClusterRolloutClusterStatus) ui.Mark {
	switch status {
	case v1beta1.RolloutClusterMoved, v1beta1.RolloutClusterPassedOver:
		return ui.MarkDone
	case v1beta1.RolloutClusterFailed:
		return ui.MarkFailed
	case v1beta1.RolloutClusterMoving:
		return ui.MarkRunning
	case v1beta1.RolloutClusterWaiting:
	}
	return ui.MarkWaiting
}
