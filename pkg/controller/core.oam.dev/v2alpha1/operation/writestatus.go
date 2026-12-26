/*
Copyright 2023 The KubeVela Authors.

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

	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	workflowoperation "github.com/oam-dev/kubevela/pkg/workflow/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// statusWriter is how a step of op records something on op's target. KubeVela writes it, with own: an account that could
// would need the whole of the Application's status, its workflow included. The step has no say in what it is recorded on.
func (r *Reconciler) statusWriter(own context.Context, op *v2alpha1.Operation, cluster string) oamprovidertypes.WriteStatus {
	return func(patch []byte) (oamprovidertypes.Outcome, error) {
		target := op.Spec.Target
		if !target.OfApplication() {
			return oamprovidertypes.Outcome{Failed: true, Message: "the Operation runs against no Application to write status on"}, nil
		}
		component := ""
		if target.Kind == v2alpha1.OperationTargetComponent {
			component = target.Name
		}
		if op.Status.Template.Spec.Attach.RunOnce {
			cluster = ""
		}
		err := workflowoperation.RecordStatus(own, r.APIReader, r.Client,
			client.ObjectKey{Namespace: op.Namespace, Name: target.ApplicationName()}, component, cluster, op.Name, patch)
		if err != nil && (opoperation.Passing(err) || kerrors.IsConflict(err)) {
			return oamprovidertypes.Outcome{}, err
		}
		if err != nil {
			return oamprovidertypes.Outcome{Failed: true, Message: err.Error()}, nil //nolint:nilerr // another try would end the same, so the step fails
		}
		return oamprovidertypes.Outcome{}, nil
	}
}
