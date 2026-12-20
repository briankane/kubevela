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

package sources

import (
	"context"
	"fmt"

	celengine "github.com/kubevela/pkg/cel"

	"github.com/kubevela/workflow/pkg/cue/process"
)

// triggerScopeKey carries the `triggers` scope: each of the Application's
// triggers by name -> what its registry source last found, nil before its first
// poll. A Go context value, so it reaches every surface of a reconcile (renders,
// policies, workflow steps, chained sources) without being written into the
// spec.
type triggerScopeKey struct{}

// triggerReaderKey marks a component render that reads `triggers`, directly or
// through a source.
type triggerReaderKey struct{}

// WithTriggerScope attaches the `triggers` scope.
func WithTriggerScope(ctx context.Context, scope map[string]interface{}) context.Context {
	if scope == nil {
		return ctx
	}
	return context.WithValue(ctx, triggerScopeKey{}, scope)
}

// TriggerScopeFrom is the `triggers` scope ctx carries, or nil.
func TriggerScopeFrom(ctx context.Context) map[string]interface{} {
	if ctx == nil {
		return nil
	}
	scope, _ := ctx.Value(triggerScopeKey{}).(map[string]interface{})
	return scope
}

// WithTriggerReader marks the render as one that reads `triggers`.
func WithTriggerReader(ctx context.Context) context.Context {
	return context.WithValue(ctx, triggerReaderKey{}, true)
}

// ReadsTriggers reports whether the render ctx belongs to reads `triggers`. Such
// a component is applied on every workflow run, since what it renders follows
// what a trigger last found.
func ReadsTriggers(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(triggerReaderKey{}).(bool)
	return v
}

// CarryTriggerScope returns to with from's `triggers` scope and reader mark, if
// it has them, so they stay known after a render's context is replaced.
func CarryTriggerScope(from, to context.Context) context.Context {
	if from == nil {
		return to
	}
	to = WithTriggerScope(to, TriggerScopeFrom(from))
	if ReadsTriggers(from) {
		to = WithTriggerReader(to)
	}
	return to
}

// SurfaceReadsTriggers reports whether an expression on this surface may read
// `triggers`: every surface but a trigger's own properties, which are resolved
// before the trigger runs and so cannot wait on what triggers find.
func SurfaceReadsTriggers(surface string) bool { return surface != SurfaceTrigger }

// triggerScopeFor is the `triggers` scope of a render on surface. A trigger's
// properties are handed it too, for the sources they read: those may read
// another trigger.
func triggerScopeFor(ctx process.Context, _ string) map[string]interface{} {
	return TriggerScopeFrom(ctx.GetCtx())
}

func (r *sourceResolver) triggerReadsFor(_ context.Context, reads []celengine.Read) (interface{}, error) {
	scope := r.triggerReads
	if scope == nil {
		scope = TriggerScopeFrom(r.goCtx)
	}
	return AnswerTriggerReads(scope, reads)
}

// AnswerTriggerReads answers triggers.<name>.<field> from scope. A trigger the
// Application does not have is an error; one that has found nothing yet is not
// ready, which a component waits on.
func AnswerTriggerReads(scope map[string]interface{}, reads []celengine.Read) (map[string]interface{}, error) {
	if scope == nil {
		return nil, fmt.Errorf("triggers are read only while the controller reconciles an Application with triggers")
	}
	for _, read := range reads {
		if len(read.Path) == 0 {
			continue
		}
		name := read.Path[0]
		v, ok := scope[name]
		if !ok {
			return nil, fmt.Errorf("the Application has no trigger named %q", name)
		}
		if v == nil {
			return nil, ComponentReadNotReady{Reason: fmt.Sprintf("waiting for trigger %s to find something", name)}
		}
	}
	return scope, nil
}
