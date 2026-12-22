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
package auth

import (
	"context"

	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
)

type stepUserKey struct{}

// WithStepUser records who a workflow's steps act as. The workflow keeps its own records as the controller, so only a
// step's provider calls are made as u (ContextAsStepUser).
func WithStepUser(ctx context.Context, u user.Info) context.Context {
	return context.WithValue(ctx, stepUserKey{}, u)
}

// StepUserFrom is who WithStepUser recorded.
func StepUserFrom(ctx context.Context) (user.Info, bool) {
	u, ok := ctx.Value(stepUserKey{}).(user.Info)
	return u, ok && u != nil
}

// ContextAsStepUser makes requests with ctx as the recorded step user, when there is one.
func ContextAsStepUser(ctx context.Context) context.Context {
	if u, ok := StepUserFrom(ctx); ok {
		return request.WithUser(ctx, u)
	}
	return ctx
}
