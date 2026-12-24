/*
 Copyright 2026. The KubeVela Authors.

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

package operation

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/pkg/errors"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	wfv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"
	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/config"
	"github.com/oam-dev/kubevela/pkg/features"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// settle records in op's status what every later reconcile and restart runs from: the template, the revision each of
// its step types stands for, the parameters, and who the steps act as.
func (r *Reconciler) settle(ctx context.Context, op *v2alpha1.Operation) error {
	tmpl, below, err := r.takeTemplates(ctx, op)
	if err != nil {
		return err
	}
	params, err := opoperation.ResolveParameters(tmpl.Spec.Parameters, op.Spec.Parameters)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(params)
	if err != nil {
		return errors.Wrap(err, "record the parameters")
	}
	op.Status.Template, op.Status.ChildTemplates = tmpl, below
	who, err := opoperation.RunsAs(ctx, op.Namespace, tmpl.Namespace, tmpl.Spec.RunAs, op.Spec.Invoker)
	if err != nil {
		return errors.Wrap(err, "find who the steps run as")
	}
	op.Status.Resolved = &v2alpha1.OperationResolved{RunAs: who.GetName()}
	if params != nil {
		op.Status.Resolved.Parameters = &runtime.RawExtension{Raw: raw}
	}
	return nil
}

// stepDefinitions reads the revisions op's steps are pinned to, by the type the steps write. One that is gone does not matter
// once every step of its type is over, as those an addon ships are after the step that removes it.
func (r *Reconciler) stepDefinitions(ctx context.Context, op *v2alpha1.Operation) (map[string]*v1beta1.WorkflowStepDefinition, error) {
	pins := op.Status.Template.StepDefinitions
	defs := make(map[string]*v1beta1.WorkflowStepDefinition, len(pins))
	for _, pin := range pins {
		rev := &v1beta1.DefinitionRevision{}
		if err := r.Get(ctx, client.ObjectKey{Namespace: pin.Namespace, Name: pin.Revision}, rev); err != nil {
			if kerrors.IsNotFound(err) && overWith(op, pin.Type) {
				// The engine loads each step before it finds that it is over.
				def := &v1beta1.WorkflowStepDefinition{ObjectMeta: metav1.ObjectMeta{Namespace: pin.Namespace, Name: pin.Type}}
				def.Spec.Schematic = &common.Schematic{CUE: &common.CUE{Template: "parameter: {...}"}}
				defs[pin.Type] = def
				continue
			}
			if kerrors.IsNotFound(err) {
				return nil, errors.Errorf("step type %s: DefinitionRevision %s/%s, which the Operation started with, is gone", pin.Type, pin.Namespace, pin.Revision)
			}
			return nil, errors.Wrapf(err, "step type %s", pin.Type)
		}
		def := rev.Spec.WorkflowStepDefinition.DeepCopy()
		def.Namespace = rev.Namespace
		defs[pin.Type] = def
	}
	return defs, nil
}

// overWith reports whether every step of type typ succeeded or was skipped, in each cluster op runs in.
func overWith(op *v2alpha1.Operation, typ string) bool {
	if len(op.Status.Workflows) < len(op.Spec.Clusters) {
		return false
	}
	for _, w := range op.Status.Workflows {
		over := map[string]bool{}
		for _, s := range w.Steps {
			over[s.Name] = s.Phase == workflowv1alpha1.WorkflowStepPhaseSucceeded || s.Phase == workflowv1alpha1.WorkflowStepPhaseSkipped
		}
		for _, s := range op.Status.Template.Spec.Workflow.Steps {
			uses := s.Type == typ || slices.ContainsFunc(s.SubSteps, func(sub wfv1alpha1.WorkflowStepBase) bool { return sub.Type == typ })
			if uses && !over[s.Name] {
				return false
			}
		}
	}
	return true
}

// pinnedDefinitions holds defs as an ApplicationRevision does, which is where the step loader looks.
func pinnedDefinitions(op *v2alpha1.Operation, defs map[string]*v1beta1.WorkflowStepDefinition) *v1beta1.ApplicationRevision {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: op.Namespace, Name: op.Name}}
	rev.Spec.WorkflowStepDefinitions = defs
	return rev
}

// stepContext is ctx as op's steps run with it: acting as the identity of the template, and confined, as an
// Application's steps are, to the Operation's namespace and what the target's placements add.
func (r *Reconciler) stepContext(ctx context.Context, op *v2alpha1.Operation, target *resolvedTarget, defs map[string]*v1beta1.WorkflowStepDefinition) (context.Context, error) {
	tmpl := op.Status.Template
	who, err := opoperation.RunsAs(ctx, op.Namespace, tmpl.Namespace, tmpl.Spec.RunAs, op.Spec.Invoker)
	if err != nil {
		return nil, errors.Wrap(err, "find who the steps run as")
	}
	if settled := op.Status.Resolved; settled != nil && settled.RunAs != "" && settled.RunAs != who.GetName() {
		return nil, errors.Errorf("the Operation started as %s and would go on as %s: KubeVela's settings or the namespace's project changed", settled.RunAs, who.GetName())
	}
	if target != nil {
		ctx = target.handler.ContextWithRenderScope(ctx, target.appFile)
	} else {
		ctx = renderscope.WithAppNamespace(ctx, op.Namespace)
		if op.Spec.Removal != nil {
			ctx = tenancyctx.With(ctx, opoperation.RemovedInfo(op))
		} else if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
			m, err := tenancy.Lookup(ctx, r.Client, op.Namespace)
			if err != nil {
				return nil, errors.Wrap(err, "read the namespace's project")
			}
			ctx = tenancyctx.With(ctx, m.Info())
		}
	}
	away, err := opoperation.RunsAwayAs(ctx, op.Namespace, who)
	if err != nil {
		return nil, errors.Wrap(err, "find who the steps run as in other clusters")
	}
	ctx = auth.WithHubStepUser(ctx, who, away)
	ctx = oamprovidertypes.WithRuntimeParams(ctx, oamprovidertypes.RuntimeParams{
		KubeClient:    r.StepClient,
		KubeConfig:    r.StepConfig,
		ConfigFactory: config.NewConfigFactory(r.StepClient),
	})
	return providers.WithStepDefinitions(ctx, providers.NewStepDefinitions(tmpl.Spec.Workflow.Steps, defs)), nil
}
