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
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/util/wait"
	"sigs.k8s.io/controller-runtime/pkg/client"

	commontypes "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/condition"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/apis/types"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
	"github.com/oam-dev/kubevela/pkg/tenancy"
)

// removalSaid is how long to wait for the controller to say whether the removal of an addon waits for an Operation.
var removalSaid = 10 * time.Second

// removalHeld is what the removal of the Application with status waits for, or "": its own Operation, or else those of its
// components.
func removalHeld(status *commontypes.AppStatus) string {
	if status == nil {
		return ""
	}
	for _, of := range []condition.ConditionType{tenancy.ConditionRemovalHeld, tenancy.ConditionComponentRemovalHeld} {
		if held := status.GetCondition(of); held.Status == corev1.ConditionTrue {
			return held.Message
		}
	}
	return ""
}

func addonTarget(name string) *v2alpha1.OperationTarget {
	return &v2alpha1.OperationTarget{Kind: v2alpha1.OperationTargetAddon, Name: name}
}

// disabledMessage is how the addon called name, which was just deleted, goes: some of them wait for an Operation first.
func disabledMessage(ctx context.Context, cli client.Client, name string) string {
	done := fmt.Sprintf("Successfully disable addon:%s", name)
	tmpl, err := operation.FindRemoval(ctx, cli, addonTarget(name))
	if (err == nil && tmpl == nil) || meta.IsNoMatchError(err) {
		return done
	}
	held := ""
	_ = wait.PollUntilContextTimeout(ctx, 200*time.Millisecond, removalSaid, true, func(ctx context.Context) (bool, error) {
		app := &v1beta1.Application{}
		if err := cli.Get(ctx, operation.TargetKey("", addonTarget(name)), app); err != nil {
			return true, client.IgnoreNotFound(err)
		}
		held = removalHeld(&app.Status)
		return held != "" || app.Status.GetCondition(tenancy.ConditionRemovalHeld).Status == corev1.ConditionFalse, nil
	})
	if held == "" {
		return done
	}
	return fmt.Sprintf("Addon %s is not removed yet: %s\nTo see how it goes: vela addon status %s", tl(name), tl(held), tl(name))
}

// checkRemovalHooks refuses to uninstall KubeVela while an addon has an Operation to run before it goes, since nothing would
// be left to run it.
func checkRemovalHooks(ctx context.Context, cli client.Client) error {
	apps := &v1beta1.ApplicationList{}
	if err := cli.List(ctx, apps, client.InNamespace(types.DefaultKubeVelaNS), client.HasLabels{oam.LabelAddonName}); err != nil {
		return err
	}
	var waits []string
	for i := range apps.Items {
		app := &apps.Items[i]
		target := operation.AddonTarget(app)
		if target == nil || app.Status.GetCondition(tenancy.ConditionRemovalHeld).Status == corev1.ConditionFalse {
			continue
		}
		if held := removalHeld(&app.Status); held != "" {
			waits = append(waits, fmt.Sprintf("%s: %s", tl(target.Name), tl(held)))
			continue
		}
		tmpl, err := operation.FindRemoval(ctx, cli, target)
		switch {
		case meta.IsNoMatchError(err):
			return nil
		case err != nil:
			return err
		case tmpl != nil:
			waits = append(waits, fmt.Sprintf("%s: runs OperationTemplate %s when it is removed: disable it with vela addon disable %s, or delete the template to go without it", tl(target.Name), tl(tmpl.Name), tl(target.Name)))
		}
	}
	if len(waits) == 0 {
		return nil
	}
	return fmt.Errorf("these addons have an Operation to run first, which needs KubeVela:\n  %s", strings.Join(waits, "\n  "))
}
