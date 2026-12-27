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

// Package v2definition records the DefinitionRevisions of Definitions 2.0
// Definitions, as the legacy kinds' controllers record theirs.
package v2definition

import (
	"context"

	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	ctrlrec "github.com/kubevela/pkg/controller/reconciler"
	"k8s.io/client-go/util/retry"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/definition.oam.dev/v2alpha1"
	oamctrl "github.com/oam-dev/kubevela/pkg/controller/core.oam.dev"
	coredef "github.com/oam-dev/kubevela/pkg/controller/core.oam.dev/v1beta1/core"
	"github.com/oam-dev/kubevela/version"
)

// Reconciler records a Definition's revisions.
type Reconciler struct {
	client.Client
	record               event.Recorder
	defRevLimit          int
	concurrentReconciles int
	ignoreDefNoCtrlReq   bool
	controllerVersion    string
}

// Reconcile makes a DefinitionRevision of the Definition as it is, when it
// has none, and records it as the latest.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	ctx, cancel := ctrlrec.NewReconcileContext(ctx)
	defer cancel()

	var d v2alpha1.Definition
	if err := r.Get(ctx, req.NamespacedName, &d); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	if d.DeletionTimestamp != nil {
		return ctrl.Result{}, nil
	}
	if !coredef.MatchControllerRequirement(&d, r.controllerVersion, r.ignoreDefNoCtrlReq) {
		klog.InfoS("skip definition: not match the controller requirement of definition", "definition", klog.KObj(&d))
		return ctrl.Result{}, nil
	}
	_, result, err := coredef.ReconcileDefinitionRevision(ctx, r.Client, r.record, &d, r.defRevLimit, func(revision *common.Revision) error {
		d.Status.LatestRevision = revision
		d.Status.Conditions = []condition.Condition{condition.ReconcileSuccess()}
		return r.updateStatus(ctx, &d)
	})
	if result != nil {
		return *result, err
	}
	return ctrl.Result{}, err
}

func (r *Reconciler) updateStatus(ctx context.Context, d *v2alpha1.Definition) error {
	status := d.DeepCopy().Status
	return retry.RetryOnConflict(retry.DefaultBackoff, func() error {
		if err := r.Get(ctx, client.ObjectKey{Namespace: d.Namespace, Name: d.Name}, d); err != nil {
			return err
		}
		d.Status = status
		return r.Status().Update(ctx, d)
	})
}

// SetupWithManager sets the reconciler up with the manager.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	r.record = event.NewAPIRecorder(mgr.GetEventRecorderFor("Definition")).
		WithAnnotations("controller", "Definition")
	return ctrl.NewControllerManagedBy(mgr).
		WithOptions(controller.Options{MaxConcurrentReconciles: r.concurrentReconciles}).
		For(&v2alpha1.Definition{}).
		Complete(r)
}

// Setup adds a controller that records Definitions' revisions.
func Setup(mgr ctrl.Manager, args oamctrl.Args) error {
	r := Reconciler{
		Client:               mgr.GetClient(),
		defRevLimit:          args.DefRevisionLimit,
		concurrentReconciles: args.ConcurrentReconciles,
		ignoreDefNoCtrlReq:   args.IgnoreDefinitionWithoutControllerRequirement,
		controllerVersion:    version.VelaVersion,
	}
	return r.SetupWithManager(mgr)
}
