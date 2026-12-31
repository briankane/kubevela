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
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/kubevela/pkg/multicluster"
	clustergatewayconfig "github.com/oam-dev/cluster-gateway/pkg/config"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apiserver/pkg/authentication/serviceaccount"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"

	"github.com/oam-dev/kubevela/pkg/access/sessions"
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

// clusterAt is the joined cluster a request to p, a clean path, goes to, or "" for one that stays on the hub. It goes by
// the path rather than the cluster on the context, which a step chooses and which may name one while the request stays.
func clusterAt(p string) string {
	rest, ok := strings.CutPrefix(p, gatewayPath)
	if !ok {
		return ""
	}
	cluster, rest, _ := strings.Cut(rest, "/")
	if multicluster.IsLocal(cluster) || (rest != "proxy" && !strings.HasPrefix(rest, "proxy/")) {
		return ""
	}
	return cluster
}

// leavesHub reports whether a request to p goes to a joined cluster. One whose path is not clean counts as the hub's.
func leavesHub(p string) bool {
	return path.Clean(p) == p && clusterAt(p) != ""
}

// ClusterCheck is why a step may not reach cluster, or "". An error is about finding out. What it requests with ctx goes to
// the hub as KubeVela, whoever the step acts as and wherever it does.
type ClusterCheck func(ctx context.Context, cluster string) (refusal string, err error)

type clusterCheckKey struct{}

// WithClusterCheck has check asked before each request that a step makes to a joined cluster, whether it reads or writes.
// What KubeVela itself requests with ctx is not asked about.
func WithClusterCheck(ctx context.Context, check ClusterCheck) context.Context {
	return context.WithValue(ctx, clusterCheckKey{}, check)
}

// refusedAt is the API error that a request to p with ctx is answered with in place of being sent, or nil.
func refusedAt(ctx context.Context, p string) (*kerrors.StatusError, error) {
	check, ok := ctx.Value(clusterCheckKey{}).(ClusterCheck)
	if _, named := NamedUserFrom(ctx); !ok || !named {
		return nil, nil
	}
	cluster := clusterAt(path.Clean(p))
	if cluster == "" {
		return nil, nil
	}
	refusal, err := check(multicluster.WithCluster(request.WithUser(ctx, nil), multicluster.Local), cluster)
	if err != nil {
		return nil, fmt.Errorf("ask whether the step may reach cluster %s: %w", cluster, err)
	}
	if refusal == "" {
		return nil, nil
	}
	return kerrors.NewForbidden(schema.GroupResource{Group: clustergatewayconfig.MetaApiGroupName, Resource: "virtualclusters"}, cluster, errors.New(refusal)), nil
}

// userFor is who a request to p with ctx is made as, and false for one made with KubeVela's own access.
func userFor(ctx context.Context, p string) (user.Info, bool) {
	u, named := NamedUserFrom(ctx)
	if away, ok := ctx.Value(awayStepUserKey{}).(awayStepUser); ok && named && leavesHub(p) {
		return away.Info, away.Info != nil
	}
	return u, named
}

// stepRefusal is what a step's author or runner needs to know when a cluster refuses a request to p with ctx: who the
// Operation acts as there, and what would let it. It is "" for what no Operation's step asks.
func stepRefusal(ctx context.Context, p string) string {
	who, ok := userFor(ctx, p)
	if _, step := ctx.Value(awayStepUserKey{}).(awayStepUser); !ok || !step {
		return ""
	}
	where := "on the hub"
	if leavesHub(p) {
		where = "in cluster " + clusterAt(p)
	}
	advice := "start it again from a role that has it"
	name := who.GetName()
	if _, _, role := sessions.RoleOf(name); !role && strings.HasPrefix(name, serviceaccount.ServiceAccountUsernamePrefix) {
		advice = "give that account the access, or have the template run as its invoker (runAs.mode Invoker), who may assume a role that has it"
	}
	return fmt.Sprintf("the Operation acts as %s %s, without the access this step needs there: %s", name, where, advice)
}
