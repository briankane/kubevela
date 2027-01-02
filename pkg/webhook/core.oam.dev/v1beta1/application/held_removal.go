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

package application

import (
	"context"
	"fmt"
	"slices"

	corev1 "k8s.io/api/core/v1"
	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/features"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// droppedFinalizer reports whether an update takes off the finalizer that an Application stays for until KubeVela has
// collected it.
func droppedFinalizer(old, app *v1beta1.Application) bool {
	return slices.Contains(old.Finalizers, oam.FinalizerResourceTracker) && !slices.Contains(app.Finalizers, oam.FinalizerResourceTracker)
}

// mayNotLetGo is why whoever made req may not have app go at once, or "". While it waits for an Operation, that is to skip the
// Operation, and asks for the same: skip on its template. KubeVela itself takes the finalizer off once nothing holds app.
func (h *ValidatingHandler) mayNotLetGo(ctx context.Context, app *v1beta1.Application, req admission.Request) (string, error) {
	if !utilfeature.DefaultMutableFeatureGate.Enabled(features.EnableOperations) {
		return "", nil
	}
	for _, by := range []struct {
		condition condition.ConditionType
		holders   func(context.Context, client.Reader, *v1beta1.Application) ([]*v2alpha1.OperationTemplate, error)
	}{{tenancy.ConditionRemovalHeld, operation.HoldersOf}, {tenancy.ConditionComponentRemovalHeld, operation.LeavingHoldersOf}} {
		held := app.Status.GetCondition(by.condition)
		if held.Status != corev1.ConditionTrue {
			continue
		}
		holders, err := by.holders(ctx, h.Client, app)
		if err != nil {
			return "", fmt.Errorf("find what the removal of Application %s waits for: %w", app.Name, err)
		}
		if why, err := h.mayNotSkip(ctx, app, held.Message, holders, req); why != "" || err != nil {
			return why, err
		}
	}
	return "", nil
}

// mayNotSkip is why whoever made req may not do without what holders, which hold app, do first, or "".
func (h *ValidatingHandler) mayNotSkip(ctx context.Context, app *v1beta1.Application, held string, holders []*v2alpha1.OperationTemplate, req admission.Request) (string, error) {
	decider := h.Decider
	if decider == nil {
		decider = access.Logged(access.Review{Client: h.Client})
	}
	ask, err := operation.AskerFor(ctx, h.Client, decider, app.Namespace, access.Subject{User: req.UserInfo.Username, Groups: req.UserInfo.Groups})
	if err != nil {
		return "", err
	}
	for _, t := range holders {
		ok, err := ask(access.VerbSkip, "operationtemplates", access.QualifiedName(t.Namespace, t.Name))
		if err != nil {
			return "", err
		}
		if !ok {
			return fmt.Sprintf("application %s/%s is held: %s. Taking its finalizer off would let it go at once, with its resources left behind, and no role %s holds grants skip on OperationTemplate %s/%s",
				app.Namespace, app.Name, held, req.UserInfo.Username, t.Namespace, t.Name), nil
		}
	}
	return "", nil
}
