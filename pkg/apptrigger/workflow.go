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

package apptrigger

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/kubevela/kube-trigger/pkg/engine"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/util/retry"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
)

// SourceTypeApplication fires when the Application moves into a phase.
const SourceTypeApplication = "application"

// DefaultRollbackCooldown is how soon a rollback trigger may fire again when
// it sets no cooldown, so a rollback that fails too does not roll back again
// and again.
const DefaultRollbackCooldown = 10 * time.Minute

// phases an application source may name: every phase but deleting, since an
// Application being deleted runs no triggers.
var phases = []common.ApplicationPhase{
	common.ApplicationStarting, common.ApplicationRendering, common.ApplicationPolicyGenerating,
	common.ApplicationRunningWorkflow, common.ApplicationWorkflowSuspending, common.ApplicationWorkflowTerminated,
	common.ApplicationWorkflowFailed, common.ApplicationRunning, common.ApplicationUnhealthy,
}

type applicationSource struct {
	Phases []string `json:"phases,omitempty"`
}

func parseApplicationSource(props *runtime.RawExtension) (*engine.OwnerSource, error) {
	var s applicationSource
	if props != nil && len(props.Raw) > 0 {
		if err := json.Unmarshal(props.Raw, &s); err != nil {
			return nil, err
		}
	}
	for _, p := range s.Phases {
		if !slices.Contains(phases, common.ApplicationPhase(p)) {
			names := make([]string, len(phases))
			for i, ph := range phases {
				names[i] = string(ph)
			}
			return nil, fmt.Errorf("%q is not an Application phase: %s", p, strings.Join(names, ", "))
		}
	}
	return &engine.OwnerSource{Kind: SourceTypeApplication, Events: s.Phases}, nil
}

// PhaseChange is the event for an Application whose phase moved from
// before's to after's, and its context.data; ok is false when it did not
// move, or there is no before to compare to.
func PhaseChange(before, after *v1beta1.Application) (event string, data map[string]interface{}, ok bool) {
	if before == nil || after == nil || before.Status.Phase == after.Status.Phase || after.Status.Phase == "" {
		return "", nil, false
	}
	data = map[string]interface{}{
		"phase":    string(after.Status.Phase),
		"previous": string(before.Status.Phase),
	}
	if r := after.Status.LatestRevision; r != nil {
		data["revision"] = r.Name
	}
	return string(after.Status.Phase), data, true
}

// WorkflowOperator runs a workflow action on an Application as vela workflow
// does: suspend, resume, terminate, restart-step and rollback.
type WorkflowOperator interface {
	Operate(ctx context.Context, app *v1beta1.Application, action WorkflowOperation) error
}

// WorkflowOperation is one of WorkflowOperator's actions, and the step it
// acts on, if any.
type WorkflowOperation struct {
	Type string
	Step string
}

// WorkflowAction runs one of WorkflowOperator's actions on the Application
// as stored, not as the event saw it.
type WorkflowAction struct {
	Reader   client.Reader
	Operator WorkflowOperator
	Action   WorkflowOperation
}

var _ engine.Action = WorkflowAction{}

// Run reads the Application and operates on it. A trigger often fires while
// the controller writes the Application, so a conflict is retried on a fresh
// read.
func (a WorkflowAction) Run(ctx context.Context, ev engine.Event) error {
	if a.Operator == nil {
		return fmt.Errorf("%s is not available in this controller", a.Action.Type)
	}
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		app := &v1beta1.Application{}
		if err := a.Reader.Get(ctx, types.NamespacedName{Namespace: ev.Owner.Namespace, Name: ev.Owner.Name}, app); err != nil {
			return err
		}
		if ev.Owner.UID != "" && app.UID != ev.Owner.UID {
			return fmt.Errorf("the Application was deleted and made again since the trigger was synced")
		}
		return a.Operator.Operate(ctx, app, a.Action)
	})
}

// workflowHasStep reports whether the Application's own workflow names step,
// as a step or sub-step. An Application with no workflow of its own runs
// steps its policies generate, which only the controller knows, so any step
// is taken.
func workflowHasStep(app *v1beta1.Application, step string) bool {
	if app.Spec.Workflow == nil || len(app.Spec.Workflow.Steps) == 0 {
		return true
	}
	for _, s := range app.Spec.Workflow.Steps {
		if s.Name == step {
			return true
		}
		for _, sub := range s.SubSteps {
			if sub.Name == step {
				return true
			}
		}
	}
	return false
}
