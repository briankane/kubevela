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
	_ "embed"
	"fmt"

	"github.com/kubevela/kube-trigger/pkg/engine"
	"github.com/kubevela/pkg/cue/cuex/providers"
	cuexruntime "github.com/kubevela/pkg/cue/cuex/runtime"
	velaruntime "github.com/kubevela/pkg/util/runtime"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// Operations are what vela/application acts on the firing Application with.
type Operations struct {
	// Reader reads the Application past the cache.
	Reader client.Reader
	// Client writes it, as the controller.
	Client client.Client
	// Operator runs suspend, resume, terminate, restart-step and rollback.
	Operator WorkflowOperator
}

// applicationVars is what each vela/application call takes.
type applicationVars struct {
	Step      string `json:"step,omitempty"`
	Component string `json:"component,omitempty"`
	Version   string `json:"version,omitempty"`
}

type applicationParams providers.Params[applicationVars]

type applicationReturns providers.Returns[struct{}]

//go:embed action_application.cue
var actionApplicationTemplate string

var actionApplicationPackage = velaruntime.Must(cuexruntime.NewInternalPackage("application", actionApplicationTemplate,
	func() map[string]cuexruntime.ProviderFn {
		fns := map[string]cuexruntime.ProviderFn{}
		for _, typ := range actionTypes {
			fns[typ] = cuexruntime.GenericProviderFn[applicationParams, applicationReturns](applicationCall(typ))
		}
		return fns
	}()))

// applicationCall runs typ on the firing Application. It acts as the
// controller, as vela workflow's operations do: the Application's identity
// may not reach the revisions and trackers a rollback writes.
func applicationCall(typ string) func(context.Context, *applicationParams) (*applicationReturns, error) {
	return func(ctx context.Context, p *applicationParams) (*applicationReturns, error) {
		s, ok := ctx.Value(actionScopeKey{}).(actionScope)
		if !ok || s.ops == nil {
			return nil, fmt.Errorf("vela/application runs in a trigger's action only")
		}
		ctx = request.WithUser(ctx, nil)
		ev := engine.Event{Owner: s.owner, Context: map[string]interface{}{"timestamp": s.timestamp}}
		var action engine.Action
		switch typ {
		case ActionRestartWorkflow:
			action = RestartWorkflow{Client: s.ops.Client}
		case ActionUpdateRevision:
			u, err := NewUpdateRevision(s.ops.Reader, s.ops.Client, p.Params.Version)
			if err != nil {
				return nil, err
			}
			action = u
		case ActionRestartComponent:
			action = RestartComponent{Client: s.ops.Client, Component: p.Params.Component}
		case ActionPauseReconciliation, ActionResumeReconciliation:
			action = Reconciliation{Client: s.ops.Client, Pause: typ == ActionPauseReconciliation}
		default:
			action = WorkflowAction{Reader: s.ops.Reader, Operator: s.ops.Operator,
				Action: WorkflowOperation{Type: typ, Step: p.Params.Step}}
		}
		return &applicationReturns{}, action.Run(ctx, ev)
	}
}
