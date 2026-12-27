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

package operation

import (
	"context"
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	workflowv1alpha1 "github.com/kubevela/workflow/api/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// ConditionUpgradeHeld is the condition of an addon's Application that is True while a new version waits for an Operation, with
// the reasons ConditionRemovalHeld has.
const ConditionUpgradeHeld = "UpgradeHeld"

// Hold is whether something that is being deleted or upgraded waits, and why, as its RemovalHeld or UpgradeHeld condition
// says it.
type Hold struct {
	Held            bool
	Reason, Message string
}

// HoldRemoval is how the removal of target, whose UID is uid, stands with its Operation, which it starts if there is a
// template for one. asked, which may be nil, passes on what somebody asked of an Operation there is. describe says what
// goes with target, and what has to go before it.
func HoldRemoval(ctx context.Context, cli client.Client, target v2alpha1.OperationTarget, uid types.UID, asked func(*v2alpha1.Operation) error, describe func() (*v2alpha1.OperationRemoved, string)) (Hold, error) {
	op := NewRemoval("", target, v2alpha1.OperationRemoved{UID: uid})
	refused := func(err error) Hold {
		return Hold{Held: true, Reason: tenancy.RemovalOperationRefused, Message: err.Error()}
	}
	switch err := cli.Get(ctx, client.ObjectKeyFromObject(op), op); {
	case apierrors.IsNotFound(err):
	case err != nil:
		return Hold{}, err
	case op.Spec.Removal == nil || op.Spec.Removal.UID != uid:
		return refused(fmt.Errorf("the Operation %s/%s has the name of the one that removes it, and is another: delete it", op.Namespace, op.Name)), nil
	default:
		if asked != nil {
			if err := asked(op); err != nil {
				return Hold{}, err
			}
		}
		return standing(op), nil
	}
	tmpl, err := FindRemoval(ctx, cli, &target)
	if err != nil {
		return refused(err), nil
	}
	if tmpl == nil {
		return Hold{Reason: tenancy.RemovalReleased}, nil
	}
	removed, first := describe()
	if first != "" {
		return Hold{Held: true, Reason: tenancy.RemovalWaitingForOthers, Message: "waits for " + first + " to go first"}, nil
	}
	op = NewRemoval(TemplateReference(tmpl), target, *removed)
	if err := cli.Create(ctx, op); err != nil && !apierrors.IsAlreadyExists(err) {
		return refused(fmt.Errorf("OperationTemplate %s holds the removal, and its Operation cannot be created: %w", tmpl.Name, err)), nil
	}
	return standing(op), nil
}

// HoldUpgrade is how up, an upgrade of app, which is the addon target, stands with its Operation, which it starts if there is
// a template for one. held is whether up, or another upgrade app was in until now, is held already: one that is only starting
// is not told by an Operation that is over how it went when it was last tried.
func HoldUpgrade(ctx context.Context, cli client.Client, app *v1beta1.Application, target v2alpha1.OperationTarget, up v2alpha1.OperationUpgraded, held bool) (Hold, error) {
	last, err := CurrentUpgrade(ctx, cli, app, &up)
	if err != nil {
		return Hold{}, err
	}
	if last != nil && (UpgradeLetGo(last) || !endedBy(last, app) && (held || !last.IsTerminal())) {
		return standing(last), nil
	}
	op := NewUpgrade("", app, target, up, last)
	refused := func(err error) Hold {
		return Hold{Held: true, Reason: tenancy.RemovalOperationRefused, Message: err.Error()}
	}
	switch err := cli.Get(ctx, client.ObjectKeyFromObject(op), op); {
	case apierrors.IsNotFound(err):
	case err != nil:
		return Hold{}, err
	case op.Spec.Upgrade == nil || !metav1.IsControlledBy(op, app):
		return refused(fmt.Errorf("the Operation %s/%s has the name of the one that upgrades it, and is another: delete it", op.Namespace, op.Name)), nil
	default:
		return standing(op), nil
	}
	if begun, err := rolloutBegun(ctx, cli, app, up.To); err != nil {
		return Hold{}, err
	} else if begun {
		// A template written since would hold what is half done.
		return Hold{Reason: tenancy.RemovalReleased}, nil
	}
	tmpl, err := FindUpgrade(ctx, cli, target.Name, up.From, up.To)
	if err != nil {
		return refused(err), nil
	}
	if tmpl == nil {
		return Hold{Reason: tenancy.RemovalReleased}, nil
	}
	op = NewUpgrade(TemplateReference(tmpl), app, target, up, last)
	if err := cli.Create(ctx, op); err != nil && !apierrors.IsAlreadyExists(err) {
		return refused(fmt.Errorf("OperationTemplate %s holds the upgrade, and its Operation cannot be created: %w", tmpl.Name, err)), nil
	}
	return standing(op), nil
}

// FailedStep is the step op failed at, or "" to start over.
func FailedStep(op *v2alpha1.Operation) string {
	for _, w := range op.Status.Workflows {
		for _, s := range w.Steps {
			if s.Phase == workflowv1alpha1.WorkflowStepPhaseFailed {
				return s.Name
			}
		}
	}
	return ""
}

// RemovalLetGo reports whether op, a removal, no longer holds its target: it has got to its remove-target step, or somebody
// or its timeout went on without it.
func RemovalLetGo(op *v2alpha1.Operation) bool { return op.LetsGo() || Removing(op) }

// letGo reports whether the removal or the upgrade that op is for no longer waits.
func letGo(op *v2alpha1.Operation) bool {
	if op.Spec.Upgrade != nil {
		return UpgradeLetGo(op)
	}
	return RemovalLetGo(op)
}

// standing is what op, as it is, makes of the removal or the upgrade that waits for it. A Tenant's own admins read it, so it says nothing of
// what op holds.
func standing(op *v2alpha1.Operation) Hold {
	name := op.Namespace + "/" + op.Name
	switch last := len(op.Status.Attempts) - 1; {
	case letGo(op):
		return Hold{Reason: tenancy.RemovalReleased}
	case op.IsTerminal() && op.Status.Request != nil && op.Status.Request.Action == v2alpha1.OperationActionRestart:
		return Hold{Held: true, Reason: tenancy.RemovalWaitingForOperation, Message: "waits for Operation " + name + " to run again"}
	case op.IsTerminal() && last >= 0 && op.Status.Attempts[last].Action == v2alpha1.OperationActionRestart && op.Status.Attempts[last].Refused != "":
		return Hold{Held: true, Reason: tenancy.RemovalRestartRefused, Message: fmt.Sprintf("Operation %s did not succeed, and KubeVela could not restart it: a hub admin has to restart or skip it", name)}
	case op.IsTerminal():
		return Hold{Held: true, Reason: tenancy.RemovalOperationFailed, Message: fmt.Sprintf("Operation %s did not succeed: restart it, or skip it to go on without it", name)}
	}
	return Hold{Held: true, Reason: tenancy.RemovalWaitingForOperation, Message: "waits for Operation " + name}
}
