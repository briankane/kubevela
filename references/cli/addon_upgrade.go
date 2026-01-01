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
	"errors"
	"fmt"
	"io"
	"time"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	commontypes "github.com/oam-dev/kubevela/apis/core.oam.dev/common"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/operation"
)

// addonTrackInterval is how often an addon that is being enabled is looked at, and addonRunningTimeout for how long.
var addonTrackInterval, addonRunningTimeout = 5 * time.Second, 600 * time.Second

// upgradeHeldError is an addon that stays at the version it is at until an Operation lets it go on.
type upgradeHeldError struct{ addon, waits string }

func (e *upgradeHeldError) Error() string {
	return fmt.Sprintf("Addon %s is not upgraded yet: %s\nTo see how it goes: vela addon status %s", tl(e.addon), tl(e.waits), tl(e.addon))
}

// unlessHeld is err, unless it is an upgrade that waits for an Operation: that has been asked for, and is said on out.
func unlessHeld(out io.Writer, err error) error {
	var held *upgradeHeldError
	if !errors.As(err, &held) {
		return err
	}
	_, err = fmt.Fprintln(out, held.Error())
	return err
}

// upgradeHeld is what the upgrade of the addon with status waits for, or "".
func upgradeHeld(status *commontypes.AppStatus) string {
	if status == nil {
		return ""
	}
	if held := status.GetCondition(operation.ConditionUpgradeHeld); held.Status == corev1.ConditionTrue {
		return held.Message
	}
	return ""
}

// upgradeWaits is whether app, an addon at rest, is about to move to a version an Operation comes before. The controller may
// not have seen it yet: a version is a label, which leaves the generation as it was. Whoever may not read what says so is
// told nothing.
func upgradeWaits(ctx context.Context, cli client.Client, app *v1beta1.Application) bool {
	target := operation.AddonTarget(app)
	if target == nil {
		return false
	}
	to := app.Labels[oam.LabelAddonVersion]
	move, err := operation.FindMove(ctx, cli, app, to)
	if err != nil || move == nil {
		return false
	}
	tmpl, err := operation.FindUpgrade(ctx, cli, operation.AddonUpgrade(target.Name), move.From, to)
	return err == nil && tmpl != nil
}
