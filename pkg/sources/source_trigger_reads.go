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

// triggerScopeKey carries the `triggers` scope of a render: each of the
// Application's triggers by name -> what its registry source last found, nil
// before its first poll. A Go context value, like the component scope, so the
// values reach the render without being written into the component.
type triggerScopeKey struct{}

// WithTriggerScope attaches the `triggers` scope for a render.
func WithTriggerScope(ctx context.Context, scope map[string]interface{}) context.Context {
	if scope == nil {
		return ctx
	}
	return context.WithValue(ctx, triggerScopeKey{}, scope)
}

// CarryTriggerScope returns to with from's `triggers` scope, if it has one, so
// the scope stays known after a render's context is replaced.
func CarryTriggerScope(from, to context.Context) context.Context {
	if from == nil {
		return to
	}
	scope, _ := from.Value(triggerScopeKey{}).(map[string]interface{})
	return WithTriggerScope(to, scope)
}

// HasTriggerScope reports whether the render ctx belongs to was handed the
// `triggers` scope, which it is only when it reads it.
func HasTriggerScope(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	_, ok := ctx.Value(triggerScopeKey{}).(map[string]interface{})
	return ok
}

// SurfaceReadsTriggers reports whether an expression on this surface may read
// `triggers`: a component or trait render, which the controller hands the
// Application's trigger values.
func SurfaceReadsTriggers(surface string) bool {
	return SurfaceReadsComponents(surface)
}

func triggerScopeFor(ctx process.Context, surface string) map[string]interface{} {
	if !SurfaceReadsTriggers(surface) || ctx.GetCtx() == nil {
		return nil
	}
	scope, _ := ctx.GetCtx().Value(triggerScopeKey{}).(map[string]interface{})
	return scope
}

// triggerReadsFor answers triggers.<name>.<field> from the scope. A trigger the
// Application does not have is an error; one that has found nothing yet makes
// the component wait for its first poll.
func (r *sourceResolver) triggerReadsFor(_ context.Context, reads []celengine.Read) (interface{}, error) {
	if r.triggerReads == nil {
		return nil, fmt.Errorf("triggers are read only in an Application's render by the controller")
	}
	for _, read := range reads {
		if len(read.Path) == 0 {
			continue
		}
		name := read.Path[0]
		v, ok := r.triggerReads[name]
		if !ok {
			return nil, fmt.Errorf("the Application has no trigger named %q", name)
		}
		if v == nil {
			return nil, ComponentReadNotReady{Reason: fmt.Sprintf("waiting for trigger %s to find something", name)}
		}
	}
	return r.triggerReads, nil
}
