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

package apiserver

import (
	"context"
	"fmt"
	"reflect"

	"github.com/kubevela/pkg/multicluster"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/access"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// cachedTypes are what every view reads to know who is asking and what there is. The rest is read live: a project's own
// objects are few in a list by namespace, and Secrets, revisions and trackers are not kept in memory.
var cachedTypes = []struct {
	obj  client.Object
	list client.ObjectList
}{
	{&corev1.Namespace{}, &corev1.NamespaceList{}},
	{&v1alpha1.Tenant{}, &v1alpha1.TenantList{}},
	{&v1alpha1.Project{}, &v1alpha1.ProjectList{}},
	{&rbacv1.ClusterRole{}, &rbacv1.ClusterRoleList{}},
	{&rbacv1.ClusterRoleBinding{}, &rbacv1.ClusterRoleBindingList{}},
	{&v1beta1.ComponentDefinition{}, &v1beta1.ComponentDefinitionList{}},
	{&v1beta1.TraitDefinition{}, &v1beta1.TraitDefinitionList{}},
	{&v1beta1.PolicyDefinition{}, &v1beta1.PolicyDefinitionList{}},
	{&v1beta1.WorkflowStepDefinition{}, &v1beta1.WorkflowStepDefinitionList{}},
	{&v1beta1.SourceDefinition{}, &v1beta1.SourceDefinitionList{}},
}

// caching reads cachedTypes from a cache of the hub, everything else there as live does, and any other cluster through clusters.
type caching struct {
	client.Client
	cache    client.Reader
	clusters client.Reader
	cached   map[reflect.Type]bool
}

func newCaching(live client.Client, reader, clusters client.Reader) client.Client {
	c := &caching{Client: live, cache: reader, clusters: clusters, cached: map[reflect.Type]bool{}}
	for _, t := range cachedTypes {
		c.cached[reflect.TypeOf(t.obj)], c.cached[reflect.TypeOf(t.list)] = true, true
	}
	return c
}

func (c *caching) reader(ctx context.Context, obj interface{}) client.Reader {
	cluster, _ := multicluster.ClusterFrom(ctx)
	if !multicluster.IsLocal(cluster) {
		return c.clusters
	}
	if c.cached[reflect.TypeOf(obj)] {
		return c.cache
	}
	return c.Client
}

func (c *caching) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	return c.reader(ctx, obj).Get(ctx, key, obj, opts...)
}

func (c *caching) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	return c.reader(ctx, list).List(ctx, list, opts...)
}

// startCache fills a cache of cachedTypes, and returns once it holds them.
func startCache(ctx context.Context, cfg *rest.Config) (client.Reader, error) {
	c, err := cache.New(cfg, cache.Options{Scheme: common.Scheme, DefaultTransform: cache.TransformStripManagedFields()})
	if err != nil {
		return nil, err
	}
	if err := c.IndexField(ctx, &v1alpha1.Project{}, access.ProjectNamespaceIndex, access.ProjectNamespaceIndexValue); err != nil {
		return nil, err
	}
	for _, t := range cachedTypes {
		if _, err := c.GetInformer(ctx, t.obj, cache.BlockUntilSynced(false)); err != nil {
			return nil, fmt.Errorf("caching %T: %w", t.obj, err)
		}
	}
	failed := make(chan error, 1)
	go func() { failed <- c.Start(ctx) }()
	synced := make(chan bool, 1)
	go func() { synced <- c.WaitForCacheSync(ctx) }()
	select {
	case err := <-failed:
		return nil, fmt.Errorf("the cache stopped before it was filled: %w", err)
	case ok := <-synced:
		if !ok {
			return nil, fmt.Errorf("the cache could not be filled")
		}
		return c, nil
	}
}
