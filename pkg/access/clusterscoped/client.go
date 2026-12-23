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

// Package clusterscoped lets a project's Applications write the cluster-scoped objects a Platform rule allows, without
// the project ever holding the right to (KEP-2.37, Cluster-scoped objects).
package clusterscoped

import (
	"context"
	"slices"
	"strings"
	"time"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

var now = time.Now

// Request is one request for a cluster-scoped object, or with no Name for a list of them.
type Request struct {
	Kind schema.GroupKind
	Name string
	Read bool
}

// May says whether a rule lets the project whose hub namespace is project make r on cluster.
type May func(ctx context.Context, project, cluster string, r Request) bool

// ByRules asks the rules in force.
func ByRules(ctx context.Context, project, cluster string, r Request) bool {
	s := accessrules.Default
	return s != nil && s.ClusterScopedRequest(ctx, renderscope.Namespace{Name: project}, cluster, r.Kind, r.Name, r.Read)
}

// NewClient wraps the client KubeVela makes every request with. A request made as a project carries the project's
// cluster-scoped group only when may allows that very request; without the group the API server refuses it.
func NewClient(c client.Client, may May) client.Client { return &asserting{Client: c, may: may} }

type asserting struct {
	client.Client
	may May
}

var suffix = ":" + access.ProjectServiceAccount

// projectOf is the hub namespace of the project ctx acts as.
func projectOf(ctx context.Context) (user.Info, string, bool) {
	u, ok := request.UserFrom(ctx)
	if !ok || u == nil {
		return nil, "", false
	}
	ns, ok := strings.CutPrefix(u.GetName(), "system:serviceaccount:")
	if !ok {
		return nil, "", false
	}
	ns, ok = strings.CutSuffix(ns, suffix)
	return u, ns, ok && ns != ""
}

// ActsAsProject reports whether ctx acts as a project.
func ActsAsProject(ctx context.Context) bool {
	_, _, ok := projectOf(ctx)
	return ok
}

func (c *asserting) as(ctx context.Context, obj runtime.Object, namespace, name string, read bool) context.Context {
	u, project, ok := projectOf(ctx)
	if !ok || namespace != "" || (name == "" && !read) {
		return ctx
	}
	gvk, err := c.GroupVersionKindFor(obj)
	if err != nil {
		return ctx
	}
	cluster, _ := multicluster.ClusterFrom(ctx)
	if cluster == "" {
		cluster = multicluster.Local
	}
	gk := schema.GroupKind{Group: gvk.Group, Kind: strings.TrimSuffix(gvk.Kind, "List")}
	// The rules are read from the hub, as KubeVela, and with this client: as the project they would ask again.
	asSelf := multicluster.WithCluster(request.WithUser(ctx, nil), multicluster.Local)
	if !c.may(asSelf, project, cluster, Request{Kind: gk, Name: name, Read: read}) {
		return ctx
	}
	return request.WithUser(ctx, &user.DefaultInfo{Name: u.GetName(), UID: u.GetUID(), Extra: u.GetExtra(),
		Groups: append(slices.Clone(u.GetGroups()), access.ClusterScopedGroup(project))})
}

func (c *asserting) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	if key.Name == "" {
		return c.Client.Get(ctx, key, obj, opts...)
	}
	return c.Client.Get(c.as(ctx, obj, key.Namespace, key.Name, true), key, obj, opts...)
}

func (c *asserting) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	o := (&client.ListOptions{}).ApplyOptions(opts)
	return c.Client.List(c.as(ctx, list, o.Namespace, "", true), list, opts...)
}

func (c *asserting) Create(ctx context.Context, obj client.Object, opts ...client.CreateOption) error {
	return c.Client.Create(c.as(ctx, obj, obj.GetNamespace(), obj.GetName(), false), obj, opts...)
}

func (c *asserting) Update(ctx context.Context, obj client.Object, opts ...client.UpdateOption) error {
	return c.Client.Update(c.as(ctx, obj, obj.GetNamespace(), obj.GetName(), false), obj, opts...)
}

func (c *asserting) Patch(ctx context.Context, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
	return c.Client.Patch(c.as(ctx, obj, obj.GetNamespace(), obj.GetName(), false), obj, patch, opts...)
}

func (c *asserting) Delete(ctx context.Context, obj client.Object, opts ...client.DeleteOption) error {
	return c.Client.Delete(c.as(ctx, obj, obj.GetNamespace(), obj.GetName(), false), obj, opts...)
}
