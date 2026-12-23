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

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kubevela/workflow/pkg/cue/process"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v2alpha1"
	velaprocess "github.com/oam-dev/kubevela/pkg/cue/process"
	opoperation "github.com/oam-dev/kubevela/pkg/oam/operation"
	oamprovidertypes "github.com/oam-dev/kubevela/pkg/workflow/providers/types"
)

// before is the ApplicationRevision that op's target is read from: the one with the type op migrates it from, until it is
// migrated. It is "" for the Application as it is.
func before(op *v2alpha1.Operation) string {
	if op.Spec.Migration == nil || opoperation.Migrated(op) {
		return ""
	}
	return op.Spec.Migration.Revision
}

// stillWanted is an error where op migrates a component of app to a type that the revision app rolls out no longer gives
// it.
func (r *Reconciler) stillWanted(ctx context.Context, op *v2alpha1.Operation, app *v1beta1.Application) error {
	if op.Spec.Migration == nil || app.Status.LatestRevision == nil {
		return nil
	}
	rev := &v1beta1.ApplicationRevision{}
	if err := r.APIReader.Get(ctx, client.ObjectKey{Namespace: app.Namespace, Name: app.Status.LatestRevision.Name}, rev); err != nil {
		return fmt.Errorf("get the ApplicationRevision that is rolled out: %w", err)
	}
	if err := rev.Spec.DecodeError(); err != nil {
		return fmt.Errorf("read ApplicationRevision %s: %w", rev.Name, err)
	}
	name, to, is := op.Spec.Target.Name, op.Spec.Migration.To, "has no such component"
	for _, c := range rev.Spec.Application.Spec.Components {
		if c.Name == name && opoperation.SameType(to, c.Type) {
			return nil
		}
		if c.Name == name {
			is = "has it as " + c.Type
		}
	}
	return fmt.Errorf("%s is no longer to be migrated to %s: Application %s %s", name, to, app.Name, is)
}

// migration is how a migrate-component step of op has the component applied. The Application's rollout does so once it sees
// the step running, and says in op's status how it went. Once it is healthy, done is called.
func migration(op *v2alpha1.Operation, done func()) oamprovidertypes.MigrateComponent {
	return func(session string) oamprovidertypes.Outcome {
		if op.Spec.Migration == nil {
			return oamprovidertypes.Outcome{Failed: true, Message: "the Operation migrates no component"}
		}
		what := fmt.Sprintf("%s to be applied as %s", op.Spec.Target.Name, op.Spec.Migration.To)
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
	data := velaprocess.ContextData{Ctx: ctx, Namespace: op.Namespace, Cluster: ws.Cluster}
	target.describe(&data)
	fresh := velaprocess.NewContext(data)
	for _, key := range []string{velaprocess.ContextAppRevision, velaprocess.ContextAppRevisionNum, velaprocess.ContextComponents, velaprocess.ContextReplicaKey} {
		pCtx.PushData(key, fresh.GetData(key))
	}
	return nil
}
