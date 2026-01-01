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
	"errors"
	"maps"
	"slices"
	"strings"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	"k8s.io/klog/v2"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kubevela/pkg/multicluster"

	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/accessrules"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/oam/renderscope"
)

// Request is one request for a cluster-scoped object, or with no Name for a list of them.
type Request struct {
	Kind schema.GroupKind
	Name string
}

// Rules are the Platform's, asked as KubeVela on the hub.
type Rules interface {
	// Allows is what the rules open of r on cluster to the project whose hub namespace is project.
	Allows(ctx context.Context, project, cluster string, r Request) accessrules.ClusterScopedGrant
	// TenantOf is the Tenant of the project holding a hub namespace, or "".
	TenantOf(ctx context.Context, namespace string) string
}

// InForce are the rules vela-core runs with.
type InForce struct{}

// Allows implements Rules.
func (InForce) Allows(ctx context.Context, project, cluster string, r Request) accessrules.ClusterScopedGrant {
	if s := accessrules.Default; s != nil {
		return s.ClusterScopedRequest(ctx, renderscope.Namespace{Name: project}, cluster, r.Kind, r.Name)
	}
	return accessrules.ClusterScopedNone
}

// TenantOf implements Rules.
func (InForce) TenantOf(ctx context.Context, namespace string) string {
	if s := accessrules.Default; s != nil {
		return s.TenantOf(ctx, namespace)
	}
	return ""
}

// NewClient wraps the client KubeVela makes every request with. A request made as a project carries the project's
// cluster-scoped group only when the rules allow that very request, and a write only for an object of the project's own
// Tenant; without the group the API server refuses it.
func NewClient(c client.Client, rules Rules) client.Client {
	return &asserting{Client: c, rules: rules}
}

type asserting struct {
	client.Client
	rules Rules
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

// asked is a request as a project for a cluster-scoped object, and what the rules open of it.
type asked struct {
	who     user.Info
	project string
	kind    schema.GroupVersionKind
	name    string
	grant   accessrules.ClusterScopedGrant
}

func (c *asserting) ask(ctx context.Context, obj runtime.Object, namespace, name string) *asked {
	u, project, ok := projectOf(ctx)
	if !ok || namespace != "" {
		return nil
	}
	gvk, err := c.GroupVersionKindFor(obj)
	if err != nil {
		return nil
	}
	gvk.Kind = strings.TrimSuffix(gvk.Kind, "List")
	cluster, _ := multicluster.ClusterFrom(ctx)
	if cluster == "" {
		cluster = multicluster.Local
	}
	a := &asked{who: u, project: project, kind: gvk, name: name}
	a.grant = c.rules.Allows(onHub(ctx), project, cluster, Request{Kind: gvk.GroupKind(), Name: name})
	return a
}

// onHub is ctx as KubeVela, for the hub. The rules are read with this very client: as the project it would ask again.
func onHub(ctx context.Context) context.Context {
	return multicluster.WithCluster(request.WithUser(ctx, nil), multicluster.Local)
}

// with is ctx carrying the project's group.
func (a *asked) with(ctx context.Context) context.Context {
	return request.WithUser(ctx, &user.DefaultInfo{Name: a.who.GetName(), UID: a.who.GetUID(), Extra: a.who.GetExtra(),
		Groups: append(slices.Clone(a.who.GetGroups()), access.ClusterScopedGroup(a.project))})
}

// own refuses an object that is not the project's Tenant's. It does not say whose it is, as Tenants are not told of
// each other; the log does.
func (c *asserting) own(ctx context.Context, a *asked, obj client.Object) error {
	hub := onHub(ctx)
	tenant := c.rules.TenantOf(hub, a.project)
	holder := obj.GetLabels()[access.LabelTenant]
	if ns := obj.GetLabels()[oam.LabelAppNamespace]; holder == "" && ns != "" {
		holder = c.rules.TenantOf(hub, ns)
	}
	if tenant != "" && holder == tenant {
		return nil
	}
	klog.InfoS("a project was refused a cluster-scoped object that is not its Tenant's", "project", a.project, "kind", a.kind.GroupKind().String(), "name", a.name, "holder", holder)
	return apierrors.NewForbidden(schema.GroupResource{Group: a.kind.Group, Resource: a.kind.Kind}, a.name,
		errors.New("it was not made by this project's Tenant, so only the Platform may change it or hand it over"))
}

// write is ctx for a write of an object there already, once it is seen to be the Tenant's.
func (c *asserting) write(ctx context.Context, obj client.Object) (context.Context, error) {
	a := c.ask(ctx, obj, obj.GetNamespace(), obj.GetName())
	if a == nil || a.grant&accessrules.ClusterScopedWrite == 0 {
		return ctx, nil
	}
	live := &metav1.PartialObjectMetadata{}
	live.SetGroupVersionKind(a.kind)
	switch err := c.Client.Get(request.WithUser(ctx, nil), client.ObjectKey{Name: a.name}, live); {
	case apierrors.IsNotFound(err):
		return a.with(ctx), nil
	case err != nil:
		return ctx, err
	}
	return a.with(ctx), c.own(ctx, a, live)
}

func (c *asserting) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	a := c.ask(ctx, obj, key.Namespace, key.Name)
	if a == nil || a.grant == accessrules.ClusterScopedNone {
		return c.Client.Get(ctx, key, obj, opts...)
	}
	if err := c.Client.Get(a.with(ctx), key, obj, opts...); err != nil || a.grant&accessrules.ClusterScopedRead != 0 {
		return err
	}
	return c.own(ctx, a, obj)
}

func (c *asserting) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if a := c.ask(ctx, list, (&client.ListOptions{}).ApplyOptions(opts).Namespace, ""); a != nil && a.grant&accessrules.ClusterScopedRead != 0 {
		ctx = a.with(ctx)
	}
	return c.Client.List(ctx, list, opts...)
}

func (c *asserting) Create(ctx context.Context, obj client.Object, opts ...client.CreateOption) error {
	if a := c.ask(ctx, obj, obj.GetNamespace(), obj.GetName()); a != nil && a.grant&accessrules.ClusterScopedWrite != 0 {
		if tenant := c.rules.TenantOf(onHub(ctx), a.project); tenant != "" {
			labels := maps.Clone(obj.GetLabels())
			if labels == nil {
				labels = map[string]string{}
			}
			labels[access.LabelTenant] = tenant
			obj.SetLabels(labels)
			ctx = a.with(ctx)
		}
	}
	return c.Client.Create(ctx, obj, opts...)
}

func (c *asserting) Update(ctx context.Context, obj client.Object, opts ...client.UpdateOption) error {
	ctx, err := c.write(ctx, obj)
	if err != nil {
		return err
	}
	return c.Client.Update(ctx, obj, opts...)
}

func (c *asserting) Patch(ctx context.Context, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
	ctx, err := c.write(ctx, obj)
	if err != nil {
		return err
	}
	return c.Client.Patch(ctx, obj, patch, opts...)
}

func (c *asserting) Delete(ctx context.Context, obj client.Object, opts ...client.DeleteOption) error {
	ctx, err := c.write(ctx, obj)
	if err != nil {
		return err
	}
	return c.Client.Delete(ctx, obj, opts...)
}
