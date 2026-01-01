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
	"fmt"

	"github.com/kubevela/workflow/pkg/cue/process"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// before is the ApplicationRevision that op's target is read from: the one with the type op migrates it from, until it is
// migrated, or the last that had the component op removes where it was. It is "" for the Application as it is.
func before(op *v2alpha1.Operation) string {
	if opoperation.IsLeaving(op) {
		return op.Spec.Removal.Component.Revision
	}
	if op.Spec.Migration == nil || op.Spec.Migration.Part != "" || opoperation.Migrated(op) {
		return ""
	}
	return op.Spec.Migration.Revision
}

// migration is how a migrate-component step of op has the component applied. The Application's rollout does so once it sees
// the step running, and says in op's status how it went. Once it is healthy, done is called.
func migration(op *v2alpha1.Operation, done func()) oamprovidertypes.MigrateComponent {
	return func(session string) oamprovidertypes.Outcome {
		if op.Spec.Migration == nil {
			return oamprovidertypes.Outcome{Failed: true, Message: "the Operation migrates no component"}
		}
		what := fmt.Sprintf("%s to be applied as %s", opoperation.Migrant(op), op.Spec.Migration.To)
		switch at := op.Status.Migration; {
		case at == nil || at.StepSession != session:
			return oamprovidertypes.Outcome{Waiting: true, Message: "waits for " + what}
		case !at.Healthy && at.Message == "":
			return oamprovidertypes.Outcome{Waiting: true, Message: "waits for " + what + " and healthy"}
		case !at.Healthy:
			return oamprovidertypes.Outcome{Waiting: true, Message: "waits for " + what + " and healthy: " + at.Message}
		}
		done()
		return oamprovidertypes.Outcome{}
	}
}

// moved replaces target with what it is once op has migrated it, in pCtx too.
func (r *Reconciler) moved(ctx context.Context, op *v2alpha1.Operation, ws *v2alpha1.OperationWorkflowStatus, target *resolvedTarget, pCtx process.Context) error {
	now, err := r.targetAt(ctx, op, &op.Status.Template.Spec, "")
	if err != nil {
		return err
	}
	*target = *now
	target.migrated = true
	data := velaprocess.ContextData{Ctx: ctx, Namespace: op.Namespace, Cluster: ws.Cluster}
	target.describe(&data)
	fresh := velaprocess.NewContext(data)
	for _, key := range []string{velaprocess.ContextAppRevision, velaprocess.ContextAppRevisionNum, velaprocess.ContextComponents, velaprocess.ContextReplicaKey} {
		pCtx.PushData(key, fresh.GetData(key))
	}
	return nil
}
