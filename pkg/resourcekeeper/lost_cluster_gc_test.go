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

	pkgmulticluster "github.com/kubevela/pkg/multicluster"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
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

const lostCluster = "lost"

// lostClusterClient refuses a requester everything on lostCluster, as the hub does once a project's access to it is
// withdrawn. unstored reads objects there as an aggregated API answers: with no resource version.
func lostClusterClient(unstored bool, objs ...client.Object) client.Client {
	refuse := func(ctx context.Context) error {
		cluster, _ := pkgmulticluster.ClusterFrom(ctx)
		if u, ok := request.UserFrom(ctx); ok && u != nil && cluster == lostCluster {
			return kerrors.NewForbidden(schema.GroupResource{Group: "cluster.core.oam.dev", Resource: "clustergateways"}, lostCluster, nil)
		}
		return nil
	}
	return fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).WithInterceptorFuncs(interceptor.Funcs{
		Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, o client.Object, opts ...client.GetOption) error {
			if err := refuse(ctx); err != nil {
				return err
			}
			err := c.Get(ctx, key, o, opts...)
			if _, tracker := o.(*v1beta1.ResourceTracker); unstored && !tracker {
				o.SetResourceVersion("")
			}
			return err
		},
		Update: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.UpdateOption) error {
			if err := refuse(ctx); err != nil {
				return err
			}
			return c.Update(ctx, o, opts...)
		},
		Delete: func(ctx context.Context, c client.WithWatch, o client.Object, opts ...client.DeleteOption) error {
			if err := refuse(ctx); err != nil {
				return err
			}
			return c.Delete(ctx, o, opts...)
		},
	}).Build()
}

func asSomeone(ctx context.Context) context.Context {
	return request.WithUser(ctx, &user.DefaultInfo{Name: "someone"})
}

func collectAsSelf(t *testing.T, self bool) {
	was := deletesAsSelf
	t.Cleanup(func() { deletesAsSelf = was })
	SetDeletesAsSelf(func(ctx context.Context) bool { u, ok := request.UserFrom(ctx); return ok && u != nil && self })
}

func TestWhatAnApplicationLeftOnAClusterItLostIsCollected(t *testing.T) {
	const mine, other = "default/a", "default/b"
	for name, tc := range map[string]struct {
		asRequester, deleting, orphaning, unstored bool
		owner, sharedBy                            string

		refused, gone bool
		// left is who the object says it belongs to afterwards
		left string
	}{
		"a deploy that no longer reaches it":         {owner: mine, gone: true},
		"the Application is deleted":                 {owner: mine, deleting: true, gone: true},
		"as the requester, where not set":            {owner: mine, asRequester: true, refused: true, left: mine},
		"another Application's stays":                {owner: other, left: other},
		"a shared one goes to the next":              {owner: mine, sharedBy: mine + "," + other, left: other},
		"one to be kept is let go of":                {owner: mine, deleting: true, orphaning: true},
		"one with no marks is not taken for its own": {unstored: true, refused: true},
	} {
		t.Run(name, func(t *testing.T) {
			collectAsSelf(t, !tc.asRequester)
			cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "default"}}
			if tc.owner != "" {
				cm.Labels = resourcetracker.LabelsForKey(tc.owner)
			}
			if tc.sharedBy != "" {
				cm.Annotations = map[string]string{oam.AnnotationAppSharedBy: tc.sharedBy}
			}
			now := metav1.Now()
			rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "a-v1-default", Finalizers: []string{resourcetracker.Finalizer}, DeletionTimestamp: &now}}
			mr := v1beta1.ManagedResource{}
			mr.APIVersion, mr.Kind, mr.Name, mr.Namespace, mr.Cluster = "v1", "ConfigMap", "web", "default", lostCluster
			rt.Spec.ManagedResources = []v1beta1.ManagedResource{mr}
			app := &v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "default"}}
			if tc.deleting {
				app.DeletionTimestamp = &now
			}
			if tc.orphaning {
				app.Finalizers = []string{oam.FinalizerOrphanResource}
			}
			cli := lostClusterClient(tc.unstored, cm, rt)
			owner := newAppOwner(app)
			keeper := &resourceKeeper{Client: cli, owner: owner, cache: newResourceCache(cli, owner),
				_historyRTs: []*v1beta1.ResourceTracker{rt}, opts: Options{Requester: asSomeone}}

			var err error
			for pass := 0; pass < 2 && err == nil && len(rt.GetFinalizers()) != 0; pass++ {
				_, _, err = keeper.garbageCollect(context.Background(), newGCConfig())
			}
			require.Equal(t, tc.refused, kerrors.IsForbidden(errors.Cause(err)), "%v", err)
			if !tc.refused {
				require.NoError(t, err)
				require.Empty(t, rt.GetFinalizers(), "the tracker is let go")
			}
			got := &corev1.ConfigMap{}
			err = cli.Get(context.Background(), client.ObjectKeyFromObject(cm), got)
			require.Equal(t, tc.gone, kerrors.IsNotFound(err), "%v", err)
			if !tc.gone {
				require.Equal(t, tc.left, owner.ControlledBy(got))
			}
		})
	}
}

// A workflow's own delete is something the project does, so it needs the project's access.
func TestAnExplicitDeleteStaysTheRequesters(t *testing.T) {
	collectAsSelf(t, true)
	cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "web", Namespace: "default", Labels: resourcetracker.LabelsForKey("default/a"), ResourceVersion: "1"}}
	cli := lostClusterClient(false, cm)
	owner := newAppOwner(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "a", Namespace: "default"}})
	mr := v1beta1.ManagedResource{}
	mr.APIVersion, mr.Kind, mr.Name, mr.Namespace, mr.Cluster = "v1", "ConfigMap", "web", "default", lostCluster
	live := mr.ToUnstructured()
	require.NoError(t, cli.Get(context.Background(), client.ObjectKeyFromObject(cm), live))
	err := DeleteManagedResource(asSomeone(context.Background()), cli, mr, live, owner, nil)
	require.True(t, kerrors.IsForbidden(errors.Cause(err)), "%v", err)
}
