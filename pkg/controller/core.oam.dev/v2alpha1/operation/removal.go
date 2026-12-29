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

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// removal is how a remove-target step of op has the target go. The controller that holds it lets it go once it sees the
// step running, and the step waits until it is gone. KubeVela looks for it, with own: the account the step runs as need not be
// able to.
func (r *Reconciler) removal(own context.Context, op *v2alpha1.Operation) oamprovidertypes.RemoveTarget {
	return func() (oamprovidertypes.Outcome, error) {
		if op.Spec.Removal == nil {
			return oamprovidertypes.Outcome{Failed: true, Message: "the Operation removes nothing"}, nil
		}
		target := op.Spec.Target
		live, err := opoperation.ReadTarget(own, r.APIReader, op.Namespace, target, op.Spec.Removal.UID)
		if err != nil {
			return oamprovidertypes.Outcome{}, fmt.Errorf("look for %s %s: %w", target.Kind, target.Name, err)
		}
		if live == nil {
			return oamprovidertypes.Outcome{}, nil
		}
		return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for %s %s to go", target.Kind, target.Name)}, nil
	}
}
