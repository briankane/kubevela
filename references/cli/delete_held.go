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

package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/util/wait"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// removalTemplate is the template that runs when app is deleted, or nil: its own, or else the first of those for its components.
// One whose workloads stay has none.
func removalTemplate(ctx context.Context, cli client.Client, app *v1beta1.Application) (*v2alpha1.OperationTemplate, error) {
	var tmpl *v2alpha1.OperationTemplate
	var err error
	if target := operation.AddonTarget(app); target != nil {
		tmpl, err = operation.FindRemoval(ctx, cli, target)
	} else if !slices.Contains(app.Finalizers, oam.FinalizerOrphanResource) {
		if tmpl, err = operation.FindApplicationRemoval(ctx, cli, app); err == nil && tmpl == nil {
			tmpl, err = componentRemovalTemplate(ctx, cli, app)
		}
	}
	if meta.IsNoMatchError(err) {
		return nil, nil
	}
	return tmpl, err
}

func componentRemovalTemplate(ctx context.Context, cli client.Client, app *v1beta1.Application) (*v2alpha1.OperationTemplate, error) {
	if app.Namespace == types.DefaultKubeVelaNS {
		return nil, nil
	}
	all, err := operation.ComponentRemovals(ctx, cli)
	if err != nil {
		return nil, err
	}
	for _, c := range app.Spec.Components {
		typ, _, _ := strings.Cut(c.Type, "@")
		if tmpl, err := operation.PickComponentRemoval(all, typ); err != nil || tmpl != nil {
			return tmpl, err
		}
	}
	return nil, nil
}

// removalWaits is what the removal of app, which was just deleted, waits for, or "". Where a template is for it, or whoever
// deleted it may not read the templates, that is for KubeVela to say.
func removalWaits(ctx context.Context, cli client.Client, app *v1beta1.Application) (string, error) {
	tmpl, err := removalTemplate(ctx, cli, app)
	if err == nil && tmpl == nil {
		return "", nil
	}
	held, seen := "", false
	_ = wait.PollUntilContextTimeout(ctx, 200*time.Millisecond, removalSaid, true, func(ctx context.Context) (bool, error) {
		live := &v1beta1.Application{}
		if err := cli.Get(ctx, client.ObjectKeyFromObject(app), live); err != nil {
			seen = kerrors.IsNotFound(err)
			return seen, client.IgnoreNotFound(err)
		}
		held = removalHeld(&live.Status)
		seen = held != "" || live.Status.Phase == common.ApplicationDeleting || live.Status.GetCondition(tenancy.ConditionRemovalHeld).Status == corev1.ConditionFalse
		return seen, nil
	})
	switch {
	case seen || kerrors.IsForbidden(err):
		return held, nil
	case err != nil:
		return "", err
	}
	return fmt.Sprintf("OperationTemplate %s runs first, and KubeVela has not started it", tmpl.Name), nil
}
