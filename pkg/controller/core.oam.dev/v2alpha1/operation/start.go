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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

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

// settle records in op's status what every later reconcile and restart runs from: the template, the definitions its steps
// and sources stand for, the parameters, and who the steps act as.
func (r *Reconciler) settle(ctx context.Context, op *v2alpha1.Operation) error {
	tmpl, below, defs, err := r.takeTemplates(ctx, op)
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
	op.Status.Template, op.Status.ChildTemplates, op.Status.Definitions = tmpl, below, defs
	who, err := opoperation.RunsAs(ctx, op.Namespace, tmpl.Namespace, tmpl.Spec.RunAs, op.CurrentInvoker())
	if err != nil {
		return errors.Wrap(err, "find who the steps run as")
	}
	op.Status.Resolved = &v2alpha1.OperationResolved{RunAs: who.GetName()}
	if params != nil {
		op.Status.Resolved.Parameters = &runtime.RawExtension{Raw: raw}
	}
	return nil
}

// notKept is why the definition a type is pinned to cannot be had.
func notKept(pin v2alpha1.OperationStepDefinition) error {
	return errors.Errorf("status.definitions does not hold DefinitionRevision %s/%s, which the Operation started with", pin.Namespace, pin.Revision)
}

// stepDefinitions are what op's steps are pinned to, of those it kept, by the type the steps write.
func stepDefinitions(op *v2alpha1.Operation, kept opoperation.KeptDefinitions) (map[string]*v1beta1.WorkflowStepDefinition, error) {
	pins := op.Status.Template.StepDefinitions
	defs := make(map[string]*v1beta1.WorkflowStepDefinition, len(pins))
	for _, pin := range pins {
		def := kept[client.ObjectKey{Namespace: pin.Namespace, Name: pin.Revision}].Step
		if def == nil {
			return nil, errors.Wrapf(notKept(pin), "step type %s", pin.Type)
		}
		defs[pin.Type] = def
	}
	return defs, nil
}

// pinnedDefinitions holds defs as an ApplicationRevision does, which is where the step loader looks.
func pinnedDefinitions(op *v2alpha1.Operation, defs map[string]*v1beta1.WorkflowStepDefinition) *v1beta1.ApplicationRevision {
	rev := &v1beta1.ApplicationRevision{ObjectMeta: metav1.ObjectMeta{Namespace: op.Namespace, Name: op.Name}}
	rev.Spec.WorkflowStepDefinitions = defs
	return rev
}

// stepContext is ctx as op's steps run with it: acting as the identity of the template, and confined, as an
// Application's steps are, to the Operation's namespace and what the target's placements add, and to the clusters that
// asking lets them reach.
func (r *Reconciler) stepContext(ctx context.Context, op *v2alpha1.Operation, target *resolvedTarget, defs map[string]*v1beta1.WorkflowStepDefinition) (context.Context, error) {
	tmpl := op.Status.Template
	who, err := opoperation.RunsAs(ctx, op.Namespace, tmpl.Namespace, tmpl.Spec.RunAs, op.CurrentInvoker())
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
		// Its namespace is its own in each cluster it runs in, as an Application's is where its topology places it, and in
		// those that an Application it outlives was in.
		clusters, namespaces := op.Spec.Clusters, []string{op.Namespace}
		if opoperation.IsLeaving(op) {
			if in := op.Spec.Removal.Component.Namespace; in != "" && in != op.Namespace {
				namespaces = append(namespaces, in)
			}
		} else if opoperation.Outlives(op) {
			clusters = append(slices.Clone(clusters), op.Spec.Removal.Application.Clusters...)
		}
		placements := make(map[string][]string, len(clusters))
		for _, cluster := range clusters {
			placements[cluster] = namespaces
		}
		ctx = renderscope.WithPlacements(ctx, placements)
		if up := op.Spec.Upgrade; up != nil && up.Tenant != nil || op.Spec.Removal != nil && op.Spec.Removal.Application == nil && op.Spec.Removal.Component == nil {
			ctx = tenancyctx.With(ctx, opoperation.ChangedInfo(op))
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
	asking := r.asks(op)
	own := ctx
	ctx = auth.WithClusterCheck(auth.WithHubStepUser(ctx, who, away), asking.aboutCluster)
	ctx = oamprovidertypes.WithRuntimeParams(ctx, oamprovidertypes.RuntimeParams{
		KubeClient:    r.StepClient,
		KubeConfig:    r.StepConfig,
		ConfigFactory: config.NewConfigFactory(r.StepClient),
		Access: func(what oamprovidertypes.AccessTo) (string, error) {
			return asking.about(own, what)
		},
	})
	return providers.WithStepDefinitions(ctx, providers.NewStepDefinitions(tmpl.Spec.Workflow.Steps, defs)), nil
}
