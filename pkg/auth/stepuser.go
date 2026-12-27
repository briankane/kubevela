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
	"path"
	"strings"

	"github.com/kubevela/pkg/multicluster"
	clustergatewayconfig "github.com/oam-dev/cluster-gateway/pkg/config"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
)

type (
	stepUserKey     struct{}
	awayStepUserKey struct{}
	awayStepUser    struct{ user.Info }
)

// WithStepUser records who a workflow's steps act as. The workflow keeps its own records as the controller, so only a
// step's provider calls are made as u (ContextAsStepUser).
func WithStepUser(ctx context.Context, u user.Info) context.Context {
	return context.WithValue(ctx, stepUserKey{}, u)
}

// WithHubStepUser is WithStepUser for steps that act as u on the hub only. On a joined cluster they act as away, or, where
// it is nil, with KubeVela's own access, as an Application's components do.
func WithHubStepUser(ctx context.Context, u, away user.Info) context.Context {
	return context.WithValue(WithStepUser(ctx, u), awayStepUserKey{}, awayStepUser{away})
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

// gatewayPath is what the path of every request to a joined cluster starts with.
var gatewayPath = "/" + path.Join("apis", clustergatewayconfig.MetaApiGroupName, clustergatewayconfig.MetaApiVersionName, clustergatewayconfig.MetaApiResourceName) + "/"

// leavesHub reports whether a request to p goes to a joined cluster. It goes by the path rather than the cluster on the
// context, which a step chooses and which may name one while the request stays on the hub.
func leavesHub(p string) bool {
	rest, ok := strings.CutPrefix(p, gatewayPath)
	if !ok || path.Clean(p) != p {
		return false
	}
	cluster, rest, _ := strings.Cut(rest, "/")
	return !multicluster.IsLocal(cluster) && (rest == "proxy" || strings.HasPrefix(rest, "proxy/"))
}

// userFor is who a request to p with ctx is made as, and false for one made with KubeVela's own access.
func userFor(ctx context.Context, p string) (user.Info, bool) {
	u, named := NamedUserFrom(ctx)
	if away, ok := ctx.Value(awayStepUserKey{}).(awayStepUser); ok && named && leavesHub(p) {
		return away.Info, away.Info != nil
	}
	return u, named
}
