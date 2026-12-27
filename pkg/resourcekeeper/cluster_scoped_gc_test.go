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

package resourcekeeper

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	storagev1 "k8s.io/api/storage/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apiserver/pkg/authentication/user"
	"k8s.io/apiserver/pkg/endpoints/request"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

// A requester allowed to write a cluster-scoped object once may be no longer when its Application goes.
func TestAClusterScopedObjectGoesThoughItsRequesterMayNoLongerReachIt(t *testing.T) {
	was := deletesAsSelf
	t.Cleanup(func() { deletesAsSelf = was })
	for name, tc := range map[string]struct {
		self, managed, gone bool
	}{
		"kept by the keeper itself":       {self: true, managed: true, gone: true},
		"as the requester, where not set": {self: false, managed: true},
		"another Application's stays":     {self: true, managed: false},
	} {
		t.Run(name, func(t *testing.T) {
			SetDeletesAsSelf(func(ctx context.Context) bool { _, ok := request.UserFrom(ctx); return ok && tc.self })
			refuse := func(ctx context.Context, o client.Object) error {
				if _, isClass := o.(*storagev1.StorageClass); isClass || o.GetObjectKind().GroupVersionKind().Kind == "StorageClass" {
					if u, ok := request.UserFrom(ctx); ok && u != nil {
						return kerrors.NewForbidden(storagev1.Resource("storageclasses"), "fast", nil)
					}
				}
				return nil
			}
			owner := map[string]string{oam.LabelAppName: "a", oam.LabelAppNamespace: "default"}
			if !tc.managed {
				owner[oam.LabelAppName] = "b"
			}
			cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(&storagev1.StorageClass{ObjectMeta: metav1.ObjectMeta{Name: "fast", Labels: owner}}).
				WithInterceptorFuncs(interceptor.Funcs{
					Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
						if err := refuse(ctx, o); err != nil {
							return err
						}
						return c.Get(ctx, key, o, opts...)
					},
					Delete: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.DeleteOption) error {
						if err := refuse(ctx, o); err != nil {
							return err
						}
						return c.Delete(ctx, o, opts...)
					},
				}).Build()
			mr := v1beta1.ManagedResource{}
			mr.APIVersion, mr.Kind, mr.Name = "storage.k8s.io/v1", "StorageClass", "fast"
			app := newAppOwner(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "default"}})
			rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "rt", Finalizers: []string{resourcetracker.Finalizer}}}
			rt.Spec.ManagedResources = []v1beta1.ManagedResource{mr}
			keeper := &resourceKeeper{Client: cli, owner: app, cache: newResourceCache(cli, app)}
			keeper.opts.Requester = func(ctx context.Context) context.Context { return ctx }
			keeper.cache.registerResourceTrackers(rt)
			h := &gcHandler{resourceKeeper: keeper, cfg: newGCConfig()}
			ctx := request.WithUser(context.Background(), &user.DefaultInfo{Name: "someone"})
			err := h.deleteManagedResource(ctx, mr, rt)
			require.Equal(t, !tc.self, err != nil, "%v", err)
			left := cli.Get(context.Background(), client.ObjectKey{Name: "fast"}, &storagev1.StorageClass{})
			require.Equal(t, tc.gone, kerrors.IsNotFound(left), "%v", left)
		})
	}
}
