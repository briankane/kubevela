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
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/tenancy"
	addonutil "github.com/oam-dev/kubevela/pkg/utils/addon"
)

// ConditionUpgradeHeld is tenancy.ConditionUpgradeHeld.
const ConditionUpgradeHeld = tenancy.ConditionUpgradeHeld

// Hold is whether something that is being deleted or upgraded waits, and why, as its RemovalHeld or UpgradeHeld condition
// says it.
type Hold struct {
	Held            bool
	Reason, Message string
	// Operation is the namespace and name of the one that has not let go, or "".
	Operation string
}

// Removal is something that is being removed, for HoldRemoval.
type Removal struct {
	Target v2alpha1.OperationTarget
	UID    types.UID
	// By is who deleted the target, or nil where nobody is on record.
	By *v2alpha1.OperationRemovedBy
	// Application is the target, where that is an Application and no addon's.
	Application *v1beta1.Application
	// Cluster is the target, where that is a cluster.
	Cluster *v1beta1.SpokeCluster
	// Asked passes on what somebody asked of the Operation there is. It may be nil.
	Asked func(*v2alpha1.Operation) error
	// Describe says what goes with the target, and what it waits for before its Operation is started, such as "waits for
	// project api to go first", or "".
	Describe func() (removed *v2alpha1.OperationRemoved, first string)
}

func (r *Removal) template(ctx context.Context, cli client.Reader) (*v2alpha1.OperationTemplate, error) {
	if r.Application != nil {
		return FindApplicationRemoval(ctx, cli, r.Application)
	}
	if r.Cluster != nil {
		return FindClusterRemoval(ctx, cli, r.Cluster)
	}
	return FindRemoval(ctx, cli, &r.Target)
}

// HoldRemoval is how the removal r stands with its Operation, which it starts if there is a template for one.
func HoldRemoval(ctx context.Context, cli client.Client, r Removal) (Hold, error) {
	target, uid := r.Target, r.UID
	id := v2alpha1.OperationRemoved{UID: uid}
	if r.Application != nil {
		id.Namespace = r.Application.Namespace
	}
	if r.Cluster != nil {
		id.Namespace = r.Cluster.Namespace
	}
	op := NewRemoval("", target, id)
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
		if r.Asked != nil {
			if err := r.Asked(op); err != nil {
				return Hold{}, err
			}
		}
		return standing(op), noteRemover(ctx, cli, op, r.By)
	}
	tmpl, err := r.template(ctx, cli)
	if err != nil {
		return refused(err), nil
	}
	if tmpl == nil {
		return Hold{Reason: tenancy.RemovalReleased}, nil
	}
	removed, first := r.Describe()
	if first != "" {
		return Hold{Held: true, Reason: tenancy.RemovalWaitingForOthers, Message: first}, nil
	}
	op = NewRemoval(TemplateReference(tmpl), target, *removed)
	op.Spec.Removal.RemovedBy = r.By
	if err := cli.Create(ctx, op); err != nil && !apierrors.IsAlreadyExists(err) {
		return refused(fmt.Errorf("OperationTemplate %s holds the removal, and its Operation cannot be created: %w", tmpl.Name, err)), nil
	}
	return standing(op), nil
}

// HoldersOf are the templates that hold the removal of app: that of its Operation if there is one, or else those for it. There are
// none once it is let go.
func HoldersOf(ctx context.Context, cli client.Reader, app *v1beta1.Application) ([]*v2alpha1.OperationTemplate, error) {
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetApplication, Name: app.Name}
	if app.Namespace == oam.SystemDefinitionNamespace {
		target = v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: addonutil.AppName2Addon(app.Name)}
	}
	return holdersOf(ctx, cli, NewRemoval("", target, v2alpha1.OperationRemoved{UID: app.UID, Namespace: app.Namespace}), func() ([]*v2alpha1.OperationTemplate, error) {
		if target.Kind == v2alpha1.OperationTargetAddon {
			return removals(ctx, cli, v2alpha1.OperationAttachScopeAddon, target.Name)
		}
		return ApplicationRemovals(ctx, cli, app)
	})
}

// ClusterHoldersOf are the templates that hold the removal of sc, as HoldersOf has them.
func ClusterHoldersOf(ctx context.Context, cli client.Reader, sc *v1beta1.SpokeCluster) ([]*v2alpha1.OperationTemplate, error) {
	target := v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetCluster, Name: sc.Name}
	return holdersOf(ctx, cli, NewRemoval("", target, v2alpha1.OperationRemoved{UID: sc.UID, Namespace: sc.Namespace}), func() ([]*v2alpha1.OperationTemplate, error) {
		return ClusterRemovals(ctx, cli, sc)
	})
}

// holdersOf is the template of op, a removal, or where there is no such Operation yet what matching finds.
func holdersOf(ctx context.Context, cli client.Reader, op *v2alpha1.Operation, matching func() ([]*v2alpha1.OperationTemplate, error)) ([]*v2alpha1.OperationTemplate, error) {
	switch err := cli.Get(ctx, client.ObjectKeyFromObject(op), op); {
	case apierrors.IsNotFound(err):
		return matching()
	case err != nil:
		return nil, err
	case RemovalLetGo(op):
		return nil, nil
	}
	tmpl, err := holderOf(ctx, cli, op)
	if err != nil || tmpl == nil {
		return nil, err
	}
	return []*v2alpha1.OperationTemplate{tmpl}, nil
}

// HoldUpgrade is how up, an upgrade of owner, which is target, stands with its Operation, which it starts if there is a
// template for one. held is whether up, or another upgrade owner was in until now, is held already: one that is only starting
// is not told by an Operation that is over how it went when it was last tried. first is what it waits for before its Operation
// is started, such as "waits for Tenant acme to go first", or "".
func HoldUpgrade(ctx context.Context, cli client.Client, owner client.Object, target v2alpha1.OperationTarget, up v2alpha1.OperationUpgraded, held bool, first string) (Hold, error) {
	last, err := CurrentUpgrade(ctx, cli, owner, &up)
	if err != nil {
		return Hold{}, err
	}
	if last != nil && (UpgradeLetGo(last) || !endedBy(last, owner) && (held || !last.IsTerminal())) {
		return standing(last), nil
	}
	op := NewUpgrade("", owner, target, up, last)
	refused := func(err error) Hold {
		return Hold{Held: true, Reason: tenancy.RemovalOperationRefused, Message: err.Error()}
	}
	switch err := cli.Get(ctx, client.ObjectKeyFromObject(op), op); {
	case apierrors.IsNotFound(err):
	case err != nil:
		return Hold{}, err
	case op.Spec.Upgrade == nil || !metav1.IsControlledBy(op, owner):
		return refused(fmt.Errorf("the Operation %s/%s has the name of the one that upgrades it, and is another: delete it", op.Namespace, op.Name)), nil
	default:
		return standing(op), nil
	}
	if first != "" {
		return Hold{Held: true, Reason: tenancy.RemovalWaitingForOthers, Message: first}, nil
	}
	if app, addon := owner.(*v1beta1.Application); addon {
		if begun, err := rolloutBegun(ctx, cli, app, up.To); err != nil {
			return Hold{}, err
		} else if begun {
			// A template written since would hold what is half done.
			return Hold{Reason: tenancy.RemovalReleased}, nil
		}
	}
	find := FindUpgrade
	if sc, cluster := owner.(*v1beta1.SpokeCluster); cluster {
		find = func(ctx context.Context, cli client.Reader, of Upgradable, from, to string) (*v2alpha1.OperationTemplate, error) {
			return FindClusterUpgrade(ctx, cli, sc, of, from, to)
		}
	}
	tmpl, err := find(ctx, cli, UpgradableOf(&target, &up), up.From, up.To)
	if err != nil {
		return refused(err), nil
	}
	if tmpl == nil {
		return Hold{Reason: tenancy.RemovalReleased}, nil
	}
	op = NewUpgrade(TemplateReference(tmpl), owner, target, up, last)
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

// LetGo reports whether the removal or the upgrade that op is for no longer waits.
func LetGo(op *v2alpha1.Operation) bool {
	if op.Spec.Upgrade != nil {
		return UpgradeLetGo(op)
	}
	return RemovalLetGo(op)
}

// standing is what op, as it is, makes of the removal or the upgrade that waits for it. A Tenant's own admins read it, so it
// says nothing of what op holds.
func standing(op *v2alpha1.Operation) Hold {
	name := op.Namespace + "/" + op.Name
	switch last := len(op.Status.Attempts) - 1; {
	case LetGo(op):
		return Hold{Reason: tenancy.RemovalReleased}
	case op.IsTerminal() && op.Status.Request != nil && op.Status.Request.Action == v2alpha1.OperationActionRestart:
		return Hold{Held: true, Reason: tenancy.RemovalWaitingForOperation, Message: "waits for Operation " + name + " to run again", Operation: name}
	case op.IsTerminal() && last >= 0 && op.Status.Attempts[last].Action == v2alpha1.OperationActionRestart && op.Status.Attempts[last].Refused != "":
		return Hold{Held: true, Reason: tenancy.RemovalRestartRefused, Message: fmt.Sprintf("Operation %s did not succeed, and KubeVela could not restart it: a hub admin has to restart or skip it", name), Operation: name}
	case op.IsTerminal():
		return Hold{Held: true, Reason: tenancy.RemovalOperationFailed, Message: fmt.Sprintf("Operation %s did not succeed: restart it, or skip it to go on without it", name), Operation: name}
	}
	return Hold{Held: true, Reason: tenancy.RemovalWaitingForOperation, Message: "waits for Operation " + name, Operation: name}
}
