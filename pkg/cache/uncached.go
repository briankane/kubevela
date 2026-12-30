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

package cache

import (
	"context"
	"strings"

	"k8s.io/apimachinery/pkg/labels"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/multicluster"
	"github.com/oam-dev/kubevela/pkg/oam"
)

// WithoutIndexes makes a client that reads past the cache fit for code written for the controller's own. What
// OptimizeListOp has listed by AppIndex, which only the cache has, it lists by the labels that the index is made from.
func WithoutIndexes(cli client.Client) client.Client {
	return withoutIndexes{cli}
}

type withoutIndexes struct {
	client.Client
}

// List implements client.Reader.
func (c withoutIndexes) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	asked := client.ListOptions{}
	asked.ApplyOptions(opts)
	if asked.FieldSelector == nil {
		return c.Client.List(ctx, list, opts...)
	}
	key, ok := asked.FieldSelector.RequiresExactMatch(AppIndex)
	if !ok {
		return c.Client.List(ctx, list, opts...)
	}
	namespace, name, _ := strings.Cut(key, "/")
	by := labels.Set{oam.LabelAppName: name}
	switch list.(type) {
	case *v1beta1.ResourceTrackerList:
		by[oam.LabelAppNamespace] = namespace
	case *v1beta1.ApplicationRevisionList:
		asked.Namespace = namespace
	default:
		return c.Client.List(ctx, list, opts...)
	}
	if asked.LabelSelector == nil {
		asked.LabelSelector = labels.Everything()
	}
	wanted, _ := labels.SelectorFromSet(by).Requirements()
	asked.LabelSelector, asked.FieldSelector = asked.LabelSelector.Add(wanted...), nil
	return c.Client.List(ctx, list, &asked)
}

// PastCache is cli reading from live, which has no cache and only the hub, what cli would read from its own. It keeps none of
// what other clusters have, so it reads those itself.
func PastCache(cli client.Client, live client.Reader) client.Client {
	return WithoutIndexes(pastCache{Client: cli, live: live})
}

type pastCache struct {
	client.Client
	live client.Reader
}

// Get implements client.Reader.
func (c pastCache) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	return c.reader(ctx).Get(ctx, key, obj, opts...)
}

// List implements client.Reader.
func (c pastCache) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	return c.reader(ctx).List(ctx, list, opts...)
}

func (c pastCache) reader(ctx context.Context) client.Reader {
	if in := multicluster.ClusterNameInContext(ctx); in != "" && in != multicluster.ClusterLocalName {
		return c.Client
	}
	return c.live
}
