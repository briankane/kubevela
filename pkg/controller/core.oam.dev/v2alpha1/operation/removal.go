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

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// removal is how a remove-target step of op has the target go. The Tenant controller lets it go once it sees the step
// running, and the step waits until it is gone. KubeVela looks for it, with own: the account the step runs as need not be
// able to.
func (r *Reconciler) removal(own context.Context, op *v2alpha1.Operation) oamprovidertypes.RemoveTarget {
	return func() (oamprovidertypes.Outcome, error) {
		if op.Spec.Removal == nil {
			return oamprovidertypes.Outcome{Failed: true, Message: "the Operation removes nothing"}, nil
		}
		live := &metav1.PartialObjectMetadata{}
		live.SetGroupVersionKind(schema.GroupVersionKind{Group: v1alpha1.Group, Version: v1alpha1.Version, Kind: string(op.Spec.Target.Kind)})
		switch err := r.APIReader.Get(own, opoperation.TargetKey(op.Spec.Target), live); {
		case kerrors.IsNotFound(err):
			return oamprovidertypes.Outcome{}, nil
		case err != nil:
			return oamprovidertypes.Outcome{}, fmt.Errorf("look for %s %s: %w", op.Spec.Target.Kind, op.Spec.Target.Name, err)
		case live.UID != op.Spec.Removal.UID:
			return oamprovidertypes.Outcome{}, nil
		}
		return oamprovidertypes.Outcome{Waiting: true, Message: fmt.Sprintf("waits for %s %s to go", op.Spec.Target.Kind, op.Spec.Target.Name)}, nil
	}
}
