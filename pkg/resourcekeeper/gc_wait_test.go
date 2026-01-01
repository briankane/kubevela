/*
 Copyright 2026. The KubeVela Authors.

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
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	kerrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1alpha1"
	"github.com/oam-dev/kubevela/apis/core.oam.dev/v1beta1"
	"github.com/oam-dev/kubevela/pkg/oam"
	"github.com/oam-dev/kubevela/pkg/resourcetracker"
	"github.com/oam-dev/kubevela/pkg/utils/common"
)

func TestWhatWaitsIsNeitherDeletedNorLetGoOf(t *testing.T) {
	ctx, now := context.Background(), metav1.Now()
	var orphan v1alpha1.GarbageCollectPropagation = v1alpha1.GarbageCollectPropagationOrphan
	object := func(name string, change func(*corev1.ConfigMap)) *corev1.ConfigMap {
		cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name, Labels: map[string]string{oam.LabelAppName: "shop", oam.LabelAppNamespace: "team"}}}
		if change != nil {
			change(cm)
		}
		return cm
	}
	record := func(name string) v1beta1.ManagedResource {
		mr := v1beta1.ManagedResource{}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Component = "v1", "ConfigMap", "team", name, name
		return mr
	}
	kept := record("kept")
	kept.SkipGC = true
	tracker := func(name string, going bool, of ...v1beta1.ManagedResource) *v1beta1.ResourceTracker {
		rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: name, Finalizers: []string{resourcetracker.Finalizer}}}
		if going {
			rt.DeletionTimestamp = &now
		}
		rt.Spec.ManagedResources = of
		return rt
	}
	was := tracker("v1", true, record("db"), record("web"), record("there"), record("shared"), kept, record("orphaned"), record("migrated"), record("missing"), record("another"), record("going"))
	is := tracker("v2", false, record("there"))
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(was, is, object("db", nil), object("web", nil), object("there", nil), object("kept", nil), object("orphaned", nil), object("migrated", nil),
		object("shared", func(cm *corev1.ConfigMap) {
			cm.Annotations = map[string]string{oam.AnnotationAppSharedBy: "team/shop,team/store"}
		}),
		object("another", func(cm *corev1.ConfigMap) { cm.Labels[oam.LabelAppName] = "store" }),
		object("going", func(cm *corev1.ConfigMap) { cm.DeletionTimestamp, cm.Finalizers = &now, []string{"x/y"} })).Build()
	owner := newAppOwner(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "team"}})
	collect := func(wait WaitGCOption) (bool, error) {
		h := &resourceKeeper{Client: cli, owner: owner, cache: newResourceCache(cli, owner), _historyRTs: []*v1beta1.ResourceTracker{was}, _currentRT: is,
			policies: Policies{GarbageCollect: &v1alpha1.GarbageCollectPolicySpec{Rules: []v1alpha1.GarbageCollectPolicyRule{{
				Selector: v1alpha1.ResourcePolicyRuleSelector{ResourceNames: []string{"orphaned"}}, Propagation: &orphan}}}}}
		finished, _, err := h.garbageCollect(ctx, newGCConfig(wait, DisableLegacyGCOption{},
			KeepGCOption(func(_ *v1beta1.ResourceTracker, mr v1beta1.ManagedResource, _ client.Object) (bool, error) {
				return mr.Name == "migrated", nil
			})))
		return finished, err
	}
	there := func(name string) *corev1.ConfigMap {
		cm := &corev1.ConfigMap{}
		if err := cli.Get(ctx, client.ObjectKey{Namespace: "team", Name: name}, cm); kerrors.IsNotFound(err) {
			return nil
		} else {
			require.NoError(t, err)
		}
		return cm
	}

	_, err := collect(func(resourcetracker.Trackers, []Doomed) (func(v1beta1.ManagedResource) bool, error) {
		return nil, errors.New("cannot tell")
	})
	require.ErrorContains(t, err, "cannot tell")
	require.NotNil(t, there("web"), "nothing goes while nobody can tell")

	var doomed []string
	held := func(trackers resourcetracker.Trackers, of []Doomed) (func(v1beta1.ManagedResource) bool, error) {
		require.Equal(t, "v2", trackers.Current.Name)
		doomed = nil
		for _, d := range of {
			require.Equal(t, "v1", d.Tracker.Name)
			require.Equal(t, d.Resource.Name, d.Object.GetName())
			doomed = append(doomed, d.Resource.Name)
		}
		return func(mr v1beta1.ManagedResource) bool { return mr.Name == "db" }, nil
	}
	finished, err := collect(held)
	require.NoError(t, err)
	require.False(t, finished)
	require.Equal(t, []string{"db", "web"}, doomed, "what stays, is let go of, or is gone, is lost by nobody")
	require.Nil(t, there("web"))
	require.Equal(t, "shop", there("db").Labels[oam.LabelAppName], "it is still the Application's")

	finished, err = collect(held)
	require.NoError(t, err)
	require.False(t, finished, "its tracker stays for as long as it waits")
	require.NotNil(t, there("db"))

	_, err = collect(func(resourcetracker.Trackers, []Doomed) (func(v1beta1.ManagedResource) bool, error) { return nil, nil })
	require.NoError(t, err)
	require.Nil(t, there("db"))
}

func TestWhatIsMovedIsAskedAboutAndNotCollected(t *testing.T) {
	ctx, now := context.Background(), metav1.Now()
	labels := map[string]string{oam.LabelAppName: "shop", oam.LabelAppNamespace: "team"}
	record := func(name string) v1beta1.ManagedResource {
		mr := v1beta1.ManagedResource{}
		mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Component = "v1", "ConfigMap", "team", name, name
		return mr
	}
	kept, deleted := record("kept"), record("deleted")
	kept.SkipGC, deleted.Deleted = true, true
	is := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "v1", Finalizers: []string{resourcetracker.Finalizer}}}
	is.Spec.ManagedResources = []v1beta1.ManagedResource{record("db"), record("web"), record("going"), record("missing"), kept, deleted}
	objs := []client.Object{is}
	for _, name := range []string{"db", "web", "going", "kept", "deleted"} {
		cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: name, Labels: labels}}
		if name == "going" {
			cm.DeletionTimestamp, cm.Finalizers = &now, []string{"x/y"}
		}
		objs = append(objs, cm)
	}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(objs...).Build()
	owner := newAppOwner(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "team"}})
	asked := func(options ...GCOption) []string {
		var of []string
		h := &resourceKeeper{Client: cli, owner: owner, cache: newResourceCache(cli, owner), _currentRT: is}
		_, _, err := h.garbageCollect(ctx, newGCConfig(append(options, DisableLegacyGCOption{},
			WaitGCOption(func(_ resourcetracker.Trackers, doomed []Doomed) (func(v1beta1.ManagedResource) bool, error) {
				for _, d := range doomed {
					of = append(of, d.Resource.Name)
				}
				return func(v1beta1.ManagedResource) bool { return false }, nil
			}))...))
		require.NoError(t, err)
		return of
	}
	require.Empty(t, asked())
	require.Equal(t, []string{"db"}, asked(MovedGCOption(func(mr v1beta1.ManagedResource) bool { return mr.Name != "web" })))
	require.NoError(t, cli.Get(ctx, client.ObjectKey{Namespace: "team", Name: "db"}, &corev1.ConfigMap{}), "its owner deletes it")
}

// The owner runs a composition's #delete itself. It asks first, and its tracker stays until that has run.
func TestATrackerStaysWhileItHasACompositionToDelete(t *testing.T) {
	ctx, now := context.Background(), metav1.Now()
	rt := &v1beta1.ResourceTracker{ObjectMeta: metav1.ObjectMeta{Name: "shop-team", DeletionTimestamp: &now, Finalizers: []string{resourcetracker.Finalizer}}}
	rt.Spec.Type = v1beta1.ResourceTrackerTypeRoot
	mr := v1beta1.ManagedResource{}
	mr.APIVersion, mr.Kind, mr.Namespace, mr.Name, mr.Component = "v1", "ConfigMap", "team", "web", "web"
	rt.Spec.ManagedResources = []v1beta1.ManagedResource{mr}
	rt.Spec.Compositions = []v1beta1.CompositionEntry{{Path: "db", Cluster: "east", Namespace: "team"}}
	web := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: "team", Name: "web", Labels: map[string]string{oam.LabelAppName: "shop", oam.LabelAppNamespace: "team"}}}
	cli := fake.NewClientBuilder().WithScheme(common.Scheme).WithObjects(rt, web).Build()
	owner := newAppOwner(&v1beta1.Application{ObjectMeta: metav1.ObjectMeta{Name: "shop", Namespace: "team", DeletionTimestamp: &now}})
	h := &resourceKeeper{Client: cli, owner: owner, cache: newResourceCache(cli, owner), _rootRT: rt}
	asked := 0
	wait := WaitGCOption(func(_ resourcetracker.Trackers, doomed []Doomed) (func(v1beta1.ManagedResource) bool, error) {
		asked += len(doomed)
		return func(v1beta1.ManagedResource) bool { return false }, nil
	})
	there := func(obj client.Object) bool {
		err := cli.Get(ctx, client.ObjectKeyFromObject(obj), obj)
		require.NoError(t, client.IgnoreNotFound(err))
		return err == nil
	}

	finished, _, err := h.garbageCollect(ctx, newGCConfig(wait, OnlyAskGCOption{}))
	require.NoError(t, err)
	require.False(t, finished)
	require.Equal(t, 1, asked)
	require.True(t, there(web), "asking deletes nothing")

	for range 3 {
		var waiting []v1beta1.ManagedResource
		finished, waiting, err = h.garbageCollect(ctx, newGCConfig(wait, DisableLegacyGCOption{}))
		require.NoError(t, err)
		require.False(t, finished)
		require.Equal(t, "Composition db (Cluster: east, Namespace: team)", waiting[0].DisplayName())
	}
	require.False(t, there(web))
	require.True(t, there(rt.DeepCopy()))

	rt.Spec.Compositions = nil
	finished, _, err = h.garbageCollect(ctx, newGCConfig(wait, DisableLegacyGCOption{}))
	require.NoError(t, err)
	require.True(t, finished)
	require.False(t, there(rt.DeepCopy()))
}
