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
	"syscall"
	"time"

	"github.com/spf13/cobra"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/cmd/ui"
	"github.com/oam-dev/kubevela/pkg/multicluster"
)

// followEvery is how often an Application is read while it is followed.
var followEvery = 2 * time.Second

const (
	// followTimeout is how long an Application is given to become healthy, as vela up gives it.
	followTimeout = 5 * time.Minute
	// followLost is how many reads in a row may fail before following does.
	followLost = 5
)

// templateWait is how a command waits for the Application it wrote.
type templateWait struct {
	on      bool
	timeout time.Duration
	// never is --wait=false.
	never bool
}

func (w *templateWait) addFlags(cmd *cobra.Command) {
	cmd.Flags().BoolVar(&w.on, "wait", false, "Wait until the Application is healthy, and fail if it does not become so. At a terminal it is followed anyway, unless this is false.")
	cmd.Flags().DurationVar(&w.timeout, "timeout", followTimeout, "How long to wait for it.")
}

func (w *templateWait) check(cmd *cobra.Command, dryRun bool) error {
	w.never = cmd.Flags().Changed("wait") && !w.on
	switch {
	case w.on && dryRun:
		return ui.Usagef("--dry-run writes nothing to --wait for")
	case w.timeout <= 0:
		return ui.Usagef("--timeout must be more than nothing")
	case cmd.Flags().Changed("timeout") && !w.on:
		return ui.Usagef("--timeout needs --wait")
	}
	return nil
}

// after follows the Application where it was asked for or there is somebody to watch. Only --wait makes how it goes the
// command's own result.
func (w *templateWait) after(ctx context.Context, u *ui.UI, cli client.Client, ns, name string) error {
	if !w.on && (w.never || !u.Interactive()) {
		u.Notef("See how it is doing with: vela status %s -n %s", name, ns)
		return nil
	}
	err := w.follow(ctx, u, cli, ns, name)
	if err != nil && !w.on {
		u.Notef("%s", err)
		return nil
	}
	return err
}

// follow shows how an Application goes until it is healthy, or is not going to be without somebody.
func (w *templateWait) follow(ctx context.Context, u *ui.UI, cli client.Client, ns, name string) error {
	ctx, leave := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer leave()
	within, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	var last []ui.Line
	var ended error
	lost := 0
	err := u.Watch(within, followEvery, func(ctx context.Context) ([]ui.Line, bool, error) {
		app := &v1beta1.Application{}
		if err := cli.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, app); err != nil {
			if lost++; lost >= followLost || ctx.Err() != nil || kerrors.IsNotFound(err) || kerrors.IsForbidden(err) || kerrors.IsUnauthorized(err) {
				return nil, false, err
			}
			return last, false, nil
		}
		lost = 0
		if app.Status.ObservedGeneration < app.Generation {
			last = []ui.Line{{Name: name, Mark: ui.MarkWaiting, State: "Waiting for the hub"}}
			return last, false, nil
		}
		last = installLines(app)
		var over bool
		over, ended = installEnded(app)
		return last, over, nil
	})
	see := fmt.Sprintf("vela status %s -n %s", name, ns)
	switch {
	case ctx.Err() != nil:
		return fmt.Errorf("stopped following %s, which goes on: %s", name, see)
	case within.Err() != nil:
		return fmt.Errorf("%s is not healthy after %s, and goes on: %s", name, w.timeout, see)
	case err != nil:
		return err
	}
	return ended
}

// installEnded is whether app is as far as it goes by itself, with an error where that is not healthy.
func installEnded(app *v1beta1.Application) (bool, error) {
	message := ""
	if wf := app.Status.Workflow; wf != nil && wf.Message != "" {
		message = ": " + wf.Message
	}
	switch app.Status.Phase {
	case common.ApplicationRunning:
		return true, nil
	case common.ApplicationWorkflowFailed:
		return true, fmt.Errorf("the workflow of %s failed%s", app.Name, message)
	case common.ApplicationWorkflowTerminated:
		return true, fmt.Errorf("the workflow of %s was terminated%s", app.Name, message)
	case common.ApplicationWorkflowSuspending:
		return true, ui.Exit(ui.CodeSuspended, "the workflow of %s is suspended%s: go on with vela workflow resume %s -n %s", app.Name, message, app.Name, app.Namespace)
	case common.ApplicationDeleting:
		return true, fmt.Errorf("%s is being deleted", app.Name)
	default:
		return false, nil
	}
}

var phaseMarks = map[common.ApplicationPhase]ui.Mark{common.ApplicationRunning: ui.MarkDone, common.ApplicationWorkflowFailed: ui.MarkFailed,
	common.ApplicationWorkflowTerminated: ui.MarkFailed, common.ApplicationWorkflowSuspending: ui.MarkWaiting}

// installLines are how app stands: itself, the steps of its workflow that are not done, and its components.
func installLines(app *v1beta1.Application) []ui.Line {
	of := func(m ui.Mark) ui.Mark {
		if m == "" {
			return ui.MarkRunning
		}
		return m
	}
	first := ui.Line{Name: app.Name, Mark: of(phaseMarks[app.Status.Phase]), State: string(app.Status.Phase)}
	if first.State == "" {
		first.State = string(common.ApplicationStarting)
	}
	for _, c := range app.Status.Conditions {
		if c.Status == "False" && c.Message != "" && app.Status.Phase == common.ApplicationRendering {
			first.Note = c.Message
		}
	}
	lines := []ui.Line{first}
	if app.Status.Workflow != nil {
		for _, s := range app.Status.Workflow.Steps {
			line := ui.Line{Name: "step " + s.Name, State: string(s.Phase), Note: s.Message}
			switch s.Phase {
			case workflowv1alpha1.WorkflowStepPhaseSucceeded, workflowv1alpha1.WorkflowStepPhaseSkipped:
				continue
			case workflowv1alpha1.WorkflowStepPhaseFailed:
				line.Mark = ui.MarkFailed
			case workflowv1alpha1.WorkflowStepPhasePending, workflowv1alpha1.WorkflowStepPhaseSuspending:
				line.Mark = ui.MarkWaiting
			default:
				line.Mark = ui.MarkRunning
			}
			lines = append(lines, line)
		}
	}
	for _, s := range app.Status.Services {
		line := ui.Line{Name: s.Name, Mark: ui.MarkDone, State: "Healthy"}
		if s.Cluster != "" && s.Cluster != multicluster.ClusterLocalName {
			line.Name += " on " + s.Cluster
		}
		if !s.Healthy {
			line.Mark, line.State, line.Note = ui.MarkRunning, "Not healthy", s.Message
		}
		lines = append(lines, line)
	}
	return lines
}
