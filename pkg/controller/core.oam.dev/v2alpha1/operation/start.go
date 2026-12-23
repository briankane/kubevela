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

	"github.com/pkg/errors"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"

	oamv1alpha1 "github.com/kubevela/pkg/apis/oam/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/appfile"
	"github.com/oam-dev/kubevela/pkg/auth"
	"github.com/oam-dev/kubevela/pkg/config"
	"github.com/oam-dev/kubevela/pkg/features"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
	oamutil "github.com/oam-dev/kubevela/pkg/oam/util"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	"github.com/oam-dev/kubevela/pkg/tenancy/tenancyctx"
	"github.com/oam-dev/kubevela/pkg/workflow/providers"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
	wfstep "github.com/oam-dev/kubevela/pkg/workflow/step"
)

// settle records in op's status what every later reconcile and restart runs from: the template, the revision each of
// its step types stands for, the parameters, and who the steps act as.
func (r *Reconciler) settle(ctx context.Context, op *v2alpha1.Operation) error {
	tmpl, err := r.resolveTemplate(ctx, op)
	if err != nil {
		return err
	}
	pins, err := r.pinStepDefinitions(ctx, tmpl)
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
	op.Status.Template = &v2alpha1.OperationTemplateSnapshot{
		Name: tmpl.Name, Namespace: tmpl.Namespace, Generation: tmpl.Generation, Spec: *tmpl.Spec.DeepCopy(), StepDefinitions: pins,
	}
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

// pinStepDefinitions finds the revision each step type of tmpl stands for. The types are looked up from the template's
// namespace, where its author was checked against them: an Operation's namespace may hold another definition of the
// same name, which would run as the template's identity.
func (r *Reconciler) pinStepDefinitions(ctx context.Context, tmpl *v2alpha1.OperationTemplate) ([]v2alpha1.OperationStepDefinition, error) {
	ctx = oamutil.SetNamespaceInCtx(ctx, tmpl.Namespace)
	var pins []v2alpha1.OperationStepDefinition
	for _, typ := range stepTypes(tmpl.Spec.Workflow.Steps) {
		resolved, err := appfile.ResolveType(ctx, r.Client, typ, types.TypeWorkflowStep)
		if err != nil {
			return nil, errors.Wrapf(err, "step type %s", typ)
		}
		rev, err := oamutil.ResolveWorkflowStepRevision(ctx, r.Client, resolved.Name, tmpl.Annotations)
		if err != nil {
			return nil, errors.Wrapf(err, "step type %s", typ)
		}
		pins = append(pins, v2alpha1.OperationStepDefinition{Type: typ, Namespace: rev.Namespace, Revision: rev.Name})
	}
	return pins, nil
}

// stepTypes are the distinct types steps and their sub-steps have, but for the built-in ones, which no definition backs.
func stepTypes(steps []oamv1alpha1.WorkflowStep) []string {
	var out []string
	seen := map[string]bool{}
	add := func(typ string) {
		if !seen[typ] && !wfstep.IsBuiltinWorkflowStepType(typ) {
			out = append(out, typ)
		}
		seen[typ] = true
	}
	for _, s := range steps {
		add(s.Type)
		for _, sub := range s.SubSteps {
			add(sub.Type)
		}
	}
	return out
}

// stepDefinitions reads the pinned revisions, by the type the steps write.
func (r *Reconciler) stepDefinitions(ctx context.Context, pins []v2alpha1.OperationStepDefinition) (map[string]*v1beta1.WorkflowStepDefinition, error) {
	defs := make(map[string]*v1beta1.WorkflowStepDefinition, len(pins))
	for _, pin := range pins {
		rev := &v1beta1.DefinitionRevision{}
		if err := r.Get(ctx, client.ObjectKey{Namespace: pin.Namespace, Name: pin.Revision}, rev); err != nil {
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
		if utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableTenants) {
			m, err := tenancy.Lookup(ctx, r.Client, op.Namespace)
			if err != nil {
				return nil, errors.Wrap(err, "read the namespace's project")
			}
			ctx = tenancyctx.With(ctx, m.Info())
		}
	}
	ctx = auth.WithStepUser(ctx, who)
	ctx = oamprovidertypes.WithRuntimeParams(ctx, oamprovidertypes.RuntimeParams{
		KubeClient:    r.StepClient,
		KubeConfig:    r.StepConfig,
		ConfigFactory: config.NewConfigFactory(r.StepClient),
	})
	return providers.WithStepDefinitions(ctx, providers.NewStepDefinitions(tmpl.Spec.Workflow.Steps, defs)), nil
}
