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
package access

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	cuev1alpha1 "github.com/kubevela/pkg/apis/cue/v1alpha1"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/access/calls"
	"github.com/oam-dev/kubevela/pkg/oam"
	webhookutils "github.com/oam-dev/kubevela/pkg/webhook/utils"
)

// AccessGranted is False on a project's or Tenant's definition while its home may not use a function it names, and True
// once it may again. A definition that never lacked one has no such condition.
const AccessGranted condition.ConditionType = "AccessGranted"

// Why AccessGranted is as it is.
const (
	reasonGranted        condition.ConditionReason = "Granted"
	reasonNotGranted     condition.ConditionReason = "NotGranted"
	reasonWouldBeRefused condition.ConditionReason = "WouldBeRefused"
)

// DefinitionAccess keeps AccessGranted, so an author learns that a definition's access went before its users do.
type DefinitionAccess struct {
	Client client.Client
	// Decider answers from Client's RBAC when nil.
	Decider access.Decider
}

// localDefinition is what the pass reads of a definition, of any kind.
type localDefinition struct {
	kind      v1alpha1.LocalDefinitionKind
	schematic *common.Schematic
	status    *condition.ConditionedStatus
}

func read(o client.Object) (localDefinition, bool) {
	switch d := o.(type) {
	case *v1beta1.ComponentDefinition:
		return localDefinition{calls.KindOf("component", string(d.Spec.Type)), d.Spec.Schematic, &d.Status.ConditionedStatus}, true
	case *v1beta1.TraitDefinition:
		return localDefinition{"trait", d.Spec.Schematic, &d.Status.ConditionedStatus}, true
	case *v1beta1.PolicyDefinition:
		return localDefinition{"policy", d.Spec.Schematic, &d.Status.ConditionedStatus}, true
	case *v1beta1.WorkflowStepDefinition:
		return localDefinition{"workflowstep", d.Spec.Schematic, &d.Status.ConditionedStatus}, true
	case *v1beta1.SourceDefinition:
		return localDefinition{"source", d.Spec.Schematic, &d.Status.ConditionedStatus}, true
	}
	return localDefinition{}, false
}

// Reconcile implements reconcile.Reconciler. A pass is over every definition outside vela-system.
func (r *DefinitionAccess) Reconcile(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
	lib, err := webhookutils.FunctionLibrary(ctx, r.Client)
	if err != nil {
		return reconcile.Result{}, err
	}
	decider := r.Decider
	if decider == nil {
		decider = access.Local{Reader: r.Client}
	}
	check := &calls.Check{Reader: r.Client, Decider: decider}
	again := false
	for _, list := range []client.ObjectList{&v1beta1.ComponentDefinitionList{}, &v1beta1.TraitDefinitionList{}, &v1beta1.PolicyDefinitionList{},
		&v1beta1.WorkflowStepDefinitionList{}, &v1beta1.SourceDefinitionList{}} {
		if err := r.Client.List(ctx, list, client.UnsafeDisableDeepCopy); err != nil {
			return reconcile.Result{}, err
		}
		if err := meta.EachListItem(list, func(item runtime.Object) error {
			o, ok := item.(client.Object)
			if !ok || o.GetNamespace() == oam.SystemDefinitionNamespace || o.GetDeletionTimestamp() != nil {
				return nil
			}
			switch err := r.say(ctx, check, lib, o); {
			case apierrors.IsConflict(err):
				again = true
			case client.IgnoreNotFound(err) != nil:
				return err
			}
			return nil
		}); err != nil {
			return reconcile.Result{}, err
		}
	}
	if again {
		return reconcile.Result{RequeueAfter: settle}, nil
	}
	return reconcile.Result{}, nil
}

// say writes AccessGranted on o, which is the cache's and is not changed, when it says something else.
func (r *DefinitionAccess) say(ctx context.Context, check *calls.Check, lib *calls.Library, o client.Object) error {
	d, ok := read(o)
	if !ok {
		return nil
	}
	lacks := ""
	if d.schematic != nil && d.schematic.CUE != nil {
		var err error
		if lacks, err = check.Lacks(ctx, o.GetNamespace(), lib.Uses(d.kind, d.schematic.CUE.Template)); err != nil {
			return err
		}
	}
	now := d.status.GetCondition(AccessGranted)
	want := condition.Condition{Type: AccessGranted, Status: corev1.ConditionFalse, Reason: reasonNotGranted, Message: lacks}
	switch {
	case lacks == "" && now.Status != corev1.ConditionFalse:
		return nil
	case lacks == "":
		want.Status, want.Reason = corev1.ConditionTrue, reasonGranted
	case access.AccessMode == access.ModeAudit:
		want.Reason = reasonWouldBeRefused
	}
	if now.Equal(want) {
		return nil
	}
	want.LastTransitionTime = metav1.Now()
	changed := o.DeepCopyObject().(client.Object)
	c, _ := read(changed)
	c.status.SetConditions(want)
	return r.Client.Status().Patch(ctx, changed, client.MergeFromWithOptions(o, client.MergeFromWithOptimisticLock{}))
}

// SetupWithManager watches the definitions and everything their homes' access comes from.
func (r *DefinitionAccess) SetupWithManager(mgr ctrl.Manager) error {
	all := OnePass(everything)
	outside := func(o client.Object) bool { return o.GetNamespace() != oam.SystemDefinitionNamespace }
	definitions := builder.WithPredicates(predicate.Funcs{
		CreateFunc: func(e event.CreateEvent) bool { return outside(e.Object) },
		// Its own controller rewrites the conditions, so ours going matters as its template changing does.
		UpdateFunc: func(e event.UpdateEvent) bool {
			was, _ := read(e.ObjectOld)
			is, ok := read(e.ObjectNew)
			return ok && was.status != nil && outside(e.ObjectNew) && (e.ObjectOld.GetGeneration() != e.ObjectNew.GetGeneration() ||
				!was.status.GetCondition(AccessGranted).Equal(is.status.GetCondition(AccessGranted)))
		},
		DeleteFunc: func(event.DeleteEvent) bool { return false },
	})
	return ctrl.NewControllerManagedBy(mgr).Named("definition-access").
		Watches(&v1beta1.ComponentDefinition{}, all, definitions).
		Watches(&v1beta1.TraitDefinition{}, all, definitions).
		Watches(&v1beta1.PolicyDefinition{}, all, definitions).
		Watches(&v1beta1.WorkflowStepDefinition{}, all, definitions).
		Watches(&v1beta1.SourceDefinition{}, all, definitions).
		Watches(&cuev1alpha1.Package{}, all).
		Watches(&v1alpha1.Tenant{}, all).
		Watches(&v1alpha1.Project{}, all).
		Watches(&rbacv1.ClusterRole{}, all).
		Watches(&rbacv1.ClusterRoleBinding{}, all).
		Watches(&rbacv1.RoleBinding{}, all).
		Complete(reconcile.Func(func(ctx context.Context, _ reconcile.Request) (reconcile.Result, error) {
			return r.Reconcile(ctx, everything)
		}))
}
