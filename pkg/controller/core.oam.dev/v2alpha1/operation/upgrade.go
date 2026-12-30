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
	"fmt"

	apierrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	"github.com/oam-dev/kubevela/pkg/oam"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// upgrade is how an upgrade-addon step of op has the new version rolled out. The Application controller, which holds it,
// lets it go once it sees the step running, and the step waits until a revision of that version has finished. KubeVela looks
// for it, with own: the account the step runs as need not be able to.
func (r *Reconciler) upgrade(own context.Context, op *v2alpha1.Operation) oamprovidertypes.UpgradeAddon {
	return func() (oamprovidertypes.Outcome, error) {
		fail := func(format string, args ...interface{}) (oamprovidertypes.Outcome, error) {
			return oamprovidertypes.Outcome{Failed: true, Message: fmt.Sprintf(format, args...)}, nil
		}
		up := op.Spec.Upgrade
		if up == nil {
			return fail("the Operation upgrades nothing")
		}
		addon, app := op.Spec.Target.Name, &v1beta1.Application{}
		err := r.APIReader.Get(own, opoperation.TargetKey(op.Namespace, op.Spec.Target), app)
		switch {
		case err != nil && !apierrors.IsNotFound(err):
			return oamprovidertypes.Outcome{}, fmt.Errorf("look for addon %s: %w", addon, err)
		case err != nil || app.UID != up.UID || app.DeletionTimestamp != nil:
			return fail("addon %s is being removed, or was", addon)
		case app.Labels[oam.LabelAddonVersion] != up.To:
			return fail("addon %s is to be at version %s now, not %s", addon, app.Labels[oam.LabelAddonVersion], up.To)
		}
		if done, err := opoperation.RolledOut(own, r.Client, app, up.To); err != nil || done {
			return oamprovidertypes.Outcome{}, err
		}
		return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for version %s of addon %s to be rolled out: its Application is %s", up.To, addon, app.Status.Phase)}, nil
	}
}
